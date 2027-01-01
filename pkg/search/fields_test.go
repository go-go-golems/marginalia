package search

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTake(t *testing.T) {
	t.Parallel()
	isField := func(name string) bool { return name == "subject" || name == "status" }
	w := func(all ...string) []string { return append([]string{}, all...) }
	for typed, want := range map[string]typed{
		"":                            {words: w(), open: -1},
		"  Deep  idle ":               {words: w("deep", "idle"), open: -1, before: "  Deep  idle "},
		"Deep idl":                    {words: w("deep", "idl"), ends: "idl", open: -1, before: "Deep "},
		`the "Deep  Package" c8`:      {words: w("the", "deep package", "c8"), ends: "c8", open: -1, before: `the "Deep  Package" `},
		`"deep pack`:                  {words: w("deep pack"), open: -1, before: `"deep pack`}, // while one types
		`""`:                          {words: w(), open: -1, before: `""`},
		"std::sort http://a foo:bar ": {words: w("std::sort", "http://a", "foo:bar"), open: -1, before: "std::sort http://a foo:bar "},
		"Status:Act":                  {words: w(), wants: []want{{"status", "act"}}, open: 0},
		"status:act ":                 {words: w(), wants: []want{{"status", "act"}}, open: -1, before: "status:act "},
		"a status: b subject:":        {words: w("a", "b"), wants: []want{{"status", ""}, {"subject", ""}}, open: 1, before: "a status: b "},
		`x subject:"Deep  Idle" y`:    {words: w("x", "y"), wants: []want{{"subject", "deep idle"}}, ends: "y", open: -1, before: `x subject:"Deep  Idle" `},
		`subject:"deep id`:            {words: w(), wants: []want{{"subject", "deep id"}}, open: 0},
		`subject:"deep idle"`:         {words: w(), wants: []want{{"subject", "deep idle"}}, open: -1, before: `subject:"deep idle"`},
		`subject:""`:                  {words: w(), wants: []want{{"subject", ""}}, open: -1, before: `subject:""`},
		`a"b c"d`:                     {words: w("a", "b c", "d"), ends: "d", open: -1, before: `a"b c"`},
		`subject:po"wer x"`:           {words: w("wer x"), wants: []want{{"subject", "po"}}, open: -1, before: `subject:po"wer x"`},
	} {
		require.Equal(t, want, take(typed, isField), "%q", typed)
	}
}

const knows = `
const SUBJECTS = { power: /sleep|power/i, "deep idle": /sleep/i, noise: /fan/i };
const of = t => Object.keys(SUBJECTS).filter(k => SUBJECTS[k].test(t));
export default s => s
  .field("subject", "ticket", t => of(t.title))
  .field("subject", "text", d => d.path.startsWith("journal/") && of(d.title))
  .field("done", "ticket", t => t.open ? "no" : "yes")
  .field("task", "Tasks", r => r.mark.trim() ? "done" : "open")
  .records("Tasks", "ttmp/**/tasks.md", d => [...d.text.matchAll(/- \[(.)\] (.*)/g)].map(m => ({ title: m[2], mark: m[1] })))
  .search("Tasks", f => f.where(r => r.title !== "Draw"));`

func TestFieldsInTheSearch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := with(t, knows)
	// what is there by rules of the script, and by ours
	require.Equal(t, []string{"ticket: Power of the display"}, titles(t, s, "subject:power status:active display", "ticket"))
	require.Equal(t, []string{"ticket: The fan and its power", "ticket: Power of the display", "ticket: Why the laptop does not sleep"}, titles(t, s, "subject:power", "ticket"), "the newest first")
	require.Equal(t, []string{"ticket: Why the laptop does not sleep"}, titles(t, s, `subject:"deep idle"`, "ticket"))
	require.Equal(t, []string{"ticket: Why the laptop does not sleep"}, titles(t, s, "subject:idl", "ticket"), "a word of the value begins like it")
	require.Empty(t, titles(t, s, "subject:eep", "ticket"))
	require.Empty(t, titles(t, s, "subject:potato", ""))
	require.Equal(t, []string{"ticket: The fan and its power"}, titles(t, s, "subject:power subject:noise", "ticket"), "both")
	require.Equal(t, []string{"ticket: Power of the display"}, titles(t, s, "done:no", "ticket"))
	require.Len(t, titles(t, s, "subject:", "ticket"), 3, "without a value it says that there is one")

	// what belongs to a ticket has its values, and a text its own
	require.Equal(t, []string{"text: tasks.md"}, titles(t, s, "subject:noise ticket:P-3", "text"))
	require.ElementsMatch(t, []string{"text: The fan is loud", "text: tasks.md"}, titles(t, s, "subject:noise", "text"))
	require.Equal(t, []string{"file: x.txt"}, titles(t, s, "subject:noise", "file"))
	require.Equal(t, []string{"text: Build", "text: Scheduler"}, titles(t, s, "collection:docs", "text"))

	// things without fields are not there when there is a condition
	kindsOf := func(typed string) []string {
		out := []string{}
		for _, k := range s.Find(ctx, Question{Typed: typed}).Kinds {
			out = append(out, fmt.Sprint(k.Name, " ", k.N))
		}
		return out
	}
	require.Equal(t, []string{"ticket 2", "commit 1"}, kindsOf("power"))
	require.Equal(t, []string{"ticket 2"}, kindsOf("power status:active"))
	require.Equal(t, []string{"ticket 1", "text 1", "Tasks 1", "file 1"}, kindsOf("ticket:P-3"))
	require.Equal(t, []string{"text 1"}, kindsOf("collection:docs scheduler")[:1])

	// inside of texts
	require.Equal(t, []string{"passage: Scheduler"}, titles(t, s, "queue collection:docs", "passage"))
	require.Empty(t, titles(t, s, "queue collection:journal", "passage"))

	// records
	a := s.Find(ctx, Question{Typed: "measure", Kind: "Tasks"})
	require.Len(t, a.Hits, 3)
	a = s.Find(ctx, Question{Typed: "measure task:open", Kind: "Tasks"})
	require.Equal(t, []Hit{{Kind: "Tasks", To: "/doc/ttmp/2026/02/04/P-2--b/tasks.md", Title: "Measure", Side: "P-2"}}, a.Hits)
	require.Equal(t, []string{"Tasks: Measure"}, titles(t, s, "subject:noise", "Tasks"), "a record has the values of its ticket")
	require.Empty(t, titles(t, s, "draw", "Tasks"), "a rule leaves it out")
	require.Contains(t, s.Kinds(ctx), "Tasks")
}

