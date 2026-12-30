---
Title: HTML texts and marginalia check
Ticket: MARG-HTML-CHECK
Status: active
Topics:
    - go
    - marginalia
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/check/check.go
      Note: When a reference is dead
    - Path: repo://pkg/htmltext/write.go
      Note: What of an HTML file may stay
    - Path: repo://pkg/links/links.go
      Note: Where a reference leads
    - Path: repo://web/src/text/htmlblock.ts
      Note: Links in HTML blocks
    - Path: repo://web/src/text/references.json
      Note: Examples for Go and the page
ExternalSources: []
Summary: HTML files as texts with comments and links, and a command that lists references that lead nowhere
LastUpdated: 2026-12-30T13:30:14.361094791-05:00
WhatFor: Understand the parts of Marginalia that matter for this, and what is built in which order
WhenToUse: Before changing how texts are read or how links are found
---

# HTML texts and `marginalia check`

This guide is for somebody who starts to work on Marginalia and has not seen its code. It explains the parts of the program that matter for two new abilities, then what is to be built, in which order, and how to see that it works. It was written before the code. Everything under "The parts of Marginalia" exists at revision `c51fe02`, and "today" means that revision. Everything under a heading with "the design" is a plan. Only the survey of 24 HTML files has been done.

## What will work at the end

A repository has a book. Its chapters are HTML files:

```html
<article id="ch2">
<h1>Page tables</h1>
<p>A table has 512 entries. <code>map()</code> in <code>boot/image.c:80</code>
fills them, see <a href="#s2-3">below</a>.</p>
<script>startPlayground("walk")</script>
```

The settings name them like any other texts:

```yaml
collections:
  - name: Book
    about: One chapter for each part of the kernel.
    files: book/ch*.html
    style: book/book.css      # colours for the drawings
```

Then the chapters are on the page, in the order 1, 2, … 10. A reader opens one and gets paragraphs, tables and drawings in the same type as every other text. `map()` leads to its definition. Beside each paragraph is a `+` for a comment. The script does not run.

The second ability is a command:

```text
$ marginalia check
| kind    | place               | written          | problem                                      |
| line    | docs/boot.md:14     | boot/image.c:912 | the file has 340 lines                       |
| file    | docs/boot.md:31     | boot/old.c       | there is no such file                        |
| heading | book/ch2.html:3     | #s2-3            | the text has no such place                   |
| name    | README.md:22        | map_all()        | no source file has this word                 |
marginalia: 4 references lead nowhere
$ echo $?
1
```

It reads all texts and lists the references that a reader could follow into nothing. An agent calls it after it has changed code, and a build can fail because of it.

## The parts of Marginalia

### What the program does

Marginalia shows a git repository in the browser. At one side are its **texts**, at the other its source code. Both have comments in the margin. People write them on the page, and a coding agent answers them on the command line.

There are two programs in one. The **server** is written in Go. It reads files, asks git, keeps comments in a SQLite database and answers requests with JSON. The **page** is written in TypeScript with React. It asks the server for data and makes HTML from it. The finished page is built into the Go program, so there is one file to install.

```text
 files, git ──> pkg/repo ──┬──> pkg/names    what a name means
                           ├──> pkg/project  texts, tickets, mentions
 .marginalia.yaml ─> pkg/config              │
 comments.db ────> pkg/comments              │
                           └────────┬────────┘
                                    v
                               pkg/server ──JSON──> web/src  (browser)
                                    ^
 cmd/marginalia/cmds ───────────────┘  serve, config, texts, comments …
```

Read an arrow as "is used by". The commands in `cmd/marginalia/cmds` use the same packages as the server. `marginalia texts` calls the same function as the first page, so both show the same list.

### From a file to a text

`.marginalia.yaml` lists **collections**. A collection is a named group of texts with one or more patterns for file names. `pkg/config/config.go` reads it:

