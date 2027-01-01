---
Title: Diary
Ticket: MARG-BOOKS
Status: active
Topics:
    - marginalia
    - reader
    - go
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: 'How additions for technical books came about: what the trial with a real book showed, and how each part was built'
LastUpdated: 2027-01-01T09:51:44.952065442-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

This diary records how Marginalia learned to show a technical book in HTML: what a trial with a real book showed, how each of the four
parts was built, what failed, and what a reviewer should look at.

## Step 1: A trial with a book, and the design

The user has a book on compilers as EPUB and wants to read it in Marginalia. I converted a few pages by hand, in both of the ways that
Marginalia knows, and looked at what was missing. Four additions came out of that, and a fifth one for the language Racket, which has the
ticket MARG-RACKET. This step has the findings and the design. Nothing is built yet.

### Prompt Context

**User prompt (verbatim):**

```text
Ok, create a new ticket to handle one two three four, and a separate one for 5. Then add a design doc, impement, commit at appropriate
intervals and keep a detailed diary as you work (using the diary format from the skill). and then write a vault report.
```

The numbers belong to a list that I had proposed when the user asked "we could extend marginalia though, what do you think would best be
added?": (1) previews of figures and sections, (2) comments on single lines of code, (3) formulas in HTML texts, (4) the switch for
processors in HTML texts, (5) Racket.

**Assistant interpretation:** Two tickets with a design document each, both built on a branch, with chapter 2 of the book as the trial in
the folder of the book, and a report for the Obsidian vault at the end.

**Inferred user intent:** Read this book in Marginalia, with an agent that answers questions, and with the additions useful for each
other technical book.

### What I did

- Converted some chapters of the EPUB mechanically, and looked at them in Marginalia.
- Read the LaTeX source of the book, which its author has published on GitHub, and counted: 202 figures in the edition for Racket, 142
  parts for one of three processors, 1,048 listings in both editions together.
- Sent 443 different formulas from sentences and 65 large ones through two converters.
- Read how blocks, cards and comments work: `pkg/htmltext`, `pkg/server/card.go`, `pkg/comments/locate.go`, `DocumentView.tsx`.
- Wrote the design document.

### Why

- A list of wishes alone does not say what the text format has to carry. Only the conversion showed that Markdown is no target for this
  book: it has no places for figures, no indices and no formulas in Marginalia.

### What worked

- Temml turned 442 of the 443 formulas in sentences into MathML. Chrome draws them without any program, also in the dark.
- The places of comments need no change. A comment is stored with a line and its text, and nobody had required whole paragraphs.

### What didn't work

- pandoc as the converter: it fails on the chapter as a whole, and on all large formulas with nested tables.
- Of the 65 large formulas, only 16 went through Temml at the first attempt. Most of the others use macros of the book that my table did
  not have yet. This belongs to the conversion and not to Marginalia.
- In the pictures of the EPUB, all formulas and grammars are PNG files with a white background.

### What I learned

- `textCard` in `pkg/server/card.go` leaves out the place of a link for HTML: `if place != "" && !config.IsHTML(p)`. So the card for
  "figure 2.3" says what the chapter is about, which the reader knows.
- `walk` in `pkg/htmltext/write.go` returns at once for a comment. The marks of facets never had a chance.
- `math` is in the list of elements that go with their content, next to `script`. That was right as long as nobody had looked at MathML,
  because `<mtext>` can contain HTML.

### What was tricky to build

- Nothing is built. The difficult decision was where a comment on a line stands. Its place is in the middle of HTML that comes as a
  string. If that string changes, the browser makes all elements anew and the writer loses the cursor. The design adds an element to the
  finished page and lets React draw into it.

### What warrants a second pair of eyes

- The rule for HTML inside of `<mtext>`: most known attacks with MathML are there.

### What should be done in the future

- N/A

### Code review instructions

- Read the design document first, its section "What one has to know first" explains the terms.

### Technical details

- The book's licence does not allow passing on a changed version. Its text, its figures and the converted chapter stay out of this
  repository, which is public. All tests have examples of their own.

## Step 2: Parts for one facet in HTML texts

The marks `<!-- arm -->` and `<!-- both -->` now work in HTML as they do in Markdown. The page needed no change: it already hides blocks
with a field `only`, whoever has made them.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Part 1 of the design.

**Inferred user intent:** Read the book for one processor.

**Commit (code):** da74047 — "Parts for one facet in HTML texts, with the marks that Markdown has"

### What I did

- `Options.Facets` and `Block.Only` in `pkg/htmltext/read.go`, `walker.facet` in `write.go`. `project.Blocks` passes the ids of the settings.
- The end of a block no longer includes a line with only a mark (`nothing` in `read.go`).
- `TestFacets`, and the first test in the new file `web/e2e/book.test.ts`.

