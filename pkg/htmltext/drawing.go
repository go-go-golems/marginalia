package htmltext

import (
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

// drawing makes an image of an <svg>. A browser runs nothing in an image and loads nothing
// for it, so everything in it can stay. It does not see the style of the page either, so it
// gets a style sheet of its own. If there are links in it, the page makes a copy that has
// less in it, web/src/text/svg.ts.
func drawing(n *html.Node, style string, link func(string) string) string {
	alt, own := attr(n, "aria-label"), copyOf(n)
	for a := range own.Descendants() {
		for i, x := range a.Attr {
			if link != nil && a.Data == "a" && x.Key == "href" {
				a.Attr[i].Val = link(x.Val)
			}
		}
	}
	for d := range n.Descendants() {
		if alt == "" && d.Type == html.ElementNode && d.Data == "title" {
			alt = strings.Join(strings.Fields(words(d)), " ")
		}
	}
	if alt == "" {
		alt = "A drawing"
	}
	own.Attr = append(own.Attr, html.Attribute{Key: "xmlns", Val: "http://www.w3.org/2000/svg"},
		html.Attribute{Key: "xmlns:xlink", Val: "http://www.w3.org/1999/xlink"})
	if attr(n, "font-family") == "" { // weaker than any rule of the style sheet
		own.Attr = append(own.Attr, html.Attribute{Key: "font-family", Val: "system-ui, sans-serif"})
	}
	if v := strings.Fields(strings.ReplaceAll(attr(n, "viewBox"), ",", " ")); len(v) == 4 {
		// without a size of its own, an image is 300 x 150
		for i, k := range []string{"width", "height"} {
			if s := attr(n, k); s == "" || strings.HasSuffix(s, "%") {
				own.Attr = append(own.Attr, html.Attribute{Key: k, Val: v[2+i]})
			}
		}
	}
	out := strings.Builder{}
	if err := html.Render(&out, own); err != nil {
		return ""
	}
	s := out.String()
	if style != "" {
		end := strings.Index(s, ">") + 1 // in an attribute it is written &gt;
		s = s[:end] + "<style>" + html.EscapeString(style) + "</style>" + s[end:]
	}
	return `<img src="data:image/svg+xml,` + url.PathEscape(s) + `" alt="` + html.EscapeString(alt) + `">`
}

// copyOf leaves out our marks, and what an image needs in another form.
func copyOf(n *html.Node) *html.Node {
	c := &html.Node{Type: n.Type, DataAtom: n.DataAtom, Data: n.Data, Namespace: n.Namespace}
	seen := map[string]bool{mark: true, first: true, "xmlns": true, "xmlns:xlink": true}
	for _, a := range n.Attr {
		k := a.Key
		if a.Namespace != "" {
			k = a.Namespace + ":" + k
		}
		percent := n.Data == "svg" && (k == "width" || k == "height") && strings.HasSuffix(a.Val, "%")
		if !seen[k] && !percent { // XML refuses a second one with the same name
			seen[k] = true
			c.Attr = append(c.Attr, a)
		}
	}
	for x := range n.ChildNodes() {
		if x.Type != html.CommentNode {
			c.AppendChild(copyOf(x))
		}
	}
	return c
}
