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
