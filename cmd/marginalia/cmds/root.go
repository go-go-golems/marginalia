// Package cmds is the command line of marginalia.
package cmds

import (
	"github.com/go-go-golems/glazed/pkg/cmds/logging"
	"github.com/go-go-golems/glazed/pkg/help"
	help_cmd "github.com/go-go-golems/glazed/pkg/help/cmd"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/comments"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/names"
	"github.com/go-go-golems/marginalia/pkg/doc"
	"github.com/spf13/cobra"
)

func NewRootCommand(version string) (*cobra.Command, error) {
	root := &cobra.Command{
		Use:           "marginalia",
		Short:         "Read a repository's texts and source together, and talk about them beside the text",
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return logging.InitLoggerFromCobra(cmd)
		},
	}
	if err := logging.AddLoggingSectionToRootCommand(root, "marginalia"); err != nil {
		return nil, err
	}
	h := help.NewHelpSystem()
	if err := doc.AddDocToHelpSystem(h); err != nil {
		return nil, err
	}
	help_cmd.SetupCobraRootCommand(h, root)

	talk, err := comments.NewGroup()
	if err != nil {
		return nil, err
	}
	lookup, err := names.NewGroup()
	if err != nil {
		return nil, err
	}
	root.AddCommand(talk, lookup)
	if err := common.Add(root, NewServeCommand(), NewConfigCommand(), NewDoingCommand()); err != nil {
		return nil, err
	}
	return root, nil
}
