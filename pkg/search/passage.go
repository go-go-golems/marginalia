package search

import (
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"
)

// What a place inside of a text is worth: less than what has the words in its name.
const (
	inHeading = 0.35
	together  = 0.32 // the words as they were typed
	near      = 0.3  // all within three lines
	far       = 0.1  // all in the same text
)

// A word can stand in a text very often. After so many places, the best one is good enough.
const enough = 300

// passage finds the best place of a text in small letters: its line, and what it is worth, or
// 0 if the text lacks one of the words. Each has to stand at the beginning of a word. In a
// text of blocks, each line is a paragraph of its own. Of two places that are as good, the one
// with more of the words in one line is taken, and then the first.
func passage(low string, words []string, blocks bool) (int, float64) {
	key := ""
	for _, w := range words {
		for _, x := range strings.Fields(w) {
			if next(low, x, 0) < 0 {
				return 0, 0
			}
			if len(x) > len(key) {
				key = x
			}
		}
	}
	if key == "" {
		return 0, 0
	}
	quoted := sync.OnceValue(func() bool { return stand(low, words, blocks) })
	line, value, most, n, counted, typed := 0, 0.0, 0, 1, 0, []string{strings.Join(words, " ")}
	for i, tries := next(low, key, 0), 0; i >= 0 && tries < enough; tries++ {
		n, counted = n+strings.Count(low[counted:i], "\n"), i
		from, to := strings.LastIndexByte(low[:i], '\n')+1, end(low, i)
		v, about := 0.0, low[from:to]
		if !blocks {
			about = around(low, from, to)
		}
		switch {
		case strings.HasPrefix(low[from:], "##") && holds(low[from:to], words): // a single # can be a comment in a listing
			return n, inHeading
		case holds(about, words):
			if v = near; len(words) > 1 && holds(about, typed) {
				v = together
			}
		case quoted(): // words in quotes have to stand together, and the others can be anywhere
			v = far
		}
		if v >= value {
			own := 0
			for _, w := range words {
				if holds(low[from:to], []string{w}) {
					own++
				}
			}
			if v > value || own > most {
				line, value, most = n, v, own
			}
		}
		if to == len(low) {
			break
		}
		i = next(low, key, to) // one place in each line
	}
	return line, value
}

// stand says whether all words that were typed in quotes stand together somewhere: within three
// lines, as in passage.
func stand(low string, words []string, blocks bool) bool {
	for _, w := range words {
		first, _, several := strings.Cut(w, " ")
		for i, found := 0, !several; !found; {
			if i = next(low, first, i); i < 0 {
				return false
			}
			from, to := strings.LastIndexByte(low[:i], '\n')+1, end(low, i)
			about := low[from:to]
			if !blocks {
				about = around(low, from, to)
			}
			found, i = holds(about, []string{w}), to
		}
	}
	return true
}

// next finds a word from i on, or gives -1.
func next(s, word string, i int) int {
	for i < len(s) {
		j := strings.Index(s[i:], word)
		if j < 0 {
			return -1
		}
		if i += j; starts(s, i) || first(word) >= utf8.RuneSelf { // Chinese has no blanks
			return i
		}
		i += len(word)
	}
	return -1
}

func first(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

func end(s string, i int) int {
	if j := strings.IndexByte(s[i:], '\n'); j >= 0 {
		return i + j
	}
	return len(s)
}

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

func holds(s string, words []string) bool {
	flat := ""
	for _, w := range words {
		if strings.Contains(w, " ") {
			if flat == "" {
				flat = strings.Join(strings.Fields(s), " ")
			}
			if next(flat, w, 0) < 0 {
				return false
			}
		} else if next(s, w, 0) < 0 {
			return false
		}
	}
	return true
}

var (
	signs   = regexp.MustCompile("(?m)^\\s*(#+|[-*+>]|\\d+\\.)\\s+|\\*\\*|[`|]")
	address = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	under   = regexp.MustCompile(`^##+ +(.+)`)
)

const long = 190 // letters of an excerpt

// excerpt gives what stands around a line, with the first of the words in it.
func excerpt(text string, line int, words []string, blocks bool) string {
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
			for _, w := range words {
				if i := next(low, w, 0); i >= 0 {
					at = min(at, i)
				}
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

// section gives the heading above a line, or "".
func section(text string, line int) string {
	lines := strings.SplitN(text, "\n", line+1)
	for i := min(line, len(lines)) - 1; i >= 0; i-- {
		if m := under.FindStringSubmatch(lines[i]); m != nil {
			return signs.ReplaceAllString(m[1], "")
		}
	}
	return ""
}
