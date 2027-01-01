package cmds

import (
	"context"
	"fmt"
	"io"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/script"
	"github.com/spf13/cobra"
)

func NewPackGroup() (*cobra.Command, error) {
	g := &cobra.Command{Use: "pack", Short: "Rules for scripts that come with Marginalia, such as those for docmgr"}
	return g, common.Add(g, newPackList(), newPackCopy())
}

type packList struct{ *cmds.CommandDescription }

func newPackList() *packList {
	return &packList{cmds.NewCommandDescription("list",
		cmds.WithShort("List the packs and their parts"),
		cmds.WithLong(`A script uses all of a pack, or some parts:

    import docmgr from "marginalia/docmgr";
    export default s => s.use(docmgr());
    export default s => s.use(docmgr.cards, docmgr.diary);

See: marginalia help javascript`),
	)}
}

func (c *packList) RunIntoGlazeProcessor(ctx context.Context, _ *values.Values, gp middlewares.Processor) error {
	all, err := script.Packs(ctx)
	if err != nil {
		return err
	}
	for _, p := range all {
		for _, x := range p.Parts {
			if err := gp.AddRow(ctx, types.NewRow(types.MRP("pack", p.Name), types.MRP("part", x.Name), types.MRP("about", x.About))); err != nil {
				return err
			}
		}
	}
	return nil
}

type packCopy struct{ *cmds.CommandDescription }

func newPackCopy() *packCopy {
	return &packCopy{cmds.NewCommandDescription("copy",
		cmds.WithShort("Copy a pack into the repository, to change it there"),
		cmds.WithLong("It goes to a folder in "+script.FolderName+", and nothing is overwritten. If there is no script, "+
			"one is made that uses the copy.\nThe copy does not change any more when Marginalia is updated."),
		cmds.WithFlags(common.RepoFlag(),
			fields.New("to", fields.TypeString, fields.WithHelp("Another folder, from the top of the repository"))),
		cmds.WithArguments(fields.New("name", fields.TypeString, fields.WithIsArgument(true), fields.WithRequired(true),
			fields.WithHelp("Such as docmgr"))),
	)}
}

func (c *packCopy) RunIntoWriter(_ context.Context, v *values.Values, w io.Writer) error {
	s := &struct {
		Repo string `glazed:"repo"`
		Name string `glazed:"name"`
		To   string `glazed:"to"`
	}{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	root, err := config.FindRoot(s.Repo)
	if err != nil {
		return err
	}
	out, err := script.CopyPack(root, s.Name, s.To)
	if err != nil {
		return err
	}
	for _, f := range out.Files {
		if _, err := fmt.Fprintln(w, f); err != nil {
			return err
		}
	}
	if out.Begun != "" {
		_, err = fmt.Fprintf(w, "%s uses it.\n", out.Begun)
		return err
	}
	_, err = fmt.Fprintf(w, "To use it: import %s from %q;\n", s.Name, out.Import)
	return err
}
