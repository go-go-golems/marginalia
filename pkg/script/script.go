// Package script runs .marginalia.js, or the files of .marginalia.d: what a repository
// says about itself. It is the only one that knows JavaScript. For the others, a script
// is a value with some methods, or nil if the repository has none.
//
// A script only describes. Its result is data: settings, which have the form of
// .marginalia.yaml, and lists with folders. The functions in it stay in the runtime, and
// are called when somebody asks. A script cannot read other files than those of the
// repository, nor start programs, nor use the network.
package script

import (
	"context"
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dlclark/regexp2/v2"
	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/pkg/errors"
)

// One of them can lie at the top of a repository, in place of config.Name.
const (
	Name       = ".marginalia.js"
	FolderName = ".marginalia.d"
)

const (
	limit  = 2 * time.Second        // for loading it, and for each list
	search = 200 * time.Millisecond // for one search with a pattern
	depth  = 1000                   // of calls
)

// goja cannot be interrupted during a search with a pattern. Its library for them has a
// limit of its own.
func init() { regexp2.DefaultMatchTimeout = search }

// Script is a runtime in which the script has run.
type Script struct {
	runtime *engine.Runtime
	answers *goja.Object // what run.js gives
	lists   []list
	folders repo.OnChange[map[string]Folders]
	repo    *repo.Repo
	project *project.Project
}

// list is one that the script describes: the tickets, or a collection.
type list struct {
	Of   string `json:"of"`
	Name string `json:"name"`
}

// Load reads the settings of the repository at root from its script, or from
// .marginalia.yaml, or takes the usual ones. Without a script, it gives nil for it.
func Load(ctx context.Context, root string) (*config.Config, *Script, error) {
	found := []string{}
	for _, n := range []string{Name, FolderName, config.Name} {
		if _, err := os.Stat(filepath.Join(root, n)); err == nil {
			found = append(found, n)
		} else if !os.IsNotExist(err) {
			return nil, nil, err
		}
	}
	switch {
	case len(found) > 1:
		return nil, nil, errors.Errorf("%s exist: keep one of them", strings.Join(found, " and "))
	case len(found) == 0 || found[0] == config.Name:
		c, err := config.Load(root)
		return c, nil, err
	}
	s, err := open(root)
	if err != nil {
		return nil, nil, err
	}
	c, err := s.load(ctx, root, found[0])
	if err != nil {
		s.Close()
		return nil, nil, err
	}
	return c, s, nil
}

func (s *Script) load(ctx context.Context, root, name string) (*config.Config, error) {
	files, err := parts(root, name)
	if err != nil {
		return nil, err
	}
	said, err := s.call(ctx, func(vm *goja.Runtime) (goja.Value, error) {
		return s.run(vm, files, name == FolderName, filepath.Base(root))
	})
	if err != nil {
		return nil, errors.Wrap(err, name)
	}
	var d struct {
		Settings json.RawMessage `json:"settings"`
		Lists    []list          `json:"lists"`
	}
	if err := json.Unmarshal([]byte(said), &d); err != nil {
		return nil, errors.Wrap(err, name)
	}
	s.lists = d.Lists
	return config.Read(root, name, d.Settings)
}

// Attach gives the script what its rules are about. It is a step of its own, because
// these need the settings first.
func (s *Script) Attach(r *repo.Repo, p *project.Project) { s.repo, s.project = r, p }

func (s *Script) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	if err := s.runtime.Close(ctx); err != nil {
		log.Warn().Err(err).Msg("the script did not end")
	}
}

// call runs f where the runtime may be used, one call after the other. The time that it
// waits for its turn does not count for the limit.
func (s *Script) call(ctx context.Context, f func(vm *goja.Runtime) (goja.Value, error)) (string, error) {
	v, err := s.runtime.Owner.Call(ctx, "script", func(_ context.Context, vm *goja.Runtime) (any, error) {
		defer limited(vm, limit)()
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

// ask gives a question to run.js, and reads its answer.
func (s *Script) ask(ctx context.Context, name string, in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	said, err := s.call(ctx, func(vm *goja.Runtime) (goja.Value, error) {
		return call(s.answers, name, vm.ToValue(string(b)))
	})
	if err != nil {
		return err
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
