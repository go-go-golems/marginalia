package names

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// ---- patterns, for everything that clang does not read

var (
	cLike   = []string{".c", ".h"}
	asmLike = []string{".S", ".ld"}
	inC     = append(append([]string{}, cLike...), asmLike...)
	tsLike  = []string{".ts", ".tsx", ".js", ".mjs", ".jsx"}
	hashed  = []string{".py", ".sh"} // comments begin with #
)

func is(p string, some []string) bool { return slices.Contains(some, path.Ext(p)) }

var (
	fnLine = regexp.MustCompile(`^(?:[A-Za-z_][\w ]*?(?:__attribute__\(\([^)]*\)+ ?)?[ *]+)(\w+)\s*\([^;{]*\)\s*(?:\{|$)`)
	fnLong = regexp.MustCompile(`^[A-Za-z_][\w ]*[ *]+(\w+)\([^;{)]*,$`)
	noFn   = regexp.MustCompile(`^(?:return|else|typedef)\b`)
	enum   = regexp.MustCompile(`\benum\s*\w*\s*\{([^}]*)\}`)
	member = regexp.MustCompile(`(?:^|,)\s*(\w+)`)
)

type form struct {
	in   []string
	kind string
	re   *regexp.Regexp
}

var forms = []form{
	{[]string{".c", ".h", ".S"}, "macro", regexp.MustCompile(`^\s*#\s*define\s+(\w+)`)},
	{cLike, "type", regexp.MustCompile(`^(?:typedef )?(?:struct|union|enum)\s+(\w+)\s*\{`)},
	{[]string{".S"}, "label", regexp.MustCompile(`^([A-Za-z_]\w*):`)},
	{[]string{".ld"}, "label", regexp.MustCompile(`^\s*(\w+) = `)},
	{[]string{".py"}, "function", regexp.MustCompile(`^\s*def (\w+)\(`)},
	{[]string{".py"}, "type", regexp.MustCompile(`^class (\w+)`)},
	{[]string{".sh"}, "function", regexp.MustCompile(`^(\w+)\(\)\s*\{`)},
	{tsLike, "function", regexp.MustCompile(`^\s*(?:export )?(?:default )?(?:async )?function (\w+)`)},
	{tsLike, "variable", regexp.MustCompile(`^(?:export )?(?:const|let|class) (\w+)`)},
	{tsLike[:2], "type", regexp.MustCompile(`^(?:export )?(?:interface|type) (\w+)`)},
	{[]string{".go"}, "function", regexp.MustCompile(`^func (?:\([^)]*\) )?(\w+)[\[(]`)},
	{[]string{".go"}, "type", regexp.MustCompile(`^type (\w+)`)},
	{[]string{".go"}, "variable", regexp.MustCompile(`^(?:var|const) (\w+)`)},
}

// Code says whether the names of a file are known.
func Code(p string) bool {
	return isRacket(p) || slices.ContainsFunc(forms, func(f form) bool { return is(p, f.in) })
}

type found struct {
	name string
	line int
	kind string
	last int    // the last line of the definition, if it is known
	of   string // the class of a method in Racket
}

func byPattern(p string, lines []string) []found {
	if isRacket(p) {
		return defined(readRacket(strings.Join(lines, "\n")))
	}
	var own []form
	for _, f := range forms {
		if is(p, f.in) {
			own = append(own, f)
		}
	}
	out := []found{}
	for i, s := range lines {
		if is(p, cLike) {
			if noFn.MatchString(s) {
				// no function begins here
			} else if m := fnLine.FindStringSubmatch(s); m != nil {
				out = append(out, found{name: m[1], line: i + 1, kind: "function"})
			} else if m := fnLong.FindStringSubmatch(s); m != nil {
				// its body follows, unless this only declares it
				for _, x := range lines[i+1 : min(len(lines), i+9)] {
					if strings.Contains(x, ")") {
						if !strings.HasSuffix(strings.TrimSpace(x), ";") {
							out = append(out, found{name: m[1], line: i + 1, kind: "function"})
						}
						break
					}
				}
			}
			for _, m := range enum.FindAllStringSubmatch(s, -1) {
				for _, w := range member.FindAllStringSubmatch(m[1], -1) {
					out = append(out, found{name: w[1], line: i + 1, kind: "constant"})
				}
			}
		}
		for _, f := range own {
			if m := f.re.FindStringSubmatch(s); m != nil {
				out = append(out, found{name: m[1], line: i + 1, kind: f.kind})
			}
		}
	}
	return out
}

// ---- the words of a text, without comments and strings

type word struct {
	line, col    int
	text         string
	b2, b1, next string // the two tokens before it, and the one after it
}

func letter(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }

// quoted gives the end of a string that begins at i, or i if it has none.
func quoted(s []rune, i int, long bool) int {
	for k := i + 1; k < len(s); k++ {
		switch {
		case s[k] == '\\':
			k++
		case s[k] == s[i]:
			return k + 1
		case s[k] == '\n' && !long:
			return i
		}
	}
	return i
}

// template gives the end of the text of a `template`, from i on: behind the closing
// quote, or behind ${, where code begins. Then it is true.
func template(s []rune, i int) (int, bool) {
	for ; i < len(s); i++ {
		switch {
		case s[i] == '\\':
			i++
		case s[i] == '`':
			return i + 1, false
		case s[i] == '$' && i+1 < len(s) && s[i+1] == '{':
			return i + 2, true
		}
	}
	return len(s), false
}