// What one kind leaves out, another can still have: the values of the fields are known all the same.
func TestFieldsOfWhatARuleLeavesOut(t *testing.T) {
	t.Parallel()
	s := with(t, `export default s => s
  .field("sort", "text", d => d.path.startsWith("docs/") ? "plan" : "other")
  .field("subject", "ticket", t => /fan/.test(t.title) ? "noise" : null)
  .search("passage", f => f.where(() => false))
  .search("ticket", f => f.where(() => false));`)
	require.Equal(t, []string{"text: Build", "text: Scheduler"}, titles(t, s, "sort:plan", "text"))
	require.Empty(t, titles(t, s, "queue sort:plan", "passage"))
	require.Equal(t, []string{"text: tasks.md"}, titles(t, s, "subject:noise", "text"))
	require.Empty(t, titles(t, s, "subject:noise", "ticket"))
}

func TestHelpWithFields(t *testing.T) {
	t.Parallel()
	s := with(t, knows)
	lines := func(typed string) []string {
		t.Helper()
		out := []string{}
		for i, h := range s.Find(context.Background(), Question{Typed: typed, Help: true}).Hits {
			if h.Kind == help {
				require.Empty(t, h.To)
				out = append(out, fmt.Sprintf("%d %s | %s | %s", i, h.Title, h.Side, h.Fill))
			}
		}
		return out
	}
	// names, with what is there: all of them, or what fits the other conditions
	require.Equal(t, []string{"0 subject: | power 3, noise 2, deep idle 1 | subject:"}, lines("subj"))
	require.Equal(t, []string{"0 subject: | noise 1, power 1 | The ticket:P-3 subject:"}, lines("The ticket:P-3 subj"))
	require.Equal(t, []string{"1 ticket: | P-1 1, P-2 1, P-3 1 | ticket:"}, lines("ticket"), "after the page")
	require.Empty(t, lines("s"), "one letter is not enough")
	require.Empty(t, lines("ubject"))
	require.Empty(t, lines("subj "), "the word has ended")
	require.Equal(t, []string{"0 task: | done 2, open 1 | task:"}, lines("task"), "before the texts called tasks.md")

	// values, those of the most things first
	require.Equal(t, []string{"0 power | 3 tickets and texts | subject:power ", "1 noise | 2 tickets and texts | subject:noise ", `2 deep idle | 1 ticket or text | subject:"deep idle" `}, lines("subject:"))
	require.Equal(t, []string{"0 power | 3 tickets and texts | fan subject:power "}, lines("fan subject:po"))
	require.Equal(t, []string{`0 deep idle | 1 ticket or text | subject:"deep idle" `}, lines(`subject:"deep id`))
	require.Equal(t, []string{"0 done | 2 Tasks | task:done ", "1 open | 1 Tasks | task:open "}, lines("task:"))
	require.Equal(t, []string{"0 active | 3 tickets | status:active "}, lines("status:"))
	require.Empty(t, lines("status:active"), "it is typed to its end")
	require.Empty(t, lines("status:active "))
	require.Empty(t, lines("status:potato"))
}

func TestHelpIsOnlyForTheWindow(t *testing.T) {
	t.Parallel()
	s := with(t, knows)
	require.Equal(t, []string{"symbol: SUBJECTS"}, titles(t, s, "subj", ""))
	line, err := json.Marshal(Hit{Kind: help, Title: "a:", Fill: "a:"})
	require.NoError(t, err)
	require.JSONEq(t, `{"kind": "field", "title": "a:", "fill": "a:"}`, string(line))
}
