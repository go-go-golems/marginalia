// Package scip runs an indexer that writes a SCIP file, such as scip-typescript, and
// reads that file. The format is described at https://github.com/scip-code/scip.
package scip

import (
	"context"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/pkg/errors"
	"github.com/scip-code/scip/bindings/go/scip"
	"google.golang.org/protobuf/proto"
)

// Scip has the program and its words. {out} in them stands for the file to write.
type Scip struct{ Command []string }

var _ source.Source = Scip{}

func (s Scip) Read(ctx context.Context, in source.Input) (*source.Facts, error) {
	d, err := os.MkdirTemp("", "marginalia-scip-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(d) }()
	to, words := filepath.Join(d, "index.scip"), slices.Clone(s.Command)
	for i := range words {
		words[i] = strings.ReplaceAll(words[i], config.Out, to)
	}
	if _, err := source.Run(ctx, in.Root, words, source.Paths(in.Files)); err != nil {
		return nil, err
	}
	b, err := os.ReadFile(to) // #nosec G304 -- our own folder
	if err != nil {
		return nil, errors.Errorf("%s did not write its index", words[0])
	}
	var x scip.Index
	if err := proto.Unmarshal(b, &x); err != nil {
		return nil, errors.Wrap(err, "read the index")
	}
	return facts(&x, in)
}

// inside gives the place of the indexed project in the repository, such as web.
func inside(project, root string) (string, error) {
	u, err := url.Parse(project)
	if err != nil || u.Path == "" {
		return "", errors.Errorf("the index is for %q, which is not a folder", project)
	}
	at, err := filepath.EvalSymlinks(u.Path)
	if err != nil {
		return "", errors.Wrap(err, "the folder of the index")
	}
	if root, err = filepath.EvalSymlinks(root); err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, at)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", errors.Errorf("the index is for %s, outside of the repository", at)
	}
	return rel, nil
}

func facts(x *scip.Index, in source.Input) (*source.Facts, error) {
	in_, err := inside(x.GetMetadata().GetProjectRoot(), in.Root)
	if err != nil {
		return nil, err
	}
	f, functions := &source.Facts{Read: map[string]bool{}}, map[string]bool{}
	taken := map[spot]bool{}
	docs := []*document{}
	for _, d := range x.Documents {
		p := path.Join(in_, d.RelativePath)
		if !source.Has(in.Files, p) {
			continue
		}
		f.Read[p] = true
		docs = append(docs, &document{Document: d, path: p, lines: in.Lines(p)})
	}
	for _, d := range docs {
		about := map[string]*scip.SymbolInformation{}
		for _, s := range d.Symbols {
			about[s.Symbol] = s
		}
		for _, o := range d.Occurrences {
			if o.SymbolRoles&int32(scip.SymbolRole_Definition) == 0 {
				continue
			}
			s, name, ok := d.at(o)
			kind := kindOf(about[o.Symbol], o)
			if !ok || kind == "" || taken[s] {
				continue
			}
			taken[s] = true
			k := source.Def{Key: d.key(o.Symbol), Name: name, Kind: kind, Path: d.path, Line: s.line, Col: s.col,
				First: s.line, Last: s.line}
			if w := around(o); w != nil {
				k.First, k.Last = int(w.Start.Line)+1, int(w.End.Line)+1
			} else if kind == "function" {
				k.Last = 0
			}
			functions[k.Key] = functions[k.Key] || kind == "function"
			f.Defs = append(f.Defs, k)
		}
	}
	known := map[string]string{}
	for _, k := range f.Defs {
		known[k.Key] = k.Name
	}
	for _, d := range docs {
		for _, o := range d.Occurrences {
			s, name, ok := d.at(o)
			k := d.key(o.Symbol)
			// of an import under another name, only the word that is meant is a link
			if !ok || taken[s] || known[k] != name {
				continue
			}
			taken[s] = true
			f.Uses = append(f.Uses, source.Use{Key: k, Path: d.path, Line: s.line, Col: s.col,
				Call: functions[k] && called(d.lines[s.line-1], s.col, name)})
		}
	}
	source.Ends(f.Defs, in.Lines)
	return f, nil
}

type document struct {
	*scip.Document
	path  string
	lines []string
}

type spot struct {
	path      string
	line, col int
}

// key: "local 4" is another thing in each file.
func (d *document) key(symbol string) string {
	if strings.HasPrefix(symbol, "local ") {
		return d.path + " " + symbol
	}
	return symbol
}

