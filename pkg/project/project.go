// Package project is the work itself, read from the files of the repository: the
// collections of texts, the tickets with their diaries, and which text mentions
// which name.
package project

import (
	"cmp"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/links"
	"github.com/go-go-golems/marginalia/pkg/repo"
)

type Project struct {
	config   *config.Config
	repo     *repo.Repo
	work     repo.OnChange[Work]
	mentions repo.OnChange[mentions]
	outlines repo.OnChange[map[string]outline]
	said     repo.PerFile[said]
	outline  repo.PerFile[outline]
}

func New(c *config.Config, r *repo.Repo) *Project { return &Project{config: c, repo: r} }

// A Text belongs to a collection.
type Text struct {
	Slug  string `json:"slug"`
	N     *int   `json:"n"` // from its name: 2 for 02-memory.md
	Path  string `json:"path"`
	Title string `json:"title"`
	About string `json:"about"`
	Date  string `json:"date"`
	Tag   string `json:"tag"`
	Words int    `json:"words"`
}

type Collection struct {
	config.Collection
	Texts []Text `json:"texts"`
}

type Work struct {
	Collections []Collection `json:"collections"`
	Tickets     []Ticket     `json:"tickets"`
}

func (p *Project) Work() Work {
	return p.work.Get(p.repo, func() Work { return Work{p.collections(), p.tickets()} })
}

// numbered is a text such as 02-memory.md. A year is no such number.
var numbered = regexp.MustCompile(`^(\d{1,3})[-_ .]`)

// collection gives the place of the first collection that has the file, or -1.
func (p *Project) collection(file string) int {
	return slices.IndexFunc(p.config.Collections, func(c config.Collection) bool { return c.Has(file) })
}

// Tag gives the milestone of a numbered text, or nothing.
func (p *Project) Tag(file string) string {
	i := p.collection(file)
	if i < 0 || p.config.Collections[i].Milestone == "" {
		return ""
	}
	if m := numbered.FindStringSubmatch(path.Base(file)); m != nil {
		if t := p.config.Collections[i].Milestone + m[1]; p.repo.IsTag(t) {
			return t
		}
	}
	return ""
}

// Milestone says whether a text has a place for a tag, even if there is none yet.
func (p *Project) Milestone(file string) bool {
	i := p.collection(file)
	return i >= 0 && p.config.Collections[i].Milestone != "" && numbered.MatchString(path.Base(file))
}

func (p *Project) collections() []Collection {
	out := []Collection{}
	for _, c := range p.config.Collections {
		out = append(out, Collection{c, []Text{}})
	}
	for _, f := range p.repo.Files("") {
		i := p.collection(f)
		if i < 0 || !p.config.IsText(f) {
			continue
		}
		o, name := p.outlined()[f], strings.TrimSuffix(path.Base(f), path.Ext(f))
		t := Text{Slug: name, Path: f, About: o.about, Date: o.date(), Tag: p.Tag(f), Words: o.words}
		t.Title = first(o.heading, o.front.values["title"], name)
		if one := out[i].One; one != "" { // "Lab 2: Memory" is "Memory" in the list of labs
			t.Title = regexp.MustCompile(`^`+regexp.QuoteMeta(one)+` \d+: *`).ReplaceAllString(t.Title, "")
		}
		if m := numbered.FindStringSubmatch(name); m != nil {
			n, _ := strconv.Atoi(m[1])
			t.N = &n
		}
		out[i].Texts = append(out[i].Texts, t)
	}
	for _, c := range out { // in the order of the patterns, and by path within one
		slices.SortStableFunc(c.Texts, func(a, b Text) int {
			return cmp.Or(c.Files.Place(a.Path)-c.Files.Place(b.Path), byNumber(a.Path, b.Path))
		})
	}
	return out
}

var digits = regexp.MustCompile(`\d+|\D+`)

// byNumber compares paths so that ch2.html comes before ch10.html.
func byNumber(a, b string) int {
	x, y := digits.FindAllString(a, -1), digits.FindAllString(b, -1)
	for i := range min(len(x), len(y)) {
		n, e1 := strconv.Atoi(x[i])
		m, e2 := strconv.Atoi(y[i])
		c := strings.Compare(x[i], y[i])
		if e1 == nil && e2 == nil {
			c = cmp.Or(cmp.Compare(n, m), c)
		}
		if c != 0 {
			return c
		}
	}
	return len(x) - len(y)
}

