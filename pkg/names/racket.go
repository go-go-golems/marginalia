package names

import (
	"path"
	"slices"
	"strings"
	"unicode"
)

// ---- Racket: no patterns, but its brackets

func isRacket(p string) bool { return path.Ext(p) == ".rkt" }

// piece is a word of Racket, or a list with what is in it.
type piece struct {
	text      string // "" for a list
	line, col int    // where it begins
	last      int    // the line where it ends
	items     []piece
	list      bool
	round     bool // in ( ), which can be a call: [ ] holds a case or a local name
	quoted    bool // it is data, and no name
}

// A file with more brackets within each other is not read further in.
const deep = 500

type racketReader struct {
	s         []rune
	i         int
	line, col int
}

// readRacket makes a tree of a file. It reads every text: a bracket, a string or a
// comment without an end ends with the file.
func readRacket(text string) []piece {
	r := racketReader{s: []rune(text), line: 1, col: 1}
	out := []piece{}
	for r.i < len(r.s) {
		if p, ok := r.piece(0, false); ok {
			out = append(out, p)
		} else {
			r.step() // a bracket that closes nothing
		}
	}
	return out
}

func (r *racketReader) step() {
	if r.i >= len(r.s) {
		return
	}
	if r.s[r.i] == '\n' {
		r.line, r.col = r.line+1, 0
	}
	r.i, r.col = r.i+1, r.col+1
}

func (r *racketReader) steps(n int) {
	for range n {
		r.step()
	}
}

func (r *racketReader) at(s string) bool {
	for k, c := range []rune(s) {
		if r.i+k >= len(r.s) || r.s[r.i+k] != c {
			return false
		}
	}
	return true
}

// blank goes over blanks and comments.
func (r *racketReader) blank(level int) {
	for r.i < len(r.s) {
		switch {
		case unicode.IsSpace(r.s[r.i]):
			r.step()
		case r.s[r.i] == ';' || r.at("#!") || r.at("#lang"):
			for r.i < len(r.s) && r.s[r.i] != '\n' {
				r.step()
			}
		case r.at("#|"):
			for open := 0; r.i < len(r.s); { // one can be within another
				if r.at("#|") {
					open++
					r.steps(2)
				} else if r.at("|#") {
					open--
					r.steps(2)
				} else {
					r.step()
				}
				if open == 0 {
					break
				}
			}
		case r.at("#;"): // takes away what follows
			r.steps(2)
			r.piece(level+1, true)
		default:
			return
		}
	}
}

func ends(c rune) bool { return unicode.IsSpace(c) || strings.ContainsRune("()[]{}\"',`;", c) }

