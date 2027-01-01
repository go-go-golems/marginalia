// Package search finds what a repository has by typed words: pages, tickets, texts, names
// of the source, files, commits, and places inside of texts. A script of the repository can
// add to it, and say what comes first.
package search

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/fulltext"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/go-go-golems/marginalia/pkg/script"
)

// The kinds that Marginalia finds by itself, in the order in which the window names them.
const (
	page    = "page"
	ticket  = "ticket"
	text    = "text"
	symbol  = "symbol"
	file    = "file"
	commit  = "commit"
	place   = "passage"
	commits = 20000 // the newest ones
)

var kinds = []Kind{{Name: page, Title: "Pages"}, {Name: ticket, Title: "Tickets"}, {Name: text, Title: "Texts"},
	{Name: symbol, Title: "Names"}, {Name: file, Title: "Files"}, {Name: commit, Title: "Commits"}, {Name: place, Title: "In the texts"}}

// usual is the rank of a kind. A word such as "power" is the name of many variables, and who
// types it seldom means one of these.
var usual = map[string]float64{page: 1, ticket: 1, text: 0.9, symbol: 0.55, file: 0.55, commit: 0.5, place: 1}

// a ticket's path without its date and title
var slug = regexp.MustCompile(`^ttmp/[\d/]+/([^/]+?)--[^/]*/`)

// The signs of Markdown in a title.
var clean = strings.NewReplacer("`", "", "**", "")

const (
	few  = 6   // of each kind, when all are asked for
	many = 60  // of one
	most = 200 // are looked at closely, of kinds with very many
)

// Question is what a reader has typed.
type Question struct {
	Typed string
	Kind  string // only this one, or "" for all
	Old   bool   // whether the reader may see the earlier project
	Help  bool   // whether to give lines that help with typing the fields
}

type Answer struct {
	Kinds    []Kind   `json:"kinds"`             // of which something was found
	Hits     []Hit    `json:"hits"`              // the best first
	Words    []string `json:"words"`             // that stand in what was found, in small letters
	Reading  bool     `json:"reading,omitempty"` // whether some texts were not looked at yet
	Problems []string `json:"problems"`
}

type Kind struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	N     int    `json:"n"` // how many were found, also those that are not in the answer
}

// Hit is something that was found. It has an address, or a text to copy.
type Hit struct {
	Kind   string `json:"kind"`
	To     string `json:"to,omitempty"`
	Title  string `json:"title"`
	Side   string `json:"side,omitempty"`
	About  string `json:"about,omitempty"`
	Copy   string `json:"copy,omitempty"`
	Beside string `json:"beside,omitempty"` // a second address
	Fill   string `json:"fill,omitempty"`   // what stands in the input after this line was chosen
}

// entry is something that can be found.
type entry struct {
	Hit
	date   string
	fields []field
	key    string // a path, an address or an ID
	thing  any    // what a rule of the script gets; nil: the key
	start  bool   // it is shown before anything is typed
	old    bool   // of the earlier project
	rank   float64
	value  float64 // for what was typed: what its fields are worth, multiplied by its rank
	line   int     // of a place in a text
	values values  // of its fields
}

// Search finds things in one repository.
type Search struct {
	config  *config.Config
	repo    *repo.Repo
	project *project.Project
	names   *names.Names
	script  *script.Script // or nil

	mu   sync.Mutex
	key  string
	made *made
	head string // the commit up to which log has all of them
	log  []entry

	index   *names.Index // of names, what it was made from, and when
	indexed string
	asked   time.Time

	texts texts
}

// made is computed once after a change. Nobody changes it afterwards.
type made struct {
	entries map[string][]entry // of the kinds that are not too many
	files   []entry
	texts   []entry           // those in which places are looked for
	text    map[string]*entry // the same by path
	paths   []string          // of all texts, also of those that a rule leaves out

	fields map[string]*known // by name

	// of the script:
	records  []string        // kinds of things inside of texts
	own      []script.Search // other kinds of its own
	late     map[string]bool // kinds whose rules are asked for what was found
	problems []string
}

func New(c *config.Config, r *repo.Repo, p *project.Project, n *names.Names, own *script.Script) *Search {
	return &Search{config: c, repo: r, project: p, names: n, script: own}
}