// A Change is a file, and the lines added to it and removed from it.
type Change [3]any

// Changes gives the source that a milestone changed, and everything else it did.
func (p *Project) Changes(tag string) ([]Change, []Change) {
	source, beside := []Change{}, []Change{}
	if !p.repo.IsTag(tag) {
		return source, beside
	}
	stat, here := p.repo.Numstat(p.repo.Before(tag), tag), p.repo.Files(tag)
	for _, f := range here {
		n, ok := stat[f]
		switch {
		case !ok:
		case p.beside(f):
			beside = append(beside, Change{f, n[0], n[1]})
		default:
			source = append(source, Change{f, n[0], n[1]})
		}
	}
	return source, beside
}

// beside: texts, tools and settings are not what a milestone is about.
func (p *Project) beside(f string) bool {
	top, _, deep := strings.Cut(f, "/")
	if f[0] == '.' || top == "ttmp" || (!deep && strings.HasSuffix(f, ".md")) {
		return true
	}
	for _, c := range p.config.Collections {
		if slices.ContainsFunc(c.Files, func(one string) bool {
			dir, _, ok := strings.Cut(one, "/")
			return ok && dir == top
		}) {
			return true
		}
	}
	return slices.ContainsFunc(p.config.Source.Apart, func(a string) bool {
		return strings.HasPrefix(f, strings.TrimSuffix(a, "/")+"/")
	})
}

// ---- which text mentions a name or a file

type spot struct {
	path string
	line int
}

type mentions struct{ name, file map[string][]spot }

// A Mention is a document, its title, and the lines.
type Mention [3]any

var (
	meant = regexp.MustCompile("`([^`\\n]+)`|\\b([A-Za-z_]\\w+)\\(\\)|\\b(?:struct|union|enum) (\\w+)")
	calls = regexp.MustCompile(`\b([A-Za-z_]\w+)\(`)
	// (total x) in Racket, where the others have a sign that is in no word elsewhere
	called = regexp.MustCompile(`\(([A-Za-z]\w+)[\s)]`)
	word   = regexp.MustCompile(`[A-Za-z_]\w+`)
)

// find reads all documents: the texts of the first page first, then the newest.
// said is what one text mentions: words that could be names, and files, with their lines.
type said struct{ names, files []spoken }

type spoken struct {
	word string
	line int
}

func (p *Project) find() mentions {
	out := mentions{map[string][]spot{}, map[string][]spot{}}
	ends, home, rest := map[string][]string{}, []string{}, []string{}
	for _, f := range p.repo.Files("") {
		ends[path.Base(f)] = append(ends[path.Base(f)], f)
		if p.config.IsText(f) && !p.config.Foreign(f) {
			if i := p.collection(f); i >= 0 && p.config.Collections[i].Home {
				home = append(home, f)
			} else {
				rest = append(rest, f)
			}
		}
	}
	slices.Reverse(rest)
	texts := append(home, rest...)
	for i, t := range p.said.All(p.repo, texts, listen) {
		for _, w := range t.names {
			out.name[w.word] = append(out.name[w.word], spot{texts[i], w.line})
		}
		for _, x := range t.files {
			var hits []string
			for _, q := range ends[path.Base(x.word)] {
				if q == x.word || strings.HasSuffix(q, "/"+x.word) {
					hits = append(hits, q)
				}
			}
			if len(hits) == 1 {
				out.file[hits[0]] = append(out.file[hits[0]], spot{texts[i], x.line})
			}
		}
	}
	return out
}

