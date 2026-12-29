package names

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// a name can mean several things
const source = `#define TWICE(x) ((x) * 2)
struct box { int size; };
/* Adds one. */
static int add(int size) { return size + 1; }
int main(void) {
    struct box b = {.size = add(3)};
    int add = b.size; /* "add" is a variable here */
    return TWICE(add);
}
`

func TestClang(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("there is no clang")
	}
	d, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(d, "a.c"), []byte(source), 0o600))
	u := compile(context.Background(), d, []string{"clang", "-std=c11", "a.c"})
	require.NotNil(t, u)
	for at, want := range map[spot][3]any{
		{"a.c", 6, 29}: {"function", 4, "call"},
		{"a.c", 7, 17}: {"member", 2, "use"},
		{"a.c", 8, 18}: {"local", 7, "use"},
		{"a.c", 4, 35}: {"parameter", 4, "use"},
	} {
		to := u.uses[at]
		require.NotEmpty(t, u.decls[to.key], at)
		require.Equal(t, want, [3]any{u.decls[to.key][0].kind, u.decls[to.key][0].line, to.how}, at)
	}
	x := newIndex([]string{"a.c"}, nil, func(string) []string { return strings.Split(source, "\n") }, []*unit{u})
	a := x.Detail("a.c/add")
	require.Equal(t, "clang", a.How)
	require.Equal(t, [][3]any{{"Adds one.", "a.c", 4}}, a.Comments)
	require.Equal(t, "main", a.Callers[0][0].(Brief).Name)
	require.Equal(t, "macro", x.Meaning("TWICE and nonsense")["TWICE"].Kind)
	require.Len(t, x.Meaning("TWICE and nonsense"), 1)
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

func TestForeignCommands(t *testing.T) {
	require.Equal(t, []string{"/usr/bin/clang-18", "a.c"}, safe("/r", []string{"/usr/bin/clang-18", "a.c"}))
	for _, bad := range []string{"/r/clang", "./clang", "../r/clang", "/bin/sh", "gcc", "/usr/bin/../../r/clang"} {
		require.Equal(t, []string{"clang", "a.c"}, safe("/r", []string{bad, "a.c"}), bad)
	}
	for _, bad := range []string{"-fplugin=x.so", "-load", "@more", "-B.", "--config=x"} {
		require.Nil(t, safe("/r", []string{"clang", bad, "a.c"}), bad)
	}
	require.Equal(t, []string{"clang", "-DX=a b", "c.c"}, split(`clang "-DX=a b"  c.c`))
}

func TestComment(t *testing.T) {
	ls := strings.Split(source, "\n")
	require.Equal(t, "Adds one.", comment(ls, 4, 4))
	require.Equal(t, "", comment(ls, 5, 5))
	require.Equal(t, "one\ntwo", comment([]string{"int a; /* one", "        * two */"}, 1, 1))
	require.Equal(t, "", comment([]string{"int a; /* a's */", "int b;"}, 2, 2))
	require.Equal(t, "One.\nTwo.", comment([]string{"#!/bin/sh", "# One.", "# Two.", "f() {"}, 4, 4))
}

func TestPatterns(t *testing.T) {
	ls := strings.Split(source, "\n")
	c := byPattern("x.c", ls)
	require.Contains(t, c, found{"add", 4, "function"})
	require.Contains(t, c, found{"box", 2, "type"})
	require.Contains(t, c, found{"TWICE", 1, "macro"})
	require.Equal(t, []found{{"start", 1, "label"}}, byPattern("x.S", []string{"start:", "    jmp start"}))
	require.Equal(t, []found{{"Get", 1, "function"}, {"T", 2, "type"}},
		byPattern("x.go", []string{"func (t *T) Get(x int) error {", "type T struct {"}))
	require.Equal(t, []found{{"App", 1, "function"}, {"P", 2, "type"}},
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
	x := newIndex([]string{"cmd/main.go", "repo/repo.go"}, nil, func(p string) []string { return files[p] }, nil)
	d := x.Detail("repo/repo.go/New")
	require.Len(t, d.Uses, 1)
	require.Equal(t, [5]any{"cmd/main.go", 3, "repo.New()", "call", "main"}, d.Uses[0])
	require.Equal(t, "help", d.Calls[0].Name)
	places(t, x)
}
