---
Title: Diary
Ticket: MARG-RACKET
Status: active
Topics:
    - marginalia
    - reader
    - go
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://examples/racket-names
      Note: the program that asks Racket
    - Path: repo://pkg/names/lines/lines_test.go
      Note: TestRacket, with the real program
    - Path: repo://pkg/names/racket.go
      Note: the reader for brackets
    - Path: repo://web/e2e/racket.test.ts
      Note: from a sentence to the definition
ExternalSources: []
Summary: ""
LastUpdated: 2027-01-01T09:51:45.161700281-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

How Marginalia learned Racket: colours, names in files and texts, and a program that asks Racket itself.

## Step 1: Measurements and design

Before the design I asked Racket about the code of the book, and counted what a reader of chapter 2 would get. Two results changed the plan: the
analysis takes 42 seconds, so it needs a memory, and the book writes `_` where its code has `-`.

### Prompt Context

**User prompt (verbatim):** "Ok, create a new ticket to handle one two three four, and a separate one for 5. Then add a design doc, impement, commit at appropriate intervals and keep a detailed diary as you work (using the diary format from the skill). and then write a vault report."

**Assistant interpretation:** This ticket is for number 5 of my list: colours for Racket, and a program that finds Racket names. The others are in MARG-BOOKS.

**Inferred user intent:** Read a book about compilers beside the code that it gives to its readers, and later beside the compiler that one writes with it.

**Commit (code):** N/A

### What I did

- A program that prints everything `drracket/check-syntax` reports for three small files, with `prefix-in`, `only-in`, a macro, a struct and a class.
- The same for all 83 `.rkt` files of the book's support code, with the time of each.
- A count of the 239 words in the code of chapter 2: 56 are defined in the support code, and 7 more if `-` may stand for `_`.
- The guide, and seven tasks.

### Why

- The 7 words are `assign_homes`, `select_instructions` and so on: the functions that a reader has to write. They matter most.

### What worked

- `syncheck:add-jump-to-definition` gives the file and the original name also behind `prefix-in` and `only-in`.

### What didn't work

- `support/type-check-Cif.rkt:2:9: collection not found`: ten files need the package `graph`, which is not installed here. These will be searched as
  text.
- Files without `#lang`, such as the tests in `support/tests`, are data for the compiler. Expanded, they give nonsense. The program has to leave them out.

### What I learned

- All files share one namespace in the measurement. So a module is compiled once, although many files require it. Still 42 seconds, of which
  `utilities.rkt` takes 9 and `interp.rkt` 7.
- check-syntax reports nothing for a method of a class.

### What was tricky to build

- N/A

### What warrants a second pair of eyes

- The rule `_` for `-`. It is there for one book. It counts only for Racket names, and only if the word itself is not defined.

### What should be done in the future

- N/A

### Code review instructions

- Read "What is different in Racket" in the guide, then its table of definitions.

### Technical details

- Racket 8.10, `make-traversal` with a class that overrides `syncheck:find-source-object`, `add-definition-target`, `add-jump-to-definition` and
  `add-arrow/name-dup/pxpy`.

## Step 2: A reader for brackets, and the page

Names and colours without any program of Racket. This part has to be right also for files that Racket cannot read, which is the normal state of a
compiler that somebody is just writing.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Parts A to C of the design.

**Inferred user intent:** (see Step 1)

**Commit (code):** 8331171 — "Names in Racket files"; 72b9e48 — "Colours for Racket, and links from its names in a text"

### What I did

- `pkg/names/racket.go`: `readRacket` makes a tree, `defined` finds definitions in it, `inRacket` the words.
- `wordsOf` in `index.go`: the words of a document, now with `-`, `?` and the like, and with `_` for `-`.
- `LANG.racket` in `highlight.ts`, one more rule in `refs` of `links.ts`.
- `RACKET=…/support go test ./pkg/names -run TestRacketFolder -v` reads a folder and checks that each name stands where the reader says.

### Why

- A list of regular expressions cannot tell a `define` at the top from one in a function.

### What worked

- 691 definitions in the book's code, each at its place.

### What didn't work

- The comment above a first definition began with `lang racket`: the line `#lang` was taken for a comment of a shell script.
- `(define-debug-level trace 1)` defined nothing. A form that begins with `define-` and is not known now defines a variable.

### What I learned

- `[x 1]` in a `let` looks like a call. So only `(` makes one, and `[` does not.

### What was tricky to build

- The reader has to end for every text. `TestRacketEnds` gives it each beginning without its end, and a million open brackets. Below 500 levels it skips
  the rest of the file.

### What warrants a second pair of eyes

- `deep = 500` and the skipping in `piece`.

### What should be done in the future

- N/A

### Code review instructions

