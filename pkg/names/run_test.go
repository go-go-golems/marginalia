package names

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/pkg/errors"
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
	require.Equal(t, []int{2}, f.n.Counts(""))
	require.Equal(t, []Progress{{f.c.Names[0], 0, 2}}, f.n.Progress(""))
	f.write("go", "")
	x := f.complete()
	require.Empty(t, f.n.Progress(""))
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

// An open page asks only for the version. It must change with the permission.
func TestPermissionWhileOpen(t *testing.T) {
	f := start(t)
	v := f.n.Version()
	require.Equal(t, v, f.n.Version())
	require.NoError(t, f.c.Allow(true))
	allowed := f.n.Version()
	require.Greater(t, allowed, v)
	require.Equal(t, allowed, f.n.Version())
	require.NoError(t, f.c.Allow(false))
	require.Greater(t, f.n.Version(), allowed)
}

// half reads one of two files until the library is there.
type half struct{ runs, library int }

func (h *half) Read(context.Context, source.Input) (*source.Facts, error) {
	h.runs++
	f := &source.Facts{Read: map[string]bool{"a.moo": true},
		Defs: []source.Def{{Key: "add", Name: "add", Kind: "function", Path: "a.moo", Line: 1, Col: 4, First: 1, Last: 1}}}
	if h.library == 0 {
		return f, errors.New("a library is missing")
	}
	f.Read["b.moo"] = true
	f.Uses = []source.Use{{Key: "add", Path: "b.moo", Line: 1, Col: 1}}
	return f, nil
}

func TestHalfRead(t *testing.T) {
	f, h := start(t), &half{}
	require.NoError(t, f.c.Allow(true))
	f.n.sources[0].source = h
	later := func() {
		f.n.mu.Lock()
		defer f.n.mu.Unlock()
		f.n.was[slot{"", 0}].ended = time.Now().Add(-2 * time.Minute)
	}
	require.Len(t, f.complete().order, 1)
	f.complete()
	require.Equal(t, 1, h.runs)
	v := f.n.Version()
	later()
	f.complete()
	require.Equal(t, 2, h.runs, "again after a while")
	require.Equal(t, v, f.n.Version(), "nothing new, so no page has to ask")
	h.library = 1
	later()
	require.NotEmpty(t, f.complete().File("b.moo").Links)
	require.Greater(t, f.n.Version(), v)
}

// A file that is not indexed can still decide what a name in another one means.
func TestLeftOutButRead(t *testing.T) {
	f := start(t)
	f.write(config.Name, `{names: [{files: "*.moo", command: [./teller]}], source: {without: [b.moo]}}`)
	c, err := config.Load(f.root)
	require.NoError(t, err)
	require.NoError(t, c.Allow(true))
	r, err := repo.New(c)
	require.NoError(t, err)
	n := New(c, r)
	defer n.Close()
	f.write("go", "")
	x, err := n.Complete(context.Background(), "")
	require.NoError(t, err)
	require.Len(t, x.File("a.moo").Links, 2)
	require.Empty(t, x.File("b.moo").Links)
	was := f.started()
	f.write("b.moo", "add 2 and more\n")
	_, err = n.Complete(context.Background(), "")
	require.NoError(t, err)
	require.Equal(t, was+1, f.started())
}

// Another program, or the same one later, need not run the source again.
func TestKeptOnDisk(t *testing.T) {
	f := start(t)
	require.NoError(t, f.c.Allow(true))
	f.write("go", "")
	links := f.complete().File("b.moo").Links
	require.Len(t, links, 1)
	later := func(anew bool) fixture {
		r, err := repo.New(f.c)
		require.NoError(t, err)
		g := f
		if g.n = New(f.c, r); anew {
			g.n.Anew("lines")
		}
		t.Cleanup(g.n.Close)
		return g
	}
	require.Equal(t, links, later(false).complete().File("b.moo").Links)
	require.Equal(t, 1, f.started())
	later(true).complete()
	require.Equal(t, 2, f.started(), "names check really checks")
	other := later(false)
	other.n.Anew("go")
	other.complete()
	require.Equal(t, 2, f.started(), "names check go leaves the others alone")
	require.Len(t, other.n.Reports(""), 1, "each has its place in the table")
	require.NoError(t, f.c.Allow(false))
	require.Empty(t, later(false).complete().order, "without permission they do not count")
	require.NoError(t, f.c.Allow(true))
	f.write("b.moo", "add 2 and more\n")
	later(false).complete()
	require.Equal(t, 3, f.started(), "a file has changed")
	f.write("teller", teller+"# a new version\n")
	later(false).complete()
	require.Equal(t, 4, f.started(), "the program has changed")
}

// A program that is found through PATH can be replaced, too.
func TestProgramFromPath(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PATH", d)
	at := filepath.Join(d, "teller")
	require.NoError(t, os.WriteFile(at, []byte("#!/bin/sh\n"), 0o700)) //nolint:gosec // it has to run
	for _, use := range []string{"lines", "scip"} {
		c := &config.Config{Root: t.TempDir(), Names: []config.NameSource{{Files: "*", Use: use, Command: []string{"teller"}}}}
		require.Equal(t, []string{at}, configure(c)[0].beside)
	}
}
