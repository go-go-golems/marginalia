package script

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/stretchr/testify/require"
)

type files map[string]string

// top makes a folder called "sample" with these files.
func top(t *testing.T, all files) string {
	t.Helper()
	d := filepath.Join(t.TempDir(), "sample")
	require.NoError(t, os.MkdirAll(d, 0o700))
	for p, s := range all {
		full := filepath.Join(d, p)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
		require.NoError(t, os.WriteFile(full, []byte(s), 0o600))
	}
	return d
}

func load(t *testing.T, all files) (*config.Config, *Script, error) {
	t.Helper()
	c, s, err := Load(context.Background(), top(t, all))
	if s != nil {
		t.Cleanup(s.Close)
	}
	return c, s, err
}

const everythingYAML = `
title: Glimmung OS
lead: Each lab adds one ability.
guide: handbook/README.md
data: .notes
collections:
  - {name: Labs, one: Lab, files: "handbook/[0-9][0-9]-*.md", milestone: lab-, home: true}
  - {name: Reports, files: [reports/overview.md, "reports/*.md"], about: What was measured., facet: arm}
  - {name: Book, files: "book/*.html", style: book/book.css}
source: {first: [boot, nucleus], apart: [reader], only: [boot], without: []}
facets: [{id: x86, label: x86}, {id: arm, label: Arm}]
earlier: {name: before, path: ~/before}
glossary: docs/glossary.yaml
compile_commands: out/compile_commands.json
studio: .studio
check: {without: "reports/**"}
names: [{files: "**/*.go", use: go}, {files: "**/*.lua", command: [tools/lua, -x]}]
`

const everythingJS = `
const { site } = require("marginalia");
module.exports = site("Glimmung OS")
  .lead("Each lab adds one ability.")
  .guide("handbook/README.md")
  .data(".notes")
  .collection("Labs", c => c
    .one("Lab").files("handbook/[0-9][0-9]-*.md").milestone("lab-").home())
  .collection("Reports", {
    files: ["reports/overview.md", "reports/*.md"], about: "What was measured.", facet: "arm" })
  .collection("Book", c => c.files("book/*.html").style("book/book.css"))
  .source(s => s.first("boot", "nucleus").apart("reader").only("boot").without())
  .facet("x86").facet("arm", "Arm")
  .earlier("before", "~/before")
  .glossary("docs/glossary.yaml")
  .compileCommands("out/compile_commands.json")
  .studio(".studio")
  .check(c => c.without("reports/**"))
  .names("**/*.go", { use: "go" })
  .names("**/*.lua", n => n.command("tools/lua", "-x"));
`

// A script can say all that YAML can, and the result is the same.
func TestSettings(t *testing.T) {
	t.Parallel()
	inYAML, none, err := load(t, files{config.Name: everythingYAML})
	require.NoError(t, err)
	require.Nil(t, none)
	inJS, s, err := load(t, files{Name: everythingJS})
	require.NoError(t, err)
	require.NotNil(t, s)
	require.Equal(t, Name, inJS.From)
	inJS.From, inJS.Root = inYAML.From, inYAML.Root
	require.Equal(t, inYAML, inJS)

	usual, _, err := load(t, files{})
	require.NoError(t, err)
	// every setting is used above: a new one must not be forgotten. A setting that has a
	// value without being named would not be missed, so each has to differ from the usual one
	var differ func(said, without reflect.Value)
	differ = func(said, without reflect.Value) {
		for i := range said.NumField() {
			f := said.Type().Field(i)
			if f.Type.Kind() == reflect.Struct {
				differ(said.Field(i), without.Field(i))
			} else if f.Name != "Packs" && f.Tag.Get("yaml") != "-" { // a script says .use(docmgr())
				require.NotEqual(t, without.Field(i).Interface(), said.Field(i).Interface(), f.Name)
			}
		}
	}
	differ(reflect.ValueOf(*inYAML), reflect.ValueOf(*usual))

	bare, _, err := load(t, files{Name: `module.exports = require("marginalia").site("sample")`})
	require.NoError(t, err)
	bare.From, bare.Root = usual.From, usual.Root
	require.Equal(t, usual, bare, "without words, everything is as usual")
	off, _, err := load(t, files{Name: `module.exports = require("marginalia").site("x").names()`})
	require.NoError(t, err)
	require.Empty(t, off.Names)
}