// at gives the place and the word there.
func (d *document) at(o *scip.Occurrence) (spot, string, bool) {
	r, err := span(o.GetSingleLineRange(), o.GetMultiLineRange(), o.Range) //nolint:staticcheck // most indexers still write it
	if err != nil || r.Start.Line != r.End.Line || int(r.Start.Line) >= len(d.lines) || r.Start.Line < 0 {
		return spot{}, "", false
	}
	s := d.lines[r.Start.Line]
	from, to := d.column(s, r.Start.Character), d.column(s, r.End.Character)
	word := []rune(s)
	if to > len(word)+1 || from >= to {
		return spot{}, "", false
	}
	name := string(word[from-1 : to-1])
	return spot{d.path, int(r.Start.Line) + 1, from}, name, source.Stands(d.lines, int(r.Start.Line)+1, from, name)
}

func (d *document) column(s string, n int32) int {
	switch d.PositionEncoding {
	case scip.PositionEncoding_UTF8CodeUnitOffsetFromLineStart:
		return source.FromBytes(s, int(n))
	case scip.PositionEncoding_UTF32CodeUnitOffsetFromLineStart:
		return int(n) + 1
	case scip.PositionEncoding_UTF16CodeUnitOffsetFromLineStart, scip.PositionEncoding_UnspecifiedPositionEncoding:
	}
	return source.FromUTF16(s, int(n)) // what is not said is mostly this
}

func span(one *scip.SingleLineRange, more *scip.MultiLineRange, old []int32) (*scip.Range, error) {
	at := func(a, b, c, d int32) (*scip.Range, error) {
		return &scip.Range{Start: scip.Position{Line: a, Character: b}, End: scip.Position{Line: c, Character: d}}, nil
	}
	switch {
	case one != nil:
		return at(one.Line, one.StartCharacter, one.Line, one.EndCharacter)
	case more != nil:
		return at(more.StartLine, more.StartCharacter, more.EndLine, more.EndCharacter)
	case len(old) == 3:
		return at(old[0], old[1], old[0], old[2])
	case len(old) == 4:
		return at(old[0], old[1], old[2], old[3])
	}
	return nil, errors.New("no range")
}

// around gives the whole definition, if the indexer says it.
func around(o *scip.Occurrence) *scip.Range {
	r, err := span(o.GetSingleLineEnclosingRange(), o.GetMultiLineEnclosingRange(), o.EnclosingRange) //nolint:staticcheck // as above
	if err != nil {
		return nil
	}
	return r
}

func kindOf(s *scip.SymbolInformation, o *scip.Occurrence) string {
	local := strings.HasPrefix(o.Symbol, "local ")
	switch s.GetKind() { //nolint:exhaustive // there are ninety; the rest is told by the symbol
	case scip.SymbolInformation_Function, scip.SymbolInformation_Method, scip.SymbolInformation_Constructor,
		scip.SymbolInformation_StaticMethod, scip.SymbolInformation_AbstractMethod, scip.SymbolInformation_Getter,
		scip.SymbolInformation_Setter, scip.SymbolInformation_TraitMethod, scip.SymbolInformation_ProtocolMethod:
		return "function"
	case scip.SymbolInformation_Constant, scip.SymbolInformation_Variable, scip.SymbolInformation_StaticVariable:
		switch {
		case around(o) != nil: // const add = (a, b) => a + b
			return "function"
		case local:
			return "local"
		case s.Kind == scip.SymbolInformation_Constant:
			return "constant"
		}
		return "variable"
	case scip.SymbolInformation_EnumMember:
		return "constant"
	case scip.SymbolInformation_Property, scip.SymbolInformation_Field, scip.SymbolInformation_StaticField,
		scip.SymbolInformation_StaticProperty:
		return "member"
	case scip.SymbolInformation_Parameter, scip.SymbolInformation_TypeParameter,
		scip.SymbolInformation_SelfParameter:
		return "parameter"
	case scip.SymbolInformation_File, scip.SymbolInformation_Module, scip.SymbolInformation_Namespace,
		scip.SymbolInformation_Package:
		return ""
	case scip.SymbolInformation_Macro:
		return "macro"
	}
	// what a symbol ends with says what it is: add(). Cart# name. (x) [T] shop/
	switch t := o.Symbol; {
	case local:
		return "local"
	case strings.HasSuffix(t, ")."):
		return "function"
	case strings.HasSuffix(t, "#"):
		return "type"
	case strings.HasSuffix(t, "."):
		return "variable"
	case strings.HasSuffix(t, ")"), strings.HasSuffix(t, "]"):
		return "parameter"
	case strings.HasSuffix(t, "!"):
		return "macro"
	}
	return ""
}

var generic = regexp.MustCompile(`^<[^()]*>`) // first<Tile>(all)

// called: SCIP does not tell a call from another use. It is one before "(", and for a
// component of React behind "<".
func called(s string, col int, name string) bool {
	r := []rune(s)
	rest := generic.ReplaceAllString(string(r[col-1+len([]rune(name)):]), "")
	rest = strings.TrimLeft(rest, " ?.!")
	return strings.HasPrefix(rest, "(") || (col > 1 && r[col-2] == '<')
}
