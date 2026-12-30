// Package clang reads C. With -ast-dump=json clang prints the tree that it builds from
// a file, and each use of a name in it has a line, a column and the number of its
// declaration. The options come from compile_commands.json. Names of types and macros
// have no place of their own in that tree; package names finds them by their words.
package clang

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/pkg/errors"
	"golang.org/x/sync/errgroup"
)

const largest = 250_000 // bytes of a C file: the tree of a larger one is too big

// Clang keeps the tree of each file until the file, a header or its options change.
type Clang struct {
	repo, commands string

	mu    sync.Mutex
	units map[slot]compiled
}

var _ source.Source = &Clang{}

// New takes the repository and the file with the commands, which may be missing.
func New(repo, commands string) *Clang {
	return &Clang{repo: repo, commands: commands, units: map[slot]compiled{}}
}

type slot struct{ root, path, target string }

type compiled struct {
	key string
	u   *unit
}

type job struct {
	slot
	folder string // where the command runs
	args   []string
}

type command struct {
	Directory string   `json:"directory"`
	File      string   `json:"file"`
	Command   string   `json:"command"`
	Arguments []string `json:"arguments"`
}

func (c *Clang) Read(ctx context.Context, in source.Input) (*source.Facts, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	root, err := filepath.EvalSymlinks(in.Root)
	if err != nil {
		return nil, err
	}
	work, err := c.jobs(in, root)
	if err != nil {
		return nil, err
	}
	heads := strings.Builder{}
	for _, p := range in.All {
		if strings.HasSuffix(p, ".h") {
			heads.WriteString(in.Stamp(p))
		}
	}
	out := make([]compiled, len(work))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(3) // the computer is used for other things
	for i, j := range work {
		key := fmt.Sprint(j.folder, j.args, in.Stamp(j.path), heads.String())
		if out[i] = c.units[j.slot]; out[i].key == key {
			continue
		}
		g.Go(func() error {
			out[i] = compiled{key, compile(ctx, root, j.folder, j.args)}
			if in.Did != nil {
				in.Did()
			}
			return ctx.Err()
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	maps.DeleteFunc(c.units, func(s slot, _ compiled) bool { return s.root == root })
	units := []*unit{}
	for i, j := range work {
		c.units[j.slot] = out[i]
		if out[i].u != nil {
			units = append(units, out[i].u)
		}
	}
	return facts(units, in), nil
}

// jobs gives the files with their options. A file that compile_commands.json does not
// name, such as a test, is tried without any.
func (c *Clang) jobs(in source.Input, root string) ([]job, error) {
	var commands []command
	b, err := os.ReadFile(c.commands)
	if err == nil {
		err = errors.Wrap(json.Unmarshal(b, &commands), c.commands)
	}
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	work, named := []job{}, map[string]bool{}
	for _, k := range commands {
		folder, full := k.Directory, k.File
		if !filepath.IsAbs(folder) {
			folder = filepath.Join(c.repo, folder)
		}
		if !filepath.IsAbs(full) {
			full = filepath.Join(folder, full)
		}
		p, err := filepath.Rel(c.repo, full)
		if err != nil {
			continue
		}
		if k.Arguments == nil {
			k.Arguments = split(k.Command)
		}
		target := ""
		for _, a := range k.Arguments {
			if strings.HasPrefix(a, "--target=") {
				target = a
			}
		}
		named[p] = true
		work = append(work, job{slot{root, p, target}, c.folder(root, folder), k.Arguments})
	}
	for _, p := range in.Files {
		if !named[p] {
			work = append(work, job{slot{root, p, ""}, root, []string{"clang", "-std=gnu11", p}})
		}
	}
	seen := map[slot]bool{}
	return slices.DeleteFunc(work, func(j job) bool {
		s, err := os.Stat(filepath.Join(root, j.path))
		if seen[j.slot] || !source.Has(in.Files, j.path) || err != nil || s.Size() > largest {
			return true
		}
		seen[j.slot] = true
		return false
	}), nil
}

// folder gives the place where a command runs. In a copy of an earlier state it is the
// same folder of the copy.
func (c *Clang) folder(root, folder string) string {
	if p, err := filepath.Rel(c.repo, folder); err == nil && filepath.IsLocal(p) {
		folder = filepath.Join(root, p)
	}
	if p, err := filepath.EvalSymlinks(folder); err == nil {
		return p
	}
	return root // it was deleted: what the command names absolutely can still be read
}

// facts puts the trees together. Several files see the same header, and a later one
// may know more about a name in it.
func facts(units []*unit, in source.Input) *source.Facts {
	f := &source.Facts{Read: map[string]bool{}}
	lines := map[string][]string{}
	column := func(p string, line, col int) int {
		if _, ok := lines[p]; !ok {
			lines[p] = in.Lines(p)
		}
		if ls := lines[p]; line > 0 && line <= len(ls) {
			return source.FromBytes(ls[line-1], col-1)
		}
		return 0
	}
	type at struct {
		key  key
		spot spot
	}
	seen, known := map[at]int{}, map[key]bool{}
	for _, u := range units {
		for p := range u.files {
			f.Read[p] = true
		}
		for _, k := range u.order {
			for _, d := range u.decls[k] {
				known[k] = true
				s := at{k, spot{d.path, d.line, d.col}}
				x := source.Def{Key: k.String(), Name: d.name, Kind: d.kind, Path: d.path, Line: d.line,
					Col: column(d.path, d.line, d.col), First: d.first, Last: d.last, Of: d.of, Declared: !d.whole}
				if i, ok := seen[s]; ok {
					f.Defs[i] = x
				} else {
					seen[s] = len(f.Defs)
					f.Defs = append(f.Defs, x)
				}
			}
		}
	}
	for _, u := range units {
		for s, to := range u.uses {
			if known[to.key] {
				f.Uses = append(f.Uses, source.Use{Key: to.key.String(), Path: s.path, Line: s.line,
					Col: column(s.path, s.line, s.col), Call: to.how == "call"})
			}
		}
	}
	return f
}

func (k key) String() string {
	return fmt.Sprintf("%s\x00%s:%d:%d", k.name, k.spot.path, k.spot.line, k.spot.col)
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
