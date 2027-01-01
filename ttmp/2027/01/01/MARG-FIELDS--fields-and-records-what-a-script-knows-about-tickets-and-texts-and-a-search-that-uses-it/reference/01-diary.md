---
Title: Diary
Ticket: MARG-FIELDS
Status: active
Topics:
    - marginalia
    - javascript
    - reader
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: 'How the index of the texts, fields and records were built, and what went wrong'
LastUpdated: 2027-01-01T16:39:54.740030538-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

To keep what was asked, what was done and why, and what did not work, for whoever continues with the search of Marginalia.

## Step 1: The guide, and its review

The request was an idea of how searching, an index and the rules of scripts fit together. The answer had five parts, and three of them were wanted now. This ticket
is the third. The guide was written before any code, and a model that knows nothing of Marginalia read it.

Most of its questions were about how two parts meet: does a record appear because its title fits, or because the text below it fits? Does "the best section of each text"
hide further steps of one diary? What does "the field has no values" mean if one of 166 tickets makes a mistake? Each of them was a decision that I had not written
down.

### Prompt Context

**User prompt (verbatim):** "then yes, I want ctrl-K, but let's brainstorm a bit on how to do the search / indexing framework and how our scripting + APIs
play into that. What do you think? also, I would like to package a set of scripts with marginalia itself so they can be easily reused, say, the docmgr
stuff. How would you potentially organize that?", then "look at ~/code/wesen/go-go-golems/goja-bleve, maybe there is something there?", and then
"add 1 2 3. we can deal with 4 5 later on."

**Assistant interpretation:** 3 is this ticket: fields and records in scripts, conditions in Ctrl-K, and an index of Bleve below the search inside of texts.

**Inferred user intent:** To find something in hundreds of tickets by what it is about, and not only by its letters.

### What I did

- Wrote the guide, and had it read by `lunaroute/deepseek-4.1-flash` with nothing but the guide. Its answer is `sources/01-guide-review.txt`.
- Tried with a small program what an index of 22 MB of Markdown costs.

### Why

- Fields, records and the index touch the script, the server and the page. A mistake in the contract between them is cheapest in a text.

### What worked

- The review named the decisions that were missing. They are in the guide now: a record is found by its title, a field is unique for its name and its thing, and a mistake in
  a field of tickets takes away the whole field, because a part of it would look like an answer.

### What didn't work

- The new property of an answer was called `type` in the draft. This is also the name of a field, and a word for what somebody types. It is `fill` now.

### What I learned

- Bleve with a stemmer and without the positions of words needs as much space as the texts themselves.

### What was tricky to build

- N/A, nothing was built.

### What warrants a second pair of eyes

- Whether what belongs to a ticket should have its fields. I think so: who types `subject:power` wants what was written about it.

### What should be done in the future

- Parts 4 and 5 of the proposal: one search over all repositories, and a search by meaning.

### Code review instructions

- Read the guide from the top to "What can be typed".

### Technical details

- N/A

## Step 2: The index of the texts

Until now each typed letter read through all texts. That was fast enough, but "sleeping" did not find "sleep", and of 300 places nobody knew which one is good. Now Bleve
finds the sections that have all words, also with another ending, and our own code finds the best line in each of them.

The index depends only on the files, never on the script. So a change of a rule does not make it again.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** "with Bleve underneath", only for what stands inside of texts.

**Inferred user intent:** Better places, and the same speed in a repository that grows each day.

**Commit (code):** 7d94f4e — "An index finds words inside of texts, also with another ending"

### What I did

- `pkg/fulltext`: words and stems (`words.go`), sections and the value of a line (`section.go`), what is shown of it (`excerpt.go`), and the index (`index.go`).
- `pkg/search/texts.go`: makes the index right beside the answers. An answer waits 300 ms for it, and then says `reading: true`. The window asks again every 700 ms.
- `marginalia run` waits until everything was read, because a program cannot look again.

### Why

- Without positions, the index is 22 MB for 22 MB of Markdown. What Bleve cannot say then, the line, is cheap to find: only in sections that it has named.

### What worked

- A second program on the same folder gets an index in memory after 300 ms. Bleve's own file lock is the test for it.

### What didn't work

- My first measurement took 80 s. It read every folder on the disk, also those that git ignores. With the files of `git ls-files` it is 4.7 s.
- The first answers took 51 ("deep idle") to 111 ms ("sleeping"). There were two causes. The stems were compared by taking whole sections apart: now only words that begin like the
  stem are looked at. And `names.Of` compared the stamps of all files for each typed letter, which is 40 ms: now `search.known` does it once in a second.
- A cache inside of `names.Of` broke `TestLeftOutButRead` and `TestKept`, which change a file and ask at once. So it is in the search, and not in `names`.
- `golangci-lint` did not accept a variable called `close`, because it hides the word of Go. It is `dense`.

### What I learned

- Two seconds of work at the start are not felt, and 40 ms for each letter are.

### What was tricky to build

- Ending. The server, a test and a program all close the index while it may still be written. `Close` first stops the reading, waits for its end, and only then closes the index.

### What warrants a second pair of eyes

- `pkg/search/texts.go`, `read` and `Close`: the lock, and the reading that a newer one replaces.

### What should be done in the future

