package cmds

import (
	"context"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/repo"
)

type ConfigCommand struct{ *cmds.CommandDescription }

var _ cmds.GlazeCommand = &ConfigCommand{}

func NewConfigCommand() *ConfigCommand {
	return &ConfigCommand{cmds.NewCommandDescription("config",
		cmds.WithShort("Show the settings of a repository, and how many files they find"),
		cmds.WithLong("The settings are in "+config.Name+" at the top of the repository. See: marginalia help configuration"),
		cmds.WithFlags(common.RepoFlag()),
	)}
}

func (c *ConfigCommand) RunIntoGlazeProcessor(ctx context.Context, v *values.Values, gp middlewares.Processor) error {
	k, err := common.Config(v)
	if err != nil {
		return err
	}
	r, err := repo.New(k)
	if err != nil {
		return err
	}
	row := func(name, value string, files int) error {
		return gp.AddRow(ctx, types.NewRow(types.MRP("setting", name), types.MRP("value", value),
			types.MRP("files", files)))
	}
	from := "defaults, because there is no " + config.Name
	if k.Found {
		from = k.Path(config.Name)
	}
	all := r.Files("")
	if err := row("from", from, len(all)); err != nil {
		return err
	}
	if err := row("title", k.Title, 0); err != nil {
		return err
	}
	if err := row("data", k.Path(k.Data), 0); err != nil {
		return err
	}
	taken := map[string]bool{}
	for _, x := range k.Collections {
		n := 0
		for _, p := range all {
			if !taken[p] && x.Has(p) {
				taken[p] = true
				n++
			}
		}
		if err := row("collection "+x.Name, x.Files, n); err != nil {
			return err
		}
	}
	if m := k.Milestone(); m != "" {
		if err := row("milestones", m, len(r.Tags())); err != nil {
			return err
		}
	}
	n := names.New(k, r)
	defer n.Close()
	for _, s := range []struct {
		name     string
		patterns []string
	}{{"source only", k.Source.Only}, {"source without", k.Source.Without}} {
		for _, p := range s.patterns {
			if err := row(s.name, p, config.Count(p, all)); err != nil {
				return err
			}
		}
	}
	if err := row("indexed code", "files whose names have cards", len(n.Paths(""))); err != nil {
		return err
	}
	if k.Earlier != nil {
		return row("earlier "+k.Earlier.Name, k.Path(k.Earlier.Path), len(r.OldFiles()))
	}
	return nil
}