- `TestRacketDefinitions` has a line for each form. Then `racket.go` from top to bottom.

### Technical details

- `found` has two new fields: `last`, as the tree knows the end, and since Step 3 `of`, the class of a method.

## Step 3: The exact program

`examples/racket-names` asks Racket. Most of the work went into what `drracket/check-syntax` does not say, or says in another way than I expected.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Part D of the design, and its trial with the book.

**Inferred user intent:** (see Step 1)

**Commit (code):** ea8e7b1 — "A program that asks Racket what its names mean"; then "Racket: methods, contracts and patterns, and a test in a browser"

### What I did

- The program, `TestRacket` in `pkg/names/lines`, a part in `marginalia help name-sources`, and `web/e2e/racket.test.ts`.
- A comparison of both ways over the book's code. In the files that Racket can expand, they find the same 612 definitions.
- A trial in the book's folder, with a permission in a configuration folder of its own, so that the user's stays as it was.

### Why

- The comparison is a strong test, because the two ways share no code: one reads brackets in Go, the other gets the places from the expander.

### What worked

- 4,058 definitions and 8,939 uses, none wrong and none unknown. The first run takes 42 seconds, a second one 6.

### What didn't work

- `support/type-check-Cif.rkt:2:9: collection not found`, and the same for nine more that need the package `graph`. Four require a file that is not there. All of them are searched as text.
- The struct `Var` had no links from other files. Its module exports it with `contract-out`, and the name that arrives is
  `provide/contract-id-Var.1`. In patterns of `match`, nothing arrives at all.
- One definition differed in kind: in `(define-syntax-rule (define-debug-level name level) …)` the inner list was taken for a definition.
- In `(send x m)`, I skipped the object and kept the method, and not the other way round.
- `interp_exp` in the chapter led to an arbitrary one of more than 20 classes.

### What I learned

- check-syntax marks a part of a word: `item` in `item-price`. My design wanted no link there. Now there is one, which is better.
- `identifier-binding` works with the scopes of an expanded module, without running it. This is how the patterns are resolved.

### What was tricky to build

- Each guess beyond check-syntax can make a wrong link. So a guess has a condition, `if: type`, which is checked at the end, when the kinds of all definitions are
  known.

### What warrants a second pair of eyes

- `meaning-in` and the walk with `if: type`.
- The memory: `required` has to find each file that a file depends on. It follows the imports of modules, and for the file itself the strings in its `require`.

### What should be done in the future

- Files that cannot be expanded are tried in each run. They are most of the 6 seconds.

### Code review instructions

- `git ls-files '*.rkt' | examples/racket-names | head` in a repository with Racket. Then `read-file` in the program.
- `go test ./pkg/names/lines -run TestRacket -v`

### Technical details

- In the chapter: 319 links to the support code.

## Step 4: A fault of MARG-BOOKS, found with the eyes

The page of the name `Var` beside the chapter looked wrong: its tab stood above the left half. The cause was older than this ticket.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** What I find on the way in my own work of today has to be repaired.

**Inferred user intent:** (see Step 1)

**Commit (code):** "The tabs of the right half stand above it again, and code has no ligatures"

### What I did

- Compared with the installed version, which was right. So the branch had caused it.
- A comment in a listing now has the class `incode`, and no longer `here`, which a strip of tabs has, too.
- Each rule that sets the font for code also turns off ligatures, since `font:` sets them back.
- A test for each. Both failed with the build from before, and pass now.

### Why

- `.here { position: sticky }` was meant for a comment. It also took `position: absolute` from the strip.

### What worked

- Looking at a picture of a page that no test was about.

### What didn't work

- 67 browser tests had passed with this fault. None looked at where a strip stands.

### What I learned

- A short name for a class is global. Before a new one, `grep` for it in `src/`.

### What was tricky to build

- N/A

### What warrants a second pair of eyes

- N/A

### What should be done in the future

- N/A

### Code review instructions

- "each strip of tabs is above its view" in `web/e2e/dock.test.ts`.

### Technical details

- The strip stood at 538 and not at 783, so 245 pixels too far to the left. This is the width of the list of files: with `sticky`, `left: 538px` counts from
  the window and not from `main`.

## Step 5: A small sample finds what the book had hidden

For a picture without any text of the book I wrote a page of my own, with one function. Its name had no link. The book had 319 links, so I had taken this part
for finished.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** (see Step 4)

**Inferred user intent:** (see Step 1)

**Commit (code):** 5411331 — "Racket names between tags, and back from a name to the texts"

### What I did

- The server now also searches the words of the blocks of an HTML text, and not only the file with its tags.
- `links.Racket` and `links.OnlyRacket` divide a text into words as Racket does. `pkg/names` and `pkg/project` use the same function.
- `OfName("total-of")` also gives the texts that write `total_of`.

