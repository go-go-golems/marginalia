// Package project is the work itself, read from the files of the repository: the
// collections of texts, the tickets with their diaries, and which text mentions
// which name.
package project

import (
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
)

type Project struct {
	config   *config.Config
	repo     *repo.Repo
	work     repo.OnChange[Work]
	mentions repo.OnChange[mentions]
	titles   repo.OnChange[map[string]string]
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

var numbered = regexp.MustCompile(`^(\d+)[-_ .]`)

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
		if i < 0 || !strings.HasSuffix(f, ".md") {
			continue
		}
		text, name := p.repo.Read(f, ""), strings.TrimSuffix(path.Base(f), ".md")
		t := Text{Slug: name, Path: f, About: firstParagraph(text), Date: readFront(text).values["created"],
			Tag: p.Tag(f), Words: len(strings.Fields(text))}
		t.Title = first(heading(text), readFront(text).values["title"], name)
		if one := out[i].One; one != "" { // "Lab 2: Memory" is "Memory" in the list of labs
			t.Title = regexp.MustCompile(`^`+regexp.QuoteMeta(one)+` \d+: *`).ReplaceAllString(t.Title, "")
		}
		if m := numbered.FindStringSubmatch(name); m != nil {
			n, _ := strconv.Atoi(m[1])
			t.N = &n
		}
		out[i].Texts = append(out[i].Texts, t)
	}
	return out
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
		if dir, _, ok := strings.Cut(c.Files, "/"); ok && dir == top {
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
	fileName = regexp.MustCompile(`(?:[\w.-]+/)*[\w-]+\.(?:c|h|S|ld|sh|py|mjs|js|jsx|ts|tsx|go)\b`)
	meant    = regexp.MustCompile("`([^`\\n]+)`|\\b([A-Za-z_]\\w+)\\(\\)|\\b(?:struct|union|enum) (\\w+)")
	calls    = regexp.MustCompile(`\b([A-Za-z_]\w+)\(`)
	word     = regexp.MustCompile(`[A-Za-z_]\w+`)
)

// find reads all documents: the texts of the first page first, then the newest.
func (p *Project) find() mentions {
	out := mentions{map[string][]spot{}, map[string][]spot{}}
	ends, home, rest := map[string][]string{}, []string{}, []string{}
	for _, f := range p.repo.Files("") {
		ends[path.Base(f)] = append(ends[path.Base(f)], f)
		if strings.HasSuffix(f, ".md") && !p.config.Foreign(f) {
			if i := p.collection(f); i >= 0 && p.config.Collections[i].Home {
				home = append(home, f)
			} else {
				rest = append(rest, f)
			}
		}
	}
	slices.Reverse(rest)
	for _, f := range append(home, rest...) {
		text := p.repo.Read(f, "")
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
			words := map[string]bool{}
			if fenced {
				if (strings.HasPrefix(lang, "c") || strings.HasPrefix(lang, "asm") ||
					strings.HasPrefix(lang, "go") || strings.HasPrefix(lang, "ts")) && !strings.HasPrefix(lang, "css") {
					for _, m := range calls.FindAllStringSubmatch(s, -1) {
						words[m[1]] = true
					}
				}
			} else {
				for _, m := range meant.FindAllStringSubmatch(s, -1) {
					for _, w := range append(word.FindAllString(m[1], -1), m[2], m[3]) {
						words[w] = w != ""
					}
				}
			}
			for w, ok := range words {
				if ok {
					out.name[w] = append(out.name[w], spot{f, i + 1})
				}
			}
			files := map[string]bool{}
			for _, x := range fileName.FindAllString(s, -1) {
				if files[x] {
					continue
				}
				files[x] = true
				var hits []string
				for _, q := range ends[path.Base(x)] {
					if q == x || strings.HasSuffix(q, "/"+x) {
						hits = append(hits, q)
					}
				}
				if len(hits) == 1 {
					out.file[hits[0]] = append(out.file[hits[0]], spot{f, i + 1})
				}
			}
		}
	}
	return out
}

var inTicket = regexp.MustCompile(`^ttmp/[\d/]+/([^/]+?)--`)

func (p *Project) allTitles() map[string]string {
	return p.titles.Get(p.repo, func() map[string]string {
		out := map[string]string{}
		for _, f := range p.repo.Files("") {
			if !strings.HasSuffix(f, ".md") {
				continue
			}
			text := p.repo.Read(f, "")
			t := first(readFront(text).values["Title"], heading(text), path.Base(f))
			if m := inTicket.FindStringSubmatch(f); m != nil {
				t = m[1] + ": " + t
			}
			out[f] = t
		}
		return out
	})
}

func (p *Project) mentioned(all []spot) []Mention {
	out, at := []Mention{}, map[string]int{}
	for _, s := range all {
		i, ok := at[s.path]
		if !ok {
			i = len(out)
			at[s.path] = i
			out = append(out, Mention{s.path, first(p.allTitles()[s.path], s.path), []int{}})
		}
		out[i][2] = append(out[i][2].([]int), s.line)
	}
	return out
}

func (p *Project) OfName(w string) []Mention {
	return p.mentioned(p.mentions.Get(p.repo, p.find).name[w])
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

var (
	ticketIndex = regexp.MustCompile(`^ttmp/\d.*/index\.md$`)
	scriptLine  = regexp.MustCompile(`[\w.-]+ — (.+?[.?:])(?:\s|$)`)
	taskLine    = regexp.MustCompile(`^\s*- \[([ xX])\] (.*?)\s*(?:<!--.*)?$`)
	stepLine    = regexp.MustCompile(`^## Step (\d+)[:.] *(.*)`)
)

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
func (p *Project) script(f string) string {
	lines := strings.Split(p.repo.Read(f, ""), "\n")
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
	f, base := readFront(p.repo.Read(index, "")).values, strings.TrimSuffix(index, "index.md")
	if f["Ticket"] == "" {
		return nil
	}
	t := &Ticket{ID: f["Ticket"], Title: first(f["Title"], f["Ticket"]), Status: f["Status"], About: f["Summary"],
		Base: base, Index: index, Docs: []Doc{}, Scripts: []Script{}, Sources: []Doc{},
		Related: map[string]string{}, Steps: []Step{}, Tasks: []Task{}}
	for i, s := range strings.Split(p.repo.Read(base+"tasks.md", ""), "\n") {
		if m := taskLine.FindStringSubmatch(s); m != nil {
			t.Tasks = append(t.Tasks, Task{m[1] != " ", m[2], i + 1})
		}
	}
	for _, q := range files {
		if !strings.HasPrefix(q, base) || q == index {
			continue
		}
		part, _, _ := strings.Cut(q[len(base):], "/")
		name := path.Base(q)
		if part == "scripts" {
			t.Scripts = append(t.Scripts, Script{q, p.script(q)})
			continue
		}
		d := Doc{Path: q, Title: name}
		if strings.HasSuffix(q, ".md") {
			text := p.repo.Read(q, "")
			g := readFront(text)
			d.Title = first(g.values["Title"], heading(text), name)
			d.Kind, d.About, d.Words = g.values["DocType"], g.values["Summary"], len(strings.Fields(text))
			for _, r := range g.records["RelatedFiles"] {
				if x := strings.ReplaceAll(r["Path"], "repo://", ""); x != "" {
					if _, ok := t.Related[x]; !ok {
						t.Related[x] = r["Note"]
					}
				}
			}
			if d.Title == "Diary" || strings.Contains(name, "diary") {
				t.Steps = steps(q, text)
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
