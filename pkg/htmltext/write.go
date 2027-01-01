package htmltext

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

func set(names string) map[string]bool {
	out := map[string]bool{}
	for _, n := range strings.Fields(names) {
		out[n] = true
	}
	return out
}

var (
	// These may stay. What is in none of the lists goes, and its content stays.
	kept = set(`p h1 h2 h3 h4 h5 h6 ul ol li dl dt dd table caption thead tbody tfoot tr th td pre code blockquote
		figure figcaption hr br a b strong i em u s del ins kbd samp var sub sup small mark q cite abbr dfn span
		details summary img`)
	// These go with everything in them.
	removed = set(`script style template noscript iframe object embed head nav button input select textarea canvas
		video audio noembed noframes frameset frame applet map link meta base`)
	// Without an end tag.
	void = set("br hr img input embed link meta base frame")
	// One block each. Another element with a block inside is none itself.
	single = set("p h1 h2 h3 h4 h5 h6 ul ol dl table pre blockquote figure details hr svg img")
	// Of those that go, these begin a new line.
	box = set("div section article main header footer aside address form fieldset legend center body html")

	attributes = map[string]map[string]bool{
		"a": set("href"), "img": set("src alt"), "td": set("colspan rowspan"), "th": set("colspan rowspan"),
		"ol": set("start"),
	}
	language = regexp.MustCompile(`(?:^|\s)(?:language|lang)-(\w+)`)
	number   = regexp.MustCompile(`^\s*\d+\s*$`)
)

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr { // of two with the same name, the first one counts
		if a.Key == key && a.Namespace == "" {
			return a.Val
		}
	}
	return ""
}

func element(n *html.Node, names map[string]bool) bool {
	return n.Type == html.ElementNode && (n.Namespace == "" || n.Data == "svg") && names[n.Data]
}

func svg(n *html.Node) bool {
	return n.Type == html.ElementNode && n.Data == "svg" && n.Namespace == "svg"
}

func has(n *html.Node, names map[string]bool) bool {
	for d := range n.Descendants() {
		if element(d, names) {
			return true
		}
	}
	return false
}

// words is the text in a node without what is removed.
func words(n *html.Node) string {
	switch {
	case n.Type == html.TextNode:
		return n.Data
	case element(n, removed) || svg(n) || math(n) && again[n.Data]:
		return ""
	case math(n) && n.Data == "semantics":
		if c := firstElement(n); c != nil && math(c) {
			return words(c)
		}
		return ""
	}
	out := strings.Builder{}
	for c := range n.ChildNodes() {
		out.WriteString(words(c))
	}
	return out.String()
}

// ---- blocks

type walker struct {
	o    Options
	out  []Block
	line int          // of the last element with a mark
	ids  []string     // of elements that are no block: they belong to the next one
	run  []*html.Node // words and inline elements between two blocks
	from int          // and where they begin
	only string       // the facet of the part that we are in
}

// facet reads a mark: <!-- arm --> begins a part for one facet, and <!-- both --> ends it.
func (w *walker) facet(comment string) (string, bool) {
	id := strings.TrimSpace(comment)
	if id == "both" {
		return "", true
	}
	return id, slices.Contains(w.o.Facets, id)
}

// lineOf gives the line of an element. One that the parser has added has no mark.
func (w *walker) lineOf(n *html.Node) int {
	if l, err := strconv.Atoi(attr(n, mark)); err == nil {
		return l
	}
	for d := range n.Descendants() {
		if l, err := strconv.Atoi(attr(d, mark)); err == nil {
			return l
		}
	}
	return w.line
}

func (w *walker) walk(n *html.Node) {
	switch {
	case n.Type == html.CommentNode:
		if only, ok := w.facet(n.Data); ok {
			w.loose()
			w.only = only
		}
		w.line += strings.Count(n.Data, "\n")
		return
	case n.Type == html.DoctypeNode || element(n, removed):
		return
	case n.Type == html.TextNode:
		w.inline(n)
		return
	case n.Type == html.ElementNode:
		// words behind an element are on its last line, as far as we can know it
		defer func() {
			for d := range n.Descendants() {
				if l, err := strconv.Atoi(attr(d, mark)); err == nil {
					w.line = max(w.line, l)
				}
			}
		}()
		if l := w.lineOf(n); l > w.line {
			w.line = l
		}
		if element(n, single) || display(n) {
			w.loose()
			w.block(n)
			return
		}
		if math(n) {
			w.inline(n)
			return
		}
		if !element(n, box) && !has(n, single) {
			w.inline(n)
			return
		}
		w.loose()
		if id := attr(n, "id"); id != "" {
			w.ids = append(w.ids, id)
		}
	}
	for c := range n.ChildNodes() {
		w.walk(c)
	}
	w.loose()
}

