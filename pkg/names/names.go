// Package names says what the names in the source mean: where each one is defined,
// which comment explains it, who calls it and where it is used.
//
// Sources tell it, programs that know a language: see package source. They run in the
// background (run.go), and what they say becomes an Index. In files that no source has
// read, patterns find the definitions, and each word that has the name of one is taken
// for it. A name found like that says so: its "how" is "text".
package names

import (
	"context"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
)

type Names struct {
	config  *config.Config
	repo    *repo.Repo
	sources []configured

	ctx     context.Context // of everything that runs in the background
	stop    context.CancelFunc
	running sync.WaitGroup
	turns   chan struct{} // so many sources run at once
	version atomic.Uint64
	allowed atomic.Bool // when somebody last asked for the version
	anew    bool        // what is kept on disk does not count
	only    string      // the only kind of source that runs, or ""
	quiet   bool        // a source that fails is not logged

	mu   sync.Mutex
	was  map[slot]*reading
	kept map[string]index // by tag
	// of the files as they are now
	texts repo.PerFile[text]
	news  chan struct{} // closed when a source has finished
	old   old
}

type index struct {
	key string
	x   *Index
}

func New(c *config.Config, r *repo.Repo) *Names {
	ctx, stop := context.WithCancel(context.Background())
	n := &Names{config: c, repo: r, sources: configure(c), ctx: ctx, stop: stop,
		turns: make(chan struct{}, 2), was: map[slot]*reading{}, kept: map[string]index{},
		news: make(chan struct{}), old: old{repo: r, defs: map[string]defs{}}}
	n.allowed.Store(c.Allowed())
	return n
}

// Quiet leaves failures of the sources out of the log, for commands: `names check` shows them
// in its table, and other commands are about one name. It has to be called before anything else.
func (n *Names) Quiet() { n.quiet = true }

// Anew makes the sources of one kind, or all with "", read again, also if nothing has changed
// since the last time. Other sources do not run. It has to be called before anything else.
func (n *Names) Anew(kind string) { n.anew, n.only = true, kind }

// Close stops the sources that are running, and waits for their end.
func (n *Names) Close() {
	n.stop()
	n.running.Wait()
}

// Version changes when a source has finished, and when the user has given permission or
// taken it away: then Of may know more, or has something to start.
func (n *Names) Version() uint64 {
	if now := n.config.Allowed(); n.allowed.Swap(now) != now {
		n.version.Add(1)
	}
	return n.version.Load()
}

// Of gives the names of our files, now or at a tag, as far as they are known. It
// never waits for a source, but starts those that have something new to read.
func (n *Names) Of(at string) *Index {
	n.mu.Lock()
	defer n.mu.Unlock()
	x, _ := n.now(at)
	return x
}

// Complete waits until every source has read the present files.
func (n *Names) Complete(ctx context.Context, at string) (*Index, error) {
	for {
		n.mu.Lock()
		x, busy := n.now(at)
		news := n.news
		n.mu.Unlock()
		if !busy {
			return x, nil
		}
		select {
		case <-news:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

// known says whether something can tell the names of such a file.
func (n *Names) known(p string) bool {
	return Code(p) || slices.ContainsFunc(n.sources, func(s configured) bool { return s.has(p) })
}

// Paths gives the files that are indexed.
func (n *Names) Paths(at string) []string {
	out := []string{}
	for _, p := range n.repo.Files(at) {
		if n.known(p) && n.config.Indexed(p) {
			out = append(out, p)
		}
	}
	return out
}

func (n *Names) now(at string) (*Index, bool) {
	all := n.repo.Files(at)
	stamps := make(map[string]string, len(all))
	stamp := func(p string) string {
		if _, ok := stamps[p]; !ok {
			stamps[p] = n.repo.Stamp(p, at)
		}
		return stamps[p]
	}
	facts, key, busy := n.facts(at, all, stamp)
	paths := n.Paths(at)
	stamped := strings.Builder{}
	for _, p := range paths {
		stamped.WriteString(p + stamp(p))
	}
	key += stamped.String()
	if k := n.kept[at]; k.x != nil && k.key == key {
		return k.x, busy
	}
	var texts []text
	if at == "" {
		texts = n.texts.All(n.repo, paths, scan)
	} else { // it is made only once
		for _, p := range paths {
			texts = append(texts, scan(p, n.repo.Read(p, at)))
		}
	}
	x := newIndex(paths, n.config.Source.Apart, texts, facts)
	n.kept[at] = index{key, x}
	return x, busy
}

// Find gives names that begin with q, then names that contain it; ours first.
func (n *Names) Find(q string) []Brief {
	if q = strings.ToLower(q); len([]rune(q)) < 2 {
		return []Brief{}
	}
	out, _ := n.With(n.Of(""), []string{q}, 40, true)
	return out
}

// With gives names of x that contain one of the words, and the others at least in their path: at
// most so many, and how many there are. Those that begin with a word come first, and ours
// before those of the earlier project. The words are in small letters.
func (n *Names) With(x *Index, words []string, most int, old bool) ([]Brief, int) {
	type hit struct {
		old, begins bool
		Brief
	}
	hits := []hit{}
	fits := func(name string) (bool, []string) {
		name, rest := strings.ToLower(name), []string{}
		begins := false
		for _, w := range words {
			switch i := strings.Index(name, w); {
			case i < 0:
				rest = append(rest, w)
			case i == 0:
				begins = true
			}
		}
		return begins, rest
	}
	add := func(old, begins bool, rest []string, b Brief) {
		for _, w := range rest {
			if !strings.Contains(strings.ToLower(b.Path), w) {
				return
			}
		}
		hits = append(hits, hit{old, begins, b})
	}
	for w, ns := range x.by {
		if begins, rest := fits(w); len(rest) < len(words) {
			for _, x := range ns {
				add(false, begins, rest, x.brief())
			}
		}
	}
	if old {
		for w, ds := range n.old.all() {
			if begins, rest := fits(w); len(rest) < len(words) {
				for _, d := range ds[:min(3, len(ds))] {
					add(true, begins, rest, d.brief(w))
				}
			}
		}
	}
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(hits, func(a, b hit) int {
		return cmpOr(bit(a.old)-bit(b.old), bit(b.begins)-bit(a.begins), len(a.Name)-len(b.Name), strings.Compare(a.Name, b.Name),
			strings.Compare(a.Path, b.Path), a.Line-b.Line)
	})
	out := []Brief{}
	for _, h := range hits[:min(most, len(hits))] {
		out = append(out, h.Brief)
	}
	return out, len(hits)
}