### Why

- In the file stands `<code>sum_to</code>`. For Racket, `<` and `>` are signs of a name, so this whole piece was one word.

### What worked

- In the chapter, 10 more links: `pe_exp`, `pe_neg`, `pe_add`, `interp-tests` and `compiler-tests`. They stand in no listing. All the other names do, and there without tags, which hid
  the fault.

### What didn't work

- The card of `assign-homes` had no "Explained in" in the picture of Step 3. I had looked at this picture and not noticed it.
- A line with both spellings was given twice.

### What I learned

- A large real example says whether something works at all. A small one says whether it works for the reason that I think.

### What was tricky to build

- N/A

### What warrants a second pair of eyes

- In backquotes, `total-of` also counts as a mention of `total` and of `of`. This was so before, for each text with a `-` in its code.

### What should be done in the future

- In an HTML text, `Said` does not know the language of a listing. So `(report 10)` there is no mention of `report`. In Markdown it is one.

### Code review instructions

- `pkg/links/racket.go`, then "a text in HTML" in `web/e2e/racket.test.ts`.

### Technical details

- N/A

## Step 6: The report for the vault

One report on both tickets is in the vault go-go-parc, in `Projects/2027/01/01/`. DeepSeek read the draft once, as somebody who knows neither the project nor Racket.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** One report for both tickets, with examples of my own, since the vault is public.

**Inferred user intent:** Know in some years what this work has shown.

### Evidence and commits

- The review is in `sources/01-deepseek-review-of-the-vault-report.md`.
- I ran the section "Try it" as it is written, with and without the contract. Both gave the line with column 27.

### Noteworthy decisions or failures

- The reviewer stumbled over "behind" for an element that comes after another one, over "sign" for a character, and over *jump*. All three are explained or replaced.
- A draft said that most of the 42 seconds are spent in two files. It is 16 of them. It also said that most of the 6 seconds of a second run go to files that cannot be expanded.
  I measured this afterwards: 5 of 6.

- Correction: Step 3 and the report said that `interp_exp` is a method of more than 20 classes. It is 19, and there is one plain function with this name, in `interp-Lint.rkt`.
  The links of the chapter lead to this function. The report had sounded as if there were no link. I saw it when I looked at the running page, and corrected the report and the guide.

### Remaining requirements and next action

- The branch `task/books` was not pushed at this time.

## Step 7: The review of pull request 10, and code in cells

Codex found a real fault in the pull request: of two classes in one file with the same method, always the first one was meant. All chapters of the book are now converted, and one of them showed a fault in the style of the page.

### Prompt Context

**User prompt (verbatim):** "ok what'snext? and yes open PR", and then "can we do all chapters"

**Assistant interpretation:** Open the pull request, read its review, and convert the rest of the book.

**Inferred user intent:** Read the whole book in Marginalia, with the version that gets merged.

**Commit (code):** the one with this step

### What I did

- `inRacket` says of a word whether it stands in `(send x m)` or `(super m)`, and `fromWords` in which class. `ofClass` in `pkg/names/index.go` then leaves out every method that is not meant for sure.
- `.prose pre code` has no padding any more. In a second commit, the last listing in a cell lost its margin, too: a picture of a page still showed 28 pixels below it, where a cell with text has 8.

### Why

- A wrong link is worse than none. In `(send x draw)`, nobody knows the class of `x`, and `(super draw)` can be in another file.

### What worked

- `TestRacketClasses` failed first with `5:19 draw of "a%"`: even the definition in `b%` led to the class `a%`.
- The browser test for a listing in a cell measured 32 pixels above the first line with the old program, and 12 with the new one.
- Lint, Go tests, 118 page tests and 70 browser tests pass.

### What didn't work

- My first version looked for classes among the functions with a body. These are only the functions with more than one line, so classes with short methods were missing. The test showed it.
- The browser tests take `dist/marginalia` if `MARGINALIA` names no other program. I ran them with the installed version first, and all five failed.

### What I learned

- The exact program had hidden this fault, too. In the book it knows the place of each use, and the reader for brackets only fills in where it does not.

### What was tricky to build

- A method can have the name of a function. Within its class the bare word means the method, after `send` only a method, and elsewhere the function.

### What warrants a second pair of eyes

- `ofClass`: whether `(send x m)` may lead to the only method with this name in the file. I kept this.

### What should be done in the future

- N/A

### Code review instructions

- Start with `ofClass` and its test. `GOWORK=off go test ./pkg/names -run TestRacketClasses`

### Technical details

- `.prose :is(p, li, td, th, h1, h2, h3, h4) code` gives words of code a padding. It also matched a listing in a cell or a list. Its lines are blocks within an inline element, so the padding made an empty line before and after them.
