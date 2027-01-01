---
Title: 'Search with Ctrl-K: guide to design and implementation'
Ticket: MARG-SEARCH
Status: active
Topics:
    - marginalia
    - reader
    - javascript
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/script/search.go
      Note: The answers of the script, and their limits
    - Path: repo://pkg/search/own.go
      Note: Asks the rules of the script
    - Path: repo://pkg/search/own_test.go
      Note: Each example of the guide as a test
    - Path: repo://pkg/search/search.go
      Note: Collects what can be found, sorts and cuts it
    - Path: repo://web/src/shell/Search.tsx
      Note: The window
ExternalSources: []
Summary: One window that finds pages, tickets, texts, names, files, commits and words inside of texts, and the word search() with which a script adds to it
LastUpdated: 2027-01-01T15:33:57.817019764-05:00
WhatFor: ""
WhenToUse: ""
---

# Search with Ctrl-K: guide to design and implementation

## What will work at the end

Marginalia shows the texts and the source of a repository in the browser. Today a reader finds things there in
two ways. The list at the left has a field, reached with the key `/`, that finds files by their path and names
in the source, such as functions. And the + of a tile opens a small menu that does the same. Both do not know
the title of a ticket, nor a commit, nor a sentence in a text.

After this ticket, Ctrl-K (on a Mac ⌘K) opens a window over the page:

```text
┌──────────────────────────────────────────────────────────────────────────┐
│ deep idle                                                                │
│ All 31   Tickets 2   Texts 5   Names 1   Files 3   In the texts 20       │
├──────────────────────────────────────────────────────────────────────────┤
│ Runtime device power and deep idle on the laptop     POWER-7    Ticket   │
│ Deep idle: what keeps the package awake              2026-12-30   Text   │
│ enter_deep_idle                        kernel/idle.c:212  function       │
│ Measuring at night                                         In the text   │
│   … the display keeps the package out of deep idle until it is off …     │
├──────────────────────────────────────────────────────────────────────────┤
│ ↵ open    Ctrl ↵ beside    Tab only one kind    Esc close                │
└──────────────────────────────────────────────────────────────────────────┘
```

One list has everything, the best first. The line above it says how much there is of each **kind**, and Tab goes
from kind to kind. Before anything is typed, the window shows what was opened last, so Ctrl-K and Enter lead
back to the text before.

A repository can add to it with its script. A **script** is `.marginalia.js`, or a folder `.marginalia.d` with
several files. It describes the site of the repository with a chain of words such as `.page(…)` and
`.card(…)`. The new word is `.search(…)`.

## What a script can say

Scripts run on the server, in an interpreter without files, network and programs, and with a limit of time. That
is so already, and `marginalia help javascript` explains it. Four things from there appear below:

- `s` is the site, and `f` what one `.search(…)` describes. Each word gives the same object again, so words can
  be chained.
- An **entry** is something that the repository has: a ticket `{ id, title, status, date, topics, open, … }`, where
  `open` is the number of its open tasks, or a text `{ path, title, date, collection, … }`.
- A **query**, such as `tickets()` or `texts("Journal")`, describes a list of entries. `c.get(query)` gives the list.
- A **line** says how something is shown: `{ to, title, side, about }`. `to` is an address or an entry. What a
  function leaves out is taken from the entry. In a search, a line can also have `copy`, `beside` and `words`.

From simple to complex. Each example is a complete file of `.marginalia.d`.

**An entry of your own.** It is found by its title, in a kind "Shortcuts".

```js
export default s => s.search("Shortcuts", f => f
  .entry("How to build the kernel", "/doc/docs/build.md"));
```

**An entry that does something else.** `copy` puts a text on the clipboard, `beside` opens a second view next to
the first. `words` are more words by which the line is found.

```js
export default s => s.search("Shortcuts", f => f
  .entry("Run all tests", { copy: "make test", words: "check verify" })
  .entry("Read the scheduler", {
    to: "/doc/docs/scheduler.md",
    beside: "/src/kernel/sched.c",
  })
  .start());               // also shown before anything is typed
```

**What comes first, and what is left out.** `ticket` is one of the kinds that Marginalia has: `page`, `ticket`, `text`, `symbol`,
`file`, `commit` and `passage`, a place inside of a text. A rank is a number by which the value of an entry is multiplied. 1 is usual.

