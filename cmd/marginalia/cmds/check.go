package cmds

import (
	"context"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/pkg/check"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/pkg/errors"
)

type CheckCommand struct{ *cmds.CommandDescription }

var _ cmds.GlazeCommand = &CheckCommand{}

func NewCheckCommand() *CheckCommand {
	return &CheckCommand{cmds.NewCommandDescription("check",
		cmds.WithShort("List references in the texts that lead nowhere"),
		cmds.WithLong(`Reads the texts of all collections and lists

    file      a link, or a path in the words, to a file that does not exist
    line      boot/image.c:912, if the file is shorter
    heading   a link to a place that the text does not have
    name      map_all(), if a commit has removed this word and no source file has it now

It asks git's history, so that a name of another project is no mistake. It ends with an error if there are any, so a build can use it. Tickets and what the settings
name under check: without: are left out, because they tell what was true at their time.

Examples:

    marginalia check
    marginalia check docs README.md
    marginalia check --tickets --format json`),
		cmds.WithFlags(common.RepoFlag(),
			fields.New("tickets", fields.TypeBool, fields.WithDefault(false), fields.WithHelp("Read the tickets too"))),
		cmds.WithArguments(fields.New("path", fields.TypeStringList,
			fields.WithHelp("Only these texts, folders or patterns, from the top of the repository"))),
	)}
}

func (c *CheckCommand) RunIntoGlazeProcessor(ctx context.Context, v *values.Values, gp middlewares.Processor) error {
	s := &struct {
		Tickets bool     `glazed:"tickets"`
		Path    []string `glazed:"path"`
	}{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	k, err := common.Config(ctx, v)
	if err != nil {
		return err
	}
	r, err := repo.New(k)
	if err != nil {
		return err
	}
	found, texts, err := check.Run(k, r, project.New(k, r), check.Options{Paths: s.Path, Tickets: s.Tickets})
	if err != nil {
		return err
	}
	for _, x := range found {
		if err := gp.AddRow(ctx, types.NewRow(types.MRP("kind", x.Kind), types.MRP("path", x.Path), types.MRP("line", x.Line),
			types.MRP("written", x.Written), types.MRP("problem", x.Problem))); err != nil {
			return err
		}
	}
	if len(found) > 0 {
		return errors.Errorf("%d references in %d texts lead nowhere", len(found), texts)
	}
	return nil
}
