---
Title: Diary
Ticket: MARG-DRAWINGS
Status: active
Topics:
    - marginalia
    - reader
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: 'How links came into diagrams, and what went wrong'
LastUpdated: 2027-01-01T17:34:54.757898901-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

To keep what was asked, what was done and why, and what did not work, for whoever continues with the diagrams of Marginalia.

## Step 1: What is there, the guide, and its review

The question was whether links in an SVG diagram could behave as in a text. The answer had four parts: Mermaid, SVG in a text, SVG files, and the check. Three of them were wanted now. Before the guide
was written, two small experiments decided its shape. `data-in` and `data-id`, set by hand on links in a Mermaid diagram, were enough for cards, menu and press. And a shadow root does not pass on moves of the pointer between two
elements inside it.

The guide was then read by a model that knows nothing of Marginalia. It could follow the way of a link from the text to the card. It could not say what a context is, where a drawing keeps what it was made of, or which moves
are passed on.

### Prompt Context

**User prompt (verbatim):** "other question: in svg diagrams, can we also add links and have them behave according to our tooltip behaviour? say, linking symbols and source inside svg diagram? if not, what changes would that
require?", and after the answer: "then do 1, 2, 4 in a new ticket / docmgr drsign doc"

**Assistant interpretation:** 1 is Mermaid, 2 is SVG in Markdown and in HTML texts, 4 is the check. 3, SVG files that a text shows, is for later.

**Inferred user intent:** A diagram of a system should be a way into its source.

### What I did

- Wrote `scripts/01-what-a-shadow-root-does.mjs`, which prints what the document hears of events in a shadow root.
- Wrote the guide, and had it read by `lunaroute/deepseek-4.1-flash` with nothing but the guide. Its answer is `sources/01-guide-review.txt`.

### Why

- SVG from a comment in the page itself is a risk. Whether a shadow root is enough, and what it costs, had to be known before the plan.

### What worked

- The review found a sentence that said the opposite of what was meant ("Diagrams are none"), and a rule that did not fit its example: `Start` has a capital letter, too.

### What didn't work

- The first call of the model was held back until the text that it sends had been shown. It was sent again, and worked.

### What I learned

- `pointerover` from outside reaches the document with the real element in `composedPath()`. Only moves within the root are missing.

### What was tricky to build

- N/A, nothing was built.

### What warrants a second pair of eyes

- The rule for labels. `Start` in a box is no link, `showCard` is one.

### What should be done in the future

- SVG files that a text shows.

### Code review instructions

- Read the guide from "An SVG that is not an image" on. This part has the risk.

### Technical details

- N/A

## Step 2: Mermaid and SVG on the page

Both elements use the same function, `link`. Mermaid was small: keep the SVG that the library gave, and begin from it each time the context changes. SVG needed the copy from a list, two shadow roots and a way for the pointer in
and out.

The plan had one shadow root. While building it, I noticed that a style sheet in it can speak of our own element with `:host`, and with `!important` wins against our frame. The styles of a drawing are
therefore in a second root inside the first.

### Prompt Context

**User prompt (verbatim):** see Step 1

**Assistant interpretation:** see Step 1

**Inferred user intent:** see Step 1

**Commit (code):** a43eedd, "Names and links in diagrams behave as in the text around them"

### What I did

- `web/src/text/drawing.ts`, `web/src/text/svg.ts` and `web/src/shell/inside.ts` are new. `diagram.ts`, `Html.tsx`, `pointer.ts`, `linkItems.ts` and `textMenu.ts` use them.
- `web/e2e/drawings.test.ts` has four tests: Mermaid, SVG in Markdown, SVG in HTML, and attacks in a comment.

### Why

- The image stays if there is nothing to link. So no drawing without links can look different from before.

### What worked

- Cards, menu and press needed no change of their own, apart from finding the link across the edge of the shadow root.

### What didn't work

- Playwright did not press links in an SVG: it said that another element takes the press, and waited until the time was over. At that place the browser itself gives the right link. The tests move the mouse themselves now.
- A bare `<a>` directly in an `<article>` of the test's HTML text was dropped by the server. This is an old rule for HTML texts. The test uses a paragraph.

### What I learned

- `contain: content` holds back `position: fixed` inside, but not a rule about the element itself.

### What was tricky to build

- No move of the pointer may be heard twice. A move is passed on only if `relatedTarget` is in the same root. Entering from outside has one outside of it, and reaches the document by itself.

### What warrants a second pair of eyes

- The two lists in `svg.ts`, and the rule for addresses.

### What should be done in the future

- Selecting words in a drawing for a comment.

### Code review instructions

- Begin with `link` in `web/src/text/drawing.ts`, then `copy` and `SVGPicture` in `web/src/text/svg.ts`.
- In `web/`: `npx vitest run --config vitest.e2e.config.ts drawings`

### Technical details

- `scripts/03-one-root-or-two.mjs` was written afterwards, to see what had only been concluded. In a window of 800 x 600, the hostile drawing has 800 x 600 with one root. With two it has 784 x 0, in its place.

## Step 3: The check, and its findings in five repositories

The server already reads SVG in HTML texts and throws most of it away. It now keeps the labels with their lines, in a list of their own. If they were in the list with the other words, the page would also say that a chapter "explains" each
file in its drawings, and for Mermaid it does not say so.

A check that reports wrong things is not read for long. So the new version ran over all texts with diagrams in five repositories, next to the version before, and I looked at each of the ten new findings.

### Prompt Context

**User prompt (verbatim):** see Step 1

