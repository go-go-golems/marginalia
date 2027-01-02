package server

import (
	"context"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/go-go-golems/marginalia/pkg/studio"
)

// ---- an art direction studio, if the repository has one. It is only shown: nothing
// here starts an artist, because anybody in the network may ask.

const (
	newest = 14 // rounds of all works on the page "Now"
	shots  = 6  // pictures of each of them
)

// now gives the studio as it is, or an empty one.
func (s *Server) now(ctx context.Context) (*studio.All, error) {
	if s.studio == nil {
		return &studio.All{}, nil
	}
	return s.studio.Now(ctx)
}

// find gives what an address of the studio is, or nil.
func (s *Server) find(ctx context.Context, address string) (*studio.Thing, error) {
	if s.studio == nil || address == "" {
		return nil, nil //nolint:nilnil // there is none, and that is no error
	}
	a, err := s.now(ctx)
	if err != nil {
		return nil, err
	}
	return a.Find(address), nil
}

func (s *Server) thingSubject(t *studio.Thing) subject {
	switch {
	case t.Picture != nil:
		return subject{picture: func() ([]byte, error) { return s.studio.Bytes(t.Picture.File) }}
	case t.Paper != nil:
		return subject{lines: func() []string { return repo.Split(t.Paper.Body) }}
	}
	return subject{}
}

// a card says about a work what one wants to know at first
type card struct {
	studio.Head
	N        int             `json:"n"` // the last round
	Pictures int             `json:"pictures"`
	Last     *studio.Picture `json:"last"`
	Words    string          `json:"words"`   // the artist's last ones
	Verdict  string          `json:"verdict"` // the art director's last one
	Open     int             `json:"open"`    // comments
}

func cardOf(w *studio.Work) card {
	c := card{Head: w.Head}
	for _, r := range w.Rounds {
		if r.N != nil {
			c.N = max(c.N, *r.N)
		}
		for _, words := range []string{r.Note, r.Next} {
			if words != "" {
				c.Words = words
			}
		}
		if r.Verdict != "" {
			c.Verdict = r.Verdict
		}
		for _, p := range r.Pictures {
			c.Pictures++
			if !p.Sheet || c.Last == nil { // a sheet is too small on a card
				c.Last = p
			}
		}
	}
	if n := len(w.Decisions); n > 0 && w.Decisions[n-1].Text != "" {
		c.Verdict = w.Decisions[n-1].Text
	}
	return c
}

// a round among those of all works
type latest struct {
	Work  string `json:"work"`
	Title string `json:"title"`
	*studio.Round
	More int `json:"more"` // pictures that are left out
}

func latestOf(works []*studio.Work) []latest {
	out := []latest{}
	for _, w := range works {
		for _, r := range w.Rounds {
			out = append(out, latest{Work: w.ID, Title: w.Title, Round: r})
		}
	}
	slices.SortStableFunc(out, func(a, b latest) int { return int(b.At - a.At) })
	out = out[:min(newest, len(out))]
	for i := range out {
		r, some := *out[i].Round, []*studio.Picture{} // a copy: the studio's own is not ours to change
		for _, p := range r.Pictures {
			if !p.Sheet {
				some = append(some, p)
			}
		}
		if len(some) == 0 {
			some = append(some, r.Pictures...)
		}
		if len(some) > shots {
			out[i].More, some = len(some)-shots, some[:shots]
		}
		r.Pictures = some
		out[i].Round = &r
	}
	return out
}

func (s *Server) getStudio(r *http.Request, who asker) (any, error) {
	a, err := s.now(r.Context())
	if err != nil {
		return nil, err
	}
	ts, err := s.visible(r.Context(), who)
	if err != nil {
		return nil, err
	}
	open := map[string]int{}
	for _, t := range ts {
		if t.URL != nil && t.Kind == comments.Comment && !t.Resolved {
			open[studio.WorkOf(*t.URL)]++
		}
	}
	cards := []card{}
	for _, w := range a.Works {
		c := cardOf(w)
		c.Open = open[w.ID]
		cards = append(cards, c)
	}
	return struct {
		There    bool             `json:"there"`
		Changed  int64            `json:"changed"`
		Works    []card           `json:"works"`
		Latest   []latest         `json:"latest"`
		Projects []studio.Project `json:"projects"`
		Tasks    []studio.Task    `json:"tasks"`
		Personas []studio.Persona `json:"personas"`
		Chapters []studio.Chapter `json:"chapters"`
		Events   []studio.Event   `json:"events"`
	}{a.There, a.Changed, cards, latestOf(a.Works), some(a.Projects), some(a.Tasks), some(a.Personas),
		some(a.Chapters), some(a.Events)}, nil
}

