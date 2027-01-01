package script

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/dop251/goja"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/pkg/errors"
)

// Values are those of one thing, by the name of the field.
type Values map[string][]string

// Item is one of the records that a script finds in the texts.
type Item struct {
	Line
	Date   string  `json:"date"`
	Path   string  `json:"path"` // the text in which it is
	Rank   float64 `json:"rank"`
	Fields Values  `json:"fields"` // only its own, and not those of its text
}

// Field is the name of something that can be typed, and what has it: ticket, text or the name of
// records.
type Field struct{ Name, Of string }

// Fields gives the fields that the script has made, and Records the names of its records.
func (s *Script) Fields(ctx context.Context) []Field {
	defer s.lock(ctx)()
	out := []Field{}
	for _, f := range s.rules.Fields {
		out = append(out, Field{f.Name, f.Of})
	}
	return out
}

func (s *Script) Records(ctx context.Context) []string {
	defer s.lock(ctx)()
	out := []string{}
	for _, r := range s.rules.Records {
		out = append(out, r.Name)
	}
	return out
}

// Values gives what all tickets or all texts have by rules of their own, by path, and the mistakes. A
// ticket has the path of its index.md.
func (s *Script) Values(ctx context.Context, of string) (map[string]Values, []string) {
	out := struct {
		Values   map[string]Values `json:"values"`
		Mistakes []string          `json:"mistakes"`
	}{}
	err := s.collected(ctx, "fields", map[string]any{"of": of}, &out)
	if err != nil {
		out.Mistakes = append(out.Mistakes, errors.Wrapf(err, "the fields of %ss", of).Error())
	}
	return out.Values, out.Mistakes
}

// Items gives all records of one name, and the mistakes. A document with a mistake has none.
func (s *Script) Items(ctx context.Context, name string) ([]Item, []string) {
	out := struct {
		Items    []Item   `json:"items"`
		Mistakes []string `json:"mistakes"`
	}{}
	err := s.collected(ctx, "records", map[string]any{"name": name, "today": time.Now().Format(time.DateOnly)}, &out)
	if err != nil {
		out.Mistakes = append(out.Mistakes, errors.Wrapf(err, "records %q", name).Error())
	}
	return out.Items, out.Mistakes
}

func (s *Script) collected(ctx context.Context, what string, in, out any) error {
	defer s.lock(ctx)()
	err := s.fresh(ctx)
	if err == nil {
		err = s.rules.ask(ctx, limit, what, in, out)
		s.tired(err)
	}
	return err
}

// ---- what run.js calls. The time for it does not count for the script.

// others gives the names of the fields and records that the repository of a program has.
func (r *rules) others() (string, error) {
	out := map[string]any{"fields": []any{}, "records": []any{}}
	if s := r.theirs; s != nil {
		d := s.described()
		out["fields"], out["records"] = d.Fields, d.Records
	}
	return asJSON(out)
}

// found asks the script of the repository for the values of all tickets or texts, or for
// the records of one name. It has a runtime of its own.
func (r *rules) found(of string) (string, error) {
	out := json.RawMessage("{}")
	if r.theirs == nil {
		return string(out), nil
	}
	ctx := context.Background()
	if r.program != nil {
		ctx = r.program
	}
	err := r.theirs.collected(ctx, "whole", map[string]any{"of": of}, &out)
	return string(out), err
}

// documents gives all texts, each with a stamp: of its file, and of its tag, which is in git.
func (r *rules) documents() (string, error) {
	type stamped struct {
		text
		Stamp string `json:"stamp"`
	}
	out := []stamped{}
	r.timer.without(func() {
		w := r.project.Work()
		of, owner := map[string]text{}, owners(w)
		for _, some := range worldOf(w).Texts {
			for _, t := range some {
				of[t.Path] = t
			}
		}
		for _, f := range r.repo.Files("") {
			if _, ok := r.project.Document(f); !ok {
				continue
			}
			t, ok := of[f]
			if !ok {
				t = loose(r.project, f, owner)
			}
			out = append(out, stamped{t, r.repo.Stamp(f, "") + " " + t.Tag})
		}
	})
	return asJSON(out)
}

// matching gives the texts that fit one of these patterns.
func (r *rules) matching(patterns string) (string, error) {
	p, out := config.Patterns{}, []string{}
	if err := json.Unmarshal([]byte(patterns), &p); err != nil {
		return "", errors.Wrap(err, "patterns")
	}
	r.timer.without(func() {
		for _, f := range r.repo.Files("") {
			if _, ok := r.project.Document(f); ok && p.Place(f) >= 0 {
				out = append(out, f)
			}
		}
	})
	return asJSON(out)
}

func (r *rules) front(f string) (string, error) {
	front := map[string]any{}
	r.timer.without(func() {
		if d, _ := r.project.Document(f); d.Front != nil {
			front = d.Front
		}
	})
	return asJSON(front)
}

// text gives the whole file, so that line 12 is line 12. Of HTML, it has one line for each block.
func (r *rules) text(f string) string {
	out := ""
	r.timer.without(func() {
		if config.IsHTML(f) {
			out, _ = r.project.Plain(f)
		} else {
			out = strings.Join(r.repo.Lines(f, ""), "\n")
		}
	})
	return out
}

func (r *rules) sections(f string) (string, error) {
	out := []section{}
	r.timer.without(func() {
		if !config.IsHTML(f) {
			out = sectionsOf(r.repo.Lines(f, ""))
		}
	})
	return asJSON(out)
}

// apart gives a function a limit of its own, and its time does not count for the answer that
// needs it: what is computed once for a document, nobody has to pay for who asks first. It gives a
// text if the function took too long. A program has no limit, and its functions have none.
func (r *rules) apart(vm *goja.Runtime, f goja.Callable) (string, error) {
	if r.timer == nil {
		_, err := f(goja.Undefined())
		return "", err
	}
	var err error
	r.timer.without(func() {
		defer r.within(vm, brief)()
		_, err = f(goja.Undefined())
	})
	if late := (*goja.InterruptedError)(nil); errors.As(err, &late) && !r.ends() {
		return explained(err).Error(), nil
	}
	return "", err
}
