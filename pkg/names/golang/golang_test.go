package golang

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/stretchr/testify/require"
)

var files = map[string]string{
	"go.mod":     "module example.com/shop\n\ngo 1.24\n",
	"cart/c.go":  "package cart\n\ntype Cart[T any] struct{ all []T }\n\nfunc (c *Cart[T]) Add(x T) { c.all = append(c.all, x) }\n\ntype Bag struct{}\n\nfunc (Bag) Add(int) {}\n",
	"main.go":    "package main\n\nimport \"example.com/shop/cart\"\n\nfunc main() {\n\tc := cart.Cart[int]{}\n\t/* ü */ c.Add(1)\n\tf := c.Add\n\tf(2)\n\tcart.Bag{}.Add(3)\n}\n",
	"m_test.go":  "package main\n\nimport \"testing\"\n\nfunc TestMain_(t *testing.T) { main() }\n",
	"old/go.mod": "module example.com/old\n\ngo 1.24\n",
	"old/o.go":   "package old\n\nimport \"example.com/gone\"\n\nfunc Use() { gone.Do(); help() }\n\nfunc help() {}\n",
	"app/go.mod": "module example.com/app\n\ngo 1.24\n\nrequire example.com/shop v0.0.0\n\nreplace example.com/shop => ../\n",
	"app/a.go":   "package app\n\nimport \"example.com/shop/cart\"\n\nfunc Run() { cart.Bag{}.Add(4) }\n",
	"alone.go":   "//go:build never\n\npackage main\n",
}

func TestGo(t *testing.T) {
	in := source.Input{Root: t.TempDir(), Lines: func(p string) []string { return strings.Split(files[p], "\n") }}
	for p, s := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(in.Root, p)), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(in.Root, p), []byte(s), 0o600))
		in.All = append(in.All, p)
		if strings.HasSuffix(p, ".go") {
			in.Files = append(in.Files, p)
		}
	}
	slices.Sort(in.All)
	slices.Sort(in.Files)
	f, err := Go{}.Read(context.Background(), in)
	require.ErrorContains(t, err, "example.com/gone", "a library is missing, and the rest is read")
	require.Equal(t, map[string]bool{"cart/c.go": true, "main.go": true, "m_test.go": true, "old/o.go": true, "app/a.go": true}, f.Read)
	defs := map[string]source.Def{}
	for _, d := range f.Defs {
		require.NotContains(t, defs, d.Key, "a file in two packages is told once")
		defs[d.Key] = d
		require.True(t, source.Stands(in.Lines(d.Path), d.Line, d.Col, d.Name), d)
	}
	got := map[string][3]any{}
	for _, u := range f.Uses {
		d := defs[u.Key]
		require.True(t, source.Stands(in.Lines(u.Path), u.Line, u.Col, d.Name), u)
		got[strings.TrimSpace(in.Lines(u.Path)[u.Line-1])+" "+d.Name] = [3]any{d.Kind, d.Of, u.Call}
	}
	require.Equal(t, [3]any{"function", "Cart", true}, got["/* ü */ c.Add(1) Add"])
	require.Equal(t, [3]any{"function", "Cart", false}, got["f := c.Add Add"])
	require.Equal(t, [3]any{"function", "Bag", true}, got["cart.Bag{}.Add(3) Add"])
	require.Equal(t, [3]any{"function", "Bag", true}, got["func Run() { cart.Bag{}.Add(4) } Add"],
		"its module is read before the one that it uses")
	require.Equal(t, [3]any{"local", "", true}, got["f(2) f"])
	require.Equal(t, [3]any{"function", "", true}, got["func TestMain_(t *testing.T) { main() } main"])
	require.Equal(t, [3]any{"function", "", true}, got["func Use() { gone.Do(); help() } help"])
}
