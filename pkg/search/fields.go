package search

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/script"
)

const (
	help    = "field" // the kind of lines that help with typing
	choices = 12      // values are shown of a field
	shown   = 3       // mistakes of one rule

	// The rank of a record. There are many, and a text with the same title comes first.
	asRecord = 0.8
)

// values are those of an entry, by the name of the field. What belongs to a ticket or to a text has
// its values, too, and then the name is not in own.
type values struct {
	of  map[string][]string
	own map[string]bool
}

// below gives these values, and for names without one those of what the entry belongs to.
func below(own script.Values, above values) values {
	out := values{maps.Clone(above.of), map[string]bool{}}
	if out.of == nil {
		out.of = map[string][]string{}
	}
	for name, some := range own {
		if len(some) > 0 {
			out.of[name], out.own[name] = some, true
		}
	}
	return out
}

// known is what there is of one field.
type known struct {
	kinds  []string        // of the entries that have it themselves
	values map[string]bool // as they are written
}

// having collects the fields: those of Marginalia, and those of the script.
type having struct {
	m       *made
	said    map[script.Field]bool // what the script says takes the place of ours
	tickets map[string]values     // by the path of index.md
	texts   map[string]script.Values
}

func (s *Search) having(ctx context.Context, m *made, w project.Work) *having {
	h := &having{m: m, said: map[script.Field]bool{}, tickets: map[string]values{}}
	m.fields = map[string]*known{}
	if len(w.Tickets) > 0 {
		for _, name := range []string{"status", "topic", "ticket"} {
			h.has(name, ticket)
		}
	}
	if len(w.Collections) > 0 {
		h.has("collection", text)
	}
	own := map[string]script.Values{}
	if s.script != nil {
		of := map[string]bool{}
		for _, f := range s.script.Fields(ctx) {
			h.has(f.Name, f.Of)
			h.said[f], of[f.Of] = true, true
		}
		var wrong []string
		if of[ticket] {
			own, wrong = s.script.Values(ctx, ticket)
			h.wrong(wrong)
		}
		if of[text] {
			h.texts, wrong = s.script.Values(ctx, text)
			h.wrong(wrong)
		}
	}
	for _, t := range w.Tickets {
		ours := script.Values{"status": some(t.Status), "topic": t.Topics, "ticket": some(t.ID)}
		h.tickets[t.Index] = below(h.with(ours, own[t.Index], ticket), values{})
	}
	return h
}

