---
Title: Diary
Ticket: MARG-HTML-CHECK
Status: active
Topics:
    - go
    - marginalia
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "How HTML texts and marginalia check were built, with what went wrong"
LastUpdated: 2026-12-30T13:30:14.604379987-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

Two abilities for Marginalia: read HTML files as texts, and a command that finds references that lead nowhere.

## Step 1: Guide and its review

The guide explains the parts of Marginalia to a newcomer, then the plan. Before writing it I counted what 24 real chapters of a book in a private repository contain, because the plan depends on it: drawings, figures that a script fills, links between chapters.

### Prompt Context
**User prompt (verbatim):** "then, create a ticket to tackle 2 and 3, we dont really need the rest for now. Create a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable. Review with deepseek. Then implement, commit at appropriate intervals and keep a detailed diary as you work (using the diary format from the skill)"
**Assistant interpretation:** 2 is "show HTML texts" and 3 is "a `marginalia check` command", from the list of possible improvements given before.
**Inferred user intent:** The book of another repository becomes readable, and texts stay true while code changes.
**Commit (code):** cfdd866 — "MARG-HTML-CHECK: guide for HTML texts and marginalia check, with the review"

### What I did
- Wrote `design-doc/01-html-texts-and-marginalia-check.md`, reviewed by DeepSeek (`sources/01-design-review.txt`), uploaded to the reMarkable.

### Why
- The page must not run code of a repository, since it can write comments on which an agent acts. This decides most of the design and had to be clear first.

### What worked
- The review named eleven passages. Seven were real gaps: which line an element has that the parser added, where a block ends, how `#s2-3` finds its place without an id in the HTML, what happens to classes in drawings, the exception for images in the policy header, a path without a folder, and what counts as a word.

### What didn't work
- The first call of the review ended with exit code 0 and an empty file. The same call worked a minute later. The cause is not known.

### What I learned
- "Not twice for the same purpose" and "one rule, written twice" stood in the same draft. The reviewer saw the contradiction; it came from mixing three jobs: making HTML harmless, drawing links and checking links.

### What was tricky to build
- Nothing was built yet.

### What warrants a second pair of eyes
- The lists of allowed elements and attributes.

### What should be done in the future
- N/A

### Code review instructions
- Read the guide from "HTML texts: the design".

### Technical details
- 24 files, 3.8 MB, 53 `<svg>`, 166 figures for scripts, 46 links to a place in another chapter.

## Step 2: HTML files as blocks

`pkg/htmltext` reads an HTML file into blocks with lines, and writes their HTML anew from a list of elements. The test on the real book found what the small examples did not.

### Prompt Context
**User prompt (verbatim):** (see Step 1)
**Assistant interpretation:** First step of the plan.
**Inferred user intent:** see Step 1
**Commit (code):** 00ccb26 — "htmltext: an HTML file as blocks with lines, written from a list of elements"

### What I did
- `read.go` marks each start tag with its line and parses the result; `write.go` finds blocks and writes them; `drawing.go` makes an image of an `<svg>`.
- `TestHostile` has 20 attacks. It parses the output again, as a browser does, and compares each element with the list.
- `TestEveryFile` holds for any file: no word is lost, and each block begins on its lines. `BOOK=folder go test ./pkg/htmltext` runs it on a real book.

### Why
- The parser of `golang.org/x/net/html` does what a browser does with missing end tags, but keeps no positions. The tokenizer knows positions, but nothing about missing tags. Both together give both.

### What worked
- All 24 chapters pass both properties.

### What didn't work
- `ch19.html` failed: `15\u00a0W` became `15W`. The program was right. `strings.Fields` treats a no-break space as white space, the pattern `\s+` of my test does not.
- Three expected line numbers in my first test were wrong. Blank lines at the end of a block do not belong to it.

### What I learned
- Words that touch need care: `<span>5.1</span>Why` has space only through the style sheet, which we leave out.

### What was tricky to build
- Loose words between two blocks (`<div><p>a</p>words<b>x</b></div>`) have no element with a line. The walker counts the newlines in the text since the last mark.
- Ids of elements that are no block, such as `<article id="ch2">`, wait for the next block.

### What warrants a second pair of eyes
- `writer.node` in `pkg/htmltext/write.go`: whatever it writes reaches the page as HTML.

### What should be done in the future
- N/A

### Code review instructions
- `go test ./pkg/htmltext -v`; begin with `TestHostile`.

### Technical details
- `Read(source, Options{Style, Link}) Text{Title, About, Words, Blocks, Said, Links}`

## Step 3: HTML in the server and on the page

HTML files of a collection are now in the lists, have an outline, mentions, comments and links. The page draws its links in the blocks that the server sends.

### Prompt Context
**User prompt (verbatim):** (see Step 1)
**Assistant interpretation:** Steps 2, 3 and 6 of the plan.
**Inferred user intent:** see Step 1
**Commit (code):** bd0f3c8 — "HTML files of a collection are texts, with comments, links and an outline"

### What I did
- `Config.IsText`, `pkg/project/html.go`, the field `blocks` in `/api/file`, `web/src/text/htmlblock.ts`, `target.ts`, places by id in `arrive.ts`.
- `web/e2e/html.test.ts`: a chapter that tries to run code in four ways, a drawing whose pixel has the colour of the style sheet, a link to another chapter, a comment that moves with its paragraph.
- Opened all 24 chapters in a browser, in a private copy that was deleted afterwards: no complaint, no broken picture, nothing wider than the page. A chapter is there after 0.4 to 1.3 seconds.

