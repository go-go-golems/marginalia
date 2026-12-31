package names

import (
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/pkg/errors"
	"golang.org/x/sync/errgroup"
)

// ---- check

type check struct{ *cmds.CommandDescription }

func newCheck() *check {
	return &check{cmds.NewCommandDescription("check",
		cmds.WithShort("Run the sources of names, and say what each one has found"),
		cmds.WithLong("`wrong` counts places where the name does not stand: they are not used. `unknown` counts uses\n"+
			"without a definition, such as those of a library. See: marginalia help name-sources"),
		cmds.WithFlags(common.RepoFlag()),
		cmds.WithArguments(fields.New("kind", fields.TypeString, fields.WithDefault(""),
			fields.WithHelp("Run only the sources of this kind: clang, go, scip or lines"))),
	)}
}

func (c *check) RunIntoGlazeProcessor(ctx context.Context, v *values.Values, gp middlewares.Processor) error {
	s := &struct {
		Kind string `glazed:"kind"`
	}{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	k, err := common.Config(ctx, v)
	if err != nil {
		return err
	}
	if s.Kind != "" && !slices.ContainsFunc(k.Names, func(n config.NameSource) bool { return n.Use == s.Kind }) {
		return errors.Errorf("no source of the kind %q is set for this repository: see `marginalia config`", s.Kind)
	}
	if !k.Allowed() {
		return errors.New("nothing may run in this repository yet, and names are found by searching the text.\n" +
			"`marginalia names allow` shows what would run. Whether it may is for the user to decide")
	}
	n, err := index(ctx, v)
	if err != nil {
		return err
	}
	defer n.Close()
	n.Anew(s.Kind)
	if _, err := watch(ctx, n); err != nil {
		return err
	}
	for _, r := range n.Reports("") {
		if s.Kind != "" && r.Use != s.Kind {
			continue
		}
		problem := ""
		switch {
		case r.Err != nil:
			problem = r.Err.Error()
		case len(r.Wrong) > 0:
			problem = strings.Join(r.Wrong[:min(3, len(r.Wrong))], "; ")
		}
		if err := gp.AddRow(ctx, types.NewRow(types.MRP("source", r.Use), types.MRP("pattern", r.Files),
			types.MRP("files", r.Count), types.MRP("definitions", r.Defs), types.MRP("uses", r.Uses),
			types.MRP("wrong", len(r.Wrong)), types.MRP("unknown", r.Unknown),
			types.MRP("seconds", fmt.Sprintf("%.1f", r.Took.Seconds())), types.MRP("problem", problem))); err != nil {
			return err
		}
	}
	return nil
}

// watch waits for the sources, and says from time to time how far they are.
func watch(ctx context.Context, n *names.Names) (*names.Index, error) {
	var x *names.Index
	ctx, stop := context.WithCancel(ctx)
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		defer stop()
		var err error
		x, err = n.Complete(ctx, "")
		return err
	})
	g.Go(func() error {
		t := time.NewTicker(5 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return nil
			case <-t.C:
				for _, p := range n.Progress("") {
					if p.Done == 0 { // not every source can say it
						fmt.Fprintf(os.Stderr, "%s reads %d files\n", p.Use, p.Count)
						continue
					}
					fmt.Fprintf(os.Stderr, "%s has read %d of %d files\n", p.Use, p.Done, p.Count)
				}
			}
		}
	})
	err := g.Wait()
	return x, err
}

// ---- allow

type allow struct{ *cmds.CommandDescription }

func newAllow() *allow {
	return &allow{cmds.NewCommandDescription("allow",
		cmds.WithShort("Show which programs would find the names of this repository, and allow them with --yes"),
		cmds.WithLong("Without --yes it only shows them. With it, they are started when a file has changed and a page is\n"+
			"open. This is for the user to decide: they are programs that the repository names. Without the\n"+
			"permission nothing runs, and names are found by searching the text. It is written in your own\n"+
			"configuration folder, and it ends when the settings for names change.\n"+
			"See: marginalia help name-sources"),
		cmds.WithFlags(common.RepoFlag(),
			fields.New("yes", fields.TypeBool, fields.WithDefault(false), fields.WithHelp("Give the permission")),
			fields.New("remove", fields.TypeBool, fields.WithDefault(false), fields.WithHelp("Take the permission away"))),
	)}
}

func (c *allow) RunIntoWriter(ctx context.Context, v *values.Values, w io.Writer) error {
	s := &struct {
		Yes    bool `glazed:"yes"`
		Remove bool `glazed:"remove"`
	}{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	k, err := common.Config(ctx, v)
	if err != nil {
		return err
	}
	if s.Yes && s.Remove {
		return errors.New("--yes gives the permission and --remove takes it away: choose one")
	}
	if s.Yes || s.Remove {
		if err := k.Allow(s.Yes); err != nil {
			return err
		}
	}
	if s.Remove {
		_, err = fmt.Fprintf(w, "%s: nothing may run any more\n", k.Root)
		return errors.Wrap(err, "write")
	}
	n, err := index(ctx, v)
	if err != nil {
		return err
	}
	defer n.Close()
	var b strings.Builder
	says := "these would run, but may not yet"
	if k.Allowed() {
		says = "these may run"
	}
	fmt.Fprintf(&b, "%s: %s\n", k.Root, says)
	for i, c := range n.Counts("") {
		s := k.Names[i]
		fmt.Fprintf(&b, "  %-6s %-20s %5d files   %s\n", s.Use, s.Files, c, runs(s))
	}
	if k.Allowed() {
		b.WriteString("To take this away: marginalia names allow --remove\n")
	} else {
		b.WriteString("Nothing has changed. If the user agrees: marginalia names allow --yes\n")
	}
	_, err = io.WriteString(w, b.String())
	return errors.Wrap(err, "write")
}

func runs(n config.NameSource) string {
	switch n.Use {
	case "clang":
		return "clang, with the options from compile_commands.json"
	case "go":
		return "the go command, without downloads"
	}
	return fmt.Sprintf("%q", n.Command)
}
