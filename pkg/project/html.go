package project

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/htmltext"
	"github.com/go-go-golems/marginalia/pkg/links"
)

// ---- texts in HTML

func outlineOfHTML(text string) outline {
	t := htmltext.Read(text, htmltext.Options{})
	o := outline{front: readFront(""), heading: t.Title, about: t.About, words: t.Words}
	plain, line := strings.Builder{}, 1
	for _, b := range t.Blocks {
		o.ids = append(o.ids, b.IDs...)
		for ; line < b.A; line++ {
			plain.WriteByte('\n')
		}
		if h := strings.TrimPrefix(b.Kind, "h"); len(h) == 1 && h >= "1" && h <= "6" {
			plain.WriteString(strings.Repeat("#", int(h[0]-'0')) + " ")
		}
		plain.WriteString(strings.Join(strings.Fields(b.Text), " ") + " ")
	}
	o.plain = plain.String()
	o.low = strings.ToLower(o.plain)
	return o
}

func listenHTML(text string) said {
	out, line, seen := said{}, 0, map[string]bool{}
	for _, s := range htmltext.Read(text, htmltext.Options{}).Said {
		if s.Line != line {
			line, seen = s.Line, map[string]bool{"": true}
		}
		name := func(w string) {
			if !seen[w] {
				seen[w] = true
				out.names = append(out.names, spoken{w, line})
			}
		}
		switch {
		case s.Pre:
			for _, m := range calls.FindAllStringSubmatch(s.Text, -1) {
				name(m[1])
			}
			for _, w := range links.OnlyRacket(s.Text) {
				name(w)
			}
		case s.Code:
			for _, w := range append(word.FindAllString(s.Text, -1), links.OnlyRacket(s.Text)...) {
				name(w)
			}
		default:
			for _, m := range meant.FindAllStringSubmatch(s.Text, -1) {
				name(m[2])
				name(m[3])
			}
		}
		for _, m := range links.Written.FindAllStringSubmatch(s.Text, -1) {
			if x := m[1]; !seen["/"+x] {
				seen["/"+x] = true
				out.files = append(out.files, spoken{x, line})
			}
		}
	}
	return out
}

// Blocks gives the blocks of an HTML text.
func (p *Project) Blocks(f, text string) []htmltext.Block {
	o, i := htmltext.Options{Link: func(url string) string { return p.Elsewhere(f, url) }}, p.collection(f)
	for _, x := range p.config.Facets {
		o.Facets = append(o.Facets, x.ID)
	}
	if i >= 0 {
		if s := p.config.Collections[i].Style; p.repo.Known(s, "") {
			o.Style = strings.Join(p.repo.Lines(s, ""), "\n")
		}
	}
	return htmltext.Read(text, o).Blocks
}

// Elsewhere finds a place that an HTML text names as if it were its own. Chapters are often
// made to be joined into one page, where #ch6 is right in each of them.
func (p *Project) Elsewhere(f, url string) string {
	id, ok := strings.CutPrefix(url, "#")
	i := p.collection(f)
	if all := p.outlined(); ok && id != "" && i >= 0 && !slices.Contains(all[f].ids, id) {
		found := []string{}
		for _, t := range p.Work().Collections[i].Texts {
			if slices.Contains(all[t.Path].ids, id) {
				found = append(found, t.Path)
			}
		}
		if len(found) == 1 {
			if to, err := filepath.Rel(path.Dir(f), found[0]); err == nil {
				return filepath.ToSlash(to) + url
			}
		}
	}
	return url
}

// HasPlace says whether a link can lead to a place in an HTML text.
func (p *Project) HasPlace(f, id string) bool {
	return config.IsHTML(f) && slices.Contains(p.outlined()[f].ids, id)
}
