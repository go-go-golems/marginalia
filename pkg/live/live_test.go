package live

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/stretchr/testify/require"
)

const lab = "# Lab 1\n\nIt calls `start()` in a.py.\n\nSee BUG-12.\n"

type fixture struct {
	root  string
	store *comments.Store
}

func start(t *testing.T, files map[string]string) fixture {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Chdir(t.TempDir()) // a script that opens the wrong folder must not find our own comments
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	all := map[string]string{
		".marginalia.yaml": "title: Try\nnames: []\ncollections:\n  - {name: Labs, files: 'labs/*.md'}\n",
		"labs/01.md":       lab,
		"a.py":             "# Begins.\ndef start():\n    pass\n",
	}
	for p, text := range files {
		all[p] = text
	}
	for p, text := range all {
		full := filepath.Join(root, p)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(text), 0o600))
	}
	for _, words := range [][]string{{"init", "-q"}, {"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "one"}} {
		out, err := exec.Command("git", append([]string{"-C", root}, words...)...).CombinedOutput() //nolint:gosec // our own words
		require.NoError(t, err, string(out))
	}
	s, err := comments.Open(context.Background(), filepath.Join(root, ".marginalia"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return fixture{root, s}
}

// says writes a comment of a reader on a line of the lab.
func (f fixture) says(t *testing.T, line int, text string) string {
	t.Helper()
	id, err := f.store.NewThread(context.Background(), comments.Comment,
		comments.Place{Path: "labs/01.md", Line: line, End: line, Lines: repo.Split(lab)},
		comments.Draft{Text: text, Author: comments.Reader, Ask: true})
	require.NoError(t, err)
	return id
}

func (f fixture) last(t *testing.T, id string) string {
	t.Helper()
	x, err := f.store.Thread(context.Background(), id)
	require.NoError(t, err)
	return x.Messages[len(x.Messages)-1].Text
}

// page is what a script writes, for more than one goroutine.
type page struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (p *page) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.b.Write(b)
}

func (p *page) String() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.b.String()
}

func (f fixture) run(ctx context.Context, text string, args ...string) (string, error) {
	out := &page{}
	err := f.write(ctx, out, text, args...)
	return out.String(), err
}

func (f fixture) write(ctx context.Context, out *page, text string, args ...string) error {
	return Run(ctx, filepath.Join(f.root, "x.js"), []byte(text), Options{Folder: f.root, Args: args, Out: out, Err: out,
		Page: fstest.MapFS{"index.html": {Data: []byte("<title>page</title>")}}})
}

func TestTriage(t *testing.T) {
	f := start(t, nil)
	first, second := f.says(t, 3, "Where is it?"), f.says(t, 5, "Which bug?")
	out, err := f.run(context.Background(), `
		const { open } = require("marginalia/live");
		const m = open();
		m.doing("Answer what waits");
		for (const c of m.comments.wait()) {
		  console.log(c.path + ":" + c.line, c.text, c.state);
		  if (c.line === 3) console.log(c.reply("In a.py:2.").state);
		}
		console.log(m.comments.waiting().length, "left");
		m.comments.get("`+second+`").resolve();
		console.log(m.comments.all({ state: "resolved" }).map(c => c.line), m.comments.wait({ seconds: 0.1 }).length);`)
	require.NoError(t, err)
	require.Equal(t, "labs/01.md:3 Where is it? waiting\nanswered\nlabs/01.md:5 Which bug? waiting\n1 left\n[\n  5\n] 0\n", out)
	require.Equal(t, "In a.py:2.", f.last(t, first))
	require.Equal(t, []string{"Answer what waits"}, f.store.Doing())
}

func TestWhatIsThere(t *testing.T) {
	f := start(t, map[string]string{"tools/lib.js": `exports.twice = x => x + x;`})
	out, err := f.run(context.Background(), `
		const { site, texts } = require("marginalia");
		const { open, args } = require("marginalia/live");
		const { twice } = require("./tools/lib.js");
		const m = open(".", site("Own").collection("Labs", c => c.files("labs/*.md"))
		  .search("Own", f => f.entry("Test a lab", { copy: "make lab" })).search("text", f => f.where(t => t.collection))
		  .link("bug", l => l.match(/BUG-\d+/).to(() => null).must()));
		const [s] = m.symbols.find("start");
		console.log(m.root === args[1], twice(args[0]), m.title, s.path + ":" + s.line, s.about);
		console.log(m.get(texts("Labs")).map(t => t.title).join(), m.read("a.py").length);
		for (const k of ["text", "Own"]) for (const x of m.search("lab", { kind: k })) console.log(x.kind, x.title, x.to, x.copy);
		const c = m.ask("a.py", [2, 3], "Why no arguments?");
		console.log(c.line, c.end, c.quote.length, c.messages[0].by);
		for (const x of m.check()) console.log(x.path + ":" + x.line, x.written, x.problem);`, "ab", f.root)
	require.NoError(t, err)
	require.Equal(t, "true abab Own a.py:2 Begins.\nLab 1 32\ntext Lab 1 /doc/labs/01.md null\nOwn Test a lab null make lab\n2 3 2 llm\nlabs/01.md:5 BUG-12 the link \"bug\" leads nowhere\n", out)
}

