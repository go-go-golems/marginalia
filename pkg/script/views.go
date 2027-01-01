package script

import (
	"context"
	"path"
	"strings"
	"time"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/links"
	"github.com/go-go-golems/marginalia/pkg/project"
)

type viewRule struct {
	Name  string          `json:"name"`
	Files config.Patterns `json:"files"`
	At    string          `json:"at"`
}

// View says how a document is shown. It does not change the text: comments remember its
// lines.
type View struct {
	Name     string        `json:"name"`
	Head     []Block       `json:"head"`            // above the text; null is as usual
	Order    []int         `json:"order,omitempty"` // the first lines of all sections, if some changed places
	Sections map[int]Shown `json:"sections"`        // by their first line
	Problems []string      `json:"problems,omitempty"`
}

type Shown struct {
	Fold  bool   `json:"fold,omitempty"` // closed at first
	Hide  bool   `json:"hide,omitempty"`
	About string `json:"about,omitempty"` // below its title
}

// Words are the texts of the view, for looking up what names in them mean.
func (v *View) Words() string {
	out := strings.Builder{}
	out.WriteString(Words(v.Head))
	for _, s := range v.Sections {
		out.WriteString(s.About + "\n")
	}
	return out.String()
}

// what a rule of a view gets
type document struct {
	text
	Name     string         `json:"name"`
	Front    map[string]any `json:"front"`
	Sections []section      `json:"sections"`
}

type section struct {
	Title string `json:"title"`
	Level int    `json:"level"`
	Line  int    `json:"line"`
	Words int    `json:"words"`
	Text  string `json:"text"` // below the title, with all sections inside of it
}

// documentOf is the text f with its metadata and its sections. lines are those of the file.
func documentOf(p *project.Project, f string, lines []string) document {
	d, _ := p.Document(f)
	out := document{textOf(p, f, owners(p.Work())), path.Base(f), d.Front, []section{}}
	if out.Front == nil {
		out.Front = map[string]any{}
	}
	if config.IsHTML(f) {
		return out
	}
	out.Sections = sectionsOf(lines)
	return out
}

func sectionsOf(lines []string) []section {
	out := []section{}
	for _, x := range links.Sections(lines) {
		text := strings.Join(lines[x.First:x.End], "\n")
		out = append(out, section{x.Title, x.Level, x.First, len(strings.Fields(text)), text})
	}
	return out
}

// view gives the number of the first view for a file, or -1.
func (r *rules) view(f string) int {
	for i, v := range r.Views {
		if v.Files.Place(f) >= 0 {
			return i
		}
	}
	return -1
}

// View asks the first view that fits the file f, whose lines these are. It is nil if none
// does.
func (s *Script) View(ctx context.Context, f string, lines []string) *View {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.fresh(ctx)
	n := s.rules.view(f)
	if n < 0 {
		return nil
	}
	out := &View{Name: s.rules.Views[n].Name}
	if err == nil {
		err = s.rules.ask(ctx, brief, "view", map[string]any{"n": n, "doc": documentOf(s.project, f, lines), "today": time.Now().Format(time.DateOnly)}, out)
	}
	if err != nil {
		out.Problems = append(out.Problems, "view \""+out.Name+"\": "+err.Error())
	}
	safe(out.Head)
	return out
}