// pattern gives the end of a /regular expression/ of JavaScript that begins at i, or i
// if this is a division: then something stands before it that has a value.
func pattern(s []rune, i int, before string) int {
	if before != "" && before != "return" && (letter([]rune(before)[0]) || strings.Contains(")]}", before)) {
		return i
	}
	class := false
	for k := i + 1; k < len(s) && s[k] != '\n'; k++ {
		switch {
		case s[k] == '\\':
			k++
		case s[k] == '[':
			class = true
		case s[k] == ']':
			class = false
		case s[k] == '/' && !class:
			for k++; k < len(s) && letter(s[k]); k++ { // its flags
			}
			return k
		}
	}
	return i
}

func words(p, text string) []word {
	if isRacket(p) {
		return inRacket(readRacket(text))
	}
	hash, js, golang := is(p, hashed), is(p, tsLike), path.Ext(p) == ".go"
	s, out := []rune(text), []word{}
	line, start, b2, b1 := 1, 0, "", ""
	open := []int{}                // for each ${ that we are in: how many { are open inside
	at := make([]int, 0, len(s)+1) // where each character begins: a word needs no memory of its own
	for i := range text {
		at = append(at, i)
	}
	at = append(at, len(text))
	pass := func(from, to int) { // over something that has no names in it
		for k := from; k < to; k++ {
			if s[k] == '\n' {
				line, start = line+1, k+1
			}
		}
	}
	for i := 0; i < len(s); {
		r, end := s[i], i
		next := func(c rune) bool { return i+1 < len(s) && s[i+1] == c }
		switch {
		case r == '\n':
			end = i + 1
		case !hash && r == '/' && next('*'):
			for end = i + 2; end < len(s) && (s[end-1] != '/' || s[end-2] != '*' || end < i+4); end++ {
			}
		case (!hash && r == '/' && next('/')) ||
			(hash && r == '#' && (i == 0 || !letter(s[i-1]) && !strings.ContainsRune(`$"'{\`, s[i-1]))):
			for end = i; end < len(s) && s[end] != '\n'; end++ {
			}
		case js && r == '/':
			end = pattern(s, i, b1)
		case js && (r == '`' || (r == '}' && len(open) > 0 && open[len(open)-1] == 0)):
			if r == '}' {
				open = open[:len(open)-1]
			}
			var code bool
			if end, code = template(s, i+1); code {
				open = append(open, 0)
			}
		case r == '"' || r == '\'' || (r == '`' && golang):
			end = quoted(s, i, hash || r == '`')
		}
		if end > i {
			if js && r != '\n' && r != '}' && (r != '/' || !next('/') && !next('*')) {
				b2, b1 = b1, ")" // it has a value: a / behind it divides
			}
			pass(i, end)
			i = end
			continue
		}
		if unicode.IsSpace(r) {
			i++
			continue
		}
		end = i + 1
		if letter(r) {
			for end < len(s) && letter(s[end]) {
				end++
			}
		}
		t := text[at[i]:at[end]]
		if n := len(open); n > 0 {
			switch r {
			case '{':
				open[n-1]++
			case '}':
				open[n-1]--
			}
		}
		if n := len(out); n > 0 && out[n-1].next == "" {
			out[n-1].next = t
		}
		if r == '_' || r < 128 && unicode.IsLetter(r) {
			out = append(out, word{line: line, col: i - start + 1, text: t, b2: b2, b1: b1})
		}
		b2, b1, i = b1, t, end
	}
	return out
}

// ---- the comment that explains a definition

var (
	closes  = regexp.MustCompile(`\s*\*+/\s*$`)
	ruler   = regexp.MustCompile(`^-{3,}\s*|\s*-{3,}$`)
	behind  = regexp.MustCompile(`/\*.*|//.*|;;.*`)
	noHash  = regexp.MustCompile(`^#(?:!|lang |\s*(?:include|define|if|end))`)
	leading = regexp.MustCompile(`^\s*(?:/\*+|//+|#+|;+)? ?`)
	star    = regexp.MustCompile(`^\s*\* ?`)
)

func tidy(s string) string {
	if t := strings.TrimSpace(s); strings.HasPrefix(t, "*") && !strings.HasPrefix(t, "*/") {
		s = star.ReplaceAllString(s, "")
	} else {
		s = leading.ReplaceAllString(s, "")
	}
	return ruler.ReplaceAllString(closes.ReplaceAllString(s, ""), "")
}

func remark(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "//") || strings.HasPrefix(s, ";") || (strings.HasPrefix(s, "#") && !noHash.MatchString(s))
}

// comment gives the one above line first, or else the one behind line last.
func comment(lines []string, first, last int) string {
	i, out := first-2, []string{}
	if i >= len(lines) {
		return ""
	}
	if i >= 0 && strings.HasSuffix(strings.TrimSpace(lines[i]), "*/") {
		for ; i >= 0; i-- {
			out = append(out, lines[i])
			if strings.Contains(lines[i], "/*") {
				break
			}
		}
		// code with a comment behind it explains that code, not what follows
		if !strings.HasPrefix(strings.TrimSpace(lines[max(i, 0)]), "/*") {
			out = nil
		}
	} else {
		for ; i >= 0 && remark(lines[i]); i-- {
			out = append(out, lines[i])
		}
	}
	slices.Reverse(out)
	if len(out) == 0 && last >= 1 && last <= len(lines) {
		s := lines[last-1]
		if m := behind.FindStringIndex(s); m != nil && strings.TrimSpace(s[:m[0]]) != "" {
			out = []string{s[m[0]:]}
			block := strings.HasPrefix(out[0], "/*")
			for k := last; block && k < len(lines) && !strings.Contains(out[len(out)-1], "*/"); k++ {
				out = append(out, lines[k])
			}
		}
	}
	for i := range out {
		out[i] = tidy(out[i])
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}
