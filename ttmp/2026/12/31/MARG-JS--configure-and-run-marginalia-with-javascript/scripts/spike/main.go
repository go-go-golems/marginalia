//go:build ignore

// The spike of MARG-JS: it runs a .marginalia.js and shows what comes out.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/dlclark/regexp2/v2"
	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/evanw/esbuild/pkg/api"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/go-go-goja/pkg/tsscript"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
)

//go:embed grammar.js
var grammar string

//go:embed run.js
var run string

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return v
}

func open(root string) *engine.Runtime {
	f := must(engine.NewRuntimeFactoryBuilder(
		engine.WithImplicitDefaultRegistryModules(false),
		engine.WithDataOnlyDefaultRegistryModules(false),
		engine.WithoutDefaultGlobals(engine.DefaultGlobals()...),
		engine.WithRequireOptions(
			require.WithLoader(func(p string) ([]byte, error) { return own(root, p) }),
			// the usual one looks at links on the disk, from the folder where the program was started
			require.WithPathResolver(func(base, p string) string { return path.Join(base, p) })),
	).WithModules(engine.NativeModuleRegistrar{ModuleName: "marginalia", Loader: func(vm *goja.Runtime, m *goja.Object) {
		for _, x := range [][2]string{{"grammar.js", grammar}, {"run.js", run}} {
			p := goja.MustCompile("marginalia/"+x[0], "(function(exports){"+x[1]+"\n})", false)
			fn, _ := goja.AssertFunction(must(vm.RunProgram(p)))
			if _, err := fn(goja.Undefined(), m.Get("exports")); err != nil {
				panic(err)
			}
		}
	}}).Build())
	return must(f.NewRuntime())
}

// own reads a file of the repository. import and export become require and exports, line by line.
func own(root, p string) ([]byte, error) {
	f, err := os.OpenInRoot(root, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, require.ModuleFileDoesNotExistError
	} else if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	if i, err := f.Stat(); err != nil || i.IsDir() {
		return nil, require.ModuleFileDoesNotExistError
	}
	b, err := io.ReadAll(f)
	if err != nil || path.Ext(p) != ".js" {
		return b, err
	}
	a, err := tsscript.TransformSource(tsscript.Source{Path: path.Base(p), Contents: b},
		tsscript.Options{Target: api.ESNext, Format: api.FormatCommonJS, Sourcemap: api.SourceMapInline})
	if err != nil { // the translator knows only the last part of the path
		return nil, errors.New(strings.Replace(err.Error(), "typescript transform failed: "+path.Base(p), p, 1))
	}
	return a.Code, nil
}

// loaded runs a .marginalia.js, or all files that lie directly in a .marginalia.d.
func loaded(rt *engine.Runtime, vm *goja.Runtime, lib *goja.Object, root, name string) (goja.Value, error) {
	tell := func(what string, args ...any) (goja.Value, error) {
		f, _ := goja.AssertFunction(lib.Get(what))
		vs := []goja.Value{}
		for _, a := range args {
			vs = append(vs, vm.ToValue(a))
		}
		return f(goja.Undefined(), vs...)
	}
	again := func(v goja.Value, err error) goja.Value { // a mistake goes on as the script's own
		if x, ok := err.(*goja.Exception); ok {
			panic(x.Value())
		} else if err != nil {
			return must2(tell("_fail", err.Error()))
		}
		return v
	}
	_ = vm.Set("require", func(c goja.FunctionCall) goja.Value {
		n := c.Argument(0).String()
		if n == "marginalia" {
			return lib
		}
		if !strings.HasPrefix(n, "./") && !strings.HasPrefix(n, "../") {
			return again(tell("_fail", fmt.Sprintf("there is no module %q here: a script can load \"marginalia\" and files of the repository, such as \"./lib/months.js\"", n)))
		}
		v, err := rt.Require.Require(n)
		if errors.Is(err, require.InvalidModuleError) {
			return again(tell("_fail", fmt.Sprintf("there is no file %q", n)))
		}
		return again(tell("_given", again(v, err), n))
	})
	files, folder := []string{name}, false
	if i, err := os.Stat(filepath.Join(root, name)); err != nil {
		return nil, err
	} else if i.IsDir() {
		folder, files = true, nil
		for _, e := range must(os.ReadDir(filepath.Join(root, name))) { // sorted by name
			if !e.IsDir() && path.Ext(e.Name()) == ".js" {
				files = append(files, name+"/"+e.Name())
			}
		}
	}
	parts := []any{}
	for _, f := range files {
		if _, err := tell("_part", f); err != nil {
			return nil, err
		}
		v, err := rt.Require.Require("./" + f)
		if err != nil {
			return nil, err
		}
		if v, err = tell("_default", v); err != nil {
			return nil, err
		}
		if !folder {
			return tell("_done", v)
		}
		parts = append(parts, vm.NewArray(f, v))
	}
	return tell("_join", vm.NewArray(parts...), filepath.Base(root))
}

