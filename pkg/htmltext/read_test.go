package htmltext

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

func chapter(t *testing.T) string {
	b, err := os.ReadFile("testdata/chapter.html")
	require.NoError(t, err)
	return string(b)
}

func TestBlocks(t *testing.T) {
	x := Read(chapter(t), Options{})
	require.Equal(t, "Page tables", x.Title)
	require.True(t, strings.HasPrefix(x.About, "A table has 512 entries. map() in boot/image.c:80 fills"), x.About)
	type row struct {
		kind string
		a, b int
		text string
		ids  string
	}
	got := []row{}
	for _, b := range x.Blocks {
		got = append(got, row{b.Kind, b.A, b.B, cut(b.Text), strings.Join(b.IDs, " ")})
	}
	require.Equal(t, []row{
		{"p", 2, 2, "Chapter 2 · Part I", "ch2"},
		{"h1", 3, 3, "Page tables", ""},
		{"p", 4, 8, "A table has 512 entries.", ""},
		{"p", 9, 9, "In a box.", ""},
		{"p", 10, 12, "Loose words, also bold.", ""},
		{"h2", 14, 14, "2.1 Entries", "s2-1"},
		{"table", 15, 18, "Bit Meaning 0 P present", "t1"},
		{"code", 19, 20, "map(&all, root,\n    0, 0)", ""},
		{"figure", 22, 26, "The walk.", "f2-1"},
		{"figure", 27, 32, "Playground 2.1 Walk Type an", ""},
		{"h2", 34, 35, "Faults", "s2-2"},
		{"ul", 36, 37, "one two", "empty"},
	}, got)
	html := func(i int) string { return x.Blocks[i].HTML }
	require.Equal(t, `<p>A table has 512 entries. <code>map()</code> in <code>boot/image.c:80</code>`+"\n"+
		`fills them, see <a href="#s2-2">below</a> and <a href="#ch10">chapter 10</a>.</p>`, html(2))
	require.Equal(t, "<span>2.1</span> Entries", html(5))
	require.Contains(t, html(6), `<th colspan="2">Meaning</th>`)
	require.Equal(t, `<pre><code data-lang="c">map(&amp;all, root,`+"\n    0, 0);</code></pre>", html(7))
	require.Contains(t, html(9), "<p><span>Playground 2.1</span> <b>Walk</b></p>")
}

func cut(s string) string {
	if w := strings.SplitAfterN(s, " ", 6); len(w) == 6 && !strings.Contains(s, "\n") {
		return strings.TrimSpace(strings.Join(w[:5], ""))
	}
	return s[:min(len(s), 25)]
}

func TestSaid(t *testing.T) {
	x := Read(chapter(t), Options{})
	require.Contains(t, x.Said, Said{4, "boot/image.c:80", true, false})
	require.Contains(t, x.Said, Said{20, "    0, 0);", true, true})
	for _, s := range x.Said {
		require.NotContains(t, s.Text, "gone")
		require.NotContains(t, s.Text, "A\u00a0B", "words in a drawing cannot be links")
	}
	require.Equal(t, []Link{{5, "#s2-2"}, {5, "#ch10"}}, x.Links, "without those of the <nav>")
}

func TestPlacesWithoutWords(t *testing.T) {
	x := Read(`<a id="part"></a> <span id="s"><b id="b"></b></span><h2>A</h2><p>b</p>`, Options{})
	require.Equal(t, []string{"part", "s", "b"}, x.Blocks[0].IDs)
	require.Empty(t, x.Blocks[1].IDs)
}

func TestFacets(t *testing.T) {
	x := Read(`<article><h1>A</h1>
<p>For all.</p>
<!-- arm -->
<p>Arm 1.</p>
loose words
<!-- more about it -->
<section><!-- x86 --><p>Intel.</p>
<ul><li>a</li><!-- arm --><li>b</li></ul></section>
<p>Intel, too.</p>

<!--both-->
<p>All <!-- arm --> again.</p>
<!-- mips -->
<p>Nobody has named it.</p>
</article>`, Options{Facets: []string{"x86", "arm"}})
	got := []string{}
	for _, b := range x.Blocks {
		got = append(got, fmt.Sprintf("%d-%d %s %s", b.A, b.B, b.Only, b.Text))
	}
	require.Equal(t, []string{"1-1  A", "2-2  For all.", "4-4 arm Arm 1.", "5-5 arm loose words", "7-7 x86 Intel.",
		"8-8 x86 a b", "9-9 x86 Intel, too.", "12-12  All again.", "14-15  Nobody has named it."}, got)
	require.Empty(t, Read("<!-- arm --><p>a</p>", Options{}).Blocks[0].Only, "without the setting it is a comment")
}

func TestLinkIsReplaced(t *testing.T) {
	x := Read(`<p><a href="#a">x</a></p>`, Options{Link: func(u string) string { return `b.html"` + u }})
	require.Equal(t, `<p><a href="b.html&#34;#a">x</a></p>`, x.Blocks[0].HTML)
}

