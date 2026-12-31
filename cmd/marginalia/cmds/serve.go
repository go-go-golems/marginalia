package cmds

import (
	"context"
	"fmt"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/internal/web"
	"github.com/go-go-golems/marginalia/pkg/server"
	"github.com/pkg/errors"
)

type ServeCommand struct{ *cmds.CommandDescription }

type serveSettings struct {
	Port    int      `glazed:"port"`
	Network []string `glazed:"network"`
}

var _ cmds.BareCommand = &ServeCommand{}

func NewServeCommand() *ServeCommand {
	return &ServeCommand{cmds.NewCommandDescription("serve",
		cmds.WithShort("Show the repository on a local page"),
		cmds.WithLong(`It listens on this computer only. With --network, other computers can use it
under the names given there, WITHOUT A PASSWORD: whoever is in this network can read
the repository, and read and write comments.

Examples:

    marginalia serve
    marginalia serve --port 8768 --network desk.local,192.168.0.10`),
		cmds.WithFlags(common.RepoFlag(),
			fields.New("port", fields.TypeInteger, fields.WithDefault(8767), fields.WithHelp("The port of the page")),
			fields.New("network", fields.TypeStringList, fields.WithDefault([]string{}),
				fields.WithHelp("Names or addresses under which other computers may use it")),
		))}
}

func (c *ServeCommand) Run(ctx context.Context, v *values.Values) error {
	s := &serveSettings{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	if s.Port < 1 || s.Port > 65535 {
		return errors.Errorf("%d is not a port", s.Port)
	}
	e, err := common.Open(ctx, v)
	if err != nil {
		return err
	}
	defer e.Close()
	h, err := server.New(ctx, e.Config, e.Repo, e.Store, e.Script, web.PublicFS, s.Network)
	if err != nil {
		return err
	}
	return h.Run(ctx, s.Port, func() {
		fmt.Printf("%s: %s\n", e.Config.Title, e.Config.Root)
		for _, n := range append([]string{"127.0.0.1"}, s.Network...) {
			fmt.Printf("marginalia: http://%s:%d/\n", n, s.Port)
		}
		if len(e.Config.Names) > 0 && !e.Config.Allowed() {
			fmt.Println("Names are found by searching the text. What exact ones need: marginalia names allow")
		}
	})
}
