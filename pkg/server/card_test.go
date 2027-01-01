package server

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/script"
	"github.com/stretchr/testify/require"
)

// drawn writes blocks as text: "|" stands between them.
func drawn(blocks []script.Block) string {
	out := []string{}
	for _, b := range blocks {
		s := b.Text
		for _, x := range b.Facts {
			s += x[0] + "=" + x[1] + ";"
		}
		for _, x := range b.Parts {
			s += "<" + x.Kind + ">" + x.Text
		}
		if b.Kind == "own" || b.Kind == "mistake" {
			s = "<" + b.Kind + ">" + s
		}
		if b.Kind == "section" {
			s = b.Title + "(" + drawn(b.Blocks) + ")"
		}
		out = append(out, s)
	}
	return strings.Join(out, "|")
}

func (f fixture) write(p, text string) {
	f.t.Helper()
	full := filepath.Join(f.root, p)
	require.NoError(f.t, os.MkdirAll(filepath.Dir(full), 0o700))
	require.NoError(f.t, os.WriteFile(full, []byte(text), 0o600))
}

func (f fixture) card(of string) cardAnswer {
	f.t.Helper()
	q := url.Values{}
	for _, x := range strings.Split(of, "&") {
		k, v, _ := strings.Cut(x, "=")
		q.Set(k, v)
	}
	var a cardAnswer
	f.ok(request{path: "/api/card?" + q.Encode()}, &a)
	return a
}

func (f fixture) withTexts() fixture {
	f.write("labs/02-more.md", "# Lab 2: `More`\n\nThe first paragraph.\n\n## A part\n\nWhat it says.\n\n```\n# no heading\n```\n\n### Below\n\nnot this\n")
	f.write("ttmp/2026/12/30/A-1--first/index.md", "---\nTitle: The first\nTicket: A-1\nStatus: active\nSummary: Why it is there.\n---\n")
	f.write("ttmp/2026/12/30/A-1--first/tasks.md", "- [x] one\n- [ ] two\n")
	f.write("long.c", "#include <x.h>\n/*\n * What this file\n * is for.\n */\n"+strings.Repeat("int a;\n", 50))
	f.write("tool.sh", "#!/bin/sh\n# Counts the lines.\n#\n# Twice.\nwc\n")
	f.write("code.go", "package a\n\nimport \"b\"\n\n// T is a type.\ntype T int\n")
	f.write("fence.txt", "one\n```\ntwo\n")
	f.write("labs/03-bare.md", "1. A list, and no title.\n")
	return f
}

func TestOwnCards(t *testing.T) {
	f := start(t).withTexts()
	for of, is := range map[string]string{
		"kind=text&id=labs/02-more.md":                "**Lab 2: More**|The first paragraph.|File=labs/02-more.md;Words=22;",
		"kind=text&id=labs/02-more.md&place=a-part":   "**A part**|\nWhat it says.\n\n```\n# no heading\n```\n|In=Lab 2: More;",
		"kind=text&id=labs/02-more.md&place=nowhere":  "**Lab 2: More**|The first paragraph.|File=labs/02-more.md;Words=22;",
		"kind=text&id=labs/03-bare.md":                "**03-bare.md**||File=labs/03-bare.md;Words=6;",
		"kind=ticket&id=A-1":                          "**The first**|Why it is there.|Ticket=[A-1](/ticket/A-1);Status=active;Tasks=1 of 2 done;",
		"kind=file&id=long.c":                         "**long.c**|What this file\nis for.|Lines=55;",
		"kind=file&id=code.go":                        "**code.go**|Lines=6;",
		"kind=file&id=tool.sh":                        "**tool.sh**|Counts the lines.\n\nTwice.|Lines=5;",
		"kind=file&id=a.py":                           "**a.py**|Lines=2;",
		"kind=file&id=a.py&place=L2":                  "```py a.py:1-2\ndef start():\n    pass\n```",
		"kind=file&id=long.c&place=L2-L5":             "```c long.c:2-5\n/*\n * What this file\n * is for.\n */\n```",
		"kind=file&id=long.c&place=L10-L55":           "```c long.c:10-29\n" + strings.Repeat("int a;\n", 20) + "```",
		"kind=file&id=long.c&place=L900":              "**long.c**|What this file\nis for.|Lines=55;",
		"kind=file&id=fence.txt&place=L1-L3":          "````txt fence.txt:1-3\none\n```\ntwo\n````",
		"kind=file&id=a.png":                          "**a.png**",
		"kind=file&id=before/old.c&place=L1-L1":       "```c before/old.c:1-1\nint old_thing(void) {\n```",
		"kind=word&id=CR3":                            "<own>",
		"kind=symbol&id=a.py/start":                   "<own>",
		"kind=&rule=x&word=y&to=https://example.com/": "",
	} {
		require.Equal(t, is, drawn(f.card(of).Blocks), of)
	}
	require.Contains(t, f.card("kind=text&id=labs/01-start.md").Meaning, "start", "its words are links, too")
	for of, code := range map[string]int{
		"kind=file&id=../before/old.c": 404, "kind=text&id=none.md": 404, "kind=ticket&id=B-1": 404,
		"kind=commit&id=none": 404, "kind=symbol&id=x": 404, "kind=word&id=x": 404, "kind=x": 400,
	} {
		require.Equal(t, code, f.do(request{path: "/api/card?" + of}).Code, of)
	}
}

