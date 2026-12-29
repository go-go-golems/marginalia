// Package names says what the names in the source mean: where each one is defined,
// which comment explains it, who calls it and where it is used.
//
// For C, clang tells it: with -ast-dump=json it prints the tree that it builds from
// a file, and each use of a name in it has a line, a column and the number of its
// declaration. The options come from compile_commands.json. Names of types and
// macros have no place of their own in that tree. They come from the words of the
// text, without its comments.
//
// Other languages, C files that do not compile, and the files of the earlier project
// are read with patterns. A name found like that says so: its "how" is "text".
package names

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"golang.org/x/sync/errgroup"
)

const largest = 250_000 // bytes of a C file: the tree of a larger one is too big

type Names struct {
	repo     *repo.Repo
	commands string
	apart    []string

	mu    sync.Mutex
	units map[slot]compiled
	kept  map[string]index // by tag
	old   old
}

type slot struct{ at, path, target string }

type compiled struct {
	key string
	u   *unit
}

type index struct {
	key string
	x   *Index
}

func New(c *config.Config, r *repo.Repo) *Names {
	return &Names{repo: r, commands: c.Path(c.CompileCommands), apart: c.Source.Apart,
		units: map[slot]compiled{}, kept: map[string]index{}, old: old{repo: r, defs: map[string]defs{}}}
}

// Of gives the names of our files, now or at a tag.
func (n *Names) Of(ctx context.Context, at string) *Index {
	n.mu.Lock()
	defer n.mu.Unlock()
	paths, key := []string{}, strings.Builder{}
	for _, p := range n.repo.Files(at) {
		if Code(p) {
			paths = append(paths, p)
			key.WriteString(p + n.repo.Stamp(p, at))
		}
	}
	key.WriteString(repo.StampOf(n.commands))
	if k := n.kept[at]; k.x != nil && k.key == key.String() {
		return k.x
	}
	x := newIndex(paths, n.apart, func(p string) []string { return n.repo.Lines(p, at) },
		n.compile(ctx, at))
	if ctx.Err() == nil { // an interrupted one is not complete
		n.kept[at] = index{key.String(), x}
	}
	return x
}

type command struct {
	Directory string   `json:"directory"`
	File      string   `json:"file"`
	Command   string   `json:"command"`
	Arguments []string `json:"arguments"`
}

// compile gives clang's trees. Each one is kept until its file, a header or its
// command changes.
func (n *Names) compile(ctx context.Context, at string) []*unit {
	var commands []command
	b, err := os.ReadFile(n.commands)
	if err != nil || json.Unmarshal(b, &commands) != nil {
		return nil
	}
	root, err := filepath.EvalSymlinks(n.repo.Full("", at))
	if err != nil {
		return nil
	}
	type job struct {
		slot
		args []string
	}
	here, heads := n.repo.Files(at), strings.Builder{}
	work, named, seen := []job{}, map[string]bool{}, map[slot]bool{}
	for _, c := range commands {
		full := c.File
		if !filepath.IsAbs(full) {
			full = filepath.Join(c.Directory, full)
		}
		p, err := filepath.Rel(n.repo.Root, full)
		if err != nil {
			continue
		}
		if c.Arguments == nil {
			c.Arguments = split(c.Command)
		}
		target := ""
		for _, a := range c.Arguments {
			if strings.HasPrefix(a, "--target=") {
				target = a
			}
		}
		named[p] = true
		work = append(work, job{slot{at, p, target}, c.Arguments})
	}
	for _, p := range here {
		if strings.HasSuffix(p, ".h") {
			heads.WriteString(n.repo.Stamp(p, at))
		}
		if !named[p] { // such as a test for the workstation
			work = append(work, job{slot{at, p, ""}, []string{"clang", "-std=gnu11", p}})
		}
	}
	work = slices.DeleteFunc(work, func(j job) bool {
		s, err := os.Stat(n.repo.Full(j.path, at))
		if seen[j.slot] || !strings.HasSuffix(j.path, ".c") || !repo.Has(here, j.path) ||
			err != nil || s.Size() > largest {
			return true
		}
		seen[j.slot] = true
		return false
	})
	out := make([]compiled, len(work))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(3) // the computer is used for other things
	for i, j := range work {
		key := fmt.Sprint(j.args, n.repo.Stamp(j.path, at), heads.String())
		if out[i] = n.units[j.slot]; out[i].key == key {
			continue
		}
		g.Go(func() error {
			out[i] = compiled{key, compile(ctx, root, j.args)}
			return ctx.Err()
		})
	}
	if g.Wait() != nil {
		return nil
	}
	units := []*unit{}
	for i, j := range work {
		n.units[j.slot] = out[i]
		if out[i].u != nil {
			units = append(units, out[i].u)
		}
	}
	return units
}

// split takes a command line apart as a shell does, for its words and quotes.
func split(s string) []string {
	var out []string
	var w strings.Builder
	in, quote := false, rune(0)
	for i, r := 0, []rune(s); i < len(r); i++ {
		switch c := r[i]; {
		case c == '\\' && quote != '\'' && i+1 < len(r):
			i++
			w.WriteRune(r[i])
			in = true
		case quote != 0 && c == quote:
			quote = 0
		case quote == 0 && (c == '"' || c == '\''):
			quote, in = c, true
		case quote == 0 && (c == ' ' || c == '\t' || c == '\n'):
			if in {
				out = append(out, w.String())
			}
			w.Reset()
			in = false
		default:
			w.WriteRune(c)
			in = true
		}
	}
	if in {
		out = append(out, w.String())
	}
	return out
}

// Find gives names that begin with q, then names that contain it; ours first.
func (n *Names) Find(ctx context.Context, q string) []Brief {
	q = strings.ToLower(q)
	if len([]rune(q)) < 2 {
		return []Brief{}
	}
	type hit struct {
		old bool
		Brief
	}
	hits := []hit{}
	for w, ns := range n.Of(ctx, "").by {
		if strings.Contains(strings.ToLower(w), q) {
			for _, x := range ns {
				hits = append(hits, hit{false, x.brief()})
			}
		}
	}
	for w, ds := range n.old.all() {
		if strings.Contains(strings.ToLower(w), q) {
			for _, d := range ds[:min(3, len(ds))] {
				hits = append(hits, hit{true, d.brief(w)})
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
		ab, bb := strings.HasPrefix(strings.ToLower(a.Name), q), strings.HasPrefix(strings.ToLower(b.Name), q)
		return cmpOr(bit(a.old)-bit(b.old), bit(bb)-bit(ab), len(a.Name)-len(b.Name), strings.Compare(a.Name, b.Name))
	})
	out := []Brief{}
	for _, h := range hits[:min(40, len(hits))] {
		out = append(out, h.Brief)
	}
	return out
}
