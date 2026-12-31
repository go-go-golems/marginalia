package cmds

import (
	"context"
	"strings"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/pkg/errors"
)

type TextsCommand struct{ *cmds.CommandDescription }

var _ cmds.GlazeCommand = &TextsCommand{}

func NewTextsCommand() *TextsCommand {
	return &TextsCommand{cmds.NewCommandDescription("texts",
		cmds.WithShort("List the texts and tickets as a reader finds them on the page, in order"),
		cmds.WithLong(`The titles are those that the page shows. Use it to check the settings without a browser.

Examples:

    marginalia texts
    marginalia texts Tickets --format json`),
		cmds.WithFlags(common.RepoFlag()),
		cmds.WithArguments(fields.New("collection", fields.TypeString, fields.WithDefault(""),
			fields.WithHelp("Only this collection, or Tickets"))),
	)}
}

func (c *TextsCommand) RunIntoGlazeProcessor(ctx context.Context, v *values.Values, gp middlewares.Processor) error {
	s := &struct {
		Collection string `glazed:"collection"`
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
	known := false
	wanted := func(name string) bool {
		yes := s.Collection == "" || strings.EqualFold(name, s.Collection)
		known = known || yes
		return yes
	}
	row := func(of, title, path string) error {
		return gp.AddRow(ctx, types.NewRow(types.MRP("collection", of), types.MRP("title", title), types.MRP("path", path)))
	}
	w := project.New(k, r).Work()
	for _, x := range w.Collections {
		if !wanted(x.Name) {
			continue
		}
		for _, t := range x.Texts {
			if err := row(x.Name, t.Title, t.Path); err != nil {
				return err
			}
		}
	}
	if wanted("Tickets") {
		for _, t := range w.Tickets {
			if err := row("Tickets", t.ID+": "+t.Title, t.Index); err != nil {
				return err
			}
		}
	}
	if !known {
		return errors.Errorf("there is no collection %q: see `marginalia config`", s.Collection)
	}
	return nil
}
