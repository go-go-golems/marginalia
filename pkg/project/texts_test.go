package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/stretchr/testify/require"
)

func TestWhatAReaderFinds(t *testing.T) {
	d := t.TempDir()
	const two = `<h1>Two</h1>
<p><a href="#ch10">x</a> <a href="#none">y</a>: <code>map</code> in boot/image.c</p>`
	const ticket = "ttmp/2026/12/30/A-1--first/"
	for p, s := range map[string]string{
		config.Name: `collections:
  - {name: Overview, files: [README.md, "docs/*.md", AGENTS.md], home: true}
  - {name: Book, files: "book/*"}`,
		"AGENTS.md": "# For agents", "README.md": "# The start", "docs/2026-12-30-b.md": "# B", "docs/a.md": "# A",
		"book/ch10.html": `<h1 id="ch10">Ten</h1><p>First <b>words</b>.</p>`, "book/ch2.html": two, "book/3.md": "# Three\n\n`total_of`, `(total-of x)` and total-of\n\n```racket\n(sum (total-of 1))\n```\n",
		"book/notes.txt": "", "other.html": "<h1>Code</h1>",
		ticket + "index.md":                    "---\nTitle: First\nTicket: A-1\nTopics:\n    - boot\n    - 'page tables'\nOwners: []\n---\n",
		"ttmp/2026-11-02/A-2--second/index.md": "---\nTicket: A-2\nTopics: [boot, \"net\"]\n---\n",
		ticket + "design-doc/a.md":             "# Design", ticket + ".docmgr-operations/close.json": "{}",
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
	p := New(c, r)
	w := p.Work()
	titles := func(i int) []string {
		var out []string
		for _, x := range w.Collections[i].Texts {
			out = append(out, x.Title)
		}
		return out
	}
	require.Equal(t, []string{"The start", "B", "A", "For agents"}, titles(0), "in the order of the patterns")
	require.Equal(t, []string{"Three", "Two", "Ten"}, titles(1), "Markdown and HTML, 2 before 10")
	require.Equal(t, "First words.", w.Collections[1].Texts[2].About)
	require.False(t, c.IsText("other.html"), "it is in no collection")
	require.Contains(t, p.Blocks("book/ch2.html", two)[1].HTML, `<a href="ch10.html#ch10">x</a> <a href="#none">y</a>`)
	require.Equal(t, []Mention{{"book/ch2.html", "Two", []int{2}}}, p.OfName("map"))
	require.Equal(t, []Mention{{"book/3.md", "Three", []int{3, 6}}}, p.OfName("total-of"), "also as total_of")
	require.Equal(t, []Mention{{"book/3.md", "Three", []int{6}}}, p.OfName("sum"))
	require.Nil(t, w.Collections[0].Texts[1].N, "a date is no number")
	require.Len(t, w.Tickets, 2)
	newer, older := w.Tickets[0], w.Tickets[1]
	require.Equal(t, []Doc{{Path: ticket + "design-doc/a.md", Title: "Design", Words: 2}}, newer.Docs)
	require.Equal(t, []string{"2026-12-30", "2026-11-02"}, []string{newer.Date, older.Date})
	require.Equal(t, [][]string{{"boot", "page tables"}, {"boot", "net"}}, [][]string{newer.Topics, older.Topics})
}

func TestQuotes(t *testing.T) {
	for in, want := range map[string]string{`'It''s "here"'`: `It's "here"`, `"a \"b\""`: `a "b"`, `It's`: `It's`, `'`: ``, `"half`: `half`, ` plain `: `plain`} {
		require.Equal(t, want, unquote(in), in)
	}
}

// What the search looks at has the lines of the file.
func TestPlain(t *testing.T) {
	o := outlineOf("a.md", "---\nTitle: Not this\n---\n# Notes\n\nDeep Idle.\n")
	require.Equal(t, "\n\n\n# Notes\n\nDeep Idle.\n", o.plain)
	require.Equal(t, "\n\n\n# notes\n\ndeep idle.\n", o.low)
	o = outlineOf("a.html", "<html>\n<h2 id=x>A <b>b</b></h2>\n<!-- hidden -->\n<p>Deep\nidle</p><p>on</p>\n<pre>x\ny</pre>")
	require.Equal(t, []string{"", "## A b ", "", "Deep idle ", "on ", "x y "}, strings.Split(o.plain, "\n"))
}

func TestFront(t *testing.T) {
	f := readFront("---\nTitle: Lab 1: Boot\nTopics:\n    - boot\n    - page tables\nRelatedFiles:\n    - Path: repo://a.c\n      Note: maps\nNone: []\n---\n")
	require.Equal(t, map[string]string{"Title": "Lab 1: Boot"}, f.values)
	require.Equal(t, map[string][]string{"Topics": {"boot", "page tables"}}, f.lists)
	require.Equal(t, map[string][]map[string]string{"RelatedFiles": {{"Path": "repo://a.c", "Note": "maps"}}}, f.records)
}
