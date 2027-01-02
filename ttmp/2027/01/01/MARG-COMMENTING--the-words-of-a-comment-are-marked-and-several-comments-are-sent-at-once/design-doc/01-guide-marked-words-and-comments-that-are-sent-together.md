---
Title: 'Guide: marked words and comments that are sent together'
Ticket: MARG-COMMENTING
Status: active
Topics:
    - marginalia
    - reader
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/comments/store.go
      Note: SaveAll and format 5
    - Path: repo://pkg/server/write.go
      Note: POST /api/send and the checks that all requests share
    - Path: repo://web/src/comments/actions.ts
      Note: Later, Edit, Discard and Send all
    - Path: repo://web/src/comments/words.ts
      Note: The text of some lines, and the marks
    - Path: repo://web/src/state/drafts.ts
      Note: What Later does, and what windows take over
    - Path: repo://web/src/text/places.ts
      Note: Which of several places is meant
ExternalSources: []
Summary: How the page finds and marks the words that a comment is about, and how several comments are kept and then sent in one piece
LastUpdated: 2027-01-01T20:21:33.041212685-05:00
WhatFor: ""
WhenToUse: ""
---

# Guide: marked words, and comments that are sent together

## What a reader gets

Marginalia is a program that shows the texts and the source of a repository in a browser. A person who reads there can select some words, press the right button, and write a comment. The comment
then stands in the text, below the paragraph or the line that it is about. An LLM in a terminal waits for such comments with `marginalia comments wait`. It reads each one, answers it, and the
answer appears below the comment.

This guide is about two things that were missing.

**One could not see which words a comment is about.** The comment repeats them as a quotation: "On these words: the reader". If the paragraph is long, or says "the reader" three times, the person has to
search. Now the words are marked in the text itself. While the pointer is on a comment, its words are marked more strongly.

**The LLM answered too early.** A person who reads a page often has five remarks, and the last one can change what the first one means. But each comment was sent as soon as it was
written. The LLM was woken by the first, and answered it while the person was writing the second. Now there is a button "Later" beside the one that sends. It keeps a finished comment in the page. When all are written,
"Send all" sends them together, and the LLM gets all of them at once.

Both begin at the same place, the moment when somebody writes a comment. So the guide first follows one comment from the selection to the LLM.

## The way of one comment

A small text, `docs/a.md`, is the example for the whole guide. The numbers are those of its lines:

```
1  # A text
2
3  First the reader asks. Then the reader waits for `start()`, and the reader goes on.
4
5  A second paragraph with the reader.
```

The page shows line 3 as one **block**: an element `<div class="blk p" data-a="3">`, where `data-a` is the first line of the block in the file. In a source file, each line is an element `<div class="ln" data-n="3">`, with
the number of the line and, in a `<span class="tx">`, its text. A listing in a text has both: it is a block, and each line in it is a `<span class="cl" data-n="…">`.

Somebody selects the second "the reader" and presses the right button.

1. **The menu** (`web/src/comments/textMenu.ts`) finds the block around the selection, and its lines. It makes an object that says what the comment is about:

   ```ts
   { path: 'docs/a.md', at: '', line: 3, end: 3, quote: ['First the reader asks. Then …'], sel: 'the reader' }
   ```

   | Field | What it says |
   |---|---|
   | `path`, `at` | the file, and a *milestone*, which is a named old version of it. Empty is the present one |
   | `line`, `end` | the first and the last of its lines, from 1 |
   | `quote` | these lines as they are in the **file**, with their Markdown signs |
   | `sel` | the words as the reader has seen them on the **page**. Missing, if they commented on the whole paragraph |

2. **The draft.** This object and the text that the person types are a *draft* (`web/src/state/drafts.ts`). Drafts are in the Redux store of the page, each under a key. The key says where it is written,
   and there is one draft for each: `doc:docs/a.md:3` is the one on the block at line 3 of this text. Each change is also written into the storage of the browser. So a draft survives a reload, and it survives that the text around it is drawn anew. It is
   drawn by the component `Composer`.