### Why

- A comment stores the lines of its block. With the mark in the last line, the quote would contain `<!-- arm -->`, which belongs to the next
  block.

### What worked

- Everything at the first attempt.

### What didn't work

- No failures observed.

### What I learned

- Loose words behind a comment of several lines got a number that was too small: `walk` did not count the line breaks inside of a comment.
  It does now.

### What was tricky to build

- To decide what a mark inside of a `<section>` means. It counts until the next mark, also behind the section.

### What warrants a second pair of eyes

- A mark inside of a list or a table has no effect and gives no message. `marginalia check` could report it.

### What should be done in the future

- N/A

### Code review instructions

- Begin with `walker.facet` in `pkg/htmltext/write.go`. `go test ./pkg/htmltext -run TestFacets`.

### Technical details

- A facet that the settings do not name stays a comment.

## Step 3: Formulas

MathML gets out of an HTML text now, written anew from lists of its own in `pkg/htmltext/math.go`. Columns and the colour gray are kept as
`data-align` and `data-quiet`. Everything else that a style says is lost.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Part 2 of the design.

**Inferred user intent:** Formulas and grammars that one can read at each size and in the dark, instead of pictures.

**Commit (code):** 1ffc099 — "Formulas in HTML texts"

### What I did

- `math.go` with the lists, `formula` for elements of MathML, `inFormula` for the words in them.
- 13 more files in `TestHostile`, and a new test with 20,000 random files.
- `htmlblock.ts` looks for names in a formula only within `<code>`.
- Styles for columns, for gray, and for wide formulas, which can be scrolled.

### Why

- Temml writes `class="tml-left"` for a column and `style="color:#808080;"` for gray. Passing classes and styles on would let a file use
  each class of our own page.

### What worked

- The output is read again as a browser does it, and the elements have to be the same in the same order. All hostile files passed.
- A program with 400,000 random files, which I ran once, found no forbidden element and no forbidden attribute in 152,984 blocks.

### What didn't work

- That program reported 5,700 blocks in which a browser sees other elements than we have written. I looked at them: all come from a list
  item outside of a list, or from a `<div>` within a paragraph. Both were so before, and none of these elements is a forbidden one. None
  comes from a formula. The permanent test therefore checks the lists for random files, and the order only for the chosen ones.
- My browser test for "a formula stays in its place" first passed for the wrong reason: the formula was moved 900 pixels down, outside of
  the window, where no element can be found. I saw it because I took the protection away and the test still passed. With 150 pixels upwards
  it fails without the protection.

### What I learned

- `mpadded` can move its content anywhere. Without `overflow: clip` a file could draw words over the bar of Marginalia.
- In the golang parser, elements of MathML have the namespace `math`, and HTML inside of `<mtext>` has none. So one switch is enough to
  tell them apart.

### What was tricky to build

- The words of a formula are collected in two places: by the writer, and by `words`, which the other functions use. Both have to leave out
  the same things, such as the LaTeX behind `<semantics>`. `TestEveryFile` compares them.

### What warrants a second pair of eyes

- `inFormula` lets eight elements of HTML through: `code b i em strong sub sup var span`, without any attribute.

### What should be done in the future

- Lines between rows of a table (`\hline`) are a style of each cell, and are lost.

### Code review instructions

- Begin with `pkg/htmltext/math.go`, then `listed` and `allowed` in `read_test.go`. `go test ./pkg/htmltext`.

### Technical details

- Values of attributes have to fit `^[\w.%+-]{1,20}$`.

## Step 4: The card of a place

When the pointer rests on "figure 3.1", the card shows this figure. On a link to a section it shows the heading and the beginning, with
the parts for the chosen processor only.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Part 3 of the design.

**Inferred user intent:** Look at a figure from another page without losing the sentence.

**Commit (code):** d219f72 — "The card of a place in an HTML text shows the figure or the section"

### What I did

- `htmltext.At` chooses the blocks. It is a function of the blocks alone, so it can be tested without a server.
- A new kind of block, `part`, in `pkg/script/blocks.go` and `web/src/pages/blocks.tsx`. The card asks with `facet`.

### Why

- The blocks are written by the same function as in the text. So names in the figure are links, and the code has its colours.

### What worked

- Links to another chapter needed nothing: `Elsewhere` had already found in which file the place is.

### What didn't work

- The browser test for a section waited 8 seconds for a card that never came. The link was below the edge of the window. The test moved the
  pointer there, which scrolled the page, and a card goes away when the page scrolls. That is right; the test scrolls first now.

