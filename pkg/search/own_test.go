package search

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/go-go-golems/marginalia/pkg/script"
	"github.com/stretchr/testify/require"
)

func aTicket(id, title, task string) string {
	return "---\nTitle: " + title + "\nTicket: " + id + "\nStatus: active\n---\n\n## Tasks\n\n- [" + task + "] One\n"
}

var repository = map[string]string{
	"ttmp/2026/02/03/P-1--a/index.md":      aTicket("P-1", "Why the laptop does not sleep", "x"),
	"ttmp/2026/02/03/P-1--a/tasks.md":      "- [x] Measure\n",
	"ttmp/2026/02/04/P-2--b/index.md":      aTicket("P-2", "Power of the display", " "),
	"ttmp/2026/02/04/P-2--b/tasks.md":      "- [ ] Measure\n- [ ] Draw\n",
	"ttmp/2026/02/05/P-3--c/index.md":      aTicket("P-3", "The fan and its power", " "),
	"ttmp/2026/02/05/P-3--c/tasks.md":      "- [x] Measure\n",
	"docs/build.md":                        "# Build\n\nThe kernel is built.\n",
	"docs/scheduler.md":                    "# Scheduler\n\nIt has one queue.\n",
	"kernel/sched.py":                      "def next_task():\n    pass\n",
	"vendor/sched.py":                      "def other_task():\n    pass\n",
	"journal/0315-2026-01-02-fan.md":       "# The fan is loud\n",
	"journal/0316-2026-01-03-quiet.md":     "# Quiet again\n",
	"ttmp/2026/02/05/P-3--c/sources/x.txt": "x\n",
}

// with makes a repository that has the sample and a script, which begins with the site s.
func with(t *testing.T, rules string) *Search {
	t.Helper()
	d := filepath.Join(t.TempDir(), "sample")
	write := func(p, text string) {
		full := filepath.Join(d, p)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
		require.NoError(t, os.WriteFile(full, []byte(text), 0o600))
	}
	for p, text := range repository {
		write(p, text)
	}
	write(".marginalia.d/search.js", rules)
	write(".marginalia.d/texts.js", `export default s => s.collection("Docs", c => c.files("docs/*.md")).collection("Journal", c => c.files("journal/*.md"));`)
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=a", "-c", "user.email=a@b.c", "commit", "-qm", "Measure the power"}} {
		require.NoError(t, exec.Command("git", append([]string{"-C", d}, args...)...).Run()) // #nosec G204
	}
	c, own, err := script.Load(context.Background(), d)
	require.NoError(t, err)
	t.Cleanup(own.Close)
	r, err := repo.New(c)
	require.NoError(t, err)
	n, p := names.New(c, r), project.New(c, r)
	t.Cleanup(n.Close)
	own.Attach(r, p, n)
	s := New(c, r, p, n, own)
	s.Complete()
	t.Cleanup(s.Close)
	return s
}

// The index of the texts is in the folder for caches.
func TestMain(m *testing.M) {
	d, err := os.MkdirTemp("", "marginalia")
	if err != nil {
		panic(err)
	}
	_ = os.Setenv("XDG_CACHE_HOME", d)
	code := m.Run()
	_ = os.RemoveAll(d)
	os.Exit(code)
}

// titles finds something, and writes each hit as "kind: title".
func titles(t *testing.T, s *Search, typed, kind string) []string {
	t.Helper()
	a, out := s.Find(context.Background(), Question{Typed: typed, Kind: kind}), []string{}
	require.Empty(t, a.Problems)
	for _, h := range a.Hits {
		out = append(out, h.Kind+": "+h.Title)
	}
	return out
}

