package lines

import (
	"context"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/stretchr/testify/require"
)

func input(root string, files map[string]string) source.Input {
	in := source.Input{Root: root, Lines: func(p string) []string { return strings.Split(files[p], "\n") }}
	in.Files = slices.Sorted(maps.Keys(files))
	return in
}

func TestParse(t *testing.T) {
	in := input("", map[string]string{"a.lua": "add(1)\nfunction add(x)\nend"})
	f, err := parse([]byte(`{"use": "k", "path": "a.lua", "line": 1, "call": true}

{"def": "k", "name": "add", "kind": "function", "path": "a.lua", "line": 2}`), in)
	require.NoError(t, err)
	require.Equal(t, []source.Use{{Key: "k", Path: "a.lua", Line: 1, Col: 1, Call: true}}, f.Uses)
	require.Equal(t, []source.Def{{Key: "k", Name: "add", Kind: "function", Path: "a.lua", Line: 2, Col: 10, First: 2, Last: 3}}, f.Defs)
	require.True(t, f.Read["a.lua"])
	for _, bad := range []string{`no JSON`, `{"def": "k", "nmae": "x"}`, `{"path": "a", "line": 1}`, `{"def": "k", "use": "k"}`,
		`{"def": "k", "name": "x", "kind": "thing", "path": "a", "line": 1}`, `{"use": "k", "path": "a", "line": 0}`} {
		_, err := parse([]byte("\n"+bad), in)
		require.ErrorContains(t, err, "line 2 of its output", bad)
	}
}

// the example for Python, which is also the one in the help
func TestPython(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("there is no python3")
	}
	files := map[string]string{
		"shop/cart.py": "LIMIT = 3\n\nclass Cart:\n    def add(self, x):\n        self.check(x)\n\n    def check(self, x):\n        return x < LIMIT\n",
		"main.py":      "from shop.cart import Cart, LIMIT\nimport shop.cart as c\n\ndef run(LIMIT):\n    'ü'; Cart()\n    return LIMIT + c.LIMIT\n",
		"wrong.py":     "def (:\n",
	}
	d := t.TempDir()
	for p, s := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(d, p)), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(d, p), []byte(s), 0o600))
	}
	at, err := filepath.Abs("../../../examples/python-names")
	require.NoError(t, err)
	in := input(d, files)
	f, err := Lines{Command: []string{at}}.Read(context.Background(), in)
	require.NoError(t, err)
	require.Equal(t, map[string]bool{"main.py": true, "shop/cart.py": true}, f.Read)
	names := map[string]string{}
	for _, d := range f.Defs {
		names[d.Key] = d.Name
		require.True(t, source.Stands(in.Lines(d.Path), d.Line, d.Col, d.Name), d)
	}
	for _, u := range f.Uses {
		require.True(t, source.Stands(in.Lines(u.Path), u.Line, u.Col, names[u.Key]), u)
	}
	cart := "shop/cart.py:"
	require.ElementsMatch(t, []source.Use{
		{Key: cart + "Cart.check", Path: "shop/cart.py", Line: 5, Col: 14, Call: true},
		{Key: cart + "LIMIT", Path: "shop/cart.py", Line: 8, Col: 20},
		{Key: cart + "Cart", Path: "main.py", Line: 5, Col: 10, Call: true},
		{Key: cart + "LIMIT", Path: "main.py", Line: 6, Col: 22},
	}, f.Uses, "LIMIT in run() is a parameter")
}

