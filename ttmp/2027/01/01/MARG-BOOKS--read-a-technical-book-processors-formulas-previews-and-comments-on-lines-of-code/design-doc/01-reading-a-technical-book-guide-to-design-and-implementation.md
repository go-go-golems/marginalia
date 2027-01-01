---
Title: 'Reading a technical book: guide to design and implementation'
Ticket: MARG-BOOKS
Status: active
Topics:
    - marginalia
    - reader
    - go
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/htmltext/read.go
      Note: blocks with their lines
    - Path: repo://pkg/htmltext/write.go
      Note: lists of what may stay, and the blocks
    - Path: repo://pkg/server/card.go
      Note: cards
    - Path: repo://web/src/text/htmlblock.ts
      Note: a block of HTML with our links and colours
    - Path: repo://web/src/views/DocumentView.tsx
      Note: a text with its comments
ExternalSources: []
Summary: 'How Marginalia shows a technical book in HTML: parts for one processor, formulas, previews of figures and sections, and comments on single lines of code'
LastUpdated: 2027-01-01T09:51:44.825278277-05:00
WhatFor: ""
WhenToUse: ""
---

# Reading a technical book: guide to design and implementation

## What will work at the end

A compiler textbook has four things that Marginalia cannot show well today. It explains one compiler for
several processors, it has formulas and grammars, its sentences refer to numbered figures on other pages, and
its most important figures are listings of code. After this ticket, a reader of such a book in HTML can

- choose the processor in the bar, and see only the paragraphs for that one;
- read formulas that the browser sets itself, sharp at each size and right in the dark;
- rest the pointer on "figure 2.3" and see that figure, without leaving the sentence;
- comment on line 17 of a listing. The comment stands below that line, and moves with it.

Here is a small text that uses all four:

```html
<h2 id="registers">Registers</h2>
<p>The result is in the register of <a href="#fig-start">figure 1</a>, where
<math><msup><mn>2</mn><mn>64</mn></msup></math> values fit.</p>
<!-- x86 -->
<p>On x86 this is <code>rax</code>.</p>
<!-- arm -->
<p>On Arm it is <code>x0</code>.</p>
<!-- both -->
<figure id="fig-start"><pre><code class="language-c">long start(void) {
    long sum = 10 + 32;
    return sum;
}</code></pre><figcaption>Figure 1. The first function.</figcaption></figure>
```

The occasion is a real book, "Essentials of Compilation" by Jeremy Siek. Its LaTeX source is public, and a
trial showed what a conversion to HTML gives: 202 figures in the edition for Racket, 142 parts that are for
one of three processors, and 443 different formulas within sentences. The text of the book may not be passed
on in a changed form, so it is not in this repository. All examples and tests here are our own.

## What one has to know first

**A text** is a Markdown or HTML file that belongs to a collection in `.marginalia.yaml`. Both become a list
of **blocks**: a paragraph, a heading, a listing, a table or a figure. A block knows its first and its last
line in the file, and that is how a comment finds its place.

| | Markdown | HTML |
|---|---|---|
| Who makes the blocks | the page, `web/src/text/markdown.ts` | the server, `pkg/htmltext` |
| Who writes their HTML | the page | the server, and the page adds links and colours (`web/src/text/htmlblock.ts`) |
| Parts for one facet | yes | **no** |
| Formulas | no | **no**: `<math>` is removed with its content |

**Nothing of an HTML file reaches the browser as it is.** The server parses the file into a tree and writes
each block anew from that tree. An element or an attribute gets out only if it is on a list in
`pkg/htmltext/write.go`. So a file from somebody else cannot run a script, and cannot look like a part of
Marginalia. Each addition below has to keep this rule.

**A facet** is a kind of reader, such as somebody who works on Arm. The bar has a switch for them, if the
settings name some. In Markdown, a line `<!-- arm -->` begins a part for one facet, and `<!-- both -->` ends
it. The page gives such a block the field `only`, and hides it if another facet is chosen.

**A card** is the small window that appears when the pointer rests on a link. The page asks the server,
`GET /api/card`, with the kind of the link, the file, and the place behind the `#`. For a place in a Markdown
text the answer has the beginning of that section. For a place in HTML it has the title of the whole chapter,
because `textCard` in `pkg/server/card.go` leaves HTML out.

