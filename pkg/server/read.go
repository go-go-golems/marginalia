package server

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/htmltext"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/picture"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/go-go-golems/marginalia/pkg/script"
	"github.com/go-go-golems/marginalia/pkg/search"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// Glossary has words with a link to a manual, and what they are for.
type Glossary map[string]Entry

type Entry struct {
	URL   string `yaml:"url" json:"url"`
	About string `yaml:"about" json:"about"`
	// where the address leads: "Intel manual, page 3219"
	From string `yaml:"from" json:"from"`
	// other spellings of it
	Also []string `yaml:"also" json:"also,omitempty"`
	// It is an instruction: it counts only in assembly, because in a text "pause"
	// is an ordinary word.
	Instruction bool `yaml:"instruction" json:"instruction,omitempty"`
}

func readGlossary(c *config.Config) (Glossary, error) {
	g := Glossary{}
	if c.Glossary == "" {
		return g, nil
	}
	b, err := os.ReadFile(c.Path(c.Glossary))
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(b, &g); err != nil {
		return nil, errors.Wrap(err, c.Glossary)
	}
	for w, e := range g {
		if !strings.HasPrefix(e.URL, "https://") && !strings.HasPrefix(e.URL, "http://") {
			return nil, errors.Errorf("%s: %s has no address", c.Glossary, w)
		}
	}
	return g, nil
}

func (s *Server) getConfig(r *http.Request, who asker) (any, error) {
	c := *s.config
	if !who.local {
		c.Earlier = nil
	}
	pages, cards, docs, problems := []script.PageHead{}, []string{}, []string{}, []script.Problem{}
	if s.script != nil {
		cards, docs = s.script.Cards(r.Context()), s.script.Docs(r.Context())
		pages, problems = s.script.Pages(r.Context()), s.script.Problems()
	}
	return struct {
		config.Config
		Milestone string            `json:"milestone"`
		Glossary  Glossary          `json:"glossary"`
		Studio    bool              `json:"studio"`
		Pages     []script.PageHead `json:"pages"`    // that a script describes
		Cards     []string          `json:"cards"`    // what it has cards for
		Docs      []string          `json:"docs"`     // what it explains: "page Security"
		Problems  []script.Problem  `json:"problems"` // why changes of the script do not count
	}{c, c.Milestone(), s.glossary, s.studio != nil, pages, cards, docs, problems}, nil
}

// ---- comments, as somebody may see them

type message struct {
	comments.Message
	Mine bool `json:"mine"`
}

type thread struct {
	comments.Thread
	Messages []message              `json:"messages"`
	Meaning  map[string]names.Brief `json:"meaning"`
	Own      map[string]script.Link `json:"own"`    // where words lead, as the script says
	Cutout   bool                   `json:"cutout"` // one can see what the area was like
}

// located has the place of its lines now.
type located struct {
	thread
	At    *int `json:"at"`
	To    *int `json:"to"`
	Exact bool `json:"exact"`
}

// withheld: the earlier project is only shown on this computer, and a comment on it has
// some of its lines.
func (s *Server) withheld(t comments.Thread, who asker) bool {
	return !who.local && t.Path != nil && s.old(*t.Path)
}

// visible gives the threads that this person may see. A note belongs to its author.
// One without a person is from before, and stays on this computer.
func (s *Server) visible(ctx context.Context, who asker) ([]thread, error) {
	all, err := s.store.Threads(ctx, "")
	out := []thread{}
	for _, t := range all {
		if s.withheld(t, who) {
			continue
		}
		if t.Kind != comments.Comment {
			if p := t.Messages[0].Person; (p == nil && !who.local) || (p != nil && *p != who.id) {
				continue
			}
		}
		v := thread{Thread: t, Cutout: t.Area != nil && s.store.HasCutout(t.ID)}
		for _, m := range t.Messages {
			v.Messages = append(v.Messages, message{m, who.id != "" && m.Person != nil && *m.Person == who.id})
		}
		out = append(out, v)
	}
	return out, err
}

// own says where the words of a text lead for which the script has a rule.
func (s *Server) own(ctx context.Context, file, text string) script.Links {
	if s.script == nil {
		return script.Links{To: map[string]script.Link{}, Problems: []string{}}
	}
	return s.script.Links(ctx, file, text)
}

