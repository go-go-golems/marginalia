package names

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// ---- all names of one state of the files

// global kinds, the more important ones first. Their ids have no line in them.
var global = []string{"function", "type", "macro", "constant", "variable", "label"}

// Global says whether names of this kind can be meant by a document.
func Global(kind string) bool { return slices.Contains(global, kind) }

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
	decl
	id, how string // how: "clang", or "text" if it was found by a pattern
	also    []span // where else it is declared
}

func (n *name) brief() Brief { return Brief{n.id, n.name, n.kind, n.path, n.line} }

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
	names  map[string]*name
	order  []*name
	by     map[string][]*name // for names that a document can mean
	links  map[string]map[int][]link
	uses   map[*name][]place
	bodies map[string][]*name // functions, in order
	lines  map[string][]string
	clang  map[string]bool // the files that clang has read
}

func newIndex(paths, apart []string, read func(string) []string, units []*unit) *Index {
	x := &Index{apart: apart, names: map[string]*name{}, by: map[string][]*name{},
		links: map[string]map[int][]link{}, uses: map[*name][]place{}, bodies: map[string][]*name{},
		lines: map[string][]string{}, clang: map[string]bool{}}
	for _, p := range paths {
		x.lines[p] = read(p)
		x.links[p] = map[int][]link{}
	}
	for _, u := range units {
		for p := range u.files {
			if _, ok := x.lines[p]; ok {
				x.clang[p] = true
			}
		}
	}
	ids := x.fromClang(units)
	for _, p := range paths {
		x.fromPatterns(p)
	}
	for _, u := range units {
		for at, to := range u.uses {
			if ns := ids[to.key]; ns != nil && x.links[at.path] != nil {
				x.link(at.path, at.line, x.column(at.path, at.line, at.col), near(ns, at.path), to.how)
			}
		}
	}
	members := map[string][]*name{}
	for _, n := range x.order {
		if n.kind == "member" {
			members[n.name] = append(members[n.name], n)
		}
	}
	for _, p := range paths {
		x.fromWords(p, members)
	}
	for p, rows := range x.links {
		for line, row := range rows {
			sort.Slice(row, func(i, j int) bool { return row[i].col < row[j].col })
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

// column: clang counts bytes, the page counts characters.
func (x *Index) column(p string, line, col int) int {
	if ls := x.lines[p]; line <= len(ls) && col-1 <= len(ls[line-1]) && col > 0 {
		return utf8.RuneCountInString(ls[line-1][:col-1]) + 1
	}
	return col
}

func (x *Index) add(d decl, how string) *name {
	simple := slices.Contains(global, d.kind)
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
	n := &name{decl: d, id: id, how: how}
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

// fromClang gives more than one name for a key if two programs have the same one.
func (x *Index) fromClang(units []*unit) map[key][]*name {
	all, order, ids := map[key][]decl{}, []key{}, map[key][]*name{}
	at := map[key]map[spot]int{}
	for _, u := range units {
		for _, k := range u.order {
			for _, d := range u.decls[k] {
				if _, ok := x.lines[d.path]; !ok {
					continue
				}
				s := spot{d.path, d.line, d.col}
				if at[k] == nil {
					at[k] = map[spot]int{}
					order = append(order, k)
				}
				if i, ok := at[k][s]; ok {
					all[k][i] = d // a later file may know more about it
				} else {
					at[k][s] = len(all[k])
					all[k] = append(all[k], d)
				}
			}
		}
	}
	for _, k := range order {
		ds := all[k]
		for _, d := range ds {
			if d.whole {
				ids[k] = append(ids[k], x.add(d, "clang"))
			}
		}
		if ids[k] == nil {
			ids[k] = []*name{x.add(ds[0], "clang")}
		}
		for _, d := range ds {
			n := near(ids[k], d.path)
			x.link(d.path, d.line, x.column(d.path, d.line, d.col), n, "here")
			if n.path != d.path || n.line != d.line {
				n.also = append(n.also, span{d.path, d.line, d.first, d.last})
			}
		}
	}
	return ids
}

func (x *Index) fromPatterns(p string) {
	all, how := byPattern(p, x.lines[p]), "text"
	if x.clang[p] {
		how = "clang"
	}
	for i, f := range all {
		if x.clang[p] && f.kind != "macro" {
			continue
		}
		last := f.line
		if f.kind == "function" { // up to the line before the next one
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
					n.also = append(n.also, span{n.path, n.line, n.first, n.last})
					n.path, n.line, n.first, n.last = p, f.line, f.line, f.line
				}
			}
			continue
		}
		x.add(decl{name: f.name, kind: f.kind, path: p, line: f.line, first: f.line, last: last,
			whole: true}, how)
	}
}

// common counts the folders that two paths share, and the file if it is the same.
func common(a, b string) int {
	x, y, n := strings.Split(a, "/"), strings.Split(b, "/"), 0
	for n < len(x) && n < len(y) && x[n] == y[n] {
		n++
	}
	return len(strings.Join(x[:n], "/"))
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

// fromWords finds the places that clang does not tell.
func (x *Index) fromWords(p string, members map[string][]*name) {
	c, rows, told := is(p, inC), x.links[p], x.clang[p]
	golang := path.Ext(p) == ".go"
	for _, w := range words(p, strings.Join(x.lines[p], "\n")) {
		if x.by[w.text] == nil && members[w.text] == nil {
			continue
		}
		if slices.ContainsFunc(rows[w.line], func(l link) bool { return l.col == w.col }) {
			continue
		}
		ns := only(x.by[w.text], func(n *name) bool {
			switch {
			case is(n.path, inC) != c:
				return false
			case c:
				return true
			case golang && w.b1 == ".": // repo.New: the folder has the package's name
				return path.Ext(n.path) == ".go" && path.Base(path.Dir(n.path)) == w.b2
			}
			return path.Dir(n.path) == path.Dir(p) // a script's names are its own, or its neighbour's
		})
		switch {
		case c && (w.b1 == "struct" || w.b1 == "union" || w.b1 == "enum"):
			ns = ofKind(ns, "type")
		case c && w.b1 == ".":
			ns = nil
			if strings.Contains("{,(", w.b2) && len(members[w.text]) == 1 {
				ns = members[w.text]
			}
		case told: // clang has told the rest
			if !strings.HasPrefix(strings.TrimSpace(x.lines[p][w.line-1]), "#") {
				ns = ofKind(ns, "macro", "type")
			}
		}
		if (w.b1 == "." && !c && !golang) || len(ns) == 0 {
			continue
		}
		n, how := near(ns, p), "use"
		switch {
		case n.path == p && n.line == w.line && n.name == w.text:
			how = "here"
		case w.next == "(" || w.b1 == "call" || w.b1 == "jmp":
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

// Meaning gives the names that a document can mean by its words.
func (x *Index) Meaning(text string) map[string]Brief {
	out, hidden := map[string]Brief{}, []string{}
	for _, a := range x.apart {
		if a = strings.TrimSuffix(a, "/") + "/"; !strings.Contains(text, a) {
			hidden = append(hidden, a)
		}
	}
	for _, w := range identifier.FindAllString(text, -1) {
		if _, ok := out[w]; ok || x.by[w] == nil {
			continue
		}
		var best *name
		for _, n := range x.by[w] {
			if slices.ContainsFunc(hidden, func(a string) bool { return strings.HasPrefix(n.id, a) }) {
				continue
			}
			if best == nil || slices.Index(global, n.kind) < slices.Index(global, best.kind) {
				best = n
			}
		}
		if best != nil {
			out[w] = best.brief()
		}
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
		stop := max(0, slices.IndexFunc(s, opens.MatchString))
		s = s[:min(stop, 12, len(s)-1)+1]
		s[len(s)-1] = brace.ReplaceAllString(s[len(s)-1], ";")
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
	spans = append(append(spans, span{n.path, n.line, n.first, n.last}), n.also...)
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