3. **The server.** "Comment" sends the draft with `POST /api/threads`. The server compares `quote` with these lines in the file (`pkg/server/write.go`). If they differ, the file was changed while the person was writing, and the answer is an error.
   Otherwise it saves a **thread**, which is a comment with all its answers, in the SQLite file `comments.db` (`pkg/comments/store.go`).

4. **The LLM.** `comments wait` looks into this file once a second. As soon as one thread waits for an answer, it prints all that do, and ends. That wakes the LLM.

5. **Back on the page.** The server notices that the file has changed and tells all open pages. They ask for the threads of their text. Each thread comes with `at` and `to`: where its lines are *now*, since somebody
   may have written more above them. The comment is drawn below the block with the line `to`, by the component `ThreadView`.

`sel` is in the thread. But nobody has saved *which* "the reader" was selected, and step 4 begins with the first comment that arrives. These are the two gaps.

---

# Part 1: the words are marked

## Which of several places

To mark "the reader" in line 3, the page has to know that it is the second one. Three ways to save this were considered.

- **A number of letters from the beginning.** The second "the reader" begins after 28 letters of the block. But if anything before it changes, the number is wrong, and nobody notices: some other words are marked.
- **The words before and after.** This is how the program finds lines again. For a place inside of one paragraph it is more than is needed, and it needs a rule for "nearly the same".
- **Which one of how many.** "The 2nd of 3." This was chosen.

The thread gets a field `nth` with two numbers: `[2, 3]`. The second one is what makes the field reliable. When the page looks for the words, it finds all places with them, and counts. If there are
still three, the second is meant. If there are two or four now, the text is no longer the one that the person has seen, and nothing is marked:

```
[k, n] = nth, or [1, 1] if it is missing
places = all places of the words in the text of these lines
if there are n places   → the k-th
otherwise               → none
```

"None" is an answer, too. A wrong mark is worse than no mark, because nobody has a reason to doubt it. The quotation is still in the comment. The first draft of this guide had one more rule: if there is exactly one place, take it, whatever
`nth` says. That sounds safe and is not. If there were two places and somebody has deleted the one that was meant, the other one would be marked.

A comment from before has no `nth`. It counts as `[1, 1]`, so it is marked if nobody can be mistaken about the place. In the databases of two projects, 13 comments were on selected words, and 10 of them on words that occur once in their lines.

Counting also helps where the same lines look different. `docs/a.md` can be opened as a text and as source. In the source, each line is a place of its own for comments, and a word can occur once in its line, while
the paragraph, which consists of several lines, has it twice. A comment written in the source has `[1, 1]`. In the text there are two places. So nothing is marked there, and not the wrong one. (One case is left: the source has a place that the page does not show, such as an address in a link, and in the same paragraph the page
has one that is cut by a sign in the source. Then the numbers agree by chance.)

Small and capital letters are different: "The reader" is not a place of "the reader".

## What the text of some lines is

Selecting and finding have to count in the same text, or the numbers mean nothing. So there is one function that both use, in the new file `web/src/comments/words.ts`. It gets the element with the whole text, and the lines:

```ts
// the text that one sees of some lines, and where each letter of it stands
function textsOf(root: Element, line: number, end: number): Seen[]
```

It takes the elements of these lines, and from them all text nodes, in the order of the page. Mostly this is one text. There are two if a figure in HTML has a listing and its caption in one line of the file, and then the
words are searched in the first, and after that in the second. Which elements are taken depends on what is shown:

| Shown is | Elements |
|---|---|
| a source file | `.ln[data-n]` from `line` to `end`, and of each only its `.tx` |
| lines of a listing in a text: both `line` and `end` have a `.cl` | the `.cl[data-n]` from `line` to `end` |
| any other text | each `.blk` with its first line from `line` to `end`, and the one that `line` is in |
| a round of the studio, which has no lines | the element with the words of the round |

Two things are left out. What the page itself has put into the text is not part of it: the button `+` beside a paragraph (`.add`), the arrow that folds a section (`.fold`), a comment that stands in a listing (`.incode`, `.thread`), and a drawing
(`svg`). `web/src/people/spots.ts`, which finds the places of other people's selections, skips the same ones, so the list is there. And all white space between two words counts as one space. A paragraph can have a line break where the author pressed Enter, and when they break the lines anew, the words are the same.

