// Package search finds what a repository has by typed words: pages, tickets, texts, names
// of the source, files, commits, and places inside of texts. A script of the repository can
// add to it, and say what comes first.
package search

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// What a typed word is worth in a field, by where it stands there.
const (
	whole  = 1.0
	begins = 0.8
	inWord = 0.6 // at the beginning of a word
	inside = 0.3
)

// How much a field counts.
const (
	asName  = 1.0
	asMore  = 0.6
	asAbout = 0.3
)

// field is a text in which words are looked for.
type field struct {
	text, low string // low: in small letters
	counts    float64
}

func fields(counts float64, texts ...string) []field {
	out := []field{}
	for _, s := range texts {
		if s != "" {
			out = append(out, field{s, strings.ToLower(s), counts})
		}
	}
	return out
}

// wordsOf gives the words of a typed text in small letters. What stands in double quotes is
// one word.
func wordsOf(typed string) []string {
	out := []string{}
	for i, part := range strings.Split(strings.ToLower(typed), `"`) {
		some := strings.Fields(part)
		if i%2 == 1 && len(some) > 0 {
			some = []string{strings.Join(some, " ")}
		}
		out = append(out, some...)
	}
	return out
}

func letter(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// starts says whether a word begins at i.
func starts(s string, i int) bool {
	before, _ := utf8.DecodeLastRuneInString(s[:i])
	return i == 0 || !letter(before)
}

// hump says whether i is at the D of enterDeepIdle.
func (f field) hump(i int) bool {
	if len(f.text) != len(f.low) || i == 0 { // a few letters take other room when they are small
		return false
	}
	before, _ := utf8.DecodeLastRuneInString(f.text[:i])
	here, _ := utf8.DecodeRuneInString(f.text[i:])
	return unicode.IsLower(before) && unicode.IsUpper(here)
}

func (f field) worth(word string) float64 {
	i := strings.Index(f.low, word)
	switch {
	case i < 0:
		return 0
	case len(word) == len(f.low):
		return f.counts * whole
	case i == 0:
		return f.counts * begins
	}
	for at := i; i >= 0; at += i {
		if starts(f.low, at) || f.hump(at) {
			return f.counts * inWord
		}
		at += len(word)
		i = strings.Index(f.low[at:], word)
	}
	return f.counts * inside
}

func best(all []field, word string) float64 {
	out := 0.0
	for _, f := range all {
		if f.counts > out {
			out = max(out, f.worth(word))
		}
	}
	return out
}

// worth says how well an entry with these fields fits: 0 if it lacks one of the words.
func worth(all []field, words []string) float64 {
	sum := 0.0
	for _, w := range words {
		b := best(all, w)
		if b == 0 {
			return 0
		}
		sum += b
	}
	if len(words) < 2 {
		return sum
	}
	// "deep idle" is the whole of "Deep idle", although each of the words is only a part
	return max(sum/float64(len(words)), best(all, strings.Join(words, " ")))
}
