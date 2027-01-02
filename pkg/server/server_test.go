package server

import (
	"bufio"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/go-go-golems/marginalia/pkg/script"
	"github.com/stretchr/testify/require"
)

const settings = `
collections:
  - {name: Labs, one: Lab, files: "labs/[0-9]*.md", milestone: lab-, home: true}
earlier: {name: before, path: ../before}
glossary: glossary.yaml
`

var (
	ann = "reader=" + strings.Repeat("a", 32)
	bob = "reader=" + strings.Repeat("b", 32)
)

type fixture struct {
	t     *testing.T
	root  string
	h     http.Handler
	store *comments.Store
}

func git(t *testing.T, dir string, words ...string) {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=T", "-c", "user.email=t@example.com"}, words...)...)
	out, err := c.CombinedOutput()
	require.NoError(t, err, string(out))
}

func start(t *testing.T, network ...string) fixture {
	t.Helper()
	return startWith(t, settings, network...)
}

func startWith(t *testing.T, settings string, network ...string) fixture {
	t.Helper()
	return startFrom(t, config.Name, settings, network...)
}

// startFrom takes the settings from this file of the repository.
func startFrom(t *testing.T, name, settings string, network ...string) fixture {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	top := t.TempDir()
	root := filepath.Join(top, "repo")
	for p, text := range map[string]string{
		"repo/" + name:          settings,
		"repo/glossary.yaml":    "CR3: {url: 'https://example.com/#3', from: Manual, about: Tables.}\n",
		"repo/labs/01-start.md": "# Lab 1: Start\n\nIt calls `start()` in a.py and <b>old_thing()</b>.\n",
		"repo/a.py":             "def start():\n    pass\n",
		"repo/a.png":            aPicture(t, color.RGBA{200, 0, 0, 255}),
		"repo/b.svg":            "<svg xmlns='http://www.w3.org/2000/svg'/>",
		"before/old.c":          "int old_thing(void) {\n    return 1;\n}\n",
	} {
		full := filepath.Join(top, p)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(text), 0o600))
	}
	for _, d := range []string{"repo", "before"} {
		git(t, filepath.Join(top, d), "init", "-q")
		git(t, filepath.Join(top, d), "add", ".")
		git(t, filepath.Join(top, d), "commit", "-qm", "first")
	}
	git(t, root, "tag", "lab-01")
	c, own, err := script.Load(context.Background(), root)
	require.NoError(t, err)
	if own != nil {
		t.Cleanup(own.Close)
	}
	r, err := repo.New(c)
	require.NoError(t, err)
	s, err := comments.Open(context.Background(), c.Path(c.Data))
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	page := fstest.MapFS{"index.html": {Data: []byte("<title>page</title>")}, "assets/a.js": {Data: []byte("1")}}
	v, err := New(context.Background(), c, r, s, own, page, network)
	require.NoError(t, err)
	return fixture{t, root, v.Handler(), s}
}

type request struct {
	method, path, body, cookie, host, origin, from, kind string
}

func (f fixture) do(q request) *httptest.ResponseRecorder {
	f.t.Helper()
	if q.method == "" {
		q.method = "GET"
		if q.body != "" {
			q.method = "POST"
		}
	}
	r := httptest.NewRequest(q.method, q.path, strings.NewReader(q.body))
	r.Host, r.RemoteAddr = "127.0.0.1:8767", "127.0.0.1:5000"
	if q.host != "" {
		r.Host = q.host
	}
	if q.from != "" {
		r.RemoteAddr = q.from
	}
	if q.origin != "" {
		r.Header.Set("Origin", q.origin)
	}
	if q.cookie != "" {
		r.Header.Set("Cookie", q.cookie)
	}
	if q.kind == "" {
		q.kind = "application/json"
	}
	r.Header.Set("Content-Type", q.kind)
	w := httptest.NewRecorder()
	f.h.ServeHTTP(w, r)
	return w
}

func (f fixture) ok(q request, into any) {
	f.t.Helper()
	w := f.do(q)
	require.Equal(f.t, 200, w.Code, w.Body.String())
	if into != nil {
		require.NoError(f.t, json.Unmarshal(w.Body.Bytes(), into))
	}
}

