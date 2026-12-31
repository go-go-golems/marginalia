package script

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Finding tells about one thing that the script describes, for marginalia config.
type Finding struct {
	Name, Value string
	Files       int // how many entries or files it is about
	Note        string
}

// Report runs each rule once, and says what comes out, or what is wrong.
func (s *Script) Report(ctx context.Context) []Finding {
	out := []Finding{}
	all := s.Folders(ctx)
	for _, at := range slices.Sorted(maps.Keys(all)) {
		f, first := all[at], []string{}
		for _, x := range f.Folders {
			first = append(first, fmt.Sprintf("%s (%d)", x.Title, x.N))
		}
		note := fmt.Sprintf("%d folders on all levels", f.Count())
		switch {
		case f.Error != "":
			note = f.Error
		case len(f.Folders) == 0:
			note = "no folders"
		}
		out = append(out, Finding{"folders " + at, strings.Join(first, ", "), f.entries(), note})
	}
	for _, h := range s.Pages(ctx) {
		p, err := s.Page(ctx, h.Address, nil)
		switch {
		case err != nil:
			out = append(out, Finding{"page " + h.Title, h.Address, 0, err.Error()})
		case p != nil:
			n, wrong := count(p.Blocks)
			out = append(out, Finding{"page " + h.Title, h.Address, n, strings.Join(append([]string{fmt.Sprintf("%d lines", n)}, wrong...), "\n")})
		}
	}
	if rules := s.described().Sidebar; len(rules) > 0 {
		patterns := []string{}
		for _, r := range rules {
			patterns = append(patterns, r.Files)
		}
		l := s.Labels(ctx)
		note := "with a name of their own in the list at the left"
		if len(l.Problems) > 0 {
			note = strings.Join(l.Problems, "\n")
		}
		out = append(out, Finding{"sidebar", strings.Join(patterns, ", "), len(l.Names), note})
	}
	return out
}

func (s *Script) described() description {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rules.description
}

// count gives the number of lines in blocks, and the mistakes in them.
func count(blocks []Block) (int, []string) {
	n, wrong := 0, []string{}
	for _, b := range blocks {
		if b.Kind == "mistake" {
			wrong = append(wrong, b.Text)
		}
		m, more := count(b.Blocks)
		n, wrong = n+m+len(b.Body)+b.lines(), append(wrong, more...)
	}
	return n, wrong
}

func (s Shelf) lines() int {
	n := len(s.Rows)
	for _, f := range s.Folders {
		n += f.lines()
	}
	return n
}

// entries counts what is in a list. One can be in several folders.
func (f Folders) entries() int {
	seen := map[string]bool{}
	var walk func(Folders)
	walk = func(f Folders) {
		for _, p := range f.List {
			seen[p] = true
		}
		for _, x := range f.Folders {
			walk(x.Folders)
		}
	}
	walk(f)
	return len(seen)
}
