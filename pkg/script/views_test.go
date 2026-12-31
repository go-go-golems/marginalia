package script

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const diaryPath = "ttmp/2025/11/02/XG-9--a/reference/01-diary.md"

var aDiary = `---
Title: Diary
LastUpdated: 2026-01-03T10:00:00
---
# Diary

## Goal
one two

## Step 1: First
**Commit (code):** abc

### Prompt Context
p1

### Technical details
t1

## Step 2: Second
x

### Prompt Context
p2

## Links
last
`

// shown writes a view: its head, the order of the sections, and what happens to them.
func shown(t *testing.T, s *Script, f, text string) string {
	t.Helper()
	v := s.View(context.Background(), f, strings.Split(text, "\n"))
	if v == nil {
		return "none"
	}
	lines := []string{v.Name}
	for _, x := range []any{v.Head, v.Order, v.Sections} {
		b, err := json.Marshal(x)
		require.NoError(t, err)
		lines = append(lines, string(b))
	}
	return strings.Join(append(lines, v.Problems...), "\n")
}

func TestViews(t *testing.T) {
	t.Parallel()
	view := func(s string) string { return `.view("Diary", v => v.files("ttmp/**/*diary*.md")` + s + `);` }
	for name, x := range map[string]struct{ script, is string }{
		"example 15 of the guide": {view(`.head(h => h.own().facts({
        Steps: d => d.sections.filter(s => /^Step/.test(s.title)).length,
        Words: d => d.sections.filter(s => s.level === 2).reduce((n, s) => n + s.words, 0),
        Changed: d => d.front.LastUpdated?.slice(0, 10) }))
    .section(/^Step \d+/, s => s.order("newest")
      .about(x => /\*\*Commit \(code\):\*\* *(.+)/.exec(x.text)?.[1] ?? "no commit")
      .fold((x, all) => x !== all.at(-1)))
    .section(/^(Prompt Context|Technical details)$/, s => s.fold())`), `Diary
[{"kind":"own"},{"kind":"facts","facts":[["Steps","2"],["Words","19"],["Changed","2026-01-03"]]}]
[5,7,19,22,10,13,16,25]
{"10":{"fold":true,"about":"abc"},"13":{"fold":true},"16":{"fold":true},"19":{"about":"no commit"},"22":{"fold":true}}`},
		"an order by a function": {view(`.section(/^(Goal|Links)$/, s => s.order((a, b) => b.title < a.title ? -1 : 1))`),
			"Diary\nnull\n[5,25,10,13,16,19,22,7]\n{\"25\":{},\"7\":{}}"},
		"hidden, by its whole title": {view(`.section("Prompt Context", s => s.hide(x => x.text.includes("p2")))`),
			"Diary\nnull\nnull\n{\"13\":{},\"22\":{\"hide\":true}}"},
		"what a document knows": {view(`.head(h => h.text(d => [d.title, d.name, d.ticket.id, d.collection].join()))`),
			"Diary\n[{\"kind\":\"text\",\"text\":\"Diary,01-diary.md,XG-9,\"}]\nnull\n{}"},
		"the first view that fits": {`.view("A", v => v.files("docs/*.md")).view("B", v => v.files("ttmp/**")).view("C", v => v.files("**"));`,
			"B\nnull\nnull\n{}"},
		"no view": {`.view("A", v => v.files("docs/*.md"));`, "none"},
		"a mistake in one rule": {view(`.section("Goal", s => s.about(x => x.txt)).section("Links", s => s.fold())`), `Diary
null
null
{"25":{"fold":true},"7":{}}
view "Diary": a section has no "txt". Did you mean "text"?
  It has: title, level, line, words, text
  at .marginalia.js:3`},
		"a rule that does not end": {view(`.section("Goal", s => s.fold(() => { for (;;); }))`),
			"Diary\nnull\nnull\nnull\nview \"Diary\": it took longer than 500ms\n  at .marginalia.js:3"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, s, _ := attached(t, with(tickets, files{diaryPath: aDiary, Name: linkScript + x.script}))
			require.Equal(t, x.is, shown(t, s, diaryPath, aDiary))
		})
	}
}

func TestMistakesInViews(t *testing.T) {
	t.Parallel()
	for script, says := range map[string]string{
		`.view("a", v => v);`:                                        "view \"a\" has no files(…)\n  at .marginalia.js:3",
		`.view("a", v => v.files("[x"));`:                            `view "a": "[x" is not a pattern for files`,
		`.view("a", v => v.files("x").section(5));`:                  ".section() needs a pattern, such as /^Step \\d+/, or a text",
		`.view("a", v => v.files("x").section("x", s => s.shut()));`: `has no "shut"`,
		`.view("a", v => v.files("x")).card("b", c => c.own());`:     `card "b" is for nothing. It can be for: symbol, word, file, text, ticket, commit, a`,
		`.link("a", l => l.match("x").to("/").within("[x"));`:        `link "a": "[x" is not a pattern for files`,
	} {
		_, _, err := load(t, files{Name: linkScript + script})
		require.ErrorContains(t, err, says, script)
	}
}

func TestCardForAView(t *testing.T) {
	t.Parallel()
	_, s, _ := attached(t, with(tickets, files{diaryPath: aDiary, "docs/a.md": "# A\n", Name: linkScript +
		`.view("Diary", v => v.files("**/*diary.md")).card("text", c => c.text("a text")).card("Diary", c => c.text(d => "the diary of " + d.ticket.id));`}))
	for f, is := range map[string]string{diaryPath: "the diary of XG-9", "docs/a.md": "a text"} {
		b, err := s.Card(context.Background(), Rest{Kind: "text", Path: f})
		require.NoError(t, err)
		require.Equal(t, is, b[0].Text)
	}
}
