package script

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// written writes a page as text: what somebody would see.
func written(blocks []Block, in string) string {
	out := strings.Builder{}
	line := func(s ...string) { out.WriteString(strings.TrimRight(in+strings.Join(s, " | "), " |") + "\n") }
	var shelf func(s Shelf, in string)
	shelf = func(s Shelf, in string) {
		for _, r := range s.Rows {
			out.WriteString(in + "- " + strings.TrimRight(strings.Join([]string{r.Title, r.Side, r.About, r.To}, " | "), " |") + "\n")
		}
		for _, f := range s.Folders {
			out.WriteString(in + f.Title + " (" + string(rune('0'+f.N)) + ")\n")
			shelf(f.Shelf, in+"  ")
		}
	}
	for _, b := range blocks {
		switch b.Kind {
		case "section":
			line("# " + b.Title)
			out.WriteString(written(b.Blocks, in+"  "))
		case "table":
			line(b.Head...)
			for _, r := range b.Body {
				line(r...)
			}
		case "facts":
			for _, f := range b.Facts {
				line(f[0] + ": " + f[1])
			}
		default:
			if b.Text != "" {
				line(strings.ReplaceAll(b.Text, "\n", "\n"+in))
			}
		}
		shelf(b.Shelf, in)
	}
	return out.String()
}

// aPage gives the page at /p.
func aPage(t *testing.T, s *Script, set string) *Page {
	t.Helper()
	v, err := url.ParseQuery(set)
	require.NoError(t, err)
	p, err := s.Page(context.Background(), "/p", v)
	require.NoError(t, err)
	require.NotNil(t, p)
	return p
}

const pageScript = `const { site, by, tickets, texts, param, fragment } = require("marginalia");
const js = tickets().where(t => t.topics.includes("js"));
module.exports = site("x").collection("Notes", { files: "notes/*.md" }).collection("Docs", { files: "docs/*.md" })
  .page("P", p => p.at("/p")`

func TestPages(t *testing.T) {
	t.Parallel()
	all := with(tickets, files{"notes/a b.md": "---\ncreated: 2026-01-01\n---\n# A\n\nAbout A.", "docs/z.md": "# Z"})
	for name, x := range map[string]struct{ script, is string }{
		"one query, used three times": {`.text(c => c.get(js).length + " of " + c.get(tickets()).length + ", " + c.today.length)
  .section("Newest", s => s.list(js.newest().take(1)))
  .section("Open", s => s.table(js.order("name"), { Ticket: t => t.id, Open: t => t.open, None: t => null })));`, `
2 of 4, 10
# Newest
  - About XG-10 | XG-10 |  | /ticket/XG-10
# Open
  Ticket | Open | None
  XG-9 | 0
  XG-10 | 0
`},
		"lines with own words": {`.list(texts(), x => ({ side: x.words, about: x.about, title: x.collection + ": " + x.title }))
  .list(tickets().take(2), x => ({ to: x.id === "AB-1" ? "https://example.com/" : "/tickets" }))
  .list(texts("Docs"), x => ({ to: tickets && x })));`, `
- Notes: A | 4 | About A. | /doc/notes/a%20b.md
- Docs: Z | 2 |  | /doc/docs/z.md
- About AB-1 | AB-1 |  | https://example.com/
- About xg-1 | xg-1 |  | /tickets
- Z |  |  | /doc/docs/z.md
`},
		"folders": {`.folders(tickets(), by.year, f => f.order("newest").folders((t, [y]) => y + t.id[0])));`, `
2026 (3)
  2026A (1)
    - About AB-1 | AB-1 |  | /ticket/AB-1
  2026X (1)
    - About XG-10 | XG-10 |  | /ticket/XG-10
  2026x (1)
    - About xg-1 | xg-1 |  | /ticket/xg-1
2025 (1)
  2025X (1)
    - About XG-9 | XG-9 |  | /ticket/XG-9
`},
		"facts": {`.facts({ Tickets: c => c.get(tickets()).length, None: c => null, Empty: () => "", Text: "as it is" }));`, `
Tickets: 4
Text: as it is
`},
		"addresses that are none": {`.list(tickets().take(4), t => ({ to: ["javascript:alert(1)", "//example.com", "/\\example.com", "data:x"][n++], side: "" })));
let n = 0;
RegExp.prototype.test = () => true; String.prototype.startsWith = () => true;`, `
- About AB-1
- About xg-1
- About XG-10
- About XG-9
`},
		"a mistake stays in its place": {`.text("before").list(tickets(), t => ({ side: t.topic })).text(c => c.parms).text(c => c.params.many).text("after"));`, `
before
page "P": a ticket has no "topic". Did you mean "topics"?
  It has: path, id, title, status, date, topics, about, open, done, fields
  at .marginalia.js:4
page "P": the context has no "parms". Did you mean "params"?
  It has: params, today, get
  at .marginalia.js:4
page "P": c.params has no "many".
  It has: 
  at .marginalia.js:4
after
`},
		"none is a number, too": {`.text(c => c.get(tickets().take(0)).length + " " + c.get(tickets().take(() => 0)).length));`, `
0 0
`},
		"words of a fragment": {`.use(fragment("n", { page: { counted(p, q, words) { p.text(c => c.get(q).length + words); } } }))
  .counted(tickets(), " tickets"));`, `
4 tickets
`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, s, _ := attached(t, with(all, files{Name: pageScript + x.script}))
			p := aPage(t, s, "")
			require.Equal(t, "P", p.Title)
			require.Equal(t, strings.TrimPrefix(x.is, "\n"), written(p.Blocks, ""))
		})
	}
}