func TestSeveralFiles(t *testing.T) {
	t.Parallel()
	c, s, err := load(t, files{
		".marginalia.d/10-texts.js": `import { about } from "./lib/words.js";
export default s => s.collection("Labs", { files: "labs/*.md", about });`,
		".marginalia.d/20-more.js": `// require and module.exports work as well
const { about } = require("./lib/words.js");
module.exports = s => s.lead(about).collection("Notes", { files: "notes/*.md" });`,
		".marginalia.d/lib/words.js": `export const about = "One of " + [1, 2].length;`,
		".marginalia.d/README.md":    "This is no part.",
	})
	require.NoError(t, err)
	require.NotNil(t, s)
	require.Equal(t, "sample", c.Title, "without a site, the name of the folder")
	require.Equal(t, FolderName, c.From)
	require.Equal(t, "One of 2", c.Lead)
	require.Equal(t, []string{"Labs", "Notes"}, []string{c.Collections[0].Name, c.Collections[1].Name})

	c, _, err = load(t, files{
		".marginalia.d/a.js": `export default s => s.lead("x");`,
		".marginalia.d/b.js": `import { site } from "marginalia"; export default site("Its own name");`,
	})
	require.NoError(t, err)
	require.Equal(t, []string{"Its own name", "x"}, []string{c.Title, c.Lead}, "any file can give the site")
}

func TestMistakes(t *testing.T) {
	t.Parallel()
	one := func(s string) files { return files{Name: s} }
	part := func(s string) files { return files{".marginalia.d/10-a.js": s} }
	const site = `const { site, by } = require("marginalia");` + "\n"
	for name, x := range map[string]struct {
		files files
		says  []string // each of these
	}{
		"unknown word": {one(site + `module.exports = site("x")
  .tickets(t => t.folder(by.year));`), []string{`.tickets() has no "folder". Did you mean "folders"?`, "It has: folders, order, where, doc, use\n  at .marginalia.js:3"}},
		"unknown word in an object": {one(site + `module.exports = site("x").collection("A", { file: "a.md" });`),
			[]string{`collection "A" has no "file". Did you mean "files"?`, "at .marginalia.js:2"}},
		"a word of every object": {one(site + `module.exports = site("x").constructor("y");`), []string{`.site() has no "constructor"`}},
		"assignment":             {one(site + `const s = site("x"); s.lead = "y"; module.exports = s;`), []string{"write .lead(…), not .lead = …", "js:2"}},
		"two collections without files": {one(site + "module.exports = site('x')\n.collection('A')\n.collection('B', {about: 'x'});"),
			[]string{"collection \"A\" has no files(…)\n  at .marginalia.js:3\ncollection \"B\" has no files(…)\n  at .marginalia.js:4"}},
		"a collection twice": {one(site + "module.exports = site('x')\n.collection('A', {files: 'a'})\n.collection('A', {files: 'b'});"),
			[]string{`there is already a collection "A", at .marginalia.js:3`, "at .marginalia.js:4"}},
		"no text":         {one(site + `module.exports = site("x").lead(5);`), []string{".lead() needs a text", "js:2"}},
		"no function":     {one(site + `module.exports = site("x").tickets(t => t.folders("year"));`), []string{".folders() needs a function"}},
		"no known rule":   {one(site + `module.exports = site("x").tickets(t => t.folders(by.statuss));`), []string{`by has no "statuss". Did you mean "status"?`, "js:2"}},
		"no known export": {one(`const { sites } = require("marginalia");`), []string{`"marginalia" has no "sites". Did you mean "site"?`, "js:1"}},
		"no known order":  {one(site + `module.exports = site("x").tickets(t => t.order("new"));`), []string{"one of: newest, oldest, name"}},
		"no number":       {one(site + `module.exports = site("x").tickets(t => t.folders(by.year, f => f.above("2")));`), []string{".above() needs a whole number"}},
		"no builder":      {one(site + `module.exports = site("x").tickets(5);`), []string{".tickets() needs a function or an object"}},
		"no site":         {one(`exports.x = 1;`), []string{".marginalia.js has to give a site: module.exports = site(…)"}},
		"what the settings refuse": {one(site + `module.exports = site("x").collection("A", { files: "a", facet: "arm" });`),
			[]string{`.marginalia.js: "A" has the unknown facet "arm"`}},
		"no such module": {one(`require("fs");`), []string{`there is no module "fs" here`, "at .marginalia.js:1"}},
		"syntax":         {part("export default s => s\n  .lead(\"x\"\n  .guide(\"y\");\n"), []string{`.marginalia.d/10-a.js:3:13: Expected ")" but found ";"`}},
		"an error":       {one("\nnull.x"), []string{"TypeError", "at .marginalia.js:2"}},
		"two sites": {files{".marginalia.d/10-a.js": `export { x as default } from "./lib/a.js";`,
			".marginalia.d/20-b.js":  `import { site } from "marginalia"; export default site("B");`,
			".marginalia.d/lib/a.js": `import { site } from "marginalia"; export const x = site("A");`},
			[]string{"two files give a site: .marginalia.d/10-a.js and .marginalia.d/20-b.js"}},
		"no part": {files{".marginalia.d/months.js": `export const months = ["January"];`},
			[]string{".marginalia.d/months.js gives no part of the site", "belongs into a folder below"}},
		"tickets in two files": {files{".marginalia.d/20-a.js": "import { by } from 'marginalia';\nexport default s => s\n  .tickets(t => t.folders(by.year));",
			".marginalia.d/40-b.js": "import { by } from 'marginalia';\nexport default s => s.tickets(t => t.folders(by.month));"},
			[]string{".tickets(…) stands in two files. The other place is .marginalia.d/20-a.js:3\n  at .marginalia.d/40-b.js:2"}},
		"no part at all": {files{".marginalia.d/lib/a.js": ""}, []string{"there is no .js file in .marginalia.d"}},
		"a name that the other file does not have": {files{".marginalia.d/lib/m.js": "export const monthName = m => m;",
			".marginalia.d/10-a.js": "import { monthNam } from './lib/m.js';\nexport default s =>\n s.lead(monthNam);"},
			[]string{`./lib/m.js has no "monthNam". Did you mean "monthName"?`, "at .marginalia.d/10-a.js:3"}},
		"no such file": {part(`import { x } from "./lib/moths.js"; export default s => s.lead(x);`), []string{`there is no file "./lib/moths.js"`, "10-a.js:1"}},
		"a circle": {files{".marginalia.d/lib/a.js": "import { b } from './b.js';\nexport const a = b + 1;",
			".marginalia.d/lib/b.js": "import { a } from './a.js';\nexport const b = a + 1;",
			".marginalia.d/10-a.js":  "import { a } from './lib/a.js'; export default s => s.lead(String(a));"},
			[]string{"before initialization", "at .marginalia.d/lib/"}},
		"outside":           {part(`import x from "../../other.json"; export default s => s.lead(x);`), []string{"10-a.js:1"}},
		"outside, in full":  {part(`import x from "/etc/hostname"; export default s => s.lead(x);`), []string{"there is no module"}},
		"two kinds":         {files{Name: "", config.Name: ""}, []string{".marginalia.js and .marginalia.yaml exist: keep one of them"}},
		"calls without end": {one(`const f = () => f() + 1; f();`), []string{".marginalia.js"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, _, err := load(t, x.files)
			require.Error(t, err)
			for _, s := range x.says {
				require.ErrorContains(t, err, s)
			}
			require.LessOrEqual(t, strings.Count(err.Error(), "\n  at "), max(1, strings.Count(strings.Join(x.says, ""), "\n  at ")), err.Error())
			require.NotContains(t, err.Error(), "marginalia/grammar.js")
		})
	}
}

