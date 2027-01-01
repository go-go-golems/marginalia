// Package live runs a script that a person starts. It can load the module
// "marginalia/live", which reads and answers comments, asks for tickets, texts and names, and
// serves the page.
//
// The functions of the module take and give JSON. live.js makes objects of it. A pointer or
// a struct of Go would be an object in the script too, but one that compares differently
// and that can change our own data.
package live

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/dop251/goja"
	"github.com/go-go-golems/marginalia/pkg/check"
	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/go-go-golems/marginalia/pkg/script"
	"github.com/go-go-golems/marginalia/pkg/search"
	"github.com/go-go-golems/marginalia/pkg/server"
	"github.com/pkg/errors"
	"golang.org/x/sync/errgroup"
)

//go:embed live.js
var source string

// Options are what a script gets from the one who starts it.
type Options struct {
	Folder   string    // in the repository that open() opens; other folders count from here
	Args     []string  // for args
	Out, Err io.Writer // for console.log and console.error
	Page     fs.FS     // the built page, for serve
}

// program is a script that runs, and the repository that it has opened.
type program struct {
	Options
	run *script.Program

	config  *config.Config // nil until open()
	repo    *repo.Repo
	project *project.Project
	store   *comments.Store
	script  *script.Script // of the repository, or what open() was given; or nil
	names   *names.Names   // nil until something asks for one
	search  *search.Search // the same

	serve *serving
	on    []goja.Callable
}

type serving struct {
	Port    int      `json:"port"`
	Network []string `json:"network"`
}

// Run runs a file to its end. If it has called on or serve, that begins then, and goes on
// until the context ends. The text of a file that is not on the disk comes as text.
func Run(ctx context.Context, file string, text []byte, o Options) error {
	root, name, err := place(file)
	if err != nil {
		return err
	}
	run, err := script.NewProgram(root, name, text)
	if err != nil {
		return err
	}
	defer run.Close()
	p := &program{Options: o, run: run}
	defer p.close()
	if err := run.Run(ctx, script.Module{Name: script.LiveName, Source: source, Go: p.functions()}); err != nil {
		return err
	}
	if p.serve == nil && len(p.on) == 0 {
		return nil
	}
	g, ctx := errgroup.WithContext(ctx)
	if p.serve != nil {
		s, err := server.New(ctx, p.config, p.repo, p.store, p.script, p.Page, p.serve.Network)
		if err != nil {
			return err
		}
		p.end()
		p.names = s.Names() // so that nobody reads the source twice
		g.Go(func() error {
			return s.Run(ctx, p.serve.Port, func() { fmt.Fprintf(p.Out, "http://127.0.0.1:%d/\n", p.serve.Port) })
		})
	}
	if len(p.on) > 0 {
		g.Go(func() error { return p.watch(ctx) })
	}
	return g.Wait()
}

// place gives the folder from which a script can load other files: its repository, or the
// folder that it lies in.
func place(file string) (string, string, error) {
	full, err := filepath.Abs(file)
	if err != nil {
		return "", "", err
	}
	root, err := config.FindRoot(filepath.Dir(full))
	if err != nil {
		root = filepath.Dir(full)
	}
	// both have to be written in the same way, also below a link
	if root, err = filepath.EvalSymlinks(root); err != nil {
		return "", "", err
	}
	folder, err := filepath.EvalSymlinks(filepath.Dir(full))
	if err != nil {
		return "", "", err
	}
	name, err := filepath.Rel(root, filepath.Join(folder, filepath.Base(full)))
	return root, name, err
}

func (p *program) end() {
	if p.names != nil {
		p.names.Close()
	}
	if p.search != nil {
		p.search.Close()
		p.search = nil // a function of on makes another one, with the names of the page
	}
}

func (p *program) close() {
	p.end()
	if p.script != nil {
		p.script.Close()
	}
	if p.store != nil {
		_ = p.store.Close()
	}
}

