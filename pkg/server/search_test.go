package server

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/search"
	"github.com/stretchr/testify/require"
)

func (f fixture) search(typed, kind string, more ...request) search.Answer {
	f.t.Helper()
	q := request{}
	if len(more) > 0 {
		q = more[0]
	}
	q.path = "/api/search?" + url.Values{"q": {typed}, "kind": {kind}}.Encode()
	var a search.Answer
	f.ok(q, &a)
	return a
}

func lines(a search.Answer) []string {
	out := []string{}
	for _, h := range a.Hits {
		out = append(out, fmt.Sprintf("%s %s: %s (%s) %s", h.Kind, h.To, h.Title, h.Side, h.About))
	}
	return out
}

func TestSearch(t *testing.T) {
	f := start(t).withTexts()
	f.write("ttmp/2026/12/29/A-1--older/index.md", "---\nTitle: The older\nTicket: A-1\nTopics: [boot]\n---\n\nIt began here.\n")
	for typed, want := range map[string][]string{
		"first": {
			"ticket /ticket/A-1: The first (A-1) ",
			"commit",
			"passage /doc/labs/02-more.md#L3: Lab 2: More (Labs) The first paragraph.",
		},
		"a-1":     {"ticket /ticket/A-1: The first (A-1) ", "ticket /doc/ttmp/2026/12/29/A-1--older/index.md: The older (A-1) ", "text /doc/ttmp/2026/12/30/A-1--first/tasks.md: tasks.md (A-1) "},
		"boot":    {"ticket /doc/ttmp/2026/12/29/A-1--older/index.md: The older (A-1) "},
		"began":   {"passage /doc/ttmp/2026/12/29/A-1--older/index.md#L7: The older (A-1) It began here."},
		"says it": {"passage /doc/labs/02-more.md#L7: Lab 2: More (Labs › A part) What it says."},
		"code go": {"file /src/code.go: code.go (code.go) "},
		"comm":    {"page /commits: Commits () ", "page /comments: Comments () "},
		"potato":  {},
	} {
		got := lines(f.search(typed, ""))
		for i, w := range want {
			if w == "commit" && i < len(got) { // its name is another one each time
				require.Regexp(t, `^commit /commit/\w+: first \(\w+\) $`, got[i])
				want[i] = got[i]
			}
		}
		require.Equal(t, want, got, typed)
	}

	// two with one title in one ticket
	for _, n := range []string{"b.md", "c.md"} {
		f.write("ttmp/2026/12/30/A-1--first/"+n, "# Twins\n")
	}
	require.Eventually(t, func() bool { return len(f.search("twins", "text").Hits) == 2 }, 3e9, 1e8)
	require.ElementsMatch(t, []string{"text /doc/ttmp/2026/12/30/A-1--first/b.md: Twins (A-1/b.md) ", "text /doc/ttmp/2026/12/30/A-1--first/c.md: Twins (A-1/c.md) "},
		lines(f.search("twins", "text")))

	// nothing is typed: the pages of the bar
	a := f.search(" ", "")
	require.Equal(t, []search.Kind{{Name: "page", Title: "Pages", N: 6}}, a.Kinds)
	require.Equal(t, "page /: Labs () ", lines(a)[0])

	// all kinds are counted, also when one is asked for
	a = f.search("first", "commit")
	require.Equal(t, []search.Kind{{Name: "ticket", Title: "Tickets", N: 1}, {Name: "commit", Title: "Commits", N: 1}, {Name: "passage", Title: "In the texts", N: 1}}, a.Kinds)
	require.Len(t, a.Hits, 1)
}

// A file that is written while the server runs is found.
func TestSearchIsFresh(t *testing.T) {
	f := start(t)
	require.Empty(t, f.search("needle", "").Hits)
	f.write("labs/09-new.md", "# A needle\n")
	require.Eventually(t, func() bool { return len(f.search("needle", "").Hits) == 2 }, 3e9, 1e8)
}

func TestSearchInTheEarlierProject(t *testing.T) {
	f := start(t, "reader.test")
	before := func(a search.Answer) int { return strings.Count(strings.Join(lines(a), "\n"), "/src/before/") }
	require.Equal(t, 2, before(f.search("old", "")), "a name and a file")
	require.Zero(t, before(f.search("old", "", request{host: "reader.test"})))
}
