package script

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const linkScript = `const { site } = require("marginalia");
module.exports = site("x").collection("Docs", { files: "docs/*.md" })` + "\n"

// leads writes where the words of a text lead, one in each line, in the order of the words.
func leads(s *Script, file, text string) string {
	out, own := []string{}, s.Links(context.Background(), file, text)
	for w, l := range own.To {
		out = append(out, strings.TrimSpace(fmt.Sprintf("%s > %s %s", w, l.To, l.Hint)))
	}
	for w, rule := range own.Nowhere {
		out = append(out, fmt.Sprintf("%s > nowhere, %s", w, rule))
	}
	slices.Sort(out)
	return strings.Join(append(out, own.Problems...), "\n")
}

func TestLinks(t *testing.T) {
	t.Parallel()
	all := with(tickets, files{"docs/plan.md": "# The plan", "ttmp/2026/03/01/XG-10--again/index.md": aTicket("XG-10", "complete", "js")})
	for name, x := range map[string]struct{ script, text, is string }{
		"example 6 of the guide": {`.link("ticket", l => l.match(/\bX?G-\d+\b/).to((m, repo) => repo.ticket(m[0])).hint((m, t) => t.title + " (" + t.status + ")").must())
.link("standard", l => l.match(/\bRFC ?(\d{3,5})\b/).to(m => "https://www.rfc-editor.org/rfc/rfc" + m[1]))
.link("pull request", l => l.match(/\bPR #(\d+)\b/).to(m => "https://example.com/pull/" + m[1]));`,
			"See XG-9 and XG-9999, RFC 9110 and RFC9110. PR #106 did it, issue #12 not. XG-9 again.", `
PR #106 > https://example.com/pull/106
RFC 9110 > https://www.rfc-editor.org/rfc/rfc9110
RFC9110 > https://www.rfc-editor.org/rfc/rfc9110
XG-9 > /ticket/XG-9 About XG-9 (complete)
XG-9999 > nowhere, ticket`},
		"of two tickets with one name, the newest": {`.link("t", l => l.match("XG-10").to((m, r) => r.ticket(m[0])).hint((m, t) => t.date));`,
			"XG-10", "\nXG-10 > /ticket/XG-10 2026-03-01"},
		"the beginning of a name": {`.link("t", l => l.match(/\bG-\d\b/).to((m, r) => r.ticket(t => t.id.startsWith("X" + m[0]))));`,
			"G-9 G-7", "\nG-9 > /ticket/XG-9"},
		"a part of a longer word is none": {`.link("t", l => l.match(/G-\d/).to("/x"));`, "XG-1 G-12 G-1", "\nG-1 > /x"},
		"a text, and always the same": {`.link("plan", l => l.match("the plan (new)").to((m, r) => r.text("docs/plan.md")));`,
			"See the plan (new).", "\nthe plan (new) > /doc/docs/plan.md"},
		"parts with names, and parts that are missing": {`.link("x", l => l.match(/(?<word>a+)(b)?/i).to(m => "/" + m.groups.word + m.length + m[2]));`,
			"AA ab", "\nAA > /AA3undefined\nab > /a3b"},
		"the first rule that gives something": {`.link("a", l => l.match(/x\d/).to(m => m[0] === "x1" ? null : "/a").must()).link("b", l => l.match(/x\d/g).to("/b"));`,
			"x1 x2", "\nx1 > /b\nx2 > /a"},
		"within": {`.link("a", l => l.match("x").to("/a").within("notes/**")).link("b", l => l.match("y").to("/b").within("docs/**"));`,
			"x y", "\ny > /b"},
		"addresses that are none": {`.link("a", l => l.match("x1").to("javascript:alert(1)")).link("b", l => l.match("x2").to("//example.com"));
RegExp.prototype.test = () => true;`, "x1 x2", "\n"},
		"and what the author reads": {`.link("a", l => l.match(/x\d/).to("ticket/XG-9"));`, "x1 x2",
			"\nlink \"a\": \"ticket/XG-9\" is no address: it has to begin with /, http:// or https://"},
		"a mistake in one rule": {`.link("a", l => l.match(/x\d/).to((m, repo) => repo.tickt(m[0]))).link("b", l => l.match("y").to("/b"));`, "x1 x2 y", `
y > /b
link "a": repo has no "tickt". Did you mean "ticket"?
  It has: ticket, text, symbol
  at .marginalia.js:3`},
		"letters by their number": {`.link("a", l => l.match(/\u00a7 \d+/).to("/a"));`, "§ 5", "\n§ 5 > /a"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, s, _ := attached(t, with(all, files{Name: linkScript + x.script}))
			require.Equal(t, strings.TrimPrefix(x.is, "\n"), leads(s, "docs/other.md", x.text))
			require.Equal(t, strings.TrimPrefix(x.is, "\n"), leads(s, "docs/other.md", x.text), "from memory")
		})
	}
}

func TestLinksAreAskedOnce(t *testing.T) {
	t.Parallel()
	_, s, _ := attached(t, with(tickets, files{Name: linkScript + `.link("a", l => l.match(/x\d+/).to(() => "/" + n++)); let n = 0;`}))
	require.Equal(t, "x1 > /0\nx2 > /1", leads(s, "", "x1 x2 x1"))
	require.Equal(t, "x1 > /0\nx3 > /2", leads(s, "docs/a.md", "x3 x1"))

	_, s, _ = attached(t, with(tickets, files{Name: linkScript + `.link("a", l => l.match(/x\d+/).to(() => { for (;;); }));`}))
	require.Equal(t, "links: it took longer than 500ms\n  at .marginalia.js:3", leads(s, "", "x1"))
	require.Equal(t, "links: it took longer than 500ms\n  at .marginalia.js:3", leads(s, "", "x2"), "not tried again at once")
}

func TestMistakesInLinks(t *testing.T) {
	t.Parallel()
	for script, says := range map[string]string{
		`.link("a", l => l.to("/"));`:                               "link \"a\" has no match(…)\n  at .marginalia.js:3",
		`.link("a", l => l.match(/x/));`:                            `link "a" has no to(…)`,
		`.link("a", l => l.match(5));`:                              ".match() needs a pattern",
		`.link("a", l => l.match(/(?<=PR )#(\d+)/).to("/"));`:       "link \"a\": /(?<=PR )#(\\d+)/ looks at what stands before it",
		`.link("a", l => l.match(/#\d+(?! x)/).to("/"));`:           "looks at what stands behind it",
		`.link("a", l => l.match(/(a)\1/).to("/"));`:                `repeats a part of itself, such as \1`,
		`.link("a", l => l.match(/x/iy).to("/"));`:                  `/x/iy has the flag "y". A pattern can have g, i, m and s here`,
		`.link("a", l => l.match(/x*/).to("/"));`:                   "/x*/ fits an empty text, too\n  at .marginalia.js:3",
		`.link("a", l => l.match(/x/).to("/"))` + ".link('a', {});": `there is already a link "a"`,
	} {
		_, _, err := load(t, files{Name: linkScript + script})
		require.ErrorContains(t, err, says, script)
	}
}
