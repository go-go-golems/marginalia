//go:build ignore

// The direct half of the spike: a script that reads and answers comments.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/config"
)

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return v
}

func main() {
	ctx := context.Background()
	c := must(config.Load(os.Args[2]))
	store := must(comments.Open(ctx, c.Path(c.Data)))
	defer func() { _ = store.Close() }()
	waiting := func() []comments.Thread {
		out := []comments.Thread{}
		for _, t := range must(store.Threads(ctx, comments.Comment)) {
			if t.Waiting {
				out = append(out, t)
			}
		}
		return out
	}
	load := func(vm *goja.Runtime, m *goja.Object) {
		wrap := func(t comments.Thread) goja.Value {
			o, last := vm.NewObject(), t.Messages[len(t.Messages)-1]
			_ = o.Set("id", t.ID)
			// A pointer would become an object: c.line === 2 is then never true.
			if t.Path != nil {
				_ = o.Set("path", *t.Path)
			}
			if t.Line != nil {
				_ = o.Set("line", *t.Line)
			}
			_ = o.Set("text", last.Text)
			_ = o.Set("reply", func(s string) {
				if err := store.Say(ctx, t.ID, comments.Draft{Text: s, Author: "claude"}); err != nil {
					panic(vm.NewGoError(err))
				}
			})
			return o
		}
		all := func(ts []comments.Thread) goja.Value {
			vs := []any{}
			for _, t := range ts {
				vs = append(vs, wrap(t))
			}
			return vm.NewArray(vs...)
		}
		talk := vm.NewObject()
		_ = talk.Set("waiting", func() goja.Value { return all(waiting()) })
		_ = talk.Set("wait", func() goja.Value {
			for {
				if ts := waiting(); len(ts) > 0 {
					return all(ts)
				}
				time.Sleep(time.Second)
			}
		})
		_ = m.Get("exports").ToObject(vm).Set("open", func() goja.Value {
			o := vm.NewObject()
			_ = o.Set("comments", talk)
			_ = o.Set("doing", func(ts ...string) { _ = store.SetDoing(ts) })
			return o
		})
	}
	f := must(engine.NewRuntimeFactoryBuilder(engine.WithImplicitDefaultRegistryModules(false)).
		WithModules(engine.NativeModuleRegistrar{ModuleName: "marginalia/live", Loader: load}).Build())
	rt := must(f.NewRuntime())
	defer func() { _ = rt.Close(ctx) }()
	src := string(must(os.ReadFile(os.Args[1])))
	limited, stop := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer stop()
	start := time.Now()
	_, err := rt.Owner.Call(limited, "script", func(_ context.Context, vm *goja.Runtime) (any, error) {
		return vm.RunScript(os.Args[1], src)
	})
	fmt.Println("ended after", time.Since(start).Round(time.Millisecond), "error:", err)
	os.Exit(0) // a pattern may still be running
}