```go
type Collection struct {
    Name  string    // "Book"
    Files Patterns  // which files, in this order
    About string    // with it, the collection has a page of its own
    Home  bool      // shown one by one on the first page
    ...
}
func (c Collection) Has(path string) bool
func IsText(path string) bool { return strings.HasSuffix(path, ".md") }
```

`IsText` is the reason why an HTML file is not shown today. It may belong to a collection, but `Project.collections()` in `pkg/project/project.go` leaves out what is no text.

For each text the lists need a title, the first sentence and the number of words. This is an `outline`, made by `outlineOf(path, text)`. Reading 1,700 texts takes seconds, so the result is kept for each file until the file changes. `repo.PerFile` does this: it takes a function of one file and calls it only for files that are new or changed.

### From a text to paragraphs

When a reader opens a text, the page asks `GET /api/file?path=docs/boot.md`. `getFile` in `pkg/server/read.go` answers. For a text, the answer is a `documentAnswer`:

| Field | Content |
|---|---|
| `text` | the whole file |
| `threads` | the comments, with the lines on which they are now |
| `meaning` | for each word of the text that is a name in the source: where it is defined |
| `tag`, `files`, `beside` | only for texts that belong to a git tag |

The page turns `text` into **blocks**. `blocks()` in `web/src/text/markdown.ts` goes through the lines once:

```ts
export interface Block {
  kind: 'code' | 'h1' | 'h2' | 'h3' | 'h4' | 'hr' | 'table' | 'quote' | 'ul' | 'ol' | 'p';
  a: number;     // its first line in the file
  b: number;     // and its last
  text: string;  // its Markdown
}
```

A block is what can be commented on. The lines `a` and `b` are essential. A comment is stored with a path, line numbers and the text of these lines. When the file changes later, the server looks for the old lines and finds the new place (`Thread.Locate` in `pkg/comments`). Without line numbers, a paragraph could be shown but nobody could ask about it.

`pieces()` in `web/src/views/sections.ts` then puts each block under its headings, for folding and for the outline at the side. `DocumentView.tsx` draws each block as a `div.blk` with a `+` button, and the threads below it.

### From words to links

`blockHTML()` makes HTML from one block. All characters of the file go through `esc()`, which writes `<` as `&lt;`. So a text cannot bring HTML of its own into the page. This is a rule of the program: `web/src/shell/Html.tsx` is the only place where a string becomes HTML, and what arrives there has been escaped.

Links are found in the words. `linked()` in `web/src/text/links.ts` looks for paths such as `boot/image.c:80` and for names such as `map()`, and wraps them in `<a>`. Two functions decide where a link leads:

- `pick(p, ctx, old)` says which file is meant by a path in running text. An exact path wins, then a file in the same folder, then the only file whose path ends like this. If two fit, there is no link.
- `target(url, ctx)` in `markdown.ts` says where the address in a Markdown link `[words](url)` leads. It is relative to the folder of the text, as on GitHub.

### Why the server must not trust a repository

The page may write comments, and an agent acts on comments. A script that runs in the page could write one in the reader's name. A repository can come from anybody. Opening it must therefore never run its code.

Two walls exist. The first is `esc()`. The second is a header that the server sends with each answer, the **Content Security Policy** (`pkg/server/server.go`). `default-src 'self'` tells the browser to run only scripts that come as files from the server itself. For images there is an exception, `img-src 'self' data:`, so that a picture can be written into the page. A `<script>` in the page's text and an attribute `onclick="…"` are refused.

HTML texts need HTML from a repository in the page. This touches the first wall, so most of the design is about replacing it with an equally strong one.

## HTML texts: the problem

It is easy to show an HTML file: put it into a frame. The reader would then see a foreign page inside of ours. It would have no comments, no links to source, and no outline. All these depend on blocks with line numbers. So an HTML file has to become the same blocks as a Markdown file.

I looked at the 24 chapters of a book in another repository, which is private, to see what real files need. They have 3.8 MB of HTML. The numbers are counts of tags:

