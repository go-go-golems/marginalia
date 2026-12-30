package comments

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/glazed/pkg/middlewares"
	"github.com/go-go-golems/glazed/pkg/types"
	"github.com/go-go-golems/marginalia/cmd/marginalia/cmds/common"
	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/picture"
	"github.com/pkg/errors"
)

const shown = 6 // lines around the commented ones

func deref[T any](p *T) T {
	var none T
	if p == nil {
		return none
	}
	return *p
}

// where a thread is now
func place(e *common.Env, t *comments.Thread) ([]string, int, int, bool) {
	if t.Line == nil {
		return nil, 0, 0, true
	}
	lines := []string{}
	if e.Repo.Known(*t.Path, "") {
		lines = e.Repo.Lines(*t.Path, "")
	}
	a, b, exact := t.Locate(lines)
	return lines, a, b, exact
}

// write a thread with its lines, for somebody who has only this text
func write(w io.Writer, e *common.Env, t *comments.Thread) error {
	var b strings.Builder
	say := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	if lines, first, last, exact := place(e, t); t.Line != nil {
		was := ""
		if !exact {
			was = fmt.Sprintf("  (changed since; it was %d-%d)", *t.Line, *t.End)
		}
		say("=== %s  %s:%d-%d%s", t.ID, *t.Path, first, last, was)
		if !exact {
			for _, s := range t.Quote {
				say("  was | %s", s)
			}
		}
		for i := max(1, first-shown); i <= min(len(lines), last+shown); i++ {
			mark := " "
			if first <= i && i <= last {
				mark = ">"
			}
			say("%s%5d | %s", mark, i, lines[i-1])
		}
	} else if t.Path != nil {
		say("=== %s  %s", t.ID, *t.Path)
		if t.Seen != nil {
			b, err := e.Repo.Bytes(*t.Path, "")
			seen(say, e, t, e.Repo.Full(*t.Path, ""), b, err)
		}
	} else {
		say("=== %s  (a general question)", t.ID)
	}
	if t.Sel != nil {
		say("--- on the words: %s", *t.Sel)
	}
	for _, m := range t.Messages {
		who := "READER"
		if m.Author != comments.Reader {
			who = "LLM"
		}
		if n := deref(m.Name); n != "" {
			who += " (" + n + ")"
		}
		only := ""
		if !m.Ask {
			only = ", to the other people and not to you"
		}
		say("--- %s, %s%s\n%s", who, time.UnixMilli(int64(m.TS*1000)).Format("2006-01-02 15:04"), only, m.Text)
	}
	say("")
	_, err := io.WriteString(w, b.String())
	return err
}