// Find answers a question. Who asks with Complete waits until all texts were read.
func (s *Search) Find(ctx context.Context, q Question) Answer {
	m := s.now(ctx)
	typed := take(q.Typed, func(name string) bool { return m.fields[name] != nil })
	words, wants := typed.words, []fits{}
	for _, w := range typed.wants {
		wants = append(wants, m.meaning(w))
	}
	none, order := len(words)+len(wants) == 0, better // none: nothing was typed
	if len(words) == 0 {
		order = newest
	}
	out := Answer{Kinds: []Kind{}, Hits: []Hit{}, Words: words, Problems: append([]string{}, m.problems...)}
	all, found := slices.Clone(kinds), []entry{}
	for i, name := range m.records {
		all = slices.Insert(all, 3+i, Kind{Name: name, Title: name}) // after the texts
	}
	if q.Help && !none {
		all = slices.Insert(all, 0, Kind{Name: help, Title: "Fields"})
	}
	for i, x := range m.own {
		k := Kind{Name: x.Name, Title: x.Name}
		if none { // the pages would hide them
			all = slices.Insert(all, i, k)
		} else {
			all = append(all, k)
		}
	}
	for _, k := range all {
		some, n := []entry{}, 0
		switch {
		case k.Name == help:
			some = m.helps(typed, wants)
			n = len(some)
		case none:
			for _, e := range m.entries[k.Name] {
				if e.start {
					some = append(some, e)
				}
			}
			n = len(some)
		case k.Name == file:
			some, n = fitting(m.files, words, wants, q.Old)
		case len(wants) > 0 && m.without(k.Name):
		case k.Name == symbol:
			some, n = s.symbols(words, q.Old)
		case k.Name == commit:
			some, n = fitting(s.commits(), words, wants, q.Old)
		case k.Name == place && len(words) == 0:
		case k.Name == place:
			all, ready, err := s.places(ctx, m, words, wants)
			if err != nil {
				out.Problems = append(out.Problems, err.Error())
			}
			some, n, out.Reading = all, len(all), !ready
		default:
			some, n = fitting(m.entries[k.Name], words, wants, q.Old)
		}
		if !none && (len(wants) == 0 || !m.without(k.Name)) {
			var err error
			if some, n, err = s.said(ctx, m, k.Name, q.Typed, some, n); err != nil {
				out.Problems = append(out.Problems, err.Error())
			}
		}
		if n == 0 {
			continue
		}
		k.N = n
		out.Kinds = append(out.Kinds, k)
		if q.Kind != "" && q.Kind != k.Name {
			continue
		}
		if !none {
			slices.SortStableFunc(some, order)
		}
		limit := many
		if k.Name == help {
			limit = choices
		} else if q.Kind == "" && !none {
			limit = few
		}
		found = append(found, some[:min(limit, len(some))]...)
	}
	if !none {
		slices.SortStableFunc(found, order)
	}
	quoted := []string{}
	for _, e := range found {
		if e.Kind == place {
			s.quote(&e, words)
			quoted = append(quoted, e.Side, e.About)
		}
		out.Hits = append(out.Hits, e.Hit)
	}
	out.Words = fulltext.Forms(words, quoted...)
	return out
}

// better: a higher value, then a shorter title, then what is newer. The title of a text says
// nothing about a place in it.
func better(a, b entry) int {
	size := func(e entry) int {
		if e.Kind == place {
			return 1000
		}
		return len(e.Title)
	}
	return cmp.Or(cmp.Compare(b.value, a.value), cmp.Compare(size(a), size(b)), cmp.Compare(b.date, a.date))
}

// newest is the order of what fits conditions without any word: things of one day stay as they are. The
// lines that help come first.
func newest(a, b entry) int {
	if (a.Kind == help) != (b.Kind == help) {
		return better(a, b)
	}
	return cmp.Or(cmp.Compare(b.date, a.date), cmp.Compare(b.value, a.value))
}

// fitting gives the best of those that have all words and fit all conditions, and how many there are.
func fitting(all []entry, words []string, wants []fits, old bool) ([]entry, int) {
	out, order := []entry{}, better
	if len(words) == 0 {
		order = newest
	}
	for _, e := range all {
		if e.old && !old || !e.fits(wants) {
			continue
		}
		if e.value = e.rank; len(words) > 0 {
			e.value *= worth(e.fields, words)
		}
		if e.value > 0 {
			out = append(out, e)
		}
	}
	n := len(out)
	if n > most {
		slices.SortStableFunc(out, order)
		out = out[:most]
	}
	return out, n
}