| Found | What follows |
|---|---|
| 3,400 paragraphs, 360 tables, 10,000 `<code>` | The ordinary case has to be good |
| 53 drawings as `<svg>` in the text, coloured by classes from a style sheet | Without the style sheet they are black areas |
| 166 interactive figures: empty `<div>`, filled by a script | They stay empty. Their captions are worth reading |
| `<div class="callout">` with several paragraphs inside | A `<div>` is no block by itself |
| 46 links to a place in another chapter, `<a href="#ch6">` | The chapters were made to be joined into one page |
| names `ch1.html`, `ch10.html`, `ch2.html` in the order of the alphabet | Numbers in names have to be compared as numbers |

## HTML texts: the design

### Which side does what

```text
 book/ch2.html
     │  pkg/htmltext.Read     Go: parse, remove, split, count lines
     v
 blocks: kind, a, b, text, html (only allowed elements), ids
     │  JSON, field "blocks" of /api/file
     v
 web/src/text/htmlblock.ts    page: links in the words, addresses of links
     │
     v
 DocumentView                 the same as for Markdown
```

Two jobs are separate here. The server makes the HTML *harmless*, and the page *draws* links in it, with the functions that it uses for Markdown. A third job, *checking* links on the command line, comes later in this guide and has its own answer. Removing dangerous parts is done in Go, because there it can be tested without a browser and before anything reaches one.

### Decision: allow, do not forbid

**Context.** One can remove `<script>`, `onclick` and `javascript:` addresses. New ways to run code appear with new versions of browsers, and such a list is never complete.

**Decision.** `pkg/htmltext` has a list of elements and attributes that may stay. It does not edit the source text. It parses it into a tree and writes new HTML from the tree. Nothing gets into the output that this writer did not write.

| Treatment | Elements |
|---|---|
| kept | `p h1…h6 ul ol li dl dt dd table caption thead tbody tfoot tr th td pre code blockquote figure figcaption hr br a b strong i em u s del ins kbd samp var sub sup small mark q cite abbr dfn span details summary img` |
| removed with all inside | `script style template noscript iframe object embed head nav button input select textarea canvas video audio` |
| `svg` | becomes an image, see below |
| everything else | the element goes, its content stays |

| Attribute | On |
|---|---|
| `href` | `a` |
| `src`, `alt` | `img` |
| `colspan`, `rowspan` | `td`, `th` |
| `start` | `ol` |

`class`, `style`, `id` and everything beginning with `on` disappear. Drawings are the exception: inside an `<svg>` everything stays, because it becomes an image, and in an image nothing runs. An `id` from a text could be the same as one of the page's own, so ids travel beside the HTML in a list.

**Consequence.** The book looks like Marginalia and not like itself. That is intended: texts of one repository should look alike. The policy header stays as it is and remains the second wall.

### Lines

Go's parser `golang.org/x/net/html` builds the same tree as a browser, also for HTML with missing end tags. But it does not say on which line an element was. The package has a second, simpler part, the **tokenizer**. It goes through the source from left to right and gives each tag with its exact bytes. We use both:

```text
mark(source):
    line = 1
    for each token of the tokenizer:
        if it is a start tag:
            write it with one more attribute, data-line="<line>"
        else:
            write it unchanged
        line += number of newlines in the token's bytes
tree = parse(mark(source))
```

Now each element that was written in the file knows its line. The parser also adds elements that HTML allows to leave out, such as `<tbody>`. They have no mark. Such an element takes the line of the first marked element inside it, or else that of the element before it. The writer does not copy `data-line`, since it is not on the list. If the source has such an attribute already, ours comes first, and the parser keeps the first of two.

The lines of a block follow from the marks:

```text
a = line of the block's element; for loose words, the line on which they begin
b = the larger of
      a
      (a of the next block) - 1, or the last line of the file for the last block,
      then back over empty lines
```

So a removed `<script>` between two paragraphs counts to the first of them. This is harmless: `a` to `b` is used to store the text on which a comment stands, and a few more lines in it do not change where it belongs.

For HTML in one single long line all blocks have line 1. A comment then belongs to that line, and appears below its last block. This is correct and not pretty. I accept it, because such files are made by programs and rarely read.