func TestOwnEntries(t *testing.T) {
	t.Parallel()
	s := with(t, `export default s => s
  .search("Shortcuts", f => f
    .entry("How to build the kernel", "/doc/docs/build.md")
    .entry("Run all tests", { copy: "make test", words: "check verify" })
    .entry("Read the scheduler", { to: "/doc/docs/scheduler.md", beside: "/src/kernel/sched.py", side: "two views" })
    .start())
  .search("Hidden", f => f.entry("How to hide", "https://example.com/"));`)
	a := s.Find(context.Background(), Question{Typed: "how to"})
	require.Equal(t, []Kind{{"Shortcuts", "Shortcuts", 1}, {"Hidden", "Hidden", 1}}, a.Kinds)
	require.Equal(t, []Hit{{Kind: "Hidden", To: "https://example.com/", Title: "How to hide"},
		{Kind: "Shortcuts", To: "/doc/docs/build.md", Title: "How to build the kernel"}}, a.Hits)
	require.Equal(t, []Hit{{Kind: "Shortcuts", Title: "Run all tests", Copy: "make test"}},
		s.Find(context.Background(), Question{Typed: "verify"}).Hits, "by other words")
	require.Equal(t, []string{"Shortcuts: Run all tests"}, titles(t, s, "make", ""), "by what it copies")
	require.Equal(t, Hit{Kind: "Shortcuts", To: "/doc/docs/scheduler.md", Title: "Read the scheduler", Beside: "/src/kernel/sched.py", Side: "two views"},
		s.Find(context.Background(), Question{Typed: "read", Kind: "Shortcuts"}).Hits[0])

	before := titles(t, s, "", "")
	require.Equal(t, []string{"Shortcuts: How to build the kernel", "Shortcuts: Run all tests", "Shortcuts: Read the scheduler", "page: Start"}, before[:4],
		"in their own order, and before the pages")
	require.NotContains(t, strings.Join(before, "\n"), "Hidden")
}

func TestRanks(t *testing.T) {
	t.Parallel()
	plain := with(t, `export default s => {};`)
	none, err := json.Marshal(plain.Find(context.Background(), Question{Typed: "zebra"}))
	require.NoError(t, err)
	require.JSONEq(t, `{"kinds": [], "hits": [], "words": ["zebra"], "problems": []}`, string(none), "the page needs lists, and no null")
	require.Equal(t, []string{"ticket: Power of the display", "ticket: The fan and its power"}, titles(t, plain, "power", "ticket"))
	require.Equal(t, []string{"file: sched.py", "file: sched.py"}, titles(t, plain, "sched", "file"))

	s := with(t, `export default s => s
  .search("ticket", f => f.rank(t => (t.done ? 1.5 : 1)))
  .search("text", f => f.where(t => t.collection !== "Docs").rank(t => t.ticket ? 0.1 : 1))
  .search("passage", f => f.where(t => t.path !== "docs/build.md"))
  .search("page", f => f.where(p => p.title !== "My notes"))
  .search("commit", f => f.where(c => !c.subject.startsWith("Measure")))
  .search("symbol", f => f.where(x => !x.path.startsWith("vendor/")))
  .search("file", f => f.where(x => !x.path.startsWith("vendor/")));`)
	require.Equal(t, []string{"ticket: The fan and its power", "ticket: Power of the display"}, titles(t, s, "power", "ticket"), "0.6 × 1.5 and 0.8")
	require.Empty(t, titles(t, s, "my notes", ""))
	require.Empty(t, titles(t, s, "built", ""), "no place in this text")
	require.Equal(t, []string{"passage: Scheduler"}, titles(t, s, "queue", ""))
	require.Empty(t, titles(t, s, "scheduler", "text"))
	require.Empty(t, titles(t, s, "measure", "commit"))

	a := s.Find(context.Background(), Question{Typed: "sched", Kind: "file"})
	require.Len(t, a.Hits, 1)
	require.Equal(t, "/src/kernel/sched.py", a.Hits[0].To)
	require.Contains(t, a.Kinds, Kind{"file", "Files", 1}, "what is left out does not count")
	require.Equal(t, []string{"symbol: next_task"}, titles(t, s, "task", "symbol"))
}