// What the rules of the repository have found is there for a program, which has none of its own.
func TestFieldsOfTheRepository(t *testing.T) {
	const at = "ttmp/2026/02/03/BUG-12--a/"
	files := map[string]string{
		at + "index.md": "---\nTitle: The display wakes up\nTicket: BUG-12\nStatus: active\n---\n",
		at + "diary.md": "---\nTitle: Diary\nDocType: reference\n---\n# Diary\n\n## Step 1: Measure\n\nDone.\n\n## Step 2: Repair\n\nDone, too.\n",
	}
	const script = `
		const { records, tickets, texts } = require("marginalia");
		const { open } = require("marginalia/live");
		const m = open();
		const show = (...all) => console.log(...all.map(x => Array.isArray(x) ? "[" + x + "]" : x));
		for (const t of m.get(tickets())) show(t.id, t.fields.subject ?? "none");
		for (const r of m.get(records("Steps").where(r => /Repair/.test(r.title)))) show(r.title, r.to, r.date, r.ticket.id, r.fields.size, r.fields.subject, r.long);
		show(m.get(texts("Labs"))[0].fields.size);
		for (const h of m.search("subject:po", { kind: "Steps" })) show(h.kind, h.title);`
	rules := `const { site } = require("marginalia");
		module.exports = site("Try").collection("Labs", c => c.files("labs/*.md"))
		  .field("subject", "ticket", t => /wakes/.test(t.title) ? "power" : null)
		  .field("size", "Steps", r => r.long ? "long" : "short")
		  .field("size", "text", d => d.path.startsWith("labs/") ? d.words : null)
		  .records("Steps", "ttmp/**/diary.md", d => d.sections.filter(x => x.level === 2).map(x => ({ title: x.title, to: x, long: /too/.test(x.text) })));`
	f := start(t, files)
	require.NoError(t, os.Remove(filepath.Join(f.root, ".marginalia.yaml")))
	require.NoError(t, os.WriteFile(filepath.Join(f.root, ".marginalia.js"), []byte(rules), 0o600))
	out, err := f.run(context.Background(), script)
	require.NoError(t, err)
	require.Equal(t, "BUG-12 [power]\nStep 2: Repair /doc/"+at+"diary.md#L11 2026-02-03 BUG-12 [long] [power] true\n[10]\nSteps Step 1: Measure\nSteps Step 2: Repair\n", out)

	for part, want := range map[string]string{
		`records("Stps")`:                       `this repository has no records "Stps". Did you mean "Steps"?`,
		`tickets().where(t => t.fields.subjct)`: `.fields has no "subjct". Did you mean "subject"?`,
	} {
		_, err = f.run(context.Background(), `const { records, tickets } = require("marginalia");
			require("marginalia/live").open().get(`+part+`);`)
		require.ErrorContains(t, err, want)
	}

	// a mistake in the rules of the repository is one here
	require.NoError(t, os.WriteFile(filepath.Join(f.root, ".marginalia.js"), []byte(strings.ReplaceAll(strings.ReplaceAll(rules, "t.title", "t.titl"), "to: x", "to: x.no")), 0o600))
	for part, want := range map[string]string{
		`tickets()).map(t => t.fields.subject`: `field "subject": a ticket has no "titl". Did you mean "title"?`,
		`records("Steps")`:                     `records "Steps", ` + at + `diary.md: a section has no "no"`,
	} {
		_, err = f.run(context.Background(), `const { records, tickets } = require("marginalia");
			require("marginalia/live").open().get(`+part+`);`)
		require.ErrorContains(t, err, want)
	}
}

