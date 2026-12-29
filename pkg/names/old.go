package names

import (
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-go-golems/marginalia/pkg/repo"
)

// ---- the earlier project: thousands of files, so nothing is read before somebody asks

type old struct {
	repo  *repo.Repo
	mu    sync.Mutex
	defs  map[string]defs
	names map[string][]oldDef
	when  time.Time
}

type defs struct {
	stamp string
	found []found
}

type oldDef struct {
	path string
	line int
	kind string
}

func (d oldDef) brief(word string) Brief {
	return Brief{d.path + "/" + word, word, d.kind, d.path, d.line}
}

func (o *old) in(p string) []found {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.inLocked(p)
}

func (o *old) inLocked(p string) []found {
	s := o.repo.Stamp(p, "")
	if d, ok := o.defs[p]; ok && d.stamp == s {
		return d.found
	}
	f := byPattern(p, o.repo.Lines(p, ""))
	o.defs[p] = defs{s, f}
	return f
}

// all gives the definitions in its own files, not in libraries.
func (o *old) all() map[string][]oldDef {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.names != nil && time.Since(o.when) < time.Minute {
		return o.names
	}
	out := map[string][]oldDef{}
	for _, p := range o.repo.OldFiles() {
		if strings.HasPrefix(p, o.repo.Old+"vendor/") || !Code(p) {
			continue
		}
		for _, f := range o.inLocked(p) {
			out[f.name] = append(out[f.name], oldDef{p, f.line, f.kind})
		}
	}
	o.names, o.when = out, time.Now()
	return out
}

// near gives the definition that a file means by a word.
func (o *old) near(word, p string) (oldDef, bool) {
	if !is(p, inC) {
		for _, f := range o.in(p) {
			if f.name == word {
				return oldDef{p, f.line, f.kind}, true
			}
		}
		return oldDef{}, false
	}
	var best oldDef
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for _, d := range o.all()[word] {
		if is(d.path, inC) && (best.path == "" || cmpOr(bit(d.path != p)-bit(best.path != p),
			common(best.path, p)-common(d.path, p),
			bit(path.Ext(d.path) == ".h")-bit(path.Ext(best.path) == ".h"),
			strings.Compare(d.path, best.path)) < 0) {
			best = d
		}
	}
	return best, best.path != ""
}

// OldFile is File for a file of the earlier project.
func (n *Names) OldFile(p string) File {
	out, table := File{[][4]any{}, []Brief{}, []Brief{}}, map[string]int{}
	for _, w := range words(p, n.repo.Read(p, "")) {
		k, ok := table[w.text]
		if !ok {
			k = -1
			if d, ok := n.old.near(w.text, p); ok {
				k = len(out.Names)
				out.Names = append(out.Names, d.brief(w.text))
			}
			table[w.text] = k
		}
		if k >= 0 {
			b := out.Names[k]
			out.Links = append(out.Links, [4]any{w.line, w.col, k, b.Path == p && b.Line == w.line})
		}
	}
	for _, f := range n.old.in(p) {
		if f.kind == "function" || f.kind == "type" {
			out.Outline = append(out.Outline, oldDef{p, f.line, f.kind}.brief(f.name))
		}
	}
	return out
}

var oldWord = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]{2,}`)

// OldMeaning gives words that only the C source of the earlier project defines, and
// only once.
func (n *Names) OldMeaning(text string, ours map[string]Brief) map[string]Brief {
	out, all := map[string]Brief{}, n.old.all()
	for _, w := range oldWord.FindAllString(text, -1) {
		if _, ok := ours[w]; ok || len(all[w]) == 0 {
			continue
		}
		var ds []oldDef
		for _, d := range all[w] {
			if is(d.path, []string{".c", ".h", ".S"}) {
				ds = append(ds, d)
			}
		}
		if len(ds) == 1 && (strings.Contains(w, "_") || strings.Contains(text, w+"(")) {
			out[w] = ds[0].brief(w)
		}
	}
	return out
}

var statement = regexp.MustCompile(`[{;]\s*$`)

// end gives the last line of a definition, both counted from 0.
func end(ls []string, first int, kind string) int {
	if kind == "type" {
		for k := first; k < min(first+61, len(ls)); k++ {
			if strings.HasPrefix(ls[k], "}") {
				return k
			}
		}
	}
	for k := first; k < min(first+41, len(ls)); k++ {
		if statement.MatchString(ls[k]) {
			return k
		}
	}
	return first
}

var grepped = regexp.MustCompile(`^([^:]+):(\d+):(.*)`)

// OldDetail is Detail for a name of the earlier project.
func (n *Names) OldDetail(id string) *Detail {
	p, w := path.Dir(id), path.Base(id)
	if !n.repo.Known(p, "") {
		return nil
	}
	i := slices.IndexFunc(n.old.in(p), func(f found) bool { return f.name == w })
	if i < 0 {
		return nil
	}
	f, ls := n.old.in(p)[i], n.repo.Lines(p, "")
	if f.line > len(ls) {
		return nil
	}
	code := strings.Join(ls[f.line-1:end(ls, f.line-1, f.kind)+1], "\n")
	if f.kind == "function" {
		code = brace.ReplaceAllString(code, ";")
	}
	d := &Detail{Brief: oldDef{p, f.line, f.kind}.brief(w), How: "text", Code: code, Comments: [][3]any{},
		Also: [][2]any{}, Callers: [][2]any{}, Calls: []Brief{}, Uses: [][5]any{}}
	if t := comment(ls, f.line, f.line); t != "" {
		d.Comments = append(d.Comments, [3]any{t, p, f.line})
	}
	top := strings.TrimSpace(n.repo.OldGit("rev-parse", "--show-prefix"))
	rows := strings.Split(n.repo.OldGit("grep", "-nwIF", "--full-name", w, "--",
		"*.c", "*.h", "*.S", "*.js", ":!vendor"), "\n")
	call, at := regexp.MustCompile(`\b`+regexp.QuoteMeta(w)+`\s*\(`), map[string]int{}
	for _, row := range rows[:min(400, len(rows))] {
		m := grepped.FindStringSubmatch(row)
		if m == nil || !strings.HasPrefix(m[1], top) {
			continue
		}
		q := n.repo.Old + m[1][len(top):]
		line, _ := strconv.Atoi(m[2])
		if q == p && line == f.line {
			continue
		}
		var by found
		for _, g := range n.old.in(q) {
			if g.kind == "function" && g.line <= line {
				by = g
			}
		}
		how := "use"
		if call.MatchString(m[3]) {
			how = "call"
		}
		d.Uses = append(d.Uses, [5]any{q, line, short(m[3]), how, by.name})
		if how == "call" && by.name != "" && by.line != line {
			b := oldDef{q, by.line, "function"}.brief(by.name)
			k, ok := at[b.ID]
			if !ok {
				k = len(d.Callers)
				at[b.ID] = k
				d.Callers = append(d.Callers, [2]any{b, []int{}})
			}
			d.Callers[k][1] = append(d.Callers[k][1].([]int), line)
		}
	}
	return d
}
