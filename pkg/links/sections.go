package links

import (
	"regexp"
	"slices"
	"strings"
)

// Section is a part of a Markdown text that begins with a heading.
type Section struct {
	Level int // of the heading, 1 for #
	Title string
	First int // the line of the heading, from 1
	Last  int // the line before the next heading of any level
	End   int // the last line with all sections inside of it
}

var (
	heading = regexp.MustCompile(`^(#{1,6}) +(.*?)[ #]*$`)
	fence   = regexp.MustCompile("^\\s*(```+|~~~+)\\s*(.*)$")
	styled  = regexp.MustCompile("[`*]|\\]\\([^)]*\\)|\\[")
)

// Sections divides a text at its headings. What looks like one between the --- at the top
// or inside of code is none.
func Sections(lines []string) []Section {
	out, inside, begin := []Section{}, "", 0
	if len(lines) > 0 && lines[0] == "---" {
		begin = slices.Index(lines[1:], "---") + 2
	}
	for i := begin; i < len(lines); i++ {
		if m := fence.FindStringSubmatch(lines[i]); m != nil {
			switch {
			case inside == "":
				inside = m[1]
			case m[1][0] == inside[0] && len(m[1]) >= len(inside) && m[2] == "":
				inside = ""
			}
			continue
		}
		m := heading.FindStringSubmatch(lines[i])
		if m == nil || inside != "" {
			continue
		}
		for j := range out {
			if out[j].Last == len(lines) {
				out[j].Last = i
			}
			if out[j].End == len(lines) && out[j].Level >= len(m[1]) {
				out[j].End = i
			}
		}
		out = append(out, Section{len(m[1]), strings.TrimSpace(styled.ReplaceAllString(m[2], "")), i + 1, len(lines), len(lines)})
	}
	return out
}