Before, the text of a selection was taken with `range.toString()`. An attempt (`scripts/01-ranges-in-the-page.mjs`) showed what that gives for a selection over two paragraphs: `… goes on.` and then
`+A second paragraph`. The `+` is the button. It stood in the quotation, and the LLM read it. With `textsOf` it is gone, because `sel` is now taken from the same text.

The part that searches knows no elements. It works on strings, so it can be tested without a browser. It is in `web/src/text/places.ts`:

```ts
export type Nth = [which: number, of: number];          // from 1
export type Place = [from: number, to: number];         // as in text.slice(from, to)
export function places(text: string, words: string): Place[]
export function choose(all: Place[], nth: Nth | null): Place | null
```

Two places can overlap: "aa" is in "aaa" twice. That does not matter, as long as both sides count in the same way. Empty words have no place.

The server keeps at most 2000 letters of the words. ("Copy" in the same menu gets all of them, so `wordsIn` gives both.) So the page cuts them before it counts, and `nth` is about the words that are saved. When it draws such a mark, it goes on to the end of the last line, since the real end is not known.

## How a mark is drawn

The obvious way is to put an element around the words: `the <mark>reader</mark>`. Here it is the wrong one. The text is HTML from a string, and React, the library that draws the page, replaces it as a whole when it changes. Our elements would vanish
with it. The words can also begin in one element and end in another, for example in the middle of a link. Then one needs several elements, and the links and names in the text would be cut.

Browsers have something for this, the **CSS Custom Highlight API**. One gives the browser a `Range`, which is a beginning and an end in the text, and a name:

```ts
CSS.highlights.set('said', new Highlight(range));
```
```css
::highlight(said) { background: …; }
```

The browser paints the background behind these letters. The document is not changed. Marginalia uses this already to show what *other people* have selected (`web/src/people/flags.ts`). The attempt confirmed that one range goes through a link and a piece of code without a gap.

There are three highlights, each for all texts that are open. The words of a comment are in one of them at a time:

| Name | For | Colour |
|---|---|---|
| `said` | open comments, and those that are finished but not sent yet | the red of comments, light |
| `noted` | notes and bookmarks, which only their author sees | grey |
| `near` | the comment under the pointer, and the one that is being written | the same red, stronger |

A comment is *resolved* when somebody has pressed "Resolve" on it. It is folded then, and marked only while the pointer is on it. Otherwise an old text would be full of marks about things that are settled.

The comment that is being written matters most. When the field for the text appears, the browser takes the selection away. Until now, one wrote about words that one could no longer see.

## Who draws it, and when again

Each comment marks its own words. `ThreadView` (a thread) and `NewThread` (a draft) call one hook, a function that React runs for a component:

```ts
useWords(element, { line, end, sel, nth }, how)     // how: 'said', 'noted', 'near' or null
```

It goes from the comment's element up to the text around it (`.lines`, `.prose` or `.round`), finds the words, and gives them to the highlight `how`: one range for each text node. One range for all of them would be simpler, but if the words go through two paragraphs, the
comment that stands between the two would be marked as well. When the comment goes away, or `how` changes, it takes the ranges back. On a page that has the comment
but not the text, such as the list of all comments, there is no text around it, and nothing happens.

A range is tied to the elements of the page. What becomes of it when the page changes was tried, too:

| What happens | The range |
|---|---|
| a comment is written, sent, or folded | as before |
| another paragraph changes | as before |
| its own paragraph changes | **empty**: its text has been replaced |

The last case gives no message. So the hook also watches the text with a `MutationObserver`, which the browser calls after something was added, removed or changed. It then searches again. It is not enough to ask whether the range still has its text: if
another line of the comment has changed, there can be more or fewer places now, and then the mark has to go. Changes inside of comments do not count, since nobody searches there. In a file of 5000 lines with 50 comments, one search for all of them takes 20 ms.

## What is saved

