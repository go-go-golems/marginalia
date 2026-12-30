package doc

import (
	"io/fs"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

// A terminal breaks longer lines, and then an example that is copied from there is wrong.
func TestExamplesFit(t *testing.T) {
	pages, err := fs.Glob(docs, "*.md")
	require.NoError(t, err)
	require.NotEmpty(t, pages)
	for _, p := range pages {
		b, err := fs.ReadFile(docs, p)
		require.NoError(t, err)
		code := false
		for i, s := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(s, "```") {
				code = !code
			} else if n := utf8.RuneCountInString(s); code && n > 74 {
				t.Errorf("%s:%d has %d characters: %s", p, i+1, n, s)
			}
		}
	}
}