func must2(_ goja.Value, err error) goja.Value {
	if x, ok := err.(*goja.Exception); ok {
		panic(x.Value())
	}
	panic(err)
}

// call runs f on the thread of the script, and stops it after d.
func call(rt *engine.Runtime, d time.Duration, f func(vm *goja.Runtime) (any, error)) (any, error) {
	return rt.Owner.Call(context.Background(), "spike", func(_ context.Context, vm *goja.Runtime) (any, error) {
		defer limited(vm, d)()
		return f(vm)
	})
}

// limited stops the script after a time, unless the function that it gives is called before.
func limited(vm *goja.Runtime, d time.Duration) func() {
	var mu sync.Mutex
	over := false
	t := time.AfterFunc(d, func() {
		mu.Lock()
		defer mu.Unlock()
		if !over {
			vm.Interrupt("it took longer than " + d.String())
		}
	})
	return func() {
		t.Stop()
		mu.Lock()
		over = true
		mu.Unlock()
		vm.ClearInterrupt()
	}
}

// goja cannot interrupt a search with a pattern, but its library for them has a limit.
func init() { regexp2.DefaultMatchTimeout = 200 * time.Millisecond }

type entry struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Status string   `json:"status"`
	Date   string   `json:"date"`
	Topics []string `json:"topics"`
	Open   int      `json:"open"`
}

var (
	place  = regexp.MustCompile(`\bat (?:\S+ \()?((?:[^\s(]+/)*[^\s(/]+\.js:\d+):`)
	day    = regexp.MustCompile(`ttmp/(\d{4})/(\d\d)/(\d\d)/`)
	topics = regexp.MustCompile(`(?m)^Topics:\n((?:\s+- .*\n)+)`)
)

func entries(root string) []entry {
	c := must(config.Load(root))
	r := must(repo.New(c))
	out := []entry{}
	for _, t := range project.New(c, r).Work().Tickets {
		e := entry{ID: t.ID, Title: t.Title, Status: t.Status, Topics: []string{}}
		if m := day.FindStringSubmatch(t.Base); m != nil {
			e.Date = strings.Join(m[1:], "-")
		}
		if m := topics.FindStringSubmatch(r.Read(t.Index, "")); m != nil {
			for _, s := range strings.Split(strings.TrimSpace(m[1]), "\n") {
				e.Topics = append(e.Topics, strings.Trim(strings.TrimSpace(s), "- "))
			}
		}
		for _, x := range t.Tasks {
			if !x.Done {
				e.Open++
			}
		}
		out = append(out, e)
	}
	return out
}

// ask calls one of the questions in run.js, and gives its JSON.
func ask(rt *engine.Runtime, lib *goja.Object, d time.Duration, name string, words ...string) (string, error) {
	v, err := call(rt, d, func(vm *goja.Runtime) (any, error) {
		f, _ := goja.AssertFunction(lib.Get(name))
		args := []goja.Value{}
		for _, w := range words {
			args = append(args, vm.ToValue(w))
		}
		v, err := f(goja.Undefined(), args...)
		if err != nil || goja.IsUndefined(v) {
			return "", err
		}
		return v.String(), nil
	})
	if err != nil {
		return "", err
	}
	return v.(string), nil
}