func (w *walker) inline(n *html.Node) {
	if len(w.run) == 0 {
		if strings.TrimSpace(words(n)) == "" { // but <a id="part"></a> is a place
			w.keepIDs(n)
			w.line += strings.Count(words(n), "\n")
			return
		}
		w.from = w.line
		if s := words(n); n.Type == html.TextNode {
			w.from += strings.Count(s[:len(s)-len(strings.TrimLeft(s, " \t\r\n"))], "\n")
		}
	}
	w.run = append(w.run, n)
	if n.Type == html.TextNode {
		w.line += strings.Count(n.Data, "\n")
	}
}

func (w *walker) keepIDs(n *html.Node) {
	for _, x := range append([]*html.Node{n}, slices.Collect(n.Descendants())...) {
		if id := attr(x, "id"); id != "" {
			w.ids = append(w.ids, id)
		}
	}
}

// loose makes a paragraph of the words since the last block.
func (w *walker) loose() {
	run := w.run
	if w.run = nil; len(run) == 0 {
		return
	}
	p := writer{o: w.o}
	for _, n := range run {
		p.node(n)
	}
	w.add(Block{Kind: "p", A: w.from}, "<p>", p, "</p>")
}

func (w *walker) block(n *html.Node) {
	b, p := Block{Kind: "p", A: w.lineOf(n)}, writer{o: w.o}
	switch n.Data {
	case "h1", "h2", "h3", "h4":
		b.Kind = n.Data
	case "h5", "h6":
		b.Kind = "h4"
	case "table", "figure", "ul", "ol", "hr":
		b.Kind = n.Data
	case "svg", "img":
		b.Kind = "figure"
	case "pre":
		b.Kind = "code"
	case "blockquote":
		b.Kind = "quote"
	case "math":
		p.node(n)
		w.add(b, "<p>", p, "</p>")
		return
	}
	if b.Kind[0] == 'h' && b.Kind != "hr" {
		p.heading = true
		p.ids = append(p.ids, attr(n, "id"))
		p.children(n)
		w.add(b, "", p, "")
		return
	}
	p.node(n)
	if n.Data == "svg" || n.Data == "img" {
		w.add(b, "<figure>", p, "</figure>")
		return
	}
	w.add(b, "", p, "")
}

func (w *walker) add(b Block, before string, p writer, after string) {
	b.Text = p.text.String()
	if b.Kind != "code" {
		b.Text = strings.Join(strings.Fields(b.Text), " ")
	}
	w.ids = append(w.ids, slices.DeleteFunc(p.ids, func(s string) bool { return s == "" })...)
	if strings.TrimSpace(b.Text) == "" && !p.picture && b.Kind != "hr" {
		return // its ids wait for the next block
	}
	b.HTML, b.IDs, w.ids = before+strings.TrimSpace(p.out.String())+after, w.ids, nil
	b.Only = w.only
	if n := len(w.out); n > 0 {
		b.A = max(b.A, w.out[n-1].A)
	}
	w.out = append(w.out, b)
}

// ---- HTML of one block

type writer struct {
	o       Options
	out     strings.Builder
	text    strings.Builder
	ids     []string
	picture bool
	heading bool
	code    int
	// in a <pre>
	line   int   // of the source, where we are
	rows   []int // and those on which the lines of the listing begin
	within bool  // the last one has not ended
}

func (p *writer) children(n *html.Node) {
	for c := range n.ChildNodes() {
		p.node(c)
	}
}