// A link in the repository that leads out of it is no way out.
func TestLinkToTheOutside(t *testing.T) {
	t.Parallel()
	d := top(t, files{".marginalia.d/10-a.js": `import x from "./link.json"; export default s => s.lead(x.a);`})
	require.NoError(t, os.WriteFile(filepath.Join(d, "../outside.json"), []byte(`{"a": "seen"}`), 0o600))
	require.NoError(t, os.Symlink("../../outside.json", filepath.Join(d, FolderName, "link.json")))
	_, _, err := Load(context.Background(), d)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "seen")
}

// There is nothing with which a script could reach anything else.
func TestNothingElseIsThere(t *testing.T) {
	t.Parallel()
	c, _, err := load(t, files{Name: `const { site } = require("marginalia");
module.exports = site("x").lead(["process", "console", "setTimeout", "fetch", "global", "Buffer"]
  .filter(n => typeof globalThis[n] !== "undefined").join(" "));`})
	require.NoError(t, err)
	require.Empty(t, c.Lead)
}

func TestLimits(t *testing.T) {
	t.Parallel()
	for name, x := range map[string][2]string{
		"a loop":             {"\nfor (;;);", "it took longer than 2s\n  at .marginalia.js:2"},
		"a search":           {"\n/(a|aa)+$/.test('a'.repeat(90) + 'b') || /^(?=(a+)+$)\\1/.test('a'.repeat(90) + 'b');", "at .marginalia.js:2"},
		"a loop in a search": {"\nfor (;;) try { /^(?=(a+)+$)\\1/.test('a'.repeat(90) + 'b') } catch {}", "it took longer than 2s"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			from := time.Now()
			_, _, err := load(t, files{Name: x[0]})
			require.ErrorContains(t, err, x[1])
			require.Less(t, time.Since(from), 4*time.Second)
		})
	}
}