func some(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

// with gives our values and those of the script.
func (h *having) with(ours, theirs script.Values, of string) script.Values {
	for name := range ours {
		if h.said[script.Field{Name: name, Of: of}] {
			delete(ours, name)
		}
	}
	maps.Copy(ours, theirs)
	return ours
}

func (h *having) has(name, kind string) {
	k := h.m.fields[name]
	if k == nil {
		k = &known{values: map[string]bool{}}
		h.m.fields[name] = k
	}
	if !slices.Contains(k.kinds, kind) {
		k.kinds = append(k.kinds, kind)
	}
}

// wrong keeps some mistakes of each rule: there can be one for each text.
func (h *having) wrong(all []string) {
	n := map[string]int{}
	for _, x := range all {
		rule, _, _ := strings.Cut(x, ":")
		rule, _, _ = strings.Cut(rule, ",")
		if n[rule]++; n[rule] <= shown {
			h.m.problems = append(h.m.problems, x)
		}
	}
}

// text gives the values of a text, which can lie in the folder of a ticket.
func (h *having) text(path, collection, ticket string) values {
	return below(h.with(script.Values{"collection": some(collection)}, h.texts[path], text), h.tickets[ticket])
}

// records adds what the script finds inside of the texts.
func (s *Search) records(ctx context.Context, m *made, above map[string]values) {
	m.records = s.script.Records(ctx)
	h := having{m: m}
	for _, name := range m.records {
		all, wrong := s.script.Items(ctx, name)
		h.wrong(wrong)
		for _, x := range all {
			m.entries[name] = append(m.entries[name], entry{
				Hit:  Hit{Kind: name, To: x.To, Title: clean.Replace(x.Title), Side: x.Side, About: x.About},
				date: x.Date, key: x.To, rank: x.Rank * asRecord, values: below(x.Fields, above[x.Path]),
				fields: slices.Concat(fields(asName, x.Title), fields(asMore, x.Side), fields(asAbout, x.About)),
			})
		}
	}
}

// without says whether nothing of a kind has any field.
func (m *made) without(kind string) bool {
	switch kind {
	case ticket, text, file, place, help:
		return false
	}
	return !slices.Contains(m.records, kind)
}

// learn remembers the values that there are.
func (m *made) learn(all ...[]entry) {
	for _, some := range all {
		for _, e := range some {
			for name := range e.values.own {
				if k := m.fields[name]; k != nil {
					for _, v := range e.values.of[name] {
						k.values[v] = true
					}
				}
			}
		}
	}
}

// fits is a condition with the values that fit it.
type fits struct {
	want
	values map[string]bool
}

// meaning says which values a condition means: the one that was typed, or else each in which a word
// begins like it.
func (m *made) meaning(w want) fits {
	out := fits{w, map[string]bool{}}
	for v := range m.fields[w.name].values {
		if strings.EqualFold(v, w.value) {
			out.values[v] = true
		}
	}
	if len(out.values) == 0 {
		for v := range m.fields[w.name].values {
			if w.value == "" || fields(1, v)[0].worth(w.value) >= inWord {
				out.values[v] = true
			}
		}
	}
	return out
}

func (e entry) fits(all []fits) bool {
	for _, f := range all {
		if !slices.ContainsFunc(e.values.of[f.name], func(v string) bool { return f.values[v] }) {
			return false
		}
	}
	return true
}

// helps gives lines for typing: the names of fields that begin like the last word, or the values for
// the condition at the end. Each has the number of things that fit the other conditions.
func (m *made) helps(t typed, all []fits) []entry {
	count := func(name string, others []fits) ([]string, map[string]int, []string) {
		n, things := map[string]int{}, 0
		k := m.fields[name]
		for _, kind := range k.kinds {
			for _, e := range m.entries[kind] {
				if !e.values.own[name] || !e.fits(others) {
					continue
				}
				things++
				for _, v := range e.values.of[name] {
					n[v]++
				}
			}
		}
		names := slices.SortedFunc(maps.Keys(n), func(a, b string) int { return cmp.Or(cmp.Compare(n[b], n[a]), cmp.Compare(a, b)) })
		kinds := []string{}
		for _, kind := range k.kinds {
			kinds = append(kinds, cmp.Or(map[string]string{ticket: "tickets", text: "texts"}[kind], kind))
		}
		return names, n, kinds
	}
	out := []entry{}
	line := func(title, side, fill string, value float64) {
		out = append(out, entry{Hit: Hit{Kind: help, Title: title, Side: side, Fill: fill}, value: value, rank: 1})
	}
	if t.open >= 0 {
		w := t.wants[t.open]
		others := slices.Delete(slices.Clone(all), t.open, t.open+1)
		names, n, what := count(w.name, others)
		top := float64(atTop)
		if slices.ContainsFunc(names, func(v string) bool { return strings.EqualFold(v, w.value) }) {
			top = 0 // it is typed to its end: others come after what was found
		}
		for i, v := range names {
			if w.value != "" && (strings.EqualFold(v, w.value) || fields(1, v)[0].worth(w.value) < inWord) {
				continue
			}
			line(v, number(n[v], what), t.before+w.name+":"+written(v)+" ", top+1/float64(i+2))
		}
		return out
	}
	if len([]rune(t.ends)) < 2 {
		return out
	}
	for _, name := range slices.Sorted(maps.Keys(m.fields)) {
		if !strings.HasPrefix(name, t.ends) {
			continue
		}
		names, n, _ := count(name, all)
		if len(names) == 0 {
			continue
		}
		some := []string{}
		for _, v := range names[:min(shown, len(names))] {
			some = append(some, fmt.Sprintf("%s %d", v, n[v]))
		}
		side := strings.Join(some, ", ")
		if len(names) > shown {
			side += " …"
		}
		value := 0.61       // just above what has the word further behind
		if name == t.ends { // after the page "Tickets", and before the many texts called tasks.md
			value = 0.75
		}
		line(name+":", side, t.before+name+":", value)
	}
	return out
}

// number writes "1 ticket or text" and "2 tickets and texts". The names of records stay as they are.
func number(n int, what []string) string {
	if n != 1 {
		return fmt.Sprintf("%d %s", n, strings.Join(what, " and "))
	}
	one := strings.NewReplacer("tickets", ticket, "texts", text)
	return "1 " + one.Replace(strings.Join(what, " or "))
}
