package names

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/stretchr/testify/require"
)

// a source for a language that nobody knows. It waits for the file "go", notes that it
// was started, and tells what stands in "facts".
const teller = `#!/bin/sh
echo started >>started
while [ ! -e go ]; do sleep 0.01; done
cat facts
`

type fixture struct {
	*testing.T
	root string
	c    *config.Config
	n    *Names
}

func (f fixture) write(p, s string) {
	require.NoError(f, os.WriteFile(filepath.Join(f.root, p), []byte(s), 0o700)) // #nosec G306 -- it is run
}

func (f fixture) started() int {
	b, _ := os.ReadFile(filepath.Join(f.root, "started"))
	return len(b) / len("started\n")
}

func start(t *testing.T) fixture {
	t.Helper()
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	f := fixture{T: t, root: t.TempDir()}
	f.write(config.Name, `names: [{files: "*.moo", command: [./teller]}]`)
	f.write(".gitignore", "started\ngo\nfacts\n")
	f.write("teller", teller)
	f.write("a.moo", "to add x\n  add 1\n")
	f.write("b.moo", "add 2\n")
	f.write("facts", `{"def": "add", "name": "add", "kind": "function", "path": "a.moo", "line": 1}
{"use": "add", "path": "a.moo", "line": 2, "call": true}
{"use": "add", "path": "b.moo", "line": 1, "call": true}
{"use": "add", "path": "b.moo", "line": 1, "col": 2}
{"use": "print", "path": "b.moo", "line": 1, "col": 1}
{"use": "add", "path": "../b.moo", "line": 1, "col": 1}
`)
	for _, w := range [][]string{{"init", "-q"}, {"add", "."}} {
		require.NoError(t, exec.Command("git", append([]string{"-C", f.root}, w...)...).Run()) // #nosec G204
	}
	c, err := config.Load(f.root)
	require.NoError(t, err)
	r, err := repo.New(c)
	require.NoError(t, err)
	f.c, f.n = c, New(c, r)
	t.Cleanup(f.n.Close)
	return f
}

func (f fixture) complete() *Index {
	f.Helper()
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	x, err := f.n.Complete(ctx, "")
	require.NoError(f, err)
	return x
}

func TestBackground(t *testing.T) {
	f := start(t)
	require.Empty(t, f.complete().order)
	require.Zero(t, f.started(), "nothing runs without permission")

	require.NoError(t, f.c.Allow(true))
	v := f.n.Version()
	for range 3 { // no question waits, and one start is enough for all
		require.Empty(t, f.n.Of("").File("b.moo").Links)
	}
	require.Equal(t, v, f.n.Version())
	f.write("go", "")
	x := f.complete()
	require.Greater(t, f.n.Version(), v)
	require.Equal(t, 1, f.started())
	require.Equal(t, [][4]any{{1, 1, 0, false}}, x.File("b.moo").Links)
	d := x.Detail("a.moo/add")
	require.Equal(t, "lines", d.How)
	require.Len(t, d.Uses, 2)
	r := f.n.Reports("")[0]
	require.Equal(t, []string{"b.moo:1:2 is not add"}, r.Wrong)
	require.Equal(t, [4]int{2, 1, 5, 1}, [4]int{r.Count, r.Defs, r.Uses, r.Unknown})

	// one file changes: its places are not trusted any more, those of the other one are
	require.NoError(t, os.Remove(filepath.Join(f.root, "go")))
	f.write("b.moo", "\nadd 2 and more\n")
	require.Eventually(t, func() bool { return len(f.n.Of("").File("b.moo").Links) == 0 }, 5*time.Second, 20*time.Millisecond)
	require.Len(t, f.n.Of("").Detail("a.moo/add").Uses, 1)
	f.write("facts", `{"def": "add", "name": "add", "kind": "function", "path": "a.moo", "line": 1}
{"use": "add", "path": "b.moo", "line": 2}
`)
	f.write("go", "")
	require.Equal(t, [][4]any{{2, 1, 0, false}}, f.complete().File("b.moo").Links)
	require.Equal(t, 2, f.started())
}

func TestFailure(t *testing.T) {
	f := start(t)
	require.NoError(t, f.c.Allow(true))
	f.write("facts", "Traceback: something\n")
	f.write("go", "")
	require.Empty(t, f.complete().order)
	require.ErrorContains(t, f.n.Reports("")[0].Err, "line 1 of its output")
	f.complete()
	require.Equal(t, 1, f.started(), "not again before something has changed")
	f.write("teller", "#!/bin/sh\ncat facts\n") // the program itself was repaired
	f.write("facts", `{"def": "add", "name": "add", "kind": "function", "path": "a.moo", "line": 1}`)
	require.Eventually(t, func() bool { return len(f.complete().order) == 1 }, 5*time.Second, 20*time.Millisecond)
}
