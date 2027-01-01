package names

import (
	"cmp"
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/links"
	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"golang.org/x/sync/errgroup"
)

// ---- all names of one state of the files

// Global says whether names of this kind can be meant by a document. Their ids have no
// line in them.
func Global(kind string) bool { return slices.Contains(source.Global, kind) }

// A Brief is what a link shows.
type Brief struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	Path string `json:"path"`
	Line int    `json:"line"`
}

type span struct {
	path              string
	line, first, last int
}

type name struct {
	name, kind, of string
	span
	whole   bool   // a definition, and not only a declaration
	id, how string // how: the source that found it, or "text" for a pattern
	also    []span // where else it is declared
}

func (s span) holds(line int) bool { return s.first <= line && line <= s.last }

func (n *name) brief() Brief { return Brief{n.id, n.name, n.kind, n.path, n.line} }

// told is what one source has said.
type told struct {
	by    string
	facts *source.Facts
}

// A link is a place of a name: a column, counted in characters.
type link struct {
	col int
	n   *name
	how string // "here" is the definition, "call", or "use"
}

type place struct {
	path string
	line int
	how  string
}

// Index knows every name in the files.
type Index struct {
	apart  []string
	racket bool // some files are Racket
	names  map[string]*name
	order  []*name
	by     map[string][]*name // for names that a document can mean
	links  map[string]map[int][]link
	uses   map[*name][]place
	bodies map[string][]*name // functions, in order
	lines  map[string][]string
	read   map[string]int // the files that a source has read, and which one
	// what a source has said and cannot be true, and how many uses have no definition
	wrong   map[int][]string
	unknown map[int]int

	sources []string
}

// text is what the names need of one file, and what depends on this file alone.
type text struct {
	lines []string
	found []found
}

func scan(p, all string) text {
	lines := repo.Split(all)
	return text{lines, byPattern(p, lines)}
}

// newIndex joins what is known about files. texts belong to paths. It changes neither
// them nor the facts, because the next index is made of them, too.
func newIndex(paths, apart []string, texts []text, all []told) *Index {
	x := &Index{apart: apart, names: map[string]*name{}, by: map[string][]*name{},
		links: map[string]map[int][]link{}, uses: map[*name][]place{}, bodies: map[string][]*name{},
		lines: map[string][]string{}, read: map[string]int{}, wrong: map[int][]string{}, unknown: map[int]int{}}
	for i, p := range paths {
		x.lines[p] = texts[i].lines
		x.racket = x.racket || isRacket(p)
		x.links[p] = map[int][]link{}
	}
	for i, t := range all { // the first one that has read a file is believed
		x.sources = append(x.sources, t.by)
		for p := range t.facts.Read {
			if _, taken := x.read[p]; !taken && x.lines[p] != nil {
				x.read[p] = i
			}
		}
	}
	ids := make([]map[string][]*name, len(all))
	for i, t := range all {
		ids[i] = x.define(i, t)
	}
	for i, p := range paths {
		x.fromPatterns(p, texts[i].found)
	}
	for i, t := range all {
		x.use(i, t, ids[i])
	}
	members := map[string][]*name{}
	classes := map[string][]*name{} // of Racket files: the definitions with methods in them
	for _, n := range x.order {
		if n.kind == "member" {
			members[n.name] = append(members[n.name], n)
		}
		if n.of == "" || !isRacket(n.path) {
			continue
		}
		for _, c := range x.by[n.of] {
			if c.of == "" && c.path == n.path && c.holds(n.line) && !slices.Contains(classes[n.path], c) {
				classes[n.path] = append(classes[n.path], c)
			}
		}
	}
	var g errgroup.Group // each file writes only its own links, and only reads the rest
	g.SetLimit(repo.AtOnce)
	for _, p := range paths {
		g.Go(func() error {
			x.fromWords(p, members, classes[p])
			for _, row := range x.links[p] {
				sort.Slice(row, func(i, j int) bool { return row[i].col < row[j].col })
			}
			return nil
		})
	}
	_ = g.Wait() // nothing in it fails
	for p, rows := range x.links {
		for line, row := range rows {
			for _, l := range row {
				if l.how != "here" {
					x.uses[l.n] = append(x.uses[l.n], place{p, line, l.how})
				}
			}
		}
	}
	for n, all := range x.uses {
		slices.SortFunc(all, func(a, b place) int {
			return cmpOr(strings.Compare(a.path, b.path), a.line-b.line, strings.Compare(a.how, b.how))
		})
		x.uses[n] = slices.Compact(all)
	}
	for _, b := range x.bodies {
		slices.SortFunc(b, func(a, c *name) int {
			return cmpOr(a.first-c.first, a.last-c.last, strings.Compare(a.id, c.id))
		})
	}
	return x
}