// watch calls the functions of on for each comment that waits, once for each new message.
func (p *program) watch(ctx context.Context) error {
	seen := map[int64]bool{}
	fresh := func(t *comments.Thread) bool { return !seen[t.Messages[len(t.Messages)-1].ID] }
	for {
		all, err := p.store.Wait(ctx, fresh)
		if err != nil {
			if ctx.Err() != nil {
				return nil //nolint:nilerr // it was stopped, and that is how it ends
			}
			return err
		}
		for i := range all {
			seen[all[i].Messages[len(all[i].Messages)-1].ID] = true
			c, err := json.Marshal(p.comment(&all[i]))
			if err != nil {
				return err
			}
			for _, f := range p.on {
				err := p.run.Do(ctx, func(vm *goja.Runtime) error {
					_, err := f(goja.Undefined(), vm.ToValue(string(c)))
					return err
				})
				if err != nil && ctx.Err() == nil { // the others still count
					fmt.Fprintf(p.Err, "on(\"comment\"), %s: %s\n", all[i].ID, err)
				}
			}
		}
	}
}

// functions are those of go in live.js.
func (p *program) functions() map[string]any {
	return map[string]any{
		"args": told(func(struct{}) (any, error) { return append([]string{}, p.Args...), nil }),
		"print": func(s string, wrong bool) {
			w := p.Out
			if wrong {
				w = p.Err
			}
			fmt.Fprintln(w, s)
		},
		"open": func(c goja.FunctionCall, vm *goja.Runtime) goja.Value {
			return vm.ToValue(told(func(q struct{ Folder string }) (any, error) { return p.open(vm, q.Folder, c.Argument(1)) })(c.Argument(0).String()))
		},
		"give": func(_ goja.FunctionCall, vm *goja.Runtime) goja.Value {
			n, _, err := p.known()
			if err == nil {
				err = p.run.Give(vm, p.repo.StampAll()+fmt.Sprint(" ", n.Version()), p.repo, p.project, n, p.script)
			}
			if err != nil {
				panic(vm.NewGoError(err))
			}
			return vm.ToValue(time.Now().Format(time.DateOnly))
		},
		"on": func(f goja.Callable) { p.on = append(p.on, f) },
		"serve": told(func(q serving) (any, error) {
			if q.Port == 0 {
				q.Port = 8767
			}
			if q.Port < 1 || q.Port > 65535 {
				return nil, errors.Errorf("%d is not a port", q.Port)
			}
			p.serve = &q
			return nil, nil
		}),
		"waiting": told(func(struct{}) (any, error) {
			all, err := p.store.Waiting(p.run.Context())
			return p.comments(all), err
		}),
		"wait":    told(p.wait),
		"all":     told(p.all),
		"comment": told(func(q onOne) (any, error) { return p.one(q.ID) }),
		"reply": told(func(q onOne) (any, error) {
			return p.after(q.ID, func() error {
				return p.store.Say(p.run.Context(), q.ID, comments.Draft{Text: q.Text, Author: comments.LLM, Ask: true})
			})
		}),
		"resolve": told(func(q onOne) (any, error) {
			return p.after(q.ID, func() error { return p.store.Resolve(p.run.Context(), q.ID, true) })
		}),
		"ask": told(p.ask),
		"doing": told(func(q struct{ Tasks []string }) (any, error) {
			return nil, p.store.SetDoing(q.Tasks)
		}),
		"find": told(func(q struct{ Text string }) (any, error) {
			n, x, err := p.known()
			if err != nil {
				return nil, err
			}
			out := []script.Symbol{}
			for _, b := range n.Find(q.Text) {
				out = append(out, script.Symbol{ID: b.ID, Name: b.Name, Kind: b.Kind, Path: b.Path, Line: b.Line, About: x.About(b.ID)})
			}
			return out, nil
		}),
		"search": told(p.find),
		"check":  told(p.check),
		"read": told(func(q struct{ Path, At string }) (any, error) {
			if q.At != "" && !p.repo.IsTag(q.At) {
				return nil, errors.Errorf("there is no tag %q", q.At)
			}
			if !p.repo.Known(q.Path, q.At) {
				return nil, errors.Errorf("there is no file %q in the repository", q.Path)
			}
			return p.repo.Read(q.Path, q.At), nil
		}),
	}
}

// told makes a function for live.js: from JSON to JSON, with is or error in it.
func told[Q any](f func(q Q) (any, error)) func(string) string {
	return func(in string) string {
		var q Q
		out := struct {
			Is    any     `json:"is"`
			Error *string `json:"error,omitempty"`
		}{}
		err := json.Unmarshal([]byte(in), &q)
		if err != nil {
			err = wrong(err)
		} else {
			out.Is, err = f(q)
		}
		if err != nil {
			s := err.Error()
			out.Is, out.Error = nil, &s
		}
		b, err := json.Marshal(out)
		if err != nil {
			return `{"error":"the answer cannot be written"}`
		}
		return string(b)
	}
}

