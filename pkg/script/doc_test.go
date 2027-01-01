package script

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The help page names each word of the grammar, and its examples run.
func TestHelpPage(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../doc/javascript.md")
	require.NoError(t, err)
	page := string(b)

	c, _, err := load(t, files{Name: `const { site, words } = require("marginalia");
module.exports = site(JSON.stringify(words()));`})
	require.NoError(t, err)
	var kinds map[string]map[string]string
	require.NoError(t, json.Unmarshal([]byte(c.Title), &kinds))
	require.Len(t, kinds, 18)
	for kind, words := range kinds {
		for w, about := range words {
			require.Regexp(t, `\.?\b`+w+`\(`, page, kind)
			require.NotEmpty(t, about, w)
		}
	}
	for _, x := range [][]string{fieldsOf(t, ticket{}), fieldsOf(t, text{}), fieldsOf(t, file{})} {
		for _, f := range x {
			require.Contains(t, page, "`"+f+"`")
		}
	}

	folder, single := files{}, 0
	for _, m := range regexp.MustCompile("(?s)```js\n(.*?)```").FindAllStringSubmatch(page, -1) {
		if name, ok := strings.CutPrefix(strings.SplitN(m[1], "\n", 2)[0], "// "); ok && strings.HasSuffix(name, ".js") {
			folder[name] = m[1]
			continue
		}
		single++
		_, _, err := load(t, files{Name: m[1]})
		require.NoError(t, err, m[1])
	}
	require.Equal(t, 15, single)
	require.Len(t, folder, 3)
	_, _, err = load(t, folder)
	require.NoError(t, err)
}

func fieldsOf(t *testing.T, x any) []string {
	t.Helper()
	var all map[string]any
	b, err := json.Marshal(x)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(b, &all))
	out := []string{}
	for k := range all {
		out = append(out, k)
	}
	return out
}