// ---- folders

func attached(t *testing.T, all files) (*config.Config, *Script, string) {
	t.Helper()
	d := top(t, all)
	require.NoError(t, exec.Command("git", "-C", d, "init", "-q").Run()) // #nosec G204
	c, s, err := Load(context.Background(), d)
	require.NoError(t, err)
	t.Cleanup(s.Close)
	r, err := repo.New(c)
	require.NoError(t, err)
	n := names.New(c, r)
	t.Cleanup(n.Close)
	s.Attach(r, project.New(c, r), n)
	return c, s, d
}

func aTicket(id, status, topics string) string {
	return "---\nTitle: About " + id + "\nTicket: " + id + "\nStatus: " + status + "\nTopics: [" + topics + "]\n---\n"
}

// drawn writes folders one below the other: title (address, count), and what is in them.
func drawn(f Folders, in string) string {
	out := ""
	for _, x := range f.Folders {
		out += in + x.Title + " " + x.To + " " + string(rune('0'+x.N)) + "\n" + drawn(x.Folders, in+"  ")
	}
	for _, p := range f.List {
		out += in + "- " + filepath.Base(strings.TrimSuffix(p, "/index.md")) + "\n"
	}
	return out
}

var tickets = files{
	"ttmp/2025/11/02/XG-9--a/index.md":  aTicket("XG-9", "complete", "js"),
	"ttmp/2026/02/03/XG-10--b/index.md": aTicket("XG-10", "active", "js, docs"),
	"ttmp/2026/02/04/xg-1--c/index.md":  aTicket("xg-1", "active", "docs, docs"),
	"ttmp/2026/12/05/AB-1--d/index.md":  aTicket("AB-1", "active", ""),
}