func TestEntriesAndAnswers(t *testing.T) {
	t.Parallel()
	s := with(t, `import { texts, tickets } from "marginalia";
export default s => s
  .search("Open tasks", f => f
    .entries(tickets().where(t => t.open).newest(), t => ({
      title: `+"`${t.open} tasks: ${t.title}`"+`,
      side: t.id,
    }))
    .where(t => t.id !== "P-3"))
  .search("Journal", f => f
    .answer((typed, c) => /^\d+$/.test(typed) &&
      c.get(texts("Journal")).find(x => x.path.includes(`+"`0${typed}-`"+`))))
  .search("Sum", f => f.answer(typed => {
    const m = /^(\d+) *\+ *(\d+)$/.exec(typed);
    return m && [{ title: String(+m[1] + +m[2]), copy: +m[1] + +m[2] }, { title: "Nothing else", to: "/tickets" }];
  }));`)
	all := s.Find(context.Background(), Question{Typed: "tasks", Kind: "Open tasks"}).Hits
	require.Equal(t, []Hit{{Kind: "Open tasks", To: "/ticket/P-2", Title: "2 tasks: Power of the display", Side: "P-2"}}, all)
	require.Equal(t, "Journal: The fan is loud", titles(t, s, "315", "")[0], "an answer comes first")
	require.Equal(t, "/doc/journal/0315-2026-01-02-fan.md", s.Find(context.Background(), Question{Typed: " 315 "}).Hits[0].To)
	require.Empty(t, titles(t, s, "fan", "Journal"))
	require.Equal(t, []string{"Sum: 42", "Sum: Nothing else"}, titles(t, s, "40 + 2", ""))
	require.Equal(t, []string{"page", "ticket", "text", "symbol", "file", "commit", "passage", "Open tasks", "Journal", "Sum"}, s.Kinds(context.Background()))
}

func TestMistakesWhileSearching(t *testing.T) {
	t.Parallel()
	at := "\n  at .marginalia.d/search.js:"
	for rule, want := range map[string]string{
		`"ticket", f => f.rank(t => t.opn)`:                          "search \"ticket\": a ticket has no \"opn\". Did you mean \"open\"?",
		`"ticket", f => f.rank(t => t.title)`:                        "search \"ticket\": .rank() has to give a number, such as 1.5, and not ",
		`"file", f => f.where(t => t.pth)`:                           "search \"file\": a file has no \"pth\". Did you mean \"path\"?",
		`"page", f => f.where(t => t.url)`:                           "search \"page\": a page has no \"url\".",
		`"X", f => f.answer(s => ({ tilte: s }))`:                    "search \"X\": a line has no \"tilte\". Did you mean \"title\"?",
		`"X", f => f.answer(s => ({ title: s }))`:                    "search \"X\": the line \"power\" needs \"to\" or \"copy\"",
		`"X", f => f.answer(s => ({ title: s, to: "power" }))`:       "search \"X\": \"power\" is no address: it has to begin with /, http:// or https://",
		`"X", f => f.answer(s => ({ title: s, to: "javascript:" }))`: "search \"X\": \"javascript:\" is no address",
		`"X", f => f.answer(s => s)`:                                 "search \"X\": a line needs an object, such as { title: …, to: … }, and not power",
		`"X", f => f.answer((s, c) => c.get(texts("Jurnal")))`:       "search \"X\": texts() has no \"Jurnal\". Did you mean \"Journal\"?",
	} {
		t.Run(rule, func(t *testing.T) {
			t.Parallel()
			typed := "power"
			if strings.HasPrefix(rule, `"file"`) { // asked only for files that were found
				typed = "sched"
			}
			a := with(t, "import { texts } from 'marginalia';\nexport default s => s.search("+rule+");").
				Find(context.Background(), Question{Typed: typed})
			require.Len(t, a.Problems, 1)
			require.Contains(t, a.Problems[0], want)
			require.Contains(t, a.Problems[0], at+"2")
			require.Equal(t, 1, strings.Count(a.Problems[0], "\n  at "))
			require.NotEmpty(t, a.Hits, "it is found as without the rule")
		})
	}
}

