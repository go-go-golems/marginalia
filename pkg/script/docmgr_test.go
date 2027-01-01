package script

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/stretchr/testify/require"
)

const shaking = `---
Title: Diary
Ticket: XG-10-SHAKE
DocType: reference
LastUpdated: 2026-02-05T10:00:00
---
# Diary

## Step 1: A guide

### Prompt Context

**User prompt (verbatim):** "please"

### What I did

Wrote it.

**Commit (code):** N/A

## Step 2: The code

It is shorter now.

### Prompt Context

**Commit (code):** 1234567abc — "Shorter"

### What worked

All of it.
`

// A repository that nobody has prepared for Marginalia.
func withTickets() files {
	return files{
		"README.md": "# Sample\n\nSee XG-10 and XG-11, in UTF-8. XG-12-NONE and XG-1 are not there.\n",
		"a.go":      "package a\n",
		"ttmp/2026/02/03/XG-10-SHAKE--b/index.md":              "---\nTitle: Shake\nTicket: XG-10-SHAKE\nStatus: active\nTopics: [js, size]\nSummary: Less code.\n---\n# Shake\n",
		"ttmp/2026/02/03/XG-10-SHAKE--b/tasks.md":              "# Tasks\n\n- [x] Guide <!-- t:a -->\n- [ ] Code <!-- t:b -->\n- [ ] **Help** page\n",
		"ttmp/2026/02/03/XG-10-SHAKE--b/changelog.md":          "# Changelog\n\n## 2026-02-03\n\n- Begun\n\n## 2026-02-05\n\nThe code\n\n### Related Files\n\n- a.go\n",
		"ttmp/2026/02/03/XG-10-SHAKE--b/reference/01-diary.md": shaking,
		"ttmp/2026/02/03/XG-10-SHAKE--b/design-doc/01-guide.md": "---\nTitle: Guide\nTicket: XG-10-SHAKE\nDocType: design-doc\nSummary: How to shake.\nWhatFor: To begin.\n" +
			"RelatedFiles:\n    - Path: repo://a.go\n      Note: maps\n    - Path: ../../../other/pkg/x.go\n---\n# Guide\n\n## The problem\n\nx\n\n## Steps\n\ny\n",
		"ttmp/2026/02/03/XG-10-SHAKE--b/sources/page.md": "# A page\n\nFrom the web.\n",
		"ttmp/2026/02/04/XG-11--c/index.md":              "---\nTitle: Old\nTicket: XG-11\nStatus: complete\n---\n",
		"ttmp/2026/02/04/XG-11--c/design/odd.md":         "---\nTitle: Odd\nDocType: note\nRelatedFiles: [a.go, \"\"]\nLastUpdated:\n---\nNo heading.\n",
	}
}

func cardOf(t *testing.T, s *Script, root, kind, path string) string {
	t.Helper()
	lines := []string{}
	if b, err := os.ReadFile(filepath.Join(root, path)); err == nil { // #nosec G304
		lines = strings.Split(string(b), "\n")
	}
	blocks, err := s.Card(context.Background(), Rest{Kind: kind, Path: path, Lines: lines})
	require.NoError(t, err)
	return written(blocks, "")
}