// piece reads the next one. It gives false at a bracket that closes, and at the end.
func (r *racketReader) piece(level int, quoted bool) (piece, bool) {
	r.blank(level)
	if r.i >= len(r.s) || level > deep {
		for ; level > deep && r.i < len(r.s); r.step() {
		}
		return piece{}, false
	}
	p := piece{line: r.line, col: r.col, quoted: quoted}
	c := r.s[r.i]
	switch {
	case strings.ContainsRune(")]}", c):
		return p, false
	case r.at("#'") || r.at("#`") || r.at("#,"): // syntax: its words are names
		r.steps(2)
		return r.piece(level+1, quoted)
	case c == '\'' || c == '`':
		r.step()
		return r.piece(level+1, true)
	case c == ',':
		r.step()
		if r.at("@") {
			r.step()
		}
		return r.piece(level+1, false)
	case c == '"' || r.at("#\"") || r.at("#rx\"") || r.at("#px\"") || r.at("#rx#\"") || r.at("#px#\""):
		for r.s[r.i] != '"' {
			r.step()
		}
		for r.step(); r.i < len(r.s) && r.s[r.i] != '"'; r.step() {
			if r.s[r.i] == '\\' {
				r.step()
			}
		}
		r.step()
		p.text, p.quoted = `""`, true
	case r.at("#\\"): // one sign, such as #\( or #\space
		r.steps(3)
		for r.i < len(r.s) && unicode.IsLetter(r.s[r.i]) {
			r.step()
		}
		p.text, p.quoted = `#\`, true
	case r.at("#<<"): // a text up to a line with a word
		from := r.i + 3
		for r.i < len(r.s) && r.s[r.i] != '\n' {
			r.step()
		}
		end := "\n" + string(r.s[min(from, r.i):r.i])
		for r.i < len(r.s) && (!r.at(end) || r.i+len([]rune(end)) < len(r.s) && r.s[r.i+len([]rune(end))] != '\n') {
			r.step()
		}
		r.steps(len([]rune(end)))
		p.text, p.quoted = `""`, true
	case strings.ContainsRune("([{", c):
		r.step()
		p.list, p.round = true, c == '('
		for {
			x, ok := r.piece(level+1, quoted)
			if !ok {
				break
			}
			p.items = append(p.items, x)
		}
		p.last = r.line
		r.step() // whatever closes it
		return p, true
	default:
		from := r.i
		for r.i < len(r.s) && !ends(r.s[r.i]) {
			switch r.s[r.i] {
			case '\\':
				r.step()
			case '|': // |a name with blanks|
				for r.step(); r.i < len(r.s) && r.s[r.i] != '|'; r.step() {
				}
			}
			r.step()
		}
		p.text = string(r.s[from:min(r.i, len(r.s))])
		if r.i < len(r.s) && strings.ContainsRune("([{", r.s[r.i]) && strings.HasPrefix(p.text, "#") {
			return r.piece(level+1, true) // a vector such as #(1 2) or #hash((a . 1))
		}
	}
	p.last = r.line
	return p, true
}

// head gives the word that a list begins with.
func (p piece) head() string {
	if !p.list || len(p.items) == 0 || p.items[0].quoted {
		return ""
	}
	return p.items[0].text
}

var (
	lambdas = []string{"lambda", "λ", "case-lambda", "opt-lambda", "curry", "curryr", "compose"}
	classes = []string{"class", "class*", "mixin", "interface", "unit"}
	methods = []string{"define/public", "define/override", "define/public-final", "define/override-final", "define/pubment",
		"define/augment", "define/augride", "define/overment", "define/private"}
)

// defined gives what the pieces at the top of a file define, in order.
func defined(all []piece) []found {
	out := []found{}
	of := "" // the definition with the class that we are in
	add := func(kind string, form, name piece) {
		// a name that a macro makes, such as (define ,x 1), is none
		if !name.list && !name.quoted && name.text != "" && !strings.HasPrefix(name.text, "#") {
			out = append(out, found{name: name.text, line: name.line, kind: kind, last: form.last, of: of})
		}
	}
	inClass := func(c piece) {
		for _, m := range c.items {
			if slices.Contains(methods, m.head()) && len(m.items) > 1 {
				add("function", m, innermost(m.items[1]))
			}
		}
	}
	var within func(p piece)
	within = func(p piece) { // a class can be made anywhere, also by a function
		if p.head() == "class" || p.head() == "class*" {
			inClass(p)
		}
		for _, x := range p.items {
			within(x)
		}
	}
	for _, p := range all {
		h := p.head()
		if len(p.items) < 2 {
			continue
		}
		first := p.items[1]
		switch {
		case h == "module" || h == "module*" || h == "module+" || h == "begin":
			out = append(out, defined(p.items[1:])...)
			continue
		case h == "struct" || h == "struct/contract" || h == "define-struct" || h == "define-type" || h == "define-signature":
			add("type", p, innermost(first))
		case strings.HasPrefix(h, "define-syntax") || h == "define-match-expander" || h == "define-simple-macro":
			add("macro", p, innermost(first))
		case h == "define-values":
			for _, x := range first.items {
				add("variable", p, x)
			}
		case h == "define" || h == "define/contract" || h == "define/match" || h == "define-runtime-path" || h == "define-logger":
			kind := "variable"
			if value := p.items[len(p.items)-1].head(); first.list || slices.Contains(lambdas, value) {
				kind = "function"
			} else if slices.Contains(classes, value) {
				kind = "type"
			}
			add(kind, p, innermost(first))
		case strings.HasPrefix(h, "define-"): // a macro of their own, most likely with the name first
			add("variable", p, innermost(first))
		}
		of = innermost(first).text
		within(p)
		of = ""
	}
	return out
}

// innermost gives f for (f x) and for ((f x) y).
func innermost(p piece) piece {
	for p.list && len(p.items) > 0 {
		p = p.items[0]
	}
	return p
}

// inRacket gives the words of a file that are names. Of the method m in (send x m), b1 is send and
// b2 is x. So it is for (super m), where b2 is super.
func inRacket(all []piece) []word {
	out := []word{}
	var walk func(p piece, object, before string)
	walk = func(p piece, object, before string) {
		if !p.list {
			if !p.quoted && !strings.HasPrefix(p.text, "#") {
				out = append(out, word{line: p.line, col: p.col, text: p.text, b2: object, b1: before})
			}
			return
		}
		for i, x := range p.items {
			object, b := "", ""
			switch h := p.head(); {
			case i == 0 && p.round:
				b = "("
			case i == 2 && (h == "send" || h == "send/apply"):
				object, b = p.items[1].text, "send"
			case i == 1 && h == "super":
				object, b = h, "send"
			}
			walk(x, object, b)
		}
	}
	for _, p := range all {
		walk(p, "", "")
	}
	return out
}
