package fulltext

import (
	"math/bits"
	"regexp"
	"strings"
)

// A section is what stands between two headings of a text. The index has one entry for each.
type section struct {
	line     int    // its first line: that of the heading, or 1
	from, to int    // where it is in the text
	title    string // its heading, or ""
	above    string // the headings above it
}

var (
	heading = regexp.MustCompile(`^(#{1,6})[ \t]+(.+)`)
	fence   = regexp.MustCompile("^\\s*(```+|~~~+)")
)

// cut divides a text in Markdown. A # in a listing is no heading.
func cut(s string) []section {
	type open struct {
		level int
		title string
	}
	out, way, listing := []section{{line: 1}}, []open{}, ""
	for at, line := 0, 1; at < len(s); line++ {
		to := end(s, at)
		l := s[at:to]
		if m := fence.FindStringSubmatch(l); m != nil {
			switch {
			case listing == "":
				listing = m[1]
			case strings.HasPrefix(m[1], listing):
				listing = ""
			}
		} else if m := heading.FindStringSubmatch(l); m != nil && listing == "" {
			for len(way) > 0 && way[len(way)-1].level >= len(m[1]) {
				way = way[:len(way)-1]
			}
			above := []string{}
			for _, o := range way {
				above = append(above, o.title)
			}
			out[len(out)-1].to = at
			title := strings.TrimSpace(m[2])
			out = append(out, section{line: line, from: at, title: title, above: strings.Join(above, "\n")})
			way = append(way, open{len(m[1]), title})
		}
		at = to + 1
	}
	out[len(out)-1].to = len(s)
	if len(out) > 1 && strings.TrimSpace(s[:out[0].to]) == "" { // nothing is before the first heading
		out = out[1:]
	}
	return out
}

// end is where the line ends in which i is.
func end(s string, i int) int {
	if j := strings.IndexByte(s[i:], '\n'); j >= 0 {
		return i + j
	}
	return len(s)
}

// What a place is worth.
const (
	inHeading = 0.35
	together  = 0.32 // the words as they were typed
	near      = 0.3  // all within three lines
	spread    = 0.2  // all in one section
	below     = 0.15 // some of them only in the headings above it
)

// place finds the best line of a section for these words: what it is worth, or 0 if the section
// lacks one of them. In a text of blocks, each line is a paragraph of its own. Of two lines that
// are as good, the one with more of the words is taken, and then the first. above is the title of
// the text and the headings around the section, in small letters.
func place(low, above string, title bool, words []typed, blocks bool) (int, float64) {
	type line struct {
		has   uint64 // a bit for each word
		typed bool   // all of them, as they were typed
		empty bool
	}
	begins, lines := []int{}, []line{}
	for at := 0; at <= len(low); {
		to := end(low, at)
		begins, lines = append(begins, at), append(lines, line{empty: strings.TrimSpace(low[at:to]) == ""})
		at = to + 1
	}
	mark := func(t typed, f func(l *line)) {
		n := 0
		t.in(low, func(at int) bool {
			for n+1 < len(begins) && begins[n+1] <= at {
				n++
			}
			f(&lines[n])
			return true
		})
	}
	all, missing := uint64(1)<<len(words)-1, uint64(0)
	for i, w := range words {
		found := false
		mark(w, func(l *line) { l.has, found = l.has|1<<i, true })
		if !found {
			if missing |= 1 << i; missing == all || !w.stands(above) {
				return 0, 0
			}
		}
	}
	if title && lines[0].has == all {
		return 0, inHeading
	}
	// what stands in a line with those before and behind it, but not across an empty line
	about := make([]uint64, len(lines))
	dense := false
	for i, l := range lines {
		if about[i] = l.has; l.has == 0 || blocks {
			dense = dense || l.has == all
			continue
		}
		if i > 0 && !lines[i-1].empty {
			about[i] |= lines[i-1].has
		}
		if i+1 < len(lines) && !lines[i+1].empty {
			about[i] |= lines[i+1].has
		}
		dense = dense || about[i] == all
	}
	if dense && len(words) > 1 {
		mark(typed{word: joined(words)}, func(l *line) { l.typed = true })
	}
	best, value, most := 0, 0.0, 0
	for i, l := range lines {
		if l.has == 0 {
			continue
		}
		v, own := spread, bits.OnesCount64(l.has)
		switch {
		case missing != 0:
			v = below
		case l.typed:
			v = together
		case about[i] == all:
			v = near
		}
		if v > value || v == value && own > most {
			best, value, most = i, v, own
		}
	}
	return best, value
}

func joined(words []typed) string {
	all := []string{}
	for _, w := range words {
		all = append(all, w.word)
	}
	return strings.Join(all, " ")
}
