// Package lines runs a command that prints definitions and uses as JSON, one in a line.
package lines

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"slices"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/pkg/errors"
)

// Lines has the program and its words. It gets the paths on its input, one in a line.
type Lines struct{ Command []string }

var _ source.Source = Lines{}

type line struct {
	Def  string `json:"def"`
	Use  string `json:"use"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	Of   string `json:"of"`
	Path string `json:"path"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
	Last int    `json:"last"`
	Call bool   `json:"call"`
}

func (l Lines) Read(ctx context.Context, in source.Input) (*source.Facts, error) {
	out, err := source.Run(ctx, in.Root, l.Command, source.Paths(in.Files))
	if err != nil {
		return nil, err
	}
	return parse(out, in)
}

func parse(out []byte, in source.Input) (*source.Facts, error) {
	f, names := &source.Facts{Read: map[string]bool{}}, map[string]string{}
	var open []int // uses without a column
	r := bufio.NewReader(bytes.NewReader(out))
	for n := 1; ; n++ {
		b, err := r.ReadBytes('\n')
		if err != nil && err != io.EOF {
			return nil, err
		}
		if len(bytes.TrimSpace(b)) > 0 {
			x, e := one(b)
			if e != nil {
				return nil, errors.Wrapf(e, "line %d of its output", n)
			}
			f.Read[x.Path] = true
			if x.Def != "" {
				names[x.Def] = x.Name
				f.Defs = append(f.Defs, source.Def{Key: x.Def, Name: x.Name, Kind: x.Kind, Of: x.Of, Path: x.Path,
					Line: x.Line, Col: column(in, x, x.Name), First: x.Line, Last: x.Last})
			} else {
				if x.Col == 0 {
					open = append(open, len(f.Uses))
				}
				f.Uses = append(f.Uses, source.Use{Key: x.Use, Path: x.Path, Line: x.Line, Col: x.Col, Call: x.Call})
			}
		}
		if err == io.EOF {
			break
		}
	}
	for _, i := range open {
		u := &f.Uses[i]
		u.Col = column(in, line{Path: u.Path, Line: u.Line}, names[u.Key])
	}
	source.Ends(f.Defs, in.Lines)
	return f, nil
}

func one(b []byte) (line, error) {
	var x line
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields() // a spelling mistake must not do nothing silently
	if err := d.Decode(&x); err != nil {
		return x, err
	}
	switch {
	case (x.Def == "") == (x.Use == ""):
		return x, errors.New(`it needs either "def" or "use"`)
	case x.Path == "" || x.Line < 1 || x.Col < 0:
		return x, errors.New(`"path" and "line" are missing or wrong`)
	case x.Def != "" && x.Name == "":
		return x, errors.New(`a definition needs "name"`)
	case x.Def != "" && !slices.Contains(source.Kinds, x.Kind):
		return x, errors.Errorf("the kind %q is not one of %s", x.Kind, strings.Join(source.Kinds, ", "))
	}
	return x, nil
}

// column gives the first place of the name if the command does not say it.
func column(in source.Input, x line, name string) int {
	if ls := in.Lines(x.Path); x.Col == 0 && x.Line <= len(ls) {
		return source.Column(ls[x.Line-1], name)
	}
	return x.Col
}
