// Package fulltext finds the places in texts where some words stand together, with an index
// on the disk. The index depends on nothing but the files, and can be deleted at any time.
package fulltext

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/blevesearch/snowballstem"
	"github.com/blevesearch/snowballstem/english"
)

// tiny: a shorter word is in nearly every text, and is not looked up in the index.
const tiny = 3 // bytes

func letter(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// alone says whether a letter is a word for the index: Chinese and Japanese have no blanks.
func alone(r rune) bool {
	return r >= 0x2e80 && unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
}

// each calls f for each word: letters and digits that stand together.
func each(s string, f func(from, to int)) {
	from := -1
	end := func(i int) {
		if from >= 0 {
			f(from, i)
			from = -1
		}
	}
	for i, r := range s {
		switch {
		case alone(r):
			end(i)
			f(i, i+utf8.RuneLen(r))
		case !letter(r) && !unicode.IsMark(r):
			end(i)
		case from < 0:
			from = i
		}
	}
	end(len(s))
}

// stem is an English word without its ending: sleep for sleeping and for sleeps.
func stem(low string) string {
	e := snowballstem.NewEnv(low)
	english.Stem(e)
	return e.Current()
}

// typed is a word that a reader has typed, in small letters. What stood in quotes is one, too.
type typed struct {
	word  string
	parts []string // as the index has them: enter and idle for enter_idle
	stem  string   // "" if there are several parts
}

func typedOf(words []string) []typed {
	out := []typed{}
	for _, w := range words {
		t := typed{word: w}
		each(w, func(a, b int) { t.parts = append(t.parts, w[a:b]) })
		if len(t.parts) == 1 && t.parts[0] == w {
			t.stem = stem(w)
		}
		out = append(out, t)
	}
	return out
}

// starts says whether a word begins at i.
func starts(s string, i int) bool {
	before, _ := utf8.DecodeLastRuneInString(s[:i])
	return i == 0 || !letter(before)
}

// next finds a word that begins like this one, from i on, or gives -1.
func next(s, word string, i int) int {
	first, _ := utf8.DecodeRuneInString(word)
	for i < len(s) {
		j := strings.Index(s[i:], word)
		if j < 0 {
			return -1
		}
		if i += j; starts(s, i) || alone(first) {
			return i
		}
		i += len(word)
	}
	return -1
}

// in calls f for each place where a text in small letters has this word, or only for the first.
func (t typed) in(low string, f func(at int) bool) {
	if strings.Contains(t.word, " ") {
		t.across(low, f)
		return
	}
	found := false
	for i := next(low, t.word, 0); i >= 0; i = next(low, t.word, i+len(t.word)) {
		found = true
		if !f(i) {
			return
		}
	}
	if found || t.stem == "" {
		return
	}
	// a word begins like its stem; only the last letter can be another: happy and happi
	root := t.stem
	if _, n := utf8.DecodeLastRuneInString(root); len(root)-n > 1 {
		root = root[:len(root)-n]
	}
	for i := next(low, root, 0); i >= 0; {
		to := i + len(root)
		for to < len(low) {
			r, n := utf8.DecodeRuneInString(low[to:])
			if !letter(r) && !unicode.IsMark(r) {
				break
			}
			to += n
		}
		if stem(low[i:to]) == t.stem && !f(i) {
			return
		}
		i = next(low, root, to)
	}
}

// across looks for several words that stand together, also over the end of a line.
func (t typed) across(low string, f func(at int) bool) {
	flat, from := strings.Builder{}, []int{} // from: where each byte of flat is in low
	for i := 0; i < len(low); {
		if r, n := utf8.DecodeRuneInString(low[i:]); !unicode.IsSpace(r) {
			flat.WriteString(low[i : i+n])
			for k := range n {
				from = append(from, i+k)
			}
			i += n
			continue
		}
		if l := flat.Len(); l > 0 && flat.String()[l-1] != ' ' {
			flat.WriteByte(' ')
			from = append(from, i)
		}
		i++
		for i < len(low) && !utf8.RuneStart(low[i]) {
			i++
		}
	}
	s := flat.String()
	for i := next(s, t.word, 0); i >= 0; i = next(s, t.word, i+len(t.word)) {
		if !f(from[i]) {
			return
		}
	}
}

func (t typed) stands(low string) bool {
	has := false
	t.in(low, func(int) bool {
		has = true
		return false
	})
	return has
}

// Forms gives these words, and those of a text that have the same stem as one of them, the longest
// first. They are what a page marks.
func Forms(words []string, texts ...string) []string {
	out := slices.Clone(words)
	for _, t := range typedOf(words) {
		if t.stem == "" {
			continue
		}
		for _, s := range texts {
			s = strings.ToLower(s)
			t.in(s, func(at int) bool {
				if w := s[at:]; !strings.HasPrefix(w, t.word) {
					each(w, func(a, b int) {
						if a == 0 {
							out = append(out, w[:b])
						}
					})
				}
				return true
			})
		}
	}
	slices.SortFunc(out, func(a, b string) int { return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b)) })
	return slices.Compact(out)
}
