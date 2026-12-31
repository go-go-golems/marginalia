package cmds

import (
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/stretchr/testify/require"
)

// run calls marginalia as a user does, and gives what it prints.
func run(t *testing.T, words ...string) (string, error) {
	t.Helper()
	root, err := NewRootCommand("test")
	require.NoError(t, err)
	was := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	defer func() { os.Stdout = was }()
	root.SetOut(w)
	root.SetArgs(words)
	said := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		said <- string(b)
	}()
	err = root.ExecuteContext(context.Background())
	require.NoError(t, w.Close())
	return <-said, err
}

func repository(t *testing.T, files map[string]string) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	d := t.TempDir()
	for p, s := range files {
		full := filepath.Join(d, p)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
		require.NoError(t, os.WriteFile(full, []byte(s), 0o600))
	}
	require.NoError(t, exec.Command("git", "-C", d, "init", "-q").Run()) // #nosec G204
	return d
}

func TestSettingsWithoutABrowser(t *testing.T) {
	d := repository(t, map[string]string{
		".marginalia.yaml": `collections:
  - {name: Diary, files: "diary/*", about: What was done.}
  - {name: Book, files: "book/*"}`,
		"diary/1.md": "# One", "book/1.txt": "", "book/2.txt": "", "a.go": "package a",
		"ttmp/2026/12/30/A-1--first/index.md": "---\nTitle: First\nTicket: A-1\n---\n",
	})
	out, err := run(t, "config", "--repo", d, "--format", "csv")
	require.NoError(t, err)
	for _, s := range []string{
		"collection Diary,diary/*,1,\"/texts/diary, because /diary is a page of Marginalia itself; the bar has a page Diary already",
		"collection Book,book/*,0,", "no `about`; 2 other files fit, but only .md and .html are shown as texts",
		",1,\"/tickets, and their diaries are /diary\"",
		"names go,**/*.go,1,\"may not run",
	} {
		require.Contains(t, out, s)
	}
	out, err = run(t, "texts", "--repo", d, "--format", "csv")
	require.NoError(t, err)
	require.Equal(t, "collection,title,path\nDiary,One,diary/1.md\n"+
		"Tickets,A-1: First,ttmp/2026/12/30/A-1--first/index.md\n", out)
	out, err = run(t, "texts", "diary", "--repo", d, "--format", "csv")
	require.NoError(t, err)
	require.NotContains(t, out, "A-1")
	_, err = run(t, "texts", "Nothing", "--repo", d)
	require.ErrorContains(t, err, "no collection")
}

// To look at what would run is not yet a permission.
func TestAllow(t *testing.T) {
	d := repository(t, map[string]string{"a.go": "package a"})
	allow := func(words ...string) string {
		out, err := run(t, append([]string{"names", "allow", "--repo", d}, words...)...)
		require.NoError(t, err)
		return out
	}
	for range 2 {
		require.Contains(t, allow(), "may not yet")
	}
	require.Contains(t, allow("--yes"), "these may run")
	require.Contains(t, allow(), "these may run")
	require.Contains(t, allow("--remove"), "nothing may run any more")
	require.Contains(t, allow(), "Nothing has changed")
	_, err := run(t, "names", "allow", "--repo", d, "--yes", "--remove")
	require.ErrorContains(t, err, "choose one")
	_, err = run(t, "names", "check", "--repo", d)
	require.ErrorContains(t, err, "for the user to decide")
	_, err = run(t, "names", "check", "scip", "--repo", d)
	require.ErrorContains(t, err, "no source of the kind")
	allow("--yes")
	out, err := run(t, "names", "check", "clang", "--repo", d, "--format", "csv")
	require.NoError(t, err)
	require.Contains(t, out, "clang,")
	require.NotContains(t, out, "go,")
}

func TestPortInUse(t *testing.T) {
	l, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = l.Close() }()
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	out, err := run(t, "serve", "--repo", repository(t, nil), "--port", port)
	require.ErrorContains(t, err, "port "+port+" is in use")
	require.NotContains(t, out, "http://", "an address that does not answer")
}

func TestDoing(t *testing.T) {
	d := repository(t, nil)
	out, err := run(t, "doing", "--repo", d, "Port the dock", "README")
	require.NoError(t, err)
	require.Equal(t, "the page shows now: Port the dock\n              next: README\n", out)
	out, err = run(t, "doing", "--repo", d)
	require.NoError(t, err)
	require.Contains(t, out, "no task")
}

// An agent relies on this: `wait` gives all that waits, a limit is only one of the
// output, and nothing but an answer takes a comment away.
func TestWaitPrintsAllThatWait(t *testing.T) {
	d := repository(t, map[string]string{"a.c": "int a;\nint b;\nint c;\n"})
	ctx := context.Background()
	store, err := comments.Open(ctx, filepath.Join(d, ".marginalia"))
	require.NoError(t, err)
	var first string
	lines := []string{"int a;", "int b;", "int c;"}
	for i, line := range lines {
		id, err := store.NewThread(ctx, comments.Comment,
			comments.Place{Path: "a.c", Line: i + 1, End: i + 1, Lines: lines},
			comments.Draft{Text: "Why " + line, Author: comments.Reader, Ask: true})
		require.NoError(t, err)
		if i == 0 {
			first = id
		}
	}
	defer func() { require.NoError(t, store.Close()) }()

	out, err := run(t, "comments", "wait", "--repo", d)
	require.NoError(t, err)
	require.Equal(t, 3, strings.Count(out, "\n--- READER"))
	require.Contains(t, out, "3 waiting for an answer")
	pending, err := run(t, "comments", "pending", "--repo", d)
	require.NoError(t, err)
	require.Equal(t, out, pending)

	out, err = run(t, "comments", "wait", "--repo", d, "--with-glaze-output", "--format", "csv",
		"--output-fields", "text", "--max-output-rows", "2")
	require.NoError(t, err)
	require.Equal(t, "text\nWhy int a;\nWhy int b;\n", out)

	require.NoError(t, store.Say(ctx, first, comments.Draft{Text: "Because.", Author: "claude"}))
	out, err = run(t, "comments", "wait", "--repo", d)
	require.NoError(t, err)
	require.NotContains(t, out, first)
	require.Contains(t, out, "2 waiting for an answer")
}
