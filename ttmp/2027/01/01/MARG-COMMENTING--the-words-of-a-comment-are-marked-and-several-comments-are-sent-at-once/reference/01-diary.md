---
Title: Diary
Ticket: MARG-COMMENTING
Status: active
Topics:
    - marginalia
    - reader
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: 'How the words of a comment came to be marked, how several are sent at once, and what went wrong'
LastUpdated: 2027-01-01T20:21:33.153009374-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

To keep what was asked, what was done and why, and what did not work, for whoever continues with comments in Marginalia.

## Step 1: The guide, its review, and the secret scan

Two entries of the list of ideas were wanted: one sees in the text which words a comment is about, and several comments are sent at once. Both begin where somebody writes a comment, so they became one ticket. Before the guide was written, an
attempt in a real page decided its shape: whether a mark that does not touch the HTML survives what the page does to its text.

The secret scan of the repository was repaired first, because it is small and stood alone. On a push to `main` it compared `main` with itself, and so looked at nothing.

### Prompt Context

**User prompt (verbatim):** "ok continue", in answer to this offer: "If you want to continue, I'd build UX 6 (highlight the exact words a comment is about) and UX 2 (send several comments at once) next, and fix the secret scan setup along the way."

**Assistant interpretation:** Entries 6 and 2 of the list in MARG-UX, in the usual way: ticket, guide for a newcomer, one review by another model, work in several commits, diary, documentation, pull request.

**Inferred user intent:** To comment on a longer text in peace, and to see afterwards what each comment was about.

**Commit (code):** 3579bd8, "The secret scan takes the commits of a push, and no longer main against itself"

### What I did

- Left out `base` and `head` in `.github/workflows/secret-scanning.yml`. The action then takes the range of the push or of the pull request by itself.
- Wrote `scripts/01-ranges-in-the-page.mjs`. It puts a range on some words and then writes, sends and folds a comment, and changes paragraphs.
- Counted in the databases of two projects, read only: 13 comments on selected words. 10 have words that occur once in their lines, 1 several times, and 2 have words that are not in the source lines at all.
- Wrote the guide, and had it read by `lunaroute/deepseek-4.1-flash` with nothing but the guide. Its answer is `sources/01-guide-review.txt`.

### Why

- If a range did not survive the drawing of a comment below it, each comment would have needed a search after each change, or elements in the text.

### What worked

- The range survives everything except a change of its own paragraph. One range goes through a link and a piece of code without a gap.
- The scan, run by hand over the commits of the last push, found 0 secrets. A made-up key in a small repository was found.

### What didn't work

- The scanner could not read the repository when it was mounted at `/tmp` in its container. At `/repo` it could.
- The review found a mistake in the rule for choosing a place. My draft said: if there is exactly one place, take it, whatever was saved. If there were two and somebody deletes the one that was meant, that rule marks the other one.

### What I learned

- After a change of its paragraph, a range is empty, and nobody is told. So the page has to watch.
- The words of two comments were not in their source lines, because the page shows them without Markdown signs. So the count has to be made in the text that one sees.

### What was tricky to build

- To say "which one" so that a wrong answer is noticed. An offset is wrong in silence after the first change before it. "The 2nd of 3" says itself when it no longer fits.

### What warrants a second pair of eyes

- The change of the workflow shows its effect only with the next push to `main`.

### What should be done in the future

- Look at the log of the scan after the next merge: it has to name a range with more than 0 commits.

### Code review instructions

- Begin with the section "Which of several places" in the guide.

### Technical details

- `nth = [k, n]`, both from 1. Missing counts as `[1, 1]`. Marked is the k-th place if there are n now, and otherwise none.

## Step 2: All or none in the store and in the server

`comments wait` looks once a second. If three comments are saved one after another, it can see two. So the store got one function that saves several things in one transaction, and the three functions that save one thing now use it. The server got one request that
checks all items first and then saves them.

The file has a new column, and so a new format. A file of before is changed when it is opened.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** What is sent together has to arrive together, also for a command that runs at the same moment.

**Inferred user intent:** The LLM should not answer half of a thought.

**Commit (code):** 9a534c3, "Several comments are saved at once or not at all, and a comment can say which place its words mean"; 51f185f, "One request saves several comments, and the LLM reads which place is meant"

### What I did