func TestDrawing(t *testing.T) {
	h := Read(chapter(t), Options{Style: `svg > .f-ink { fill: red } </style>`}).Blocks[8].HTML
	require.Contains(t, h, `alt="Two boxes &amp; an arrow"`)
	m := regexp.MustCompile(`<img src="data:image/svg\+xml,([^"]*)"`).FindStringSubmatch(h)
	require.NotNil(t, m)
	s, err := url.PathUnescape(m[1])
	require.NoError(t, err)
	require.Contains(t, s, `width="200" height="100"`)
	require.Contains(t, s, `class="f-ink"`)
	require.NotContains(t, s, mark)
	wellFormed(t, s)
}

func wellFormed(t *testing.T, s string) {
	d := xml.NewDecoder(strings.NewReader(s))
	for {
		if _, err := d.Token(); err != nil {
			require.ErrorIs(t, err, io.EOF, s[:min(300, len(s))])
			return
		}
	}
}

// Whatever a file says, only what is on the lists gets out.
func TestHostile(t *testing.T) {
	for _, s := range []string{
		`<p onclick="steal()">a</p>`,
		`<p>a<script>steal()</script></p>`,
		`<p>a<img src=x onerror=steal()></p>`,
		`<svg onload=steal()><script>steal()</script></svg>`,
		`<p>a<svg><p><style><img src=x onerror=steal()></style></svg>`,
		`<math><mtext><table><mglyph><style><img src=x onerror=steal()></style></mglyph></table></mtext></math>`,
		`<noscript><p title="</noscript><img src=x onerror=steal()>"></noscript>`,
		`<a href="x" data-in onmouseover="steal()">a</a>`,
		`<a href='x"><img src=x onerror=steal()>'>a</a>`,
		`<iframe srcdoc="<script>steal()</script>"></iframe>`,
		`<p style="position:fixed" class="add" id="root">a</p>`,
		`<form action="/api/comments"><button>a</button><input name=a></form>`,
		`<table><script>steal()</script><tr><td colspan='1" onclick="steal()'>a</table>`,
		`<template><img src=x onerror=steal()></template><p>a`,
		`<!--><img src=x onerror=steal()>-->`,
		`<p>&lt;script&gt;steal()&lt;/script&gt;</p>`,
		"<p>a<\x00script>steal()</script>",
		`<title><img src=x onerror=steal()></title><p>a`,
		`<textarea><img src=x onerror=steal()></textarea><p>a`,
		`<base href="http://evil"><meta http-equiv=refresh content="0;http://evil"><p>a`,
	} {
		for _, b := range Read(s, Options{}).Blocks {
			allowed(t, s, b.HTML)
		}
	}
}

// allowed parses the output again, as a browser does.
func allowed(t *testing.T, source, out string) {
	root, err := html.ParseFragment(strings.NewReader(out), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	require.NoError(t, err)
	for _, top := range root {
		for _, n := range append([]*html.Node{top}, slices.Collect(top.Descendants())...) {
			if n.Type != html.ElementNode {
				continue
			}
			require.True(t, kept[n.Data] && n.Namespace == "", "%s gave <%s>: %s", source, n.Data, out)
			for _, a := range n.Attr {
				require.True(t, attributes[n.Data][a.Key] || n.Data == "code" && a.Key == "data-lang",
					"%s gave %s=: %s", source, a.Key, out)
			}
		}
	}
	// the page cuts it into tags and words at these signs
	require.NotRegexp(t, `<[^>]*<`, out)
}

// What holds for every file: nothing is lost, and each block stands on its lines. BOOK names
// a folder with HTML files to try it on more than our small chapter.
func TestEveryFile(t *testing.T) {
	files := []string{"testdata/chapter.html"}
	if d := os.Getenv("BOOK"); d != "" {
		more, err := filepath.Glob(filepath.Join(d, "*.html"))
		require.NoError(t, err)
		files = append(files, more...)
	}
	bare := func(s string) string { return strings.Join(strings.Fields(s), "") }
	for _, f := range files {
		b, err := os.ReadFile(f)
		require.NoError(t, err)
		source := string(b)
		root, err := html.Parse(strings.NewReader(source))
		require.NoError(t, err)
		x, all := Read(source, Options{}), strings.Builder{}
		lines, before := strings.Split(source, "\n"), 0
		for _, b := range x.Blocks {
			all.WriteString(bare(b.Text))
			allowed(t, f, b.HTML)
			require.GreaterOrEqual(t, b.A, before, f)
			before = b.A
			here := bare(html.UnescapeString(regexp.MustCompile(`(?s)<!--.*?-->|<[^>]*>`).ReplaceAllString(
				strings.Join(lines[b.A-1:b.B], "\n"), "")))
			if w := bare(b.Text); w != "" {
				require.Contains(t, here, string([]rune(w)[:min(12, len([]rune(w)))]), "%s:%d-%d", f, b.A, b.B)
			}
		}
		want, got, i := bare(words(root)), all.String(), 0
		for i < len(want) && i < len(got) && want[i] == got[i] {
			i++
		}
		around := func(s string) string { return s[max(0, i-40):min(len(s), i+40)] }
		require.True(t, want == got, "%s: %q became %q", f, around(want), around(got))
	}
}