// meaning says what the words of a text mean. A rule of the script can choose among
// several symbols with one name; its mistake is the second answer.
func (s *Server) meaning(ctx context.Context, x *names.Index, text string) (map[string]names.Brief, []string) {
	if s.script == nil {
		return x.Meaning(text, nil), []string{}
	}
	wrong := []string{}
	return x.Meaning(text, func(words map[string][]names.Brief) map[string]names.Brief {
		out, err := s.script.Choose(ctx, text, words)
		if err != nil {
			wrong = append(wrong, "choose: "+err.Error())
		}
		return out
	}), wrong
}

func (s *Server) meant(ctx context.Context, t *thread, x *names.Index) {
	text := []string{}
	for _, m := range t.Messages {
		text = append(text, m.Text)
	}
	all, file := strings.Join(text, "\n"), ""
	if t.Path != nil {
		file = *t.Path
	}
	t.Meaning, _ = s.meaning(ctx, x, all)
	t.Own = s.own(ctx, file, all).To
}

func (s *Server) getThreads(r *http.Request, who asker) (any, error) {
	ts, err := s.visible(r.Context(), who)
	if err != nil {
		return nil, err
	}
	x := s.names.Of("")
	for i := range ts {
		s.meant(r.Context(), &ts[i], x)
	}
	slices.Reverse(ts)
	return ts, nil
}

// ---- files and names

type fileAnswer struct {
	Path     string            `json:"path"`
	Full     string            `json:"full,omitempty"` // where it lies, only for who is at this computer
	At       string            `json:"at"`
	Stamp    string            `json:"stamp"`
	Text     string            `json:"text"`
	Threads  []located         `json:"threads"`
	Hunks    []repo.Hunk       `json:"hunks"`
	Mentions []project.Mention `json:"mentions"`
}

type documentAnswer struct {
	fileAnswer
	Tag     string                 `json:"tag"`
	Blocks  []htmltext.Block       `json:"blocks,omitempty"` // of an HTML text
	Meaning map[string]names.Brief `json:"meaning"`
	// where words lead, as the script says, and what is wrong with its rules
	Own      map[string]script.Link `json:"own"`
	Mistakes []string               `json:"mistakes"`
	View     *script.View           `json:"view,omitempty"` // how it is shown
	Old      map[string]names.Brief `json:"old"`
	Files    *[]project.Change      `json:"files,omitempty"` // of a text that can have a milestone
	Beside   *[]project.Change      `json:"beside,omitempty"`
}

type sourceAnswer struct {
	fileAnswer
	names.File
}

// locate says where a thread is in the lines of today, or whether its picture is still
// the one that was seen.
func locate(t thread, lines []string, hash string) located {
	l := located{thread: t, Exact: t.Seen == nil || *t.Seen == hash}
	if t.Line != nil {
		first, last, exact := t.Locate(lines)
		l.At, l.To, l.Exact = &first, &last, exact
	}
	return l
}

