package search

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/script"
)

// atTop is above the value of everything that is found by its words.
const atTop = 1000

// ask adds what the script says about things that are all known before somebody types, and its own
// kinds. A kind whose rules have a mistake stays as it is without them.
func (s *Search) ask(ctx context.Context, m *made) {
	rules, _ := s.script.Searches(ctx)
	m.late = map[string]bool{}
	for _, r := range rules {
		var err error
		switch {
		case slices.Contains(m.records, r.Name): // they came with their rank
		case r.Own():
			m.own = append(m.own, r)
			m.entries[r.Name], err = s.lines(ctx, r)
		case r.Name == place:
			m.texts, err = s.weigh(ctx, place, m.texts, false)
		case r.Name == page || r.Name == ticket || r.Name == text:
			m.entries[r.Name], err = s.weigh(ctx, r.Name, m.entries[r.Name], false)
		default: // there are too many
			m.late[r.Name] = true
		}
		if err != nil {
			m.problems = append(m.problems, err.Error())
		}
	}
}

// weigh leaves out what the script does not want, and gives the others their rank.
func (s *Search) weigh(ctx context.Context, kind string, all []entry, typed bool) ([]entry, error) {
	if len(all) == 0 {
		return all, nil
	}
	things := []any{}
	for _, e := range all {
		if e.thing == nil {
			e.thing = e.key
		}
		things = append(things, e.thing)
	}
	said, err := s.script.Weigh(ctx, kind, things, typed)
	if err != nil {
		return all, err
	}
	out := []entry{}
	for i, e := range all {
		if said[i] == nil {
			continue
		}
		e.rank, e.value = e.rank**said[i], e.value**said[i]
		out = append(out, e)
	}
	return out, nil
}

func (s *Search) lines(ctx context.Context, r script.Search) ([]entry, error) {
	all, err := s.script.Lines(ctx, r.Name)
	out := []entry{}
	for _, x := range all {
		out = append(out, entryOf(r, x))
	}
	return out, err
}

func entryOf(r script.Search, x script.Found) entry {
	return entry{Hit: Hit{Kind: r.Name, To: x.To, Title: x.Title, Side: x.Side, About: x.About, Copy: x.Copy, Beside: x.Beside}, start: r.Start, rank: x.Rank,
		fields: slices.Concat(fields(asName, x.Title), fields(asMore, x.Side, x.Copy), fields(asMore, x.Words...), fields(asAbout, x.About))}
}

// said adds what the script says to the typed text, for one kind.
func (s *Search) said(ctx context.Context, m *made, kind, typed string, some []entry, n int) ([]entry, int, error) {
	if m.late[kind] {
		out, err := s.weigh(ctx, kind, some, true)
		out = slices.DeleteFunc(out, func(e entry) bool { return e.value == 0 })
		return out, n - len(some) + len(out), err
	}
	i := slices.IndexFunc(m.own, func(r script.Search) bool { return r.Name == kind && r.Answer != "" })
	if i < 0 {
		return some, n, nil
	}
	all, err := s.script.Typed(ctx, kind, strings.TrimSpace(typed))
	for at, x := range all {
		e := entryOf(m.own[i], x)
		e.value = float64(atTop - at)
		some = append(some, e)
	}
	return some, n + len(all), err
}

// Kinds are the names of all kinds: those of Marginalia, and then those of the script.
func (s *Search) Kinds(ctx context.Context) []string {
	out := []string{}
	for _, k := range kinds {
		out = append(out, k.Name)
	}
	m := s.now(ctx)
	out = append(out, m.records...)
	for _, r := range m.own {
		out = append(out, r.Name)
	}
	return out
}

// Report tries each rule of the script once, for marginalia config. Those for very many things
// are tried with the first ones.
func (s *Search) Report(ctx context.Context) []script.Finding {
	out := []script.Finding{}
	if s.script == nil {
		return out
	}
	rules, _ := s.script.Searches(ctx)
	m := s.now(ctx)
	for _, r := range rules {
		x := script.Finding{Name: "search " + r.Name}
		for _, p := range m.problems {
			if strings.HasPrefix(p, fmt.Sprintf("search %q: ", r.Name)) {
				x.Note = p
			}
		}
		switch {
		case x.Note != "":
		case slices.Contains(m.records, r.Name):
			x.Files, x.Note = len(m.entries[r.Name]), "can be found"
		case r.Own():
			x.Files = len(m.entries[r.Name])
			x.Note = fmt.Sprintf("%d lines", x.Files)
			if r.Answer != "" {
				x.Note += ", and answers to what is typed"
				if _, err := s.script.Typed(ctx, r.Name, "a"); err != nil {
					x.Note = err.Error()
				}
			}
		case m.late[r.Name]:
			all := s.sample(ctx, r.Name)
			some, err := s.weigh(ctx, r.Name, all, true)
			x.Files, x.Note = len(some), fmt.Sprintf("of the first %d", len(all))
			if err != nil {
				x.Files, x.Note = 0, err.Error()
			}
		case r.Name == place:
			x.Files, x.Note = len(m.texts), "texts in which places are found"
		default:
			x.Files, x.Note = len(m.entries[r.Name]), "can be found"
		}
		out = append(out, x)
	}
	return out
}

// sample gives some of a kind of which there are very many.
func (s *Search) sample(ctx context.Context, kind string) []entry {
	out := []entry{}
	switch kind {
	case file:
		out = s.now(ctx).files
	case commit:
		out = s.commits()
	case symbol:
		for _, n := range s.names.Of("").In(func(string) bool { return true }) {
			if len(out) == most {
				break
			}
			out = append(out, s.symbol(n.Brief, n.About))
		}
	}
	return out[:min(most, len(out))]
}
