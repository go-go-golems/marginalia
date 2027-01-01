package htmltext

import (
	"encoding/xml"
	"fmt"
	"io"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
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
	require.Equal(t, `<pre data-line="19"><code data-lang="c">map(&amp;all, root,`+"\n    0, 0);</code></pre>", html(7))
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

// data-line gives the line of the file for each line of a listing, or for the first one if
// the others follow it: wherever the code begins, and whatever in it is not shown.
func TestLinesOfCode(t *testing.T) {
	for _, s := range []string{
		"<p>a</p>\n<pre><code>one\ntwo</code></pre>",
		"<figure>\n<figcaption>1</figcaption>\n\n<pre class=a><code class='language-c'><span>one</span>\ntwo</code></pre></figure>",
		"<pre>\n<code>one\ntwo\n</code></pre>",
		"<pre><code>\none\ntwo</code></pre>",
		"<pre>\none\ntwo</pre>",
		"<pre>\r\none\r\ntwo</pre>",
		"<pre\n  class=a\n>one\ntwo</pre>",
		"<pre><code\n  class=a\n  data-first=70 data-line=80>one\ntwo</code></pre>",
		"<pre><!-- a\nb --><code>one\ntwo</code></pre>",
		"<pre><!-- a\nb -->one\ntwo</pre>",
		"<ul><li>a\n<pre><code>one\ntwo</code></pre></ul>",
		"<pre><code>one\n<!-- a\n-->two\nthree</code></pre>",
		"<pre><code>one<!-- a\n\nb -->\ntwo\n\nthree</code></pre>",
		"<pre>one\n<b\n  class=a>two</b\n>\nthree</pre>",
		"<pre>one\n<script>\na <!-- b\n</script>two\n<style>\n</style><i>three</i></pre>",
		"<pre>one\n<svg>\n<title>\na</title></svg>two\n<math>\n<mi>\nx</mi></math>\nthree</pre>",
		"<pre>one\n<!--data-line 70-->two\n<!--data-line\n80-->three</pre>",
		"<pre>one</pre><p>a\n<!-- b\n--></p><pre>two\nthree</pre>",
	} {
		blocks, found := Read(s, Options{}).Blocks, false
		for _, b := range blocks {
			m := regexp.MustCompile(`(?s)<pre data-line="(\d+(?: \d+)*)">(.*?)</pre>`).FindStringSubmatch(b.HTML)
			if m == nil {
				continue
			}
			found = true
			at := []int{}
			for _, f := range strings.Fields(m[1]) {
				n, err := strconv.Atoi(f)
				require.NoError(t, err)
				at = append(at, n)
			}
			code := strings.Split(strings.TrimSuffix(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(m[2], ""), "\n"), "\n")
			lines := strings.Split(strings.ReplaceAll(s, "\r", ""), "\n")
			for k, c := range code {
				n := at[0] + k
				if len(at) > 1 {
					n = at[k]
				}
				if c = strings.TrimSpace(c); c != "" && c != "x" { // x is in a formula
					require.Regexp(t, `\b`+c+`\b`, lines[n-1], "line %d of %q", n, s)
				}
			}
		}
		require.True(t, found, s)
	}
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

func TestFormulas(t *testing.T) {
	x := Read(`<p>So <math><semantics><mrow><msup><mi>x</mi><mn>2</mn></msup><mo lspace="0.2em" onclick="a()">&lt;</mo>
<mi mathvariant="normal">Γ</mi></mrow><annotation encoding="application/x-tex">x^2 < \Gamma</annotation></semantics></math> holds.</p>
<math display="block" id="eq1" class="tml-display" style="display:block math;"><mtable>
<mtr><mtd class="tml-left" style="padding-left:0pt"><mi style="color:#808080;">e</mi></mtd><mtd>=</mtd>
<mtd style="text-align: right"><mtext mathcolor="red">(<code>read()</code> <u>x</u>)</mtext></mtd></mtr></mtable></math>
<math><mi>y</mi></math> alone`, Options{})
	require.Len(t, x.Blocks, 3)
	require.Equal(t, `<p>So <math><mrow><msup><mi>x</mi><mn>2</mn></msup><mo lspace="0.2em">&lt;</mo>`+
		`<mi mathvariant="normal">Γ</mi></mrow></math> holds.</p>`, x.Blocks[0].HTML)
	require.Equal(t, "So x2<Γ holds.", x.Blocks[0].Text)
	require.Equal(t, `<p><math display="block"><mtable><mtr><mtd data-align="left"><mi data-quiet="1">e</mi></mtd><mtd>=</mtd>`+
		`<mtd data-align="right"><mtext>(<code>read()</code> x)</mtext></mtd></mtr></mtable></math></p>`, x.Blocks[1].HTML)
	require.Equal(t, []string{"eq1"}, x.Blocks[1].IDs)
	require.Equal(t, [2]int{3, 5}, [2]int{x.Blocks[1].A, x.Blocks[1].B})
	require.Equal(t, "<p><math><mi>y</mi></math> alone</p>", x.Blocks[2].HTML)
	require.Contains(t, x.Said, Said{5, "read()", true, false})
	for _, s := range x.Said {
		require.NotContains(t, s.Text, "Gamma")
	}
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

func TestLinksInADrawing(t *testing.T) {
	x := Read(`<h1>A</h1>
<p>Before <a href="a.md">a</a>.</p>
<svg viewBox="0 0 9 9"><title>Draw()</title><style>.a { fill: url(#b) }</style>
<text>one() <tspan>and
  two()</tspan><title>a hint</title></text><desc>three()</desc>
<a href="#ch6"><text>six</text></a><a xlink:href="#ch7"><rect/></a><image href="x.png"/></svg>
<p>After.</p>`, Options{Link: func(u string) string { return "ch.html" + u }})
	require.Equal(t, []Said{{4, "one() ", false, false}, {4, "and", false, false}, {5, "  two()", false, false}, {6, "six", false, false}}, x.Drawn)
	require.Equal(t, []Link{{2, "a.md"}, {6, "#ch6"}, {6, "#ch7"}}, x.Links)
	require.Equal(t, []string{"A", "Before ", "a", ".", "After."}, func() (out []string) {
		for _, s := range x.Said {
			out = append(out, s.Text)
		}
		return out
	}())
	require.Contains(t, x.Blocks[2].HTML, url.PathEscape(`<a href="ch.html#ch6">`))
	require.Contains(t, x.Blocks[2].HTML, url.PathEscape(`<a xlink:href="ch.html#ch7">`))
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
		`<math><mtext><table><mglyph><style><math><img src=x onerror=steal()></style></mglyph></table></mtext></math>`,
		`<math><mtext><h1><a><h6></a></h6><mglyph><svg><mtext><style><a title="</style><img src=x onerror=steal()>">`,
		`<form><math><mtext></form><form><mglyph><style></math><img src=x onerror=steal()>`,
		`<math><annotation-xml encoding="text/html"><p>a<script>steal()</script></p></annotation-xml></math>`,
		`<math><semantics><annotation-xml encoding="text/html"><img src=x onerror=steal()></annotation-xml></semantics></math>`,
		`<math href="javascript:steal()"><mi xlink:href="javascript:steal()" href="javascript:steal()">x</mi></math>`,
		`<math><maction actiontype="statusline#http://evil" onclick=steal()><mi>x</mi></maction></math>`,
		`<math style="position:fixed"><mi class=add style="color:red;position:fixed" onclick=steal()>x</mi></math>`,
		`<math><mspace width='1" onclick="steal()'><mi mathcolor='gray" onclick="steal()'>x</mi></math>`,
		`<math><mi>&lt;img src=x onerror=steal()&gt;</mi></math>`,
		`<math><mtext><code><a href="javascript:steal()">a</a><p>b<ul><li>c</code></mtext><mi><b><b><b><b>x</mi></math>`,
		`<p><math><mrow><p>a</p><img src=x onerror=steal()></mrow></math>`,
		`<math><mtext><svg><foreignObject><math><mi><img src=x onerror=steal()></mi></math></svg>a</mtext></math>`,
	} {
		for _, b := range Read(s, Options{}).Blocks {
			allowed(t, s, b.HTML)
		}
	}
}

// Files that nobody would write: pieces in any order.
func TestRandomFiles(t *testing.T) {
	pieces := strings.Split(`<math>|</math>|<math display="block">|<mtext>|</mtext>|<mi>|</mi>|<mrow>|</mrow>|<mglyph>|`+
		`<annotation-xml encoding="text/html">|</annotation-xml>|<semantics>|</semantics>|<style>|</style>|<svg>|</svg>|`+
		`<foreignObject>|</foreignObject>|<desc>|<table>|</table>|<tr>|<td>|</td>|<p>|</p>|<b>|</b>|<code>|</code>|<a href="x">|`+
		`</a>|<h1>|</h1>|<ul>|<li>|</ul>|<img src=x onerror=steal()>|<title>|</title>|x|&lt;img src=x onerror=steal()&gt;|<!--|-->|`+
		`<figure>|</figure>|<pre>|</pre>|<form>|</form>|<mtable>|<mtr>|<mtd>|</mtd>|<script>|</script>|<noscript>|</noscript>|`+
		`<div>|</div>|<mspace width="1em" onclick=steal()>|<!-- arm -->`, "|")
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		s := strings.Builder{}
		for range 3 + r.IntN(14) {
			s.WriteString(pieces[r.IntN(len(pieces))])
		}
		for _, b := range Read(s.String(), Options{Facets: []string{"arm"}}).Blocks {
			listed(t, s.String(), b.HTML)
		}
	}
}

func allowed(t *testing.T, source, out string) {
	read, wrote := listed(t, source, out), []string{}
	for _, m := range regexp.MustCompile(`<(\w+)`).FindAllStringSubmatch(out, -1) {
		wrote = append(wrote, m[1])
	}
	require.Equal(t, wrote, read, "a browser sees other elements than we have written: %s gave %s", source, out)
}

// listed parses the output again, as a browser does, and gives its elements in their order.
func listed(t *testing.T, source, out string) []string {
	root, err := html.ParseFragment(strings.NewReader(out), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	require.NoError(t, err)
	read := []string{}
	for _, top := range root {
		for _, n := range append([]*html.Node{top}, slices.Collect(top.Descendants())...) {
			if n.Type != html.ElementNode {
				continue
			}
			read = append(read, n.Data)
			if n.Namespace == "math" {
				require.True(t, mathKept[n.Data], "%s gave <%s>: %s", source, n.Data, out)
				for _, a := range n.Attr {
					require.True(t, a.Namespace == "" && (mathAttributes[a.Key] || a.Key == "data-align" || a.Key == "data-quiet") &&
						mathValue.MatchString(a.Val), "%s gave %s=: %s", source, a.Key, out)
				}
				continue
			}
			require.True(t, kept[n.Data] && n.Namespace == "", "%s gave <%s>: %s", source, n.Data, out)
			for _, a := range n.Attr {
				require.True(t, attributes[n.Data][a.Key] || n.Data == "code" && a.Key == "data-lang" ||
					n.Data == "pre" && a.Key == mark && regexp.MustCompile(`^\d+( \d+)*$`).MatchString(a.Val),
					"%s gave %s=: %s", source, a.Key, out)
			}
		}
	}
	// the page cuts it into tags and words at these signs
	require.NotRegexp(t, `<[^>]*<`, out)
	return read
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