func TestDocmgr(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	c, s, root := attached(t, withTickets())
	require.Empty(t, c.From, "there are no settings")
	require.Equal(t, "Wed 4 February 2026 /tickets/2026-02-04 1\n  - XG-11--c\nTue 3 February 2026 /tickets/2026-02-03 1\n  - XG-10-SHAKE--b\n",
		drawn(s.Folders(ctx)["/tickets"], ""))
	require.Equal(t, "Shake", s.Folders(ctx)["/tickets"].Folders[1].About)

	to := map[string]string{}
	for w, l := range s.Links(ctx, "README.md", s.repo.Read("README.md", "")).To {
		to[w] = l.To
	}
	require.Equal(t, map[string]string{"XG-10": "/ticket/XG-10-SHAKE", "XG-11": "/ticket/XG-11"}, to)

	names := map[string]string{}
	for p, l := range s.Labels(ctx).Names {
		names[strings.TrimPrefix(p, "ttmp/2026/02/")] = strings.TrimSpace(l.Label + " " + l.Side)
	}
	require.Equal(t, map[string]string{
		"03/XG-10-SHAKE--b/index.md": "index", "03/XG-10-SHAKE--b/tasks.md": "tasks", "03/XG-10-SHAKE--b/changelog.md": "changelog",
		"03/XG-10-SHAKE--b/reference/01-diary.md": "Diary 02-05", "03/XG-10-SHAKE--b/design-doc/01-guide.md": "Guide",
		"03/XG-10-SHAKE--b/sources/page.md": "A page", "04/XG-11--c/index.md": "index", "04/XG-11--c/design/odd.md": "Odd",
	}, names)

	now, err := s.Page(ctx, "/now", nil)
	require.NoError(t, err)
	require.Equal(t, `# Open tasks
  1 active ticket with open tasks.
  - Shake | XG-10-SHAKE · 2 open, 1 done |  | /ticket/XG-10-SHAKE
# Nothing left to do
  0 active tickets where all tasks are done.
`, written(now.Blocks, ""))

	// what can be searched for inside of the texts
	found := func(name string) []string {
		out := []string{}
		all, wrong := s.Items(ctx, name)
		require.Empty(t, wrong)
		for _, x := range all {
			_, at, _ := strings.Cut(x.To, "#")
			out = append(out, strings.Join([]string{x.Title, x.Side, x.About, at, strings.Join(x.Fields["task"], "")}, " | "))
		}
		return out
	}
	require.Equal(t, []string{"Step 1: A guide | XG-10-SHAKE | Wrote it. | L9 | ", "Step 2: The code | XG-10-SHAKE | It is shorter now. | L21 | "}, found("Steps"))
	require.Equal(t, []string{"Guide | XG-10-SHAKE |  | L3 | done", "Code | XG-10-SHAKE |  | L4 | open", "**Help** page | XG-10-SHAKE |  | L5 | open"}, found("Tasks"))
	types, wrong := s.Values(ctx, "text")
	require.Empty(t, wrong)
	require.Equal(t, Values{"type": {"design-doc"}}, types["ttmp/2026/02/03/XG-10-SHAKE--b/design-doc/01-guide.md"])

	at := "ttmp/2026/02/03/XG-10-SHAKE--b/"
	ticket := "**Shake**\nLess code.\nTicket: [XG-10-SHAKE](/ticket/XG-10-SHAKE)\nStatus: active\nTasks: 1 of 3 done\nTopics: js, size\nBegun: 2026-02-03\n"
	for _, x := range []struct{ kind, path, want string }{
		{"ticket", at + "index.md", ticket},
		{"text", at + "index.md", ticket},
		{"text", at + "tasks.md", "**Tasks: Shake**\nTicket: [XG-10-SHAKE](/ticket/XG-10-SHAKE)\nTasks: 1 of 3 done\n- Code\n- **Help** page\n"},
		{"text", at + "changelog.md", "**Changes: Shake**\nTicket: [XG-10-SHAKE](/ticket/XG-10-SHAKE)\nEntries: 2\n**2026-02-05**\nThe code\n"},
		{"text", at + "reference/01-diary.md", "**Diary: Shake**\nTicket: [XG-10-SHAKE](/ticket/XG-10-SHAKE)\nSteps: 2\nChanged: 2026-02-05\n**Step 2: The code**\nIt is shorter now.\nCommit `1234567abc`\n"},
		{"text", at + "design-doc/01-guide.md", "**Guide**\nHow to shake.\nTicket: [XG-10-SHAKE](/ticket/XG-10-SHAKE)\nKind: design-doc\nWords: 9\nWhat for: To begin.\nFiles: `a.go`, `pkg/x.go`\n- The problem\n- Steps\n"},
		{"text", at + "sources/page.md", ""},
		{"text", "README.md", ""},
		{"text", "ttmp/2026/02/04/XG-11--c/design/odd.md", "**Odd**\nNo heading.\nTicket: [XG-11](/ticket/XG-11)\nKind: note\nWords: 2\nFiles: `a.go`\n"},
	} {
		got := slices.DeleteFunc(strings.SplitAfter(cardOf(t, s, root, x.kind, x.path), "\n"), func(l string) bool { return l == "\n" })
		require.Equal(t, x.want, strings.Join(got, ""), x.path)
	}

	v := s.View(ctx, at+"reference/01-diary.md", s.repo.Lines(at+"reference/01-diary.md", ""))
	require.Empty(t, v.Problems)
	require.Contains(t, written(v.Head, ""), "2 steps, the newest first. Last changed on 2026-02-05.")
	require.True(t, v.Sections[9].Fold, "the first step")
	require.False(t, v.Sections[21].Fold, "the last one")
	require.Equal(t, "Commit `1234567abc`", v.Sections[21].About)
}

