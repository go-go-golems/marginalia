package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/stretchr/testify/require"
)

// What the texts mention is right after a change, also in a text that has not changed.
func TestKept(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	d := t.TempDir()
	put := func(p, s string) {
		full := filepath.Join(d, p)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
		require.NoError(t, os.WriteFile(full, []byte(s), 0o600))
	}
	require.NoError(t, exec.Command("git", "-C", d, "init", "-q").Run()) // #nosec G204
	put("docs/one.md", "---\nTitle: First\n---\n\n`start()` is in `boot/a.c`.\n\n```c\nstop(1);\n```\n")
	put("docs/two.md", "# Second\n\nSee `start`, `start()` and new.c.\n")
	put("vendor/README.md", "# Library\n\n`start()`\n")
	put("boot/a.c", "")
	c, err := config.Load(d)
	require.NoError(t, err)
	r, err := repo.New(c)
	require.NoError(t, err)
	p := New(c, r)
	start := []Mention{{"docs/one.md", "First", []int{5}}, {"docs/two.md", "Second", []int{3}}}
	require.ElementsMatch(t, start, p.OfName("start"), "not in the library's text")
	require.Equal(t, []Mention{{"docs/one.md", "First", []int{8}}}, p.OfName("stop"))
	require.Equal(t, []Mention{{"docs/one.md", "First", []int{5}}}, p.OfFile("boot/a.c"))
	require.Empty(t, p.OfFile("boot/new.c"))

	put("boot/new.c", "")
	put("docs/one.md", "# Now\n\nnothing\n")
	time.Sleep(1100 * time.Millisecond) // the list of files is kept for a second
	require.Equal(t, start[1:], p.OfName("start"))
	require.Empty(t, p.OfName("stop"))
	require.Equal(t, start[1:], p.OfFile("boot/new.c"), "a text named it before there was one")

	put("other/new.c", "")
	put("docs/two.md", "# Another title\n\nSee `start`, `start()` and new.c.\n")
	time.Sleep(1100 * time.Millisecond)
	require.Empty(t, p.OfFile("boot/new.c"), "it can be one of two")
	require.Equal(t, "Another title", p.OfName("start")[0][1])
}