func (s *Server) getFile(r *http.Request, who asker) (any, error) {
	ctx, q := r.Context(), r.URL.Query()
	p, at, base := q.Get("path"), q.Get("at"), s.repo.CommitOK(q.Get("base"))
	if !s.repo.Known(p, at) {
		return nil, Wrong{http.StatusNotFound, "There is no such file."}
	}
	if at != "" {
		base = s.repo.Before(at)
	}
	lines := []string{}
	if !repo.Binary(p) {
		lines = s.repo.Lines(p, at)
	}
	a := fileAnswer{Path: p, At: at, Stamp: s.repo.Stamp(p, at), Text: strings.Join(lines, "\n"),
		Threads: []located{}, Hunks: s.repo.Hunks(p, base, at), Mentions: []project.Mention{}}
	if who.local && at == "" {
		a.Full = s.repo.Full(p, "")
	}
	ts, err := s.visible(ctx, who)
	if err != nil {
		return nil, err
	}
	now, hash := s.names.Of(""), ""
	if isPicture(p) {
		if b, err := s.repo.Bytes(p, at); err == nil {
			hash = picture.Hash(b)
		}
	}
	for _, t := range ts {
		if t.Path == nil || *t.Path != p {
			continue
		}
		s.meant(ctx, &t, now)
		a.Threads = append(a.Threads, locate(t, lines, hash))
	}
	if !s.old(p) {
		a.Mentions = s.project.OfFile(p)
	}
	if s.config.IsText(p) {
		// a lab talks about the source as it was when the lab was finished
		d := documentAnswer{fileAnswer: a, Tag: s.project.Tag(p)}
		if config.IsHTML(p) {
			d.Blocks = s.project.Blocks(p, a.Text)
		}
		words := a.Text
		if s.script != nil && at == "" {
			d.View = s.script.View(ctx, p, lines)
		}
		if d.View != nil {
			words += "\n" + d.View.Words()
		}
		said := words
		for _, b := range d.Blocks { // without the tags: <code>total-of</code> is total-of
			said += "\n" + b.Text
		}
		d.Meaning, d.Mistakes = s.meaning(ctx, s.names.Of(d.Tag), said)
		own := s.own(ctx, p, words)
		d.Own, d.Mistakes = own.To, append(d.Mistakes, own.Problems...)
		if d.View != nil {
			d.Mistakes = append(d.Mistakes, d.View.Problems...)
		}
		d.Old = map[string]names.Brief{}
		if who.local {
			d.Old = s.names.OldMeaning(a.Text, d.Meaning)
		}
		if s.project.Milestone(p) {
			source, beside := s.project.Changes(d.Tag)
			d.Files, d.Beside = &source, &beside
		}
		return d, nil
	}
	if s.old(p) {
		return sourceAnswer{a, s.names.OldFile(p)}, nil
	}
	return sourceAnswer{a, s.names.Of(at).File(p)}, nil
}

func (s *Server) detail(id, at string) *names.Detail {
	if s.old(id) {
		return s.names.OldDetail(id)
	}
	return s.names.Of(at).Detail(id)
}

func (s *Server) getName(r *http.Request, _ asker) (any, error) {
	id, at := r.URL.Query().Get("id"), r.URL.Query().Get("at")
	d := s.detail(id, at)
	if d == nil {
		return nil, Wrong{http.StatusNotFound, "There is no such name."}
	}
	d.At, d.Mentions = at, []project.Mention{}
	if names.Global(d.Kind) && !s.old(id) {
		d.Mentions = s.project.OfName(d.Name)
	}
	return d, nil
}

func (s *Server) getFind(r *http.Request, who asker) (any, error) {
	out := s.names.Find(r.URL.Query().Get("q"))
	if !who.local {
		out = slices.DeleteFunc(out, func(b names.Brief) bool { return s.old(b.Path) })
	}
	return out, nil
}

// getSearch answers the window that Ctrl-K opens.
func (s *Server) getSearch(r *http.Request, who asker) (any, error) {
	q := r.URL.Query()
	return s.search.Find(r.Context(), search.Question{Typed: cut(q.Get("q"), 200), Kind: q.Get("kind"), Old: who.local, Help: true}), nil
}

func (s *Server) getOld(_ *http.Request, who asker) (any, error) {
	if !who.local {
		return []string{}, nil
	}
	return s.repo.OldFiles(), nil
}

func (s *Server) getFiles(r *http.Request, _ asker) (any, error) {
	return s.repo.Files(r.URL.Query().Get("at")), nil
}

func (s *Server) getCommit(r *http.Request, _ asker) (any, error) {
	if c := s.repo.Commit(r.URL.Query().Get("id")); c != nil {
		return c, nil
	}
	return nil, Wrong{http.StatusNotFound, "There is no such commit."}
}

func (s *Server) getWork(r *http.Request, _ asker) (any, error) {
	folders, labels := map[string]script.Folders{}, script.Labels{Names: map[string]script.Label{}, Problems: []string{}}
	if s.script != nil {
		folders, labels = s.script.Folders(r.Context()), s.script.Labels(r.Context())
	}
	dirty := strings.Count(s.repo.Git("status", "--porcelain"), "\n")
	return struct {
		project.Work
		Log   []repo.LogEntry `json:"log"`
		Ahead []string        `json:"ahead"`
		Dirty int             `json:"dirty"`
		// of the lists that a script divides, by the address of their page
		Folders map[string]script.Folders `json:"folders"`
		Labels  script.Labels             `json:"labels"`
	}{s.project.Work(), s.repo.Log(40),
		append([]string{}, strings.Fields(s.repo.Git("log", "--format=%h", "@{u}.."))...), dirty, folders, labels}, nil
}

