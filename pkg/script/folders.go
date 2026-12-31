package script

import (
	"context"
	"path"

	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/pkg/errors"
)

// Folders is a list of entries, either as they are or divided into folders. An entry is
// a path: that of a text, or of the index.md of a ticket, because two tickets can have
// one name.
type Folders struct {
	Error   string   `json:"error,omitempty"` // then List has all of them
	Folders []Folder `json:"folders,omitempty"`
	List    []string `json:"list,omitempty"`
}

type Folder struct {
	Title string `json:"title"`
	About string `json:"about,omitempty"`
	To    string `json:"to"` // its address
	N     int    `json:"n"`  // how many entries
	Folders
}

// Count says how many folders there are, on all levels.
func (f Folders) Count() int {
	n := len(f.Folders)
	for _, x := range f.Folders {
		n += x.Count()
	}
	return n
}

type ticket struct {
	Path   string   `json:"path"`
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Status string   `json:"status"`
	Date   string   `json:"date"`
	Topics []string `json:"topics"`
	About  string   `json:"about"`
	Open   int      `json:"open"` // tasks
	Done   int      `json:"done"`
}

type text struct {
	Path   string  `json:"path"`
	Title  string  `json:"title"`
	About  string  `json:"about"`
	Date   string  `json:"date"`
	Tag    string  `json:"tag"`
	Words  int     `json:"words"`
	Ticket *ticket `json:"ticket"` // the one in whose folder it is, or null
}

func ticketOf(t project.Ticket) ticket {
	out := ticket{Path: t.Index, ID: t.ID, Title: t.Title, Status: t.Status, Date: t.Date, Topics: t.Topics, About: t.About}
	for _, x := range t.Tasks {
		if x.Done {
			out.Done++
		} else {
			out.Open++
		}
	}
	return out
}

// Folders gives the lists that the script describes, by the address of their page:
// /tickets, or that of the collection. They are computed once after a change.
func (s *Script) Folders(ctx context.Context) map[string]Folders {
	return s.folders.Get(s.repo, func() map[string]Folders {
		// others get this result, too, when the one who asked has gone
		return s.divided(context.WithoutCancel(ctx), s.project.Work())
	})
}

func (s *Script) divided(ctx context.Context, w project.Work) map[string]Folders {
	out := map[string]Folders{}
	tickets, byBase := []any{}, map[string]*ticket{}
	for _, t := range w.Tickets {
		x := ticketOf(t)
		tickets, byBase[t.Base] = append(tickets, x), &x
	}
	for i, l := range s.lists {
		if l.Of == "tickets" {
			out["/tickets"] = s.divide(ctx, i, "/tickets", tickets)
			continue
		}
		for _, c := range w.Collections {
			if c.Name != l.Name {
				continue
			}
			texts := []any{}
			for _, t := range c.Texts {
				x := text{Path: t.Path, Title: t.Title, About: t.About, Date: t.Date, Tag: t.Tag, Words: t.Words}
				for d := path.Dir(t.Path); d != "." && x.Ticket == nil; d = path.Dir(d) {
					x.Ticket = byBase[d+"/"]
				}
				texts = append(texts, x)
			}
			out[c.Address] = s.divide(ctx, i, c.Below, texts)
		}
	}
	return out
}

// divide asks for one list. If a rule in it fails, the list is there without folders.
func (s *Script) divide(ctx context.Context, i int, address string, entries []any) Folders {
	out := Folders{}
	err := s.ask(ctx, "folders", map[string]any{"n": i, "address": address, "entries": entries}, &out)
	if err == nil && out.Error != "" {
		err = errors.New(out.Error)
	}
	if err == nil {
		return out
	}
	log.Warn().Err(err).Str("list", address).Msg("this list has no folders")
	out = Folders{Error: err.Error()}
	for _, x := range entries {
		switch x := x.(type) {
		case ticket:
			out.List = append(out.List, x.Path)
		case text:
			out.List = append(out.List, x.Path)
		}
	}
	return out
}