- `pkg/comments/store.go`: format 5 with the column `nth`, `Write`, `SaveAll`, `Refused`. `NewThread`, `Say` and `Edit` are `SaveAll` with one thing.
- `pkg/comments/locate.go`: `Nearest`, which finds lines that have moved.
- `pkg/server/write.go`: `POST /api/send`. The checks of the single requests became functions that only read, so both ways have the same rules.
- `cmd/marginalia/cmds/comments/read.go`: `(the 2nd of 3 such places)`, if there is a choice.

### Why

- One way into the file means that a rule cannot be forgotten in the other one.
- None is saved if one is wrong, because the missing one may be the one that matters.

### What worked

- A file with format 3 and one with format 4 are brought to 5, with everything that was in them.

### What didn't work

- The first test for "all at once" passed also when they were saved one by one, because `Wait` looks only once a second. I replaced it by a reader without a pause. With saving one by one, it then failed: it saw 1 of 41.

### What I learned

- A test for something that happens at the same moment has to be seen failing first.

### What was tricky to build

- A message can only be changed until the LLM has answered it, and that can happen between the check and the saving. The condition is in the SQL statement. If it does not hold, everything is taken back.

### What warrants a second pair of eyes

- `checkThread` and `checkOn` in `pkg/server/write.go`: nobody may get around a rule of the single requests through `/api/send`.
- The change of the format. A program of before refuses the file, so all have to be replaced together.

### What should be done in the future

- If the connection breaks after the saving, the page does not know it, and the person sends twice. This is so for single comments, too. (Step 6 repairs it for "Send all".)

### Code review instructions

- `SaveAll` in `pkg/comments/store.go`, then `postAll` in `pkg/server/write.go`.
- `go test -race ./pkg/comments ./pkg/server`

### Technical details

- At most 100 items. An error names all that are wrong, each with its place in the list from 0.

## Step 3: The words are marked

The page now counts the places when somebody selects words, and looks for them again when it shows the comment. Both use one function that says what the text of some lines is. The browser paints the marks, and the HTML stays as it is.

Somebody who writes a comment sees its words marked, too. Before, the selection went away as soon as the field appeared.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** In texts, source, listings, HTML, papers and rounds of the studio.

**Inferred user intent:** (see Step 1)

**Commit (code):** 0441636, "The words of a comment are marked in the text, and more strongly under the pointer"

### What I did

- `web/src/text/places.ts`: finds words in a string, without a browser. `web/src/comments/words.ts`: the text of some lines, and the hook `useWords`.
- `ThreadView` and `NewThread` call the hook. It looks for the text around them, so a comment in a list marks nothing.
- `web/e2e/words.test.ts` reads `CSS.highlights` and compares the words and what stands before them.

### Why

- Selecting and finding have to count in the same text. Otherwise "the 2nd of 3" means two things.

### What worked

- Five tests in the browser: the second of three places, after a reload, after other lines were added above, after a new line break, and no mark after one of the places was deleted.
- If the watching of the text is taken out, one of them fails.

### What didn't work

- An old mistake came up: a selection over two paragraphs had the `+` of the button in its words, and the LLM read it. It is gone, since the words come from the same function now.
- Three of the new tests failed at first, only because of what they expected: another text was still open beside, with marks of its own.

### What I learned

- A figure in HTML can have a listing and its caption in one line of the file. So some lines can have two texts.

### What was tricky to build

- The place where a node begins in the whole text, with white space that counts as one. The function works on the original letters, and only the comparison ignores how much space there is.

### What warrants a second pair of eyes

- `textsOf` in `web/src/comments/words.ts`, which decides what belongs to some lines.

### What should be done in the future

- N/A

### Code review instructions

- `web/src/text/places.test.ts` shows the rules in short examples.
- In `web/`: `npx vitest run --config vitest.e2e.config.ts words`

### Technical details

- Three highlights: `said` for open comments and finished ones, `noted` for notes, `near` for the one under the pointer or being written.

## Step 4: Later, and Send all

"Later" finishes a comment without sending it. It stays in its text as a box with a dashed border, and the bar at the top counts those and sends them. If one cannot be saved, none is, and that one opens again with the reason.

Two things were found by looking and not by a test: two frames on a picture did not say to which box they belong, and words that were typed while the others were on their way were thrown away. Both are repaired and have a test now.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Finished comments are kept in the browser, where drafts are already.

**Inferred user intent:** (see Step 1)

**Commit (code):** c792a6c, "Comments can be finished one by one and sent together, so that the LLM does not answer half of them"

