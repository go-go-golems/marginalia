package script

import (
	"context"
	_ "embed"
	"encoding/json"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/pkg/errors"
)

//go:embed grammar.js
var grammar string

//go:embed run.js
var answers string

const (
	module   = "marginalia" // what a script writes in require("…")
	LiveName = module + "/live"
)

// rules is a runtime in which the files have run, and what they have described.
type rules struct {
	runtime *engine.Runtime
	answers *goja.Object // what run.js gives
	from    *origin
	modules map[string]goja.Value // that only a program has
	timer   *timer                // of the call that runs now; nil if it has no limit
	names   *names.Names          // of the source; nil until Attach, as the next two
	project *project.Project
	theirs  *Script // of a program: the rules of its repository, or nil
	repo    *repo.Repo
	program context.Context // of the program that runs now, or nil
	unasked bool            // they are those of a pack that nobody has asked for
	asked   bool            // whether a rule wants to know them: then its answers depend on them
	description
}

// description is what grammar.js gives. The functions stay in the runtime.
type description struct {
	Settings json.RawMessage `json:"settings"`
	Lists    []struct {
		Of   string `json:"of"` // tickets or collection
		Name string `json:"name"`
	} `json:"lists"`
	Chooses bool `json:"chooses"` // whether a rule says what words mean
	// what has an explanation, such as "page Security"
	Docs []struct {
		Of string `json:"of"`
	} `json:"docs"`
	// the patterns for which symbols(…) is asked
	Symbols []struct {
		Files string `json:"files"`
		At    string `json:"at"`
	} `json:"symbols"`
	Pages []pageRule  `json:"pages"`
	Links []*linkRule `json:"links"`
	Views []viewRule  `json:"views"`
	Cards []struct {
		Name string `json:"name"`
	} `json:"cards"`
	Searches []Search `json:"searches"`
	Fields   []struct {
		Name string `json:"name"`
		Of   string `json:"of"`
	} `json:"fields"`
	Records []struct {
		Name  string          `json:"name"`
		Files config.Patterns `json:"files"`
		At    string          `json:"at"`
	} `json:"records"`
	Packs   []Used `json:"packs"`
	Sidebar []struct {
		Files string `json:"files"`
		At    string `json:"at"` // the line where it stands
	} `json:"sidebar"`
}

// Used is a pack that counts below what the repository says itself.
type Used struct {
	Name     string   `json:"name"`
	Parts    []string `json:"parts"`
	Replaced []string `json:"replaced"` // its words that do not count, and where the others stand
}

type pageRule struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	At      string `json:"at"`
}

// check finds mistakes that the grammar cannot see.
func (d *description) check(c *config.Config) error {
	for _, p := range d.Pages {
		if why := c.Taken(p.Address); why != "" {
			return errors.Errorf("page %q cannot have the address %q: %s\n  at %s", p.Name, p.Address, why, p.At)
		}
	}
	for _, l := range d.Links {
		if len(l.Within) > 0 && !l.Within.Valid() {
			return errors.Errorf("link %q: %q is not a pattern for files\n  at %s", l.Name, l.Within, l.At)
		}
		if err := l.prepare(); err != nil {
			return errors.Errorf("link %q: %s\n  at %s", l.Name, err, l.At)
		}
	}
	for _, q := range d.Symbols {
		if !doublestar.ValidatePattern(q.Files) {
			return errors.Errorf("symbols: %q is not a pattern for files\n  at %s", q.Files, q.At)
		}
	}
	for _, r := range d.Records {
		if !r.Files.Valid() {
			return errors.Errorf("records %q: %q is not a pattern for files\n  at %s", r.Name, r.Files, r.At)
		}
	}
	for _, v := range d.Views {
		if !v.Files.Valid() {
			return errors.Errorf("view %q: %q is not a pattern for files\n  at %s", v.Name, v.Files, v.At)
		}
	}
	for _, r := range d.Sidebar {
		if !doublestar.ValidatePattern(r.Files) {
			return errors.Errorf("sidebar: %q is not a pattern for files\n  at %s", r.Files, r.At)
		}
	}
	return nil
}

