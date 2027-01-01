package links

import (
	"regexp"
	"strings"
)

var inBrackets = regexp.MustCompile("[^\\s()\\[\\]{}\"',`;|]+")

// Racket gives the words of a text as Racket divides it. A name can have most signs in it,
// so all-items is one word. The last sign can also belong to the sentence: of "total-of."
// both total-of. and total-of are given.
func Racket(text string) []string {
	out := []string{}
	for _, w := range inBrackets.FindAllString(text, -1) {
		out = append(out, w)
		if short := strings.TrimRight(w, ".:!?…"); short != w && short != "" {
			out = append(out, short)
		}
	}
	return out
}

// OnlyRacket gives those that would be no word in another language.
func OnlyRacket(text string) []string {
	out := []string{}
	for _, w := range Racket(text) {
		if strings.ContainsAny(w, "-?!*/<>=%+") {
			out = append(out, w)
		}
	}
	return out
}
