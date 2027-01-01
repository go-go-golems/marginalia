// Package htmltext reads an HTML file of a repository as a text: blocks with their lines,
// and in them only elements and attributes from a list. Nothing of the file is copied. It
// is parsed into a tree, and the blocks are written anew from that tree.
package htmltext

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// A Block is a part of the text that can be commented on.
type Block struct {
	Kind string   `json:"kind"` // h1 to h4, table, code, figure, or p for the rest
	A    int      `json:"a"`    // its first and last line
	B    int      `json:"b"`
	Text string   `json:"text"`           // only its words
	HTML string   `json:"html"`           // of a heading, what is inside
	IDs  []string `json:"ids,omitempty"`  // places in it to which a link can lead
	Only string   `json:"only,omitempty"` // the facet that it is for
}

// Said are words of one line, for finding names and files.
type Said struct {
	Line int
	Text string
	Code bool // inside of <code>
	Pre  bool // inside of <pre>
}

// A Link is an address that the text gives.
type Link struct {
	Line int
	URL  string
}

type Text struct {
	Title  string
	About  string // the first paragraph after the title
	Words  int
	Blocks []Block
	Said   []Said
	Drawn  []Said // the labels of drawings
	Links  []Link
}

type Options struct {
	Style  string                  // a style sheet for the drawings
	Link   func(url string) string // may give another address, or nil
	Facets []string                // the ids for which <!-- id --> begins a part
}

// mark is the name of the attribute with the line of an element. The parser does not say
// where an element was.
const mark = "data-line"

// first is one for <pre>: the line on which its content begins.
const first = "data-first"

// In a <pre>, a comment <!--data-line 7--> says on which line of the source we are behind
// something that has lines and is not shown, such as a comment or a long tag.
func here(line int) string { return "<!--" + mark + " " + strconv.Itoa(line) + "-->" }

func Read(source string, o Options) Text {
	t := Text{}
	marked := t.scan(source)
	root, err := html.Parse(strings.NewReader(marked))
	if err != nil { // only a reader can fail, and this one does not
		return t
	}
	w := walker{o: o, line: 1}
	w.walk(root)
	w.loose()
	t.Blocks = w.out
	last := strings.Count(strings.TrimRight(source, "\n"), "\n") + 1
	lines := strings.Split(source, "\n")
	for i := range t.Blocks {
		b, end := &t.Blocks[i], last
		if i+1 < len(t.Blocks) {
			end = t.Blocks[i+1].A - 1
		}
		for end > b.A && nothing(lines[end-1]) {
			end--
		}
		b.B = max(b.A, end)
	}
	t.describe(root)
	return t
}

// nothing says whether a line is empty, or only a mark for what follows.
func nothing(line string) bool {
	s := strings.TrimSpace(line)
	return s == "" || strings.HasPrefix(s, "<!--") && strings.Index(s, "-->") == len(s)-len("-->")
}

// describe finds what the lists show.
func (t *Text) describe(root *html.Node) {
	after := !slices.ContainsFunc(t.Blocks, func(b Block) bool { return b.Kind == "h1" })
	for _, b := range t.Blocks {
		t.Words += len(strings.Fields(b.Text))
		switch {
		case b.Kind == "h1" && t.Title == "":
			t.Title, after = b.Text, true
		case after && t.About == "" && b.Kind == "p":
			t.About = b.Text
		}
	}
	if t.Title == "" {
		for n := range root.Descendants() {
			if n.Type == html.ElementNode && n.Data == "title" && n.Namespace == "" {
				t.Title = strings.Join(strings.Fields(words(n)), " ")
				return
			}
		}
	}
}

// scan goes through the source once from left to right. It gives the source back with a
// mark in each start tag, and keeps what is said on which line.
func (t *Text) scan(source string) string {
	z, out, line := html.NewTokenizer(strings.NewReader(source)), strings.Builder{}, 1
	code, pre, away, at := 0, 0, 0, 0
	drawn, label := 0, 0 // in an <svg>, and in a <text> there
	moved := false       // in a <pre>: lines went by that are not shown
	depth := func(name string, by int) {
		switch {
		case name == "code":
			code = max(0, code+by)
		case name == "pre":
			pre = max(0, pre+by)
		case name == "svg":
			drawn = max(0, drawn+by)
		case drawn > 0 && name == "text":
			label = max(0, label+by)
		case (removed[name] && !void[name]) || again[name] || drawn > 0 && (name == "title" || name == "desc"):
			away = max(0, away+by)
		}
	}
	for {
		kind := z.Next()
		raw := string(z.Raw())
		at += len(raw)
		next := line + strings.Count(raw, "\n")
		if pre > 0 && next > line && (kind != html.TextToken || away+drawn > 0) {
			moved = true
		}
		say := func() {
			if pre > 0 && away+drawn == 0 && moved {
				out.WriteString(here(next))
				moved = false
			}
		}
		switch kind {
		case html.ErrorToken:
			out.WriteString(raw)
			return out.String()
		case html.StartTagToken, html.SelfClosingTagToken:
			end := 1
			for end < len(raw) && !strings.ContainsRune(" \t\r\n\f/>", rune(raw[end])) {
				end++
			}
			say() // before the tag, because behind one like <title> it would be words
			out.WriteString(raw[:end] + " " + mark + `="` + strconv.Itoa(line) + `"`)
			tag := z.Token()
			if tag.Data == "pre" {
				begins := next
				if rest := strings.TrimPrefix(source[min(at, len(source)):], "\r"); strings.HasPrefix(rest, "\n") {
					begins++ // a line break right behind <pre> does not count
				}
				out.WriteString(" " + first + `="` + strconv.Itoa(begins) + `"`)
			}
			out.WriteString(raw[end:])
			if kind == html.StartTagToken {
				depth(tag.Data, 1)
			}
			for _, a := range tag.Attr {
				href := a.Key == "href" || drawn > 0 && a.Key == "xlink:href"
				if away == 0 && (tag.Data == "a" && href || drawn == 0 && tag.Data == "img" && a.Key == "src") {
					t.Links = append(t.Links, Link{line, a.Val})
				}
			}
		case html.EndTagToken:
			out.WriteString(raw)
			name := z.Token().Data
			depth(name, -1)
			moved = moved || pre > 0 && name == "math" // its words are not in lines
			say()
		case html.TextToken:
			out.WriteString(raw)
			if away > 0 || drawn > 0 && label == 0 {
				break
			}
			for i, s := range strings.Split(raw, "\n") {
				if s = html.UnescapeString(s); strings.TrimSpace(s) != "" {
					if said := (Said{line + i, s, code > 0, pre > 0}); drawn > 0 {
						t.Drawn = append(t.Drawn, said)
					} else {
						t.Said = append(t.Said, said)
					}
				}
			}
		case html.CommentToken, html.DoctypeToken:
			if !strings.HasPrefix(raw, "<!--"+mark) { // only we say this
				out.WriteString(raw)
			}
			say()
		}
		line = next
	}
}
