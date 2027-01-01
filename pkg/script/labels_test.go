package script

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var documents = files{
	"ttmp/2026/02/03/XG-10--b/index.md":              aTicket("XG-10", "active", "js"),
	"ttmp/2026/02/03/XG-10--b/reference/01-diary.md": "---\nTitle: Diary\nLastUpdated: 2026-02-05T10:00\n---\n# D",
	"ttmp/2026/02/03/XG-10--b/design-doc/01-a.md":    "---\nTitle: Which code is indexed\nStatus: active\nTopics: [a, b]\nRelatedFiles:\n    - Path: main.go\n      Note: x\n---\n",
	"ttmp/2026/02/03/XG-10--b/design-doc/02-b.md":    "No title, <b>and</b> no block.\n",
	"docs/start.md": "# Start here\n",
	"main.go":       "package main\n",
}

func TestLabels(t *testing.T) {
	t.Parallel()
	_, s, d := attached(t, with(documents, files{Name: `const { site } = require("marginalia");
module.exports = site("x").sidebar(b => b
  .file("ttmp/**/{index,tasks}.md", f => f.label(d => d.name.replace(".md", "")))
  .file("ttmp/**/*diary*.md", { label: "Diary", side: d => d.front.LastUpdated?.slice(0, 10) })
  .file("ttmp/**/*.md", f => f.label(d => d.title).side(d => d.front.Status))
  .file("**/*.go", f => f.label(d => d.name.toUpperCase() + d.title).side(d => String(d.ticket)))
  .file("**/*.md", f => f.label(d => d.title && 7)));`}))
	in := "ttmp/2026/02/03/XG-10--b/"
	require.Equal(t, Labels{Problems: []string{}, Names: map[string]Label{
		in + "index.md":              {Label: "index"},
		in + "reference/01-diary.md": {"Diary", "2026-02-05"},
		in + "design-doc/01-a.md":    {"Which code is indexed", "active"},
		"main.go":                    {"MAIN.GO", "null"},
		"docs/start.md":              {Label: "7"},
	}}, s.Labels(context.Background()), "a document without a title keeps its name")

	// another title, another label
	require.NoError(t, os.WriteFile(filepath.Join(d, in, "design-doc/02-b.md"), []byte("# Now it has one"), 0o600))
	time.Sleep(1100 * time.Millisecond)
	require.Equal(t, "Now it has one", s.Labels(context.Background()).Names[in+"design-doc/02-b.md"].Label)
}

func TestWhatALabelKnows(t *testing.T) {
	t.Parallel()
	_, s, _ := attached(t, with(documents, files{Name: `const { site } = require("marginalia");
module.exports = site("x").sidebar(b => b.file("ttmp/**/01-a.md", f => f
  .label(d => JSON.stringify(d.front.Topics) + d.front.RelatedFiles[0].Path).side(d => d.ticket.id + d.ticket.open)));`}))
	require.Equal(t, map[string]Label{"ttmp/2026/02/03/XG-10--b/design-doc/01-a.md": {`["a","b"]main.go`, "XG-100"}},
		s.Labels(context.Background()).Names)
}

func TestMistakesInLabels(t *testing.T) {
	t.Parallel()
	_, s, _ := attached(t, with(documents, files{Name: `const { site } = require("marginalia");
module.exports = site("x").sidebar(b => b
  .file("ttmp/**/*.md", f => f.label(d => d.tittle))
  .file("**/*.md", f => f.label(d => d.title)));`}))
	l := s.Labels(context.Background())
	require.Equal(t, []string{"sidebar, \"ttmp/**/*.md\": a file has no \"tittle\". Did you mean \"title\"?\n" +
		"  It has: path, name, title, front, ticket, fields\n  at .marginalia.js:3"}, l.Problems, "once for each rule")
	require.Equal(t, map[string]Label{"docs/start.md": {Label: "Start here"}}, l.Names, "the other rule still counts")

	_, _, err := load(t, files{Name: `const { site } = require("marginalia");
module.exports = site("x").sidebar(b => b
  .file("docs/[a", f => f.label("A")));`})
	require.EqualError(t, err, ".marginalia.js: sidebar: \"docs/[a\" is not a pattern for files\n  at .marginalia.js:3")
}

// What took too long is tried again, although no file has changed.
func TestSlowRulesAreForgotten(t *testing.T) {
	t.Parallel()
	_, s, _ := attached(t, files{"a.md": "# A", Name: `const { site } = require("marginalia");
module.exports = site("x").sidebar(b => b.file("*.md", f => f.label(() => { for (;;); })));`})
	require.Contains(t, s.Labels(context.Background()).Problems[0], "it took longer than 2s\n  at .marginalia.js:2")
	from := time.Now()
	require.Len(t, s.Labels(context.Background()).Problems, 1)
	require.Less(t, time.Since(from), time.Second, "but not at once")
	require.WithinDuration(t, time.Now().Add(again), s.forget, 5*time.Second)
	s.forget = time.Now().Add(-time.Second)
	from = time.Now()
	require.Len(t, s.Labels(context.Background()).Problems, 1)
	require.Greater(t, time.Since(from), limit-100*time.Millisecond)
}