// seen tells where a picture is, and which part of it is meant. It says so in files,
// because an agent can look at those.
func seen(say func(string, ...any), e *common.Env, t *comments.Thread, file string, b []byte, err error) {
	changed := err != nil || picture.Hash(b) != *t.Seen
	size, known := picture.Size(b)
	switch {
	case err != nil:
		say("    picture:  %s, which is gone", file)
	case known:
		say("    picture:  %s  (%d x %d)", file, size.X, size.Y)
	default:
		say("    picture:  %s", file)
	}
	if changed && err == nil {
		say("              It has changed since this was written.")
	}
	if t.Area == nil {
		return
	}
	if a := *t.Area; known && !changed {
		r := a.In(size)
		say("    the area: from %d,%d to %d,%d in it", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
	} else {
		say("    the area: %.0f %% from the left, %.0f %% from the top, %.0f %% wide, %.0f %% high",
			100*a[0], 100*a[1], 100*a[2], 100*a[3])
	}
	if e.Store.HasCutout(t.ID) {
		say("    cut out:  %s", e.Store.Cutout(t.ID))
	}
}

func rows(ctx context.Context, e *common.Env, ts []comments.Thread, gp middlewares.Processor) error {
	for i := range ts {
		t := &ts[i]
		_, first, last, exact := place(e, t)
		state := "answered"
		switch {
		case t.Resolved:
			state = "resolved"
		case t.Waiting:
			state = "waiting"
		case t.Messages[len(t.Messages)-1].Author == comments.Reader:
			state = "among people"
		}
		end := t.Messages[len(t.Messages)-1]
		if err := gp.AddRow(ctx, types.NewRow(
			types.MRP("id", t.ID), types.MRP("state", state), types.MRP("path", deref(t.Path)),
			types.MRP("line", first), types.MRP("end", last), types.MRP("exact", exact),
			types.MRP("messages", len(t.Messages)), types.MRP("name", deref(end.Name)),
			types.MRP("when", time.UnixMilli(int64(end.TS*1000)).Format(time.RFC3339)),
			types.MRP("text", end.Text),
		)); err != nil {
			return err
		}
	}
	return nil
}

func waiting(ctx context.Context, e *common.Env) ([]comments.Thread, error) {
	all, err := e.Store.Threads(ctx, comments.Comment)
	out := all[:0]
	for _, t := range all {
		if t.Waiting {
			out = append(out, t)
		}
	}
	return out, err
}

func one(ctx context.Context, e *common.Env, id string) (*comments.Thread, error) {
	t, err := e.Store.Thread(ctx, id)
	if err == nil && (t == nil || t.Kind != comments.Comment) {
		err = errors.Errorf("there is no comment %s", id)
	}
	return t, err
}

// ---- list

type list struct{ *cmds.CommandDescription }

func newList() *list {
	return &list{cmds.NewCommandDescription("list",
		cmds.WithShort("List the comments, with the last message of each"),
		cmds.WithFlags(common.RepoFlag(),
			fields.New("state", fields.TypeChoice, fields.WithChoices("open", "waiting", "resolved", "all"),
				fields.WithDefault("open"), fields.WithHelp("Which ones")),
			fields.New("path", fields.TypeString, fields.WithHelp("Only those on this file"))),
	)}
}

func (c *list) RunIntoGlazeProcessor(ctx context.Context, v *values.Values, gp middlewares.Processor) error {
	s := &struct {
		State string `glazed:"state"`
		Path  string `glazed:"path"`
	}{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	e, err := common.Open(ctx, v)
	if err != nil {
		return err
	}
	defer e.Close()
	all, err := e.Store.Threads(ctx, comments.Comment)
	if err != nil {
		return err
	}
	some := all[:0]
	for _, t := range all {
		in := map[string]bool{"open": !t.Resolved, "waiting": t.Waiting, "resolved": t.Resolved, "all": true}
		if in[s.State] && (s.Path == "" || s.Path == deref(t.Path)) {
			some = append(some, t)
		}
	}
	return rows(ctx, e, some, gp)
}

// ---- pending and wait

type pending struct {
	*cmds.CommandDescription
	wait bool
}

func newPending() *pending {
	return &pending{cmds.NewCommandDescription("pending",
		cmds.WithShort("Print the comments that wait for an answer"),
		cmds.WithFlags(common.RepoFlag())), false}
}

func newWait() *pending {
	return &pending{cmds.NewCommandDescription("wait",
		cmds.WithShort("Wait until a comment needs an answer, then print it"),
		cmds.WithLong(`It looks at the comments once a second, and the page shows that somebody does.
It ends with the first comment that asks the LLM. Comments among people do not end it.`),
		cmds.WithFlags(common.RepoFlag())), true}
}

func (c *pending) get(ctx context.Context, e *common.Env) ([]comments.Thread, error) {
	for {
		ts, err := waiting(ctx, e)
		if err != nil || len(ts) > 0 || !c.wait {
			return ts, err
		}
		if err := e.Store.Beat(); err != nil {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

func (c *pending) RunIntoWriter(ctx context.Context, v *values.Values, w io.Writer) error {
	e, err := common.Open(ctx, v)
	if err != nil {
		return err
	}
	defer e.Close()
	ts, err := c.get(ctx, e)
	if err != nil {
		return err
	}
	for i := range ts {
		if err := write(w, e, &ts[i]); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(w, "%d waiting for an answer\n", len(ts))
	return err
}

func (c *pending) RunIntoGlazeProcessor(ctx context.Context, v *values.Values, gp middlewares.Processor) error {
	e, err := common.Open(ctx, v)
	if err != nil {
		return err
	}
	defer e.Close()
	ts, err := c.get(ctx, e)
	if err != nil {
		return err
	}
	return rows(ctx, e, ts, gp)
}

// ---- show

type show struct{ *cmds.CommandDescription }

func idArgument() *fields.Definition {
	return fields.New("id", fields.TypeString, fields.WithIsArgument(true), fields.WithRequired(true),
		fields.WithHelp("The id of a comment, such as ffc2dd"))
}

type idSettings struct {
	ID string `glazed:"id"`
}

func newShow() *show {
	return &show{cmds.NewCommandDescription("show",
		cmds.WithShort("Print one comment with its lines and all its messages"),
		cmds.WithFlags(common.RepoFlag()), cmds.WithArguments(idArgument()))}
}

func (c *show) RunIntoWriter(ctx context.Context, v *values.Values, w io.Writer) error {
	s := &idSettings{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	e, err := common.Open(ctx, v)
	if err != nil {
		return err
	}
	defer e.Close()
	t, err := one(ctx, e, s.ID)
	if err != nil {
		return err
	}
	return write(w, e, t)
}

func (c *show) RunIntoGlazeProcessor(ctx context.Context, v *values.Values, gp middlewares.Processor) error {
	s := &idSettings{}
	if err := common.Decode(v, s); err != nil {
		return err
	}
	e, err := common.Open(ctx, v)
	if err != nil {
		return err
	}
	defer e.Close()
	t, err := one(ctx, e, s.ID)
	if err != nil {
		return err
	}
	for _, m := range t.Messages {
		if err := gp.AddRow(ctx, types.NewRow(types.MRP("id", m.ID), types.MRP("author", m.Author),
			types.MRP("name", deref(m.Name)), types.MRP("ask", m.Ask),
			types.MRP("when", time.UnixMilli(int64(m.TS*1000)).Format(time.RFC3339)),
			types.MRP("text", m.Text))); err != nil {
			return err
		}
	}
	return nil
}

var (
	_ cmds.GlazeCommand  = &list{}
	_ cmds.WriterCommand = &pending{}
	_ cmds.GlazeCommand  = &pending{}
	_ cmds.WriterCommand = &show{}
	_ cmds.GlazeCommand  = &show{}
)