func cmpOr(all ...int) int {
	for _, c := range all {
		if c != 0 {
			return c
		}
	}
	return 0
}

// believed says whether a source has read this file, and before the others.
func (x *Index) believed(i int, p string) bool {
	by, ok := x.read[p]
	return ok && by == i
}

// stands checks a place. What a source says is not simply believed: it may count
// columns in another way, or use another name for a thing than the text does.
func (x *Index) stands(i int, p string, line, col int, name string) bool {
	if source.Stands(x.lines[p], line, col, name) {
		return true
	}
	x.wrong[i] = append(x.wrong[i], fmt.Sprintf("%s:%d:%d is not %s", p, line, col, name))
	return false
}

func (x *Index) add(n *name) *name {
	d, simple := n, Global(n.kind)
	id := d.path + "/" + d.name
	if !simple {
		id = fmt.Sprintf("%s:%d", id, d.line)
	}
	for old := x.names[id]; old != nil; old = x.names[id] {
		if old.line == d.line && old.kind == d.kind {
			return old
		}
		id = fmt.Sprintf("%s:%d", id, d.line)
	}
	n.id = id
	x.names[id] = n
	x.order = append(x.order, n)
	if simple {
		x.by[d.name] = append(x.by[d.name], n)
	}
	if d.kind == "function" && d.last > d.first {
		x.bodies[d.path] = append(x.bodies[d.path], n)
	}
	return n
}

func (x *Index) link(p string, line, col int, n *name, how string) {
	row := x.links[p][line]
	for _, l := range row {
		if l.col == col {
			return
		}
	}
	x.links[p][line] = append(row, link{col, n, how})
}

// define takes the definitions of one source. It gives more than one name for a key if
// a thing is defined twice: two programs can have a function with the same name.
func (x *Index) define(i int, t told) map[string][]*name {
	all, order, ids := map[string][]source.Def{}, []string{}, map[string][]*name{}
	for _, d := range t.facts.Defs {
		if !x.believed(i, d.Path) || !x.stands(i, d.Path, d.Line, d.Col, d.Name) {
			continue
		}
		if all[d.Key] == nil {
			order = append(order, d.Key)
		}
		all[d.Key] = append(all[d.Key], d)
	}
	add := func(d source.Def) *name {
		n := &name{name: d.Name, kind: d.Kind, of: d.Of, whole: !d.Declared, how: t.by,
			span: span{d.Path, d.Line, d.First, d.Last}}
		if n.first < 1 || n.first > n.line {
			n.first = n.line
		}
		n.last = max(n.line, min(n.last, len(x.lines[n.path])))
		return x.add(n)
	}
	for _, k := range order {
		ds := all[k]
		for _, d := range ds {
			if !d.Declared {
				ids[k] = append(ids[k], add(d))
			}
		}
		if ids[k] == nil {
			ids[k] = []*name{add(ds[0])}
		}
		for _, d := range ds {
			n := near(ids[k], d.Path)
			x.link(d.Path, d.Line, d.Col, n, "here")
			if n.path != d.Path || n.line != d.Line {
				n.also = append(n.also, span{d.Path, d.Line, d.First, d.Last})
			}
		}
	}
	return ids
}

