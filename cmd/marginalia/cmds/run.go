package cmds

import (
	"context"
	"io"
	"os"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/internal/web"
	"github.com/go-go-golems/marginalia/pkg/live"
)

type RunCommand struct{ *cmds.CommandDescription }

var _ cmds.BareCommand = &RunCommand{}

func NewRunCommand() *RunCommand {
	return &RunCommand{cmds.NewCommandDescription("run",
		cmds.WithShort("Run a script that reads and answers comments, or serves the page"),
		cmds.WithLong(`The script is JavaScript. It gets the module "marginalia/live":

    const { open } = require("marginalia/live");
    for (const c of open().comments.waiting())
      console.log(c.id, c.path, c.text);

It can write comments, and it ends with its last line, or if it serves the page, with Ctrl-C.
All that it can do: marginalia help live

Examples:

    marginalia run triage.js
    marginalia run triage.js -- docs --all
    marginalia run - < triage.js`),
		cmds.WithFlags(common.RepoFlag()),
		cmds.WithArguments(
			fields.New("file", fields.TypeString, fields.WithIsArgument(true), fields.WithRequired(true),
				fields.WithHelp("The script, or - for standard input")),
			fields.New("args", fields.TypeStringList, fields.WithIsArgument(true),
				fields.WithHelp("What the script gets as args"))),
	)}
}

func (c *RunCommand) Run(ctx context.Context, v *values.Values) error {
	s := &struct {
		Repo string   `glazed:"repo"`
		File string   `glazed:"file"`
		Args []string `glazed:"args"`
	}{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	var text []byte
	if s.File == "-" {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		s.File, text = "stdin.js", append([]byte{}, b...)
	}
	return live.Run(ctx, s.File, text, live.Options{Folder: s.Repo, Args: s.Args, Out: os.Stdout, Err: os.Stderr, Page: web.PublicFS})
}