func TestManyTicketsHaveMonths(t *testing.T) {
	t.Parallel()
	all := files{"a.go": "package a"}
	for i := range 31 {
		n := string(rune('0'+i/10)) + string(rune('0'+i%10))
		all["ttmp/2026/0"+string(rune('1'+i%2))+"/"+n[:1]+"1/A-"+n+"--x/index.md"] = aTicket("A-"+n, "active", "")
	}
	_, s, _ := attached(t, all)
	f := s.Folders(context.Background())["/tickets"]
	require.Len(t, f.Folders, 2)
	require.Equal(t, "February 2026 /tickets/2026-02", f.Folders[0].Title+" "+f.Folders[0].To)
	require.Equal(t, "Sat 21 February 2026 /tickets/2026-02/2026-02-21", f.Folders[0].Folders.Folders[0].Title+" "+f.Folders[0].Folders.Folders[0].To)
}

// Without a script, the pack counts only if there are tickets, and only as long as the
// settings do not say otherwise.
func TestPackWithoutAScript(t *testing.T) {
	t.Parallel()
	index := "ttmp/2026/02/03/XG-10--b/index.md"
	for name, x := range map[string]struct {
		all  files
		want bool
	}{
		"tickets":             {files{index: aTicket("XG-10", "active", "")}, true},
		"tickets, settings":   {files{index: aTicket("XG-10", "active", ""), config.Name: "title: x"}, true},
		"tickets, none":       {files{index: aTicket("XG-10", "active", ""), config.Name: "packs: []"}, false},
		"no ticket":           {files{index: "# Something else"}, false},
		"no ticket, but said": {files{config.Name: "packs: [docmgr]"}, true},
		"nothing":             {files{}, false},
	} {
		_, s, err := load(t, x.all)
		require.NoError(t, err, name)
		require.Equal(t, x.want, s != nil, name)
	}
	_, _, err := load(t, files{config.Name: "packs: [docmr]"})
	require.EqualError(t, err, `.marginalia.yaml: there is no pack "docmr". There is: docmgr`)

	_, s, _ := attached(t, files{index: aTicket("XG-10", "active", "")})
	require.Equal(t, Finding{"pack docmgr", "tickets, links, cards, diary, files, now, records", 0,
		"because there are tickets and no script. Without it: packs: [] in .marginalia.yaml"}, s.Report(context.Background())[0])
	_, s, _ = attached(t, files{index: aTicket("XG-10", "active", ""), Name: `import { site } from "marginalia";
import docmgr from "marginalia/docmgr";
export default site("x").use(docmgr.tickets, docmgr.now)
  .tickets(t => t.order("name"));`})
	require.Equal(t, Finding{"pack docmgr", "tickets, now", 0, ".tickets(…) at .marginalia.js:4 takes the place of its own"}, s.Report(context.Background())[0])
}

// A repository may have an address already that a page of the pack would like to have.
func TestPackBesideTheSettings(t *testing.T) {
	t.Parallel()
	ticket := aTicket("XG-10", "active", "")
	for name, settings := range map[string]string{
		"a collection":           "collections:\n  - {name: Now, files: 'docs/*.md'}\n",
		"a milestone":            "collections:\n  - {name: Labs, files: 'docs/*.md', milestone: now-}\n",
		"the pack was asked for": "packs: [docmgr]\ncollections:\n  - {name: Now, files: 'docs/*.md'}\n",
	} {
		_, s, err := load(t, files{"ttmp/2026/02/03/XG-10--b/index.md": ticket, "docs/a.md": "# A", config.Name: settings})
		require.NoError(t, err, name)
		require.Empty(t, s.described().Pages, name)
		require.NotEmpty(t, s.described().Cards, name)
		require.Equal(t, []string{"the address /now in the settings"}, s.described().Packs[0].Replaced, name)
	}
}