func TestMistakes(t *testing.T) {
	f := start(t, nil)
	f.says(t, 3, "Where?")
	for script, want := range map[string]string{
		`m.coments`:                                "has no \"coments\". Did you mean \"comments\"?",
		`m.comments.waiting()[0].txt`:              "a comment has no \"txt\". Did you mean \"text\"?",
		`m.comments.get("none")`:                   "there is no comment \"none\"",
		`m.comments.waiting()[0].reply(" ")`:       ".reply() needs a text",
		`m.comments.wait({ second: 1 })`:           "Did you mean \"seconds\"?",
		`m.comments.wait({ seconds: "1" })`:        "seconds cannot be a string",
		`m.comments.all({ state: "wating" })`:      "\"wating\" is not a state of a comment",
		`m.ask("a.py", [2, 9], "x")`:               "a.py has no lines 2 to 9",
		`m.ask("b.py", 1, "x")`:                    "there is no file \"b.py\"",
		`m.read("../x")`:                           "there is no file \"../x\"",
		`m.read("a.py", "v9")`:                     "there is no tag \"v9\"",
		`m.symbols.find("start")[0].pth`:           "a symbol has no \"pth\". Did you mean \"path\"?",
		`m.search("lab", { kind: "texts" })`:       "there is no kind \"texts\" to search for. There are: page, ticket, text, symbol, file, commit, passage",
		`m.search("lab", { knd: "text" })`:         "Did you mean \"kind\"?",
		`m.search("lab")[0].url`:                   "a hit has no \"url\"",
		`m.on("coment", () => 1)`:                  "Did you mean \"comment\"?",
		`m.serve({ port: 99999 })`:                 "99999 is not a port",
		`m.serve(); m.comments.wait()`:             "use one or the other",
		`open()`:                                   "a script can open one repository",
		`require("marginalia/life")`:               "there is no module \"marginalia/life\"",
		`require("fs")`:                            "there is no module \"fs\"",
		`m.get(1)`:                                 "this needs a query",
		`m.comments.waiting()[0].text = "changed"`: "",
	} {
		_, err := f.run(context.Background(), "const { open } = require('marginalia/live');\nconst m = open();\n"+script)
		if want == "" {
			require.NoError(t, err, script) // it is frozen, and this is not strict code
			continue
		}
		require.ErrorContains(t, err, want, script)
		require.ErrorContains(t, err, "at x.js:3", script)
	}
}

// The examples of the help page, in this order. The last two serve, until they are stopped.
func TestHelp(t *testing.T) {
	page, err := os.ReadFile("../doc/live.md") // before start goes to another folder
	require.NoError(t, err)
	examples := regexp.MustCompile("(?s)```js\n(.*?)```").FindAllSubmatch(page, -1)
	require.Len(t, examples, 4)
	f := start(t, map[string]string{"labs/02.md": "# Lab 2\n\nSee [this](lost.md).\n"})
	where, other := f.says(t, 3, "Where is `start()`?"), f.says(t, 5, "A typo")
	out, err := f.run(context.Background(), string(examples[0][1]))
	require.NoError(t, err)
	require.Equal(t, "In a.py:2. Begins.", f.last(t, where))
	require.Equal(t, "not answered: "+other+" labs/01.md:5 A typo\n", out)
	for range 2 {
		_, err = f.run(context.Background(), string(examples[1][1]))
		require.NoError(t, err)
	}
	all, err := f.store.Threads(context.Background(), comments.Comment)
	require.NoError(t, err)
	require.Len(t, all, 3, "it does not ask twice")
	for _, x := range examples[2:] {
		ctx, stop := context.WithTimeout(context.Background(), time.Second)
		out, err := f.run(ctx, regexp.MustCompile(`port: \d+`).ReplaceAllString(string(x[1]), fmt.Sprintf("port: %d", free(t))))
		stop()
		require.NoError(t, err)
		require.Contains(t, out, "http://127.0.0.1:")
	}
	require.Equal(t, []string{"Typo in labs/01.md:5"}, f.store.Doing())
}

func free(t *testing.T) int {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp4", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port
}

