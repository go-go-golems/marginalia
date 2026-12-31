package links

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSections(t *testing.T) {
	text := "---\n# no: heading\n---\n# The `text`\nx\n## A [b](c) ##\n```sh\n# no\n~~~\n```\n### C\n~~~\n## no\n~~~\n## D\n#no\n"
	out := []string{}
	for _, s := range Sections(strings.Split(text, "\n")) {
		out = append(out, fmt.Sprintf("%d %s %d-%d-%d", s.Level, s.Title, s.First, s.Last, s.End))
	}
	require.Equal(t, []string{"1 The text 4-5-17", "2 A b 6-10-14", "3 C 11-14-14", "2 D 15-17-17"}, out)
	require.Empty(t, Sections(nil))
	require.Len(t, Sections([]string{"---", "# x"}), 1, "these three dashes begin nothing")
}
