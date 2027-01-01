package script

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/dop251/goja_nodejs/require"
	"github.com/evanw/esbuild/pkg/api"
	"github.com/go-go-golems/go-go-goja/pkg/tsscript"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/pkg/errors"
)

// ---- the files of a script, and what happens when they change

// origin is what a script was made from.
type origin struct {
	root  string
	given map[string][]byte // files that are not on the disk, such as standard input
	found []string          // which of the three names there are
	parts []string          // the files that describe the repository
	read  map[string]string // each file that was asked for, also a missing one, and its stamp
}

// load looks for the script and runs it. Without one, packs can give the rules. If there are
// none, it gives nil for them.
func (o *origin) load(ctx context.Context) (*rules, *config.Config, error) {
	var err error
	o.read = map[string]string{}
	if o.found, o.parts, err = look(o.root); err != nil {
		return nil, nil, err
	}
	switch {
	case len(o.found) > 1:
		return nil, nil, errors.Errorf("%s exist: keep one of them", strings.Join(o.found, " and "))
	case len(o.found) == 0 || o.found[0] == config.Name:
		return o.unscripted(ctx)
	case len(o.parts) == 0:
		return nil, nil, errors.Errorf("there is no .js file in %s", o.found[0])
	}
	r, err := open(o)
	if err != nil {
		return nil, nil, err
	}
	c, err := r.describe(ctx, o.found[0], o.parts)
	if err != nil {
		r.close()
		return nil, nil, err
	}
	return r, c, nil
}

// unscripted reads the settings of a repository without a script, and takes the packs that
// count there.
func (o *origin) unscripted(ctx context.Context) (*rules, *config.Config, error) {
	c, err := config.Load(o.root)
	if err != nil {
		return nil, nil, err
	}
	wanted := c.Packs
	if wanted == nil && project.HasTickets(o.root) {
		wanted = []string{"docmgr"}
	}
	for _, n := range wanted {
		if !slices.Contains(PackNames(), n) {
			return nil, nil, errors.Errorf("%s: there is no pack %q. There is: %s", config.Name, n, strings.Join(PackNames(), ", "))
		}
	}
	if len(wanted) == 0 {
		return nil, c, nil
	}
	r, err := open(o)
	if err != nil {
		return nil, nil, err
	}
	if err := r.describePacks(ctx, c, wanted); err != nil {
		r.close()
		return nil, nil, err
	}
	r.unasked = c.Packs == nil
	return r, c, nil
}

// look finds which of the three names there are, and the files that describe the
// repository: one, or all that lie directly in the folder, in the order of their names.
func look(root string) ([]string, []string, error) {
	found, parts := []string{}, []string{}
	for _, n := range []string{Name, FolderName, config.Name} {
		if _, err := os.Stat(filepath.Join(root, n)); err == nil {
			found = append(found, n)
		} else if !os.IsNotExist(err) {
			return nil, nil, err
		}
	}
	if slices.Contains(found, Name) {
		parts = append(parts, Name)
	}
	if slices.Contains(found, FolderName) {
		all, err := os.ReadDir(filepath.Join(root, FolderName))
		if err != nil {
			return nil, nil, err
		}
		for _, e := range all {
			if !e.IsDir() && path.Ext(e.Name()) == ".js" {
				parts = append(parts, FolderName+"/"+e.Name())
			}
		}
	}
	return found, parts, nil
}

// changed says whether the script would be another one now.
func (o *origin) changed() bool {
	found, parts, err := look(o.root)
	if err != nil || !slices.Equal(found, o.found) || !slices.Equal(parts, o.parts) {
		return true
	}
	for p, stamp := range o.read {
		if repo.StampOf(filepath.Join(o.root, p)) != stamp {
			return true
		}
	}
	return false
}

// source reads a file of the repository, and only of that. import and export become
// require and exports, with a table of the original lines for the messages.
func (o *origin) source(p string) ([]byte, error) {
	if strings.HasPrefix(p, "/") {
		return packFile(p)
	}
	// before it is read: a change in between is noticed the next time
	o.read[p] = repo.StampOf(filepath.Join(o.root, p))
	if b, ok := o.given[p]; ok {
		return translated(p, b)
	}
	f, err := os.OpenInRoot(o.root, p)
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
	return translated(p, b)
}

func translated(p string, b []byte) ([]byte, error) {
	out, err := tsscript.TransformSource(tsscript.Source{Path: path.Base(p), Contents: b},
		tsscript.Options{Target: api.ESNext, Format: api.FormatCommonJS, Sourcemap: api.SourceMapExternal})
	if err != nil { // it knows only the last part of the path
		return nil, errors.New(strings.Replace(err.Error(), "typescript transform failed: "+path.Base(p), p, 1))
	}
	// require writes the head of a function in front of the first line, and each place in this
	// line would be wrong. So an empty one comes first. In the table, it has the place of the
	// first statement ("AAAA": the next one has it, too)
	before, places, _ := strings.Cut(string(out.SourceMap), `"mappings": "`)
	end := strings.IndexAny(places, `,;"`)
	table := before + `"mappings": "` + places[:end] + ";AAAA" + places[end:]
	return fmt.Appendf([]byte("\n"), "%s\n//# sourceMappingURL=data:application/json;base64,%s", out.Code,
		base64.StdEncoding.EncodeToString([]byte(table))), nil
}

// Problem is why changes of the script do not count, although the program runs.
type Problem struct {
	About string `json:"about"`
	Text  string `json:"text,omitempty"` // the message, with the line
}

// renewed is what came of the changes since the start.
type renewed struct {
	version uint64 // changes with the rules, and with the problem
	problem *Problem
}

const often = 200 * time.Millisecond // between two looks at the files of the script

// renew takes new rules, if the files of the script have changed. If something is wrong with
// them, the old ones stay. New settings need a new start: much was made from the old ones.
func (s *Script) renew(ctx context.Context) {
	if s.fixed || time.Since(s.looked) < often {
		return
	}
	s.looked = time.Now()
	if !s.from.changed() {
		return
	}
	from := &origin{root: s.from.root}
	r, _, err := from.load(ctx)
	switch {
	case err != nil:
		s.problem = &Problem{"There is a mistake in the script. The rules from before still count.", err.Error()}
		log.Warn().Err(err).Msg("the script has changed, and there is a mistake in it")
		// a file that only the old rules have asked for can be the repair as well
		for p := range s.from.read {
			if _, ok := from.read[p]; !ok {
				from.read[p] = repo.StampOf(filepath.Join(from.root, p))
			}
		}
	case r == nil || len(from.parts) == 0 && string(r.Settings) != string(s.rules.Settings):
		if r != nil {
			r.close()
		}
		s.problem = &Problem{"The script is gone. Marginalia goes on without it when it is started again.", ""}
	case string(r.Settings) != string(s.rules.Settings):
		r.close()
		s.problem = &Problem{"The script has other settings now. They count, and so do its other changes, when Marginalia is started again.", ""}
	default:
		r.names = s.rules.names
		s.rules.close()
		s.rules, s.problem, s.stamp = r, nil, ""
		log.Info().Strs("files", slices.Sorted(maps.Keys(from.read))).Msg("new rules from the script")
	}
	s.from = from
	s.version++
}

// Version changes with the rules, and Problems says why they are not those of the files.
func (s *Script) Version(ctx context.Context) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.renew(ctx)
	return s.version
}

func (s *Script) Problems() []Problem {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.problem == nil {
		return []Problem{}
	}
	return []Problem{*s.problem}
}