// now gives what is right as long as no file changes, nor a rule of the script, nor the day.
func (s *Search) now(ctx context.Context) *made {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := s.repo.StampAll() + time.Now().Format(time.DateOnly)
	if s.script != nil {
		_, round := s.script.Searches(ctx)
		key += fmt.Sprint(s.script.Version(ctx), " ", round)
	}
	if s.made == nil || s.key != key {
		s.key, s.made = key, s.make(ctx)
	}
	return s.made
}

func (s *Search) make(ctx context.Context) *made {
	w, labels := s.project.Work(), map[string]script.Label{}
	if s.script != nil {
		labels = s.script.Labels(ctx).Names
	}
	m := &made{entries: map[string][]entry{page: s.pages(ctx, w)}}
	h := s.having(ctx, m, w)
	index, of, folder := map[string]bool{}, map[string]string{}, map[string]project.Ticket{} // the index.md of tickets; the collection of a text; what has a folder
	ids := map[string]bool{}
	for _, t := range w.Tickets {
		to := "/ticket/" + escaped(t.ID)
		if ids[t.ID] { // the newest of several with one name has the page
			to = "/doc/" + escaped(t.Index)
		}
		ids[t.ID] = true
		index[t.Index], folder[strings.TrimSuffix(t.Base, "/")] = true, t
		m.entries[ticket] = append(m.entries[ticket], entry{
			Hit:  Hit{Kind: ticket, To: to, Title: clean.Replace(t.Title), Side: t.ID},
			date: t.Date, key: t.Index, rank: usual[ticket], values: h.tickets[t.Index],
			fields: slices.Concat(fields(asName, t.Title, t.ID), fields(asMore, strings.Join(t.Topics, " "), t.Status), fields(asAbout, t.About)),
		})
	}
	for _, c := range w.Collections {
		for _, t := range c.Texts {
			of[t.Path] = c.Name
		}
	}
	owner := func(f string) project.Ticket {
		for d := path.Dir(f); d != "."; d = path.Dir(d) {
			if t, ok := folder[d]; ok {
				return t
			}
		}
		return project.Ticket{}
	}
	values := map[string]values{} // of each text
	for _, f := range s.repo.Files("") {
		label, name, short := labels[f].Label, path.Base(f), slug.ReplaceAllString(f, "$1/")
		d, ok := s.project.Document(f)
		in := owner(f)
		if !ok {
			m.files = append(m.files, entry{Hit: Hit{Kind: file, To: "/src/" + escaped(f), Title: name, Side: short}, date: in.Date, key: f, rank: usual[file], values: below(nil, h.tickets[in.Index]),
				fields: append(fields(asName, name), fields(asMore, short, label)...)})
			continue
		}
		title := clean.Replace(cmp.Or(d.Title, label, name))
		values[f] = h.text(f, of[f], in.Index)
		e := entry{Hit: Hit{Kind: text, To: "/doc/" + escaped(f), Title: title, Side: cmp.Or(in.ID, of[f], short)}, date: cmp.Or(d.Date, in.Date), key: f, rank: usual[text], values: values[f],
			// its first paragraph is a place in it, and is found as that
			fields: append(fields(asName, title, strings.TrimSuffix(name, path.Ext(name))), fields(asMore, short, of[f], label)...)}
		if !index[f] { // it is found as a ticket
			m.entries[text] = append(m.entries[text], e)
		}
		e.Kind, e.rank = place, usual[place]
		m.texts, m.paths = append(m.texts, e), append(m.paths, f)
	}
	tell(m.entries[text])
	tell(m.texts)
	for _, f := range s.repo.OldFiles() {
		name := path.Base(f)
		m.files = append(m.files, entry{Hit: Hit{Kind: file, To: "/src/" + escaped(f), Title: name, Side: f}, key: f, old: true, rank: usual[file],
			fields: append(fields(asName, name), fields(asMore, f)...)})
	}
	if s.script != nil {
		s.records(ctx, m, values)
	}
	// before a rule leaves things out: what it leaves out of one kind can be in another
	m.learn(m.entries[ticket], m.texts)
	for _, name := range m.records {
		m.learn(m.entries[name])
	}
	if s.script != nil {
		s.ask(ctx, m)
	}
	m.text = make(map[string]*entry, len(m.texts))
	for i := range m.texts {
		m.text[m.texts[i].key] = &m.texts[i]
	}
	return m
}

// tell adds the name of the file where two texts look the same.
func tell(texts []entry) {
	n := map[[2]string]int{}
	for _, e := range texts {
		n[[2]string{e.Title, e.Side}]++
	}
	for i := range texts {
		if e := &texts[i]; n[[2]string{e.Title, e.Side}] > 1 {
			e.Side += "/" + path.Base(e.key)
		}
	}
}