func TestWhoMayAsk(t *testing.T) {
	f := start(t, "F.local")
	lan := "192.168.0.5:4000"
	for _, x := range []struct {
		q    request
		code int
	}{
		{request{path: "/api/state"}, 200},
		{request{path: "/api/state", host: "localhost:8767"}, 200},
		{request{path: "/api/state", host: "evil.example"}, 403},
		{request{path: "/api/state", origin: "http://evil.example"}, 403},
		{request{path: "/api/state", origin: "null"}, 403},
		{request{path: "/api/state", origin: "http://127.0.0.1:9999"}, 403},
		{request{path: "/api/state", origin: "http://127.0.0.1:8767"}, 200},
		{request{path: "/api/state", host: "f.local:8767", from: lan}, 200},
		{request{path: "/api/state", host: "127.0.0.1:8767", from: lan}, 403},
		{request{path: "/api/me", body: `{"name":"x"}`, kind: "text/plain", cookie: ann}, 403},
		{request{path: "/api/me", body: `{"name":"x"}`, cookie: ann}, 200},
		{request{path: "/api/me", body: `{"name":"x"}`}, 400},
		{request{path: "/api/me", body: `{"name":" LLM "}`, cookie: ann}, 400},
		{request{path: "/api/me", body: `[1]`, cookie: ann}, 400},
		{request{path: "/api/me", body: `{"name":"` + strings.Repeat("x", longest) + `"}`, cookie: ann}, 413},
		{request{path: "/api/file?path=before/old.c"}, 200},
		{request{path: "/api/file?path=before/old.c", host: "f.local:8767", from: lan}, 403},
		{request{path: "/api/file?path=before/old.c", host: "f.local:8767"}, 403},
		{request{path: "/api/name?id=before/old.c/old_thing", host: "f.local:8767", from: lan}, 403},
		{request{path: "/api/file?path=../before/old.c"}, 404},
		{request{path: "/api/file?path=/etc/passwd"}, 404},
		{request{path: "/api/file?path=a.py&at=--output=x"}, 404},
		{request{path: "/api/file?path=.marginalia/comments.db"}, 404},
		{request{path: "/api/nothing"}, 404},
		{request{path: "/picture/a.py"}, 404},
		{request{path: "/assets/a.js"}, 200},
		{request{path: "/lab/01-start"}, 200},
	} {
		w := f.do(x.q)
		require.Equal(t, x.code, w.Code, "%+v: %s", x.q, w.Body)
		require.Contains(t, w.Header().Get("Content-Security-Policy"), "default-src 'self'")
	}
	for path, hidden := range map[string]string{"/api/file?path=a.py": `"full":"/`, "/api/old": "before/old.c", "/api/config": "before",
		"/api/find?q=old_th": "old_thing", "/api/file?path=labs/01-start.md": "before/old.c"} {
		require.Contains(t, f.do(request{path: path}).Body.String(), hidden)
		require.NotContains(t, f.do(request{path: path, host: "f.local:8767", from: lan}).Body.String(), hidden, path)
	}
}

func TestCookie(t *testing.T) {
	f := start(t)
	w := f.do(request{path: "/"})
	c := w.Result().Cookies()[0]
	require.Regexp(t, `^[0-9a-f]{32}$`, c.Value)
	require.True(t, c.HttpOnly)
	require.Equal(t, http.SameSiteLaxMode, c.SameSite)
	require.Equal(t, strings.Repeat("a", 32), f.do(request{path: "/doc/x", cookie: ann}).Result().Cookies()[0].Value)
	require.Empty(t, f.do(request{path: "/api/state"}).Result().Cookies())
}

func TestDocument(t *testing.T) {
	f := start(t)
	var d struct {
		Tag     string
		Meaning map[string]struct{ ID string }
		Old     map[string]struct{ ID string }
		Files   [][3]any
	}
	f.ok(request{path: "/api/file?path=labs/01-start.md"}, &d)
	require.Equal(t, "lab-01", d.Tag)
	require.Equal(t, "a.py/start", d.Meaning["start"].ID)
	require.Equal(t, "before/old.c/old_thing", d.Old["old_thing"].ID)
	require.Contains(t, d.Files, [3]any{"a.py", 2.0, 0.0})
	require.Contains(t, f.do(request{path: "/api/file?path=labs/01-start.md"}).Body.String(), "<b>", "not \\u003c")
	var w struct {
		Collections []struct {
			Texts []struct{ Title, Slug string }
		}
	}
	f.ok(request{path: "/api/work"}, &w)
	require.Equal(t, "Start", w.Collections[0].Texts[0].Title)
	var n struct{ Mentions [][3]any }
	f.ok(request{path: "/api/name?id=a.py/start"}, &n)
	require.Equal(t, "labs/01-start.md", n.Mentions[0][0])
}

