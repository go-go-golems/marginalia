package names

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/stretchr/testify/require"
)

func show(all []found) []string {
	out := []string{}
	for _, f := range all {
		out = append(out, fmt.Sprintf("%s %s %d-%d", f.kind, f.name, f.line, f.last))
	}
	return out
}

func TestRacketDefinitions(t *testing.T) {
	for text, want := range map[string]string{
		"(define (f x)\n  x)":                                               "function f 1-2",
		"(define ((f x) y) y)":                                              "function f 1-1",
		"(define f (lambda (x) x))":                                         "function f 1-1",
		"(define f\n  (λ (x) x))":                                           "function f 1-2",
		"(define c%\n  (class object%))":                                    "type c% 1-2",
		"(define empty? 1)":                                                 "variable empty? 1-1",
		"(define-values (p q) (values 1 2))":                                "variable p 1-1, variable q 1-1",
		"(define-syntax-rule (twice e) e)":                                  "macro twice 1-1",
		"(define-syntax (m stx) stx)":                                       "macro m 1-1",
		"(struct point (x y))":                                              "type point 1-1",
		"(struct circle point (r))":                                         "type circle 1-1",
		"(module+ test\n  (define (t) 1))":                                  "function t 2-2",
		"(define-level (trace) 1)":                                          "variable trace 1-1",
		"(begin (define a 1))":                                              "variable a 1-1",
		"#lang racket\n(define (g)\n)\n(define h 1)":                        "function g 2-3, variable h 4-4",
		"(define c (class object% (define/public (m x)\n x) (define n 1)))": "type c 1-2, function m 1-2",
		"(define (mix s%) (class s% (define/override ((m e) x) x)))":        "function mix 1-1, function m 1-1",
		// these define nothing for others
		"(define (f) (define x 1) (define (g) x) g)":                      "function f 1-1",
		"(let ([x 1]) (define y 2) y)":                                    "",
		"; (define a 1)":                                                  "",
		"#| (define a 1) #| (define b 1) |# (define c 1) |# (define d 1)": "variable d 1-1",
		"#;(define a 1) (define b 1)":                                     "variable b 1-1",
		"'(define a 1)":                                                   "",
		"`(define a ,(define b 1))":                                       "",
		"(define s \"(define a 1)\\\" (define b 1)\")":                    "variable s 1-1",
		"(define open #\\() (define close #\\))":                          "variable open 1-1, variable close 1-1",
		"(define r #rx\"(\") (define |a b| 1)":                            "variable r 1-1, variable |a b| 1-1",
		"(define h #<<END\n(define a 1)\nEND\n) (define b 2)":             "variable h 1-4, variable b 4-4",
		"(define v #(1 (2))) (define w #hash((a . 1)))":                   "variable v 1-1, variable w 1-1",
		"(define":                           "",
		"(define (f":                        "function f 1-1",
		") (define a 1)":                    "variable a 1-1",
		"(define f (let () (lambda () 1)))": "variable f 1-1",
	} {
		require.Equal(t, want, strings.Join(show(defined(readRacket(text))), ", "), text)
	}
}

func TestRacketWords(t *testing.T) {
	all := map[string]string{}
	for _, w := range words("a.rkt", "(define (total cart) ; total\n  (for/sum ([x 'total]) (+ x (item-price! \"total\" `(a ,b) total))))") {
		all[w.text] += fmt.Sprintf("%d:%d%s ", w.line, w.col, w.b1)
	}
	require.Equal(t, map[string]string{"define": "1:2( ", "total": "1:10( 2:59 ", "cart": "1:16 ", "for/sum": "2:4( ", "x": "2:14 2:28 ",
		"+": "2:26( ", "item-price!": "2:31( ", "b": "2:56 "}, all)
}

// whatever stands in a file, reading it ends
func TestRacketEnds(t *testing.T) {
	for _, s := range []string{"(", "'", "`(,", "\"", "#\\", "#|", "#;", "#<<", "#<<E\nE", "|", "\\", "#(", "#rx\"", "#lang", ",@", "#'", "\"\\"} {
		readRacket(s)
		readRacket("(a " + s + " b)")
	}
	readRacket(strings.Repeat("(", 1_000_000))
	readRacket(strings.Repeat("'", 1_000_000))
	require.Len(t, readRacket(strings.Repeat("(", 100)+strings.Repeat(")", 100)), 1)
}

