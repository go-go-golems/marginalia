package script

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/stretchr/testify/require"
)

var source = files{
	"a/one.go": "package a\n\n// Run does it.\n// Always.\nfunc Run() {}\n\ntype Box struct{}\n\nfunc getB() {}\n",
	"b/two.go": "package b\n\ntype Run struct{}\n\nfunc getA() {}\nfunc other() {}\n",
}

func TestSymbols(t *testing.T) {
	t.Parallel()
	const begin = `const { site, symbols } = require("marginalia");
const get = symbols("*/*.go").where(s => /^get/.test(s.name));
module.exports = site("x")`
	for name, x := range map[string]struct{ script, is string }{
		"example 13 of the guide": {begin + `.page("P", p => p.at("/p").text(c => c.get(get).length + " handlers")
  .table(get.order((a, b) => a.name < b.name ? -1 : 1), { Handler: s => s.name, Place: s => s.path + ":" + s.line }));`, `
2 handlers
Handler | Place
getA | b/two.go:5
getB | a/one.go:9
`},
		"in the order of the files, with links": {begin + `.page("P", p => p.at("/p").list(symbols("a/**"), s => ({ about: s.about })));`, `
- Run | function | Run does it.
Always. | /src/a/one.go#L5
- Box | type |  | /src/a/one.go#L7
- getB | function |  | /src/a/one.go#L9
`},
		"by their names, small and large letters alike": {begin + `.page("P", p => p.at("/p").list(symbols("b/*").order("name").take(2)));`, `
- getA | function |  | /src/b/two.go#L5
- other | function |  | /src/b/two.go#L6
`},
		"a symbol has no date": {begin + `.page("P", p => p.at("/p").list(symbols("b/*").newest()));`, `
page "P": a symbol has no "date". Did you mean "name"?
  It has: id, name, kind, path, line, about
`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, s, _ := attached(t, with(source, files{Name: x.script}))
			require.Equal(t, strings.TrimPrefix(x.is, "\n"), written(aPage(t, s, "").Blocks, ""))
		})
	}
	_, _, err := load(t, files{Name: begin + `.page("P", p => p.at("/p").list(symbols("[a")));`})
	require.ErrorContains(t, err, "symbols: \"[a\" is not a pattern for files\n  at .marginalia.js:3")
}

func TestLinkToASymbol(t *testing.T) {
	t.Parallel()
	_, s, _ := attached(t, with(source, files{Name: linkScript +
		`.link("s", l => l.match(/:(\w+):/).to((m, repo) => repo.symbol(m[1])).hint((m, x) => x.kind + ", " + x.about));`}))
	require.Equal(t, ":Run: > /src/a/one.go#L5 function, Run does it.\nAlways.\n:getA: > /src/b/two.go#L5 function,", leads(s, "", ":Run: :getA: :none:"))
}

func TestChoose(t *testing.T) {
	t.Parallel()
	for name, x := range map[string]struct{ script, is, err string }{
		"without a rule": {`;`, "Box=a/one.go Run=a/one.go", ""},
		"example 7 of the guide": {`.source(s => s.choose((word, all, text) => {
    if (word === "Box") return null;
    return all.find(n => text.includes(n.path.split("/")[0] + "/")) ?? all[0]; }));`, "Run=b/two.go", ""},
		"nothing at all":   {`.source(s => s.choose(() => {}));`, "", ""},
		"something else":   {`.source(s => s.choose((word, all) => word));`, "Box=a/one.go Run=a/one.go", `choose has to give one of the symbols for "`},
		"a mistake":        {`.source(s => s.choose((word, all) => all[0].file));`, "Box=a/one.go Run=a/one.go", `a symbol has no "file". Did you mean "line"?`},
		"with other words": {`.source(s => s.without("b").choose((word, all) => all.at(-1)));`, "Box=a/one.go Run=a/one.go", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, s, _ := attached(t, with(source, files{Name: linkScript + x.script}))
			var err error
			const text = "Run and Box of b/two.go"
			m := s.rules.names.Of("").Meaning(text, func(words map[string][]names.Brief) map[string]names.Brief {
				var out map[string]names.Brief
				out, err = s.Choose(context.Background(), text, words)
				return out
			})
			out := []string{}
			for _, w := range slices.Sorted(maps.Keys(m)) {
				out = append(out, fmt.Sprintf("%s=%s", w, m[w].Path))
			}
			require.Equal(t, x.is, strings.Join(out, " "))
			if x.err == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, x.err)
			}
		})
	}
}