// A script ends when the user stops it, also while it waits in Go, and also in a rule of
// its own site, whose time limit takes the first signal away.
func TestStop(t *testing.T) {
	f := start(t, nil)
	for _, script := range []string{
		`for (;;) {}`,
		`try { open().comments.wait() } finally { console.log("after") }`,
		`try { open().comments.wait() } catch (e) { for (;;) {} }`,
		`const m = open(".", site("Own").collection("Labs", c => c.files("labs/*.md"))
		   .link("bug", l => l.match(/BUG-\d+/).to(() => { for (;;) {} })));
		 for (;;) try { m.check() } catch (e) {}`,
		`open().on("comment", () => 1)`,
		`open().on("comment", () => { for (;;) {} })`,
	} {
		f.says(t, 3, "Where?")
		if strings.Contains(script, "wait()") {
			all, err := f.store.Waiting(context.Background())
			require.NoError(t, err)
			for _, x := range all {
				require.NoError(t, f.store.Resolve(context.Background(), x.ID, true))
			}
		}
		ctx, stop := context.WithTimeout(context.Background(), 200*time.Millisecond)
		began := time.Now()
		out, err := f.run(ctx, `const { open } = require("marginalia/live"), { site } = require("marginalia");`+script)
		stop()
		require.Less(t, time.Since(began), 2*time.Second, script)
		if !strings.Contains(script, ".on(") {
			require.ErrorIs(t, err, context.DeadlineExceeded, script)
		}
		require.Empty(t, out, script)
	}
}

// The functions of on, the page, and the rules of the site share one runtime.
func TestReactAndServe(t *testing.T) {
	f := start(t, nil)
	first := f.says(t, 3, "Where is it?")
	port := free(t)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	out, done := &page{}, make(chan error, 1)
	go func() {
		done <- f.write(ctx, out, fmt.Sprintf(`
			const { site, texts } = require("marginalia");
			const { open } = require("marginalia/live");
			const m = open(".", site("Own").collection("Labs", c => c.files("labs/*.md"))
			  .link("bug", l => l.match(/BUG-\d+/).to(() => null).must())
			  .search("Hints", h => h.entry("Press Start", "/a"))
			  .page("Texts", p => p.at("/all").list(texts(), t => t.title)));
			const inTexts = () => m.search("calls", { kind: "passage" }).length;
			if (inTexts() !== 1) throw new Error("not found before the page is there");
			m.on("comment", c => {
			  if (c.text === "Fail") c.nothing;
			  c.reply(m.check().length + " " + m.get(texts()).length + " " + m.symbols.find("start").length + " " + m.search("press", { kind: "Hints" }).length + " " + inTexts());
			});
			m.serve({ port: %d });
			console.log("last line");`, port))
	}()
	at := fmt.Sprintf("http://127.0.0.1:%d", port)
	get := func(path string) int {
		r, err := http.NewRequestWithContext(ctx, http.MethodGet, at+path, nil)
		require.NoError(t, err)
		a, err := http.DefaultClient.Do(r)
		if err != nil {
			return 0
		}
		defer func() { _ = a.Body.Close() }()
		return a.StatusCode
	}
	for range 100 {
		if len(done) > 0 || get("/api/config") == http.StatusOK {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if len(done) > 0 {
		t.Fatal(<-done)
	}
	var asked sync.WaitGroup
	for range 4 { // pages that use the rules while on works
		asked.Go(func() {
			for range 25 {
				_ = get("/api/page?address=/all")
				_ = get("/api/file?path=labs/01.md")
			}
		})
	}
	fails, second := f.says(t, 3, "Fail"), f.says(t, 5, "Which?")
	require.Eventually(t, func() bool { return f.last(t, first) == "1 1 1 1 1" && f.last(t, second) == "1 1 1 1 1" }, 10*time.Second, 50*time.Millisecond, "%s", out)
	asked.Wait()
	require.Equal(t, http.StatusOK, get("/api/page?address=/all"))
	time.Sleep(1200 * time.Millisecond) // it looks once a second, and gives nobody a comment twice
	stop()
	require.NoError(t, <-done)
	require.Equal(t, "Fail", f.last(t, fails))
	require.Equal(t, 1, strings.Count(out.String(), fails+": a comment has no \"nothing\""), out)
	require.True(t, strings.HasPrefix(out.String(), "last line\n"+at+"/\n"), out)
}

// A file can lie in another folder than the repository that it opens.
func TestFromElsewhere(t *testing.T) {
	f, folder := start(t, nil), t.TempDir()
	file := filepath.Join(folder, "one.js")
	require.NoError(t, os.WriteFile(file, []byte(`
		const { open } = require("marginalia/live");
		console.log(open("`+f.root+`").title, require("./two.js"));`), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "two.js"), []byte(`module.exports = 2;`), 0o600))
	out := &page{}
	require.NoError(t, Run(context.Background(), file, nil, Options{Out: out, Err: out}))
	require.Equal(t, "Try 2\n", out.String())
}