**A comment** is stored with the number of its first line, the text of its lines (`quote`) and a few lines
around them. When the file changes, `Locate` in `pkg/comments/locate.go` looks for that text again. Nothing
in this needs to change for a comment on one line of a listing. Only the page cannot make such a comment: it
has one button `+` for each block, and passes the lines of the whole block.

## Part 1: Parts for one facet in HTML

The marks are the same as in Markdown: a comment that contains only the id of a facet, or `both`. The id has
to be one of the settings. Each other comment means nothing, as before.

`htmltext.Options` gets a list `Facets`, and a block the field `Only`. The function `walk` goes through the
tree from top to bottom. It returns at once for a comment today. Now it reads the mark, ends the loose words
before it, and remembers the facet for all blocks that follow:

```go
case n.Type == html.CommentNode:
    if f, ok := w.facet(n.Data); ok { // "arm" gives arm, and "both" gives ""
        w.loose()
        w.only = f
    }
```

The page already knows what to do with `only`, so it does not change.

**A mark counts until the next one,** also if it stands in a `<section>` that ends before. Markdown knows no
sections around it, and one rule for both is easier to remember. **A mark inside of a block**, such as
between two items of a list, has no effect: the block is the smallest part that can be hidden.

## Part 2: Formulas

MathML is the part of HTML for formulas. Firefox and Safari have known it for long, and Chrome since version
109. So no program for formulas is needed on the page, and no font files. The formula is text: it has the
colour of the text, one can search in it, and it is sharp at every size.

`math` moves from the list `removed` to lists of its own. Elements of MathML have a *namespace* in the tree,
so they can be told from elements of HTML with the same name.

- **Elements** are those that draw something: `mi mn mo ms mtext mspace`, fractions, roots, indices, tables
  and the boxes around them. `semantics` is left out and its first child stays: behind it, programs such as
  KaTeX repeat the formula as LaTeX, and that would appear twice.
- **Attributes** are those for space and form. Each value has to consist of letters, digits and `. % + -`. So
  none can contain an address.
- **HTML inside of a formula** is allowed by the standard within `<mtext>`. A few elements for words stay
  there, above all `<code>`. Of all others only the words stay. A name in the grammar of a language is then a
  name like in the rest of the text, and can become a link.

Two things are usually said with a style, and styles do not get out. Both are replaced by an attribute of our
own, which has two or three possible values:

| In the file | What we write | Why |
|---|---|---|
| `style="text-align: left"`, or the class `tml-left` | `data-align="left"` | the columns of a grammar |
| the colour gray, as `mathcolor` or in `style` | `data-quiet` | a part that the reader knows already. Our own gray fits light and dark |

Every other colour goes. A dark blue from a file cannot be read on a dark page.

A formula with `display="block"` outside of a paragraph is a block of its own, so that one can comment on it.

The page writes the words of a formula without looking for links in them, except within `<code>`.

## Part 3: The card of a place

`textCard` gets a branch for HTML. It asks the project for the blocks of the text and looks for the one that
has the place among its `IDs`:

- **A figure, a table, a listing or a paragraph**: this block.
- **A heading**: the heading and the blocks that follow, until the next heading. It ends after the block with
  which 600 characters are reached. This is the limit that sections of Markdown have.
- **The title of the chapter, or something above it**: the card of the whole text, as today.

Below it stands the title of the chapter, so that one knows where the figure is from.

The answer needs a new kind of block, `part`, that holds blocks of an HTML text:

```go
type Block struct {
    Kind  string           // … or part
    Parts []htmltext.Block // of an HTML text: only the server makes these
```

The page writes a `part` with the same function as in the text itself. That keeps the pictures, the colours
of the code and the links, and nothing new can get into the page: a script of the repository cannot make a
`part`, because the grammar for scripts has no word for it.

A section can have parts for several processors. The card shall show the one of the reader, so the page sends
its choice along: `&facet=arm`. The server then leaves the others out *before* it counts the characters.
Otherwise a long part for x86 could use up the room, and the card would be empty for Arm.

## Part 4: Comments on single lines of code

### Where a line of a listing is in the file

In Markdown this is simple: the first line of the code is the one after the fence. In HTML the code can begin
anywhere:

```html
<pre><code class="language-c">long start(void) {
```

