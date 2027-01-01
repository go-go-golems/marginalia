package script

import (
	"context"
	"path/filepath"

	"github.com/dop251/goja"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
)

// Program is a script that a person starts, with marginalia run. It has one module more
// than a description, and may take as long as it wants.
type Program struct {
	rules *rules
	file  string
	host  *goja.Object // what grammar.js gives
	site  *Script      // that it has described itself, or nil
	stamp string       // of the files from which the runtime has its entries
}

// Module is one that only a program can load. Source is the body of a function that gets
// host and go, and gives an object with the module and with global names.
type Module struct {
	Name   string
	Source string
	Go     map[string]any
}

// NewProgram takes a file below root. If text is not nil, the file is not on the disk.
func NewProgram(root, file string, text []byte) (*Program, error) {
	from := &origin{root: root, read: map[string]string{}}
	if text != nil {
		from.given = map[string][]byte{file: text}
	}
	r, err := open(from)
	if err != nil {
		return nil, err
	}
	return &Program{rules: r, file: filepath.ToSlash(file)}, nil
}

func (p *Program) Close() { p.rules.close() }

// Run runs the file once, to its end.
func (p *Program) Run(ctx context.Context, m Module) error {
	return p.Do(ctx, func(vm *goja.Runtime) error {
		var err error
		if p.host, err = p.rules.prepare(vm); err != nil {
			return err
		}
		own, err := ours(vm, "live.js", m.Source, "host, go", p.host, vm.ToValue(m.Go))
		if err != nil {
			return err
		}
		p.rules.modules = map[string]goja.Value{m.Name: own.Get("module")}
		globals := own.Get("globals").ToObject(vm)
		for _, k := range globals.Keys() {
			if err := vm.Set(k, globals.Get(k)); err != nil {
				return err
			}
		}
		if _, err := call(p.host, "speaks", vm.ToValue(p.file)); err != nil {
			return err
		}
		_, err = p.rules.runtime.Require.Require("./" + p.file)
		return err
	})
}

const stopped = "it was stopped"

// Do runs f where the runtime may be used. When the context ends, the script stops.
//
// The rules of its own site run in the same runtime, and who asks them takes the lock of the
// site first. Do keeps the same order. What f calls can then use the site, with Context.
func (p *Program) Do(ctx context.Context, f func(vm *goja.Runtime) error) error {
	asks := context.WithoutCancel(ctx)
	if p.site != nil {
		p.site.mu.Lock()
		defer p.site.mu.Unlock()
		asks = context.WithValue(asks, held{}, p.site)
	}
	r := p.rules
	_, err := r.runtime.Owner.Call(asks, "program", func(turn context.Context, vm *goja.Runtime) (any, error) {
		now, end := context.WithCancel(turn)
		defer end()
		r.program = now
		defer func() { r.program = nil }()
		defer context.AfterFunc(ctx, func() {
			end()
			vm.Interrupt(stopped)
		})()
		return nil, f(vm)
	})
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return explained(err)
}

// Context is for the functions of a module while the program runs. Those that wait have to
// end with it, because a script cannot be stopped while it is in Go.
func (p *Program) Context() context.Context { return p.rules.program }

// held is a site whose lock the caller has already.
type held struct{}

func (s *Script) lock(ctx context.Context) func() {
	if ctx.Value(held{}) == s {
		return func() {}
	}
	s.mu.Lock()
	return s.mu.Unlock
}

// Site makes a description from what site(…) has given in this program. It has to be called
// from a function of the module. The program can have one, and its rules live as long as it.
func (p *Program) Site(vm *goja.Runtime, root string, site goja.Value) (*config.Config, *Script, error) {
	r := p.rules
	said, err := call(p.host, "done", vm.NewArray(vm.NewArray(p.file, site)), vm.ToValue(false), vm.ToValue(filepath.Base(root)))
	if err != nil {
		return nil, nil, err
	}
	c, err := r.described(root, p.file, said.String())
	if err != nil {
		return nil, nil, err
	}
	p.site = &Script{rules: r, from: r.from, fixed: true}
	return c, p.site, nil
}

// Give hands the entries of a repository to the queries of this program, if they have
// changed. Like Site, it has to be called from a function of the module. own is the script of the
// repository, or nil: what its rules find is there for the program, too.
func (p *Program) Give(vm *goja.Runtime, stamp string, r *repo.Repo, w *project.Project, n *names.Names, own *Script) error {
	p.rules.attach(r, w, n)
	p.rules.theirs = own
	if stamp == p.stamp {
		return nil
	}
	all, err := asJSON(worldOf(w.Work()))
	if err != nil {
		return err
	}
	if _, err := call(p.rules.answers, "give", vm.ToValue(all)); err != nil {
		return err
	}
	p.stamp = stamp
	return nil
}