```js
export default s => s
  .search("ticket", f => f.rank(t => (t.open ? 1.5 : 1)))
  .search("file", f => f.where(x => !x.path.startsWith("vendor/")));
```

**Entries from a query.** The function says what stands in the line, as in a list on a page.

```js
import { tickets } from "marginalia";

export default s => s.search("Open tasks", f => f
  .entries(tickets().where(t => t.open).newest(), t => ({
    title: `${t.open} tasks: ${t.title}`,
    side: t.id,
  })));
```

**An answer to what is typed.** The function gets the typed text, and runs for each letter. Its lines come first.

```js
import { texts } from "marginalia";

export default s => s.search("Journal", f => f
  .answer((typed, c) => /^\d+$/.test(typed) &&
    c.get(texts("Journal")).find(x => x.path.includes(`-${typed}-`))));
```

With this, `315` and Enter opens the entry number 315.

**To see what a search finds**, and to test it, a program can ask. `marginalia run find.js`:

```js
import { open } from "marginalia/live";

for (const x of open().search("deep idle", { kind: "ticket" }))
  console.log(x.title, x.to);
```

### All words of `search`

| Word | Argument | For |
|---|---|---|
| `entry` | a title, and an address or a line | own kinds |
| `entries` | a query, and a function that makes the line | own kinds |
| `answer` | a function: typed text, context → a line, several, or nothing | own kinds |
| `start` | – | own kinds |
| `where` | a function: entry → yes or no | all |
| `rank` | a function: entry → a number | all |

For one kind there is one `.search(…)`. A second one is a mistake when the script is loaded, and the message names
both places. So nobody has to know in which order two rules for tickets would count. Several files can each have a
kind of their own.

A line has either `to` or `copy`. With `copy` there is no address: Enter and a press copy the text, and the
line has no card and no menu. Of a line with `to` and `beside`, `to` opens where it would without `beside`, and the
other one to its right.

Inside, everything becomes the same record, whether it comes from Marginalia or from a script. That is why `rank`
works for an own kind as for tickets. In a kind made of `.entry(…)`, the functions get the line.

## What is found, and in which order

A typed text is split at its blanks. An entry is found if it has **all** of the words, in any order. Words in
double quotes belong together. Capital letters do not matter.

An entry has a few fields, and each has a weight: names (the title, the ID of a ticket, the name of a file) count 1,
the other fields (path, topics, the label in the list at the left, `words`) 0.6, and the summary of a ticket 0.3.
What a word is worth in a field:

| The word is | Worth |
|---|---|
| the whole field | 1 |
| its beginning | 0.8 |
| the beginning of a word in it | 0.6 |
| somewhere inside | 0.3 |

Each typed word counts where it is worth most, and the entry gets the mean of its words. This is multiplied by the
usual rank of its kind: 1 for pages and tickets, 0.9 for texts, 0.55 for names and files, and 0.5 for commits. "power"
is the name of many variables, and who types it seldom means one of these. Somebody who types `draw_window` finds the
function first all the same, because no title has this word. A rank from a script is multiplied, too. Of two
with the same value, the shorter title comes first, then the one with the later date, if they have one. The numbers
are few on purpose: an author who writes `rank` has to be able to guess what 1.5 does. Without a rank, a ticket
that begins with the typed word (0.8) comes before one that has it later in its title (0.6). If the second one has
the rank 1.5, it is worth 0.9 and comes first.

The typed text as a whole counts as a word, too. So "deep idle" is worth 1 for a text with exactly this title.

Places inside of texts are worth at most 0.35, so they come after what has the words at the beginning of a
word in its name. For them a word
has to stand at the beginning of a word: otherwise "art" finds each "start". If all words are within three
lines, the place is worth 0.3, or 0.32 if they stand there as they were typed, and 0.35 in a heading. If they are only somewhere in the same text, it is 0.1. Words of one or two letters alone are not looked for in texts. Each
text appears once, with its best place.

In the list of all kinds, each kind gives at most its six best. With one kind chosen, there are up to sixty. The
numbers above the list count everything that was found, also what is not shown.

## How it works

```mermaid
flowchart LR
  K[Ctrl-K window] -->|GET /api/search?q=…&kind=…| S[pkg/search]
  S --> E[entries: pages, tickets, texts]
  S --> P[lower-case text of each document]
  S --> N[names, files, commits]
  S -->|once after a change| R1[script, for pages, tickets, texts and own kinds: entries, rank, where]
  S -->|for each question| R2[script: answer; for names, files and commits: rank, where]
```

