package comments

import "strings"

const (
	need = 2  // surrounding lines that must still be there to trust a common line
	rare = 12 // bytes that make a text its own evidence, if it occurs once
)

func blank(s string) bool { return strings.TrimSpace(s) == "" }

// Locate says where the thread's lines are now. The same text wins; among several
// copies of it, the one with the most of the old surroundings, then the nearest. A
// common line that has lost its surroundings counts as gone. If the text is gone, it
// gives the lines between what used to surround it, or else the old line number,
// with exact false: then one shows the text as it was.
func (t *Thread) Locate(lines []string) (int, int, bool) {
	if t.Line == nil {
		return 0, 0, true
	}
	n, was := len(t.Quote), *t.Line
	// how many surrounding lines still match, for m lines from i on (from 0)
	near := func(i, m int) int {
		k := 0
		for j, s := range t.Before {
			at := i - len(t.Before) + j
			if !blank(s) && at >= 0 && at < len(lines) && lines[at] == s {
				k++
			}
		}
		for j, s := range t.After {
			if at := i + m + j; !blank(s) && at < len(lines) && lines[at] == s {
				k++
			}
		}
		return k
	}
	far := func(i int) int { return max(i+1-was, was-i-1) }
	best, score, hits := -1, 0, 0
	for i := 0; i+n <= len(lines); i++ {
		if !same(lines[i:i+n], t.Quote) {
			continue
		}
		hits++
		if k := near(i, n); best < 0 || k > score || (k == score && far(i) < far(best)) {
			best, score = i, k
		}
	}
	if text := strings.TrimSpace(strings.Join(t.Quote, "")); best >= 0 && text != "" {
		// A copy with none of the old surroundings is probably another line that
		// reads the same, unless the text is long and occurs only once.
		had := 0
		for _, s := range append(append([]string{}, t.Before...), t.After...) {
			if !blank(s) {
				had++
			}
		}
		if score >= min(need, had) || (hits == 1 && len(text) >= rare) {
			return best + 1, best + n, true
		}
	}
	best, score = was-1, 0
	for i := range lines {
		k := near(i, n)
		if k > score || (k == score && k > 0 && far(i) < far(best)) {
			best, score = i, k
		}
	}
	first := max(1, min(best+1, max(1, len(lines))))
	return first, max(first, min(first+n-1, max(1, len(lines)))), false
}

// Nearest says where the lines of a comment are that nobody has saved yet: the place with the same
// text that is nearest to the old one, or 0 if it is gone. web/src/state/drafts.ts has the same rule.
func Nearest(lines, quote []string, line int) int {
	best := 0
	far := func(i int) int { return max(i-line, line-i) }
	for i := 1; len(quote) > 0 && i+len(quote)-1 <= len(lines); i++ {
		if same(lines[i-1:i-1+len(quote)], quote) && (best == 0 || far(i) < far(best)) {
			best = i
		}
	}
	return best
}

func same(a, b []string) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
