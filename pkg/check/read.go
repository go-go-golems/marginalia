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
	heading = regexp.MustCompile(`^#{1,6} +(.*?)[ #]*$`)
	// The same pieces as in web/src/text/markdown.ts: code, a link, an address, [[a note]]
	piece  = regexp.MustCompile("(`[^`]+`)|!?\\[((?:`[^`]*`|[^\\]`])+)\\]\\(([^()\\s]+)\\)|(https?://[^\\s<)`]*)|(\\[\\[[^\\]]+\\]\\])")
	anchor = regexp.MustCompile(`<[^>]+ (?:id|name)="([^"]+)"`)
	styled = regexp.MustCompile("[`*]|\\]\\([^)]*\\)")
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
		for _, l := range t.Links {
			out = append(out, said{line: l.Line, text: l.URL, url: true})
		}
		return out, places
	}
	blank := func(s string) string { return strings.Repeat("\n", strings.Count(s, "\n")) }
	lines := strings.Split(comment.ReplaceAllStringFunc(text, blank), "\n")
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
				// ```c boot/image.c:90 names the place of what follows
				if _, more, ok := strings.Cut(m[2], " "); ok {
					out = append(out, said{line: i + 1, text: more, near: more})
				}
			case m[1][0] == inside[0] && len(m[1]) >= len(inside) && m[2] == "":
				inside = ""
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
		if m := heading.FindStringSubmatch(l); m != nil {
			places[links.Slug(styled.ReplaceAllString(m[1], ""))] = true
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

func pieces(s string, line int) []said {
	out, at := []said{}, 0
	add := func(from, to int, code, url bool) {
		for i, l := range strings.Split(s[from:to], "\n") {
			if strings.TrimSpace(l) != "" {
				out = append(out, said{line + strings.Count(s[:from], "\n") + i, l, code, url, s})
			}
		}
	}
	for _, m := range piece.FindAllStringSubmatchIndex(s, -1) {
		add(at, m[0], false, false)
		switch at = m[1]; {
		case m[2] >= 0:
			add(m[2]+1, m[3]-1, true, false)
		case m[6] >= 0:
			add(m[6], m[7], false, true)
		}
	}
	add(at, len(s), false, false)
	return out
}
