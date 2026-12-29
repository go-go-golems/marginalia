// Package golang reads Go with Go's own type checker. It starts the go command, which
// finds the packages and compiles what they import, and downloads nothing.
package golang

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/pkg/errors"
	"golang.org/x/tools/go/packages"
)

type Go struct{}

var _ source.Source = Go{}

const mode = packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports |
	packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo

func (Go) Read(ctx context.Context, in source.Input) (*source.Facts, error) {
	root, err := filepath.EvalSymlinks(in.Root)
	if err != nil {
		return nil, err
	}
	env := append(os.Environ(), "GOPROXY=off")
	if !source.Has(in.All, "go.work") { // not one from a folder above
		env = append(env, "GOWORK=off")
	}
	r := &reader{in: in, root: root, facts: &source.Facts{Read: map[string]bool{}}, lines: map[string][]string{},
		defs: map[token.Position]string{}, named: map[line][]token.Position{}, uses: map[token.Position]bool{}, wanted: map[string]bool{}}
	for _, p := range in.Files {
		r.wanted[p] = true
	}
	r.fset = token.NewFileSet() // of all modules together
	found, wrong, read := false, []string{}, []*packages.Package{}
	for _, p := range in.All {
		if path.Base(p) != "go.mod" {
			continue
		}
		found = true
		c := &packages.Config{Context: ctx, Mode: mode, Dir: filepath.Join(root, path.Dir(p)), Env: env,
			Fset: r.fset, Tests: true}
		all, err := packages.Load(c, "./...")
		if err != nil {
			wrong = append(wrong, fmt.Sprintf("%s: %s", p, err))
			continue
		}
		for _, k := range all {
			r.pack(k)
			for _, e := range k.Errors {
				wrong = append(wrong, e.Error())
			}
		}
		read = append(read, all...)
	}
	for _, k := range read { // a use can be in a package or module before its definition
		r.usesOf(k)
	}
	switch {
	case !found:
		return nil, errors.New("there is no go.mod")
	case len(r.facts.Read) == 0 && len(wrong) > 0:
		return nil, errors.New(wrong[0])
	case len(wrong) > 0: // such as a library that is not on this computer
		return r.facts, errors.Errorf("%s (and %d more)", wrong[0], len(wrong)-1)
	}
	return r.facts, nil
}

type reader struct {
	in     source.Input
	root   string
	fset   *token.FileSet
	facts  *source.Facts
	lines  map[string][]string
	defs   map[token.Position]string // the names; a file with tests is in several packages
	named  map[line][]token.Position // the same, without parameters and local names
	uses   map[token.Position]bool
	wanted map[string]bool
}

type line struct {
	path string
	line int
	name string
}

// defined gives the place of a definition. What comes from another module was read
// from compiled data, which has lines but no columns.
func (r *reader) defined(o types.Object) (token.Position, bool) {
	s, ours := r.at(o.Pos())
	if !ours || r.defs[s] == o.Name() {
		return s, ours
	}
	if all := r.named[line{s.Filename, s.Line, o.Name()}]; len(all) == 1 {
		return all[0], true
	}
	return s, false
}

// at gives a place in one of our files.
func (r *reader) at(p token.Pos) (token.Position, bool) {
	s := r.fset.Position(p)
	rel, in := strings.CutPrefix(s.Filename, r.root+"/")
	s.Filename, s.Offset = rel, 0
	return s, in && r.wanted[rel]
}

func (r *reader) column(p token.Position) int {
	if _, ok := r.lines[p.Filename]; !ok {
		r.lines[p.Filename] = r.in.Lines(p.Filename)
	}
	if ls := r.lines[p.Filename]; p.Line > 0 && p.Line <= len(ls) {
		return source.FromBytes(ls[p.Line-1], p.Column-1)
	}
	return 0
}

func (r *reader) pack(k *packages.Package) {
	if k.TypesInfo == nil {
		return
	}
	for _, f := range k.Syntax {
		if s, ok := r.at(f.Package); ok {
			r.facts.Read[s.Filename] = true
		}
		r.definitions(k.TypesInfo, f)
	}
}

