package script

import (
	"context"
	_ "embed"
	"encoding/json"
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

	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/evanw/esbuild/pkg/api"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/go-go-goja/pkg/tsscript"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/pkg/errors"
)

//go:embed grammar.js
var grammar string

//go:embed run.js
var answers string

const module = "marginalia" // what a script writes in require("…")

// rules is a runtime in which the files have run, and what they have described.
type rules struct {
	runtime *engine.Runtime
	answers *goja.Object // what run.js gives
	description
}

// description is what grammar.js gives. The functions stay in the runtime.
type description struct {
	Settings json.RawMessage `json:"settings"`
	Lists    []struct {
		Of   string `json:"of"` // tickets or collection
		Name string `json:"name"`
	} `json:"lists"`
	Sidebar []struct {
		Files string `json:"files"`
		At    string `json:"at"` // the line where it stands
	} `json:"sidebar"`
}

// check finds mistakes that the grammar cannot see.
func (d *description) check() error {
	for _, r := range d.Sidebar {
		if !doublestar.ValidatePattern(r.Files) {
			return errors.Errorf("sidebar: %q is not a pattern for files\n  at %s", r.Files, r.At)
		}
	}
	return nil
}

// newRules runs the files of the repository at root that describe it.
func newRules(ctx context.Context, root, name string) (*rules, *config.Config, error) {
	files, err := parts(root, name)
	if err != nil {
		return nil, nil, err
	}
	r, err := open(root)
	if err != nil {
		return nil, nil, err
	}
	c, err := r.describe(ctx, root, name, files)
	if err != nil {
		r.close()
		return nil, nil, err
	}
	return r, c, nil
}

func (r *rules) describe(ctx context.Context, root, name string, files []string) (*config.Config, error) {
	said, err := r.call(ctx, limit, func(vm *goja.Runtime) (goja.Value, error) {
		return r.run(vm, files, name == FolderName, filepath.Base(root))
	})
	if err == nil {
		err = json.Unmarshal([]byte(said), &r.description)
	}
	if err == nil {
		err = r.check()
	}
	if err != nil {
		return nil, errors.Wrap(err, name)
	}
	return config.Read(root, name, r.Settings)
}

// open makes a runtime that has our module and nothing else: no files, no network, no
// programs, no timers.
func open(root string) (*rules, error) {
	f, err := engine.NewRuntimeFactoryBuilder(
		engine.WithImplicitDefaultRegistryModules(false),
		engine.WithDataOnlyDefaultRegistryModules(false),
		engine.WithoutDefaultGlobals(engine.DefaultGlobals()...),
		engine.WithRequireOptions(
			require.WithLoader(func(p string) ([]byte, error) { return source(root, p) }),
			// the usual one follows links on the disk, from where the program was started
			require.WithPathResolver(func(base, p string) string { return path.Join(base, p) })),
	).Build()
	if err != nil {
		return nil, errors.Wrap(err, "the runtime for scripts")
	}
	rt, err := f.NewRuntime()
	return &rules{runtime: rt}, errors.Wrap(err, "the runtime for scripts")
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
		defer limited(vm, d)()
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

// ask gives a question to run.js, and reads its answer. A mistake in a rule is an error.
func (r *rules) ask(ctx context.Context, d time.Duration, name string, in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	said, err := r.call(ctx, d, func(vm *goja.Runtime) (goja.Value, error) {
		return call(r.answers, name, vm.ToValue(string(b)))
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

// limited stops the script after a time, unless the function that it gives is called
// before.
func limited(vm *goja.Runtime, d time.Duration) func() {
	var mu sync.Mutex
	over := false
	t := time.AfterFunc(d, func() {
		mu.Lock()
		defer mu.Unlock()
		if !over { // it may fire just when the script has ended, and must not stop the next one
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

// parts are the files that describe the repository: one, or all that lie directly in
// the folder, in the order of their names.
func parts(root, name string) ([]string, error) {
	if name != FolderName {
		return []string{name}, nil
	}
	all, err := os.ReadDir(filepath.Join(root, name))
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, e := range all {
		if !e.IsDir() && path.Ext(e.Name()) == ".js" {
			out = append(out, name+"/"+e.Name())
		}
	}
	if len(out) == 0 {
		return nil, errors.Errorf("there is no .js file in %s", name)
	}
	return out, nil
}

// source reads a file of the repository, and only of that. import and export become
// require and exports, with a table of the original lines for the messages.
func source(root, p string) ([]byte, error) {
	f, err := os.OpenInRoot(root, p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, require.ModuleFileDoesNotExistError
	}
	if err != nil {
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
	out, err := tsscript.TransformSource(tsscript.Source{Path: path.Base(p), Contents: b},
		tsscript.Options{Target: api.ESNext, Format: api.FormatCommonJS, Sourcemap: api.SourceMapInline})
	if err != nil { // it knows only the last part of the path
		return nil, errors.New(strings.Replace(err.Error(), "typescript transform failed: "+path.Base(p), p, 1))
	}
	return out.Code, nil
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

// run loads the grammar and then the files, and gives what they describe, as JSON.
func (r *rules) run(vm *goja.Runtime, files []string, folder bool, title string) (goja.Value, error) {
	vm.SetMaxCallStackSize(depth)
	exports := vm.NewObject()
	host, err := ours(vm, "grammar.js", grammar, "exports", exports)
	if err != nil {
		return nil, err
	}
	if r.answers, err = ours(vm, "run.js", answers, "host", host); err != nil {
		return nil, err
	}
	if err := vm.Set("require", r.require(vm, host, exports)); err != nil {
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
func (r *rules) require(vm *goja.Runtime, host, exports *goja.Object) func(goja.FunctionCall) goja.Value {
	wrong := func(format string, args ...any) goja.Value {
		_, err := call(host, "fail", vm.ToValue(errors.Errorf(format, args...).Error()))
		panic(thrown(err))
	}
	return func(c goja.FunctionCall) goja.Value {
		n := c.Argument(0).String()
		if n == module {
			return exports
		}
		if !strings.HasPrefix(n, "./") && !strings.HasPrefix(n, "../") {
			return wrong("there is no module %q here: a script can load %q and files of the repository, such as %q", n, module, "./lib/months.js")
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
			return "\n  at " + m[1]
		}
	}
	return ""
}
