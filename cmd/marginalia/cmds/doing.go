package cmds

import (
	"context"
	"fmt"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
)

type DoingCommand struct{ *cmds.CommandDescription }

type doingSettings struct {
	Tasks []string `glazed:"tasks"`
}

var _ cmds.BareCommand = &DoingCommand{}

func NewDoingCommand() *DoingCommand {
	return &DoingCommand{cmds.NewCommandDescription("doing",
		cmds.WithShort("Show on the page what is being worked on, and what comes next"),
		cmds.WithLong("The first task is the present one. Without a task, the page shows nothing."),
		cmds.WithFlags(common.RepoFlag()),
		cmds.WithArguments(fields.New("tasks", fields.TypeStringList, fields.WithIsArgument(true),
			fields.WithHelp("One argument for each task"))),
	)}
}

func (c *DoingCommand) Run(ctx context.Context, v *values.Values) error {
	s := &doingSettings{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	e, err := common.Open(ctx, v)
	if err != nil {
		return err
	}
	defer e.Close()
	if err := e.Store.SetDoing(s.Tasks); err != nil {
		return err
	}
	if len(s.Tasks) == 0 {
		fmt.Println("the page shows no task any more")
		return nil
	}
	fmt.Println("the page shows now: " + s.Tasks[0])
	for _, t := range s.Tasks[1:] {
		fmt.Println("              next: " + t)
	}
	return nil
}
