package script

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Row tells about one thing that the script describes, for marginalia config.
type Row struct {
	Name, Value string
	Files       int // how many entries or files it is about
	Note        string
}

// Report runs each rule once, and says what comes out, or what is wrong.
func (s *Script) Report(ctx context.Context) []Row {
	out := []Row{}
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
		out = append(out, Row{"folders " + at, strings.Join(first, ", "), f.entries(), note})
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
		out = append(out, Row{"sidebar", strings.Join(patterns, ", "), len(l.Names), note})
	}
	return out
}

func (s *Script) described() description {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rules.description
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