### What I did

- `web/src/state/drafts.ts`: `later`, `home`, `when`, `problem`, and `follows`, which says what a window takes over from another one.
- `web/src/comments/actions.ts`: `putAside`, `writeAgain`, `giveUp` with Undo, `sendAside`.
- The box in texts, source, pictures, rounds, in threads and in the list "Not sent yet" of the page Comments. "3 not sent" and "Send all" in `web/src/shell/Bar.tsx`.

### Why

- A new comment gets a key of its own when it is put aside. In a source file there is one key for the whole file, so the next comment would have taken its place.

### What worked

- A `marginalia comments wait` that runs during the test prints all three comments, once.
- If one window no longer listens to the other, the test with two windows fails.

### What didn't work

- `web/e2e/later.test.ts`, "what one writes while the others are being sent is kept", failed before the repair: `TimeoutError: locator.inputValue: Timeout 8000ms exceeded`. The draft had been removed together with the new words.
- On a screen of 390 pixels, "1 not sent" and "Send" took the whole place of the pages in the bar, and pushed the people over the edge (they began at pixel 420). A picture showed it, and no test. There they stand in the lower left corner now.
- One test of the studio, "the page follows the artist, but not away from what one writes", failed once when everything ran at the same time. It passed 11 times after that, 8 of them in parallel. With the program of `main`, another test of the same file failed in 2 of
  8 parallel runs. So the tests of the studio depend on how busy the computer is, and did so before. (That was only half of the truth: step 7.)

### What I learned

- The storage of the browser is shared, but each window has its own state. Without the event `storage`, two windows send the same comment twice.

### What was tricky to build

- What to take over from another window. A draft that was put aside belongs to the person, and both windows show the same. Two texts that are being written at the same paragraph are two texts. `follows` decides by the key and by whether the own draft is still
  what the other window had seen.

### What warrants a second pair of eyes

- `follows` in `web/src/state/drafts.ts`, and `sendAside` in `web/src/comments/actions.ts`: whether a text can be lost.

### What should be done in the future

- Find out what in the tests of the studio depends on time. (Done in step 7.)

### Code review instructions

- `web/src/state/drafts.test.ts`, then `web/e2e/later.test.ts`.

### Technical details

- Ctrl+Enter sends, Ctrl+Shift+Enter means "Later". A note has no "Later", since nobody waits for it.

## Step 5: Documentation and all checks

The guidebook tells the LLM that several comments can arrive together, and that it should read all of them before it answers the first. The README tells readers about the marks and about "Later", with a picture of both.

### Prompt Context

**User prompt (verbatim):** (see Step 1), and from the work before it: "make sure all the documentation is updated for all the work we did (in previous tickts) too. glazed doc, etc.."

**Assistant interpretation:** Help pages, README and command help are part of this work.

**Inferred user intent:** What the program can do is found in its help.

### Evidence and commits

- `make lint`: 0 issues. `go test ./...`: all pass. In `web/`: `pnpm check` passes, 132 tests without a browser, 103 with one. After that one more test was written.
- The picture is made by `web/pictures.mjs` from a clone of this repository.

### Noteworthy decisions or failures

- The entries 2 and 6 in the list of ideas of MARG-UX are marked as done.

### Remaining requirements and next action

- The pull request and its review. After it is merged, the servers and the waiting commands have to be replaced together.

## Step 6: What the review of the pull request found

Codex named three mistakes, and all three were real. Each has a test now that failed before the repair. The security scan of GitHub did not like that two constant pieces of SQL were put together in a call, so they are two calls now.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** A pull request is ready when its comments are read and handled.

**Inferred user intent:** (see Step 1)

### What I did

- **Two windows that send at the same moment saved everything twice.** The event `storage` only helps after the first request is done. Each finished comment now has a name, `once`, and the store remembers the names in the table `sent`.
- **A mark stayed although the number of places had changed.** The hook asked only whether its range still had text. Now it searches again after each change of the text.
- **Words over two paragraphs also marked the comment between them.** A range goes from its first to its last letter, with everything that is there. Now there is one range for each text node.

### Why

- The memory is in the database and not in the server, because then it is part of the same transaction, and still there after a restart.

### What worked

- The memory also settles something that the guide had left open: a connection that breaks after the saving.

### What didn't work

- In `go test ./pkg/comments`, without the look into `sent`, the second of two requests fails with `UNIQUE constraint failed: sent.once`. So the test notices it.