### What I learned

- The limit for a section has to be counted after the other processors are left out. Otherwise a long part for x86 would leave an empty card
  for Arm.

### What was tricky to build

- A heading directly below another heading. The card of "Two" would have been only its title, so a deeper heading stays as long as no words
  have been shown.

### What warrants a second pair of eyes

- `At` gives nothing for everything up to the first `<h1>`. A file with its title at the end would have no cards.

### What should be done in the future

- N/A

### Code review instructions

- Begin with `pkg/htmltext/place.go` and its test.

### Technical details

- `GET /api/card?kind=text&id=book/ch3.html&place=s3-1&facet=arm`

## Step 5: Comments on single lines of a listing

Each line of a listing has a `+` of its own. A comment on it stands below this line, in Markdown and in HTML texts. This was the largest
part, and its tests found a weakness that was there before.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Part 4 of the design.

**Inferred user intent:** Ask about one line of a program in the book, and find the answer there.

**Commit (code):** a4b99c3 — "Comments on single lines of a listing in a text"

### What I did

- The server writes `data-line` on a `<pre>`: the line of the file on which the code begins. `web/src/text/codelines.ts` makes an element of
  each line.
- `web/src/views/InCode.tsx` adds an element behind the line and lets React draw the comment in there.
- The drag over numbers, which the view of a source file had, became a hook of its own: `web/src/views/usePick.ts`.
- `keep` in `web/src/views/sections.ts` lets the blocks keep their identity when the file changes.
- `web/e2e/lines.test.ts` with four tests.

### Why

- See "Where the comment stands" in the design. The string of the listing must not change while somebody writes.

### What worked

- The format of the comments did not change, and neither did the commands for agents. They get the number and the text of the line.

### What didn't work

- `TypeError: Cannot read properties of null (reading 'querySelectorAll')` in all four tests. The component with the effect was *inside* of
  the block. React runs the effects of a child before the element around it is known. It stands behind the block now.
- The cursor was lost when a new paragraph appeared above. The blocks were numbered by their position, so each block below became another
  one. This was so before, and for comments on paragraphs, too. Blocks are now recognized by their text.
- The lines of a listing were 15 pixels high instead of 20. I saw it in a picture of the page, and no test had noticed. `code` sets its font
  with a short form that also resets the height of a line. A test measures it now.
- I wrote my tests into `web/src/views/sections.test.ts` and did not see that this file existed. `git status` showed it as changed and not
  as new. The five tests in it are back, and mine stand below them.

### What I learned

- In HTML a line break directly behind `<pre>` does not count, and one behind `<pre><code>` does. So the first line of the code depends on
  where the line break is. `TestLinesOfCode` has eleven ways to begin a listing.

### What was tricky to build

- An element that is moved loses the cursor, even if it is the same element. `InCode` looks at which field has the cursor before the change,
  and gives it back after the move.
- A listing can begin in the first line of its block. Then the comment on the block and the one on the first line would have shared one
  draft. The draft of a line has another key.

### What warrants a second pair of eyes

- `InCode` changes elements that React has made from a string. It adds only siblings of a line, and React does not look at them.
- `keep` is greedy. If a new paragraph has the same text as one far below, the blocks between are taken for new. Nothing is wrong then, but
  a cursor there is lost.

### What should be done in the future

- On a screen without a pointer, the `+` of a line is invisible, like the one of a paragraph. A long press opens the menu.

### Code review instructions

- Begin with `web/src/views/InCode.tsx`, then `codelines.ts`. The second test in `web/e2e/lines.test.ts` describes what must not happen.
- `make test test-web`, then the browser tests. All 17 files with 64 tests passed.

### Technical details

- `<span class="cl" data-n="14"><button class="on"></button>code↵</span>`; the line break is inside, so that copied text is unchanged.

## Step 6: A real chapter

The second chapter of the book now exists as an HTML text, made by a program from the LaTeX source of the authors. It has 370 formulas, 26
figures and 84 listings. All of them arrive in Marginalia, and the switch shows one processor of three.

The chapter and its converter are in the folder of the book, which is a repository of its own without a remote. The licence of the book does not
allow to publish a changed version, and Marginalia's repository is public. So nothing of its text is here.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Chapter 2 and its converter in the folder of the book, as agreed before.

**Inferred user intent:** See whether the additions are enough for the real book before all of it is converted.

**Commit (code):** 0e0116d — "Lists of terms in a text, and x86 behind a number"; in the folder of the book 461b338, 5765637 and 1c7fdb1

### What I did