// describe runs the files, and gives the settings among what they say.
func (r *rules) describe(ctx context.Context, name string, files []string) (*config.Config, error) {
	said, err := r.call(ctx, limit, func(vm *goja.Runtime) (goja.Value, error) {
		return r.run(vm, files, name == FolderName, filepath.Base(r.from.root))
	})
	if err != nil {
		return nil, errors.Wrap(err, name)
	}
	return r.described(r.from.root, name, said)
}

// describePacks takes the rules of these packs for a repository that has settings already.
func (r *rules) describePacks(ctx context.Context, c *config.Config, names []string) error {
	collections := []any{}
	for _, k := range c.Collections {
		collections = append(collections, k.Name)
	}
	said, err := r.call(ctx, limit, func(vm *goja.Runtime) (goja.Value, error) {
		host, err := r.prepare(vm)
		if err != nil {
			return nil, err
		}
		all := []any{}
		for _, n := range names {
			p, err := r.pack(vm, n)
			if err != nil {
				return nil, err
			}
			all = append(all, p)
		}
		taken := func(address string) bool { return c.Taken(address) != "" }
		return call(host, "packed", vm.NewArray(all...), vm.NewArray(collections...), vm.ToValue(filepath.Base(c.Root)), vm.ToValue(taken))
	})
	if err == nil {
		err = json.Unmarshal([]byte(said), &r.description)
	}
	if err == nil {
		err = r.check(c)
	}
	if c.From != "" { // no script says the same
		r.Settings = json.RawMessage(config.Name)
	}
	return errors.Wrap(err, "packs")
}

// described reads what the grammar has made of a site.
func (r *rules) described(root, name, said string) (*config.Config, error) {
	if err := json.Unmarshal([]byte(said), &r.description); err != nil {
		return nil, errors.Wrap(err, name)
	}
	c, err := config.Read(root, name, r.Settings)
	if err != nil {
		return nil, err
	}
	return c, errors.Wrap(r.check(c), name)
}

// open makes a runtime that has our module and nothing else: no files, no network, no
// programs, no timers.
func open(from *origin) (*rules, error) {
	f, err := engine.NewRuntimeFactoryBuilder(
		engine.WithImplicitDefaultRegistryModules(false),
		engine.WithDataOnlyDefaultRegistryModules(false),
		engine.WithoutDefaultGlobals(engine.DefaultGlobals()...),
		engine.WithRequireOptions(
			require.WithLoader(func(p string) ([]byte, error) { return from.source(p) }),
			// the usual one follows links on the disk, from where the program was started
			require.WithPathResolver(func(base, p string) string { return path.Join(base, p) })),
	).Build()
	if err != nil {
		return nil, errors.Wrap(err, "the runtime for scripts")
	}
	rt, err := f.NewRuntime()
	return &rules{runtime: rt, from: from}, errors.Wrap(err, "the runtime for scripts")
}

func (r *rules) close() {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	if err := r.runtime.Close(ctx); err != nil {
		log.Warn().Err(err).Msg("the script did not end")
	}
}

// call runs f where the runtime may be used, one call after the other. The time that it
// waits for its turn does not count for the limit. It goes on when the one who asked has
// gone: others get the result, too.
func (r *rules) call(ctx context.Context, d time.Duration, f func(vm *goja.Runtime) (goja.Value, error)) (string, error) {
	v, err := r.runtime.Owner.Call(context.WithoutCancel(ctx), "script", func(_ context.Context, vm *goja.Runtime) (any, error) {
		defer r.within(vm, d)()
		v, err := f(vm)
		if err != nil {
			return "", err
		}
		return v.String(), nil
	})
	if err != nil {
		return "", explained(err)
	}
	return v.(string), nil
}