### Why
- The rules for links exist in the page already. The server only makes the HTML harmless.

### What worked
- Nothing in `DocumentView` had to know HTML, except where its blocks come from.

### What didn't work
- `a cycle: … text/markdown.ts > text/htmlblock.ts > text/markdown.ts`. The structure test was right; what both need is now in `target.ts`.
- Figure 17.1 was missing in a picture of the page. It was `loading="lazy"`, which is useless for a picture that is part of the page already. It is gone for drawings.
- Two of my browser tests failed at first: the click in the middle of the paragraph hit a link in it, and the last heading of a text cannot move to the top of the window.

### What I learned
- With `style`, the drawings are right in the dark as well, since the style sheet asks the system. They do not follow the switch of the page.

### What was tricky to build
- `htmlBlock` cuts HTML with `/(<[^>]*>)/`. This is right only because our own writer has escaped every other `<` and `>`. `TestHostile` checks it for each output.

### What warrants a second pair of eyes
- `Elsewhere` in `pkg/project/html.go`: a link to a place that several chapters have stays as it is.

### What should be done in the future
- Books whose links are relative to the folder into which they are built: 302 such links in that book lead nowhere here.

### Code review instructions
- `make build test-browser`, then open an HTML file of a collection.

### Technical details
- Order of texts: `byNumber` in `pkg/project/project.go`, so `ch2` is before `ch10`.

## Step 4: marginalia check

The first version followed the plan and was not good enough: it reported 52 correct names. Git's history now decides, and all of these are gone.

### Prompt Context
**User prompt (verbatim):** (see Step 1)
**Assistant interpretation:** Steps 4 to 7 of the plan.
**Inferred user intent:** see Step 1
**Commit (code):** the one after 'Drawings in HTML have a font without serifs' — "marginalia check: references in the texts that lead nowhere"

### What I did
- `pkg/links` has the rule in Go; `web/src/text/references.json` has 29 examples that both sides are tested with.
- `pkg/check`, `cmd/marginalia/cmds/check.go`, `pkg/repo/history.go`, the setting `check.without`, help pages.
- Read all findings in the collections of two repositories, and those of the book by kind.

### Why
- A tool that reports correct texts is soon ignored. So a missed mistake is better than a false alarm.

### What worked
| Texts | First version | With the history | Of these wrong |
|---|---|---|---|
| Marginalia, collections | 1 | 0 | 0 |
| Glimmung OS, collections | 34 | 10 | 0 |
| The book, without 302 links to the build folder | 68 | 14 | 4 |

The four are a fault of my private copy of the book, which had no `.mjs` and `.svg` files. Eight more are links to pictures and sources in the build
folder, and two are addresses that only that project's own page understands.

### What didn't work
- "No source file has this word" reported `smp_rmb()`, `vdso_read_begin()` and 50 more: functions of Linux in a text about Linux.
- `arch/x86/kernel/smpboot.c` is a file of Linux, but `arch/` exists here as well.
- Links to pictures in a text at a tag were compared with the files at the tag. The page takes those of today.
- `go generate ./internal/web` ended with `withExec pnpm run build ERROR ! exit code: 2`: the container gets only `web/`, and the page's test read `testdata/` outside of it. I had not looked at the message at first, so one run of the browser tests used an old page.
- In that run, the test with the comment failed. The box in which one still writes has the class `thread`, too, so under load the test reloaded the page before the comment was sent. The test now waits for `.msg`.
- A repository without a commit: `exit status 128`. There is no history to read then.

### What I learned
- The question is not "does this exist?" but "did this exist here?". Only the second can tell a mistake from a text about something else.

### What was tricky to build
- Reading the whole history costs time: 0.3 s for 151 commits, 12 s for 5,565. It is read only if a name is missing, and only once.

### What warrants a second pair of eyes
- `dead` in `pkg/check/check.go`: when a path in the words is reported.

### What should be done in the future
- A line that exists but shows something else by now is not found. This would need the text of the line at the time when the reference was written.

### Code review instructions
- `go test ./pkg/check ./pkg/links`, then `marginalia check --tickets` in a repository that you know.

### Technical details
- It ends with exit code 1 if there are findings. Rows: `kind`, `path`, `line`, `written`, `problem`.

## Step 5: Three findings of the review on GitHub

Codex read the pull request and reported three mistakes. All were real, and each has a test now.

### Prompt Context
**User prompt (verbatim):** (see Step 1)
**Assistant interpretation:** Look at the comments on the pull request, as asked for earlier ones.
**Inferred user intent:** see Step 1
**Commit (code):** 6ba181c — "Ignored files by their resolved path, places without words, and headings with --"

### What I did
- `Finding.missing` keeps the resolved path, and git is asked about that.
- `<a id="part"></a>` before a heading gives its id to the next block.
- A heading is looked up as it is written first, and with `--` as `-` only after that.

### Why
- N/A

### What worked
- All Go tests, lint, 72 page tests and 25 browser tests. The findings in both repositories are the same as before.

### What didn't work
- `git check-ignore -- ../out/api.html` refuses a path outside of the repository, and then answers for none of the others. So one such link would have brought back all ignored files.

### What I learned
- "Git ignores none of these" and "git refused to answer" look the same here, since `Repo.Git` gives nothing in both cases.

### What was tricky to build
- N/A

### What warrants a second pair of eyes
- N/A

### What should be done in the future
- N/A

### Code review instructions
- `go test ./pkg/check ./pkg/htmltext`, `make test-browser`

### Technical details
- N/A