func TestRacket(t *testing.T) {
	if exec.Command("racket", "-l", "racket/base", "-l", "drracket/check-syntax").Run() != nil {
		t.Skip("there is no racket, or only a small one")
	}
	files := map[string]string{
		"shop/cart.rkt": `#lang racket
(provide total two cart% (struct-out item))
(define limit 3)
(struct item (price))
(define-syntax-rule (two define-it) (list define-it define-it))
(define ((total cart) limit)
  (+ limit (item-price cart)))
(define cart%
  (class object%
    (super-new)
    (define/public (add x) (check x))
    (define/private (check x)
      (send this add x)
      (send (new cart%) add 'check)
      (list (add x) limit))))
`,
		"main.rkt": `#lang racket
(require (prefix-in c: "shop/cart.rkt") (only-in "shop/cart.rkt" [total sum] total))
(define (run limit)
  "ü" (total (item limit)) '(total)
  (let loop ([i 0]) (loop (c:total (c:item-price i)))))
(define item list)
`,
		"point.rkt": `#lang racket
(provide (contract-out [struct point ((x number?))] [far (-> point? any)]))
(struct point (x))
(define (far p) (match p [(point x) '(point x)]))
`,
		"way.rkt": `#lang racket
(require "point.rkt")
(define (way p)
  (match p
    [(point x) (point-x (point (far p)))]))
`,
		"wrong.rkt": "#lang racket\n(define (",
		"lib.rkt":   "#lang racket\n(require not-installed-here)\n(define a 1)",
		"data.rkt":  "(define a 1)",
	}
	d := t.TempDir()
	write := func(p, s string) {
		files[p] = s
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(d, p)), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(d, p), []byte(s), 0o600))
	}
	for p, s := range files {
		write(p, s)
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	at, err := filepath.Abs("../../../examples/racket-names")
	require.NoError(t, err)
	// kind, name, lines, and its uses; a call has ( behind it. What only-in names is no use
	read := func() map[string]string {
		in := input(d, files)
		f, err := Lines{Command: []string{at}}.Read(context.Background(), in)
		require.NoError(t, err)
		require.Equal(t, map[string]bool{"main.rkt": true, "shop/cart.rkt": true, "point.rkt": true, "way.rkt": true}, f.Read)
		out, names := map[string]string{}, map[string]string{}
		for _, d := range f.Defs {
			names[d.Key] = d.Name
			require.True(t, source.Stands(in.Lines(d.Path), d.Line, d.Col, d.Name), d)
			out[fmt.Sprintf("%s:%d-%d %s %s", d.Path, d.Line, d.Last, d.Kind, d.Name)] = ""
		}
		for _, u := range f.Uses {
			l := ""
			for _, d := range f.Defs {
				if d.Key == u.Key {
					l = fmt.Sprintf("%s:%d-%d %s %s", d.Path, d.Line, d.Last, d.Kind, d.Name)
				}
			}
			out[l] += fmt.Sprintf(" %s:%d", u.Path[:1], u.Line)
			if u.Call {
				out[l] += "("
			}
		}
		return out
	}
	first := read()
	for l, uses := range map[string]string{
		"shop/cart.rkt:3-3 variable limit":   " s:15",
		"shop/cart.rkt:4-4 type item":        " s:2 s:7( m:5(",
		"shop/cart.rkt:5-5 macro two":        " s:2",
		"shop/cart.rkt:6-7 function total":   " s:2 m:4( m:5(",
		"shop/cart.rkt:8-15 type cart%":      " s:2 s:14",
		"shop/cart.rkt:11-11 function add":   " s:13 s:15(",
		"shop/cart.rkt:12-15 function check": " s:11(",
		"point.rkt:3-3 type point":           " p:2 p:2 p:4( w:5( w:5( w:5(",
		"point.rkt:4-4 function far":         " p:2 w:5(",
		"main.rkt:6-6 variable item":         " m:4(",
		"main.rkt:3-5 function run":          "",
		"main.rkt:5-5 local loop":            " m:5(",
	} {
		require.Contains(t, first, l)
		sorted := func(s string) []string { f := strings.Fields(s); slices.Sort(f); return f }
		require.Equal(t, sorted(uses), sorted(first[l]), l)
	}
	require.Equal(t, first, read(), "from what was kept")

	// a file that has not changed itself requires one that has
	write("shop/cart.rkt", "#lang racket\n; a new line\n"+strings.TrimPrefix(files["shop/cart.rkt"], "#lang racket\n"))
	require.Contains(t, read(), "shop/cart.rkt:7-8 function total")
	write("shop/cart.rkt", strings.ReplaceAll(files["shop/cart.rkt"], "(total", "(totals"))
	in := input(d, files)
	f, err := Lines{Command: []string{at}}.Read(context.Background(), in)
	require.NoError(t, err)
	require.NotContains(t, f.Read, "main.rkt", "it requires a name that is gone")
}
