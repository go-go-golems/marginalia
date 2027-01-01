---
Title: Diary
Ticket: MARG-PACKS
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
Summary: 'How packs and the pack for docmgr were built, and what went wrong'
LastUpdated: 2027-01-01T16:18:40.264521364-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

To keep what was asked, what was done and why, and what did not work, for whoever continues with packs.

## Step 1: The guide, and two layers in the grammar

A set of scripts that many repositories use must not stand in the way of what one repository says itself. So the first thing to settle was how the two
meet. What a pack says is kept in a node of its own, below that of the repository, and one function joins them at the end.

A newcomer's review of the guide asked for what was missing: what a pack is as a value, what happens between two packs in each case, how `packs` is
written in YAML, and what happens while the server runs. All of these are in the guide now.

### Prompt Context

**User prompt (verbatim):** "then yes, I want ctrl-K, but let's brainstorm a bit on how to do the search / indexing framework and how our scripting + APIs
play into that. What do you think? also, I would like to package a set of scripts with marginalia itself so they can be easily reused, say, the docmgr
stuff. How would you potentially organize that?", and then "add 1 2 3. we can deal with 4 5 later on."

**Assistant interpretation:** 2 is this ticket: a pack for docmgr that comes with Marginalia, can be used in parts, replaced in parts, and copied.

**Inferred user intent:** Tickets should be pleasant to read in every repository, without copies of the same scripts.

### What I did

- `pack`, `below` and `whole` in `pkg/script/grammar.js`, and the kind `pack` with the word `part`.
- `pkg/script/packs_test.go` with packs of its own, before there was a built-in one.

### Why

- Words that are said once may stand in one file only, so that the order of files does not decide. With packs in the same node, replacing a part would
  have been this mistake.

### What worked

- The places of cards and labels needed nothing new: the first that fits is used, and the repository comes first in the list.

### What didn't work

- N/A

### What I learned

- "As a whole" is easier to explain than mixing. A repository that says `.tickets(…)` loses the folders of the pack, and `marginalia config` says so.

### What was tricky to build

- Two packs that say the same are a mistake only if the repository does not say it, and it may say it in a later file. So nothing is compared before all
  files have spoken.

### What warrants a second pair of eyes

- `whole` in `grammar.js`: each kind of word, and the order of packs.

### What should be done in the future

- N/A

### Code review instructions

- The table in the guide, and then `TestBelow` and `TestMistakesWithPacks`.

### Technical details

- `docmgr` and `docmgr()` are the same value. The call is there so that it can have options one day.

## Step 2: The pack for docmgr, also without a script

The rules were written anew with the public words, and tried with the repositories of this computer. 443 of them have tickets, written by many people and
programs over years. In a repository with tickets and no script, the pack counts by itself.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** What makes tickets readable, in parts that can be used alone.

**Inferred user intent:** See Step 1.

### What I did

- `pkg/script/packs/docmgr/` with six parts, and `pkg/script/packs.go`, which puts them into the program, loads and copies them.
- `packs` in `.marginalia.yaml`, `marginalia pack list`, `marginalia pack copy`, a row in `marginalia config`, types, help pages.
- Tests: `docmgr_test.go` for what each rule gives, and `web/e2e/docmgr.test.ts` for what a reader sees.

### Why

- On by itself: most repositories with tickets have no settings for Marginalia, and nobody would look for a pack there.

### What worked

- In 443 repositories no rule had a mistake. Loading takes 30 to 100 ms, and the names of up to 1,400 files at most 0.2 s, with four repositories at the same
  time. The run stopped at its limit of 110 s, so the rest of the working copies was not tried.

### What didn't work

- `repo://a.go` was shown as `/a.go`, because only its last two parts were taken. The test with odd paths found it.
- The number of words of a text counted the block with its metadata, too: 33 for a text with 9. This was so before, and the cards made it visible.
- A closed folder for a day said only "1 with open tasks". For a day with one ticket, the reader saw less than in the old list. It has the titles now.
- A browser test failed once in the whole suite, and never alone. It asked the server as soon as the page showed a new comment, and the page shows it before it
  is saved. The test waits now.
- Without a script file, a copied pack alone would have been an error, because a folder `.marginalia.d` needs a script. `pack copy` makes one.

### What I learned

- With seven months of tickets, folders by day alone are a list of 55. So months stand around them above 30 tickets.

### What was tricky to build

- What happens when a script appears or goes away while the server runs. The rules may change at once, and the settings may not. The guide has a table of the cases.

### What warrants a second pair of eyes

- `unscripted` and `renew` in `pkg/script/origin.go`.
- `CopyPack` in `pkg/script/packs.go`: it writes into a repository, and must never overwrite.

### What should be done in the future

- Cards of tickets could list their documents, and "Now" the last steps of diaries. Both need more than the texts of collections: fields and records, in the next ticket.

### Code review instructions

- `marginalia pack copy docmgr` in a repository with tickets, and then read the files.

### Technical details

- Inside of the runtime, files of packs have absolute paths, `/marginalia/docmgr/…`. In messages, the first `/` is left out.

## Step 3: A source file ends at the end of the window

While this was under way, a question came about the space below source files. It was there since the first version: 45 % of the height of the window. A
linked line near the end of a file could then stand at the top. A linked line lights up in any place, so the space was not worth it.

### Prompt Context

**User prompt (verbatim):** "When scrolling to the bottom of source code, I always get a lot of whitespace [Image #1], is that still there?"

**Assistant interpretation:** It should go.

**Inferred user intent:** To see the end of a file, and not an empty window.

### What I did

- 40 pixels in `web/src/style/style.css`, and a test in `web/e2e/reading.test.ts`.

### Why

- See above.

### What worked

- The test failed before, with 404 pixels below the last line.

### What didn't work

- N/A

### What I learned

- N/A

### What was tricky to build

- N/A

### What warrants a second pair of eyes

- N/A

### What should be done in the future

- N/A

### Code review instructions

- Open a long source file, and press End.

### Technical details

- N/A
