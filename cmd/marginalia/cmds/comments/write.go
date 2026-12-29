package comments

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/pkg/errors"
)

// ---- reply and resolve

type onOne struct {
	*cmds.CommandDescription
	do func(ctx context.Context, e *common.Env, id string) error
}

var (
	_ cmds.BareCommand   = &onOne{}
	_ cmds.WriterCommand = &ask{}
)

func newReply() *onOne {
	return &onOne{cmds.NewCommandDescription("reply",
		cmds.WithShort("Answer a comment with the text on standard input"),
		cmds.WithLong(`The text is Markdown. A file with a line, such as boot/image.c:90, and a name
with brackets, such as map(), become links.

Example:

    marginalia comments reply ffc2dd <<'END'
    Because boot/image.c:90 has mapped it already.
    END`),
		cmds.WithFlags(common.RepoFlag()), cmds.WithArguments(idArgument())),
		func(ctx context.Context, e *common.Env, id string) error {
			text, err := common.Input()
			if err != nil {
				return err
			}
			return e.Store.Say(ctx, id, comments.Draft{Text: text, Author: comments.LLM, Ask: true})
		}}
}

func newResolve() *onOne {
	return &onOne{cmds.NewCommandDescription("resolve",
		cmds.WithShort("Mark a comment as resolved"),
		cmds.WithFlags(common.RepoFlag()), cmds.WithArguments(idArgument())),
		func(ctx context.Context, e *common.Env, id string) error {
			return e.Store.Resolve(ctx, id, true)
		}}
}

func (c *onOne) Run(ctx context.Context, v *values.Values) error {
	s := &idSettings{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	e, err := common.Open(ctx, v)
	if err != nil {
		return err
	}
	defer e.Close()
	if _, err := one(ctx, e, s.ID); err != nil {
		return err
	}
	return c.do(ctx, e, s.ID)
}

// ---- ask

type ask struct{ *cmds.CommandDescription }

func newAsk() *ask {
	return &ask{cmds.NewCommandDescription("ask",
		cmds.WithShort("Begin a comment on some lines, with the text on standard input"),
		cmds.WithFlags(common.RepoFlag()),
		cmds.WithArguments(
			fields.New("path", fields.TypeString, fields.WithIsArgument(true), fields.WithRequired(true),
				fields.WithHelp("A file, from the top of the repository")),
			fields.New("lines", fields.TypeString, fields.WithIsArgument(true), fields.WithRequired(true),
				fields.WithHelp("A line, or two with a - between them: 12-14")),
		))}
}

func span(s string) (int, int, error) {
	a, b, two := strings.Cut(s, "-")
	first, err := strconv.Atoi(a)
	last := first
	if err == nil && two {
		last, err = strconv.Atoi(b)
	}
	if err != nil || first < 1 {
		return 0, 0, errors.Errorf("%q is not a line, such as 12, or lines, such as 12-14", s)
	}
	return first, last, nil
}

func (c *ask) RunIntoWriter(ctx context.Context, v *values.Values, w io.Writer) error {
	s := &struct {
		Path  string `glazed:"path"`
		Lines string `glazed:"lines"`
	}{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	first, last, err := span(s.Lines)
	if err != nil {
		return err
	}
	e, err := common.Open(ctx, v)
	if err != nil {
		return err
	}
	defer e.Close()
	if !e.Repo.Known(s.Path, "") {
		return errors.Errorf("there is no file %s", s.Path)
	}
	text, err := common.Input()
	if err != nil {
		return err
	}
	id, err := e.Store.NewThread(ctx, comments.Comment, comments.Place{
		Path: s.Path, Line: first, End: last, Lines: e.Repo.Lines(s.Path, ""), Commit: e.Repo.Head(),
	}, comments.Draft{Text: text, Author: comments.LLM, Ask: true})
	if err == nil {
		_, err = fmt.Fprintln(w, id)
	}
	return err
}