### Blocks

```text
walk(node):
    p, h1…h6, ul, ol, dl, table, pre, blockquote, figure, details, hr, svg, img:
        one block
    removed element:
        nothing
    other element with a block somewhere inside:      e.g. <div>, <article>
        for each child: walk(child)
        words and inline elements between two blocks become a paragraph
    other element:                                    e.g. <div>only words</div>
        a paragraph
```

The interface, in the package `pkg/htmltext`:

```go
// Block is a part of the text that can be commented on.
type Block struct {
    Kind string   `json:"kind"` // h1 … h4, table, code, or p for the rest
    A    int      `json:"a"`    // first and last line
    B    int      `json:"b"`
    Text string   `json:"text"` // only words; for the outline and for search
    HTML string   `json:"html"` // allowed elements only
    IDs  []string `json:"ids"`  // places inside it to which a link can lead
}

type Text struct {
    Title  string   // the first h1, else <title>
    About  string   // the first paragraph after the title
    Words  int
    Blocks []Block
    Said   []Said   // words with their line and whether they are in <code>
}

func Read(source string, o Options) Text
```

`Options` has the style sheet for drawings and a function that changes addresses. Both are explained next.

### Drawings

An `<svg>` in a page can contain scripts and links. As an **image**, the browser runs nothing in it and loads nothing for it. The page does this already for drawings in Markdown. So an `<svg>` becomes `<img src="data:image/svg+xml,…">`.

An image does not see the style sheet of the page around it. The drawings of the book have `class="f-ink"` and get their colours from `book.css`. The new setting `style` names this file, and its text is put into each image. It is used for nothing else, so it cannot change our page. Without `style`, a drawing has the colours that it says itself.

The size needs care. An image with only a `viewBox` has no width of its own, so the writer adds `width` and `height` from it.

### Links between chapters

A link `<a href="#ch6">` in chapter 2 leads nowhere if no element in chapter 2 has this id. The outline of each HTML text gets the list of its ids. In the page, a place is found like this. The view has one `div.blk` for each block, and each of them gets the block's ids in an attribute, `data-ids="s2-3 f2-1"`. When a reader follows `#s2-3`, `arrive.ts` looks first for a heading with this slug, as today, and then for a block with this id, and scrolls there. A place inside a long table therefore leads to the beginning of the table.

If an id is missing in the text itself and exactly one other text of the same collection has it, the address becomes `ch6.html#ch6`. This happens in the server, which knows all texts.

### What changes in the existing code

| Place | Today | Then |
|---|---|---|
| `config.IsText(path)` | `.md` | method of `Config`: `.md`, and `.html` in a collection |
| `project.outlineOf` | Markdown | title, first sentence and words from `htmltext` |
| `project.listen` | words of Markdown lines | for HTML from `Text.Said` |
| `project.collections` | order by path | order by path, numbers as numbers |
| `server.getFile` | `documentAnswer` for `.md` | for every text, with `blocks` for HTML |
| `web/src/text/world.ts`, `srcURL` | `/doc/` for `.md` | for every text |
| `DocumentView.tsx` | `blocks(f.text)` | `f.blocks` if there are any |
| `arrive.ts` | a heading by its slug | also by the ids of a block |

An HTML file outside of all collections stays source. `web/index.html` of a web application is code, and nobody wants to read it as a text.

### The page's half

`htmlBlock(html, ctx)` gets HTML that our own server wrote. Every `<` in it begins a tag, and every `<` of the text is `&lt;`. So it can be cut into tags and words with one regular expression and needs no second parser:

```text
htmlBlock(html):
    for each piece of html.split(/(<[^>]*>)/):
        <a href=X>:   t = target(X)          the rule for Markdown links
                      if t: write our <a>    else: write only the words
        <img src=X>:  a file of the repository through /picture/, or a data image
        <code> … :    remember that we are in code
        other tag:    write it unchanged
        words:        if inside a link: write them
                      else: linked(words)    the rule for files and names
```