// getPage computes a page of the script. What the reader has set on it comes as it stands in
// the address of the page, behind its "?".
func (s *Server) getPage(r *http.Request, _ asker) (any, error) {
	q := r.URL.Query()
	set, err := url.ParseQuery(q.Get("set"))
	if err != nil {
		return nil, Wrong{http.StatusBadRequest, "This is no address."}
	}
	var p *script.Page
	if s.script != nil {
		if p, err = s.script.Page(r.Context(), q.Get("address"), set); err != nil {
			return nil, Wrong{http.StatusInternalServerError, "There is a mistake in the script.\n" + err.Error()}
		}
	}
	if p == nil {
		return nil, Wrong{http.StatusNotFound, "There is no such page."}
	}
	words := p.Words()
	meaning, _ := s.meaning(r.Context(), s.names.Of(""), words)
	return struct {
		*script.Page
		Meaning map[string]names.Brief `json:"meaning"`
		Own     map[string]script.Link `json:"own"`
	}{p, meaning, s.own(r.Context(), "", words).To}, nil
}

// ---- the state of everything

type answered struct {
	ID     string  `json:"id"`
	Thread string  `json:"thread"`
	Path   *string `json:"path"`
	URL    *string `json:"url"`
	Title  *string `json:"title"`
	Line   *int    `json:"line"`
	TS     float64 `json:"ts"`
}

type queued struct {
	ID    string  `json:"id"`
	Path  *string `json:"path"`
	URL   *string `json:"url"`
	Title *string `json:"title"`
	Text  string  `json:"text"`
}

type state struct {
	Pulse
	Files   []string          `json:"files"`
	Old     int               `json:"old"`
	Tags    []string          `json:"tags"`
	Head    string            `json:"head"`
	Changed map[string][2]int `json:"changed"`
	Stamps  map[string]string `json:"stamps"`
	Threads map[string][2]int `json:"threads"` // open and waiting ones of each file
	Answers []answered        `json:"answers"`
	Queue   []queued          `json:"queue"` // what waits for an answer, shortly
	Waiting int               `json:"waiting"`
	Me      *comments.Person  `json:"me"`
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func (s *Server) getState(r *http.Request, who asker) (any, error) {
	ctx, q := r.Context(), r.URL.Query()
	pulse, err := s.hub.now(ctx) // before the rest: what changes meanwhile is news again
	if err != nil {
		return nil, err
	}
	out := state{Pulse: pulse, Files: s.repo.Files(""), Tags: s.repo.TagNames(), Head: s.repo.Head(),
		Changed: s.repo.Changed(s.repo.CommitOK(q.Get("base"))), Stamps: map[string]string{},
		Threads: map[string][2]int{}, Answers: []answered{}, Queue: []queued{}}
	if who.local {
		out.Old = len(s.repo.OldFiles())
	}
	for _, p := range q["path"] {
		if s.repo.Known(p, "") {
			out.Stamps[p] = s.repo.Stamp(p, "")
		}
	}
	ts, err := s.store.Threads(ctx, comments.Comment)
	if err != nil {
		return nil, err
	}
	for _, t := range ts {
		if s.withheld(t, who) {
			continue
		}
		if t.Path != nil {
			n := out.Threads[*t.Path]
			if !t.Resolved {
				n[0]++
			}
			if t.Waiting {
				n[1]++
			}
			out.Threads[*t.Path] = n
		}
		asked := ""
		for _, m := range t.Messages {
			if m.Author == comments.Reader {
				asked = m.Text
			} else {
				out.Answers = append(out.Answers, answered{t.ID + ":" + itoa(m.ID), t.ID, t.Path, t.URL, t.Title, t.Line, m.TS})
			}
		}
		if t.Waiting {
			out.Waiting++
			out.Queue = append(out.Queue, queued{t.ID, t.Path, t.URL, t.Title, cut(asked, 120)})
		}
	}
	if who.id != "" {
		me, err := s.store.Person(ctx, who.id)
		if err != nil {
			return nil, err
		}
		out.Me = &me
	}
	return out, nil
}