func with(all files, more files) files {
	out := files{}
	for _, m := range []files{all, more} {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

func TestFolders(t *testing.T) {
	t.Parallel()
	for name, x := range map[string]struct{ script, is string }{
		"year and month": {`t.folders(by.year, f => f.order("newest"))
  .folders(by.month, f => f.title(m => ["Jan", "Feb"][m - 1]))`, `
2026 /tickets/2026 3
  Feb /tickets/2026/02 2
    - xg-1--c
    - XG-10--b
  12 /tickets/2026/12 1
    - AB-1--d
2025 /tickets/2025 1
  11 /tickets/2025/11 1
    - XG-9--a
`},
		"inside, only where there are many": {`t.folders(by.year, y => y.folders(by.prefix, f => f.above(1).order("size")))`, `
2025 /tickets/2025 1
  - XG-9--a
2026 /tickets/2026 3
  AB /tickets/2026/AB 1
    - AB-1--d
  XG /tickets/2026/XG 1
    - XG-10--b
  xg /tickets/2026/xg 1
    - xg-1--c
`},
		"several folders for one, and the rest": {`t.folders(by.topic, f => f.rest("Nothing").order((a, b) => a < b ? 1 : -1))`, `
js /tickets/js 2
  - XG-10--b
  - XG-9--a
docs /tickets/docs 2
  - xg-1--c
  - XG-10--b
Nothing /tickets/- 1
  - AB-1--d
`},
		"the newest entry decides": {`t.folders(x => x.id[0], f => f.order("newest"))`, `
A /tickets/A 1
  - AB-1--d
x /tickets/x 1
  - xg-1--c
X /tickets/X 2
  - XG-10--b
  - XG-9--a
`},
		"some of them, without folders": {`t.where(x => x.status === "active" && x.open === 0).order("name")`, `
- AB-1--d
- xg-1--c
- XG-10--b
`},
		"odd keys": {`t.folders(x => ({ "XG-9": ".", "XG-10": "..", "xg-1": "~a/b", "AB-1": "-" })[x.id])`, `
- /tickets/~- 1
  - AB-1--d
. /tickets/~. 1
  - XG-9--a
.. /tickets/~.. 1
  - XG-10--b
~a/b /tickets/~~a%2Fb 1
  - xg-1--c
`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, s, _ := attached(t, with(tickets, files{Name: `const { site, by } = require("marginalia");
module.exports = site("x").tickets(t => ` + x.script + `);`}))
			f := s.Folders(context.Background())["/tickets"]
			require.Empty(t, f.Error)
			require.Equal(t, strings.TrimPrefix(x.is, "\n"), drawn(f, ""))
		})
	}
}

func TestFoldersOfCollections(t *testing.T) {
	t.Parallel()
	c, s, d := attached(t, with(tickets, files{
		"notes/2026-01-01-a.md": "---\ncreated: 2026-01-01\n---\n# A", "notes/2026-02-01-b.md": "---\ncreated: 2026-02-01\n---\n# B",
		"ttmp/2025/11/02/XG-9--a/report.md": "# R", "README.md": "# Start",
		Name: `const { site, by } = require("marginalia");
module.exports = site("x")
  .collection("Notes", c => c.files("notes/*.md").home().folders(by.month, f => f.about((m, some) => some.map(x => x.title).join())))
  .collection("Reports", c => c.files("ttmp/**/report.md").about("x").folders(x => x.ticket.id))
  .collection("Others", c => c.files("*.md"));`}))
	all := s.Folders(context.Background())
	require.Len(t, all, 2, "only the lists that the script describes")
	require.Equal(t, "01 /texts/notes/01 1\n  - 2026-01-01-a.md\n02 /texts/notes/02 1\n  - 2026-02-01-b.md\n", drawn(all[c.Collections[0].Address], ""))
	require.Equal(t, "A", all["/"].Folders[0].About)
	require.Equal(t, 2, all["/"].Count())
	require.Equal(t, "XG-9 /reports/XG-9 1\n  - report.md\n", drawn(all["/reports"], ""))

	// a file more, and the answer is a new one, also if who asks has gone
	require.NoError(t, os.WriteFile(filepath.Join(d, "notes/c.md"), []byte("---\ncreated: 2026-02-03\n---\n# C"), 0o600))
	time.Sleep(1100 * time.Millisecond) // the list of files is kept for a second
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	require.Equal(t, 2, s.Folders(gone)["/"].Folders[1].N)
}

func TestMistakesInRules(t *testing.T) {
	t.Parallel()
	for script, says := range map[string]string{
		`t.folders(x => x.topic)`:                              "a ticket has no \"topic\". Did you mean \"topics\"?\n  It has: path, id, title, status, date, topics, about, open, done, fields\n  at .marginalia.js:2",
		`t.folders(x => { x.title = "mine"; })`:                "a ticket is only for reading: \"title\" cannot be set\n  at .marginalia.js:2",
		`t.folders(x => x.topics.push("mine"))`:                "object is not extensible\n  at .marginalia.js:2",
		`t.folders(x => { for (;;); })`:                        "it took longer than 2s\n  at .marginalia.js:2",
		`t.folders(by.year, f => f.title(y => y.no.no))`:       "at .marginalia.js:2",
		`t.folders(by.year, f => f.order(() => { throw 5; }))`: "5",
	} {
		t.Run(script, func(t *testing.T) {
			t.Parallel()
			_, s, _ := attached(t, with(tickets, files{"a.md": "# A", Name: `const { site, by } = require("marginalia");
module.exports = site("x").tickets(t => ` + script + `).collection("A", c => c.files("a.md").folders(x => "one"));`}))
			all := s.Folders(context.Background())
			require.Contains(t, all["/tickets"].Error, says)
			require.Len(t, all["/tickets"].List, 4, "the list is there without folders")
			require.Equal(t, "one /a/one 1\n  - a.md\n", drawn(all["/a"], ""), "and the other one with them")
		})
	}
}

func TestFragments(t *testing.T) {
	t.Parallel()
	const dated = `const { site, by, fragment } = require("marginalia");
const dated = fragment("dated", { tickets: { byDate(t, order) { t.folders(by.year, f => f.order(order)); } } });
const quiet = s => s.lead("Both");
`
	c, s, _ := attached(t, with(tickets, files{Name: dated + `module.exports = site("x").use(dated, quiet).tickets(t => t.byDate("newest"));`}))
	require.Equal(t, "Both", c.Lead)
	require.Equal(t, "2026", s.Folders(context.Background())["/tickets"].Folders[0].Title)
	_, _, err := load(t, files{Name: dated + `module.exports = site("x").use(dated).tickets(t => t.byDat());`})
	require.ErrorContains(t, err, `Did you mean "byDate"?`)
	_, _, err = load(t, files{Name: dated + `module.exports = site("x").use(fragment("y", { ticket: {} }));`})
	require.ErrorContains(t, err, `the grammar has no "ticket". Did you mean "tickets"?`)
}