// within begins a limit of time, and gives a function that ends it.
func (r *rules) within(vm *goja.Runtime, d time.Duration) func() {
	before := r.timer
	r.timer = limited(vm, d)
	return func() {
		r.timer.end()
		r.timer = before
		if r.ends() { // end has taken this away, too
			vm.Interrupt(stopped)
		}
	}
}

// ends says whether the program was told to stop.
func (r *rules) ends() bool { return r.program != nil && r.program.Err() != nil }

func asJSON(x any) (string, error) {
	b, err := json.Marshal(x)
	return string(b), err
}

// ask gives a question to run.js, and reads its answer. A mistake in a rule is an error.
func (r *rules) ask(ctx context.Context, d time.Duration, name string, in, out any) error {
	question, err := asJSON(in)
	if err != nil {
		return err
	}
	said, err := r.call(ctx, d, func(vm *goja.Runtime) (goja.Value, error) {
		return call(r.answers, name, vm.ToValue(question))
	})
	if err != nil {
		return err
	}
	var wrong struct {
		Error string `json:"error"`
	}
	if strings.HasPrefix(said, `{"error":`) && json.Unmarshal([]byte(said), &wrong) == nil {
		return errors.New(wrong.Error)
	}
	if out == nil {
		return nil
	}
	return errors.Wrap(json.Unmarshal([]byte(said), out), name)
}

// a timer stops the script after a time.
type timer struct {
	vm   *goja.Runtime
	mu   sync.Mutex
	over bool
	left time.Duration
	at   time.Time // since then it runs
	t    *time.Timer
}

func limited(vm *goja.Runtime, d time.Duration) *timer {
	t := &timer{vm: vm, left: d, at: time.Now()}
	t.t = time.AfterFunc(d, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		if !t.over { // it may fire just when the script has ended, and must not stop the next one
			vm.Interrupt("it took longer than " + d.String())
		}
	})
	return t
}

// without does something that is not the fault of the script: its time does not count.
func (t *timer) without(f func()) {
	if t != nil && t.t.Stop() {
		t.left -= time.Since(t.at)
		defer func() {
			t.at = time.Now()
			t.t.Reset(t.left)
		}()
	}
	f()
}

func (t *timer) end() {
	t.t.Stop()
	t.mu.Lock()
	t.over = true
	t.mu.Unlock()
	t.vm.ClearInterrupt()
}

// ours runs one of our two files: the body of a function that gives an object.
func ours(vm *goja.Runtime, name, text, args string, with ...goja.Value) (*goja.Object, error) {
	p, err := goja.Compile(module+"/"+name, "(function("+args+"){"+text+"\n})", false)
	if err != nil {
		return nil, err
	}
	v, err := vm.RunProgram(p)
	if err != nil {
		return nil, err
	}
	f, _ := goja.AssertFunction(v)
	if v, err = f(goja.Undefined(), with...); err != nil {
		return nil, err
	}
	return v.ToObject(vm), nil
}

func call(o *goja.Object, name string, args ...goja.Value) (goja.Value, error) {
	f, ok := goja.AssertFunction(o.Get(name))
	if !ok {
		return nil, errors.Errorf("there is no function %s", name)
	}
	return f(goja.Undefined(), args...)
}

// prepare loads our own files, and gives what grammar.js has for the program.
func (r *rules) prepare(vm *goja.Runtime) (*goja.Object, error) {
	vm.SetMaxCallStackSize(depth)
	host, err := ours(vm, "grammar.js", grammar, "exports", vm.NewObject())
	if err != nil {
		return nil, err
	}
	for name, f := range map[string]any{"symbols": r.symbols, "documents": r.documents, "matching": r.matching, "front": r.front,
		"text": r.text, "others": r.others, "theirs": r.found, "sections": r.sections, "apart": func(f goja.Callable) (string, error) { return r.apart(vm, f) }} {
		if err := host.Set(name, f); err != nil {
			return nil, err
		}
	}
	if r.answers, err = ours(vm, "run.js", answers, "host", host); err != nil {
		return nil, err
	}
	return host, vm.Set("require", r.require(vm, host))
}

