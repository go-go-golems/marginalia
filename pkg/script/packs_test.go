package script

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const house = `import { pack } from "marginalia";
export default pack("house", p => p
  .part("tickets", "by year", s => s.tickets(t => t.folders(x => "pack " + x.date.slice(0, 4))))
  .part("pages", "two pages", s => s
    .page("Now", p => p.at("/now").text("from the pack"))
    .page("Later", p => p.at("/later").text("from the pack")))
  .part("cards", "one for tickets", s => s.card("ticket", c => c.text("from the pack")))
  .part("files", "labels", s => s.sidebar(b => b.file("**/*.md", f => f.label("from the pack"))))
  .part("glossary", "words", s => s.glossary("pack.yaml").lead("from the pack")));`

// said gives what a description consists of, in few words.
func said(t *testing.T, all files) (string, *Script) {
	t.Helper()
	c, s, err := load(t, all)
	require.NoError(t, err)
	d, out := s.described(), []string{c.Glossary, c.Lead}
	for _, p := range d.Pages {
		out = append(out, p.Name+p.Address)
	}
	out = append(out, fmt.Sprint(len(d.Cards), " cards"))
	for _, r := range d.Sidebar {
		out = append(out, r.Files)
	}
	return strings.Join(out, ", "), s
}

// What the repository says takes the place of what a pack says, in whichever order.
func TestBelow(t *testing.T) {
	t.Parallel()
	use := "import house from \"./lib/house.js\";\nexport default s => s.use(house());"
	own := `export default s => s
  .page("Now", p => p.at("/mine").text("mine"))
  .page("Third", p => p.at("/later").text("mine"))
  .glossary("mine.yaml")
  .card("ticket", c => c.where(t => t.open).text("mine"))
  .sidebar(b => b.file("a.md", f => f.label("mine")))
  .tickets(t => t.folders(x => x.status));`
	lib := ".marginalia.d/lib/house.js"
	alone, _ := said(t, files{lib: house, ".marginalia.d/1.js": use})
	require.Equal(t, "pack.yaml, from the pack, Now/now, Later/later, 1 cards, **/*.md", alone)
	for _, all := range []files{
		{lib: house, ".marginalia.d/1.js": use, ".marginalia.d/2.js": own},
		{lib: house, ".marginalia.d/1.js": own, ".marginalia.d/2.js": use},
	} {
		both, s := said(t, all)
		require.Equal(t, "mine.yaml, from the pack, Now/mine, Third/later, 2 cards, a.md, **/*.md", both)
		p := s.described().Packs
		require.Len(t, p, 1)
		require.Equal(t, []string{"tickets", "pages", "cards", "files", "glossary"}, p[0].Parts)
		n := "1"
		if all[".marginalia.d/2.js"] == own {
			n = "2"
		}
		at := " at .marginalia.d/" + n + ".js:"
		require.Equal(t, []string{".tickets(…)" + at + "7", `.page("Now", …)` + at + "2", `.page("Third", …)` + at + "3", ".glossary(…)" + at + "4"}, p[0].Replaced)
	}
}

func TestPartsOfAPack(t *testing.T) {
	t.Parallel()
	lib := ".marginalia.d/lib/house.js"
	some, s := said(t, files{
		lib:                  house,
		".marginalia.d/1.js": "import house from \"./lib/house.js\";\nexport default s => s.use(house.cards, house.glossary);",
		".marginalia.d/2.js": "import house from \"./lib/house.js\";\nexport default s => s.use(house.cards).use(house.cards);",
	})
	require.Equal(t, "pack.yaml, from the pack, 1 cards", some, "a part that is used twice counts once")
	require.Equal(t, []string{"cards", "glossary"}, s.described().Packs[0].Parts)
	all, _ := said(t, files{lib: house, ".marginalia.d/1.js": "import house from \"./lib/house.js\";\nexport default s => s.use(house);"})
	require.Contains(t, all, "Later/later", "without the () it means the same")
}

// A pack can use another, whose words lie below its own.
func TestPackOnAPack(t *testing.T) {
	t.Parallel()
	both, _ := said(t, files{
		".marginalia.d/lib/house.js": house,
		".marginalia.d/1.js": `import { pack } from "marginalia";
import house from "./lib/house.js";
const street = pack("street", p => p.part("all", "more", s => s.use(house.pages, house.glossary)
  .page("Now", p => p.at("/street").text("a street"))));
export default s => s.use(street()).lead("mine");`,
	})
	require.Equal(t, "pack.yaml, mine, Now/street, Later/later, 0 cards", both)
}