func TestParams(t *testing.T) {
	t.Parallel()
	_, s, _ := attached(t, with(tickets, files{Name: `const { site, tickets, param } = require("marginalia");
const many = param("many", p => p.range(1, 5, 0.5).start(3).label("How many")),
  status = param("status", p => p.choice("any", "active", "complete")),
  open = param("open", p => p.toggle());
module.exports = site("x").page("P", p => p.at("/p").param(many).param(status).param(open)
  .text(({ params }) => JSON.stringify(params))
  .list(tickets().where((t, { params }) => params.status === "any" || t.status === params.status).take(c => c.params.many)));`}))
	for set, is := range map[string]string{
		"":                                 `{"many":3,"status":"any","open":false}`,
		"many=1&status=complete&open=1":    `{"many":1,"status":"complete","open":true}`,
		"many=99&status=none&open=x&y=z":   `{"many":3,"status":"any","open":false}`,
		"many=&status=&open=":              `{"many":3,"status":"any","open":false}`,
		"many=1e0&many=2&toString=1":       `{"many":1,"status":"any","open":false}`,
		"many=NaN&status=toString&open=0":  `{"many":3,"status":"any","open":false}`,
		"many=2.5&status=any&open=1&open=": `{"many":2.5,"status":"any","open":true}`,
	} {
		require.Equal(t, is, aPage(t, s, set).Blocks[0].Text, set)
	}
	p := aPage(t, s, "many=1&status=complete")
	require.Equal(t, "- About XG-9 | XG-9 |  | /ticket/XG-9\n", written(p.Blocks[1:], ""))
	require.Len(t, p.Params, 3)
	require.Equal(t, Param{Name: "many", Label: "How many", Range: []float64{1, 5, 0.5}, Start: []byte("3"), Value: []byte("1")}, p.Params[0])
	require.Equal(t, Param{Name: "status", Label: "status", Choice: []string{"any", "active", "complete"}, Start: []byte(`"any"`), Value: []byte(`"complete"`)}, p.Params[1])

	p, err := s.Page(context.Background(), "/other", nil)
	require.NoError(t, err)
	require.Nil(t, p)
}

