package htmltext

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// Formulas are MathML, which the browser draws itself. Like everything else, they are
// written anew from lists. Their elements have a namespace of their own.
var (
	mathKept = set(`math mrow mi mn mo ms mtext mspace mfrac msqrt mroot mstyle mpadded mphantom merror
		msub msup msubsup munder mover munderover mmultiscripts mprescripts none mtable mtr mtd`)
	// These contain no elements of MathML, but words, and perhaps elements of HTML.
	mathWords = set("mi mn mo ms mtext")
	// Of those, these stay: a name in the grammar of a language can be code.
	phrase = set("code b i em strong sub sup var span")
	// The same formula again in another language, such as LaTeX.
	again = set("annotation annotation-xml")

	mathAttributes = set(`display displaystyle scriptlevel mathvariant dir form fence separator lspace rspace
		stretchy symmetric maxsize minsize largeop movablelimits width height depth voffset linethickness
		accent accentunder columnspan rowspan`)
	mathValue = regexp.MustCompile(`^[\w.%+-]{1,20}$`)

	// What a style says and means something, we say in a way of our own: data-align and data-quiet.
	aligned = regexp.MustCompile(`text-align:\s*(left|right)\b`)
	temml   = regexp.MustCompile(`\btml-(left|right)\b`)
	colour  = regexp.MustCompile(`(?:^|;)\s*color:\s*([^;]*)`)
	gray    = regexp.MustCompile(`(?i)^\s*(?:gray|grey|#808080)\s*$`)
)

func math(n *html.Node) bool { return n.Type == html.ElementNode && n.Namespace == "math" }

func display(n *html.Node) bool { return math(n) && n.Data == "math" && attr(n, "display") == "block" }

func firstElement(n *html.Node) *html.Node {
	for c := range n.ChildNodes() {
		if c.Type == html.ElementNode {
			return c
		}
	}
	return nil
}

// formula writes an element of MathML and what is in it.
func (p *writer) formula(n *html.Node) {
	p.ids = append(p.ids, attr(n, "id"))
	switch {
	case n.Data == "semantics":
		if c := firstElement(n); c != nil && math(c) {
			p.formula(c)
		}
		return
	case again[n.Data]:
		return
	}
	name := n.Data
	if mathKept[name] {
		p.out.WriteString("<" + name + mathAttrs(n) + ">")
		defer p.out.WriteString("</" + name + ">")
	}
	for c := range n.ChildNodes() {
		switch {
		case mathWords[name]:
			p.inFormula(c)
		case math(c):
			p.formula(c)
		case c.Type == html.TextNode && strings.TrimSpace(c.Data) != "":
			p.inFormula(c) // it does not belong there, but a browser shows it
		}
	}
}

// inFormula writes words, and the few elements that they can have.
func (p *writer) inFormula(n *html.Node) {
	switch {
	case n.Type == html.TextNode:
		s := strings.ReplaceAll(n.Data, "\n", " ") // also in a <pre>, where it would be a line
		p.out.WriteString(html.EscapeString(s))
		p.text.WriteString(s)
		p.lines(s)
		return
	case n.Type != html.ElementNode || element(n, removed) || svg(n) || again[n.Data]:
		return
	}
	stays := n.Namespace == "" && phrase[n.Data]
	if stays {
		p.out.WriteString("<" + n.Data + ">")
	}
	for c := range n.ChildNodes() {
		p.inFormula(c)
	}
	if stays {
		p.out.WriteString("</" + n.Data + ">")
	}
}

func mathAttrs(n *html.Node) string {
	out, seen := strings.Builder{}, map[string]bool{}
	add := func(key, value string) { out.WriteString(" " + key + `="` + html.EscapeString(value) + `"`) }
	for _, a := range n.Attr {
		if a.Namespace == "" && mathAttributes[a.Key] && !seen[a.Key] && mathValue.MatchString(a.Val) {
			seen[a.Key] = true
			add(a.Key, a.Val)
		}
	}
	style := attr(n, "style")
	if n.Data == "mtd" {
		if m := aligned.FindStringSubmatch(style); m != nil {
			add("data-align", m[1])
		} else if m := temml.FindStringSubmatch(attr(n, "class")); m != nil {
			add("data-align", m[1])
		}
	}
	m := colour.FindStringSubmatch(style)
	if m != nil && gray.MatchString(m[1]) || gray.MatchString(attr(n, "mathcolor")) {
		add("data-quiet", "1")
	}
	return out.String()
}
