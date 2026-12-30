// Package source is what a program that knows a language has to give, so that the
// names of that language become links: definitions and uses, each with its place.
package source

import (
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// A Source reads files and says what the names in them mean.
//
// If a part could not be read, it gives the facts of the rest together with the error.
type Source interface {
	Read(ctx context.Context, in Input) (*Facts, error)
}

type Input struct {
	Root  string                     // the folder: the repository, or a copy of it at a tag
	Files []string                   // which ones to read, relative to Root, sorted
	All   []string                   // every file that is shown, sorted
	Lines func(path string) []string // the text of one, or nil
	Stamp func(path string) string   // changes with the file
	Did   func()                     // one more file is done, for those who wait; can be nil
}

// Facts are what a source has found.
type Facts struct {
	Read map[string]bool // these files are done: nothing is guessed in them
	Defs []Def
	Uses []Use
}

type Def struct {
	Key         string // the same for one thing, everywhere in these facts
	Name, Kind  string
	Path        string
	Line, Col   int    // from 1; a column counts characters, not bytes
	First, Last int    // the lines of the whole definition; 0 if not known
	Of          string // the type that it belongs to
	Declared    bool   // only declared here, and defined elsewhere
}

type Use struct {
	Key, Path string
	Line, Col int
	Call      bool
}

// Global are the kinds that a document can mean by a name alone, the likeliest first.
var Global = []string{"function", "type", "macro", "constant", "variable", "label"}

// Kinds are all that a definition can be.
var Kinds = append([]string{"member", "parameter", "local"}, Global...)

// Stands says whether a name is at this place, as a whole word.
func Stands(lines []string, line, col int, name string) bool {
	if line < 1 || line > len(lines) || col < 1 || name == "" {
		return false
	}
	s, before := lines[line-1], ' '
	for ; col > 1; col-- {
		r, n := utf8.DecodeRuneInString(s)
		if n == 0 {
			return false
		}
		before, s = r, s[n:]
	}
	rest, ok := strings.CutPrefix(s, name)
	next, _ := utf8.DecodeRuneInString(rest)
	return ok && !inWord(before) && (rest == "" || !inWord(next))
}

func inWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// Column gives the first place of a name in a line, or 0.
func Column(s, name string) int {
	for from := 0; name != ""; {
		i := strings.Index(s[from:], name)
		if i < 0 {
			return 0
		}
		if at := FromBytes(s, from+i); Stands([]string{s}, 1, at, name) {
			return at
		}
		from += i + len(name)
	}
	return 0
}

// FromBytes gives the column of the byte with this number, which begins at 0.
func FromBytes(s string, n int) int {
	return utf8.RuneCountInString(s[:max(0, min(n, len(s)))]) + 1
}

// FromUTF16 is the same for a number of UTF-16 units, as JavaScript counts.
func FromUTF16(s string, n int) int {
	col := 1
	for _, r := range s {
		if n -= max(1, utf16.RuneLen(r)); n < 0 {
			break
		}
		col++
	}
	return col
}

// Has looks a path up in a sorted list.
func Has(sorted []string, path string) bool {
	_, ok := slices.BinarySearch(sorted, path)
	return ok
}
