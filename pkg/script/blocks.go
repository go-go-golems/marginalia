package script

import (
	"regexp"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/htmltext"
)

// Block is a part of a page. A script gives data and no HTML: the page draws it.
type Block struct {
	Kind string `json:"kind"` // text, list, table, folders, section, facts, mistake, own or part

	Text   string      `json:"text,omitempty"`  // Markdown, or the message of a mistake
	Title  string      `json:"title,omitempty"` // of a section
	Blocks []Block     `json:"blocks,omitempty"`
	Facts  [][2]string `json:"facts,omitempty"`
	Head   []string    `json:"head,omitempty"` // of a table
	Body   [][]string  `json:"body,omitempty"`
	// Of an HTML text. Only the server makes these: a script has no word for them.
	Parts []htmltext.Block `json:"parts,omitempty"`
	Shelf
}

// Shelf has lines, or folders with lines in them.
type Shelf struct {
	Rows    []Line  `json:"rows,omitempty"`
	Folders []Group `json:"folders,omitempty"`
}

// Line is one that leads somewhere.
type Line struct {
	To    string `json:"to,omitempty"`
	Title string `json:"title"`
	Side  string `json:"side,omitempty"`
	About string `json:"about,omitempty"`
}

type Group struct {
	Title string `json:"title"`
	About string `json:"about,omitempty"`
	N     int    `json:"n"`
	Shelf
}

// An address of ours begins with one slash, and one elsewhere with http.
var address = regexp.MustCompile(`^(/([^/\\]|$)|https?://)`)

// safe leaves out addresses that are something else, such as javascript:. It is done here,
// because a script could change what JavaScript itself does.
func safe(blocks []Block) {
	for i := range blocks {
		blocks[i].safe()
		safe(blocks[i].Blocks)
	}
}

func (s Shelf) safe() {
	for i := range s.Rows {
		if !address.MatchString(s.Rows[i].To) {
			s.Rows[i].To = ""
		}
	}
	for i := range s.Folders {
		s.Folders[i].safe()
	}
}

// Words are all texts in which names of the source can stand.
func Words(blocks []Block) string {
	out := strings.Builder{}
	for _, b := range blocks {
		out.WriteString(b.Text + "\n" + Words(b.Blocks))
		for _, f := range b.Facts {
			out.WriteString(f[1] + "\n")
		}
		for _, r := range b.Body {
			out.WriteString(strings.Join(r, "\n") + "\n")
		}
		for _, p := range b.Parts {
			out.WriteString(p.Text + "\n")
		}
		b.words(&out)
	}
	return out.String()
}

func (s Shelf) words(out *strings.Builder) {
	for _, r := range s.Rows {
		out.WriteString(r.About + "\n")
	}
	for _, f := range s.Folders {
		out.WriteString(f.About + "\n")
		f.words(out)
	}
}
