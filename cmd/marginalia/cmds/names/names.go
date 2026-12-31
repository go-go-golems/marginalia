// Package names is the index of the source on the command line: what a name is, who
// calls it and where it is used. It needs no server.
package names

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func NewGroup() (*cobra.Command, error) {
	g := &cobra.Command{Use: "names", Short: "Look up functions, types and other names of the source"}
	return g, common.Add(g, newFind(), newShow(), newCheck(), newAllow())
}

func index(ctx context.Context, v *values.Values) (*names.Names, error) {
	c, err := common.Config(ctx, v)
	if err != nil {
		return nil, err
	}
	r, err := repo.New(c)
	if err != nil {
		return nil, err
	}
	n := names.New(c, r)
	n.Quiet()
	return n, nil
}

// ---- find

type find struct{ *cmds.CommandDescription }

func newFind() *find {
	return &find{cmds.NewCommandDescription("find",
		cmds.WithShort("List the names that contain a word"),
		cmds.WithLong("At most 40, those that begin with it first. The id is what `names show` takes."),
		cmds.WithFlags(common.RepoFlag()),
		cmds.WithArguments(fields.New("word", fields.TypeString, fields.WithIsArgument(true), fields.WithRequired(true),
			fields.WithHelp("Two letters or more"))),
	)}
}

func (c *find) RunIntoGlazeProcessor(ctx context.Context, v *values.Values, gp middlewares.Processor) error {
	s := &struct {
		Word string `glazed:"word"`
	}{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	n, err := index(ctx, v)
	if err != nil {
		return err
	}
	defer n.Close()
	if _, err := watch(ctx, n); err != nil {
		return err
	}
	for _, b := range n.Find(s.Word) {
		if err := gp.AddRow(ctx, types.NewRow(types.MRP("name", b.Name), types.MRP("kind", b.Kind),
			types.MRP("path", b.Path), types.MRP("line", b.Line), types.MRP("id", b.ID))); err != nil {
			return err
		}
	}
	return nil
}

// ---- show

type show struct{ *cmds.CommandDescription }

func newShow() *show {
	return &show{cmds.NewCommandDescription("show",
		cmds.WithShort("Print what is known about a name: its text, its callers and every use"),
		cmds.WithFlags(common.RepoFlag()),
		cmds.WithArguments(fields.New("name", fields.TypeString, fields.WithIsArgument(true), fields.WithRequired(true),
			fields.WithHelp("An id from `names find`, or a name. Of several with this name, the first is taken"))),
	)}
}

func (c *show) RunIntoWriter(ctx context.Context, v *values.Values, w io.Writer) error {
	s := &struct {
		Name string `glazed:"name"`
	}{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	n, err := index(ctx, v)
	if err != nil {
		return err
	}
	defer n.Close()
	x, err := watch(ctx, n)
	if err != nil {
		return err
	}
	others := []names.Brief{}
	d := x.Detail(s.Name)
	if d == nil {
		for _, b := range n.Find(s.Name) {
			if b.Name == s.Name {
				others = append(others, b)
			}
		}
		if len(others) == 0 {
			return errors.Errorf("there is no name %s; `marginalia names find` searches for a part of one", s.Name)
		}
		if d = x.Detail(others[0].ID); d == nil {
			d = n.OldDetail(others[0].ID)
		}
	}
	return write(w, d, others)
}

func write(w io.Writer, d *names.Detail, others []names.Brief) error {
	var b strings.Builder
	say := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	of := ""
	if d.Of != "" {
		of = " of " + d.Of
	}
	say("%s%s %s  %s:%d", d.Kind, of, d.Name, d.Path, d.Line)
	for _, a := range d.Also {
		say("also declared in %v:%v", a[0], a[1])
	}
	if d.How == "text" {
		say("(found by searching the text, without a compiler)")
	}
	for _, c := range d.Comments {
		say("\n%s", c[0])
	}
	say("\n%s", d.Code)
	list := func(title string, lines []string) {
		if len(lines) > 0 {
			say("\n%s\n  %s", title, strings.Join(lines, "\n  "))
		}
	}
	calls, uses, rest := []string{}, []string{}, []string{}
	for _, c := range d.Calls {
		calls = append(calls, fmt.Sprintf("%s  %s:%d", c.Name, c.Path, c.Line))
	}
	for _, u := range d.Uses {
		by := ""
		if u[4] != "" {
			by = fmt.Sprintf("  in %v()", u[4])
		}
		uses = append(uses, fmt.Sprintf("%v:%v%s | %v", u[0], u[1], by, u[2]))
	}
	for _, o := range others[min(1, len(others)):] {
		rest = append(rest, o.ID)
	}
	list("calls", calls)
	list("used in", uses)
	list("others with this name", rest)
	_, err := io.WriteString(w, b.String())
	return errors.Wrap(err, "write")
}