// wrong says it for the author of a script, who does not know the types of Go.
func wrong(err error) error {
	x := (*json.UnmarshalTypeError)(nil)
	if !errors.As(err, &x) {
		return err
	}
	field := strings.Trim(x.Field, ".")
	if field == "" {
		field = "this"
	}
	return errors.Errorf("%s cannot be a %s", field, x.Value)
}

func (p *program) open(vm *goja.Runtime, folder string, site goja.Value) (any, error) {
	if !filepath.IsAbs(folder) { // "." is the same as nothing
		folder = filepath.Join(p.Folder, folder)
	}
	root, err := config.FindRoot(folder)
	if err != nil {
		return nil, err
	}
	if goja.IsUndefined(site) {
		p.config, p.script, err = script.Load(p.run.Context(), root)
	} else {
		p.config, p.script, err = p.run.Site(vm, root, site)
	}
	if err != nil {
		return nil, err
	}
	if p.repo, err = repo.New(p.config); err != nil {
		return nil, err
	}
	p.project = project.New(p.config, p.repo)
	if p.store, err = comments.Open(p.run.Context(), p.config.Path(p.config.Data)); err != nil {
		return nil, err
	}
	all := []string{}
	for _, c := range p.config.Collections {
		all = append(all, c.Name)
	}
	return map[string]any{"title": p.config.Title, "root": p.config.Root, "collections": all}, nil
}

// known waits until the sources of names have read the files.
func (p *program) known() (*names.Names, *names.Index, error) {
	if p.names == nil {
		p.names = names.New(p.config, p.repo)
		p.names.Quiet()
		if p.script != nil {
			p.script.Attach(p.repo, p.project, p.names)
		}
	}
	x, err := p.names.Complete(p.run.Context(), "")
	return p.names, x, err
}

// find gives what the window for searching shows. What is wrong in a rule is a mistake here.
func (p *program) find(q struct{ Text, Kind string }) (any, error) {
	if p.search == nil {
		n, _, err := p.known()
		if err != nil {
			return nil, err
		}
		p.search = search.New(p.config, p.repo, p.project, n, p.script)
		p.search.Complete()
	}
	ctx := p.run.Context()
	if all := p.search.Kinds(ctx); q.Kind != "" && !slices.Contains(all, q.Kind) {
		return nil, errors.Errorf("there is no kind %q to search for. There are: %s", q.Kind, strings.Join(all, ", "))
	}
	found := p.search.Find(ctx, search.Question{Typed: q.Text, Kind: q.Kind, Old: true})
	if len(found.Problems) > 0 {
		return nil, errors.New(found.Problems[0])
	}
	type hit struct {
		Kind   string  `json:"kind"`
		Title  string  `json:"title"`
		To     *string `json:"to"`
		Side   *string `json:"side"`
		About  *string `json:"about"`
		Copy   *string `json:"copy"`
		Beside *string `json:"beside"`
	}
	filled := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	out := []hit{}
	for _, h := range found.Hits {
		out = append(out, hit{h.Kind, h.Title, filled(h.To), filled(h.Side), filled(h.About), filled(h.Copy), filled(h.Beside)})
	}
	return out, nil
}

func (p *program) check(q struct {
	Paths   []string `json:"paths"`
	Tickets bool     `json:"tickets"`
}) (any, error) {
	o, wrong := check.Options{Paths: q.Paths, Tickets: q.Tickets}, []string{}
	if p.script != nil {
		if _, _, err := p.known(); err != nil {
			return nil, err
		}
		o.Own = func(file, text string) map[string]string {
			out, problems := p.script.Lost(p.run.Context(), file, text)
			wrong = append(wrong, problems...)
			return out
		}
	}
	found, _, err := check.Run(p.config, p.repo, p.project, o)
	if err == nil && len(wrong) > 0 {
		err = errors.New(wrong[0])
	}
	type finding struct {
		Kind    string `json:"kind"`
		Path    string `json:"path"`
		Line    int    `json:"line"`
		Written string `json:"written"`
		Problem string `json:"problem"`
	}
	out := []finding{}
	for _, x := range found {
		out = append(out, finding{x.Kind, x.Path, x.Line, x.Written, x.Problem})
	}
	return out, err
}