- Only English has stems. A repository could name another language.

### Code review instructions

- `pkg/fulltext/index.go`, then `go test -race ./pkg/fulltext ./pkg/search`.

### Technical details

| | before the fixes | after |
|---|---|---|
| deep idle | 51 ms | 15 ms |
| sleeping | 111 ms | 14 ms |
| con | 70 ms | 29 ms |
| the | 79 ms | 41 ms |

## Step 3: Fields and records

A script says `.field(name, of, f)` and `.records(name, files, f)`, and every other rule reads them. The words of the grammar were quickly written. Most of the work was in
what is kept: the result for one document lives until its file changes, and so the function must not see anything that can change without it.

My own tests found three things that the guide had wrong or had forgotten. They are below, and in the guide.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** One rule for a field, and everything uses it: the window, folders, pages, cards and programs.

**Inferred user intent:** To describe a repository once, in clean small scripts.

**Commit (code):** c5d171e — "Fields and records: what a script knows about tickets and texts can be typed in Ctrl-K"

### What I did

- `grammar.js`: `field` and `records` of the site, `field` in a `param`, the query `records(name)`, a function for `facts`, and how all this is joined with a pack.
- `run.js`: `alone` computes something from one document and keeps it. `recordsOf`, `valuesOf` and `fieldsOf` use it. `addresses` knows where a record leads.
- `pkg/script/fields.go`: the questions from Go, and the functions that `run.js` calls. `apart` gives one document a limit of its own.
- `pkg/search/typed.go` takes apart what was typed. `pkg/search/fields.go` has the values of each entry, and the lines that help.
- The pack for docmgr: `records.js` with Steps, Tasks, `task:open` and `type:design-doc`.
- Rows for `marginalia config`, two sections in `marginalia help javascript`, types for editors, tests in Go and in the browser.

### Why

- A result is kept by path and stamp because the largest repository has 188 diaries with 1,577 steps. After a change of one file, one diary is cut again.
- A mistake in a ticket's field takes the whole field away, and one in a text's field only the value of this text. There are few tickets, and their rule is corrected at once. Of two
  thousand texts, one is often strange.

### What worked

- Each example of the guide and of the help page runs as a test, and an editor's types are checked with the same examples. This check found two mistakes in the types: a rule for folders
  could not give `x.fields.subject`, because it is a list that is only for reading, and a list of records could not have gaps.
- A document that takes too long is a mistake of its own. Goja cannot catch an interrupt in JavaScript, so `apart` catches it in Go and gives back a text.

### What didn't work

- `ReferenceError: Cannot access a variable before initialization`, in every script at once: `noRecords` was a `const` below its use. It is a function now.
- My test for tasks failed with `a document has no "text"`. A `tasks.md` without a heading has no sections, so a rule could not see its lines at all. Now a document for such a rule has its
  whole `text`, and `to` can be the number of a line.
- The record of a text with `date:` in its front matter had no date. In a collection only `created:` counted, and for a single document both. Both count everywhere now.
- A program of `marginalia run` could not have read the fields, because its runtime is not that of the repository. I saw this in the code when I wrote the help, and no test had shown
  it. Now a program asks for what the other runtime has found.
- While I did this, `invalid memory address or nil pointer dereference`: the script of the repository was made ready only for a search. Now it is ready together with the names.
- Mistakes in text fields began with the file, and those of records with the rule. `marginalia config` looks for the rule, and found nothing. Both begin with the rule now.

### What I learned

- A kept result needs a stamp of everything that its input has. The tag of a milestone is a part of the document and comes from git. The test for it failed for 10 s before the tag was in the
  stamp.

### What was tricky to build

- Records are data of their author, with any names. The rest of `run.js` recognized a symbol by `line` and a ticket by `topics`. A record with a `line` was a symbol then. So records and
  sections are kept in a `WeakMap` with their address, and are asked for first.
- Three times run into each other: that of the whole answer, that of one document, and the work of Go in between. `within` begins a limit and gives the function that ends it. `without` stops
  the clock of the one outside.

### What warrants a second pair of eyes

- `run.js`, `alone`: whether anything else in a document can change without its file.
- `pkg/search/search.go`, `Find`: which kinds are left out when there is a condition (`without`).

### What should be done in the future

- `-status:done` and `date>2026-12`.
- The first answer after a change of a file takes 0.3 s more with fields and records, 0.7 s in all. It is spread over everything that goes from the script to Go. If it is ever too slow, the script
  could give only what has changed.

### Code review instructions

- Start with `pkg/script/fields_test.go` and `pkg/search/fields_test.go`. They are the guide as code.
- `go test ./...`, `make lint`, and in `web/`: `pnpm check`, `npx vitest run`, and the browser tests in `e2e/docmgr.test.ts`.

### Technical details

Measured with about 1,950 texts, 166 tickets, 1,577 steps and 1,935 tasks, the best of four answers:

| Typed | Time |
|---|---|
| deep idle | 23 ms |
| the | 48 ms |
| `subject:` | 12 ms |
| `subject:power status:active` | 4 ms |
| `task:open` | 3 ms |
| `type:design-doc idle` | 6 ms |

After a change of a file: Work 169 ms, labels 112, texts 95, steps 62, tasks 107, and the entries of the search 237.
