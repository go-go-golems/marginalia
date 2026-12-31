// Package common has what every command needs: the repository that it is about.
package common

import (
	"context"
	"io"
	"os"
	"strings"

	"github.com/go-go-golems/glazed/pkg/cli"
	"github.com/go-go-golems/glazed/pkg/cmds"
	"github.com/go-go-golems/glazed/pkg/cmds/fields"
	"github.com/go-go-golems/glazed/pkg/cmds/schema"
	"github.com/go-go-golems/glazed/pkg/cmds/values"
	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/go-go-golems/marginalia/pkg/script"
	"github.com/go-go-golems/marginalia/pkg/studio"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

type repoSettings struct {
	Repo string `glazed:"repo"`
}

// RepoFlag names the repository. Without it, it is the one we are in.
func RepoFlag() *fields.Definition {
	return fields.New("repo", fields.TypeString, fields.WithDefault("."),
		fields.WithHelp("A folder in the repository"))
}

// Decode reads the settings of a command.
func Decode(v *values.Values, into any) error {
	return v.DecodeSectionInto(schema.DefaultSlug, into)
}

// Config is for a command that needs the settings only.
func Config(ctx context.Context, v *values.Values) (*config.Config, error) {
	c, s, err := Load(ctx, v)
	if s != nil {
		s.Close()
	}
	return c, err
}

// Load gives the settings, and the script from which they come, or nil.
func Load(ctx context.Context, v *values.Values) (*config.Config, *script.Script, error) {
	s := &repoSettings{}
	if err := Decode(v, s); err != nil {
		return nil, nil, err
	}
	root, err := config.FindRoot(s.Repo)
	if err != nil {
		return nil, nil, err
	}
	return script.Load(ctx, root)
}

// Env is an opened repository.
type Env struct {
	Config *config.Config
	Repo   *repo.Repo
	Store  *comments.Store
	Studio *studio.Studio // or nil
	Script *script.Script // or nil
}

func Open(ctx context.Context, v *values.Values) (*Env, error) {
	c, own, err := Load(ctx, v)
	if err != nil {
		return nil, err
	}
	e := &Env{Config: c, Script: own}
	if e.Repo, err = repo.New(c); err == nil {
		e.Store, err = comments.Open(ctx, c.Path(c.Data))
	}
	if err != nil {
		e.Close()
		return nil, err
	}
	if c.Studio != "" {
		e.Studio = studio.Open(c.Path(c.Studio))
	}
	return e, nil
}

func (e *Env) Close() {
	if e.Store != nil {
		_ = e.Store.Close()
	}
	if e.Script != nil {
		e.Script.Close()
	}
}

// Add builds commands and puts them under a parent. One that can print both text and
// rows prints text, unless --with-glaze-output asks for rows.
func Add(parent *cobra.Command, all ...cmds.Command) error {
	for _, c := range all {
		_, rows := c.(cmds.GlazeCommand)
		_, bare := c.(cmds.BareCommand)
		_, writes := c.(cmds.WriterCommand)
		options := []cli.CobraOption{
			cli.WithParserConfig(cli.CobraParserConfig{ShortHelpSections: []string{schema.DefaultSlug}}),
		}
		if rows && (bare || writes) {
			options = append(options, cli.WithDualMode(true))
		}
		cmd, err := cli.BuildCobraCommandFromCommand(c, options...)
		if err != nil {
			return errors.Wrap(err, c.Description().Name)
		}
		parent.AddCommand(cmd)
	}
	return nil
}

// Input gives the text on standard input.
func Input() (string, error) {
	b, err := io.ReadAll(os.Stdin)
	text := strings.TrimSpace(string(b))
	if err == nil && text == "" {
		err = errors.New("there is nothing on standard input")
	}
	return text, err
}
