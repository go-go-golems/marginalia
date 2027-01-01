package search

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// typed is what a reader has typed, taken apart. The words and the values are in small letters.
type typed struct {
	words  []string
	wants  []want
	ends   string // the word at the end, to which the next letter belongs; "" after a blank
	open   int    // the condition at the end, in the same way, or -1
	before string // what stands before the word or the condition at the end
}

// want is a condition, such as status:active. Without a value, each one fits.
type want struct{ name, value string }

// take takes apart what was typed. What stands in double quotes is one word, or one value. isField
// says which names are those of fields: std::sort is a word.
func take(s string, isField func(name string) bool) typed {
	out := typed{words: []string{}, open: -1}
	// quoted reads from the quote at i to the next one, or to the end
	quoted := func(i int) (string, int) {
		text, rest, closed := strings.Cut(s[i+1:], `"`)
		end := len(s) - len(rest)
		if !closed {
			end = len(s)
		}
		return strings.Join(strings.Fields(strings.ToLower(text)), " "), end
	}
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if unicode.IsSpace(r) {
			i += n
			continue
		}
		out.before, out.ends, out.open = s[:i], "", -1
		if r == '"' {
			var w string
			if w, i = quoted(i); w != "" {
				out.words = append(out.words, w)
			}
			continue
		}
		to := i + strings.IndexFunc(s[i:], func(r rune) bool { return unicode.IsSpace(r) || r == '"' })
		if to < i {
			to = len(s)
		}
		w := strings.ToLower(s[i:to])
		i = to
		name, value, is := strings.Cut(w, ":")
		if !is || !isField(name) {
			out.words = append(out.words, w)
			if i == len(s) {
				out.ends = w
			}
			continue
		}
		closed := false
		if value == "" && i < len(s) && s[i] == '"' {
			closed = strings.Contains(s[i+1:], `"`)
			value, i = quoted(i)
		}
		if out.wants = append(out.wants, want{name, value}); i == len(s) && !closed {
			out.open = len(out.wants) - 1
		}
	}
	if out.ends == "" && out.open < 0 {
		out.before = s
	}
	return out
}

// written is a value as it has to be typed.
func written(value string) string {
	if strings.ContainsFunc(value, unicode.IsSpace) {
		return `"` + strings.ReplaceAll(value, `"`, "") + `"`
	}
	return value
}
