package repo

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/stretchr/testify/require"
)

func run(t *testing.T, dir string, words ...string) {
	t.Helper()
	c := exec.Command(words[0], words[1:]...)
	c.Dir = dir
	out, err := c.CombinedOutput()
	require.NoError(t, err, string(out))
}

func write(t *testing.T, root, path, text string) {
	t.Helper()
	full := filepath.Join(root, path)
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	require.NoError(t, os.WriteFile(full, []byte(text), 0o600))
}

func sample(t *testing.T) (*Repo, string) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	d := t.TempDir()
	run(t, d, "git", "init", "-q")
	run(t, d, "git", "config", "user.email", "test@example.com")
	run(t, d, "git", "config", "user.name", "Test")
	write(t, d, "a.c", "one\ntwo\nthree\n")
	run(t, d, "git", "add", ".")
	run(t, d, "git", "commit", "-qm", "first")
	run(t, d, "git", "tag", "lab-01")
	write(t, d, "a.c", "one\nTWO\nthree\nfour\n")
	run(t, d, "git", "commit", "-qam", "second")
	run(t, d, "git", "tag", "-a", "lab-02", "-m", "annotated")
	r, err := New(&config.Config{Root: d, Collections: []config.Collection{{Milestone: "lab-"}}})
	require.NoError(t, err)
	return r, d
}

func TestMilestones(t *testing.T) {
	r, _ := sample(t)
	require.Equal(t, []string{"lab-01", "lab-02"}, r.TagNames())
	require.Equal(t, r.CommitOK("lab-02"), "lab-02")
	require.Equal(t, "HEAD", r.CommitOK("--output=/tmp/x"), "a word for git")
	require.Equal(t, []string{"one", "two", "three"}, r.Lines("a.c", "lab-01"))
	require.Equal(t, []string{"one", "TWO", "three", "four"}, r.Lines("a.c", "lab-02"))
	require.Equal(t, []Hunk{{2, 1, []string{"two"}}, {4, 1, []string{}}},
		r.Hunks("a.c", "lab-01", "lab-02"))
}

func TestChanged(t *testing.T) {
	r, d := sample(t)
	was := r.StampAll()
	write(t, d, "a.c", "one\nTWO\nfour\n")
	write(t, d, "new.txt", "x\ny\n")
	write(t, d, ".gitignore", "secret\n")
	write(t, d, "secret", "x")
	require.NoError(t, os.Symlink("/etc/passwd", filepath.Join(d, "link")))
	time.Sleep(1100 * time.Millisecond) // the list of files is kept for a second
	require.NotEqual(t, was, r.StampAll())
	require.Equal(t, map[string][2]int{"a.c": {0, 1}, "new.txt": {2, 0}, ".gitignore": {1, 0}},
		r.Changed("HEAD"))
	require.Equal(t, []Hunk{{3, 0, []string{"three"}}}, r.Hunks("a.c", "HEAD", ""))
	require.False(t, r.Known("secret", ""), "git ignores it")
	require.False(t, r.Known("link", ""), "it leads out of the repository")
	require.False(t, r.Known("../a.c", ""))
}

func TestOpenStaysInside(t *testing.T) {
	d := t.TempDir()
	root := filepath.Join(d, "r")
	require.NoError(t, os.Mkdir(root, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(d, "secret"), []byte("x"), 0o600))
	require.NoError(t, os.Symlink("..", filepath.Join(root, "up")))
	r := &Repo{Root: root}
	for _, p := range []string{"../secret", "up/secret", "/etc/hostname"} {
		_, err := r.Open(p, "")
		require.Error(t, err, p)
	}
}

func TestPerFile(t *testing.T) {
	r, d := sample(t)
	write(t, d, "b.c", "b")
	var k PerFile[string]
	var read atomic.Int32
	all := func(paths ...string) []string {
		return k.All(r, paths, func(p, text string) string { read.Add(1); return p + ":" + text })
	}
	require.Equal(t, []string{"b.c:b", "a.c:one\nTWO\nthree\nfour\n"}, all("b.c", "a.c"))
	require.Equal(t, int32(2), read.Load())
	write(t, d, "b.c", "bb")
	require.Equal(t, "b.c:bb", all("a.c", "b.c")[1])
	require.Equal(t, int32(3), read.Load(), "only the changed one")
	all("a.c")
	all("a.c", "b.c")
	require.Equal(t, int32(4), read.Load(), "b.c was forgotten in between")

	require.NoError(t, os.Chmod(filepath.Join(d, "b.c"), 0))
	if _, err := os.ReadFile(filepath.Join(d, "b.c")); err != nil { // root may read it
		write(t, d, "c.c", "c")
		require.NoError(t, os.Chmod(filepath.Join(d, "c.c"), 0))
		require.Equal(t, "c.c:", all("c.c")[0])
		require.NoError(t, os.Chmod(filepath.Join(d, "c.c"), 0o600))
		require.Equal(t, "c.c:c", all("c.c")[0], "a failure is not kept, and the stamp is the same")
	}
	var g sync.WaitGroup
	for range 8 {
		g.Go(func() { all("a.c", "c.c") })
	}
	g.Wait()
}