`nth` is a new column of the table `threads`, as JSON, like `area`, the frame on a picture. So the file gets the format 5. A file with format 4 is brought to 5 when the program opens it, by one `ALTER TABLE … ADD COLUMN`, which touches no row, and by one new table, `sent`, which belongs to part 2.

This has a price, which is known from format 4: a program of before refuses the file and says so. Server and waiting commands have to be replaced together, as the guidebook says. An additional column would not hurt an old program, and one could
leave the number of the format as it is. But then a file would no longer say which columns it has, and each program would have to look.

The server checks that `nth` is two numbers with `1 ≤ k ≤ n`, and that there are words. It cannot check more, since it does not know how the page looks.

The LLM gets the number, too. `comments show` and `comments wait` print it if there is a choice:

```
--- on the words: the reader  (the 2nd of 3 such places)
```

---

# Part 2: several comments at once

## What "at once" has to mean

`comments wait` looks once a second. If five comments are saved one after another, it can look after the second, print two, and end. The LLM begins to answer with two fifths of what the person wanted to say. So it is not
enough that the page sends them quickly. They have to become visible *together*.

SQLite can do this. What is written in one **transaction** is seen by other programs either as a whole or not at all. `wait` reads all threads with one `SELECT`, so it sees the file before the transaction or after it. This needs one request with all comments, and one function of the store that writes them all.

Two other ways were considered.

- **Send each at once, but marked as "not finished"**, and release all at the end. Then other people would have to see that somebody writes, or not see it. The LLM must not. Each place that reads comments would need the rule. And what
  happens with those that are never released?
- **`wait` waits a little longer** after the first comment, for example a minute. Then every single question waits for a minute, too, and somebody who thinks for two minutes is still interrupted.

The drafts are in the browser already, so the simplest place for a finished comment is there.

## Put aside

A draft gets a field `later`:

| `later` | Meaning |
|---|---|
| missing | it is being written, as before |
| `true` | it is finished and put aside |
| `false` | it was put aside, and is being written again |

**"Later"** stands beside the button that sends. The field closes, and a small box takes its place: "Not sent yet", the text, and the buttons **Edit** and **Discard**. Ctrl+Enter still sends, and Ctrl+Shift+Enter means "Later".

The idea was first noted with a question: should there be a setting, so that Ctrl+Enter means "Later"? No. The same keys would then sometimes send and sometimes not, and who is mistaken either disturbs the LLM or waits for an answer to
a comment that was never sent. Two keys that always mean the same need no setting.

A new comment also gets a **new key**. These are the keys that there are:

| Key | The draft |
|---|---|
| `doc:` path `:` line | on a block of a text, or, with `code` before the line, on lines of a listing |
| `line:` address of the file | on lines of a source file. There is only one: who presses the number of another line takes the open field there, with what is typed |
| `picture:`, `about:` and an address | on a picture, on a round of the studio |
| `comments`, `notes` | on nothing, from the pages with these names |
| `reply:` thread, `edit:` thread `:` message | an answer, a change of one's own comment |

If a draft that is put aside kept its key, the next comment in the same file would take its place. So "Later" gives it a key of its own, `later:` and some letters, and keeps the old one in `home`. With `home`, each view finds the drafts that belong to it:

```ts
{ key: 'later:x7Kq2', home: 'doc:docs/a.md:3', later: true, when: 1798850000000,
  kind: 'comment', on: { path: 'docs/a.md', line: 3, … }, text: 'Which reader?', ask: true }
```

Answers, and changes to one's own comment, can be put aside as well. They keep their key, for example `reply:` and the thread, because there can only be one for each thread. Who presses "Reply" again goes on with it. A note to oneself has no "Later": nobody waits for it.

## Where one finds them again

They stand in their text, and their words are marked there. On a picture, they have a frame, and its number goes on after those of the comments that were sent. But the text may be closed. So there are two more places.

- **The bar** at the top of the page shows "3 not sent", and beside it the button **Send all**. It counts and sends the drafts with `later: true`, and no others: a text that is being written is not finished. With none, it shows nothing. On a narrow screen the bar has no room for it, so it stands in the lower left corner.
- "3 not sent" leads to the page **Comments**. It begins with the group "Not sent yet": each one with its place as a link, and with Edit and Discard. This is also where a general question is, which is about no text, and an answer to a comment that is gone by now.