**Assistant interpretation:** see Step 1

**Inferred user intent:** see Step 1

**Commit (code):** 38f86ef, "marginalia check looks into diagrams, too"

### What I did

- `Drawn` in `pkg/htmltext`, `mermaid` and `drawn` in `pkg/check/read.go`, `Options.Link` for the links of a drawing.

### Why

- A diagram is changed less often than the source, and nothing else says so.

### What worked

- Findings before and after: geppetto 32 and 36, go-go-goja 117 and 119, esp32-s3-m5 17 and 17, compiler-toolkit 47 and 47, a folder of 500 notes 121 and 125. Six of the ten are right.

### What didn't work

- The four in the notes are wrong. They are about other repositories, which have a folder `scripts/` as the notes do. The same rule is wrong in sentences there, so I left it.

### What I learned

- Words of Mermaid itself, such as `subgraph`, give no findings: none has an ending or a `()`.

### What was tricky to build

- A label can have several lines. Each has to get its own line number, so the text is cut at the line breaks before it is trimmed.

### What warrants a second pair of eyes

- Whether the check should leave alone a path whose first folder exists here only by chance.

### What should be done in the future

- N/A

### Code review instructions

- `go test ./pkg/check ./pkg/htmltext`, tests `TestDiagrams` and `TestLinksInADrawing`

### Technical details

- N/A

## Step 4: The help, and three older mistakes that it showed

All help pages, the README and the earlier tickets were compared with what the program can do. A script looked for each key of the settings, each word of a script, each command and each flag. None was missing. Missing
were the things that are no word: which forms in a text are links, which addresses a page has, what a book needs, how a diagram is written. The README got a picture of a diagram and one of the search.

Writing this showed three mistakes that had nothing to do with links in diagrams.

### Prompt Context

**User prompt (verbatim):** "make sure all the documentation is updated for all the work we did (in previous tickts) too. glazed doc, etc.."

**Assistant interpretation:** Help pages, help of the commands, README, AGENT.md, and the front pages of the tickets.

**Inferred user intent:** Somebody who did not take part should find what there is.

**Commit (code):** d9caa30, 786e6e1 and 52655f1

### What I did

- `pkg/doc/guidebook.md` has new parts "Diagrams", "Other forms" and "Addresses". `configuration.md`, `javascript.md`, the README, AGENT.md and the help of two commands were completed.
- Five early tickets had an empty front page, and say now what came of them. Those that are merged and have no open task are `complete`.
- `web/pictures.mjs` takes the new pictures of the README from Marginalia's own repository.

### Why

- The card of a ticket shows its summary. An empty one says nothing.

### What worked

- The documents of this repository have no dead reference for `marginalia check`.

### What didn't work

- **Drawings without `xmlns` were broken images.** I wanted to see whether the copies look like their images, and took a book with 200 drawings. The first run found no drawing with a link, although I had put one into each. None of
  them had an `xmlns`, so none had ever been shown. `asImage` in `markdown.ts` adds it.
- **A block of code could not have a block in it.** The help shows how to write a ```` ```mermaid ```` block, and for this it puts four backquotes around it. The page ended the outer block at the inner one.
- **Code between several backquotes was not understood**, neither on the page nor by the check. It reported `![words](address)` in the help as a picture that is not there.

### What I learned

- The comparison of copy and image first gave differences of up to 4 percent of the points. They were all at edges, because the two lie some tenths of a pixel apart. After a blur of two pixels no point of the 199 drawings is
  different.

### What was tricky to build

- A pattern of Go has no reference back to what it has matched. The check therefore has one alternative for each number of backquotes, up to four. The page has one pattern for all. (This was a mistake, see Step 5.)

### What warrants a second pair of eyes

- The states of the earlier tickets.

### What should be done in the future

- N/A

### Code review instructions

- `marginalia help guidebook`, and the README on GitHub, where the diagram of the parts has to be drawn.

### Technical details

- In `web/`, with a server on a clone: `node ../ttmp/…/scripts/02-copy-and-image.mjs http://127.0.0.1:8795 FOLDER TEXT…`. Without links in the drawings, put one into each `</svg>` of the clone first.

## Step 5: What Codex found in the pull request

One comment, and it was right. The pattern for code between several backquotes, from Step 4, knew up to four of them. With six, it took six at the beginning and four at the end. The check then cut the text at places in the wrong order and
ended with a panic, on a text that is correct Markdown.

### Prompt Context

**User prompt (verbatim):** "merge them all"

**Assistant interpretation:** Merge the five pull requests in their order, the last one after its review.

**Inferred user intent:** See Step 1 and Step 4.

### What I did

- `codeUntil` in `pkg/check/read.go` looks for the next run of exactly as many backquotes. The pattern only finds where code begins.
- `TestBackquotes` has ten cases, and the pattern of the page gives the same for each. `FuzzPieces` tries random texts.

### Why

- Four alternatives for four numbers were a list where a rule was needed.

### What worked

- 233,000 random texts in 15 seconds without a panic. In 600 texts of three repositories the check finds the same as before.

### What didn't work

- The version before: `panic: runtime error: slice bounds out of range [9:8]`, for a line with six backquotes around one letter.

### What I learned

- The comparison in large repositories of Step 4 could not show this. No text there has more than four.

### What was tricky to build

- N/A

### What warrants a second pair of eyes

- N/A

### What should be done in the future

- N/A

### Code review instructions

- `go test ./pkg/check`, and `go test ./pkg/check -run '^$' -fuzz FuzzPieces -fuzztime 15s`

### Technical details

- N/A
