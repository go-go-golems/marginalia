package script

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names"
)

// Finding tells about one thing that the script describes, for marginalia config.
type Finding struct {
	Name, Value string
	Files       int // how many entries or files it is about
	Note        string
}

// Report runs each rule once, and says what comes out, or what is wrong.
func (s *Script) Report(ctx context.Context) []Finding {
	out := s.packed()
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
	out = append(out, s.known(ctx)...)
	out = append(out, s.viewed(ctx)...)
	out = append(out, s.linked(ctx)...)
	if s.described().Chooses {
		out = append(out, s.chosen(ctx))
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

// packed tells which packs count, and which of their words do not.
func (s *Script) packed() []Finding {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Finding{}
	for _, p := range s.rules.Packs {
		note := []string{}
		if s.rules.unasked {
			note = append(note, "because there are tickets and no script. Without it: packs: [] in "+config.Name)
		}
		for _, w := range p.Replaced {
			note = append(note, w+" takes the place of its own")
		}
		out = append(out, Finding{"pack " + p.Name, strings.Join(p.Parts, ", "), 0, strings.Join(note, "\n")})
	}
	return out
}

func (s *Script) described() description {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rules.description
}

// known counts the records, and tells the values of each field. There can be a mistake for each text:
// the first ones are enough to correct a rule.
func (s *Script) known(ctx context.Context) []Finding {
	const some = 3
	out, d := []Finding{}, s.described()
	note := func(wrong []string, rule, fine string) string {
		wrong = slices.DeleteFunc(slices.Clone(wrong), func(x string) bool { return !strings.HasPrefix(x, rule) })
		if len(wrong) == 0 {
			return fine
		}
		if more := len(wrong) - some; more > 0 {
			wrong = append(wrong[:some], fmt.Sprintf("and %d more", more))
		}
		return strings.Join(wrong, "\n")
	}
	values, problems := map[string][]Values{}, map[string][]string{}
	for _, r := range d.Records {
		all, wrong := s.Items(ctx, r.Name)
		texts := map[string]bool{}
		for _, x := range all {
			texts[x.Path], values[r.Name] = true, append(values[r.Name], x.Fields)
		}
		problems[r.Name] = wrong
		out = append(out, Finding{"records " + r.Name, r.Files.String(), len(all),
			note(wrong, fmt.Sprintf("records %q", r.Name), fmt.Sprintf("in %d texts", len(texts)))})
	}
	for _, f := range d.Fields {
		if _, ok := problems[f.Of]; !ok {
			all, wrong := s.Values(ctx, f.Of)
			values[f.Of], problems[f.Of] = slices.Collect(maps.Values(all)), wrong
		}
		n, things := map[string]int{}, 0
		for _, v := range values[f.Of] {
			if len(v[f.Name]) > 0 {
				things++
			}
			for _, x := range v[f.Name] {
				n[x]++
			}
		}
		names := slices.SortedFunc(maps.Keys(n), func(a, b string) int { return cmp.Or(n[b]-n[a], strings.Compare(a, b)) })
		first := []string{}
		for _, x := range names[:min(len(names), 2*some)] {
			first = append(first, fmt.Sprintf("%s (%d)", x, n[x]))
		}
		fine := "nothing has a value"
		if len(names) > 0 {
			what := "values"
			if len(names) == 1 {
				what = "value"
			}
			fine = fmt.Sprintf("%d %s: %s", len(names), what, strings.Join(first, ", "))
		}
		out = append(out, Finding{"field " + f.Name, "of " + f.Of, things, note(problems[f.Of], fmt.Sprintf("field %q", f.Name), fine)})
	}
	return out
}

// viewed counts the documents of each view, and tries it with all of them until there is
// a mistake.
func (s *Script) viewed(ctx context.Context) []Finding {
	out := []Finding{}
	for i, v := range s.described().Views {
		n, sections, problem := 0, 0, ""
		for _, f := range s.repo.Files("") {
			if _, ok := s.project.Document(f); !ok || s.rules.view(f) != i {
				continue
			}
			n++
			if problem == "" {
				own := s.View(ctx, f, s.repo.Lines(f, ""))
				problem = strings.Join(own.Problems, "\n")
				for _, b := range own.Head {
					if b.Kind == "mistake" {
						problem = b.Text
					}
				}
				sections += len(own.Sections)
			}
		}
		note := fmt.Sprintf("its rules fit %d sections", sections)
		if problem != "" {
			note = problem
		}
		out = append(out, Finding{"view " + v.Name, v.Files.String(), n, note})
	}
	return out
}

// chosen compares what words mean by the rule of the script and without it. Only the
// names that patterns find are known here: no compiler has read the source.
func (s *Script) chosen(ctx context.Context) Finding {
	texts, other, none, problem := 0, 0, 0, ""
	x := s.rules.names.Of("")
	for _, f := range s.repo.Files("") {
		if _, ok := s.project.Document(f); !ok || problem != "" {
			continue
		}
		all, differs := s.repo.Read(f, ""), false
		own := x.Meaning(all, func(words map[string][]names.Brief) map[string]names.Brief {
			out, err := s.Choose(ctx, all, words)
			if err != nil {
				problem = f + ": " + err.Error()
			}
			return out
		})
		for w, b := range x.Meaning(all, nil) {
			switch is, ok := own[w]; {
			case !ok:
				none, differs = none+1, true
			case is.ID != b.ID:
				other, differs = other+1, true
			}
		}
		if differs {
			texts++
		}
	}
	if problem == "" {
		problem = fmt.Sprintf("%d words lead to another symbol than without it, %d nowhere", other, none)
	}
	return Finding{"choose", "", texts, problem}
}

// linked counts in how many texts each link stands.
func (s *Script) linked(ctx context.Context) []Finding {
	rules := s.described().Links
	texts, words, wrong := make([]int, len(rules)), make([]map[string]bool, len(rules)), []string{}
	for _, f := range s.repo.Files("") {
		if _, ok := s.project.Document(f); !ok || len(rules) == 0 {
			continue
		}
		own := s.Links(ctx, f, s.repo.Read(f, ""))
		for _, x := range own.Problems {
			if !slices.Contains(wrong, x) {
				wrong = append(wrong, x)
			}
		}
		for i, l := range rules {
			n := 0
			for w, to := range own.To {
				if to.Rule != l.Name {
					continue
				}
				if words[i] == nil {
					words[i] = map[string]bool{}
				}
				words[i][w], n = true, n+1
			}
			if n > 0 {
				texts[i]++
			}
		}
	}
	out := []Finding{}
	for i, l := range rules {
		note := []string{fmt.Sprintf("%d different words lead somewhere", len(words[i]))}
		for _, x := range wrong {
			if strings.HasPrefix(x, "links: ") || strings.HasPrefix(x, fmt.Sprintf("link %q: ", l.Name)) {
				note = append(note, x)
			}
		}
		out = append(out, Finding{"link " + l.Name, l.written(), texts[i], strings.Join(note, "\n")})
	}
	return out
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
