package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/stretchr/testify/require"
)

func TestWhatAReaderFinds(t *testing.T) {
	d := t.TempDir()
	const ticket = "ttmp/2026/12/30/A-1--first/"
	for p, s := range map[string]string{
		config.Name: `collections:
  - {name: Overview, files: [README.md, "docs/*.md", AGENTS.md], home: true}
  - {name: Book, files: "book/*"}`,
		"AGENTS.md": "# For agents", "README.md": "# The start", "docs/2026-12-30-b.md": "# B", "docs/a.md": "# A",
		"book/1.html": "<h1>One</h1>", "book/2.md": "# Two",
		ticket + "index.md":        "---\nTitle: First\nTicket: A-1\n---\n",
		ticket + "design-doc/a.md": "# Design", ticket + ".docmgr-operations/close.json": "{}",
		"ttmp/2026/12/30/none/index.md": "# No ticket",
	} {
		full := filepath.Join(d, p)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
		require.NoError(t, os.WriteFile(full, []byte(s), 0o600))
	}
	require.NoError(t, exec.Command("git", "-C", d, "init", "-q").Run()) // #nosec G204
	c, err := config.Load(d)
	require.NoError(t, err)
	r, err := repo.New(c)
	require.NoError(t, err)
	w := New(c, r).Work()
	titles := func(i int) []string {
		var out []string
		for _, x := range w.Collections[i].Texts {
			out = append(out, x.Title)
		}
		return out
	}
	require.Equal(t, []string{"The start", "B", "A", "For agents"}, titles(0), "in the order of the patterns")
	require.Equal(t, []string{"Two"}, titles(1), "only Markdown is a text")
	require.Nil(t, w.Collections[0].Texts[1].N, "a date is no number")
	require.Len(t, w.Tickets, 1)
	require.Equal(t, []Doc{{Path: ticket + "design-doc/a.md", Title: "Design", Words: 2}}, w.Tickets[0].Docs)
}