// some: an empty list and not null
func some[T any](list []T) []T { return append([]T{}, list...) }

var noWork = wrong(http.StatusNotFound, "There is no such work in the studio.")

func (s *Server) getStudioWork(r *http.Request, who asker) (any, error) {
	a, err := s.now(r.Context())
	if err != nil {
		return nil, err
	}
	w := a.Work(r.URL.Query().Get("id"))
	if w == nil {
		return nil, noWork
	}
	ts, err := s.visible(r.Context(), who)
	if err != nil {
		return nil, err
	}
	x, on := s.names.Of(""), []thread{}
	for _, t := range ts {
		if t.URL != nil && studio.WorkOf(*t.URL) == w.ID {
			s.meant(r.Context(), &t, x)
			on = append(on, t)
		}
	}
	tasks := []studio.Task{}
	for _, t := range a.Tasks {
		if t.Work == w.ID {
			tasks = append(tasks, t)
		}
	}
	out := struct {
		*studio.Work
		Place   *studio.Chapter `json:"place"`
		Tasks   []studio.Task   `json:"tasks"`
		Threads []thread        `json:"threads"`
	}{Work: w, Tasks: tasks, Threads: on}
	if i := slices.IndexFunc(a.Chapters, func(c studio.Chapter) bool { return c.ID == w.Chapter }); i >= 0 {
		out.Place = &a.Chapters[i]
	}
	return out, nil
}

// getStudioPaper answers in the form of a document, so that the page shows it as one.
func (s *Server) getStudioPaper(r *http.Request, who asker) (any, error) {
	ctx, q := r.Context(), r.URL.Query()
	a, err := s.now(ctx)
	if err != nil {
		return nil, err
	}
	w := a.Work(q.Get("id"))
	if w == nil {
		return nil, noWork
	}
	p := w.Paper(q.Get("paper"))
	if p == nil {
		return nil, wrong(http.StatusNotFound, "There is no such paper in the studio.")
	}
	ts, err := s.visible(ctx, who)
	if err != nil {
		return nil, err
	}
	address, lines, x := studio.Address("paper", w.ID, p.ID), repo.Split(p.Body), s.names.Of("")
	meaning, _ := s.meaning(ctx, x, p.Body)
	d := documentAnswer{Meaning: meaning, Own: s.own(ctx, "", p.Body).To, Old: map[string]names.Brief{}, fileAnswer: fileAnswer{
		Text: strings.Join(lines, "\n"), Threads: []located{}, Hunks: []repo.Hunk{}, Mentions: []project.Mention{}}}
	for _, t := range ts {
		if t.URL != nil && *t.URL == address {
			s.meant(ctx, &t, x)
			d.Threads = append(d.Threads, locate(t, lines, ""))
		}
	}
	return struct {
		documentAnswer
		URL      string           `json:"url"`
		Title    string           `json:"title"`
		Work     string           `json:"work"`
		Of       string           `json:"of"` // the title of the work
		Pictures []studio.Picture `json:"pictures"`
	}{d, address, p.Title, w.ID, w.Title, p.Pictures}, nil
}

var sounds = map[string]string{".mp3": "audio/mpeg", ".ogg": "audio/ogg", ".wav": "audio/wav"}

// gallery gives a picture or a sound of the studio. Its name has a time in it, and what
// is in it never changes.
func (s *Server) gallery(w http.ResponseWriter, r *http.Request) {
	p := r.PathValue("path")
	end := strings.ToLower(path.Ext(p))
	kind := pictures[end] + sounds[end]
	if s.studio == nil || kind == "" {
		noPicture(w)
		return
	}
	f, err := s.studio.Picture(p)
	if err != nil {
		noPicture(w)
		return
	}
	defer func() { _ = f.Close() }()
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	show(w, r, f, kind)
}
