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
		Use:   "marginalia",
		Short: "Read a repository's texts and source together, and talk about them beside the text",
		Long: `Marginalia shows a git repository in the browser: its texts, its tickets and its source, with
comments beside the text. People use the page, and a coding agent uses these commands.

    marginalia help guidebook        for an agent: set it up, serve it, answer comments
    marginalia help configuration    which texts there are, and what else can be set
    marginalia help javascript       the same in a script, with pages, links and views of its own
    marginalia help live             scripts that read and answer comments
    marginalia help name-sources     exact links from names to their definitions, for any language

    marginalia config                what is set, and what it finds in this repository
    marginalia texts                 what a reader finds on the page, in order
    marginalia check                 references in the texts that lead nowhere
    marginalia serve                 the page, for as long as this command runs
    marginalia pack list             rules that come with Marginalia, such as those for tickets
    marginalia run FILE              a script that answers comments, or serves the page in its way`,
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
	packs, err := NewPackGroup()
	if err != nil {
		return nil, err
	}
	root.AddCommand(talk, lookup, packs)
	if err := common.Add(root, NewServeCommand(), NewConfigCommand(), NewTextsCommand(), NewCheckCommand(), NewDoingCommand(), NewTypesCommand(), NewRunCommand()); err != nil {
		return nil, err
	}
	return root, nil
}