// definitions goes through a file. What a function or a type spans is in the text's
// tree, what kind of thing a name is has the type checker.
func (r *reader) definitions(info *types.Info, f *ast.File) {
	ast.PreorderStack(f, nil, func(n ast.Node, above []ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || info.Defs[id] == nil || id.Name == "_" {
			return true
		}
		o := info.Defs[id]
		s, ok := r.at(id.Pos())
		if !ok || r.defs[s] != "" {
			return true
		}
		kind, of := kindOf(o)
		if kind == "" {
			return true
		}
		r.defs[s] = id.Name
		if kind != "local" && kind != "parameter" {
			l := line{s.Filename, s.Line, id.Name}
			r.named[l] = append(r.named[l], s)
		}
		d := source.Def{Key: key(s), Name: id.Name, Kind: kind, Of: of, Path: s.Filename,
			Line: s.Line, Col: r.column(s), First: s.Line, Last: s.Line}
		if n := declaration(above, id); n != nil {
			d.First, d.Last = r.fset.Position(n.Pos()).Line, r.fset.Position(n.End()).Line
		}
		r.facts.Defs = append(r.facts.Defs, d)
		return true
	})
}

// declaration gives the function, type, constant, variable or field of a name.
func declaration(above []ast.Node, id *ast.Ident) ast.Node {
	for i := len(above) - 1; i >= 0; i-- {
		switch n := above[i].(type) {
		case *ast.FuncDecl:
			if n.Name == id {
				return n
			}
			return nil
		case *ast.TypeSpec:
			if n.Name == id {
				return n
			}
			return nil
		case *ast.ValueSpec, *ast.Field:
			return n
		case *ast.BlockStmt:
			return nil
		}
	}
	return nil
}

func kindOf(o types.Object) (string, string) {
	switch x := o.(type) {
	case *types.Func:
		s := x.Signature()
		if s.Recv() == nil {
			return "function", ""
		}
		t := s.Recv().Type()
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
		if n, ok := t.(*types.Named); ok {
			return "function", n.Obj().Name()
		}
		return "function", ""
	case *types.TypeName:
		if _, ok := x.Type().(*types.TypeParam); ok {
			return "parameter", ""
		}
		return "type", ""
	case *types.Const:
		if x.Parent() != nil && x.Parent() != x.Pkg().Scope() {
			return "local", ""
		}
		return "constant", ""
	case *types.Var:
		switch x.Kind() {
		case types.FieldVar:
			return "member", ""
		case types.RecvVar, types.ParamVar, types.ResultVar:
			return "parameter", ""
		case types.PackageVar:
			return "variable", ""
		case types.LocalVar:
		}
		return "local", ""
	}
	return "", "" // a label, or the name of an import
}

func (r *reader) usesOf(k *packages.Package) {
	if k.TypesInfo == nil {
		return
	}
	for _, f := range k.Syntax {
		called := map[*ast.Ident]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				called[callee(c.Fun)] = true
			}
			return true
		})
		ast.Inspect(f, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || k.TypesInfo.Uses[id] == nil {
				return true
			}
			s, ok := r.at(id.Pos())
			to, ours := r.defined(origin(k.TypesInfo.Uses[id]))
			if !ok || !ours || r.uses[s] {
				return true
			}
			r.uses[s] = true
			r.facts.Uses = append(r.facts.Uses, source.Use{Key: key(to), Path: s.Filename, Line: s.Line,
				Col: r.column(s), Call: called[id]})
			return true
		})
	}
}

// origin gives the method or field as it is written, not the one for List[int].
func origin(o types.Object) types.Object {
	switch x := o.(type) {
	case *types.Func:
		return x.Origin()
	case *types.Var:
		return x.Origin()
	}
	return o
}

// callee gives the name in f(x), a.f(x), f[int](x) and (f)(x).
func callee(e ast.Expr) *ast.Ident {
	switch x := e.(type) {
	case *ast.Ident:
		return x
	case *ast.SelectorExpr:
		return x.Sel
	case *ast.ParenExpr:
		return callee(x.X)
	case *ast.IndexExpr:
		return callee(x.X)
	case *ast.IndexListExpr:
		return callee(x.X)
	}
	return nil
}

func key(p token.Position) string { return fmt.Sprintf("%s:%d:%d", p.Filename, p.Line, p.Column) }
