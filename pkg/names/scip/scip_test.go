package scip

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/scip-code/scip/bindings/go/scip"
	"github.com/stretchr/testify/require"
)

const (
	dock = "/* 🚀 */ export const tile = <T,>(x: T) => x;\nexport type Tile = string;\n"
	view = "import { tile as t, type Tile } from './dock';\nconst a = tile<Tile>('🚀'), b = <View />;\nfunction View() {}\n"
)

func TestFacts(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "web"), 0o700))
	texts := map[string]string{"web/dock.ts": dock, "web/view.tsx": view}
	in := source.Input{Root: root, Files: []string{"web/dock.ts", "web/view.tsx"},
		Lines: func(p string) []string { return strings.Split(texts[p], "\n") }}
	def := int32(scip.SymbolRole_Definition)
	one := func(a, b, c int32) *scip.Occurrence_SingleLineRange {
		return &scip.Occurrence_SingleLineRange{SingleLineRange: &scip.SingleLineRange{Line: a, StartCharacter: b, EndCharacter: c}}
	}
	x := &scip.Index{Metadata: &scip.Metadata{ProjectRoot: "file://" + root + "/web"}, Documents: []*scip.Document{
		{RelativePath: "view.tsx", PositionEncoding: scip.PositionEncoding_UTF16CodeUnitOffsetFromLineStart,
			Occurrences: []*scip.Occurrence{
				{Range: []int32{0, 9, 13}, Symbol: "s dock/tile."},
				{Range: []int32{0, 17, 18}, Symbol: "s dock/tile."}, // t is another word
				{Range: []int32{1, 10, 14}, Symbol: "s dock/tile."},
				{TypedRange: one(1, 15, 19), Symbol: "s dock/Tile#"},
				{Range: []int32{1, 33, 37}, Symbol: "s view/View()."},
				{Range: []int32{1, 33, 37}, Symbol: "s other"}, // a second one at the same place
				{TypedRange: one(2, 9, 13), Symbol: "s view/View().", SymbolRoles: def},
				{Range: []int32{1, 6, 7}, Symbol: "local 1", SymbolRoles: def},
				{Range: []int32{90, 6, 7}, Symbol: "local 1"},
			}},
		{RelativePath: "dock.ts", PositionEncoding: scip.PositionEncoding_UTF16CodeUnitOffsetFromLineStart,
			Symbols: []*scip.SymbolInformation{{Symbol: "s dock/tile.", Kind: scip.SymbolInformation_Constant}},
			Occurrences: []*scip.Occurrence{
				{Range: []int32{0, 22, 26}, Symbol: "s dock/tile.", SymbolRoles: def, EnclosingRange: []int32{0, 9, 1, 0}},
				{Range: []int32{1, 12, 16}, Symbol: "s dock/Tile#", SymbolRoles: def},
			}},
		{RelativePath: "../../../etc/passwd"},
	}}
	f, err := facts(x, in)
	require.NoError(t, err)
	require.Equal(t, map[string]bool{"web/dock.ts": true, "web/view.tsx": true}, f.Read)
	require.ElementsMatch(t, []source.Def{
		{Key: "s dock/tile.", Name: "tile", Kind: "function", Path: "web/dock.ts", Line: 1, Col: 22, First: 1, Last: 2},
		{Key: "s dock/Tile#", Name: "Tile", Kind: "type", Path: "web/dock.ts", Line: 2, Col: 13, First: 2, Last: 2},
		{Key: "s view/View().", Name: "View", Kind: "function", Path: "web/view.tsx", Line: 3, Col: 10, First: 3, Last: 4},
		{Key: "web/view.tsx local 1", Name: "a", Kind: "local", Path: "web/view.tsx", Line: 2, Col: 7, First: 2, Last: 2},
	}, f.Defs)
	require.ElementsMatch(t, []source.Use{
		{Key: "s dock/tile.", Path: "web/view.tsx", Line: 1, Col: 10},
		{Key: "s dock/tile.", Path: "web/view.tsx", Line: 2, Col: 11, Call: true},
		{Key: "s dock/Tile#", Path: "web/view.tsx", Line: 2, Col: 16},
		{Key: "s view/View().", Path: "web/view.tsx", Line: 2, Col: 33, Call: true},
	}, f.Uses)
	x.Metadata.ProjectRoot = "file:///"
	_, err = facts(x, in)
	require.ErrorContains(t, err, "outside of the repository")
}
