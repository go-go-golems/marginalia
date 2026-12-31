// Package links says where a reference in a text leads. The page decides the same in
// web/src/text (links.ts, target.ts, html.ts). Both are tested with web/src/text/references.json.
package links

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Files finds files by their path, or by the end of it.
type Files struct {
	all   map[string]bool
	named map[string][]string
}

func NewFiles(all []string) *Files {
	f := &Files{map[string]bool{}, map[string][]string{}}
	for _, p := range all {
		f.all[p] = true
		f.named[path.Base(p)] = append(f.named[path.Base(p)], p)
	}
	return f
}

func (f *Files) Has(p string) bool { return f.all[p] }

// HasFolder says whether there is a file somewhere below a folder.
func (f *Files) HasFolder(p string) bool {
	for x := range f.all {
		if strings.HasPrefix(x, p+"/") {
			return true
		}
	}
	return false
}

func (f *Files) ending(end string) []string {
	out := []string{}
	for _, p := range f.named[path.Base(end)] {
		if strings.HasSuffix(p, end) {
			out = append(out, p)
		}
	}
	return out
}

// World is what a text can refer to.
type World struct {
	Ours, Old *Files
	Prefix    string // of the earlier project's paths, such as "before/", or nothing
}

// Pick says which file a text means by a path in its words, or "". If several fit, it does
// not guess and says so. old: the words around it speak of the earlier project.
func (w World) Pick(p, in string, old bool) (string, bool) {
	if !w.Ours.Has(p) && w.Prefix != "" {
		if i := strings.Index(p, "/"+w.Prefix); i >= 0 {
			p = p[i+1:]
		}
	}
	if w.Ours.Has(p) || w.Old.Has(p) {
		return p, false
	}
	end := "/" + strings.TrimPrefix(p, "./")
	near := strings.TrimPrefix(path.Dir(in)+end, "./")
	mine, theirs := w.Ours.ending(end), slices.DeleteFunc(w.Old.ending(end), func(x string) bool {
		return strings.HasPrefix(x, w.Prefix+"vendor/")
	})
	slices.SortStableFunc(theirs, func(a, b string) int { return strings.Count(a, "/") - strings.Count(b, "/") })
	switch {
	case w.Ours.Has(near):
		return near, false
	case old && len(theirs) > 0:
		return theirs[0], false
	case len(mine) == 1:
		return mine[0], false
	case len(mine) == 0 && len(theirs) == 1:
		return theirs[0], false
	}
	return "", len(mine)+len(theirs) > 0
}

// Written finds what can be a file in the words of a text: boot/image.c, boot/image.c:90
// and boot/image.c:90-94,120. Its parts are the path, two lines, and more lines. Any word
// with a dot can be a file: whether there is one, Pick says. It is FILE in links.ts.
var Written = regexp.MustCompile(`((?:[\w.-]+/)*[\w.-]*[\w-]\.[A-Za-z]\w*\b)(?::(\d+)(?:[-–](\d+))?((?:,\d+(?:[-–]\d+)?)*))?`)

var (
	scheme = regexp.MustCompile(`^[\w+.-]+:`)
	lines  = regexp.MustCompile(`^L(\d+)(?:-L?(\d+))?$`)
	odd    = regexp.MustCompile(`[^\w\s-]`)
	spaces = regexp.MustCompile(`\s+`)
)

// Target says to which file the address in a link leads, and to which place in it. Without
// guessing: it is relative to the text. path is what the address says, also if ok is false.
// It is "" for addresses that are no files.
func (w World) Target(address, in string) (string, string, bool) {
	if scheme.MatchString(address) || strings.HasPrefix(address, "/") {
		return "", "", false
	}
	to, hash, _ := strings.Cut(address, "#")
	if to == "" {
		return in, hash, true
	}
	if s, err := url.PathUnescape(to); err == nil {
		to = s
	}
	p := path.Join(path.Dir(in), to)
	if w.Ours.Has(p + "/README.md") {
		p += "/README.md"
	}
	return p, hash, w.Ours.Has(p)
}

// Lines reads the place L3 or L3-L5 in a source file.
func Lines(hash string) (string, string) {
	if m := lines.FindStringSubmatch(hash); m != nil {
		return m[1], m[2]
	}
	return "", ""
}

// Slug is the place of a heading.
func Slug(s string) string {
	return spaces.ReplaceAllString(strings.TrimSpace(odd.ReplaceAllString(strings.ToLower(s), "")), "-")
}

// ---- words for which the script of a repository has a link

func inWord(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// Whole says whether text[from:to] is no part of a longer word: GOJA-06 does not stand in
// GOJA-068.
func Whole(text string, from, to int) bool {
	before, _ := utf8.DecodeLastRuneInString(text[:from])
	first, _ := utf8.DecodeRuneInString(text[from:to])
	last, _ := utf8.DecodeLastRuneInString(text[from:to])
	behind, _ := utf8.DecodeRuneInString(text[to:])
	return (from == 0 || !inWord(first) || !inWord(before)) && (to == len(text) || !inWord(last) || !inWord(behind))
}

// Spelled finds these spellings in a text, the longest one at each place.
func Spelled(text string, spellings []string) []string {
	out, all := []string{}, slices.Clone(spellings)
	slices.SortFunc(all, func(a, b string) int { return len(b) - len(a) })
	for i := 0; i < len(text); {
		n := slices.IndexFunc(all, func(w string) bool {
			return w != "" && strings.HasPrefix(text[i:], w) && Whole(text, i, i+len(w))
		})
		if n < 0 {
			i++
			continue
		}
		out = append(out, all[n])
		i += len(all[n])
	}
	return out
}