func TestRacketIndex(t *testing.T) {
	files := map[string]string{
		"shop/cart.rkt":  "#lang racket\n;; What it costs.\n(define (total-of cart)\n  (apply + cart))\n(define empty? null?)\n",
		"shop/main.rkt":  "(total-of '(1 2))\n(map total-of (list))\n(define (every) (total-of 1))\n",
		"other/a.rkt":    "(total-of 1)",
		"shop/shape.rkt": "(define s% (class object% (define/public (draw x) x) (define/public (area) 1)))\n(define t% (class object% (define/public (draw x) x)\n(define/public (move) 1)))\n(define (move x) x)\n",
		"shop/use.rkt":   "(define (use) (draw 1))\n(area (new s%))\n",
		"map.c":          "int all_items(int a) {\n  return a;\n}\n",
	}
	paths, texts := []string{}, []text{}
	for _, p := range []string{"map.c", "other/a.rkt", "shop/cart.rkt", "shop/main.rkt", "shop/shape.rkt", "shop/use.rkt"} {
		paths, texts = append(paths, p), append(texts, scan(p, files[p]))
	}
	x := newIndex(paths, nil, texts, nil)
	id := "shop/cart.rkt/total-of"
	require.Equal(t, [][4]any{{1, 2, 0, false}, {2, 6, 0, false}, {3, 10, 1, true}, {3, 18, 0, false}}, x.File("shop/main.rkt").Links)
	require.Empty(t, x.File("other/a.rkt").Links, "another folder")
	require.Equal(t, 4, x.names[id].last)
	d := x.told([]Brief{x.names[id].brief()})
	require.Equal(t, "What it costs.", d[0].About)

	means := func(s string) map[string]string {
		out := map[string]string{}
		for w, b := range x.Meaning(s, nil) {
			out[w] = b.ID
		}
		return out
	}
	require.Equal(t, map[string]string{"total-of": id, "empty?": "shop/cart.rkt/empty?"}, means("Is `(total-of cart)` right? See `empty?`."))
	require.Equal(t, map[string]string{"total-of": id}, means("It is total-of."))
	require.Equal(t, map[string]string{"total_of": id}, means("`total_of` in both languages"))
	require.Equal(t, map[string]string{"all_items": "map.c/all_items"}, means("all_items, and all-items is a difference"))

	// draw belongs to two classes, area to one, and move is also a function
	require.Equal(t, map[string]string{"area": "shop/shape.rkt/area", "move": "shop/shape.rkt/move:4"}, means("`(draw x)`, `(move x)` and `(area x)`"))
	require.Equal(t, [][4]any{{2, 12, 1, false}}, x.File("shop/use.rkt").Links[1:])
}

// Two classes of one file can have the same method. It is meant in its own class, and elsewhere by nobody.
func TestRacketClasses(t *testing.T) {
	file := `(define a% (class object%
  (define/public (draw x) (grow x))
  (define/public (grow x) (send this draw x))))
(define b% (class object%
  (define/public (draw x) (send (new a%) draw x))
  (define/public (size) (draw 1))))
(define (size) 3)
(define (use x) (send x draw 1) (send x grow) (send x size) (size))
`
	x := newIndex([]string{"a.rkt"}, nil, []text{scan("a.rkt", file)}, nil)
	got := []string{}
	for line := 1; line <= 8; line++ {
		for _, l := range x.links["a.rkt"][line] {
			if n := l.n; n.of != "" || n.name == "size" {
				got = append(got, fmt.Sprintf("%d:%d %s of %q", line, l.col, n.name, n.of))
			}
		}
	}
	require.Equal(t, []string{
		`2:19 draw of "a%"`, `2:28 grow of "a%"`,
		`3:19 grow of "a%"`, `3:38 draw of "a%"`,
		`5:19 draw of "b%"`, // what (new a%) is, nobody knows
		`6:19 size of "b%"`, `6:26 draw of "b%"`,
		`7:10 size of ""`,
		`8:41 grow of "a%"`, // the only one
		`8:55 size of "b%"`, `8:62 size of ""`,
	}, got)
}

// A folder with Racket code: RACKET=…/support go test ./pkg/names -run TestRacketFolder -v
func TestRacketFolder(t *testing.T) {
	root := os.Getenv("RACKET")
	if root == "" {
		t.Skip("RACKET names no folder")
	}
	n := 0
	require.NoError(t, filepath.Walk(root, func(p string, _ os.FileInfo, err error) error {
		if err != nil || !isRacket(p) {
			return err
		}
		b, err := os.ReadFile(p)
		require.NoError(t, err)
		x := scan(p, string(b))
		for _, f := range x.found {
			require.NotZero(t, source.Column(x.lines[f.line-1], f.name), "%s: %v", p, f)
		}
		for _, w := range words(p, string(b)) {
			require.True(t, source.Stands(x.lines, w.line, w.col, w.text), "%s: %v", p, w)
		}
		// nothing at the left edge is forgotten
		for i, l := range x.lines {
			if strings.HasPrefix(l, "(define") || strings.HasPrefix(l, "(struct") {
				ok := false
				for _, f := range x.found {
					ok = ok || f.line >= i+1 && f.line <= i+3
				}
				if !ok {
					t.Logf("%s:%d: nothing defined by %s", p, i+1, l)
				}
			}
		}
		n += len(x.found)
		return nil
	}))
	t.Logf("%d definitions", n)
}
