package script

import (
	"context"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Two tickets with diaries, and a text that belongs to none.
var noted = files{
	"ttmp/2026/02/03/BUG-1--a/index.md":  "---\nTitle: The display wakes up\nTicket: BUG-1\nStatus: active\nTopics: [js]\n---\n# One\n",
	"ttmp/2026/02/03/BUG-1--a/diary.md":  "---\nTitle: Diary\nDocType: reference\nSubject: clock\n---\n# Diary\n\n## Step 1: Measure\n\nCommit 1234567.\n\n## Step 2: Repair\n\nIt sleeps.\n",
	"ttmp/2026/02/04/IDEA-2--b/index.md": "---\nTitle: TCP in an idle moment\nTicket: IDEA-2\nStatus: done\n---\n# Two\n",
	"ttmp/2026/02/04/IDEA-2--b/diary.md": "# Diary\n\n## Step 1: Think\n\nNothing.\n",
	"docs/plan.md":                       "---\nDocType: plan\ndate: 2026-01-01\n---\n# Plan\n\n## Decision: one clock\n\nx\n",
}

const (
	bySubject = `
  .field("subject", "ticket", t => Object.keys(SUBJECTS).filter(k => SUBJECTS[k].test(t.title)))`
	steps = `
  .records("Steps", "ttmp/**/*diary*.md", d => d.sections
    .filter(x => /^Step \d/.test(x.title))
    .map(x => ({ title: x.title, to: x, commits: x.text.match(/\b[0-9a-f]{7,40}\b/g) ?? [] })))`
)

func described(rules string) string {
	return `const { site, tickets, texts, records, param } = require("marginalia");
const SUBJECTS = { power: /wakes|idle/i, network: /tcp/i };
module.exports = site("x").collection("Docs", c => c.files("docs/*.md"))` + rules
}

func TestFields(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, s, _ := attached(t, with(noted, files{Name: described(`
  .field("kind", "ticket", t => t.id.split("-")[0].toLowerCase())` + bySubject + `
  .field("type", "text", d => d.front.DocType)
  .field("subject", "text", d => d.front.Subject)
  .tickets(t => t.folders(x => x.fields.subject))
  .page("Power", p => p.at("/power").list(tickets().where(t => t.fields.subject.includes("power")).order("name"))
    .list(texts("Docs"), t => ({ side: t.fields.type, about: t.fields.subject.length })))
  .card("ticket", c => c.facts(t => t.fields))
  .card("file", c => c.facts(x => x.fields))
  .card("text", c => c.facts(x => x.fields))`)}))
	require.Equal(t, []Field{{"kind", "ticket"}, {"subject", "ticket"}, {"type", "text"}, {"subject", "text"}}, s.Fields(ctx))

	all, wrong := s.Values(ctx, "ticket")
	require.Empty(t, wrong)
	require.Equal(t, map[string]Values{
		"ttmp/2026/02/03/BUG-1--a/index.md":  {"kind": {"bug"}, "subject": {"power"}},
		"ttmp/2026/02/04/IDEA-2--b/index.md": {"kind": {"idea"}, "subject": {"power", "network"}},
	}, all)
	all, wrong = s.Values(ctx, "text")
	require.Empty(t, wrong)
	require.Equal(t, map[string]Values{
		"ttmp/2026/02/03/BUG-1--a/diary.md": {"type": {"reference"}, "subject": {"clock"}},
		"docs/plan.md":                      {"type": {"plan"}},
	}, all, "only their own, and no empty ones")

	require.Equal(t, "network /tickets/network 1\n  - IDEA-2--b\npower /tickets/power 2\n  - IDEA-2--b\n  - BUG-1--a\n", drawn(s.Folders(ctx)["/tickets"], ""))
	p, err := s.Page(ctx, "/power", nil)
	require.NoError(t, err)
	require.Equal(t, []Line{{To: "/ticket/IDEA-2", Title: "TCP in an idle moment", Side: "IDEA-2"}, {To: "/ticket/BUG-1", Title: "The display wakes up", Side: "BUG-1"}}, p.Blocks[0].Rows)
	require.Equal(t, []Line{{To: "/doc/docs/plan.md", Title: "Plan", Side: "plan", About: "0"}}, p.Blocks[1].Rows)

	card := func(l Rest) [][2]string {
		t.Helper()
		b, err := s.Card(ctx, l)
		require.NoError(t, err)
		return b[0].Facts
	}
	require.Equal(t, [][2]string{{"kind", "idea"}, {"subject", "power, network"}}, card(Rest{Kind: "ticket", Path: "ttmp/2026/02/04/IDEA-2--b/index.md"}))
	// what belongs to a ticket has its fields, but its own come first
	diary := "ttmp/2026/02/03/BUG-1--a/diary.md"
	require.Equal(t, [][2]string{{"type", "reference"}, {"subject", "clock"}, {"kind", "bug"}}, card(Rest{Kind: "text", Path: diary}))
}

func TestRecords(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, s, d := attached(t, with(noted, files{Name: `let asked = 0;
` + described(bySubject+steps+`
  .field("commit", "Steps", r => r.commits)
  .records("Decisions", ["docs/*.md", "none/*"], d => d.sections.filter(x => /^Decision/.test(x.title)).map(x => ({ title: x.title, asked: ++asked })))
  .search("Steps", x => x.where(r => !/Think/.test(r.title)).rank(r => r.commits.length ? 1.2 : 1))
  .page("All", p => p.at("/all")
    .list(records("Steps").newest(), r => ({ about: [r.ticket.id, r.fields.subject, r.fields.commit, r.rare].join() }))
    .list(records("Decisions"), r => ({ side: r.asked })))`)}))
	require.Equal(t, []string{"Steps", "Decisions"}, s.Records(ctx))
	items, wrong := s.Items(ctx, "Steps")
	require.Empty(t, wrong)
	diary := "ttmp/2026/02/03/BUG-1--a/diary.md"
	require.Equal(t, []Item{
		{Line{To: "/doc/" + diary + "#L8", Title: "Step 1: Measure", Side: "BUG-1"}, "2026-02-03", diary, 1.2, Values{"commit": {"1234567"}}},
		{Line{To: "/doc/" + diary + "#L12", Title: "Step 2: Repair", Side: "BUG-1"}, "2026-02-03", diary, 1, Values{}},
	}, items)

	rows := func(n int) string {
		t.Helper()
		p, err := s.Page(ctx, "/all", nil)
		require.NoError(t, err)
		out := []string{}
		for _, b := range p.Blocks[n:] {
			require.Empty(t, b.Text)
			for _, r := range b.Rows {
				out = append(out, strings.Trim(r.Title+" "+r.Side+" "+r.About, " "))
			}
		}
		return strings.Join(out, "\n")
	}
	require.Contains(t, rows(1), "Decision: one clock 1")

	// a change of one file is not asked of the others
	require.NoError(t, os.WriteFile(filepath.Join(d, "docs/other.md"), []byte("# O\n\n## Decision: two\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(d, diary), []byte("## Step 1: Anew\n"), 0o600))
	time.Sleep(1100 * time.Millisecond) // the list of files is kept for a second
	require.Equal(t, "Decision: two 2\nDecision: one clock 1", rows(1))
	items, _ = s.Items(ctx, "Steps")
	require.Len(t, items, 1)
	require.Equal(t, "Step 1: Anew", items[0].Title)
}

// What only some records have is no mistake, but a name that none has is one.
func TestOwnNamesOfRecords(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, s, _ := attached(t, with(noted, files{Name: described(`
  .records("Parts", "**/*.md", d => d.sections.map(x => x.level > 1 ? { title: x.title, line: 5, topics: "no", side: "deep" } : { title: x.title, date: "2020-01-01", to: "https://example.com" }))
  .page("A", p => p.at("/a").list(records("Parts").where(r => r.path === "docs/plan.md").order("oldest"), r => ({ about: String(r.line) })))
  .page("B", p => p.at("/b").list(records("Parts"), r => ({ about: r.sid })))`)}))
	p, err := s.Page(ctx, "/a", nil)
	require.NoError(t, err)
	require.Equal(t, []Line{{To: "https://example.com", Title: "Plan", Side: "2020-01-01", About: "undefined"}, {To: "/doc/docs/plan.md", Title: "Decision: one clock", Side: "deep", About: "5"}}, p.Blocks[0].Rows)
	p, err = s.Page(ctx, "/b", nil)
	require.NoError(t, err)
	require.Contains(t, p.Blocks[0].Text, `a record of "Parts" has no "sid". Did you mean "side"?`)
}

// A document without headings has no sections, but it has lines.
func TestRecordsOfLines(t *testing.T) {
	t.Parallel()
	_, s, _ := attached(t, with(noted, files{
		"ttmp/2026/02/03/BUG-1--a/tasks.md": "---\nTitle: Tasks\n---\n- [x] One\n- [ ] Two\n",
		"docs/page.html":                    "<h1>Page</h1>\n<p>One.</p>\n<p>TODO two.</p>",
		Name: described(`
  .collection("Pages", { files: "docs/*.html" })
  .records("Tasks", "**/tasks.md", d => d.text.split("\n").map((x, i) => {
    const m = /^- \[(.)\] (.*)/.exec(x);
    return m && { title: m[2], to: i + 1, mark: m[1] };
  }))
  .records("To do", "docs/*.html", d => d.text.split("\n").map((x, i) => /TODO/.test(x) && { title: x, to: i + 1 }))`),
	}))
	items, wrong := s.Items(context.Background(), "Tasks")
	require.Empty(t, wrong)
	require.Equal(t, []string{"/doc/ttmp/2026/02/03/BUG-1--a/tasks.md#L4", "/doc/ttmp/2026/02/03/BUG-1--a/tasks.md#L5"}, []string{items[0].To, items[1].To})
	items, wrong = s.Items(context.Background(), "To do")
	require.Empty(t, wrong)
	require.Equal(t, "TODO two. /doc/docs/page.html#L3", items[0].Title+" "+items[0].To)
}

// The tag of a milestone is a part of the document, and changes without its file.
func TestFieldOfATag(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, s, d := attached(t, files{"labs/01-boot.md": "# Boot\n", Name: `module.exports = require("marginalia").site("x")
  .collection("Labs", c => c.files("labs/*.md").milestone("lab-"))
  .field("made", "text", d => d.tag ? "yes" : "no")`})
	all, _ := s.Values(ctx, "text")
	require.Equal(t, []string{"no"}, all["labs/01-boot.md"]["made"])
	for _, args := range [][]string{{"add", "."}, {"-c", "user.name=a", "-c", "user.email=a@b.c", "commit", "-qm", "a"}, {"tag", "lab-01"}} {
		require.NoError(t, exec.Command("git", append([]string{"-C", d}, args...)...).Run()) // #nosec G204
	}
	require.Eventually(t, func() bool {
		all, _ := s.Values(ctx, "text")
		return all["labs/01-boot.md"]["made"][0] == "yes"
	}, 10*time.Second, 100*time.Millisecond)
}

func TestChoiceOfAField(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, s, _ := attached(t, with(noted, files{Name: described(bySubject + `
  .page("By subject", p => p.at("/by").param(param("subject", x => x.field("subject")))
    .list(tickets().where((t, c) => !c.params.subject || t.fields.subject.includes(c.params.subject))))`)}))
	p, err := s.Page(ctx, "/by", nil)
	require.NoError(t, err)
	require.Equal(t, []string{"", "power", "network"}, p.Params[0].Choice, "that of the most things first")
	require.JSONEq(t, `""`, string(p.Params[0].Value))
	require.Len(t, p.Blocks[0].Rows, 2)
	p, err = s.Page(ctx, "/by", url.Values{"subject": {"network"}})
	require.NoError(t, err)
	require.Len(t, p.Blocks[0].Rows, 1)
	p, err = s.Page(ctx, "/by", url.Values{"subject": {"potato"}})
	require.NoError(t, err)
	require.JSONEq(t, `""`, string(p.Params[0].Value))
}

func TestMistakesInFields(t *testing.T) {
	t.Parallel()
	for rules, want := range map[string]string{
		`.field("My field", "ticket", t => 1)`:                                      `a field needs a name of small letters, digits and "-", and not "My field"`,
		`.field("a", "ticket", t => 1).field("a", "ticket", t => 2)`:                `there is already a field "a" of ticket, at .marginalia.js:3`,
		`.field("a", "Steps", t => 1)`:                                              `field "a" is of nothing. It can be of: ticket, text`,
		`.field("a", "ticket")`:                                                     `.field() needs a function`,
		`.records("text", "*.md", d => [])`:                                         `records cannot be called "text", as what Marginalia has`,
		`.records("A", "*.md", d => []).records("A", "*.md", d => [])`:              `there are already records "A"`,
		`.records("A", [], d => [])`:                                                `records "A" need patterns for files`,
		`.records("A", "[", d => [])`:                                               `records "A": "[" is not a pattern for files`,
		`.records("A", "*.md", d => []).search("A", x => x.entry("a", "/b"))`:       `search "A" is for the records of this name`,
		`.records("Steps", "*.md", d => []).search("Step", x => x.rank(r => 1))`:    `has no kind "Step". Did you mean "Steps"?`,
		`.page("A", p => p.at("/a").list(records("Steps")))`:                        `this repository has no records "Steps". .records("Steps", …) makes them`,
		`.records("Steps", "*", d => []).page("A", p => p.list(records("Step")))`:   `this repository has no records "Step". Did you mean "Steps"?`,
		`.page("A", p => p.at("/a").param(param("x", p => p.field("x"))))`:          `this repository has no field "x"`,
		`.page("A", p => p.at("/a").param(param("x", p => p.field("x").toggle())))`: `param "x" needs one of range(…), choice(…), toggle() and field(…)`,
	} {
		_, _, err := load(t, files{Name: described(rules)})
		require.ErrorContains(t, err, want, rules)
		require.ErrorContains(t, err, ".marginalia.js:3", rules)
	}
}

func TestMistakesInValues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	_, s, _ := attached(t, with(noted, files{Name: described(`
  .field("a", "ticket", t => t.tittle)
  .field("b", "ticket", t => t.fields.b)
  .field("c", "ticket", t => t.fields.a)
  .field("good", "ticket", t => 7)
  .field("d", "text", d => d.ticket.id)
  .field("e", "text", d => d.front.DocType.length)
  .records("Loop", "docs/*.md", d => { while (true); })
  .records("Half", "**/*.md", d => d.sections.map(x => ({ title: x.title.match(/Step (.*)/)?.[1] })))
  .records("Path", "docs/*.md", d => [{ title: "a", path: "b" }])
  .records("One", "docs/*.md", d => "no list")
  .page("A", p => p.at("/a").list(tickets(), t => ({ side: t.fields.goood })).list(records("Loop")))`)}))
	all, wrong := s.Values(ctx, "ticket")
	require.Equal(t, Values{"good": {"7"}}, all["ttmp/2026/02/03/BUG-1--a/index.md"], "the others have none")
	require.Len(t, wrong, 3)
	require.Contains(t, wrong[0], "field \"a\": a ticket has no \"tittle\". Did you mean \"title\"?")
	require.Contains(t, wrong[0], "at .marginalia.js:4")
	require.Contains(t, wrong[1], `the field "b" asks for its own value`)
	require.Contains(t, wrong[2], `field "a": a ticket has no "tittle"`)

	all, wrong = s.Values(ctx, "text")
	require.Equal(t, Values{"e": {"4"}}, all["docs/plan.md"], "a text without a mistake")
	require.Len(t, wrong, 8, "one for each text")
	require.Contains(t, wrong[0], `field "d", docs/plan.md: a rule for records`)
	require.Contains(t, wrong[0], `cannot read ".ticket": it gets the document alone`)
	require.Contains(t, wrong[7], `field "e", ttmp/`)

	_, wrong = s.Items(ctx, "Loop")
	require.Len(t, wrong, 1)
	require.Contains(t, wrong[0], `records "Loop", docs/plan.md: it took longer than 500ms`)
	require.Contains(t, wrong[0], "at .marginalia.js:10")
	items, wrong := s.Items(ctx, "Half")
	require.Empty(t, items)
	require.Contains(t, wrong[0], "a record needs an object with a title")
	_, wrong = s.Items(ctx, "Path")
	require.Contains(t, wrong[0], `a record gets "path" by itself`)
	_, wrong = s.Items(ctx, "One")
	require.Contains(t, wrong[0], `records "One" need a list`)

	rows := map[string]Finding{}
	for _, r := range s.Report(ctx) {
		rows[r.Name] = r
	}
	require.Equal(t, Finding{"field good", "of ticket", 2, "1 value: 7 (2)"}, rows["field good"])
	require.Contains(t, rows["field a"].Note, `field "a": a ticket has no "tittle"`)
	require.Equal(t, 2, rows["field e"].Files, "the others have no DocType")
	require.Equal(t, 3, strings.Count(rows["field d"].Note, `field "d", `))
	require.Contains(t, rows["field d"].Note, "\nand 2 more")
	require.Contains(t, rows["records Loop"].Note, "it took longer")
	require.Equal(t, "docs/*.md", rows["records Loop"].Value)

	p, err := s.Page(ctx, "/a", nil)
	require.NoError(t, err)
	require.Contains(t, p.Blocks[0].Text, `.fields has no "goood". Did you mean "good"?`)
	require.Equal(t, "list", p.Blocks[1].Kind, "the page goes on without the records of one document")
}

// The repository's own field takes the place of that of a pack, and with its records go the fields
// that read them.
func TestFieldsOfPacks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	own := `const { site, pack } = require("marginalia");
const house = pack("house", p => p.part("all", "all", s => s
  .records("Steps", "**/*.md", d => [{ title: "theirs", n: 1 }]).field("n", "Steps", r => r.n)
  .records("Notes", "docs/*.md", d => [{ title: "a note", n: 2 }]).field("n", "Notes", r => r.n)
  .field("kind", "ticket", t => "theirs").field("kind", "text", t => "text")));
module.exports = site("x").use(house())`
	_, s, _ := attached(t, with(noted, files{Name: own + `
  .records("Steps", "docs/*.md", d => [{ title: "ours" }]).field("kind", "ticket", t => "ours")`}))
	require.ElementsMatch(t, []Field{{"kind", "ticket"}, {"kind", "text"}, {"n", "Notes"}}, s.Fields(ctx))
	items, wrong := s.Items(ctx, "Steps")
	require.Empty(t, wrong)
	require.Equal(t, "ours", items[0].Title)
	all, _ := s.Values(ctx, "ticket")
	require.Equal(t, []string{"ours"}, all["ttmp/2026/02/03/BUG-1--a/index.md"]["kind"])
	require.Equal(t, []string{`.records("Steps", …) at .marginalia.js:7`, `.field("kind", …) at .marginalia.js:7`}, s.described().Packs[0].Replaced)
}