func TestTalk(t *testing.T) {
	f := start(t)
	var made struct{ ID string }
	line := `{"path":"a.py","line":1,"end":1,"quote":["def start():"],"text":"why?"}`
	f.ok(request{path: "/api/threads", body: line, cookie: ann}, &made)
	require.Equal(t, 409, f.do(request{path: "/api/threads", body: strings.Replace(line, "start", "stop", 1)}).Code)
	require.Equal(t, 400, f.do(request{path: "/api/threads", body: strings.Replace(line, `"end":1`, `"end":9`, 1)}).Code)
	require.Equal(t, 400, f.do(request{path: "/api/threads", body: `{"text":" "}`}).Code)
	type threads []struct {
		ID       string
		Waiting  bool
		At       *int
		Messages []struct {
			ID   int64
			Mine bool
		}
	}
	var all threads
	f.ok(request{path: "/api/threads", cookie: ann}, &all)
	require.True(t, all[0].Messages[0].Mine && all[0].Waiting)
	f.ok(request{path: "/api/threads", cookie: bob}, &all)
	require.False(t, all[0].Messages[0].Mine)
	on := "/api/threads/" + made.ID + "/"
	require.Equal(t, 409, f.do(request{path: on + "edit", body: `{"id":1,"text":"x"}`, cookie: bob}).Code)
	f.ok(request{path: on + "edit", body: `{"id":1,"text":"x","ask":false}`, cookie: ann}, nil)
	f.ok(request{path: "/api/threads", cookie: bob}, &all)
	require.False(t, all[0].Waiting)
	require.Equal(t, 400, f.do(request{path: on + "delete", body: `{}`, cookie: ann}).Code, "only notes")
	// taking back the only message hides the whole thread, and Undo brings it back
	f.ok(request{path: on + "withdraw", body: `{"id":1}`, cookie: ann}, nil)
	f.ok(request{path: "/api/threads", cookie: ann}, &all)
	require.Empty(t, all)
	require.Equal(t, 404, f.do(request{path: on + "withdraw", body: `{"id":1,"value":false}`, cookie: bob}).Code)
	require.Equal(t, 404, f.do(request{path: on + "message", body: `{"text":"x"}`, cookie: ann}).Code)
	f.ok(request{path: on + "withdraw", body: `{"id":1,"value":false}`, cookie: ann}, nil)
	f.ok(request{path: "/api/threads", cookie: ann}, &all)
	require.Len(t, all, 1)
	// the lines have moved
	require.NoError(t, os.WriteFile(filepath.Join(f.root, "a.py"), []byte("# new\n\ndef start():\n    pass\n"), 0o600))
	var d struct{ Threads threads }
	f.ok(request{path: "/api/file?path=a.py"}, &d)
	require.Equal(t, 3, *d.Threads[0].At)

	f.ok(request{path: "/api/threads", body: `{"kind":"note","text":"mine","url":"/lab/01-start","title":"Lab"}`, cookie: ann}, &made)
	require.Equal(t, 400, f.do(request{path: "/api/threads", body: `{"kind":"note","url":"//evil.example"}`, cookie: ann}).Code)
	require.Equal(t, 400, f.do(request{path: "/api/threads", body: `{"kind":"note","url":"/\\evil.example"}`, cookie: ann}).Code)
	require.Contains(t, f.do(request{path: "/api/threads", cookie: ann}).Body.String(), "mine\"")
	require.NotContains(t, f.do(request{path: "/api/threads", cookie: bob}).Body.String(), made.ID)
	require.Equal(t, 404, f.do(request{path: "/api/threads/" + made.ID + "/delete", body: `{}`, cookie: bob}).Code)
	f.ok(request{path: "/api/threads/" + made.ID + "/delete", body: `{}`, cookie: ann}, nil)
}

