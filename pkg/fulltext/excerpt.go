package fulltext

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// around gives a line with those before and behind it, but not across an empty line.
func around(s string, from, to int) string {
	if from > 1 {
		if b := strings.LastIndexByte(s[:from-1], '\n') + 1; strings.TrimSpace(s[b:from-1]) != "" {
			from = b
		}
	}
	if to+1 < len(s) {
		if e := end(s, to+1); strings.TrimSpace(s[to+1:e]) != "" {
			to = e
		}
	}
	return s[from:to]
}

var (
	signs   = regexp.MustCompile("(?m)^\\s*(#+|[-*+>]|\\d+\\.)\\s+|\\*\\*|[`|]")
	address = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	under   = regexp.MustCompile(`^##+ +(.+)`)
)

const long = 190 // letters of an excerpt

// Excerpt gives what stands around a line, with the first of the words in it.
func Excerpt(text string, line int, words []string, blocks bool) string {
	from := 0
	for range line - 1 {
		from = end(text, from) + 1
	}
	s := text[from:end(text, from)]
	if !blocks {
		s = around(text, from, from+len(s))
	}
	s = strings.Join(strings.Fields(signs.ReplaceAllString(address.ReplaceAllString(s, "$1"), "")), " ")
	if utf8.RuneCountInString(s) <= long {
		return s
	}
	at := len(s)
	if low := strings.ToLower(s); len(low) == len(s) {
		if at = next(low, strings.Join(words, " "), 0); at < 0 { // best as they were typed
			at = len(s)
			for _, w := range typedOf(words) {
				w.in(low, func(i int) bool {
					at = min(at, i)
					return false
				})
			}
		}
	}
	if at == len(s) {
		at = 0
	}
	all, before := []rune(s), utf8.RuneCountInString(s[:at])
	a := max(0, min(before-long/3, len(all)-long))
	b := min(len(all), a+long)
	for a > 0 && a < before && all[a-1] != ' ' {
		a++
	}
	for b < len(all) && b > before && all[b] != ' ' {
		b--
	}
	out := string(all[a:b])
	if a > 0 {
		out = "… " + out
	}
	if b < len(all) {
		out += " …"
	}
	return out
}

// Heading gives the heading above a line, or "".
func Heading(text string, line int) string {
	lines := strings.SplitN(text, "\n", line+1)
	for i := min(line, len(lines)) - 1; i >= 0; i-- {
		if m := under.FindStringSubmatch(lines[i]); m != nil {
			return signs.ReplaceAllString(m[1], "")
		}
	}
	return ""
}
