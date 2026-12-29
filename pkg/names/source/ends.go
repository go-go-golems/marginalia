package source

import "slices"

// Ends gives an end to functions that have none: the line before the next one.
func Ends(defs []Def, lines func(string) []string) {
	by := map[string][]*Def{}
	for i := range defs {
		if defs[i].Kind == "function" {
			by[defs[i].Path] = append(by[defs[i].Path], &defs[i])
		}
	}
	for p, all := range by {
		slices.SortStableFunc(all, func(a, b *Def) int { return a.Line - b.Line })
		for i, d := range all {
			switch {
			case d.Last > 0:
			case i+1 < len(all):
				d.Last = max(d.Line, all[i+1].Line-1)
			default:
				d.Last = len(lines(p))
			}
		}
	}
}
