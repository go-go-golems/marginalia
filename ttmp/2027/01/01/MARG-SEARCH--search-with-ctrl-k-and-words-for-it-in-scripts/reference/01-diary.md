---
Title: Diary
Ticket: MARG-SEARCH
Status: active
Topics:
    - marginalia
    - reader
    - javascript
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: 'How the window of Ctrl-K, its server and its word in scripts were built, and what went wrong'
LastUpdated: 2027-01-01T15:33:57.927380357-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

To keep what was asked, what was done and why, and what did not work, for whoever continues with the search.

## Step 1: A guide, and a server that finds things

The first step was a guide, because three parts had to fit together: a window in the page, a search in the server, and a word for scripts. The
guide fixes the numbers by which entries are ordered, so that an author of a script can guess what a rank does. A newcomer's review found places
where the draft used words before it explained them; they were rewritten.

Then came the server, without a window, so that the order could be judged with a large repository before anything was drawn.

### Prompt Context

**User prompt (verbatim):** "do we have a ctrl-K or so search mode and scripting support for that?" and later "yes", to the question "And should I
build the Ctrl-K search with scripting support in Marginalia next?"

**Assistant interpretation:** One window for everything that the repository has, and a way for its script to add to it and to order it.

**Inferred user intent:** To get to a ticket, text or name without knowing where it is.

**Commit (code):** 0bdfa81 — "GET /api/search finds pages, tickets, texts, names, files, commits and places in texts"

### What I did

- `pkg/search/worth.go` (value of an entry), `passage.go` (best place in a text), `search.go` (all kinds), and `GET /api/search`.
- The outline of a text keeps it a second time in small letters, so that no file is read for a question.

### Why

- No index: looking through 24 MB of Markdown takes about 30 ms for a question, with nothing to renew and nothing on the disk.

### What worked

- The same numbers give a sensible order for words such as "power", "state" and "deep idle" in a repository with 15,000 files.

### What didn't work

- With the first numbers, variables named `power` came before all tickets. Names, files and commits now have lower ranks.
- All files of a ticket were found by the long name of its folder. The search sees only the ticket's ID.
- A label "index" from the script hid the real title of a text. The title now comes first, and a label counts like a path.
- Titles in YAML with `''` were shown as they are written. `unquote` in `pkg/project/front.go` reads them.
- A comment `# …` in a listing counted as a heading. Only `##` and deeper does.

### What I learned

- The order has to be judged with real words in a real repository. Each of these mistakes passed the tests with small samples.

### What was tricky to build

- A line that begins a paragraph and a word that is far away have to be worth different things, but the numbers should stay few. `passage` has four.

### What warrants a second pair of eyes

- `now` in `search.go`: what is kept, and the key by which it is renewed.

### What should be done in the future

- N/A

### Code review instructions

- Begin with `pkg/search/worth.go`, then `Find`. `go test ./pkg/search ./pkg/server`.

### Technical details

- Memory for the second form of the texts is as large as the texts.

## Step 2: The window

The window is one list with the best first, and a filter for the kinds above it. What is typed and pressed quickly has to work: Enter right after
the last letter waits for the answer to that letter.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** The part that a reader sees.

**Inferred user intent:** See Step 1.

**Commit (code):** c8dbe49 — "Ctrl-K opens a window that finds everything, and a script can add to it"

### What I did

- `web/src/shell/Search.tsx`, a button in the bar, the list of what was used last (`prefs.last`), and cards beside the window.
- The + of a tile opens the same window. `addMenu.ts` and the field in `Menu.tsx` went, so that there is one search and not two.

### Why

- A list in groups can have the best hit far below. Enter should open what is most likely meant.

### What worked

- The field keeps the focus, and `aria-activedescendant` says which line is marked. All keys work from there.

### What didn't work

- "Paragraph 27" led to paragraph 26 in an HTML text: three lines together have both words, and the first of three good places was taken. Of two places
  that are as good, the one with more of the words in its own line wins now, and in HTML each line is a paragraph of its own.
- On a phone, the button "Search" lay over the name of the repository. The name is hidden there.
- Four of my own browser tests pressed the key before the page was loaded.

### What I learned

- `getByRole("button", { name })` takes the text of a button before its `title`.

### What was tricky to build

- Enter before the answer. It is kept as a wish (`waits`), and an effect fulfils it when the answer for exactly these words is there.

### What warrants a second pair of eyes

- `choose` in `Search.tsx`: where something opens, with and without a tile and a second address.

### What should be done in the future