// listen finds what one text mentions. It knows nothing of other files: whether there is
// such a name or file can change while the text stays the same.
func listen(f, text string) said {
	if config.IsHTML(f) {
		return listenHTML(text)
	}
	out := said{}
	skip := len(text) - len(body(text))
	fenced, lang := false, ""
	for i, s := range repo.Split(text) {
		if skip -= len(s) + 1; skip > 0 {
			continue
		}
		if strings.HasPrefix(s, "```") {
			fenced = !fenced
			lang = strings.TrimSpace(s[3:])
		}
		seen := map[string]bool{"": true}
		name := func(w string) {
			if !seen[w] {
				seen[w] = true
				out.names = append(out.names, spoken{w, i + 1})
			}
		}
		if fenced {
			if (strings.HasPrefix(lang, "c") || strings.HasPrefix(lang, "asm") ||
				strings.HasPrefix(lang, "go") || strings.HasPrefix(lang, "ts")) && !strings.HasPrefix(lang, "css") {
				for _, m := range calls.FindAllStringSubmatch(s, -1) {
					name(m[1])
				}
			} else if lang == "racket" || lang == "scheme" || lang == "rkt" {
				for _, m := range called.FindAllStringSubmatch(s, -1) {
					name(m[1])
				}
				for _, w := range links.OnlyRacket(s) {
					name(w)
				}
			}
		} else {
			for _, m := range meant.FindAllStringSubmatch(s, -1) {
				for _, w := range append(word.FindAllString(m[1], -1), m[2], m[3]) {
					name(w)
				}
				for _, w := range links.OnlyRacket(m[1]) {
					name(w)
				}
			}
		}
		files := map[string]bool{}
		for _, m := range links.Written.FindAllStringSubmatch(s, -1) {
			if x := m[1]; !files[x] {
				files[x] = true
				out.files = append(out.files, spoken{x, i + 1})
			}
		}
	}
	return out
}

var (
	inTicket   = regexp.MustCompile(`^ttmp/[\d/]+/([^/]+?)--`)
	scriptPath = regexp.MustCompile(`^ttmp/.+/scripts/`)
)

// outline is what the lists show of a text or of a ticket's script.
type outline struct {
	front          front
	heading, about string
	words          int
	steps          []Step // of a diary
	tasks          []Task // of tasks.md
	script         string
	ids            []string // of an HTML text: places to which a link can lead
	plain, low     string   // for the search: what it says, and the same in small letters
}

func (p *Project) outlined() map[string]outline {
	return p.outlines.Get(p.repo, func() map[string]outline {
		files := []string{}
		for _, f := range p.repo.Files("") {
			if p.config.IsText(f) || scriptPath.MatchString(f) {
				files = append(files, f)
			}
		}
		out := make(map[string]outline, len(files))
		for i, o := range p.outline.All(p.repo, files, outlineOf) {
			out[files[i]] = o
		}
		return out
	})
}

func outlineOf(f, text string) outline {
	if scriptPath.MatchString(f) && !strings.HasSuffix(f, ".md") {
		return outline{script: script(text)}
	}
	if config.IsHTML(f) {
		return outlineOfHTML(text)
	}
	o := outline{front: readFront(text), heading: heading(text), about: firstParagraph(text), plain: text}
	if rest := body(text); len(rest) < len(text) {
		o.plain = strings.Repeat("\n", strings.Count(text[:len(text)-len(rest)], "\n")) + rest
	}
	o.low, o.words = strings.ToLower(o.plain), len(strings.Fields(o.plain))
	switch name := path.Base(f); {
	case name == "tasks.md":
		for i, s := range strings.Split(text, "\n") {
			if m := taskLine.FindStringSubmatch(s); m != nil {
				o.tasks = append(o.tasks, Task{m[1] != " ", m[2], i + 1})
			}
		}
	case o.title(f) == "Diary" || strings.Contains(name, "diary"):
		o.steps = steps(f, text)
	}
	return o
}

// A Document is any text, also one that belongs to no collection.
type Document struct {
	Title string // that of the block at its top, or its first heading, or ""
	About string // its first paragraph
	Date  string
	Words int
	Front map[string]any // the block at its top: texts, and lists of texts or of records
}

