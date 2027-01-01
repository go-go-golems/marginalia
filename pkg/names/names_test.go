package names

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/names/clang"
	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/stretchr/testify/require"
)

// a name can mean several things
const sample = `#define TWICE(x) ((x) * 2)
struct box { int size; };
/* Adds one. */
static int add(int size) { return size + 1; }
int main(void) {
    struct box b = {.size = add(3)};
    int add = b.size; /* "add" is a variable here */
    return TWICE(add);
}
`

func TestIndex(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("there is no clang")
	}
	d := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(d, "a.c"), []byte(sample), 0o600))
	in := source.Input{Root: d, Files: []string{"a.c"}, All: []string{"a.c"},
		Lines: func(string) []string { return strings.Split(sample, "\n") }, Stamp: func(string) string { return "" }}
	f, err := clang.New(d, "").Read(context.Background(), in)
	require.NoError(t, err)
	x := newIndex(in.All, nil, []text{scan("a.c", sample)}, []told{{"clang", f}})
	require.Empty(t, x.wrong)
	a := x.Detail("a.c/add")
	require.Equal(t, "clang", a.How)
	require.Equal(t, [][3]any{{"Adds one.", "a.c", 4}}, a.Comments)
	require.Equal(t, "main", a.Callers[0][0].(Brief).Name)
	require.Equal(t, "macro", x.Meaning("TWICE and nonsense", nil)["TWICE"].Kind)
	require.Len(t, x.Meaning("TWICE and nonsense", nil), 1)
	places(t, x)
}

// every place that is a link has the name in it
func places(t *testing.T, x *Index) {
	t.Helper()
	for p, rows := range x.links {
		for line, row := range rows {
			for _, l := range row {
				s := string([]rune(x.lines[p][line-1])[l.col-1:])
				require.True(t, strings.HasPrefix(s, l.n.name), "%s:%d:%d %s", p, line, l.col, l.n.id)
			}
		}
	}
}

func TestComment(t *testing.T) {
	ls := strings.Split(sample, "\n")
	require.Equal(t, "Adds one.", comment(ls, 4, 4))
	require.Equal(t, "", comment(ls, 5, 5))
	require.Equal(t, "one\ntwo", comment([]string{"int a; /* one", "        * two */"}, 1, 1))
	require.Equal(t, "", comment([]string{"int a; /* a's */", "int b;"}, 2, 2))
	require.Equal(t, "One.\nTwo.", comment([]string{"#!/bin/sh", "# One.", "# Two.", "f() {"}, 4, 4))
}

func TestPatterns(t *testing.T) {
	ls := strings.Split(sample, "\n")
	c := byPattern("x.c", ls)
	require.Contains(t, c, found{name: "add", line: 4, kind: "function"})
	require.Contains(t, c, found{name: "box", line: 2, kind: "type"})
	require.Contains(t, c, found{name: "TWICE", line: 1, kind: "macro"})
	require.Equal(t, []found{{name: "start", line: 1, kind: "label"}}, byPattern("x.S", []string{"start:", "    jmp start"}))
	require.Equal(t, []found{{name: "Get", line: 1, kind: "function"}, {name: "T", line: 2, kind: "type"}},
		byPattern("x.go", []string{"func (t *T) Get(x int) error {", "type T struct {"}))
	require.Equal(t, []found{{name: "App", line: 1, kind: "function"}, {name: "P", line: 2, kind: "type"}},
		byPattern("x.tsx", []string{"export function App() {", "interface P {"}))
}

func TestWords(t *testing.T) {
	get := func(p, s string) []string {
		var out []string
		for _, w := range words(p, s) {
			out = append(out, w.text)
		}
		return out
	}
	require.Equal(t, []string{"a", "d"}, get("x.c", `a("b"); /* c */ d`))
	require.Equal(t, []string{"a", "b"}, get("x.c", "a /*/ no */ b // c"))
	require.Equal(t, []string{"a", "b"}, get("x.py", "a # it's\nb"))
	require.Equal(t, []string{"a", "b"}, get("x.go", "a `x\ny` b"))
	require.Equal(t, []string{"a", "c", "d", "e", "f", "h"}, get("x.js", "a(`b ${c({d: `x${e} y`}.f)} g`, h)"))
	require.Equal(t, []string{"a", "b", "c", "d"}, get("x.js", "a(/x[/`]y/g, b / c / d)"))
	require.Equal(t, []string{"a", "b"}, get("x.js", "a = 'x' / b / 2"))
	w := words("x.c", "/* ü\n */ ü a.b(")
	require.Equal(t, word{line: 2, col: 9, text: "b", b2: "a", b1: ".", next: "("}, w[len(w)-1])
}

func TestGo(t *testing.T) {
	files := map[string][]string{
		"repo/repo.go": {"package repo", "func New() {", "\thelp()", "}", "func help() {}"},
		"cmd/main.go":  {"package main", "func main() {", "\trepo.New()", "\tother.New()", "}"},
	}
	paths, texts := []string{"cmd/main.go", "repo/repo.go"}, []text{}
	for _, p := range paths {
		texts = append(texts, scan(p, strings.Join(files[p], "\n")))
	}
	x := newIndex(paths, nil, texts, nil)
	d := x.Detail("repo/repo.go/New")
	require.Len(t, d.Uses, 1)
	require.Equal(t, [5]any{"cmd/main.go", 3, "repo.New()", "call", "main"}, d.Uses[0])
	require.Equal(t, "help", d.Calls[0].Name)
	places(t, x)
}

func TestSignature(t *testing.T) {
	for p, c := range map[string][2]string{
		"a.tsx": {"export function F({\n  a,\n}: {\n  a: 1;\n}) {\n  return a;\n}", "export function F({\n  a,\n}: {\n  a: 1;\n})"},
		"a.go":  {"func f(a int) (int, error) {\n\treturn 1, nil\n}", "func f(a int) (int, error)"},
		"a.c":   {"int f(int a,\n      int b) {\n}", "int f(int a,\n      int b);"},
		"a.py":  {"def f(a):\n    pass", "def f(a):"},
	} {
		ls := strings.Split(c[0], "\n")
		x := &Index{lines: map[string][]string{p: ls}}
		require.Equal(t, c[1], x.code(&name{kind: "function", span: span{p, 1, 1, len(ls)}}), p)
	}
}