- N/A

### Code review instructions

- `web/e2e/search.test.ts` reads like a description of the window.

### Technical details

- Keys: Ctrl-K or ⌘K, arrows, Enter, Ctrl-Enter, Tab, Shift-Tab, Esc.

## Step 3: The word for scripts

`.search("kind", f => …)` adds entries, answers what is typed, and orders and leaves out what Marginalia finds. Rules for pages, tickets and texts run
once after a change. Those for files, names and commits run for the best 200 at each question.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** The scripting support that was asked for.

**Inferred user intent:** A repository should be able to say what matters in it.

**Commit (code):** c8dbe49 — "Ctrl-K opens a window that finds everything, and a script can add to it"

### What I did

- `search` in `grammar.js`, its answers `weigh`, `lines` and `typed` in `run.js`, `pkg/script/search.go`, `pkg/search/own.go`, types, `marginalia config`,
  and `open().search(…)` in `marginalia/live`.

### Why

- A mistake in a rule must not take away the search. The kind is found as without the rule, and the window shows the message.

### What worked

- Each example of the guide is a test in `pkg/search/own_test.go`.

### What didn't work

- After this change the server answered `"problems": null` in place of an empty list, and the window failed with "Cannot read properties of null (reading
  'map')". The tests in Go had used `require.Empty`, which takes both. There is a test for the JSON now.
- A chained word in the first line of a script had the line of a later one in messages. `require` writes the head of a function in front of the first line,
  and the table of places does not know it. At first I wrote the test around it. In Step 4 `translated` in `origin.go` puts an empty line there.

### What I learned

- A rule that takes too long would be asked again at each letter. Its failure is kept for half a minute.

### What was tricky to build

- `round` in `pkg/script/script.go`: the search keeps what the rules said, and has to notice when the script computes again although no file changed.

### What warrants a second pair of eyes

- `find` in `pkg/script/search.go`: limits, and what happens after one was reached.

### What should be done in the future

- N/A

### Code review instructions

- `go test ./pkg/search ./pkg/script ./pkg/live`.

### Technical details

- Limits: 2 s for what is computed once, 0.5 s for a question.

## Step 4: One word less, and the help

Before this was finished, the question came up what an index would be for, and what else scripts could do with it. Measured with 22 MB of Markdown, an
index of SQLite answers in 8 to 33 ms and one of Bleve in 0.3 to 2 ms, where the search of today takes about 30 ms. For this window that changes nothing that
a person notices. For fields, for parts of documents and for many repositories it does, and that is for other tickets.

### Prompt Context

**User prompt (verbatim):** "then yes, I want ctrl-K, but let's brainstorm a bit on how to do the search / indexing framework and how our scripting + APIs
play into that. What do you think? also, I would like to package a set of scripts with marginalia itself so they can be easily reused, say, the docmgr
stuff. How would you potentially organize that?", then "look at ~/code/wesen/go-go-golems/goja-bleve, maybe there is something there?", and then
"add 1 2 3. we can deal with 4 5 later on."

**Assistant interpretation:** 1 is to finish this window without `words(…)`, 2 a pack of scripts for docmgr, 3 fields and records with Bleve. 4, a search in
all repositories, and 5, a search by meaning, come later.

**Inferred user intent:** To have the window soon, and a good base for what follows.

### What I did

- Removed `words(t => …)`. What a ticket is about is also needed for folders, pages and cards, and a field will say it once for all of them. A line of
  one's own keeps `words`.
- Corrected the places in messages (see Step 3).
- Wrote the part "What Ctrl-K finds" in `marginalia help javascript`, and the one in the README.

### Why

- A word that is published has to stay. It is cheaper to leave it out than to take it away.

### What worked

- All tests: Go, 118 of the page, 84 in the browser, and lint.

### What didn't work

- With an empty first line, an endless loop at the very beginning of a script was reported in line 1 and not in its own. The empty line now has the place of the
  first statement in the table.

### What I learned

- An address in a script that does not exist with the present settings opens a tab of the browser. My own test had one.

### What was tricky to build

- The table of places counts from one place to the next. An entry that is put in must not change the sum, so it repeats the first and adds `AAAA`, four zeros.

### What warrants a second pair of eyes

- `translated` in `pkg/script/origin.go`.

### What should be done in the future

- Fields and records, in a ticket of their own.

### Code review instructions

- `marginalia help javascript`, the part about Ctrl-K, and then `web/e2e/searchRules.test.ts`.

### Technical details

- N/A