// use takes the uses of one source. One without a definition is left out: the
// definition can be in a file that has changed since.
func (x *Index) use(i int, t told, ids map[string][]*name) {
	for _, u := range t.facts.Uses {
		ns := ids[u.Key]
		switch {
		case !x.believed(i, u.Path):
			continue
		case ns == nil:
			x.unknown[i]++
			continue
		}
		n, how := near(ns, u.Path), "use"
		if u.Call {
			how = "call"
		}
		if x.stands(i, u.Path, u.Line, u.Col, n.name) {
			x.link(u.Path, u.Line, u.Col, n, how)
		}
	}
}

func (x *Index) fromPatterns(p string, all []found) {
	how := "text"
	by, read := x.read[p]
	if read {
		how = x.sources[by]
	}
	for i, f := range all {
		if read && f.kind != "macro" { // a source for C does not tell the macros
			continue
		}
		last := max(f.line, f.last)
		if f.kind == "function" && f.last == 0 { // up to the line before the next one
			last = len(x.lines[p])
			for _, g := range all[i+1:] {
				if g.kind == "function" {
					last = g.line - 1
					break
				}
			}
		}
		if f.kind == "label" && x.by[f.name] != nil {
			// C declares it, and here it is
			for _, n := range x.by[f.name] {
				if !n.whole {
					n.also = append(n.also, n.span)
					n.path, n.line, n.first, n.last = p, f.line, f.line, f.line
				}
			}
			continue
		}
		x.add(&name{name: f.name, kind: f.kind, of: f.of, span: span{p, f.line, f.line, last}, whole: true, how: how})
	}
}

// common gives the length of the folders that two paths share, with the file if it is
// the same.
func common(a, b string) int {
	n := 0
	for i := 0; ; i++ {
		if (i == len(a) || a[i] == '/') && (i == len(b) || b[i] == '/') {
			n = i
		}
		if i == len(a) || i == len(b) || a[i] != b[i] {
			return n
		}
	}
}

// near gives, of several names, the one whose file is nearest to this one.
func near(ns []*name, p string) *name {
	best := ns[0]
	for _, n := range ns[1:] {
		a, b := n.path != p, best.path != p
		c := common(best.path, p) - common(n.path, p)
		if (!a && b) || a == b && (c < 0 || c == 0 && n.id < best.id) {
			best = n
		}
	}
	return best
}

func only(ns []*name, keep func(*name) bool) []*name {
	var out []*name
	for _, n := range ns {
		if keep(n) {
			out = append(out, n)
		}
	}
	return out
}

func ofKind(ns []*name, kinds ...string) []*name {
	return only(ns, func(n *name) bool { return slices.Contains(kinds, n.kind) })
}

// A question is all that decides, in one file, which name a word means.
type question struct {
	word   string
	dot    bool   // behind a dot, in Go
	folder string // and what stands before it
	kinds  string // "", "type", or "macro or type"
	class  string // in Racket, the definition with the class around it, or ""
	object string // and whose method it is: "this", "super", another word, or ""
	sent   bool
}

// means gives the definition that a word in this file means, or nil.
func (x *Index) means(p string, q question) *name {
	c := is(p, inC)
	ns := only(x.by[q.word], func(n *name) bool {
		switch {
		case is(n.path, inC) != c:
			return false
		case c:
			return true
		case q.dot: // repo.New: the folder has the package's name
			return path.Ext(n.path) == ".go" && path.Base(path.Dir(n.path)) == q.folder
		}
		if n.of != "" && isRacket(p) && n.path != p { // nobody knows which class is meant
			return false
		}
		return path.Dir(n.path) == path.Dir(p) // a script's names are its own, or its neighbour's
	})
	switch q.kinds {
	case "type":
		ns = ofKind(ns, "type")
	case "macro or type":
		ns = ofKind(ns, "macro", "type")
	}
	if isRacket(p) {
		ns = ofClass(ns, q)
	}
	if len(ns) == 0 {
		return nil
	}
	return near(ns, p)
}