// where and rank count for what is answered, too.
func TestAnswersThatDoNotCount(t *testing.T) {
	t.Parallel()
	s := with(t, `import { texts } from "marginalia";
export default s => s
  .search("A", f => f.answer(s => [{ title: s + " one", to: "/a" }, { title: s + " two", to: "/b" }]).where(x => x.to !== "/a"))
  .search("B", f => f.answer((s, c) => c.get(texts("Journal"))).where(x => x.title.includes("sleep")))
  .search("C", f => f.answer(s => ({ title: s + " three", to: "/c" })).rank(() => 0));`)
	require.Equal(t, []string{"A: zzz two"}, titles(t, s, "zzz", "A"))
	require.Equal(t, []string{"A: zzz two"}, titles(t, s, "zzz", "")[:1])
	for _, x := range titles(t, s, "zzz", "B") {
		require.Contains(t, x, "sleep")
	}
	require.Empty(t, titles(t, s, "zzz", "C"))
}

// One letter waits for a slow answer, and the next ones do not.
func TestSlowAnswers(t *testing.T) {
	t.Parallel()
	s := with(t, `export default s => s.search("X", f => f.answer(() => { for (;;); }).entry("Power", "/a"));`)
	for i := range 2 {
		from := time.Now()
		a := s.Find(context.Background(), Question{Typed: "power"})
		require.Contains(t, a.Problems[0], "search \"X\": it took longer than 500ms\n  at .marginalia.d/search.js:1")
		require.Equal(t, "X: Power", a.Hits[0].Kind+": "+a.Hits[0].Title, "its other lines are there")
		if i == 1 {
			require.Less(t, time.Since(from), 400*time.Millisecond)
		}
	}
}

func TestReport(t *testing.T) {
	t.Parallel()
	s := with(t, `export default s => s
  .search("X", f => f.entry("Power", "/a").answer(() => null))
  .search("Y", f => f.answer(s => s.nothing()))
  .search("ticket", f => f.where(t => t.open))
  .search("text", f => f.rank(t => t.rank))
  .search("file", f => f.where(t => t.name !== "x.txt"))
  .search("symbol", f => f.rank(t => 2));`)
	out := map[string]string{}
	for _, x := range s.Report(context.Background()) {
		out[x.Name] = strings.TrimSpace(strings.SplitN(x.Note, "\n", 2)[0])
		if x.Name == "search ticket" {
			require.Equal(t, 1, x.Files)
		}
	}
	require.Equal(t, map[string]string{
		"search X":      "1 lines, and answers to what is typed",
		"search Y":      "search \"Y\": Object has no member 'nothing'",
		"search ticket": "can be found",
		"search text":   "search \"text\": a text has no \"rank\".",
		"search file":   "of the first 5",
		"search symbol": "of the first 1",
	}, out)
}

// A reader does not wait for the texts. Each answer says whether all of them were looked at.
func TestReading(t *testing.T) {
	t.Parallel()
	s := with(t, `export default s => {};`)
	s.texts.complete = false
	require.Eventually(t, func() bool {
		a := s.Find(context.Background(), Question{Typed: "queues"})
		return !a.Reading && len(a.Hits) == 1 && a.Hits[0].To == "/doc/docs/scheduler.md#L3"
	}, 5*time.Second, 10*time.Millisecond)
	require.Equal(t, []string{"queues", "queue"}, s.Find(context.Background(), Question{Typed: "Queues"}).Words, "the page marks both")

	require.NoError(t, os.WriteFile(filepath.Join(s.config.Root, "docs/new.md"), []byte("# New\n\nA potato.\n"), 0o600))
	require.Eventually(t, func() bool {
		return len(s.Find(context.Background(), Question{Typed: "potatoes"}).Hits) == 1
	}, 5*time.Second, 50*time.Millisecond)
	s.Close()
	require.Empty(t, s.Find(context.Background(), Question{Typed: "potatoes"}).Hits)
}