func main() {
	start := time.Now()
	name := strings.TrimSuffix(os.Args[1], "/")
	root := must(filepath.Abs(filepath.Dir(name)))
	rt := open(root)
	defer func() { _ = rt.Close(context.Background()) }()
	opened := time.Since(start)
	var lib *goja.Object
	load := func(vm *goja.Runtime) (any, error) {
		v, err := rt.Require.Require("marginalia")
		if err != nil {
			return nil, err
		}
		lib = v.ToObject(vm)
		out, err := loaded(rt, vm, lib, root, filepath.Base(name))
		if err != nil {
			return nil, err
		}
		return out.String(), nil
	}
	start = time.Now()
	ir, err := call(rt, 2*time.Second, load)
	loading := time.Since(start)
	if err != nil {
		if x, ok := err.(*goja.Exception); ok {
			fmt.Println(x.Value())
			if m := place.FindStringSubmatch(x.String()); m != nil && !strings.Contains(x.Value().String(), "\n  at ") {
				fmt.Println("  at " + m[1])
			}
		} else {
			fmt.Println(err)
		}
		os.Exit(1)
	}
	if len(os.Args) < 3 {
		fmt.Println(ir)
		return
	}
	es := entries(os.Args[2])
	texts := map[string][]text{}
	k := must(config.Load(os.Args[2]))
	for _, c := range project.New(k, must(repo.New(k))).Work().Collections {
		for _, t := range c.Texts {
			texts[c.Name] = append(texts[c.Name], text{t.Path, t.Title, t.About, t.Date, t.Words})
		}
	}
	what, words := os.Args[3], os.Args[4:]
	if what == "times" {
		n := 1
		fmt.Sscan(words[0], &n)
		real := es
		for i := 1; i < n; i++ {
			es = append(es, real...)
		}
	}
	b := must(json.Marshal(map[string]any{"tickets": es, "texts": texts, "today": "2026-12-31",
		"symbols": symbols(k, ir.(string))}))
	start = time.Now()
	must(ask(rt, lib, 5*time.Second, "_give", string(b)))
	gave := time.Since(start)
	start = time.Now()
	out := ""
	switch what {
	case "folders", "times":
		out = must(ask(rt, lib, 5*time.Second, "_folders"))
	case "page":
		out = must(ask(rt, lib, time.Second, "_page", append(words, "")[0], append(words, "", "")[1]))
	case "card":
		to := map[string]any{"kind": words[0], "id": words[1]}
		if words[0] == "text" {
			for _, t := range project.New(k, must(repo.New(k))).Work().Tickets {
				for _, d := range t.Docs {
					if d.Path == words[1] {
						to["thing"] = map[string]any{"path": d.Path, "title": d.Title, "about": d.About, "words": d.Words, "ticket": t.ID}
					}
				}
			}
		}
		out = must(ask(rt, lib, time.Second, "_card", string(must(json.Marshal(to)))))
	case "view":
		out = must(ask(rt, lib, time.Second, "_view", document(os.Args[2], words[0], ir.(string))))
	case "labels":
		r := must(repo.New(k))
		w := project.New(k, r).Work()
		start = time.Now()
		given := labelled(r, w, ir.(string))
		read := time.Since(start)
		start = time.Now()
		out = must(ask(rt, lib, time.Second, "_labels", given))
		fmt.Fprintf(os.Stderr, "%d files, read in %v\n", strings.Count(given, `"rule":`), read.Round(10*time.Microsecond))
	case "links":
		out = must(ask(rt, lib, time.Second, "_links", matches(ir.(string), string(must(os.ReadFile(words[0]))))))
	}
	took := time.Since(start)
	if what != "times" {
		fmt.Println(out)
	}
	fmt.Fprintf(os.Stderr, "%d tickets, %d bytes; runtime %v, load %v, give %v, %s %v\n", len(es), len(b),
		opened.Round(10*time.Microsecond), loading.Round(10*time.Microsecond), gave.Round(10*time.Microsecond), what, took.Round(10*time.Microsecond))
}

type symbol struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	Path string `json:"path"`
	Line int    `json:"line"`
}

// symbols reads in the data which queries need them, and looks up only those.
func symbols(k *config.Config, ir string) map[string][]symbol {
	var d struct{ Queries []struct{ From string } }
	if err := json.Unmarshal([]byte(ir), &d); err != nil {
		panic(err)
	}
	out := map[string][]symbol{}
	for _, q := range d.Queries {
		files, ok := strings.CutPrefix(q.From, "symbols ")
		if !ok || out[files] != nil {
			continue
		}
		r := must(repo.New(k))
		n := names.New(k, r)
		for _, p := range r.Files("") {
			if ok, _ := doublestar.Match(files, p); ok {
				for _, b := range n.Of("").File(p).Outline {
					out[files] = append(out[files], symbol{b.ID, b.Name, b.Kind, b.Path, b.Line})
				}
			}
		}
		n.Close()
	}
	return out
}

type section struct {
	Title string `json:"title"`
	Level int    `json:"level"`
	Line  int    `json:"line"`
	End   int    `json:"end"`
	Text  string `json:"text"`
	Words int    `json:"words"`
}

