package cmds

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/go-go-golems/marginalia/pkg/script"
	"github.com/go-go-golems/marginalia/pkg/studio"
)

type ConfigCommand struct{ *cmds.CommandDescription }

var _ cmds.GlazeCommand = &ConfigCommand{}

func NewConfigCommand() *ConfigCommand {
	return &ConfigCommand{cmds.NewCommandDescription("config",
		cmds.WithShort("Show the settings of a repository, what they find, and where the page shows it"),
		cmds.WithLong("The settings are in "+config.Name+" at the top of the repository, or in a script. For a collection, "+
			"`files` counts its texts:\nonly Markdown and HTML are shown as texts. "+
			"See: marginalia help configuration, marginalia help javascript"),
		cmds.WithFlags(common.RepoFlag()),
	)}
}

func (c *ConfigCommand) RunIntoGlazeProcessor(ctx context.Context, v *values.Values, gp middlewares.Processor) error {
	k, own, err := common.Load(ctx, v)
	if err != nil {
		return err
	}
	if own != nil {
		defer own.Close()
	}
	r, err := repo.New(k)
	if err != nil {
		return err
	}
	row := func(name, value string, files int, note string) error {
		return gp.AddRow(ctx, types.NewRow(types.MRP("setting", name), types.MRP("value", value),
			types.MRP("files", files), types.MRP("note", note)))
	}
	from := fmt.Sprintf("defaults, because there is no %s, %s or %s", config.Name, script.Name, script.FolderName)
	if k.From != "" {
		from = k.Path(k.From)
	}
	all := r.Files("")
	if err := row("from", from, len(all), "in the repository"); err != nil {
		return err
	}
	if err := row("title", k.Title, 0, ""); err != nil {
		return err
	}
	if err := row("data", k.Path(k.Data), 0, "comments.db is here, without another copy"); err != nil {
		return err
	}
	p := project.New(k, r)
	work := p.Work()
	for _, c := range work.Collections {
		if err := row("collection "+c.Name, c.Files.String(), len(c.Texts), where(c, k, all, len(work.Tickets) > 0)); err != nil {
			return err
		}
	}
	if err := row("tickets", project.TicketFiles, len(work.Tickets), "/tickets, and their diaries are /diary"); err != nil {
		return err
	}
	if own != nil {
		own.Attach(r, p)
		if err := folderRows(own.Folders(ctx), row); err != nil {
			return err
		}
	}
	if m := k.Milestone(); m != "" {
		if err := row("milestones", m, len(r.Tags()), "tags"); err != nil {
			return err
		}
	}
	if k.Studio != "" {
		if err := studioRow(ctx, k, row); err != nil {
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
			if err := row(s.name, p, config.Count(p, all), ""); err != nil {
				return err
			}
		}
	}
	if err := row("indexed code", "files whose names have cards", len(n.Paths("")), ""); err != nil {
		return err
	}
	note := "may not run, so names are searched in the text: marginalia names allow"
	if k.Allowed() {
		note = "may run"
	}
	for i, c := range n.Counts("") {
		if err := row("names "+k.Names[i].Use, k.Names[i].Files, c, note); err != nil {
			return err
		}
	}
	if k.Earlier != nil {
		return row("earlier "+k.Earlier.Name, k.Path(k.Earlier.Path), len(r.OldFiles()), "only on this computer")
	}
	return nil
}

// folderRows says what the rules of a script make of the lists.
func folderRows(all map[string]script.Folders, row func(name, value string, files int, note string) error) error {
	for _, at := range slices.Sorted(maps.Keys(all)) {
		f, first := all[at], []string{}
		for _, x := range f.Folders {
			first = append(first, fmt.Sprintf("%s (%d)", x.Title, x.N))
		}
		note := fmt.Sprintf("%d folders on all levels", f.Count())
		switch {
		case f.Error != "":
			note = f.Error
		case len(f.Folders) == 0:
			note = "no folders"
		}
		if err := row("folders "+at, strings.Join(first, ", "), entries(f), note); err != nil {
			return err
		}
	}
	return nil
}

// entries counts what is in a list. One can be in several folders.
func entries(f script.Folders) int {
	seen := map[string]bool{}
	var walk func(script.Folders)
	walk = func(f script.Folders) {
		for _, p := range f.List {
			seen[p] = true
		}
		for _, x := range f.Folders {
			walk(x.Folders)
		}
	}
	walk(f)
	return len(seen)
}

// where says how a reader comes to a collection, and what may be missing there.
func where(c project.Collection, k *config.Config, all []string, tickets bool) string {
	notes := []string{}
	switch {
	case c.Home:
		notes = append(notes, "one by one on the first page")
	case c.Page() == "":
		notes = append(notes, "only in the list of files, because it has no `about`")
	case strings.HasPrefix(c.Page(), "/texts/"):
		notes = append(notes, c.Page()+", because "+strings.TrimPrefix(c.Page(), "/texts")+" is a page of Marginalia itself")
	default:
		notes = append(notes, c.Page())
	}
	if c.Style != "" && !slices.Contains(all, c.Style) {
		notes = append(notes, "there is no file "+c.Style+" for `style`")
	}
	other := 0
	for _, p := range all {
		first := slices.IndexFunc(k.Collections, func(x config.Collection) bool { return x.Has(p) })
		if first >= 0 && k.Collections[first].Name == c.Name && !k.IsText(p) {
			other++
		}
	}
	if other > 0 {
		notes = append(notes, fmt.Sprintf("%d other files fit, but only .md and .html are shown as texts", other))
	}
	if n := strings.ToLower(c.Name); tickets && c.Page() != "" && (n == "diary" || n == "tickets") {
		notes = append(notes, "the bar has a page "+c.Name+" already, of the tickets: choose another name")
	}
	return strings.Join(notes, "; ")
}

// studioRow says whether the studio can be read, because its database belongs to another
// program.
func studioRow(ctx context.Context, k *config.Config, row func(name, value string, files int, note string) error) error {
	s := studio.Open(k.Path(k.Studio))
	a, err := s.Now(ctx)
	switch {
	case err != nil:
		return row("studio", s.Folder, 0, err.Error())
	case !a.There:
		return row("studio", s.Folder, 0, "there is no studio.db yet")
	}
	n := 0
	for _, w := range a.Works {
		for _, r := range w.Rounds {
			n += len(r.Pictures)
		}
	}
	return row("studio", s.Folder, n, fmt.Sprintf("pictures of %d works, and it is /studio", len(a.Works)))
}
