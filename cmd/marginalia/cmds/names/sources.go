package names

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/pkg/errors"
)

// ---- check

type check struct{ *cmds.CommandDescription }

func newCheck() *check {
	return &check{cmds.NewCommandDescription("check",
		cmds.WithShort("Run the sources of names, and say what each one has found"),
		cmds.WithLong("`wrong` counts places where the name does not stand: they are not used. `unknown` counts uses\n"+
			"without a definition, such as those of a library. See: marginalia help name-sources"),
		cmds.WithFlags(common.RepoFlag()),
	)}
}

func (c *check) RunIntoGlazeProcessor(ctx context.Context, v *values.Values, gp middlewares.Processor) error {
	k, err := common.Config(v)
	if err != nil {
		return err
	}
	if !k.Allowed() {
		return errors.New("nothing may run in this repository yet: see `marginalia names allow`")
	}
	n, err := index(v)
	if err != nil {
		return err
	}
	defer n.Close()
	if _, err := n.Complete(ctx, ""); err != nil {
		return err
	}
	for _, r := range n.Reports("") {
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

// ---- allow

type allow struct{ *cmds.CommandDescription }

func newAllow() *allow {
	return &allow{cmds.NewCommandDescription("allow",
		cmds.WithShort("Let Marginalia run the programs that find the names of this repository"),
		cmds.WithLong("They are started when a file has changed and a page is open. Without this permission nothing runs,\n"+
			"and names are found by searching the text. It is written in your own configuration folder, and it\n"+
			"ends when the settings for names in "+config.Name+" change. See: marginalia help name-sources"),
		cmds.WithFlags(common.RepoFlag(),
			fields.New("remove", fields.TypeBool, fields.WithDefault(false), fields.WithHelp("Take the permission away"))),
	)}
}

func (c *allow) RunIntoWriter(_ context.Context, v *values.Values, w io.Writer) error {
	s := &struct {
		Remove bool `glazed:"remove"`
	}{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	k, err := common.Config(v)
	if err != nil {
		return err
	}
	if err := k.Allow(!s.Remove); err != nil {
		return err
	}
	if s.Remove {
		_, err = fmt.Fprintf(w, "%s: nothing may run any more\n", k.Root)
		return errors.Wrap(err, "write")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: these may run now\n", k.Root)
	for _, n := range k.Names {
		fmt.Fprintf(&b, "  %-6s %-28s %s\n", n.Use, n.Files, runs(n))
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
