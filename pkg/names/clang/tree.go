package clang

import (
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/names/source"
)

// ---- one C file and what it includes, as clang sees them

// kinds of the declarations that count as names
var kinds = map[string]string{
	"FunctionDecl": "function", "VarDecl": "variable", "ParmVarDecl": "parameter",
	"FieldDecl": "member", "EnumConstantDecl": "constant", "TypedefDecl": "type",
	"RecordDecl": "type", "EnumDecl": "type",
}

// a function is still called if its name stands inside one of these
var through = map[string]bool{"ImplicitCastExpr": true, "ParenExpr": true, "UnaryOperator": true}

// node has what we need of clang's tree. The rest is skipped while it is read.
type node struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	Storage    string `json:"storageClass"`
	Init       string `json:"init"`
	Complete   bool   `json:"completeDefinition"`
	Loc        *loc   `json:"loc"`
	Range      struct{ Begin, End *loc }
	Referenced *struct {
		ID string `json:"id"`
	} `json:"referencedDecl"`
	Member string `json:"referencedMemberDecl"`
	Inner  []node `json:"inner"`
}

type loc struct {
	Offset    *int   `json:"offset"`
	File      string `json:"file"`
	Line      int    `json:"line"`
	Col       int    `json:"col"`
	Spelling  *loc   `json:"spellingLoc"`
	Expansion *loc   `json:"expansionLoc"`
}

type spot struct {
	path      string
	line, col int
}

// key is the same for the same name in every file that is compiled: a place, or for
// what the linker knows its name, with the file if it is static.
type key struct {
	name string
	spot spot
}

type decl struct {
	name, kind, path, of   string
	line, col, first, last int
	whole                  bool // a definition, and not only a declaration
}

type use struct {
	key key
	how string
}

type unit struct {
	root   string
	folder string // where clang ran
	file   string // the last place that clang has printed
	line   int
	paths  map[string]string
	keys   map[string]key // by clang's number
	decls  map[key][]decl
	order  []key
	uses   map[spot]use
	files  map[string]bool
}

// spot gives a place, if it is in our folder. Clang leaves out a file or line that is
// the same as in the place it printed before, so every place has to be read, and in
// order.
func (u *unit) spot(d *loc) (spot, bool) {
	if d == nil {
		return spot{}, false
	}
	if d.Spelling != nil { // inside a macro
		s, ok := u.spot(d.Spelling)
		u.spot(d.Expansion)
		return s, ok
	}
	if d.Offset == nil {
		return spot{}, false
	}
	if d.File != "" {
		u.file = d.File
	}
	if d.Line != 0 {
		u.line = d.Line
	}
	p, ok := u.paths[u.file]
	if !ok {
		full := u.file
		if !filepath.IsAbs(full) {
			full = filepath.Join(u.folder, full)
		}
		if rest, in := strings.CutPrefix(filepath.Clean(full), u.root+"/"); in {
			p = rest
		}
		u.paths[u.file] = p
	}
	return spot{p, u.line, d.Col}, p != ""
}

func hasBody(n *node) bool {
	for i := range n.Inner {
		if n.Inner[i].Kind == "CompoundStmt" {
			return true
		}
	}
	return false
}

func (u *unit) visit(n *node, inside, called bool, of string) {
	where, here := u.spot(n.Loc)
	first, begins := u.spot(n.Range.Begin)
	last, ended := u.spot(n.Range.End)
	if here {
		u.files[where.path] = true
	}
	if kind := kinds[n.Kind]; kind != "" && here && n.Name != "" {
		u.declare(n, kind, of, inside, where, first, last, begins, ended)
	}
	switch n.Kind {
	case "FunctionDecl":
		inside = true
	case "RecordDecl":
		if n.Name != "" {
			of = n.Name
		}
	case "DeclRefExpr":
		if begins && n.Referenced != nil {
			u.use(first, n.Referenced.ID, called)
		}
	case "MemberExpr":
		if ended {
			u.use(last, n.Member, called)
		}
	}
	for i := range n.Inner {
		on := (n.Kind == "CallExpr" && i == 0) || (called && through[n.Kind])
		u.visit(&n.Inner[i], inside, on, of)
	}
}

func (u *unit) use(at spot, id string, called bool) {
	if k, ok := u.keys[id]; ok {
		how := "use"
		if called {
			how = "call"
		}
		u.uses[at] = use{k, how}
	}
}

func (u *unit) declare(n *node, kind, of string, inside bool, where, first, last spot, begins, ended bool) {
	whole := true
	switch n.Kind {
	case "FunctionDecl":
		whole = hasBody(n)
	case "VarDecl":
		whole = n.Storage != "extern" || n.Init != ""
	case "RecordDecl":
		whole = n.Complete
	}
	linked := n.Kind == "FunctionDecl" || n.Kind == "VarDecl"
	local := n.Kind == "VarDecl" && inside && n.Storage != "extern"
	k := key{spot: where}
	if linked && !local {
		k = key{name: n.Name}
		if n.Storage == "static" {
			k.spot.path = where.path
		}
	}
	u.keys[n.ID] = k
	if !whole && !linked {
		return
	}
	if local {
		kind = "local"
	}
	d := decl{name: n.Name, kind: kind, path: where.path, of: of, line: where.line, col: where.col,
		first: where.line, last: where.line, whole: whole}
	if begins {
		d.first = first.line
	}
	if ended {
		d.last = last.line
	}
	if _, ok := u.decls[k]; !ok {
		u.order = append(u.order, k)
	}
	u.decls[k] = append(u.decls[k], d)
}

var compiler = regexp.MustCompile(`^clang(-\d+)?$`)

// safe gives the command without what could run a program from the repository: the
// file with the commands may come from somebody else. The compiler has to be a clang
// that is not in the repository, and it may load no plugins.
func safe(root string, args []string) []string {
	out := []string{"clang"}
	if len(args) == 0 {
		return out
	}
	if p := args[0]; compiler.MatchString(filepath.Base(p)) &&
		(p == filepath.Base(p) || (filepath.IsAbs(p) && !strings.HasPrefix(filepath.Clean(p), root+"/"))) {
		out[0] = p
	}
	for _, a := range args[1:] {
		if strings.HasPrefix(a, "@") || strings.Contains(a, "plugin") || a == "-load" ||
			strings.HasPrefix(a, "-B") || strings.HasPrefix(a, "--config") {
			return nil
		}
		out = append(out, a)
	}
	return out
}

// compile runs clang in a folder, which need not be in the repository.
func compile(ctx context.Context, root, folder string, args []string) *unit {
	args = safe(root, args)
	if args == nil {
		return nil
	}
	args = append(args, "-w", "-fsyntax-only", "-Xclang", "-ast-dump=json")
	out, err := source.Run(ctx, folder, args, "")
	if err != nil {
		return nil // it does not compile: then patterns have to do
	}
	var top node
	if json.Unmarshal(out, &top) != nil {
		return nil
	}
	u := &unit{root: root, folder: folder, paths: map[string]string{}, keys: map[string]key{},
		decls: map[key][]decl{}, uses: map[spot]use{}, files: map[string]bool{}}
	for i := range top.Inner {
		u.visit(&top.Inner[i], false, false, "")
	}
	return u
}