// What two packs in a pack have both can be settled by the repository, or by the pack around them.
func TestPacksInAPack(t *testing.T) {
	t.Parallel()
	three := func(around, end string) files {
		return files{Name: `const { site, pack } = require("marginalia");
const a = pack("a", p => p.part("x", "one", s => s.page("Now", p => p.at("/now").text("a")).lead("a"))),
  b = pack("b", p => p.part("x", "one", s => s.page("Later", p => p.at("/now").text("b")).lead("b"))),
  c = pack("c", p => p.part("x", "one", s => s.use(a(), b())` + around + `));
module.exports = site("x").use(c())` + end + `;`}
	}
	for name, x := range map[string]struct {
		around, end, want string
		replaced          []string
	}{
		"by the repository": {"", `.lead("mine").page("Now", p => p.at("/mine").text("mine"))`, ", mine, Now/mine, Later/now, 0 cards",
			[]string{`.page("Now", …) at .marginalia.js:5`, ".lead(…) at .marginalia.js:5", ".lead(…) at .marginalia.js:5"}},
		"the other one":   {"", `.lead("mine").page("Later", p => p.at("/mine").text("mine"))`, ", mine, Later/mine, Now/now, 0 cards", nil},
		"by the pack":     {`.lead("c").page("Third", p => p.at("/now").text("c"))`, "", ", c, Third/now, 0 cards", []string{}},
		"some of it each": {`.lead("c")`, `.page("Third", p => p.at("/now").text("mine"))`, ", c, Third/now, 0 cards", nil},
	} {
		got, s := said(t, three(x.around, x.end))
		require.Equal(t, x.want, got, name)
		if x.replaced != nil {
			require.ElementsMatch(t, x.replaced, s.described().Packs[0].Replaced, name)
		}
	}
	_, _, err := load(t, three("", `.lead("mine")`))
	require.ErrorContains(t, err, `the packs "a" and "b" both have .page("Now", …). Say it yourself`)
	require.NotContains(t, err.Error(), ".lead")
}

func TestMistakesWithPacks(t *testing.T) {
	t.Parallel()
	two := `const { site, pack } = require("marginalia");
const a = pack("a", p => p.part("x", "one", s => s.page("Now", p => p.at("/now").text("a")).lead("a"))),
  b = pack("b", p => p.part("x", "one", s => s.page("Now", p => p.at("/b").text("b")).lead("b")));
`
	for script, want := range map[string]string{
		two + `module.exports = site("x").use(a(), b());`: `the packs "a" and "b" both have .page("Now", …). Say it yourself, or use only some parts of a pack
  at .marginalia.js:3
the packs "a" and "b" both have .lead(…). Say it yourself, or use only some parts of a pack`,
		two + `module.exports = site("x").use(a.y);`:                                 `the pack "a" has no "y".`,
		two + `module.exports = site("x").tickets(t => t.use(a()));`:                 "a pack is for the site: s => s.use(…)\n  at .marginalia.js:4",
		two + `pack("c", p => p);`:                                                   "the pack \"c\" has no part(…)\n  at .marginalia.js:4",
		two + `pack("c", p => p.part("x", "one", s => s).part("x", "two", s => s));`: `the pack "c" has two parts "x"`,
		two + `pack("c", p => p.prt("x"));`:                                          `Did you mean "part"?`,
		two + `module.exports = site("x").use(7);`:                                   ".use() needs a function, a fragment or a pack",
	} {
		_, _, err := load(t, files{Name: script})
		require.ErrorContains(t, err, want)
	}
	c, _, err := load(t, files{Name: two + `module.exports = site("x").use(a(), b()).lead("mine").page("Now", p => p.at("/mine").text("mine"));`})
	require.NoError(t, err, "said by the repository, it is settled")
	require.Equal(t, "mine", c.Lead)
}

// The card of the repository comes first, and that of the pack is for the others.
func TestCardsOfAPack(t *testing.T) {
	t.Parallel()
	_, s, _ := attached(t, files{
		"ttmp/2026/02/03/XG-10--b/index.md": aTicket("XG-10", "active", "js"),
		"ttmp/2026/02/04/XG-11--c/index.md": aTicket("XG-11", "active", "security"),
		".marginalia.d/lib/house.js":        house,
		".marginalia.d/1.js": `import house from "./lib/house.js";
export default s => s.use(house()).card("ticket", c => c.where(t => t.topics.includes("security")).text("mine"));`,
	})
	for at, want := range map[string]string{"ttmp/2026/02/03/XG-10--b/index.md": "from the pack", "ttmp/2026/02/04/XG-11--c/index.md": "mine"} {
		card, err := s.Card(context.Background(), Rest{Kind: "ticket", Path: at})
		require.NoError(t, err)
		require.Equal(t, want, card[0].Text)
	}
}