// Document gives what is known of a text. Source is none.
func (p *Project) Document(f string) (Document, bool) {
	if !p.config.IsText(f) {
		return Document{}, false
	}
	o, ok := p.outlined()[f]
	v := o.front.values
	d := Document{Title: first(v["Title"], v["title"], o.heading), About: first(v["Summary"], o.about),
		Date: o.date(), Words: o.words, Front: map[string]any{}}
	for k, x := range v {
		d.Front[k] = x
	}
	for k, x := range o.front.lists {
		d.Front[k] = x
	}
	for k, x := range o.front.records {
		d.Front[k] = x
	}
	return d, ok
}

// Plain gives what a text says, and the same in small letters. A word is on the same line as
// in the file. The block at the top is left out, and of HTML there is one line for each block,
// with a heading as in Markdown.
func (p *Project) Plain(f string) (string, string) {
	o := p.outlined()[f]
	return o.plain, o.low
}

func (o outline) date() string { return first(o.front.values["created"], o.front.values["date"]) }

func (o outline) title(f string) string {
	return first(o.front.values["Title"], o.heading, path.Base(f))
}

// title is that of a text among all others: with its ticket, if it has one.
func (p *Project) title(f string) string {
	t := p.outlined()[f].title(f)
	if m := inTicket.FindStringSubmatch(f); m != nil {
		return m[1] + ": " + t
	}
	return t
}

func (p *Project) mentioned(all []spot) []Mention {
	out, at := []Mention{}, map[string]int{}
	for _, s := range all {
		i, ok := at[s.path]
		if !ok {
			i = len(out)
			at[s.path] = i
			out = append(out, Mention{s.path, p.title(s.path), []int{}})
		}
		out[i][2] = append(out[i][2].([]int), s.line)
	}
	for i, m := range out { // each line once, also if it has a name in two spellings
		lines := m[2].([]int)
		slices.Sort(lines)
		out[i][2] = slices.Compact(lines)
	}
	return out
}

func (p *Project) OfName(w string) []Mention {
	all := p.mentions.Get(p.repo, p.find).name
	out := all[w]
	if same := all[strings.ReplaceAll(w, "-", "_")]; strings.Contains(w, "-") && same != nil {
		out = append(slices.Clone(out), same...) // a text for two languages writes _ for - in Racket
	}
	return p.mentioned(out)
}

func (p *Project) OfFile(f string) []Mention {
	return p.mentioned(p.mentions.Get(p.repo, p.find).file[f])
}

// ---- tickets, as docmgr keeps them

type Doc struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	Kind  string `json:"kind"`
	About string `json:"about"`
	Words int    `json:"words"`
}

type Script struct {
	Path  string `json:"path"`
	About string `json:"about"`
}

type Step struct {
	N     int    `json:"n"`
	Title string `json:"title"`
	Path  string `json:"path"`
	Line  int    `json:"line"`
	About string `json:"about"`
}

type Task struct {
	Done bool   `json:"done"`
	Text string `json:"text"`
	Line int    `json:"line"`
}

type Ticket struct {
	ID      string            `json:"id"`
	Title   string            `json:"title"`
	Status  string            `json:"status"`
	Date    string            `json:"date"` // from its folder: 2026-12-31
	Topics  []string          `json:"topics"`
	About   string            `json:"about"`
	Base    string            `json:"base"`
	Index   string            `json:"index"`
	Docs    []Doc             `json:"docs"`
	Scripts []Script          `json:"scripts"`
	Sources []Doc             `json:"sources"`
	Related map[string]string `json:"related"`
	Steps   []Step            `json:"steps"`
	Tasks   []Task            `json:"tasks"`
}

// TicketFiles says in words what ticketIndex looks for.
const TicketFiles = "ttmp/<date>/<folder>/index.md with `Ticket:`"

var (
	ticketIndex = regexp.MustCompile(`^ttmp/\d.*/index\.md$`)
	ticketDate  = regexp.MustCompile(`^ttmp/(\d{4})[/-](\d\d)[/-](\d\d)/`)
	scriptLine  = regexp.MustCompile(`[\w.-]+ — (.+?[.?:])(?:\s|$)`)
	taskLine    = regexp.MustCompile(`^\s*- \[([ xX])\] (.*?)\s*(?:<!--.*)?$`)
	stepLine    = regexp.MustCompile(`^## Step (\d+)[:.] *(.*)`)
)