// Several at once: all of them are saved, or none, and the answer names each that is wrong.
func TestSendAll(t *testing.T) {
	f := start(t)
	ask := func(text, cookie string) string {
		var made struct{ ID string }
		f.ok(request{path: "/api/threads", body: `{"text":"` + text + `"}`, cookie: cookie}, &made)
		return made.ID
	}
	all := func(cookie string) string {
		return f.do(request{path: "/api/threads", cookie: cookie}).Body.String()
	}
	hers, his := ask("hers", ann), ask("his", bob)
	line := `{"path":"a.py","line":1,"end":1,"quote":["def start():"],"sel":"start","nth":[1,1],"text":"on a line"}`
	var sent struct{ IDs []string }
	f.ok(request{path: "/api/send", cookie: ann, body: `{"items":[` + line + `,
		{"text":"in general"},
		{"thread":"` + his + `","act":"message","text":"an answer"},
		{"thread":"` + hers + `","act":"edit","id":1,"text":"hers, changed"},
		{"path":"a.png","area":[0.1,0.1,0.5,0.5],"text":"this corner"}]}`}, &sent)
	require.Len(t, sent.IDs, 5)
	require.Equal(t, []string{his, hers}, sent.IDs[2:4])
	for _, text := range []string{"on a line", "in general", "an answer", "hers, changed", "this corner", `"nth":[1,1]`} {
		require.Contains(t, all(bob), text)
	}
	require.True(t, f.store.HasCutout(sent.IDs[4]))

	// somebody has written above the line, and then changed it
	require.NoError(t, os.WriteFile(filepath.Join(f.root, "a.py"), []byte("# new\n\ndef start():\n    pass\n"), 0o600))
	f.ok(request{path: "/api/send", cookie: ann, body: `{"items":[` + strings.Replace(line, "on a line", "moved", 1) + `]}`}, &sent)
	moved, err := f.store.Thread(context.Background(), sent.IDs[0])
	require.NoError(t, err)
	require.Equal(t, 3, *moved.Line)
	require.Equal(t, []string{"# new", ""}, moved.Before)
	require.NoError(t, os.WriteFile(filepath.Join(f.root, "a.py"), []byte("def begin():\n    pass\n"), 0o600))

	was := all(ann)
	type answer struct {
		Error  string
		Failed []struct {
			Item int
			Why  string
		}
	}
	refused := func(items string, want ...int) answer {
		t.Helper()
		w := f.do(request{path: "/api/send", cookie: ann, body: `{"items":[` + items + `]}`})
		require.Equal(t, 409, w.Code, w.Body.String())
		var a answer
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &a))
		got := []int{}
		for _, x := range a.Failed {
			got = append(got, x.Item)
		}
		require.Equal(t, want, got, w.Body.String())
		require.Equal(t, was, all(ann), "nothing was saved")
		return a
	}
	a := refused(`{"text":"good"},`+line, 1)
	require.Contains(t, a.Error, "Nothing was sent")
	require.Contains(t, a.Failed[0].Why, "These lines changed")
	refused(line+`,{"text":" "},{"text":"good"},{"thread":"000000","act":"message","text":"x"},
		{"path":"none.py","text":"x"},{"text":"x","sel":"a","nth":[3,2]},{"text":"x","nth":[1,1]}`, 0, 1, 3, 4, 5, 6)
	a = refused(`{"text":"good"},{"thread":"`+his+`","act":"edit","id":2,"text":"not hers"}`, 1)
	require.Contains(t, a.Failed[0].Why, "not yours")
	// no way around the rules of the single requests
	for _, act := range []string{"resolve", "withdraw", "delete", ""} {
		refused(`{"thread":"`+hers+`","act":"`+act+`","id":1,"text":"x"}`, 0)
	}
	// the answer was lost, and meanwhile the line is another one
	once := `{"items":[` + strings.Replace(strings.Replace(line, "def start", "def begin", 1), "{", `{"once":"n1",`, 1) + `]}`
	var first struct{ IDs []string }
	f.ok(request{path: "/api/send", cookie: ann, body: once}, &first)
	was = all(ann)
	require.NoError(t, os.WriteFile(filepath.Join(f.root, "a.py"), []byte("def last():\n    pass\n"), 0o600))
	f.ok(request{path: "/api/send", cookie: ann, body: once}, &sent)
	require.Equal(t, first.IDs, sent.IDs)
	require.Equal(t, was, all(ann), "it is not saved a second time")

	f.ok(request{path: "/api/threads", cookie: bob, body: `{"kind":"note","text":"private"}`}, nil)
	ts, err := f.store.Threads(context.Background(), comments.Note)
	require.NoError(t, err)
	was = all(ann)
	refused(`{"thread":"`+ts[0].ID+`","act":"message","text":"x"}`, 0) // she does not know of it

	// what can be sent one by one can also be sent together
	long := `,{"text":"` + strings.Repeat("x", 190_000) + `"}`
	f.ok(request{path: "/api/send", cookie: ann, body: `{"items":[{"text":"x"}` + strings.Repeat(long, 15) + `]}`}, &sent)
	require.Len(t, sent.IDs, 16)

	require.Equal(t, 400, f.do(request{path: "/api/send", body: `{"items":[]}`, cookie: ann}).Code)
	require.Equal(t, 400, f.do(request{path: "/api/send", body: `[]`, cookie: ann}).Code)
	require.Equal(t, 413, f.do(request{path: "/api/send", body: `{"items":[{}` + strings.Repeat(",{}", 100) + `]}`, cookie: ann}).Code)
	require.Equal(t, 403, f.do(request{path: "/api/send", body: `{"items":[{"text":"x"}]}`, origin: "https://evil.example"}).Code)
}

