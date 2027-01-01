package cmds

import (
	"context"
	"fmt"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/marginalia/pkg/script"
)

type TypesCommand struct{ *cmds.CommandDescription }

var _ cmds.BareCommand = &TypesCommand{}

func NewTypesCommand() *TypesCommand {
	return &TypesCommand{cmds.NewCommandDescription("types",
		cmds.WithShort("Print the words of a script as TypeScript declarations, for an editor"),
		cmds.WithLong(`An editor such as VS Code offers the words while one types, and marks what is wrong:

    marginalia types > marginalia.d.ts

Then begin .marginalia.js with these two lines:

    // @ts-check
    /// <reference path="./marginalia.d.ts" />`),
	)}
}

func (c *TypesCommand) Run(ctx context.Context, _ *values.Values) error {
	t, err := script.Types(ctx)
	if err != nil {
		return err
	}
	fmt.Print(t)
	return nil
}
