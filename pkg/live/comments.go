package live

import (
	"context"
	"encoding/json"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/pkg/errors"
)

// comment is one as a script gets it. What it is on can be missing: then the value is null.
type comment struct {
	ID       string    `json:"id"`
	State    string    `json:"state"`
	Path     *string   `json:"path"`
	Line     *int      `json:"line"` // where the lines are now
	End      *int      `json:"end"`
	Exact    bool      `json:"exact"` // whether they are as they were
	Quote    []string  `json:"quote"` // as they were
	Selected *string   `json:"selected"`
	URL      *string   `json:"url"`
	Title    *string   `json:"title"`
	Text     string    `json:"text"` // of the last message
	Name     *string   `json:"name"` // of who has written it
	When     string    `json:"when"`
	Messages []message `json:"messages"`
}

type message struct {
	By   string  `json:"by"` // reader or llm
	Name *string `json:"name"`
	Text string  `json:"text"`
	When string  `json:"when"`
	Ask  bool    `json:"ask"` // whether it is for the LLM
}

type onOne struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func (p *program) comment(t *comments.Thread) comment {
	c := comment{ID: t.ID, State: t.State(), Path: t.Path, Line: t.Line, End: t.End, Exact: true, Quote: append([]string{}, t.Quote...),
		Selected: t.Sel, URL: t.URL, Title: t.Title, Messages: []message{}}
	if t.Line != nil && t.Path != nil && p.repo.Known(*t.Path, "") {
		first, last, exact := t.Locate(p.repo.Lines(*t.Path, ""))
		c.Line, c.End, c.Exact = &first, &last, exact
	}
	for _, m := range t.Messages {
		by := "reader"
		if m.Author != comments.Reader {
			by = "llm"
		}
		when := time.UnixMilli(int64(m.TS * 1000)).Format(time.RFC3339)
		c.Messages = append(c.Messages, message{by, m.Name, m.Text, when, m.Ask})
		c.Text, c.Name, c.When = m.Text, m.Name, when
	}
	return c
}

func (p *program) comments(all []comments.Thread) []comment {
	out := []comment{}
	for i := range all {
		out = append(out, p.comment(&all[i]))
	}
	return out
}

func (p *program) one(id string) (any, error) {
	t, err := p.store.Thread(p.run.Context(), id)
	if err != nil {
		return nil, err
	}
	if t == nil || t.Kind != comments.Comment {
		return nil, errors.Errorf("there is no comment %q", id)
	}
	return p.comment(t), nil
}

// after changes a comment, and gives it as it is then.
func (p *program) after(id string, change func() error) (any, error) {
	if _, err := p.one(id); err != nil {
		return nil, err
	}
	if err := change(); err != nil {
		return nil, err
	}
	return p.one(id)
}

func (p *program) all(q struct {
	State string `json:"state"`
	Path  string `json:"path"`
}) (any, error) {
	if q.State != "" && !slices.Contains(comments.States, q.State) {
		return nil, errors.Errorf("%q is not a state of a comment. There are: %s", q.State, strings.Join(comments.States, ", "))
	}
	all, err := p.store.Threads(p.run.Context(), comments.Comment)
	some := all[:0]
	for _, t := range all {
		if (q.State == "" || q.State == t.State()) && (q.Path == "" || t.Path != nil && *t.Path == q.Path) {
			some = append(some, t)
		}
	}
	return p.comments(some), err
}

// several is one text, or a list of them.
type several []string

func (s *several) UnmarshalJSON(b []byte) error {
	one := ""
	if json.Unmarshal(b, &one) == nil {
		*s = several{one}
		return nil
	}
	return json.Unmarshal(b, (*[]string)(s))
}

// wait gives an empty list when the seconds are over. within has folders, or patterns.
func (p *program) wait(q struct {
	Seconds *float64 `json:"seconds"`
	Within  several  `json:"within"`
}) (any, error) {
	if len(p.on) > 0 || p.serve != nil {
		return nil, errors.New(`comments.wait() would hold up on("comment", …) and serve(): use one or the other`)
	}
	ctx := p.run.Context()
	if q.Seconds != nil {
		c, stop := context.WithTimeout(ctx, time.Duration(*q.Seconds*float64(time.Second)))
		defer stop()
		ctx = c
	}
	for _, w := range q.Within {
		if !doublestar.ValidatePattern(w) {
			return nil, errors.Errorf("%q is neither a folder nor a pattern for files", w)
		}
	}
	all, err := p.store.Wait(ctx, func(t *comments.Thread) bool { return q.Within.have(t.Path) })
	if err != nil && ctx.Err() != nil && p.run.Context().Err() == nil {
		err = nil // the time is over
	}
	return p.comments(all), err
}

func (s several) have(file *string) bool {
	if len(s) == 0 {
		return true
	}
	if file == nil {
		return false
	}
	for _, w := range s {
		if ok, _ := doublestar.Match(w, *file); ok || strings.HasPrefix(*file, path.Clean(w)+"/") {
			return true
		}
	}
	return false
}

func (p *program) ask(q struct {
	Path        string `json:"path"`
	First, Last int
	Text        string `json:"text"`
}) (any, error) {
	if !p.repo.Known(q.Path, "") {
		return nil, errors.Errorf("there is no file %q in the repository", q.Path)
	}
	lines := p.repo.Lines(q.Path, "")
	if q.First < 1 || q.Last < q.First || q.Last > len(lines) {
		return nil, errors.Errorf("%s has no lines %d to %d", q.Path, q.First, q.Last)
	}
	id, err := p.store.NewThread(p.run.Context(), comments.Comment, comments.Place{
		Path: q.Path, Line: q.First, End: q.Last, Lines: lines, Commit: p.repo.Head(),
	}, comments.Draft{Text: q.Text, Author: comments.LLM, Ask: true})
	if err != nil {
		return nil, err
	}
	return p.one(id)
}
