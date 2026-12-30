package names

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

// An index that is made of what was kept is the same as one that is made of nothing.
func TestKept(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	d := t.TempDir()
	put := func(p, s string) {
		full := filepath.Join(d, p)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
		require.NoError(t, os.WriteFile(full, []byte(s), 0o600))
	}
	require.NoError(t, exec.Command("git", "-C", d, "init", "-q").Run()) // #nosec G204
	put(config.Name, "source: {only: [os]}")
	put("os/a.c", "/* Twice. */\nint twice(int n)\n{\n    return add(n, n);\n}\n")
	put("os/b.c", "int add(int a, int b)\n{\n    return a + b;\n}\n")
	put("os/use.c", "int main(void)\n{\n    return twice(SIZE);\n}\n")
	put("os/run.py", "def go():\n    pass\ngo()\n")
	put("other/add.c", "int add(int a, int b)\n{\n    return 0;\n}\n")
	fresh := func() *Names {
		c, err := config.Load(d)
		require.NoError(t, err)
		r, err := repo.New(c)
		require.NoError(t, err)
		n := New(c, r)
		t.Cleanup(n.Close)
		return n
	}
	kept := fresh()
	same := func(what string) *Index {
		x := kept.Of("")
		require.Equal(t, string(dump(t, fresh().Of(""))), string(dump(t, x)), what)
		return x
	}
	x := same("at first")
	require.Equal(t, "os/b.c/add", x.Detail("os/a.c/twice").Calls[0].ID)
	require.Nil(t, x.Detail("other/add.c/add"), "it is not indexed")
	require.Empty(t, x.File("other/add.c").Links)
	require.Len(t, x.Detail("os/a.c/twice").Uses, 1)

	put("os/b.c", "\n\nint add(int a, int b)\n{\n    return a + b;\n}\n")
	require.Equal(t, 3, same("a definition has moved down").Detail("os/b.c/add").Line)

	put("os/size.h", "#define SIZE 4\n")
	put("os/b.c", "/* nothing */\n")
	put("os/new.c", "int add(int a, int b)\n{\n    return b + a;\n}\n")
	time.Sleep(1100 * time.Millisecond) // the list of files is kept for a second
	x = same("a new macro, and a definition in another file")
	require.Len(t, x.Detail("os/size.h/SIZE").Uses, 1, "in a file that has not changed")
	require.Equal(t, "os/new.c/add", x.Detail("os/a.c/twice").Calls[0].ID)

	require.NoError(t, os.Remove(filepath.Join(d, "os/new.c")))
	time.Sleep(1100 * time.Millisecond)
	require.Empty(t, same("a file is gone").Detail("os/a.c/twice").Calls)
}

func TestCommon(t *testing.T) {
	for _, c := range []struct {
		a, b string
		n    int
	}{{"a/b/c.h", "a/b/d.h", 3}, {"a/bc", "a/bd", 1}, {"a/b", "a/b/c", 3}, {"a/b", "a/b", 3}, {"a", "b", 0}, {"ab/c", "a/c", 0}, {"", "a", 0}} {
		require.Equal(t, c.n, common(c.a, c.b), "%s and %s", c.a, c.b)
		require.Equal(t, c.n, common(c.b, c.a), "%s and %s", c.b, c.a)
	}
}

func TestWordsBehindOtherLetters(t *testing.T) {
	ws := words("a.c", "/* – */ größe(µ, b);\n\tç = add;\n")
	got := []string{}
	for _, w := range ws {
		got = append(got, w.text)
	}
	require.Equal(t, []string{"größe", "b", "add"}, got)
	require.Equal(t, []int{9, 18, 6}, []int{ws[0].col, ws[1].col, ws[2].col}, "in characters")
}
