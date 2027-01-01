package script

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// What is wrong is said when the script is loaded, if it can be known then.
func TestMistakesInSearch(t *testing.T) {
	t.Parallel()
	for rules, want := range map[string]string{
		`.search("tickets", f => f.rank(() => 2))`: "search \"tickets\" finds nothing: it needs entry(…), entries(…) or answer(…). " +
			"Marginalia has no kind \"tickets\". Did you mean \"ticket\"?\n  It has: page, ticket, text, symbol, file, commit, passage\n  at .marginalia.js:2",
		`.search("ticket", f => f.entry("A", "/a"))`: "search \"ticket\" is a kind of Marginalia, and cannot have entry(…), entries(…), " +
			"answer(…) or start(). Give yours another name\n  at .marginalia.js:2",
		`.search("file", f => f.words(() => "a"))`:                                                         "search \"file\" cannot have words(…): there are too many of them. Only page, ticket, text and kinds of your own can\n  at .marginalia.js:2",
		".search('ticket', f => f.rank(() => 2));\nmodule.exports.search('ticket', f => f.where(() => 1))": "there is already a search \"ticket\", at .marginalia.js:2\n  at .marginalia.js:3",
		`.search("X", f => f.entry("A"))`:                                                                  ".entry() needs a title, and an address or { copy: \"a text\" }\n  at .marginalia.js:2",
		`.search("X", f => f.entry("A", "docs/a.md"))`:                                                     "\"docs/a.md\" is no address: it has to begin with /, http:// or https://\n  at .marginalia.js:2",
		`.search("X", f => f.entry("A", { to: "/a", besides: "/b" }))`:                                     "a line has no \"besides\". Did you mean \"beside\"?\n  It has: to, title, side, about, copy, beside, words\n  at .marginalia.js:2",
		`.search("X", f => f.entry("A", { to: "/a", copy: "b" }))`:                                         "a line copies a text or leads somewhere: it has \"copy\", or \"to\"\n  at .marginalia.js:2",
		`.search("X", f => f.entries([1]))`:                                                                "this needs a query, such as tickets()\n  at .marginalia.js:2",
		`.search("X", f => f.anwser(() => 1))`:                                                             "search \"X\" has no \"anwser\". Did you mean \"answer\"?\n  It has: entry, entries, answer, start, words, where, rank, use\n  at .marginalia.js:2",
	} {
		_, _, err := load(t, files{Name: "module.exports = require('marginalia').site('x')\n" + rules + ";"})
		require.EqualError(t, err, ".marginalia.js: "+want, rules)
	}
}