Two windows of one browser share the storage, but each has its own store. If the first one sends all, the second one still shows "3 not sent", and would send them once more. So each window listens to the event `storage`, with which the browser
says that another window has changed something there. For drafts that are put aside, it takes over what the other one did. For those that are being written it does not: two windows could write on the same paragraph, and one would overwrite the other. And a window never saves what it has taken over, because the other one may have written more by then.

## One request

```
POST /api/send
{ "items": [
  { "path": "docs/a.md", "line": 3, "end": 3, "quote": ["First the reader …"], "sel": "the reader", "nth": [2, 3], "text": "Which reader?", "ask": true },
  { "thread": "2bfca5", "act": "message", "text": "Then it is clear.", "ask": true },
  { "thread": "81e0d4", "act": "edit", "id": 12, "text": "Why not here?", "ask": true }
] }
```

An item without `thread` is a new comment, and has the same fields as `POST /api/threads`: also `at`, `area` for a frame on a picture, or `url` for something in the studio. One with only `text` and `ask` is a general question. An item with `thread` has the fields of
`POST /api/threads/{thread}/{act}`, and `act` is `message` or `edit`. The single requests stay, and use the same functions of the server. One request takes at most 100 items. If there are more, the button says "Send 100", and the rest stays for the next time.

The server works in two steps. First it **checks** each item: may this person see the file, are the lines still there, is the thread still there. This only reads. The result of a check is a `comments.Write`, which says what is to be saved:

```go
// A Write is one thing to save: a new thread, a message on one, or another text for a message.
type Write struct {
	Thread  string // empty: a new one
	Kind    string // of a new one: Comment or Note
	At      Place  // what a new one is about
	Message int64  // another text for this message; 0: a message more
	Draft   Draft
	Once    string // a name that nothing else has; what has it is saved once
}

// SaveAll saves all of them or nothing. So who waits for comments gets all of them at once.
// It gives the thread of each. A Refused says which one cannot be saved.
func (s *Store) SaveAll(ctx context.Context, ws []Write) ([]string, error)
```

Then it **saves** all of them with `SaveAll`, in one transaction. `NewThread`, `Say` and `Edit`, which save one thing, are this function with one `Write`, so there is one way into the file.

An item can also have a field `once`, a name that nothing else has. The page gives a comment a new one each time that it is put aside. `SaveAll` writes the name into the table `sent`, in the same transaction, and skips an item whose name is there already. So if two windows press "Send all" at the
same moment, the second request finds that everything is saved, and gets the same answer as the first. The same holds if the connection breaks after the server has saved and before the page knows it: the person presses "Send all" once more, and nothing is saved twice. This is looked up before the
check, because the LLM may have changed the lines by then.

One thing can still go wrong in the second step. A message can only be changed until the LLM has answered it, and the LLM can do so between the two steps. This condition is part of the SQL statement. If it does not hold, `SaveAll` takes everything back.

## When one of them cannot be saved

If a file was changed in the meantime, a comment on it may no longer fit. There are two answers to that: save the others, or save none. **None** was chosen. The person wanted to say these things together, and the one that is missing may be the important one. They should decide.

The server checks all items, also after the first mistake, and answers with all that are wrong. `item` is the place in the list, from 0:

```
409  { "error": "Nothing was sent, because one of them cannot be saved.",
       "failed": [ { "item": 1, "why": "There is no such comment." } ] }
```

The page gives each of these drafts its reason, and sets `later` to `false`. They are open again, with the reason below the text. The others stay put aside. So the person sees what has to be done, and has the choice: repair the one and send all, or press "Send all" now, which
sends the others. The page never does the second by itself.

There is also the opposite case: the request goes well, but the person has pressed Edit on one of them while it was on its way, and has typed something. The page then removes only the drafts that are still as they were sent. The one
with more words stays, so nothing that was typed is lost. It was sent once already, and the person sees that in the text.

## Lines that have moved