func TestEvents(t *testing.T) {
	f := start(t)
	v := httptest.NewServer(f.h)
	defer v.Close()
	listen := func(cookie string) (<-chan string, func()) {
		ctx, stop := context.WithCancel(context.Background())
		r, err := http.NewRequestWithContext(ctx, "GET", v.URL+"/api/events", nil)
		require.NoError(t, err)
		r.Header.Set("Cookie", cookie)
		a, err := http.DefaultClient.Do(r)
		require.NoError(t, err)
		out := make(chan string, 100)
		go func() {
			defer close(out)
			defer func() { _ = a.Body.Close() }()
			for s := bufio.NewScanner(a.Body); s.Scan(); {
				if s.Text() != "" {
					out <- s.Text()
				}
			}
		}()
		return out, stop
	}
	next := func(c <-chan string) string {
		t.Helper()
		select {
		case s := <-c:
			return s
		case <-time.After(3 * time.Second):
			require.Fail(t, "no event")
			return ""
		}
	}
	post := func(path, body string) {
		t.Helper()
		r, _ := http.NewRequest("POST", v.URL+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Cookie", bob)
		a, err := http.DefaultClient.Do(r)
		require.NoError(t, err)
		b, _ := io.ReadAll(a.Body)
		_ = a.Body.Close()
		require.Equal(t, 200, a.StatusCode, string(b))
	}
	c, stop := listen(ann)
	require.Equal(t, "event: people", next(c))
	require.Equal(t, "data: []", next(c))
	first := next(c)
	require.Contains(t, first, `"tree"`)
	post("/api/here", `{"window":"01234567","path":"a.py","point":[1,2],"id":"somebody else","name":"LLM"}`)
	require.Equal(t, "event: people", next(c))
	who := next(c)
	require.Contains(t, who, `"point":[1,2]`)
	require.Contains(t, who, comments.Public(strings.Repeat("b", 32)))
	require.NotContains(t, who, "somebody else")
	_, err := f.store.NewThread(context.Background(), comments.Comment, comments.Place{},
		comments.Draft{Text: "x", Author: comments.Reader, Ask: true})
	require.NoError(t, err)
	require.NotEqual(t, first, next(c), "a comment, also from the command line, is news")
	require.NoError(t, os.WriteFile(filepath.Join(f.root, "a.py"), []byte("changed\n"), 0o600))
	require.Contains(t, next(c), `"tree"`)
	stop()
}

// red, or another colour with the same size
func aPicture(t *testing.T, c color.Color) string {
	t.Helper()
	p := image.NewRGBA(image.Rect(0, 0, 400, 200))
	draw.Draw(p, p.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	var b strings.Builder
	require.NoError(t, png.Encode(&b, p))
	return b.String()
}

func TestPicture(t *testing.T) {
	f := start(t)
	var made struct{ ID string }
	send := func(body string) *httptest.ResponseRecorder {
		return f.do(request{path: "/api/threads", body: body, cookie: ann})
	}
	f.ok(request{path: "/api/threads", cookie: ann, body: `{"path":"a.png","text":"this edge","area":[0.1,0.2,0.3,0.4]}`}, &made)
	edge := made.ID
	f.ok(request{path: "/api/threads", cookie: ann, body: `{"path":"a.png","text":"all of it"}`}, nil)
	f.ok(request{path: "/api/threads", cookie: ann, body: `{"path":"b.svg","text":"a drawing","area":[0.1,0.2,0.3,0.4]}`}, nil)
	for _, wrong := range []string{
		`{"path":"a.png","text":"x","area":[0.9,0.2,0.3,0.4]}`,
		`{"path":"a.png","text":"x","area":[0.1,0.2,0,0]}`,
		`{"path":"a.py","text":"x","area":[0.1,0.2,0.3,0.4]}`,
		`{"text":"x","area":[0.1,0.2,0.3,0.4]}`,
	} {
		require.Equal(t, 400, send(wrong).Code, wrong)
	}
	require.Equal(t, 404, send(`{"text":"x","url":"/tickets"}`).Code, "a comment is not a bookmark")

	type answer struct {
		Threads []struct {
			Area          *[4]float64
			Exact, Cutout bool
		}
	}
	read := func(path string) answer {
		var a answer
		f.ok(request{path: "/api/file?path=" + path, cookie: bob}, &a)
		return a
	}
	was := read("a.png").Threads
	require.Len(t, was, 2)
	require.Equal(t, [4]float64{0.1, 0.2, 0.3, 0.4}, *was[0].Area)
	require.True(t, was[0].Exact && was[0].Cutout && was[1].Exact && !was[1].Cutout)
	require.False(t, read("b.svg").Threads[0].Cutout)
	red := f.do(request{path: "/api/threads/" + edge + "/area"})
	require.Equal(t, "image/jpeg", red.Header().Get("Content-Type"))

	require.NoError(t, os.WriteFile(filepath.Join(f.root, "a.png"), []byte(aPicture(t, color.RGBA{0, 0, 200, 255})), 0o600))
	now := read("a.png").Threads
	require.False(t, now[0].Exact || now[1].Exact)
	require.Equal(t, red.Body.Bytes(), f.do(request{path: "/api/threads/" + edge + "/area"}).Body.Bytes(), "as it was")

	// what somebody notes for themselves is not for others
	f.ok(request{path: "/api/threads", cookie: ann, body: `{"kind":"note","path":"a.png","text":"mine","area":[0,0,1,1]}`}, &made)
	require.Equal(t, 200, f.do(request{path: "/api/threads/" + made.ID + "/area", cookie: ann}).Code)
	require.Equal(t, 404, f.do(request{path: "/api/threads/" + made.ID + "/area", cookie: bob}).Code)
	require.Equal(t, 404, f.do(request{path: "/api/threads/..%2fx/area", cookie: ann}).Code)
}

// The earlier project stays on this computer, and so does what is quoted from it.
func TestCommentsOnTheEarlierProject(t *testing.T) {
	f := start(t, "f.local")
	away := request{host: "f.local:8767", from: "192.168.0.5:4000", cookie: bob}
	var made struct{ ID string }
	f.ok(request{path: "/api/threads", cookie: ann,
		body: `{"path":"before/old.c","text":"why?","line":1,"end":1,"quote":["int old_thing(void) {"]}`}, &made)
	require.NoError(t, f.store.SaveCutout(made.ID, []byte("jpeg"))) // as of a picture
	require.NoError(t, f.store.Say(context.Background(), made.ID, comments.Draft{Text: "Because.", Author: comments.LLM}))
	for _, path := range []string{"/api/threads", "/api/state"} {
		away.path = path
		require.Contains(t, f.do(request{path: path}).Body.String(), "before/old.c", path)
		require.NotRegexp(t, "before/|old_thing", f.do(away).Body.String(), path)
	}
	area := "/api/threads/" + made.ID + "/area"
	require.Equal(t, 200, f.do(request{path: area}).Code)
	away.path = area
	require.Equal(t, 404, f.do(away).Code)
	away.path, away.body = "/api/threads/"+made.ID+"/message", `{"text":"and?"}`
	require.Equal(t, 404, f.do(away).Code)
}
