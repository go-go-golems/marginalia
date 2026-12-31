package script

import (
	"path"

	"github.com/go-go-golems/marginalia/pkg/project"
)

// ---- what the rules get. Each kind of entry is a structure of its own: the names of its
// fields are what an author writes, and help javascript lists them.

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
	Path       string `json:"path"`
	Title      string `json:"title"`
	About      string `json:"about"`
	Date       string `json:"date"`
	Tag        string `json:"tag"`
	Words      int    `json:"words"`
	Collection string `json:"collection"`
	Ticket     string `json:"ticket"` // here its path. A rule gets the ticket itself, or null
}

// file is one in the list at the left.
type file struct {
	Path   string         `json:"path"`
	Name   string         `json:"name"`
	Title  string         `json:"title"`
	Front  map[string]any `json:"front"`
	Ticket string         `json:"ticket"` // as in text
}

type world struct {
	Tickets []ticket          `json:"tickets"`
	Texts   map[string][]text `json:"texts"` // of each collection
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

func worldOf(w project.Work) world {
	out, owner := world{[]ticket{}, map[string][]text{}}, owners(w)
	for _, t := range w.Tickets {
		out.Tickets = append(out.Tickets, ticketOf(t))
	}
	for _, c := range w.Collections {
		some := []text{}
		for _, t := range c.Texts {
			some = append(some, text{t.Path, t.Title, t.About, t.Date, t.Tag, t.Words, c.Name, owner(t.Path)})
		}
		out.Texts[c.Name] = some
	}
	return out
}

// owners tells for a file in whose folder it lies: it gives the path of that ticket, or "".
func owners(w project.Work) func(file string) string {
	at := map[string]string{}
	for _, t := range w.Tickets {
		at[t.Base] = t.Index
	}
	return func(file string) string {
		for d := path.Dir(file); d != "."; d = path.Dir(d) {
			if t, ok := at[d+"/"]; ok {
				return t
			}
		}
		return ""
	}
}