### What I learned

- `isWhole(range)` answered a question that was too small: whether the mark is still on a text, and not whether it is still the right one.

### What was tricky to build

- An item that is sent a second time can look wrong by then: the LLM has answered it, or has changed the line. So the names are looked up before the check.

### What warrants a second pair of eyes

- `before` and `SaveAll` in `pkg/comments/store.go`.

### What should be done in the future

- N/A

### Code review instructions

- `TestOnce` in `pkg/comments/store_test.go`; "two windows that send at the same moment save it once" in `web/e2e/later.test.ts`.

### Technical details

- No file with format 5 was in use yet, so the table came into the same step from 4 to 5.

## Step 7: Two tests that failed only when the computer was busy

Tests of the studio had failed now and then, also with the program of `main`, and then on GitHub, too. I had called that "depends on how busy the computer is". The cause is a mistake in the program: a page could miss a new round of an artist, until the next change.

The same load then showed a second mistake, which was new in this branch. A window wrote back what it had heard from another one, and could so undo what was typed there.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** A test that fails sometimes has a reason, and the pull request is not ready before it is known.

**Inferred user intent:** (see Step 1)

### What I did

- `pkg/studio/studio.go`: the stamp of the studio also has the first 48 bytes of `studio.db-shm`.
- `web/src/state/store.ts`: what comes from the storage is not saved into it again.
- `web/vitest.e2e.config.ts`: `expect.poll` waits up to 8 seconds, as the other waits do. Before, it was the usual one second.

### Why

- SQLite writes a change into `studio.db-wal`, waits for the disk, and only then lets others see it. The stamp was the size and the time of the file. Who asked in between got the old state, and the server kept it under the new stamp. Nothing changed after that, so nobody asked again.

### What worked

- `TestWhatTheDeskHasSavedIsSeen`: one writes, three read without a pause. It failed 5 times out of 5 before the repair, each time within 60 changes, and passes now.
- `web/src/state/store.test.ts` counts what is written into the storage. Without the repair it is 3 entries too many.
- The tests for words and "Later", ten times at once: 5 of 10 runs failed before, and none of 10 after.

### What didn't work

- My first idea was a race between the page and the stream of news. 72 attempts in 8 copies at once lost nothing. Ten copies of the real tests with a record of all messages lost nothing either. Only the processor was busy then, and not the disk, and the disk is what matters here.

### What I learned

- "It only fails under load" describes when something fails, and not why.

### What was tricky to build

- To find a sign for "others can see it now". The counter `PRAGMA data_version` would need a connection that stays open, and then SQLite does not clean up the WAL when the desk ends. The head of the `-shm` file is documented, only a writer changes it, and one can read it without SQLite.

### What warrants a second pair of eyes

- `visible` in `pkg/studio/studio.go`: whether reading can ever change these 48 bytes, since then the pages would ask without end. `TestReadingLeavesNoTrace` checks the usual cases.

### What should be done in the future

- N/A

### Code review instructions

- `go test -race -run TestWhatTheDesk ./pkg/studio`

### Technical details

- https://sqlite.org/walformat.html, section 2.1: bytes 0 to 47 are the information about the WAL, 48 to 95 a second copy, and from 96 on there are checkpoints and locks, which readers also write.
- `comments.db` has no WAL. There the file changes while it is locked, so nobody can read the old state at that moment.

## Step 8: The second review

Codex read the branch once more and found two more mistakes, again real ones. One was made by me while the words came to have one source: "Copy" in the menu got only the first 2000 letters. The other was a dead end: with more than 100 finished comments, each attempt to send them was refused.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** (see Step 6)

**Inferred user intent:** (see Step 1)

### Evidence and commits

- `wordsIn` gives all words and what is saved of them. Test: "very many words are copied as a whole, and marked to their end" in `web/e2e/words.test.ts`.
- The page sends at most 100 at once, and the button says so. The server takes as many bytes as 100 single requests, so what can be sent one by one can also be sent together. Tests: "more than one request can take are sent one after the other" in `web/e2e/later.test.ts`, and `TestSendAll`.
- All of these tests failed before the repair.

### Noteworthy decisions or failures

- The copy test first failed for another reason: the paragraph was taller than the window, and the click went beside it. A test that fails before the repair has to fail at the right line.

### Remaining requirements and next action

- To merge the pull request, and then to replace the servers and the waiting commands together.
