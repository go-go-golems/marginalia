package script

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/stretchr/testify/require"
)

// changing is a repository whose script changes while somebody uses it.
type changing struct {
	t    *testing.T
	s    *Script
	root string
}

func (c changing) write(p, text string) {
	c.t.Helper()
	full := filepath.Join(c.root, p)
	require.NoError(c.t, os.MkdirAll(filepath.Dir(full), 0o700))
	require.NoError(c.t, os.WriteFile(full, []byte(text), 0o600))
	time.Sleep(often + 20*time.Millisecond)
}

func (c changing) tickets() string {
	return drawn(c.s.Folders(context.Background())["/tickets"], "")
}

const byYear = `import { by } from "marginalia";
import { name } from "./lib/name.js";
export default s => s.tickets(t => t.folders(by.year, f => f.title(name)));`

func aChanging(t *testing.T) changing {
	t.Helper()
	_, s, d := attached(t, files{"a.go": "package a\n\nfunc Run() {}\n",
		"ttmp/2026/02/03/XG-10--b/index.md": aTicket("XG-10", "active", "js"),
		".marginalia.d/10-t.js":             byYear,
		".marginalia.d/lib/name.js":         `export const name = y => "In " + y;`,
	})
	c := changing{t, s, d}
	require.Equal(t, "In 2026 /tickets/2026 1\n  - XG-10--b\n", c.tickets())
	require.Empty(t, s.Problems())
	return c
}

func TestNewRules(t *testing.T) {
	t.Parallel()
	c, ctx := aChanging(t), context.Background()
	was := c.s.Version(ctx)
	require.Equal(t, was, c.s.Version(ctx))
	c.write(".marginalia.d/lib/name.js", `export const name = y => "Year " + y;`)
	require.Equal(t, "Year 2026 /tickets/2026 1\n  - XG-10--b\n", c.tickets(), "a file that the script imports")
	require.NotEqual(t, was, c.s.Version(ctx))

	c.write(".marginalia.d/20-more.js", `export default s => s.sidebar(b => b.file("**/*.md", f => f.label("A text")));`)
	require.Len(t, c.s.Labels(ctx).Names, 1, "another part")
	require.NoError(t, os.Remove(filepath.Join(c.root, ".marginalia.d/20-more.js")))
	time.Sleep(often + 20*time.Millisecond)
	require.Empty(t, c.s.Labels(ctx).Names, "and it is gone")
}

// The rules about the source can come and go, too, and they know its names.
func TestNewRulesAboutTheSource(t *testing.T) {
	t.Parallel()
	c, ctx := aChanging(t), context.Background()
	chosen := func() (map[string]names.Brief, error) {
		return c.s.Choose(ctx, "Run", map[string][]names.Brief{"Run": {{ID: "a.go/Run", Name: "Run"}}})
	}
	m, err := chosen()
	require.NoError(t, err)
	require.Nil(t, m, "no rule yet")
	c.write(".marginalia.d/20-more.js", `import { symbols } from "marginalia";
export default s => s.source(x => x.choose(() => null)).page("P", p => p.at("/p").list(symbols("*.go")));`)
	m, err = chosen()
	require.NoError(t, err)
	require.Equal(t, map[string]names.Brief{}, m)
	require.Empty(t, c.s.Problems(), "no restart is needed")
	require.Equal(t, "- Run | function |  | /src/a.go#L3\n", written(aPage(t, c.s, "").Blocks, ""))
}

func TestMistakesInNewRules(t *testing.T) {
	t.Parallel()
	c := aChanging(t)
	was, ctx := c.tickets(), context.Background()
	wrong := func(about, text string) {
		t.Helper()
		require.Equal(t, was, c.tickets(), "the rules from before count")
		p := c.s.Problems()
		require.Len(t, p, 1)
		require.Contains(t, p[0].About, about)
		require.Contains(t, p[0].Text, text)
	}
	c.write(".marginalia.d/10-t.js", `export default s => s.ticket(t => t);`)
	wrong("a mistake", "Did you mean \"tickets\"?\n  It has: ")
	v := c.s.Version(ctx)
	time.Sleep(2 * often)
	require.Equal(t, v, c.s.Version(ctx), "the same mistake is not tried again")

	// a file that is missing, and then is there
	c.write(".marginalia.d/10-t.js", `import { x } from "./lib/x.js"; export default s => s.tickets(t => t.folders(x));`)
	wrong("a mistake", `there is no file "./lib/x.js"`)
	c.write(".marginalia.d/lib/x.js", `export const x = t => t.id;`)
	require.Equal(t, "XG-10 /tickets/XG-10 1\n  - XG-10--b\n", c.tickets())
	require.Empty(t, c.s.Problems())

	was = c.tickets()
	c.write(".marginalia.d/20-more.js", `export default s => s.lead("Other words");`)
	wrong("other settings", "")
	c.write(".marginalia.d/20-more.js", `export default s => s;`)
	require.Equal(t, was, c.tickets())
	require.Empty(t, c.s.Problems(), "the settings are as at the start")

	c.write(".marginalia.yaml", "title: x")
	wrong("a mistake", ".marginalia.d and .marginalia.yaml exist: keep one of them")
	require.NoError(t, os.Remove(filepath.Join(c.root, ".marginalia.yaml")))
	require.NoError(t, os.Rename(filepath.Join(c.root, ".marginalia.d"), filepath.Join(c.root, "away")))
	time.Sleep(often + 20*time.Millisecond)
	require.Equal(t, "Tue 3 February 2026 /tickets/2026-02-03 1\n  - XG-10--b\n", c.tickets(), "without a script, the pack counts")
	require.Empty(t, c.s.Problems())
	was = c.tickets()
	c.write(".marginalia.yaml", "title: x")
	wrong("The script is gone", "")
	c.write(".marginalia.yaml", "packs: []")
	wrong("The script is gone", "")
}

// Many ask while the script changes again and again. This is for go test -race.
func TestNewRulesWhileOthersAsk(t *testing.T) {
	t.Parallel()
	c := aChanging(t)
	ctx := context.Background()
	var all sync.WaitGroup
	var done atomic.Bool
	defer all.Wait()
	defer done.Store(true)
	for range 20 {
		all.Go(func() {
			for !done.Load() {
				f := c.s.Folders(ctx)["/tickets"]
				if f.Error != "" || len(f.Folders) != 1 {
					t.Errorf("%+v", f)
				}
				c.s.Labels(ctx)
				c.s.Problems()
				time.Sleep(time.Millisecond)
			}
		})
	}
	for i := range 5 {
		was := c.s.Version(ctx)
		c.write(".marginalia.d/lib/name.js", `export const name = y => y + "/`+string(rune('a'+i))+`";`)
		require.Eventually(t, func() bool { return c.s.Version(ctx) != was }, 20*time.Second, 20*time.Millisecond)
	}
}