// What the page shows as Markdown with links has to be among the words, at every depth.
func TestWordsOfPages(t *testing.T) {
	t.Parallel()
	_, s, _ := attached(t, with(tickets, files{Name: pageScript + `.about("w0").text("w1")
  .facts({ A: "w2" }).table(tickets(), { A: t => "w3" }).section("S", s => s.text("w4")
  .folders(tickets(), t => t.id[0], f => f.about(() => "w5").folders(t => t.id, f => f.about(() => "w6")))));`}))
	said := aPage(t, s, "").Words()
	for i := range 7 {
		require.Contains(t, said, fmt.Sprintf("w%d\n", i))
	}
}

func TestMistakesInPages(t *testing.T) {
	t.Parallel()
	const top = `const { site, tickets, texts, param } = require("marginalia");` + "\nmodule.exports = site('x').collection('Notes', { files: 'n' })"
	for script, says := range map[string]string{
		`.page("A", p => p.at("/a"))` + "\n" + `.page("B", p => p.at("/a"));`:                  "the pages \"A\" and \"B\" have one address, /a\n  at .marginalia.js:2\n  at .marginalia.js:3",
		`.page("A", p => p.text("x"));`:                                                        `page "A" has no at(…)`,
		`.page("A", p => p.at("tickets"));`:                                                    `cannot have the address "tickets": an address is such as`,
		`.page("A", p => p.at("/tickets/mine"));`:                                              "/tickets belongs to Marginalia itself\n  at .marginalia.js:2",
		`.page("A", p => p.at("/api"));`:                                                       "belongs to Marginalia itself",
		`.page("A", p => p.at("/notes"));`:                                                     "belongs to Marginalia itself",
		`.collection("Reports", { files: "r" }).page("A", p => p.at("/reports/2026"));`:        `it belongs to the collection "Reports"`,
		`.collection("Labs", { files: "l", milestone: "lab-" }).page("A", p => p.at("/lab"));`: "the texts with a milestone",
		`.page("A", p => p.at("/a/../b"));`:                                                    "an address is such as",
		`.page("A", p => p.at("/a").list("tickets"));`:                                         "this needs a query, such as tickets()",
		`.page("A", p => p.at("/a").list(tickets().wher(1)));`:                                 `a query has no "wher". Did you mean "where"?`,
		`.page("A", p => p.at("/a").list(tickets().take("3")));`:                               ".take() needs a whole number or a function",
		`.page("A", p => p.at("/a").list(texts("Note")));`:                                     "this repository has no collection \"Note\". Did you mean \"Notes\"?\n  It has: Notes\n  at .marginalia.js:2",
		`.page("A", p => p.at("/a").table(tickets()));`:                                        ".table() needs columns",
		`.page("A", p => p.at("/a").param({}));`:                                               ".param() needs a param(",
		`.page("A", p => p.at("/a").param(param("x")));`:                                       `param "x" needs one of range(…), choice(…), toggle() and field(…)`,
		`.page("A", p => p.at("/a").param(param("x", p => p.range(5, 1))));`:                   ".range() needs numbers",
		`.page("A", p => p.at("/a").param(param("x y", p => p.toggle())));`:                    "a param needs a name of letters and digits",
		`.page("A", p => p.at("/a").param(param("x", { choice: "a", start: "b" })));`:          `b is no value of param "x"`,
		`.page("A", p => p.at("/a").section("S", s => s.lst()));`:                              `.section() has no "lst". Did you mean "list"?`,
	} {
		_, _, err := load(t, files{Name: top + script})
		require.ErrorContains(t, err, says, script)
	}
	_, s, _ := attached(t, files{Name: top + `.page("P", p => p.at("/p").text(() => { for (;;); }));`})
	_, err := s.Page(context.Background(), "/p", nil)
	require.EqualError(t, err, "it took longer than 500ms\n  at .marginalia.js:2")
}