The writer escapes `>` in attributes as well, or this cut would be wrong. There is a test for it.

## `marginalia check`: the design

### What counts as a reference

| Kind | Written | It leads nowhere if |
|---|---|---|
| `file` | `[words](old.md)`, `boot/old.c` in the text | no such file |
| `line` | `boot/image.c:912` | the file has fewer lines |
| `heading` | `[words](boot.md#paging)`, `#paging` | the text has no such heading or id |
| `name` | `map_all()` | no source file contains this word |

A tool that reports correct texts is soon ignored. So for each kind the question is when we can be sure.

**Files in running text.** `drivers/gpu/i915.c` may be a file of Linux, about which the text speaks. It is a reference to our repository only if it has a folder, and its first folder exists here, at the top or beside the text. A name without a folder, such as `old.c`, is never reported, because there is no way to tell to whom it belongs. A path that fits two files is no error, since it is no link either. An address in a Markdown link is always meant as an address, so there no such condition is needed.

**Names.** The index of names cannot decide this. `memcpy()` is defined in a library and not in the repository, and yet it is right to mention it. But the source calls it, so the word `memcpy` occurs in some source file. If a word followed by `()` occurs in no source file at all, not even in a comment, the function was renamed or removed, or never existed.

**Code examples.** Between ``` marks stands code, which can be an example of anything. Only the place behind the marks, as in ```` ```c boot/image.c:90 ````, is a reference, since the page makes a link of it.

The order in which `pick` looks, for a path `w` in a text in the folder `d`:

| | Rule | Example in `docs/boot.md` |
|---|---|---|
| 1 | `w` is a path from the top | `boot/image.c` |
| 2 | `d/w` is a file | `notes.md` means `docs/notes.md` |
| 3 | exactly one file ends with `/w` | `image.c` means `boot/image.c` |
| 4 | several end with it, or none | no link |

`target` is simpler: `../boot/image.c` is resolved from `d`, and a folder means its `README.md`. There is no guess.

### Which texts are read

A diary of last month describes a function that was removed last week. The diary is right: it says what was true on that day. So `check` reads the texts of all collections, but not the tickets, whose diaries and designs belong to their time. `--tickets` adds them. For a diary that is a collection, there is a setting:

```yaml
check:
  without: ["diary/**"]
```

A text that belongs to a git tag is compared with the files at that tag, as the page does it.

### One rule, written twice

The page decides in TypeScript where a link leads. `check` has to decide the same in Go. If the two differ, the tool reports links that work, or keeps silent about dead ones.

There were three ways:

1. *Run the page's code in Go, with a JavaScript engine.* One rule, but a large new part for 60 lines.
2. *Move the rule into the server, which then sends finished links.* One rule. But comments, previews and commit messages are also made into links in the page, while somebody types. All that would need requests.
3. *Write the rule in Go as well, and hold both to the same examples.*

**Decision:** the third. `testdata/references.json` has the examples. Each says which files exist, what is written in which text, and where it leads:

```json
{"in": "docs/boot.md", "written": "image.c", "leads": "boot/image.c",
 "why": "the only file with this name"}
```

A test in Go and one in TypeScript read this file. Who changes the rule changes the file, and then both tests fail until both sides are changed. This does not prove that the two are equal. It covers the cases that somebody has thought of.

### Packages and flow

```text
 cmds/check.go ──> pkg/check ──> pkg/project   which texts, their headings
                       │  ─────> pkg/repo      files, lines, words
                       └───────> pkg/links     pick, target, slug
```

```go
package links

type Files struct{ … }                  // finds files by the end of their path
func (f *Files) Pick(written, from string) (path string, several bool)
func (f *Files) Target(url, from string) (path, hash string, ok bool)
func Slug(heading string) string

package check

type Finding struct{ Kind, Path string; Line int; Written, Problem string }
func Run(c *config.Config, r *repo.Repo, p *project.Project, o Options) ([]Finding, error)
```