// pages are those in the bar, which are shown at once, and the folders of a script.
func (s *Search) pages(ctx context.Context, w project.Work) []entry {
	out := []entry{}
	add := func(to, title, side string, start bool) {
		out = append(out, entry{Hit: Hit{Kind: page, To: to, Title: title, Side: side}, key: to, start: start, rank: usual[page],
			thing:  script.Place{To: to, Title: title, Side: side},
			fields: append(fields(asName, title), fields(asMore, side)...)})
	}
	home := "Start"
	for _, c := range s.config.Collections {
		if c.Home {
			home = c.Name
		}
	}
	add("/", home, "", true)
	for _, c := range s.config.Collections {
		if c.About != "" && !c.Home {
			add(c.Address, c.Name, "", true)
		}
	}
	if s.script != nil {
		for _, p := range s.script.Pages(ctx) {
			add(p.Address, p.Title, "", true)
		}
	}
	if s.config.Studio != "" {
		add("/studio", "Studio", "", true)
		add("/studio/works", "Works of the studio", "", true)
		add("/studio/plan", "Plan of the studio", "", true)
	}
	if len(w.Tickets) > 0 {
		add("/tickets", "Tickets", "", true)
		add("/diary", "Diary", "", true)
	}
	add("/commits", "Commits", "", true)
	add("/comments", "Comments", "", true)
	add("/notes", "My notes", "", true)
	if s.script == nil {
		return out
	}
	lists, folders := map[string]string{"/tickets": "Tickets"}, s.script.Folders(ctx)
	for _, c := range s.config.Collections {
		lists[c.Address] = c.Name
	}
	var walk func(f script.Folders, above string)
	walk = func(f script.Folders, above string) {
		for _, x := range f.Folders {
			add(x.To, x.Title, above, false)
			walk(x.Folders, above+" › "+x.Title)
		}
	}
	for _, at := range slices.Sorted(maps.Keys(folders)) {
		walk(folders[at], lists[at])
	}
	return out
}

func (s *Search) symbols(words []string, old bool) ([]entry, int) {
	if len([]rune(strings.Join(words, ""))) < 2 {
		return nil, 0
	}
	x := s.known()
	all, n := s.names.With(x, words, most, old)
	out := []entry{}
	for _, b := range all {
		e := s.symbol(b, x.About(b.ID))
		e.value = worth(e.fields, words) * e.rank
		out = append(out, e)
	}
	return out, n
}

// known gives the names of the present files. To compare all files takes 40 ms in a large repository,
// and this is asked for each typed letter: so they are compared once in a second.
func (s *Search) known() *names.Index {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key := fmt.Sprint(s.repo.StampAll(), s.names.Version()); s.index == nil || s.indexed != key || time.Since(s.asked) > time.Second {
		s.index, s.indexed, s.asked = s.names.Of(""), key, time.Now()
	}
	return s.index
}

func (s *Search) symbol(b names.Brief, about string) entry {
	to := "/src/" + escaped(b.Path) + fmt.Sprintf("#L%d", b.Line)
	e := entry{Hit: Hit{Kind: symbol, To: to, Title: b.Name, Side: b.Kind + " in " + b.Path}, key: b.ID, rank: usual[symbol],
		thing:  script.Symbol{ID: b.ID, Name: b.Name, Kind: b.Kind, Path: b.Path, Line: b.Line, About: about},
		fields: append(fields(asName, b.Name), fields(asMore, b.Path)...)}
	if s.repo.IsOld(b.Path) { // ours first
		e.rank /= 2
	}
	return e
}

func (s *Search) commits() []entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	if head := s.repo.Head(); head != s.head {
		s.head, s.log = head, nil
		for _, c := range s.repo.Log(commits) {
			ts, _ := strconv.ParseInt(c.TS, 10, 64)
			date := time.Unix(ts, 0).Format(time.DateOnly)
			s.log = append(s.log, entry{Hit: Hit{Kind: commit, To: "/commit/" + c.ID, Title: c.Subject, Side: c.ID},
				date: date, key: c.ID, rank: usual[commit], thing: script.Hash{ID: c.ID, Subject: c.Subject, Date: date},
				fields: fields(asName, c.Subject, c.ID)})
		}
	}
	return s.log
}

// escaped is a path as a part of an address.
func escaped(p string) string {
	parts := strings.Split(p, "/")
	for i, x := range parts {
		parts[i] = url.PathEscape(x)
	}
	return strings.Join(parts, "/")
}