- `tools/convert/convert.py`: reads the LaTeX, expands the macros of the book itself, counts sections and figures as the book does, and
  writes HTML. `formulas.cjs` gives all formulas to Temml at once. Only the two TikZ drawings go through LaTeX and dvisvgm.
- Listings and addresses are set apart first, before comments are removed.
- Every label is counted twice: once over the whole book, and once while the chapter is written. If the two numbers differ, the program stops.
- `BOOK=<folder>/book go test ./pkg/htmltext`, and pictures of eight places, in light and dark and for each processor.

### Why

- The epub has x86 only, and its formulas are pictures. The LaTeX source has three processors and the formulas themselves.
- The macros depend on the processor: one name of a language is `x86` with an index in one part, and "assembly" in a shared one. A table of
  macros for Temml cannot say this. So they are expanded before.

### What worked

- All 370 formulas. In the trial, with a table of macros, 16 of 65 large ones had worked.
- The tests of Marginalia accept the file without a change.

### What didn't work

- My trial script had cut all assembler listings at the first `%`: `movq $10, %rax` became `movq $10,`. In LaTeX, `%` begins a comment, but not
  within a listing. I saw it only when I read the source again. Nothing of that script is used any more.
- `IndexError: string index out of range` at a link whose address contains `%28`. The same cause.
- Words in formulas came out as letters of mathematics (𝖵𝖺𝗋), which no search finds. They are `<mtext>` now, and `<var>` within it.
- A list with one item for each processor: a mark cannot stand within a list. The program makes several lists, which begin with the same number.
- Three faults showed only in the pictures: a drawing in black on a dark page, the caption of one figure as the description of another
  drawing, and a list of terms in which the words lay on each other. The last one was a fault of Marginalia.
- "2.2.1 x86" was shown as "2.2.1 ×86". The font Inter writes a sign for "times" between digits. This was so in each text about x86.

### What I learned

- The book itself says "This subset of Python" in the edition for Racket. I compared it with the source: it is a slip of the authors, and not of
  the converter.

### What was tricky to build

- What belongs to two processors, such as `{riscv,arm}`. A mark names one facet, so the program writes such a part twice, with the right names in
  each copy.

### What warrants a second pair of eyes

- The numbers of the figures differ from the printed book, since the source has three processors.

### What should be done in the future

- The other chapters. 1, 10 and 11 run already, and need `\eqref` and three drawings. 3 to 9 stop at a listing within a table.

### Code review instructions

- Begin with `Chapter.read` and `Chapter.command` in `convert.py`. `tools/convert/convert.py 2` has to print one line and nothing below it.

### Technical details

- Source: `8745d80` of IUCompilerCourse/Essentials-of-Compilation. Temml 0.14.1. The run takes 4 seconds.

## Step 7: Lines of a listing behind lines that are not shown

The second review of pull request 10 found that a comment could stand on the wrong line of a listing in an HTML text. The server said only where a listing begins, and the page counted on from there. Now the server says the line of each line if they do not follow each other.

### Prompt Context

**User prompt (verbatim):** "merge #10, do, 2, 3"

**Assistant interpretation:** Merge the pull request, after the review has been read and its finding repaired.

**Inferred user intent:** Use the new version for reading the book.

**Commit (code):** the one with this step

### What I did

- In `pkg/htmltext/read.go`, `scan` writes `<!--data-line 7-->` into a `<pre>` behind everything that has lines and is not shown: comments, tags over several lines, scripts, drawings, formulas.
- In `pkg/htmltext/write.go`, the writer keeps the line of the source for each line that it writes. `data-line` has one number as before, or all of them, as in `1 3 4`.
- `numbered` in `web/src/text/codelines.ts` takes these numbers.

### Why

- Only `scan` knows the lines of the source. The tree that the parser makes has none.

### What worked

- The browser test failed with the old program in the way that the review describes: a comment on line 6 was kept with the words of line 5.
- For all 13 pages of the book, the server gives the same blocks as before.
- Lint, Go tests, 118 page tests and 71 browser tests pass.

### What didn't work

- The first version took a line break within a formula for a line of the listing. It is a space now.
- The first version of the browser test waited for a field that does not exist, and failed with both programs.

### What I learned

- A mark has to stand before a start tag, not behind it. Behind `<title>` it would be words.

### What was tricky to build

- Where a mark may stand, see above, and that the source could contain such a comment itself. `scan` leaves those out.

### What warrants a second pair of eyes

- A line break that is written as `&#10;` is a line on the page and none in the source. The lines behind it in the same piece of text are still one too high.

### What should be done in the future

- N/A

### Code review instructions

- Start with `say` in `scan`, and with `TestLinesOfCode`. `GOWORK=off go test ./pkg/htmltext`

### Technical details

- N/A