func TestCardsOfTwoTicketsWithOneID(t *testing.T) {
	f := startFrom(t, script.Name, `const { site } = require("marginalia");
module.exports = site("Sample").card("ticket", c => c.own().text(t => t.date));`).withTexts()
	older := "ttmp/2026/12/29/A-1--older one/index.md"
	f.write(older, "---\nTitle: The older\nTicket: A-1\nStatus: done\n---\n")
	for id, is := range map[string]string{
		"A-1":                                 "**The first**|Why it is there.|Ticket=[A-1](/ticket/A-1);Status=active;Tasks=1 of 2 done;|2026-12-30",
		"ttmp/2026/12/30/A-1--first/index.md": "**The first**|Why it is there.|Ticket=[A-1](/ticket/A-1);Status=active;Tasks=1 of 2 done;|2026-12-30",
		older:                                 "**The older**||Ticket=[A-1](/doc/ttmp/2026/12/29/A-1--older%20one/index.md);Status=done;|2026-12-29",
	} {
		a := f.card("kind=ticket&id=" + id)
		require.Equal(t, is, drawn(a.Blocks), id)
	}
}

func TestCardOfAPlaceInHTML(t *testing.T) {
	f := startWith(t, `
collections: [{name: Book, files: "book/*.html"}]
facets: [{id: x86, label: x86}, {id: arm, label: Arm}]
`)
	f.write("book/ch1.html", `<h1 id="ch1">Start</h1><p>It begins.</p><p><a href="#fig">Figure 1</a></p>`)
	f.write("book/ch2.html", `<h1>Registers</h1><p>About them.</p>
<figure id="fig"><pre><code class="language-py">start()</code></pre><img src="../a.png" alt="A"><figcaption>See <a href="#ch1">1</a>.</figcaption></figure>
<h2 id="where">Where</h2><!-- x86 --><p>rax</p><!-- arm --><p>x0</p>`)
	for of, is := range map[string]string{
		"":                       "**Registers**|About them.|File=book/ch2.html;Words=9;",
		"&place=none":            "**Registers**|About them.|File=book/ch2.html;Words=9;",
		"&place=fig":             "<figure>start() See 1.|In=Registers;",
		"&place=where":           "<h2>Where<p>rax<p>x0|In=Registers;",
		"&place=where&facet=arm": "<h2>Where<p>x0|In=Registers;",
	} {
		require.Equal(t, is, drawn(f.card("kind=text&id=book/ch2.html"+of).Blocks), of)
	}
	a := f.card("kind=text&id=book/ch2.html&place=fig&from=book/ch1.html")
	require.Equal(t, "book/ch2.html", a.Path, "its picture is beside this file")
	require.Contains(t, a.Meaning, "start", "its words are links, too")
	require.Contains(t, a.Blocks[0].Parts[0].HTML, `<a href="ch1.html#ch1">`)
}

