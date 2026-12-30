package names

import (
	"fmt"
	"maps"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names/clang"
	"github.com/go-go-golems/marginalia/pkg/names/golang"
	"github.com/go-go-golems/marginalia/pkg/names/lines"
	"github.com/go-go-golems/marginalia/pkg/names/scip"
	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/go-go-golems/marginalia/pkg/repo"
)

// ---- sources, and when they run

type configured struct {
	config.NameSource
	source source.Source
	also   string   // a pattern for further files on which its facts depend
	beside []string // and such files outside of the repository or its index
}

func (s configured) has(p string) bool {
	ok, _ := doublestar.Match(s.Files, p)
	return ok
}

func configure(c *config.Config) []configured {
	var out []configured
	for _, n := range c.Names {
		s := configured{NameSource: n}
		switch n.Use {
		case "clang":
			at := c.Path(c.CompileCommands)
			s.source, s.also, s.beside = clang.New(c.Root, at), "**/*.h", []string{at, command("clang")}
		case "go":
			s.source, s.also, s.beside = golang.Go{}, "**/go.{mod,sum,work}", []string{command("go")}
		case "scip":
			w := program(c.Root, n.Command)
			s.source, s.also, s.beside = scip.Scip{Command: w}, "**/{package.json,tsconfig*.json,*.toml}", []string{command(w[0])}
		default:
			w := program(c.Root, n.Command)
			s.source, s.beside = lines.Lines{Command: w}, []string{command(w[0])}
		}
		out = append(out, s)
	}
	return out
}

type slot struct {
	at     string
	source int
}

// reading is the last time that a source was run.
type reading struct {
	busy   bool
	key    string            // what there was to read
	stamps map[string]string // of each file, before it was read
	facts  *source.Facts
	err    error
	files  int
	done   atomic.Int64
	took   time.Duration
	ended  time.Time
	number uint64
}

// facts gives what is known about files that are still as they were when a source
// read them, and starts the sources that have something new to read. The key changes
// with the facts. The caller holds the lock.
func (n *Names) facts(at string, all []string, stamp func(string) string) ([]told, string, bool) {
	out, key, busy := []told{}, "", false
	if !n.config.Allowed() {
		return out, key, busy
	}
	for i, s := range n.sources {
		if n.only != "" && s.Use != n.only {
			out = append(out, told{by: s.Use, facts: &source.Facts{}}) // its place counts
			continue
		}
		files, k := []string{}, strings.Builder{}
		for _, p := range all {
			fits := s.has(p)
			if fits && n.config.Indexed(p) {
				files = append(files, p)
			}
			// one that is left out may still say what a name in another file means
			if also, _ := doublestar.Match(s.also, p); fits || also {
				k.WriteString(p + stamp(p) + "\n")
			}
		}
		for _, p := range s.beside {
			k.WriteString(p + repo.StampOf(p) + "\n")
		}
		r := n.was[slot{at, i}]
		if r == nil {
			r = &reading{}
			n.was[slot{at, i}] = r
		}
		again := r.err != nil && time.Since(r.ended) > time.Minute // a library may be there now
		if !r.busy && (r.key != k.String() || again) {
			r.busy, r.key, r.files = true, k.String(), len(files)
			r.done.Store(0)
			stamps := map[string]string{}
			for _, p := range all {
				stamps[p] = stamp(p)
			}
			in := source.Input{Root: n.repo.Full("", at), Files: files, All: all,
				Lines: func(p string) []string { return n.repo.Lines(p, at) },
				Stamp: func(p string) string { return stamps[p] },
				Did:   func() { r.done.Add(1) }}
			n.running.Add(1)
			k, keeps := n.keep(s, r, in, at)
			go n.run(s, r, in, stamps, k, keeps)
		}
		busy = busy || r.busy
		t := told{by: s.Use, facts: &source.Facts{}}
		if r.facts != nil {
			fresh := maps.Clone(r.facts.Read)
			maps.DeleteFunc(fresh, func(p string, _ bool) bool { return !repo.Has(all, p) || stamp(p) != r.stamps[p] })
			t.facts = &source.Facts{Read: fresh, Defs: r.facts.Defs, Uses: r.facts.Uses}
		}
		out = append(out, t)
		key += fmt.Sprintln(i, r.number)
	}
	return out, key, busy
}

