// Package script runs .marginalia.js, or the files of .marginalia.d: what a repository
// says about itself. It is the only one that knows JavaScript. For the others, a script
// is a value with some methods, or nil if the repository has none.
//
// A script only describes. Its result is data: settings, which have the form of
// .marginalia.yaml, and rules, such as those for folders. The functions in it stay in the
// runtime, and are called when somebody asks. A script cannot read other files than those
// of the repository, nor start programs, nor use the network.
package script

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dlclark/regexp2/v2"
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
	limit  = 2 * time.Second        // for loading it, and for what is computed once after a change
	search = 200 * time.Millisecond // for one search with a pattern
	depth  = 1000                   // of calls
	// Something that took too long is tried again after this time, although no file has
	// changed: perhaps the computer was busy.
	again = 30 * time.Second
)

// goja cannot be interrupted during a search with a pattern. Its library for them has a
// limit of its own.
func init() { regexp2.DefaultMatchTimeout = search }

// Script is what a repository says about itself. Its methods can be called at the same
// time, and then one answer is computed after the other.
type Script struct {
	repo    *repo.Repo
	project *project.Project

	mu     sync.Mutex // for all that follows. It is taken before the locks of the others
	rules  *rules
	stamp  string    // of the files from which the runtime has its entries
	failed error     // why it does not have them
	forget time.Time // if set: then everything is computed again
	made   made
}

// made is what was computed from the entries. It is right until a file changes.
type made struct {
	folders map[string]Folders
	labels  *Labels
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
	r, c, err := newRules(ctx, root, found[0])
	if err != nil {
		return nil, nil, err
	}
	return c, &Script{rules: r}, nil
}

// Attach gives the script what its rules are about. It is a step of its own, because
// these need the settings first.
func (s *Script) Attach(r *repo.Repo, p *project.Project) { s.repo, s.project = r, p }

func (s *Script) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rules.close()
}

// fresh gives the entries to the runtime, if a file has changed since the last time.
func (s *Script) fresh(ctx context.Context) error {
	stamp := s.repo.StampAll()
	if stamp == s.stamp && (s.forget.IsZero() || time.Now().Before(s.forget)) {
		return s.failed
	}
	s.stamp, s.forget, s.made = stamp, time.Time{}, made{}
	s.failed = s.rules.ask(ctx, limit, "give", worldOf(s.project.Work()), nil)
	s.tired(s.failed)
	return s.failed
}

// tired remembers that something took too long.
func (s *Script) tired(err error) {
	if errors.As(err, new(slow)) {
		s.forget = time.Now().Add(again)
	}
}
