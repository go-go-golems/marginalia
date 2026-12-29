package lines

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/stretchr/testify/require"
)

func input(root string, files map[string]string) source.Input {
	in := source.Input{Root: root, Lines: func(p string) []string { return strings.Split(files[p], "\n") }}
	for _, p := range []string{"a.lua", "main.py", "shop/cart.py", "wrong.py"} {
		if _, ok := files[p]; ok {
			in.Files = append(in.Files, p)
		}
	}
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