// run gives what the files describe, as JSON.
func (r *rules) run(vm *goja.Runtime, files []string, folder bool, title string) (goja.Value, error) {
	host, err := r.prepare(vm)
	if err != nil {
		return nil, err
	}
	all := []any{}
	for _, f := range files {
		if _, err := call(host, "speaks", vm.ToValue(f)); err != nil {
			return nil, err
		}
		v, err := r.runtime.Require.Require("./" + f)
		if err != nil {
			return nil, err
		}
		all = append(all, vm.NewArray(f, v))
	}
	return call(host, "done", vm.NewArray(all...), vm.ToValue(folder), vm.ToValue(title))
}

// require gives our module, or a file of the repository. Its mistakes are those of the
// line that calls it.
func (r *rules) require(vm *goja.Runtime, host *goja.Object) func(goja.FunctionCall) goja.Value {
	wrong := func(format string, args ...any) goja.Value {
		_, err := call(host, "fail", vm.ToValue(errors.Errorf(format, args...).Error()))
		panic(thrown(err))
	}
	return func(c goja.FunctionCall) goja.Value {
		n := c.Argument(0).String()
		if n == module {
			return host.Get("module")
		}
		if m, ok := r.modules[n]; ok {
			return m
		}
		if p, ok := strings.CutPrefix(n, module+"/"); ok && slices.Contains(PackNames(), p) {
			v, err := r.pack(vm, p)
			if err != nil {
				panic(thrown(err))
			}
			return v
		}
		if n == LiveName {
			return wrong("%q is only for a script that a person starts: marginalia run FILE", n)
		}
		if !strings.HasPrefix(n, "./") && !strings.HasPrefix(n, "../") {
			return wrong("there is no module %q here: a script can load %q, %q and files of the repository, such as %q", n, module, module+"/docmgr", "./lib/months.js")
		}
		v, err := r.runtime.Require.Require(n)
		if errors.Is(err, require.InvalidModuleError) {
			return wrong("there is no file %q", n)
		}
		if x := (*goja.Exception)(nil); errors.As(err, &x) {
			panic(x.Value())
		}
		if err != nil {
			return wrong("%s", err)
		}
		if v, err = call(host, "given", v, vm.ToValue(n)); err != nil {
			panic(thrown(err))
		}
		return v
	}
}

// thrown is what has to go through a function in Go, so that the script sees its own
// mistake again.
func thrown(err error) any {
	if x := (*goja.Exception)(nil); errors.As(err, &x) {
		return x.Value()
	}
	return err
}

var line = regexp.MustCompile(`\bat (?:\S+ \()?((?:[^\s(]+/)*[^\s(/]+\.js:\d+):`)

// slow is a script that was stopped.
type slow struct{ error }

// explained is a message with one place in it: that of the script, not ours.
func explained(err error) error {
	x, stop := (*goja.Exception)(nil), (*goja.InterruptedError)(nil)
	switch {
	case errors.As(err, &stop):
		return slow{errors.New(stop.Value().(string) + at(stop.String()))}
	case errors.As(err, &x):
		what := strings.TrimPrefix(strings.TrimPrefix(x.Value().String(), "GoError: "), "Misuse: ")
		if strings.Contains(what, "\n  at ") {
			return errors.New(what)
		}
		return errors.New(what + at(x.String()))
	}
	return err
}

func at(stack string) string {
	for _, m := range line.FindAllStringSubmatch(stack, -1) {
		if !strings.HasPrefix(m[1], module+"/") {
			return "\n  at " + strings.TrimPrefix(m[1], "/")
		}
	}
	return ""
}