func (n *Names) run(s configured, r *reading, in source.Input, stamps map[string]string, k kept, keeps bool) {
	defer n.running.Done()
	select {
	case n.turns <- struct{}{}:
		defer func() { <-n.turns }()
	case <-n.ctx.Done():
		return
	}
	begun := time.Now()
	f, known := &source.Facts{}, false
	var err error
	if keeps && !n.anew {
		if was, ok := k.read(); ok {
			f, known = was, true
		}
	}
	if !known && len(in.Files) > 0 {
		f, err = s.source.Read(n.ctx, in)
	}
	if n.ctx.Err() != nil {
		return
	}
	if keeps && !known && err == nil && len(in.Files) > 0 {
		if err := k.write(f); err != nil {
			log.Warn().Err(err).Msg("the names have to be found again after the next start")
		}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if !r.same(f, err, stamps) {
		r.number = n.version.Add(1)
		if err != nil && !n.quiet {
			log.Warn().Err(err).Str("source", s.Use).Str("files", s.NameSource.Files).Msg("names are searched in the text instead")
		}
	}
	r.busy, r.facts, r.err, r.stamps, r.took = false, f, err, stamps, time.Since(begun)
	r.ended = time.Now()
	close(n.news)
	n.news = make(chan struct{})
}

// same says whether a source that was tried again has failed as before. Then no page has
// to ask for its names again.
func (r *reading) same(f *source.Facts, err error, stamps map[string]string) bool {
	if r.err == nil || err == nil || r.err.Error() != err.Error() || !maps.Equal(r.stamps, stamps) {
		return false
	}
	if r.facts == nil || f == nil {
		return r.facts == nil && f == nil
	}
	return maps.Equal(r.facts.Read, f.Read) && len(r.facts.Defs) == len(f.Defs) && len(r.facts.Uses) == len(f.Uses)
}

// A Report is how a source has done.
type Report struct {
	config.NameSource
	Count, Defs, Uses int
	Took              time.Duration
	Err               error
	Unknown           int      // uses without a definition, such as of a library
	Wrong             []string // places where the name does not stand
}

// Progress is a source at work: how many of its files are done.
type Progress struct {
	config.NameSource
	Done, Count int
}

// Progress gives the sources that are still reading.
func (n *Names) Progress(at string) []Progress {
	n.mu.Lock()
	defer n.mu.Unlock()
	out := []Progress{}
	for i, s := range n.sources {
		if r := n.was[slot{at, i}]; r != nil && r.busy {
			out = append(out, Progress{s.NameSource, int(r.done.Load()), r.files})
		}
	}
	return out
}

// Counts says how many files each source has to read. It starts nothing.
func (n *Names) Counts(at string) []int {
	out := make([]int, len(n.sources))
	for _, p := range n.repo.Files(at) {
		for i, s := range n.sources {
			if s.has(p) && n.config.Indexed(p) {
				out[i]++
			}
		}
	}
	return out
}

// Reports says what each source has read, after Complete.
func (n *Names) Reports(at string) []Report {
	n.mu.Lock()
	defer n.mu.Unlock()
	x, _ := n.now(at)
	out := []Report{}
	for i, s := range n.sources {
		p := Report{NameSource: s.NameSource}
		if r := n.was[slot{at, i}]; r != nil {
			p.Count, p.Took, p.Err = r.files, r.took, r.err
			if r.facts != nil {
				p.Defs, p.Uses, p.Unknown, p.Wrong = len(r.facts.Defs), len(r.facts.Uses), x.unknown[i], x.wrong[i]
			}
		}
		out = append(out, p)
	}
	return out
}

// command gives the place of a program, which can be replaced by a newer one.
func command(name string) string {
	p, _ := exec.LookPath(name)
	return p
}

// program makes the place of a program absolute if it is in the repository. A copy of an
// earlier state may not have it.
func program(root string, words []string) []string {
	if w := words[0]; strings.Contains(w, "/") && !filepath.IsAbs(w) {
		return append([]string{filepath.Join(root, w)}, words[1:]...)
	}
	return words
}