// node writes a node and what is in it. Whatever is not named here does not get out.
func (p *writer) node(n *html.Node) {
	switch {
	case n.Type == html.TextNode:
		p.out.WriteString(html.EscapeString(n.Data))
		p.text.WriteString(n.Data)
		p.lines(n.Data)
		return
	case n.Type == html.CommentNode:
		if l, err := strconv.Atoi(strings.TrimPrefix(n.Data, mark+" ")); err == nil {
			p.line = l
		}
		return
	case n.Type != html.ElementNode || element(n, removed):
		return
	case svg(n):
		p.picture = true
		p.out.WriteString(drawing(n, p.o.Style, p.o.Link))
		return
	case math(n):
		p.formula(n)
		return
	case n.Namespace != "": // of a kind that we do not know
		return
	}
	name := n.Data
	p.ids = append(p.ids, attr(n, "id"))
	if !kept[name] {
		// a <div> with words only is a line of its own
		if box[name] && !has(n, single) && !has(n, box) && strings.TrimSpace(words(n)) != "" {
			p.out.WriteString("<p>")
			p.children(n)
			p.out.WriteString("</p>")
		} else {
			p.children(n)
		}
		if box[name] {
			p.text.WriteString(" ")
		}
		return
	}
	p.out.WriteString("<" + name)
	for _, a := range n.Attr {
		if a.Namespace != "" || !attributes[name][a.Key] {
			continue
		}
		v := a.Val
		switch a.Key {
		case "href":
			if p.o.Link != nil {
				v = p.o.Link(v)
			}
		case "colspan", "rowspan", "start":
			if !number.MatchString(v) {
				continue
			}
		}
		p.out.WriteString(" " + a.Key + `="` + html.EscapeString(v) + `"`)
	}
	if name == "code" {
		if m := language.FindStringSubmatch(attr(n, "class")); m != nil {
			p.out.WriteString(` data-lang="` + m[1] + `"`)
		}
	}
	at := p.out.Len()
	if name == "pre" {
		p.begin(n)
	}
	p.out.WriteString(">")
	if name == "img" {
		p.picture = true
	}
	if void[name] {
		if name == "br" {
			p.text.WriteString(" ")
		}
		return
	}
	in := name == "code" || name == "pre"
	if in {
		p.code++
	}
	if name == "pre" && !has(n, set("code")) { // our style expects one
		p.out.WriteString("<code>")
		p.children(n)
		p.out.WriteString("</code>")
	} else {
		p.children(n)
	}
	if in {
		p.code--
	}
	p.out.WriteString("</" + name + ">")
	if name == "pre" {
		s := p.out.String()
		p.out.Reset()
		p.out.WriteString(s[:at] + " " + mark + `="` + p.numbers() + `"` + s[at:])
	}
	switch {
	case single[name] || name == "td" || name == "th" || name == "li" || name == "dt" || name == "dd" ||
		name == "figcaption" || name == "caption" || name == "summary":
		p.text.WriteString(" ")
	case name == "span" && p.code == 0 && p.touches(n):
		p.out.WriteString(" ")
		p.text.WriteString(" ")
	}
}

// begin is at the start of a <pre>. Its first line is that of its words.
func (p *writer) begin(n *html.Node) {
	p.line, _ = strconv.Atoi(attr(n, first))
	p.rows, p.within = nil, false
}

// lines keeps on which line of the source each line of a <pre> begins.
func (p *writer) lines(words string) {
	for s := range strings.Lines(words) {
		if !p.within {
			p.rows = append(p.rows, p.line)
		}
		if p.within = !strings.HasSuffix(s, "\n"); !p.within {
			p.line++
		}
	}
}

// numbers is what the page needs of them: the first one, or all if one does not follow.
func (p *writer) numbers() string {
	if len(p.rows) == 0 {
		return strconv.Itoa(p.line)
	}
	all, follow := make([]string, len(p.rows)), true
	for i, n := range p.rows {
		all[i], follow = strconv.Itoa(n), follow && n == p.rows[0]+i
	}
	if follow {
		return all[0]
	}
	return strings.Join(all, " ")
}

// touches: a style can put space behind a <span>, as in <span>5.1</span>Why. We do not have
// that style, and the words would stick together.
func (p *writer) touches(n *html.Node) bool {
	next, w := n.NextSibling, words(n)
	if next == nil || w == "" || strings.TrimRight(w, " \t\r\n") != w {
		return false
	}
	if next.Type == html.TextNode {
		return p.heading && strings.TrimLeft(next.Data, " \t\r\n.,;:!?)") == next.Data
	}
	return next.Type == html.ElementNode
}