// ofClass leaves out the methods that are not meant for sure. One is meant in its own class. Elsewhere
// it is the only one, and no function has its name.
func ofClass(ns []*name, q question) []*name {
	methods := only(ns, func(n *name) bool { return n.of != "" })
	switch plain := only(ns, func(n *name) bool { return n.of == "" }); {
	case q.object == "super": // it can be in another file
		return nil
	case !q.sent || q.object == "this":
		if own := only(methods, func(n *name) bool { return n.of == q.class }); len(own) == 1 {
			return own
		}
		if !q.sent && len(plain) > 0 {
			return plain
		}
	}
	if len(methods) == 1 {
		return methods
	}
	return nil
}

// fromWords finds the places that no source has told.
func (x *Index) fromWords(p string, members map[string][]*name, classes []*name) {
	c, rows := is(p, inC), x.links[p]
	_, told := x.read[p]
	if (told && !c) || !Code(p) { // of an unknown language not even the comments are known
		return
	}
	golang := path.Ext(p) == ".go"
	answers := map[question]*name{} // a file asks the same again and again
	for _, w := range words(p, strings.Join(x.lines[p], "\n")) {
		if x.by[w.text] == nil && members[w.text] == nil {
			continue
		}
		if slices.ContainsFunc(rows[w.line], func(l link) bool { return l.col == w.col }) {
			continue
		}
		q := question{word: w.text}
		if isRacket(p) {
			q.sent, q.object = w.b1 == "send", w.b2
			for _, n := range classes {
				if n.holds(w.line) {
					q.class = n.name
				}
			}
		}
		var n *name
		switch {
		case c && (w.b1 == "struct" || w.b1 == "union" || w.b1 == "enum"):
			q.kinds = "type"
		case c && w.b1 == ".":
			if !strings.Contains("{,(", w.b2) || len(members[w.text]) != 1 {
				continue
			}
			n = members[w.text][0]
		case w.b1 == "." && golang:
			q.dot, q.folder = true, w.b2
		case w.b1 == "." && !c:
			continue
		case told && !strings.HasPrefix(strings.TrimSpace(x.lines[p][w.line-1]), "#"):
			q.kinds = "macro or type" // only their names are missing
		}
		if n == nil {
			known := false
			if n, known = answers[q]; !known {
				n = x.means(p, q)
				answers[q] = n
			}
		}
		if n == nil {
			continue
		}
		how := "use"
		switch {
		case n.path == p && n.line == w.line && n.name == w.text:
			how = "here"
		case w.next == "(" || w.b1 == "call" || w.b1 == "jmp" || (w.b1 == "(" || w.b1 == "send") && isRacket(p):
			how = "call"
		}
		x.link(p, w.line, w.col, n, how)
	}
}

// ---- what the page asks for

// around gives the function whose body holds this line.
func (x *Index) around(p string, line int) *name {
	b := x.bodies[p]
	k := sort.Search(len(b), func(i int) bool { return b[i].first > line }) - 1
	if k >= 0 && b[k].last >= line {
		return b[k]
	}
	return nil
}

// File has the links of one file, and its own definitions in order.
type File struct {
	Links   [][4]any `json:"links"` // line, column, number of the name, whether it is defined here
	Names   []Brief  `json:"names"`
	Outline []Brief  `json:"outline"`
}

func (x *Index) File(p string) File {
	out, table := File{[][4]any{}, []Brief{}, []Brief{}}, map[*name]int{}
	rows := x.links[p]
	at := make([]int, 0, len(rows))
	for line := range rows {
		at = append(at, line)
	}
	sort.Ints(at)
	for _, line := range at {
		for _, l := range rows[line] {
			k, ok := table[l.n]
			if !ok {
				k = len(table)
				table[l.n] = k
				out.Names = append(out.Names, l.n.brief())
			}
			out.Links = append(out.Links, [4]any{line, l.col, k, l.how == "here"})
		}
	}
	for _, n := range x.order {
		if n.path == p && (n.kind == "function" || n.kind == "type" || n.kind == "label") {
			out.Outline = append(out.Outline, n.brief())
		}
	}
	sort.SliceStable(out.Outline, func(i, j int) bool { return out.Outline[i].Line < out.Outline[j].Line })
	return out
}