// HasTickets looks for the first ticket below the top of a repository.
func HasTickets(root string) bool {
	found, top := false, os.DirFS(root)
	_ = fs.WalkDir(top, "ttmp", func(p string, _ fs.DirEntry, err error) error {
		if err != nil || !ticketIndex.MatchString(p) {
			return nil //nolint:nilerr // what cannot be read has no ticket
		}
		if b, err := fs.ReadFile(top, p); err == nil && readFront(string(b)).values["Ticket"] != "" {
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}

func (p *Project) tickets() []Ticket {
	out, files := []Ticket{}, p.repo.Files("")
	for _, f := range files {
		if ticketIndex.MatchString(f) {
			if t := p.ticket(f, files); t != nil {
				out = append(out, *t)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Base > out[j].Base })
	return out
}

// script gives the first sentence of a script: name.py — what it does.
func script(text string) string {
	lines := strings.Split(text, "\n")
	top := []string{}
	for _, s := range lines[min(1, len(lines)):min(8, len(lines))] {
		top = append(top, strings.TrimSpace(strings.TrimLeft(s, "# ")))
	}
	if m := scriptLine.FindStringSubmatch(strings.Join(top, " ")); m != nil {
		return strings.TrimRight(m[1], ":")
	}
	return ""
}

func (p *Project) ticket(index string, files []string) *Ticket {
	all, base := p.outlined(), strings.TrimSuffix(index, "index.md")
	f := all[index].front.values
	if f["Ticket"] == "" {
		return nil
	}
	t := &Ticket{ID: f["Ticket"], Title: first(f["Title"], f["Ticket"]), Status: f["Status"], About: f["Summary"],
		Topics: append([]string{}, all[index].front.lists["Topics"]...), Base: base, Index: index, Docs: []Doc{}, Scripts: []Script{}, Sources: []Doc{},
		Related: map[string]string{}, Steps: []Step{}, Tasks: []Task{}}
	if m := ticketDate.FindStringSubmatch(base); m != nil {
		t.Date = strings.Join(m[1:], "-")
	}
	t.Tasks = append(t.Tasks, all[base+"tasks.md"].tasks...)
	for _, q := range files {
		if !strings.HasPrefix(q, base) || q == index || strings.Contains(q[len(base)-1:], "/.") {
			continue // the last ones are what a tool keeps for itself
		}
		part, _, _ := strings.Cut(q[len(base):], "/")
		name := path.Base(q)
		if part == "scripts" {
			t.Scripts = append(t.Scripts, Script{q, all[q].script})
			continue
		}
		d := Doc{Path: q, Title: name}
		if strings.HasSuffix(q, ".md") {
			o := all[q]
			d.Title = o.title(q)
			d.Kind, d.About, d.Words = o.front.values["DocType"], o.front.values["Summary"], o.words
			for _, r := range o.front.records["RelatedFiles"] {
				if x := strings.ReplaceAll(r["Path"], "repo://", ""); x != "" {
					if _, ok := t.Related[x]; !ok {
						t.Related[x] = r["Note"]
					}
				}
			}
			if d.Title == "Diary" || strings.Contains(name, "diary") {
				t.Steps = o.steps
			}
		}
		switch {
		case name == "tasks.md" || name == "changelog.md" || name == "README.md":
		case part == "sources":
			t.Sources = append(t.Sources, d)
		default:
			t.Docs = append(t.Docs, d)
		}
	}
	order := func(d Doc) int {
		if i := slices.Index([]string{"design-doc", "reference"}, d.Kind); i >= 0 {
			return i
		}
		return 2
	}
	sort.SliceStable(t.Docs, func(i, j int) bool { return order(t.Docs[i]) < order(t.Docs[j]) })
	return t
}

// steps gives the entries of a diary: "## Step 3: What was done".
func steps(f, text string) []Step {
	out, lines := []Step{}, strings.Split(text, "\n")
	for i, s := range lines {
		if m := stepLine.FindStringSubmatch(s); m != nil {
			n, _ := strconv.Atoi(m[1])
			out = append(out, Step{n, m[2], f, i + 1, firstParagraph(strings.Join(lines[i+1:], "\n"))})
		}
	}
	return out
}
