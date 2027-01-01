package htmltext

import "slices"

// level gives 1 for h1 and so on, and 0 for what is no heading.
func (b Block) level() int {
	if len(b.Kind) == 2 && b.Kind[0] == 'h' && b.Kind != "hr" {
		return int(b.Kind[1] - '0')
	}
	return 0
}

// At gives what stands at a place, for a reader of one facet, or of all if it is empty. This
// is one block, or a heading and the beginning of its section: whole blocks, until there are
// that many letters. It is nil if the place is none, or the beginning of the whole text.
func At(all []Block, id, facet string, letters int) []Block {
	i := slices.IndexFunc(all, func(b Block) bool { return slices.Contains(b.IDs, id) })
	if i < 0 || i <= slices.IndexFunc(all, func(b Block) bool { return b.Kind == "h1" }) {
		return nil
	}
	own := all[i].level()
	out, n := []Block{all[i]}, 0
	if own == 0 {
		return out
	}
	for _, b := range all[i+1:] {
		// a heading right below another one still belongs to it
		if l := b.level(); l > 0 && (n > 0 || l <= own) || n >= letters {
			break
		}
		if b.Only == "" || facet == "" || b.Only == facet {
			out = append(out, b)
			if b.level() == 0 {
				n += max(1, len(b.Text))
			}
		}
	}
	return out
}