The server does all of it, because only there are all texts, and because a rule of the script has to see what it
ranks. The new package `pkg/search` puts the pieces together:

| Part | File | Duty |
|---|---|---|
| value of an entry | `pkg/search/worth.go` | typed text, fields → a number. Knows nothing else |
| places in texts | `pkg/search/passage.go` | the best place in one text |
| all kinds | `pkg/search/search.go` | collects entries, asks the script, sorts, cuts |
| the text itself | `pkg/project`, `outline` | keeps each text a second time in small letters |
| rules | `pkg/script/search.go`, `grammar.js`, `run.js` | `search(…)` |
| the window | `web/src/shell/Search.tsx` | typing, keys, drawing |

**Two times at which rules run.** What a rule says of a page, a ticket or a text depends only on that entry. So it
is computed once after a change of a file, for all of them together, and may take two seconds, like folders.
There are too many files, names and commits for this: a large repository has 15,000 files and 100,000 names. For
these three, Marginalia first takes the best 200 by its own value, and asks `where` and `rank` only for them.
An entry behind these 200 cannot come to the front by its rank. An `answer` and these rules have half a second for
each question.

**The text in small letters** is made where titles and first paragraphs are found already, so no file is read a
second time. Both forms stay in memory: the text as it is, for the words that are shown, and the one in small
letters. Together this is twice the size of all texts. The largest repository at hand has 24 MB of Markdown.

**A mistake in a rule** does not end the search, also when it took too long. The kind stays as if this
`.search(…)` were not there, and a line in the window says which file and line has the mistake. `marginalia config` shows it, too.

### The answer of the server

```json
{
  "kinds": [{ "name": "ticket", "title": "Tickets", "n": 2 }],
  "hits": [
    { "kind": "ticket", "to": "/ticket/POWER-7", "title": "Runtime device power and deep idle",
      "side": "POWER-7" }
  ],
  "problems": []
}
```

A repository can name an **earlier project**, a second repository that only this computer may see. Its files and names
are found only by a browser on this computer. Marginalia has this rule for all its answers.

## In the window

- The field keeps the focus. The arrow keys move a mark in the list, and a screen reader hears it (`combobox` with
  `aria-activedescendant`).
- Enter right behind the last letter waits for the answer to that letter. Otherwise a fast typist opens what the
  letters before have found.
- While an answer is on its way, the last one stays. The list does not flicker.
- A line with an address is a link. So the pointer shows its card, the right button its menu, and Ctrl and a press a
  new tab.
- Tab does not leave the window, because it goes through the kinds. Esc does, and gives the focus back to where it was.
- On a Mac, Ctrl-K in a text field deletes to the end of the line. There only ⌘K opens the window.
- The bar gets a button "Search", for a hand on the mouse and for a phone.

## Decisions

**One list and no groups.** With groups under headings, the best hit can be far down, below six files. Enter should
open what is most likely meant. The kinds are there as a filter.

**The + of a tile opens the same window**, and what is chosen opens in that tile, and with Ctrl ↵ in a new one to its right. Otherwise there are two searches
with different answers. The field at the left stays: it filters the list of files in place.

**No commands that run a program.** A line can copy a command, and a person runs it. Other people in the network can
use the page, and a script of a repository must not start anything by being looked at.

**No index of words.** Looking through 24 MB takes some hundredths of a second. An index would have to be renewed after
each change, and could not find the middle of a name.

**No word that adds words to tickets and texts.** A first version had one, `words(t => …)`. What a ticket is about is also needed for
folders, pages and cards, so it should be said once for all of them. A later ticket adds fields for that.

## Steps

1. `worth.go` and `passage.go` with known answers in tests. No server yet.
2. The text in small letters in `outline`; `search.go` with the kinds of Marginalia; `GET /api/search`. Measure it
   with the largest repository: an answer should take less than 0.1 s.
3. The window, its keys, the button, and the list of what was opened last. Browser tests for: open, Enter right after
   typing, Tab, beside, close gives back the focus.
4. `search(…)` in the grammar, the two times, mistakes, types, `marginalia config`, `open().search(…)`. Each example
   of this guide becomes a test.
5. The help page. The + of a tile uses the window, and `addMenu.ts` goes.

## Not in this ticket

Comments are not found: their page has a filter of its own, and private notes would need their own rules. Nor are
lines of source code: `git grep` does that, and the window would be full of them.