var identifier = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]+`)

// wordsOf gives the words of a text that can be names, and for each one the names.
func (x *Index) wordsOf(text string) map[string][]*name {
	out := map[string][]*name{}
	for _, w := range identifier.FindAllString(text, -1) {
		if ns := x.by[w]; ns != nil {
			out[w] = ns
		}
	}
	if !x.racket {
		return out
	}
	for _, w := range links.Racket(text) {
		// a text for two languages can write _ for what is - in Racket
		for _, as := range []string{w, strings.ReplaceAll(w, "_", "-")} {
			if ns := only(x.by[as], func(n *name) bool { return isRacket(n.path) }); ns != nil && out[w] == nil {
				out[w] = ns
			}
		}
	}
	for w, ns := range out { // of the methods of many classes, a word means none
		plain := only(ns, func(n *name) bool { return n.of == "" || !isRacket(n.path) })
		if plain != nil {
			out[w] = plain
		} else if len(ns) > 1 {
			delete(out, w)
		}
	}
	return out
}

// Chooser says for words which of the names they mean. A word that it leaves out has no
// link. If it gives nil, the first of each is right.
type Chooser func(words map[string][]Brief) map[string]Brief

// Meaning gives the names that a document can mean by its words. choose can be nil.
func (x *Index) Meaning(text string, choose Chooser) map[string]Brief {
	hidden := []string{}
	for _, a := range x.apart {
		if a = strings.TrimSuffix(a, "/") + "/"; !strings.Contains(text, a) {
			hidden = append(hidden, a)
		}
	}
	all := map[string][]Brief{}
	for w, ns := range x.wordsOf(text) {
		if some := x.named(ns, hidden); len(some) > 0 {
			all[w] = some
		}
	}
	if choose != nil && len(all) > 0 {
		if out := choose(all); out != nil {
			return out
		}
	}
	out := map[string]Brief{}
	for w, some := range all {
		out[w] = some[0]
	}
	return out
}

// named puts names with the same word in order, a function before a type and so on. Those below hidden
// folders are left out.
func (x *Index) named(ns []*name, hidden []string) []Brief {
	some := slices.DeleteFunc(slices.Clone(ns), func(n *name) bool {
		return slices.ContainsFunc(hidden, func(a string) bool { return strings.HasPrefix(n.id, a) })
	})
	slices.SortStableFunc(some, func(a, b *name) int {
		return slices.Index(source.Global, a.kind) - slices.Index(source.Global, b.kind)
	})
	out := []Brief{}
	for _, n := range some {
		out = append(out, n.brief())
	}
	return out
}

// Told is a name with the comment above it.
type Told struct {
	Brief
	About string `json:"about"`
}

// Named gives all with this name, the one first that a document would mean.
func (x *Index) Named(w string) []Told { return x.told(x.named(x.by[w], nil)) }

// In gives the names that files define, in the order of their paths and lines.
func (x *Index) In(fits func(path string) bool) []Told {
	files, out := map[string]bool{}, []Brief{}
	for _, n := range x.order {
		yes, ok := files[n.path]
		if !ok {
			yes = fits(n.path)
			files[n.path] = yes
		}
		if yes && Global(n.kind) {
			out = append(out, n.brief())
		}
	}
	slices.SortStableFunc(out, func(a, b Brief) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), a.Line-b.Line)
	})
	return x.told(out)
}

// About is the comment above a name, or empty.
func (x *Index) About(id string) string {
	n := x.names[id]
	if n == nil {
		return ""
	}
	return comment(x.lines[n.path], n.first, n.last)
}

func (x *Index) told(some []Brief) []Told {
	out := make([]Told, len(some))
	for i, b := range some {
		out[i] = Told{b, x.About(b.ID)}
	}
	return out
}

var (
	opens = regexp.MustCompile(`[{:]\s*$`)
	brace = regexp.MustCompile(`\s*\{\s*$`)
)

// code gives the lines of a definition; of a function only those before its body.
func (x *Index) code(n *name) string {
	ls := x.lines[n.path]
	s := append([]string{}, ls[n.first-1:min(len(ls), max(n.first, n.last))]...)
	if n.kind == "function" || n.kind == "label" {
		stop, open, end := 0, 0, ""
		for i, l := range s { // "function Frame({" is not the end yet
			if open += strings.Count(l, "(") - strings.Count(l, ")"); open <= 0 && opens.MatchString(l) {
				stop = i
				break
			}
		}
		if is(n.path, inC) {
			end = ";"
		}
		s = s[:min(stop, 12, len(s)-1)+1]
		s[len(s)-1] = brace.ReplaceAllString(s[len(s)-1], end)
	}
	if len(s) > 40 {
		return strings.Join(s[:40], "\n") + "\n…"
	}
	return strings.Join(s, "\n")
}

// Detail is everything that is known about one name.
type Detail struct {
	Brief
	How      string   `json:"how"`
	Of       string   `json:"of"`
	Code     string   `json:"code"`
	Comments [][3]any `json:"comments"` // text, path, line
	Also     [][2]any `json:"also"`     // path, line
	Callers  [][2]any `json:"callers"`  // a Brief, and the lines
	Calls    []Brief  `json:"calls"`
	Uses     [][5]any `json:"uses"` // path, line, its text, how, the function around it
	At       string   `json:"at"`
	Mentions any      `json:"mentions"`
}

func short(s string) string {
	if r := []rune(strings.TrimSpace(s)); len(r) > 160 {
		return string(r[:160])
	}
	return strings.TrimSpace(s)
}

func (x *Index) Detail(id string) *Detail {
	n := x.names[id]
	if n == nil {
		return nil
	}
	d := &Detail{Brief: n.brief(), How: n.how, Of: n.of, Code: x.code(n), Comments: [][3]any{},
		Also: [][2]any{}, Callers: [][2]any{}, Calls: []Brief{}, Uses: [][5]any{}}
	spans := []span{}
	for _, a := range n.also {
		d.Also = append(d.Also, [2]any{a.path, a.line})
		if strings.HasSuffix(a.path, ".h") {
			spans = append(spans, a)
		}
	}
	spans = append(append(spans, n.span), n.also...)
	seen := map[string]bool{"": true}
	for _, a := range spans {
		t := comment(x.lines[a.path], a.first, a.last)
		if (n.kind == "local" || n.kind == "parameter") && a.first == n.first &&
			!strings.Contains(x.lines[a.path][a.line-1], "/*") {
			continue
		}
		if !seen[t] {
			seen[t] = true
			d.Comments = append(d.Comments, [3]any{t, a.path, a.line})
		}
	}
	x.callers(n, d)
	if n.kind == "function" {
		called := map[*name]bool{n: true}
		for line := n.first; line <= n.last; line++ {
			for _, l := range x.links[n.path][line] {
				if l.how == "call" && !called[l.n] {
					called[l.n] = true
					d.Calls = append(d.Calls, l.n.brief())
				}
			}
		}
	}
	return d
}

func (x *Index) callers(n *name, d *Detail) {
	at := map[*name]int{}
	for _, u := range x.uses[n] {
		by, in := x.around(u.path, u.line), ""
		if by != nil {
			in = by.name
		}
		if len(d.Uses) < 400 {
			d.Uses = append(d.Uses, [5]any{u.path, u.line, short(x.lines[u.path][u.line-1]), u.how, in})
		}
		if u.how != "call" || by == nil || by == n {
			continue
		}
		i, ok := at[by]
		if !ok {
			i = len(d.Callers)
			at[by] = i
			d.Callers = append(d.Callers, [2]any{by.brief(), []int{}})
		}
		d.Callers[i][1] = append(d.Callers[i][1].([]int), u.line)
	}
}