The parser does not say where something was. For this reason `scan` already writes an attribute `data-line`
into each tag before the file is parsed. So the line of the `<code>` is known. One special rule counts here:
HTML drops a line break directly after `<pre>`. In that case the code begins one line later.

The server passes the number on: `<pre data-line="14">`. This is also right for a listing inside of a figure,
where the block begins at the `<figure>`.

### How the page draws it

Each line of a listing becomes an element with its number in the file:

```html
<span class="cl" data-n="14"><button class="on" …></button>long start(void) {
</span>
```

The colours of the code come as `<span>` elements that can go over several lines, for example for a long
comment. The function `numbered` in `web/src/text/codelines.ts` closes them at the end of a line and opens
them again in the next. It works on finished HTML, so it does not need to know what the elements mean.

The button is at the left of the line and appears with the pointer on it, like the `+` of a paragraph. A press
makes a comment on this line, and a drag over several lines one on all of them. The menu of the right button
knows the lines, too.

### Where the comment stands

A comment on a line belongs directly below this line, as in the view of a source file. A listing can have 60
lines, and below the listing nobody would see what the comment is about.

This is the difficult part. The listing is HTML from a string, and React does not know what is inside. Three
ways were considered:

| Way | Problem |
|---|---|
| Cut the string at the line, and draw two listings with the comment between them | Each part scrolls to the side alone, and everything is drawn again when a comment begins |
| Put an empty element for the comment into the string | The string changes with each new comment. Then the browser makes all elements anew, and who is writing loses the cursor |
| **Add an empty element to the finished page, and let React draw the comment in there** | The elements have to be looked after by hand |

The third one is chosen. React calls this a *portal*. The string stays the same as long as the file does, and
so do the elements in it. An effect adds `<div class="incode">` behind the line of each comment, and removes it
if the comment is gone.

A comment on **all** lines of a block belongs to the block, and stands below it, as today.

### What else changes

- `#L16` in an address leads to line 16 of the listing, and not only to the block with it. An agent that
  answers a comment gets such an address.
- The draft of a comment on a line has a key of its own. Otherwise it would be the same draft as that of the
  block, if the code begins in the first line of the block.

## Decisions

| Decision | Instead of | Reason |
|---|---|---|
| Extend the HTML texts | More Markdown | Markdown has no places for figures, no indices and no formulas here. HTML has all of them, and there are converters |
| MathML in the file | LaTeX in the file, and KaTeX on the page | No program and no fonts on the page. The conversion happens once, where a mistake can be seen |
| The server picks the part of a card | The page loads the whole chapter | A chapter has about 400 kB. The server has it parsed in any case |
| Only gray of all colours | No colour, or all | It means something in grammars, and we have a gray that fits |
| Lines in every listing of a text | Only where the author wants it | Nothing is visible until the pointer is there |

## Plan

1. Parts for one facet: `pkg/htmltext`, `pkg/project/html.go`; tests in Go, one in the browser.
2. Formulas: `write.go`, `htmlblock.ts`, `style.css`; the tests with hostile files get cases with MathML.
3. The card of a place: `pkg/script/blocks.go`, `pkg/server/card.go`, `pages/blocks.tsx`, `shell/pointer.ts`.
4. Lines of code: `codelines.ts` and its test, `DocumentView.tsx`, `textMenu.ts`, `arrive.ts`.
5. The help pages `configuration` and `guidebook`.
6. One chapter of the book, in a repository of its own, as the trial of everything.

## How it is tested

- **Hostile files.** `TestHostile` has files that try to run something. The output is parsed again, as a
  browser does it, and each element and attribute has to be on a list. With MathML one more property is
  tested: what comes out is the same again when it is read a second time. The known attacks with MathML need
  output that the browser reads in another way than the program that has checked it.
- **The place of a line.** For each listing in a test file, the line with the number `n` has to be line `n` of
  the file.
- **The cursor.** A browser test writes a comment on a line while another comment arrives in the same listing,
  and then goes on writing.
- **The book.** `BOOK=<folder> go test ./pkg/htmltext` runs the general tests on every chapter.

## What is left open

- A formula in Markdown stays text. The same MathML could be allowed there, but nobody has asked for it.
- Previews exist for texts of this repository only, and not for addresses elsewhere.
- A comment on a *part* of a formula is one on its paragraph.
