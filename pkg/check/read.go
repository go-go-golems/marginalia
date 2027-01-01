package check

import (
	"regexp"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/htmltext"
	"github.com/go-go-golems/marginalia/pkg/links"
)

// said is a piece of a text on one line.
type said struct {
	line int
	text string
	code bool
	url  bool   // the address in a link
	near string // the paragraph around it
}

var (
	fence   = regexp.MustCompile("^\\s*(```+|~~~+)\\s*(.*)$")
	begins  = regexp.MustCompile(`^\s*(?:$|[-*+] |\d+[.)] |\||#|>)`)
	comment = regexp.MustCompile(`(?s)<!--.*?-->`)
	// The same pieces as in web/src/text/markdown.ts: where code begins, a link, an address, [[a note]]
	piece  = regexp.MustCompile("(`+)|!?\\[((?:`[^`]*`|[^\\]`])+)\\]\\(([^()\\s]+)\\)|(https?://[^\\s<)`]*)|(\\[\\[[^\\]]+\\]\\])")
	anchor = regexp.MustCompile(`<[^>]+ (?:id|name)="([^"]+)"`)
)

// read takes a text apart. places are where a link in it can lead.
func read(f, text string) ([]said, map[string]bool) {
	out, places := []said{}, map[string]bool{}
	if config.IsHTML(f) {
		t := htmltext.Read(text, htmltext.Options{})
		for _, b := range t.Blocks {
			for _, id := range b.IDs {
				places[id] = true
			}
			if b.Kind[0] == 'h' {
				places[links.Slug(b.Text)] = true
			}
		}
		for _, s := range t.Said {
			if !s.Pre { // an example
				out = append(out, said{line: s.Line, text: s.Text, code: s.Code, near: s.Text})
			}
		}
		return append(out, drawn(t, 0)...), places
	}
	blank := func(s string) string { return strings.Repeat("\n", strings.Count(s, "\n")) }
	lines := strings.Split(comment.ReplaceAllStringFunc(text, blank), "\n")
	for _, s := range links.Sections(lines) {
		places[links.Slug(s.Title)] = true
	}
	begin, inside := 0, ""
	if lines[0] == "---" { // what docmgr writes has a check of its own
		for i, l := range lines[1:] {
			if l == "---" {
				begin = i + 2
				break
			}
		}
	}
	from, chunk := begin, []string{}
	drawing, kind := 0, "" // a diagram begins behind this line. Other ``` are examples
	flush := func() {
		out = append(out, pieces(strings.Join(chunk, "\n"), from+1)...)
		chunk = nil
	}
	for i := begin; i < len(lines); i++ {
		l := lines[i]
		if m := fence.FindStringSubmatch(l); m != nil {
			switch {
			case inside == "":
				flush()
				inside = m[1]
				kind, _, _ = strings.Cut(m[2], " ")
				drawing = i + 1
				// ```c boot/image.c:90 names the place of what follows
				if _, more, ok := strings.Cut(m[2], " "); ok {
					out = append(out, said{line: i + 1, text: more, near: more})
				}
			case m[1][0] == inside[0] && len(m[1]) >= len(inside) && m[2] == "":
				inside = ""
				switch s := strings.Join(lines[drawing:i], "\n"); kind {
				case "mermaid":
					out = append(out, mermaid(s, drawing+1)...)
				case "svg":
					out = append(out, drawn(htmltext.Read(s, htmltext.Options{}), drawing)...)
				}
			}
			from = i + 1
			continue
		}
		if inside != "" {
			continue
		}
		if begins.MatchString(l) {
			flush()
			from = i
		}
		for _, m := range anchor.FindAllStringSubmatch(l, -1) {
			places[m[1]] = true
		}
		chunk = append(chunk, l)
	}
	if inside == "" {
		flush()
	}
	return out, places
}

// drawn gives the labels and links of the SVG drawings in an HTML text, and its other links.
// It begins behind a line of a longer text.
func drawn(t htmltext.Text, line int) []said {
	out, near := []said{}, strings.Builder{}
	for _, s := range t.Drawn {
		near.WriteString(s.Text + "\n")
	}
	for _, s := range t.Drawn {
		out = append(out, said{line: line + s.Line, text: s.Text, near: near.String()})
	}
	for _, l := range t.Links {
		out = append(out, said{line: line + l.Line, text: l.URL, url: true})
	}
	return out
}

// click A href "docs/a.md", click A "docs/a.md" and, for a class, link A "docs/a.md"
var clicked = regexp.MustCompile(`^\s*(?:click|link)\s+\S+\s+(?:href\s+)?"([^"]*)"`)

// mermaid gives the links of a diagram, and every other line as words.
func mermaid(s string, line int) []said {
	out := []said{}
	for i, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "%%") { // a comment
			continue
		}
		if m := clicked.FindStringSubmatch(l); m != nil {
			out = append(out, said{line: line + i, text: m[1], url: true})
		} else {
			out = append(out, said{line: line + i, text: l, near: s})
		}
	}
	return out
}

// codeUntil gives the length of the code in front of the next n backquotes, or -1. More or
// fewer than n are part of the code.
func codeUntil(s string, n int) int {
	for at := 0; at < len(s); {
		i := strings.IndexByte(s[at:], '`')
		if i < 0 {
			break
		}
		at += i
		marks := len(s[at:]) - len(strings.TrimLeft(s[at:], "`"))
		if marks == n {
			return at
		}
		at += marks
	}
	return -1
}

func pieces(s string, line int) []said {
	out, at := []said{}, 0
	add := func(from, to int, code, url bool) {
		for i, l := range strings.Split(s[from:to], "\n") {
			if strings.TrimSpace(l) != "" {
				out = append(out, said{line + strings.Count(s[:from], "\n") + i, l, code, url, s})
			}
		}
	}
	for next := 0; ; {
		m := piece.FindStringSubmatchIndex(s[next:])
		if m == nil {
			break
		}
		from, to := next+m[0], next+m[1]
		if m[2] >= 0 {
			n := codeUntil(s[to:], to-from)
			if n < 0 { // nothing ends it, so these are only marks
				next = to
				continue
			}
			add(at, from, false, false)
			add(to, to+n, true, false)
			to += n + to - from
		} else {
			add(at, from, false, false)
			if m[6] >= 0 {
				add(next+m[6], next+m[7], false, true)
			}
		}
		at, next = to, to
	}
	add(at, len(s), false, false)
	return out
}