func TestLoadingAPack(t *testing.T) {
	t.Parallel()
	_, _, err := load(t, files{Name: `module.exports = require("marginalia").site("x").use(require("marginalia/docmgr")());`})
	require.NoError(t, err, "with require, too")
	for script, want := range map[string]string{
		`require("marginalia/docmgr").card`:             "the pack \"docmgr\" has no \"card\". Did you mean \"cards\"?",
		`require("marginalia/docmgr/cards.js")`:         `there is no module "marginalia/docmgr/cards.js" here: a script can load "marginalia", "marginalia/docmgr" and`,
		`require("marginalia/other")`:                   `there is no module "marginalia/other"`,
		`require("../marginalia/docmgr/index.js")`:      "path escapes",
		`require("/marginalia/docmgr/lib/texts.js")`:    "there is no module",
		`require("./../../marginalia/docmgr/index.js")`: "path escapes",
	} {
		_, _, err := load(t, files{Name: script})
		require.ErrorContains(t, err, want, script)
	}
}

// A mistake in a file of a pack names this file, and the others count all the same.
func TestMistakeInAPack(t *testing.T) {
	t.Parallel()
	_, s, root := attached(t, withTickets())
	_ = s.rules.runtime.VM.Set("Set", nil) // what the files in the card of a guide need
	said := cardOf(t, s, root, "text", "ttmp/2026/02/03/XG-10-SHAKE--b/design-doc/01-guide.md")
	require.Contains(t, said, "\n  at marginalia/docmgr/lib/texts.js:")
	require.Contains(t, said, "- The problem")
}

func TestCopiedPack(t *testing.T) {
	t.Parallel()
	ctx, root := context.Background(), top(t, withTickets())
	require.NoError(t, exec.Command("git", "-C", root, "init", "-q").Run()) // #nosec G204
	_, s, err := Load(ctx, root)
	require.NoError(t, err)
	defer s.Close()
	own := s.described()

	out, err := CopyPack(root, "docmgr", "")
	require.NoError(t, err)
	require.Equal(t, "./docmgr/index.js", out.Import)
	require.Equal(t, ".marginalia.d/docmgr.js", out.Begun)
	require.Contains(t, out.Files, ".marginalia.d/docmgr/lib/days.js")
	_, s2, err := Load(ctx, root)
	require.NoError(t, err)
	defer s2.Close()
	copied := s2.described()
	require.Equal(t, own.Packs, copied.Packs)
	require.Equal(t, len(own.Cards), len(copied.Cards))
	require.Equal(t, own.Settings, copied.Settings)
	require.False(t, s2.rules.unasked)

	for _, x := range []struct {
		all            files
		name, to, want string
	}{
		{files{}, "docmr", "", `there is no pack "docmr". There is: docmgr`},
		{files{config.Name: ""}, "docmgr", "", "the settings are in .marginalia.yaml"},
		{files{Name: ""}, "docmgr", "", "Name another folder, such as --to tools/docmgr"},
		{files{}, "docmgr", "../x", `"../x" is no folder of its own in the repository`},
		{files{"x/a": ""}, "docmgr", "x", "x is there already, and would be overwritten"},
		{files{}, "docmgr", ".marginalia.d/", "is no folder of its own"},
	} {
		_, err := CopyPack(top(t, x.all), x.name, x.to)
		require.ErrorContains(t, err, x.want)
	}
	for to, x := range map[string]struct {
		all  files
		want string
	}{
		"tools/docmgr": {files{Name: ""}, "./tools/docmgr/index.js"},
		"lib/d":        {files{".marginalia.d/1.js": "export default s => s;"}, "../lib/d/index.js"},
	} {
		out, err := CopyPack(top(t, x.all), "docmgr", to)
		require.NoError(t, err)
		require.Equal(t, x.want, out.Import)
		require.Empty(t, out.Begun)
	}
}
