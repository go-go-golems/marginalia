package script

import (
	"context"
	"encoding/json"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/go-go-golems/marginalia/pkg/names"
)

func symbolOf(b names.Brief, about string) Symbol {
	return Symbol{ID: b.ID, Name: b.Name, Kind: b.Kind, Path: b.Path, Line: b.Line, About: about}
}

// symbols is what run.js calls when a rule wants to know names of the source: those that
// some files define ("in"), or all with one name ("named").
func (r *rules) symbols(what, of string) (string, error) {
	out := []Symbol{}
	r.timer.without(func() {
		r.asked = true
		x := r.names.Of("")
		var some []names.Told
		if what == "in" {
			some = x.In(func(p string) bool {
				ok, _ := doublestar.Match(of, p)
				return ok
			})
		} else {
			some = x.Named(of)
		}
		for _, n := range some {
			out = append(out, symbolOf(n.Brief, n.About))
		}
	})
	b, err := json.Marshal(out)
	return string(b), err
}

// Choose asks the script which symbols the words of a text mean. Without such a rule, or
// with a mistake in it, it gives nil, and then the first of each is right.
func (s *Script) Choose(ctx context.Context, text string, words map[string][]names.Brief) (map[string]names.Brief, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.fresh(ctx); err != nil || !s.rules.Chooses {
		return nil, err
	}
	all := map[string][]Symbol{}
	for w, some := range words {
		for _, b := range some {
			all[w] = append(all[w], symbolOf(b, ""))
		}
	}
	chosen := map[string]int{}
	if err := s.rules.ask(ctx, brief, "choose", map[string]any{"words": all, "text": text}, &chosen); err != nil {
		return nil, err
	}
	out := map[string]names.Brief{}
	for w, n := range chosen {
		out[w] = words[w][n]
	}
	return out, nil
}