A comment that is put aside is older than one that is sent at once, so its lines have moved more often. When the text is open, the page looks where they are now, before it sends (`locate` in `web/src/state/drafts.ts`). But "Send all" works without the text.
So the server looks as well:

```go
// Nearest says where the first of these lines is now: at the place with the same text that is
// nearest to the old one. 0: it is gone.
func Nearest(lines, quote []string, line int) int
```

It is the same rule as in the page, also in that the first of two places wins that are equally near. So somebody can insert ten lines above, and the comment is saved ten lines further down. Only if the lines themselves were changed, there is no place for it, and the comment comes back.

This holds for a single comment, too. Before, the server refused it if the lines had moved between the last look of the page and the request. The next attempt of the person always worked, because the page had looked again. Now the first one does.

---

# The work

All of it is built, in this order. The diary, `reference/01-diary.md`, says what went wrong.

## Files

| File | What changes |
|---|---|
| `web/src/text/places.ts` (new) | finds words in a string, chooses one place |
| `web/src/comments/words.ts` (new) | the text of some lines, the words of a selection, the hook `useWords` |
| `web/src/comments/textMenu.ts`, `web/src/studio/WorkPage.tsx` | `sel` and `nth` from there |
| `web/src/comments/ThreadView.tsx`, `Composer.tsx` | call the hook; "Later"; the box of a draft that is put aside |
| `web/src/state/drafts.ts`, `store.ts` | `later`, `home`, `when`, `problem`; the event `storage` |
| `web/src/comments/actions.ts` | `putAside`, `writeAgain`, `giveUp`, `sendAside` |
| `web/src/views/FileView.tsx`, `DocumentView.tsx`, `web/src/picture/Stage.tsx`, `web/src/studio/WorkPage.tsx`, `web/src/pages/ThreadsPage.tsx` | show what belongs to them |
| `web/src/shell/Bar.tsx` | "3 not sent" and "Send all" |
| `pkg/comments/store.go`, `locate.go` | format 5, `SaveAll`, `Nearest` |
| `pkg/server/write.go`, `server.go` | `POST /api/send`; an error that names several items |
| `cmd/marginalia/cmds/comments/read.go` | "the 2nd of 3 such places" |
| `pkg/doc/guidebook.md`, `README.md` | both, for readers and for the LLM |

## Order

1. The store: format 5 with `nth`, then `SaveAll` and `Nearest`, each with tests.
2. Words: find, mark, and take `sel` from the text. After this step part 1 is complete.
3. The server's `POST /api/send`.
4. "Later", the box, the bar, the list, the other windows.
5. Documentation.

## How it is tested

| What | Where |
|---|---|
| all places of some words; which one is chosen; none if the number has changed | `web/src/text/places.test.ts`, without a browser |
| the right one of two places is marked; over two paragraphs, a link and code; in source, in a listing, in HTML, in a paper and a round of the studio; while it is written; after a reload; nothing if the words are gone; stronger under the pointer | `web/e2e/words.test.ts`. A test can read `CSS.highlights`, so it compares text and place, and not pictures |
| files with format 3 and 4 get format 5 and keep what is in them | `pkg/comments/store_test.go` |
| a `Wait` that runs while three comments are saved gets three; if one is refused, there are none | the same |
| the server saves all or none, and names each item that is wrong; nobody gets around a rule of the single requests | `pkg/server/server_test.go` |
| what "Later" does to the keys; what one window takes over from another | `web/src/state/drafts.test.ts`, without a browser |
| "Later" in a text and in source, an answer, "Send all", what `comments wait` prints then; a file that was changed; two windows; typing while it is sent | `web/e2e/later.test.ts` |
| two frames on a picture and a comment on the whole work, sent together | `web/e2e/studio.test.ts` |

## What stays open

- If the connection breaks after the server has saved a single comment and before the page knows it, the draft stays, and would be saved a second time. What is sent with "Send all" is safe from this.
- A picture can be made anew while a comment on it is put aside. The comment is then about the new one. The page cannot notice this yet, because it does not know which picture the person has seen.
- Who uses two browsers has the drafts only in the one where they were written.
