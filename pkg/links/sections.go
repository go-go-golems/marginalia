package links

import (
	"regexp"
	"strings"
)

// Section is a part of a Markdown text, from its heading to the next one of any level.
type Section struct {
	Level int // of the heading, 1 for #
	Title string
	First int // the line of the heading, from 1
	Last  int
}

var (
	heading = regexp.MustCompile(`^(#{1,6}) +(.*?)[ #]*$`)
	fence   = regexp.MustCompile("^\\s*(```+|~~~+)\\s*(.*)$")
	styled  = regexp.MustCompile("[`*]|\\]\\([^)]*\\)|\\[")
)

// Sections divides a text at its headings. What looks like one inside of code is none.
func Sections(lines []string) []Section {
	out, inside := []Section{}, ""
	for i, l := range lines {
		if m := fence.FindStringSubmatch(l); m != nil {
			switch {
			case inside == "":
				inside = m[1]
			case m[1][0] == inside[0] && len(m[1]) >= len(inside) && m[2] == "":
				inside = ""
			}
			continue
		}
		if m := heading.FindStringSubmatch(l); m != nil && inside == "" {
			if n := len(out); n > 0 {
				out[n-1].Last = i
			}
			out = append(out, Section{len(m[1]), strings.TrimSpace(styled.ReplaceAllString(m[2], "")), i + 1, len(lines)})
		}
	}
	return out
}
