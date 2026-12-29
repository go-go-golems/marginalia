package config

import (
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
		"collections: [{name: A}]":                                                              "needs a name and a pattern",
		"earlier: {name: ../x, path: y}":                                                        "earlier needs",
		"collections: [{name: A, files: a, milestone: a-}, {name: B, files: b, milestone: b-}]": "only one",
	} {
		_, err := load(t, text)
		require.ErrorContains(t, err, says, text)
	}
}