// document gives what a view needs: the lines between --- at the top, and the sections.
func document(root, path, ir string) string {
	var d struct {
		Views []struct {
			Name  string
			Files []string
		}
	}
	if err := json.Unmarshal([]byte(ir), &d); err != nil {
		panic(err)
	}
	name := ""
	for _, v := range d.Views {
		for _, p := range v.Files {
			if ok, _ := doublestar.Match(p, path); ok && name == "" {
				name = v.Name
			}
		}
	}
	if name == "" {
		fmt.Println("no view fits", path)
		os.Exit(1)
	}
	lines := strings.Split(string(must(os.ReadFile(filepath.Join(root, path)))), "\n")
	front, at := frontOf(lines)
	code, all := false, []section{}
	for i := at; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "```") {
			code = !code
		}
		mark, title, ok := strings.Cut(lines[i], " ")
		if n := len(mark); !code && ok && n > 0 && n < 5 && strings.Trim(mark, "#") == "" {
			all = append(all, section{Title: title, Level: n, Line: i + 1})
		}
	}
	for i := range all {
		s := &all[i]
		s.End = len(lines)
		for _, next := range all[i+1:] {
			if next.Level <= s.Level {
				s.End = next.Line - 1
				break
			}
		}
		s.Text = strings.TrimSpace(strings.Join(lines[s.Line:s.End], "\n"))
		s.Words = len(strings.Fields(s.Text))
	}
	return string(must(json.Marshal(map[string]any{"name": name, "path": path, "front": front, "sections": all})))
}

// frontOf reads what stands between the two --- lines, and says where it ends.
func frontOf(lines []string) (map[string]string, int) {
	front, at := map[string]string{}, 0
	if lines[0] == "---" {
		for at = 1; at < len(lines) && lines[at] != "---"; at++ {
			if k, v, ok := strings.Cut(lines[at], ": "); ok && k == strings.TrimSpace(k) {
				front[k] = strings.Trim(v, `"'`)
			}
		}
	}
	return front, at
}

type listed struct {
	Rule   int               `json:"rule"`
	Path   string            `json:"path"`
	Name   string            `json:"name"`
	Title  string            `json:"title"`
	Front  map[string]string `json:"front"`
	Ticket string            `json:"ticket"`
}

var h1 = regexp.MustCompile(`(?m)^# (.+)$`)

// labelled gives the files for which the sidebar has a rule, each with what a label can need.
func labelled(r *repo.Repo, w project.Work, ir string) string {
	var d struct {
		Sidebar struct{ Files []struct{ Pattern string } }
	}
	if err := json.Unmarshal([]byte(ir), &d); err != nil {
		panic(err)
	}
	out := []listed{}
	for _, p := range r.Files("") {
		for i, f := range d.Sidebar.Files {
			if ok, _ := doublestar.Match(f.Pattern, p); !ok {
				continue
			}
			x := listed{Rule: i, Path: p, Name: path.Base(p), Front: map[string]string{}}
			if path.Ext(p) == ".md" {
				s := r.Read(p, "")
				x.Front, _ = frontOf(strings.Split(s, "\n"))
				if x.Title = x.Front["Title"]; x.Title == "" {
					if m := h1.FindStringSubmatch(s); m != nil {
						x.Title = m[1]
					}
				}
			}
			for _, t := range w.Tickets {
				if strings.HasPrefix(p, t.Base) {
					x.Ticket = t.ID
				}
			}
			out = append(out, x)
			break
		}
	}
	return string(must(json.Marshal(out)))
}

type matched struct {
	Name    string     `json:"name"`
	Matches [][]string `json:"matches"`
}

// matches searches with Go's patterns, which take time in proportion to the text.
func matches(ir, text string) string {
	var d struct {
		Links []struct {
			Name  string
			Match struct{ Source, Flags string }
		}
	}
	if err := json.Unmarshal([]byte(ir), &d); err != nil {
		panic(err)
	}
	out := []matched{}
	for _, l := range d.Links {
		p, err := regexp.Compile(map[bool]string{true: "(?i)"}[strings.Contains(l.Match.Flags, "i")] + l.Match.Source)
		if err != nil {
			fmt.Printf("link %q: %v\n", l.Name, err)
			os.Exit(1)
		}
		m, seen := matched{l.Name, [][]string{}}, map[string]bool{}
		for _, x := range p.FindAllStringSubmatch(text, -1) {
			if !seen[x[0]] {
				seen[x[0]] = true
				m.Matches = append(m.Matches, x)
			}
		}
		out = append(out, m)
	}
	return string(must(json.Marshal(out)))
}

type text struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	About string `json:"about"`
	Date  string `json:"date"`
	Words int    `json:"words"`
}
