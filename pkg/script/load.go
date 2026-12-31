package script

import (
	_ "embed"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/dop251/goja"
	"github.com/dop251/goja_nodejs/require"
	"github.com/evanw/esbuild/pkg/api"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/go-go-goja/pkg/tsscript"
	"github.com/pkg/errors"
)

//go:embed grammar.js
var grammar string

//go:embed run.js
var answers string

const module = "marginalia" // what a script writes in require("…")

// open makes a runtime that has our module and nothing else: no files, no network, no
// programs, no timers.
func open(root string) (*Script, error) {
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
	return &Script{runtime: rt}, errors.Wrap(err, "the runtime for scripts")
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
func (s *Script) run(vm *goja.Runtime, files []string, folder bool, title string) (goja.Value, error) {
	vm.SetMaxCallStackSize(depth)
	exports := vm.NewObject()
	host, err := ours(vm, "grammar.js", grammar, "exports", exports)
	if err != nil {
		return nil, err
	}
	if s.answers, err = ours(vm, "run.js", answers, "host", host); err != nil {
		return nil, err
	}
	if err := vm.Set("require", s.require(vm, host, exports)); err != nil {
		return nil, err
	}
	all := []any{}
	for _, f := range files {
		if _, err := call(host, "speaks", vm.ToValue(f)); err != nil {
			return nil, err
		}
		v, err := s.runtime.Require.Require("./" + f)
		if err != nil {
			return nil, err
		}
		all = append(all, vm.NewArray(f, v))
	}
	return call(host, "done", vm.NewArray(all...), vm.ToValue(folder), vm.ToValue(title))
}

// require gives our module, or a file of the repository. Its mistakes are those of the
// line that calls it.
func (s *Script) require(vm *goja.Runtime, host, exports *goja.Object) func(goja.FunctionCall) goja.Value {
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
		v, err := s.runtime.Require.Require(n)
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

// explained is a message with one place in it: that of the script, not ours.
func explained(err error) error {
	x, stop := (*goja.Exception)(nil), (*goja.InterruptedError)(nil)
	switch {
	case errors.As(err, &stop):
		return errors.New(stop.Value().(string) + at(stop.String()))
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
