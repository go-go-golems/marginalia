package script

import (
	"context"
	"path"
	"slices"
	"time"

	"github.com/go-go-golems/marginalia/pkg/project"
)

// ---- what a card can be about, besides tickets and texts. The names of the fields are
// what an author writes.

type Symbol struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Path  string `json:"path"`
	Line  int    `json:"line"`
	About string `json:"about"` // the comment above it
}

// Word is one of the glossary.
type Word struct {
	Word  string `json:"word"`
	About string `json:"about"`
	URL   string `json:"url"`
	From  string `json:"from"`
}

type Commit struct {
	ID      string `json:"id"`
	Subject string `json:"subject"`
	Date    string `json:"date"`
	About   string `json:"about"` // the rest of its message
	Files   int    `json:"files"` // how many it changed
}

// Rest is a link on which the pointer rests.
type Rest struct {
	Kind  string   // of what it leads to: symbol, word, file, text, ticket or commit; or ""
	Path  string   // of a file, a text or the index.md of a ticket
	Lines []string // of a text
	Thing any      // a Symbol, a Word or a Commit
	From  string   // the text with the link, or ""
	// if a rule of the script has made the link:
	Rule, Word, To string
}

// Cards are the names for which the script has cards.
func (s *Script) Cards(ctx context.Context) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.renew(ctx)
	out := []string{}
	for _, c := range s.rules.Cards {
		if !slices.Contains(out, c.Name) {
			out = append(out, c.Name)
		}
	}
	return out
}

// Card gives what the script shows for a link, or nil if it has no card for it. A block of
// the kind "own" is the place of what Marginalia shows by itself.
func (s *Script) Card(ctx context.Context, l Rest) ([]Block, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.fresh(ctx); err != nil || len(s.rules.Cards) == 0 {
		return nil, err
	}
	view := ""
	switch l.Kind {
	case "text":
		if n := s.rules.view(l.Path); n >= 0 {
			view = s.rules.Views[n].Name
		}
		l.Thing = documentOf(s.project, l.Path, l.Lines)
	case "file":
		l.Thing = fileOf(s.project, l.Path, owners(s.project.Work()))
	}
	var out []Block
	err := s.rules.ask(ctx, brief, "card", map[string]any{"kind": l.Kind, "path": l.Path, "view": view, "thing": l.Thing, "from": l.From,
		"rule": l.Rule, "word": l.Word, "to": l.To, "today": time.Now().Format(time.DateOnly)}, &out)
	safe(out)
	return out, err
}

// textOf is for a text that can be outside of all collections, such as a document of a
// ticket.
func textOf(p *project.Project, f string, owner func(string) string) text {
	for _, c := range p.Work().Collections {
		for _, t := range c.Texts {
			if t.Path == f {
				return text{t.Path, t.Title, t.About, t.Date, t.Tag, t.Words, c.Name, owner(f)}
			}
		}
	}
	return loose(p, f, owner)
}

// loose is a text that no collection has.
func loose(p *project.Project, f string, owner func(string) string) text {
	d, _ := p.Document(f)
	return text{Path: f, Title: d.Title, About: d.About, Date: d.Date, Words: d.Words, Ticket: owner(f)}
}

func fileOf(p *project.Project, f string, owner func(string) string) file {
	x := file{Path: f, Name: path.Base(f), Front: map[string]any{}, Ticket: owner(f)}
	if d, ok := p.Document(f); ok {
		x.Title, x.Front = d.Title, d.Front
	}
	return x
}