func TestCardsOfAScript(t *testing.T) {
	f := startFrom(t, script.Name, `const { site, tickets } = require("marginalia");
module.exports = site("Sample")
  .collection("Labs", c => c.files("labs/*.md").home())
  .link("A", l => l.match(/A-\d/).to((m, r) => r.ticket(m[0])))
  .glossary("glossary.yaml").link("text", l => l.match("lab").to("/"))
  .card("A", c => c.where(t => t.word === "A-2").text(t => t.word + " leads to " + t.to))
  .card("ticket", c => c.where(t => t.open > 5).text("many"))
  .card("ticket", c => c.where(t => t.title).where(t => t.id === "A-1")
    .text((t, c) => t.title + " of " + c.get(tickets()).length + " from " + c.from).own().section("More", s => s.text(t => t.status)))
  .card("text", c => c.where(x => x.front.Status).text(x => x.name + ", " + x.front.Status + ": " + x.sections.map(s => s.title + " " + s.words).join(", ") + ", " + x.ticket.id))
  .card("text", c => c.text(x => x.collection + ", " + (x.ticket && x.ticket.id)).own())
  .card("file", c => c.text(x => x.nme))
  .card("symbol", c => c.own().text(x => x.kind + " " + x.path + ":" + x.line))
  .card("word", c => c.where(x => { for (;;); }).text("never"))
  .card("commit", c => c.text(x => x.subject + ", " + x.files));`).withTexts()
	own := "**The first**|Why it is there.|Ticket=[A-1](/ticket/A-1);Status=active;Tasks=1 of 2 done;"
	for of, is := range map[string]string{
		"kind=ticket&id=A-1&from=labs/01-start.md":                 "The first of 1 from labs/01-start.md|" + own + "|More(active)",
		"kind=ticket&id=A-1&rule=A&word=A-2&to=/ticket/A-1":        "A-2 leads to /ticket/A-1",
		"kind=ticket&id=A-1&rule=A&word=A-1&to=/ticket/A-1&from=x": "The first of 1 from x|" + own + "|More(active)",
		"kind=text&id=labs/01-start.md":                            "Labs, null|**Lab 1: Start**|It calls `start()` in a.py and <b>old_thing()</b>.|File=labs/01-start.md;Words=11;",
		"kind=text&id=ttmp/2026/12/30/A-1--first/index.md":         "index.md, active: , A-1",
		"kind=file&id=a.py":                                        "<mistake>card \"file\": a file has no \"nme\". Did you mean \"name\"?\n  It has: path, name, title, front, ticket, fields\n  at .marginalia.js:12",
		"kind=symbol&id=a.py/start":                                "<own>|function a.py:1",
		"kind=&rule=text&word=lab&to=/":                            "",
	} {
		require.Equal(t, is, drawn(f.card(of).Blocks), of)
	}
	slow := drawn(f.card("kind=word&id=CR3").Blocks)
	require.Regexp(t, `^<mistake>it took longer than 500ms[^|]*\|<own>$`, slow, "what is known stands below")
	var c struct {
		Cards []string `json:"cards"`
	}
	f.ok(request{path: "/api/config"}, &c)
	require.Equal(t, []string{"A", "ticket", "text", "file", "symbol", "word", "commit"}, c.Cards)
}

// labs/01-start.md has the words start and old_thing.
func TestMeaningOfAScript(t *testing.T) {
	for name, x := range map[string]struct {
		choose, mistake string
		start           bool
	}{
		"what it leaves out has no link": {`(word, all) => word === "start" ? null : all[0]`, "", false},
		"with a mistake, the usual rule": {`(word, all) => all[0].nme`,
			"choose: a symbol has no \"nme\". Did you mean \"name\"?\n  It has: id, name, kind, path, line, about\n  at .marginalia.js:3", true},
	} {
		t.Run(name, func(t *testing.T) {
			f := startFrom(t, script.Name, `const { site } = require("marginalia");
module.exports = site("Sample").collection("Labs", c => c.files("labs/*.md").home())
  .source(s => s.choose(`+x.choose+`));`)
			var a documentAnswer
			f.ok(request{path: "/api/file?path=labs/01-start.md"}, &a)
			_, ok := a.Meaning["start"]
			require.Equal(t, x.start, ok)
			require.Equal(t, x.mistake, strings.Join(a.Mistakes, ""))
		})
	}
}

func TestExplanations(t *testing.T) {
	f := startFrom(t, script.Name, `const { site, tickets, param } = require("marginalia");
module.exports = site("Sample")
  .collection("Labs", c => c.files("labs/*.md").home().doc({ text: "What *labs* are.", see: "labs/01-start.md" }))
  .tickets(t => t.doc(c => c.get(tickets()).length + " tickets"))
  .link("lab", l => l.match("lab").to("/").doc({ example: "lab 1", see: "https://example.com/" }))
  .page("P", p => p.at("/p").doc(c => c.nme).param(param("n", x => x.range(1, 9).doc("How many."))));`).withTexts()
	for of, is := range map[string]string{
		"collection Labs": "What *labs* are.|See=`labs/01-start.md`;",
		"tickets":         "1 tickets",
		"link lab":        "Example=`lab 1`;See=[https://example.com/](https://example.com/);",
		"param P/n":       "How many.",
		"page P":          "<mistake>the context has no \"nme\".\n  It has: params, today, get\n  at .marginalia.js:6",
	} {
		require.Equal(t, is, drawn(f.card("kind=doc&id="+of).Blocks), of)
	}
	require.Equal(t, http.StatusNotFound, f.do(request{path: "/api/card?kind=doc&id=page+Q"}).Code)
	require.Equal(t, "Example=`lab 1`;See=[https://example.com/](https://example.com/);",
		drawn(f.card("kind=&rule=lab&word=lab&to=/").Blocks), "in the card of the link")
	var c struct {
		Docs []string `json:"docs"`
	}
	f.ok(request{path: "/api/config"}, &c)
	require.ElementsMatch(t, []string{"tickets", "collection Labs", "page P", "param P/n", "link lab"}, c.Docs)
}