```text
Run:
    words = all words in all source files          (kept for each file)
    for each text:
        files = files now, or at the text's tag
        for each reference in the text, with its line:
            path = Pick or Target
            missing  -> file
            line too large -> line
            hash without heading or id -> heading
        for each name() in the text:
            not in words -> name
```

The command prints rows with Glazed like the others, so `--format json` works. If there are findings, it ends with an error, and the exit code is 1.

## Steps

Each step can be tried alone and gets a commit.

1. **`pkg/htmltext`.** Marking lines, allowed elements, blocks, drawings. Try it: `go test ./pkg/htmltext`. The tests contain hostile HTML.
2. **HTML as a text in the server.** `IsText`, outlines, mentions, order, `style`, `blocks` in the answer. Try it: `marginalia texts Book` prints titles, and `curl …/api/file?path=book/ch2.html` prints blocks.
3. **The page.** `htmlblock.ts`, `DocumentView`, links to ids. Try it: open a chapter, comment on a paragraph, fold a section.
4. **`pkg/links` and the shared examples.** Try it: change one example, and both test runs fail.
5. **`marginalia check`.** Try it in this repository, whose own help pages it has to pass.
6. **A real book.** All 24 chapters, with pictures of some pages. `check` on two repositories: read each finding and count the wrong ones.
7. **Help pages, README, diary.**

## How to know that it is right

| Question | Test |
|---|---|
| Can a text run code? | Go tests with known attacks. A browser test with a chapter that tries, and that fails at any complaint of the console |
| Is anything lost? | For the 24 chapters: take the tree, delete the removed elements and drawings, and collect all words between white space. The words in all blocks have to be the same, in the same order |
| Are the lines right? | For each block: its first words stand on the lines `a` to `b` of the file |
| Is a comment where it belongs? | A browser test writes one, changes the file above it, and finds it again |
| Does `check` report correct texts? | Read all findings in two real repositories |

The second and third row are properties that hold for every file. They are tested on all chapters and not on one example. The book cannot be published, so the repository has a small chapter with the same constructions, `pkg/htmltext/testdata/`, and the test on the book reads its folder from an environment variable.

## What was built differently

The plan above is as it was before the code. Three things changed while it was built; the diary has the details.

- **Git's history decides what is dead.** "No source file has this word" reported 52 names in the book, all of them functions of Linux
  that the text explains correctly. A name or a path is now reported if the repository *had* it once and has it no more. A path is also
  reported if the folder for it exists here and the file does not. All 52 were gone, and so was a path of Linux that begins with `arch/`.
- **A text at a tag is compared with the tag and with today.** A path that came later is no mistake.
- **The shared examples are in `web/src/text/references.json`.** The page is built in a container that gets only `web/`, so a test there
  cannot read a file outside of it.
- **The rows have `path` and `line`** instead of one column `place`.

## Risks and open points

- **Interactive figures stay empty.** Running their scripts would need a separate origin for foreign code. That is a different project. The caption stays, and the button "Source" shows the rest.
- **Callouts lose their frame.** The class `callout` is a habit of this book and no part of HTML. If more books need it, a setting can name such classes.
- **An image is not text.** Words in a drawing cannot be selected or searched.
- **`check` cannot know what a text means.** "We removed `map_all()`" is a correct sentence and will be reported. The number of such cases in real texts decides whether `name` stays on by default. Step 6 measures it.

## Where to begin reading

| File | For |
|---|---|
| `pkg/config/config.go` | settings, `Collection` |
| `pkg/project/project.go` | `collections`, `outlineOf`, `listen` |
| `pkg/server/read.go` | `getFile` |
| `web/src/text/markdown.ts` | `Block`, `blocks`, `target` |
| `web/src/text/links.ts` | `pick`, `refs`, `linked` |
| `web/src/views/DocumentView.tsx` | how blocks and comments are drawn |
| `web/e2e/` | tests in a real browser, with a small repository of their own |

Start with `go test ./...` and `marginalia serve` in this repository. Open a help page such as `pkg/doc/guidebook.md`, look at the answer of `/api/file` in the browser's tools, and follow one paragraph through the functions above.
