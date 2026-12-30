package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func load(t *testing.T, text string) (*Config, error) {
	t.Helper()
	d := t.TempDir()
	if text != "" {
		require.NoError(t, os.WriteFile(filepath.Join(d, Name), []byte(text), 0o600))
	}
	return Load(d)
}

func TestDefaults(t *testing.T) {
	c, err := load(t, "")
	require.NoError(t, err)
	require.False(t, c.Found)
	require.Equal(t, filepath.Base(c.Root), c.Title)
	for path, in := range map[string]bool{"README.md": true, "docs/a/b.md": true, "src/a.md": false} {
		require.Equal(t, in, c.Collections[0].Has(path), path)
	}
}

func TestMistakes(t *testing.T) {
	for text, says := range map[string]string{
		"titel: x":                         "line 1: field titel not found",
		"facets: [{id: Arm 64, label: x}]": "cannot be the id",
		"collections: [{name: A, files: a.md, facet: arm}]":                                     "unknown facet",
		"source: {only: [/src]}":                                                                "not a pattern for a path",
		"source: {without: ['[']}":                                                              "not a pattern for a path",
		"source: {only: ['']}":                                                                  "not a pattern for a path",
		"collections: [{name: A}]":                                                              "needs a name and a pattern",
		"collections: [{name: A, files: []}]":                                                   "needs a name and a pattern",
		"collections: [{name: A, files: [a.md, '[']}]":                                          "needs a name and a pattern",
		"collections: [{name: A, files: {a: b}}]":                                               "line 1: cannot unmarshal",
		"collections: [{name: A, files: a, milestone: doc-}]":                                   "another page",
		"collections: [{name: A, files: a, milestone: api!}]":                                   "another page",
		"earlier: {name: ../x, path: y}":                                                        "earlier needs",
		"collections: [{name: A, files: a, milestone: a-}, {name: B, files: b, milestone: b-}]": "only one",
	} {
		_, err := load(t, text)
		require.ErrorContains(t, err, says, text)
	}
}

func TestCollections(t *testing.T) {
	c, err := load(t, `collections:
  - {name: Start, files: [README.md, "docs/**/*.md"], home: true}
  - {name: The Labs!, files: "labs/*.md", about: x}
  - {name: Diary, files: "{a,b}.md"}`)
	require.NoError(t, err)
	start, labs, diary := c.Collections[0], c.Collections[1], c.Collections[2]
	require.Equal(t, []int{0, 1, -1}, []int{start.Files.Place("README.md"), start.Files.Place("docs/x/y.md"), start.Files.Place("x.md")})
	require.True(t, diary.Has("b.md"), "one pattern needs no list")
	require.Equal(t, []string{"/", "/the-labs", ""}, []string{start.Page(), labs.Page(), diary.Page()})
	require.Equal(t, "/texts/diary", diary.Address, "the tickets have /diary")
	b, err := json.Marshal(start)
	require.NoError(t, err)
	require.Contains(t, string(b), `"files":"README.md, docs/**/*.md"`)
}

func TestIndexed(t *testing.T) {
	for text, files := range map[string]map[string]bool{
		"": {"a.c": true, "vendor/a.c": false, "x/y/vendor/z/a.c": false, "vendor2/a.c": true,
			"x/vendor.c": true, "web/node_modules/a/b.js": false},
		"source: {without: []}": {"vendor/a.c": true},
		"source: {only: [os/kern/], without: ['**/lib', 'os/kern/*.sh']}": {"os/kern/a.c": true, "os/kern/x/a.c": true,
			"os/kern2/a.c": false, "a.c": false, "os/kern/lib/a.c": false, "os/kern/a.sh": false, "os/kern/x/a.sh": true,
			"os/kern/vendor/a.c": true}, // a list replaces the usual one
	} {
		c, err := load(t, text)
		require.NoError(t, err)
		for path, in := range files {
			require.Equal(t, in, c.Indexed(path), "%s: %s", text, path)
		}
	}
	c, err := load(t, "source: {only: [src]}")
	require.NoError(t, err)
	require.False(t, c.Foreign("docs/a.md"), "only says nothing about texts")
	require.True(t, c.Foreign("vendor/x/README.md"))
}
