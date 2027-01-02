---
Title: List of ideas
Ticket: MARG-UX
Status: active
Topics:
    - marginalia
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/check/check.go
      Note: list of file endings, entry 8
    - Path: repo://ttmp/2026/12/31/MARG-UX--improvements-for-daily-use/scripts/01-regular-expressions.mjs
      Note: tried rule for entry 7
    - Path: repo://web/src/shell/linkItems.ts
      Note: menu of a link, entry 1
    - Path: repo://web/src/text/highlight.ts
      Note: rules for colours, entry 7
ExternalSources: []
Summary: Seven wishes and two mistakes from daily use, with what happens today and a first thought for each
LastUpdated: 2026-12-31T11:12:39.466546206-05:00
WhatFor: ""
WhenToUse: ""
---

# List of ideas

Wishes and two mistakes that came up while using Marginalia, to come back to later. Entries 4, 7, 8, 9 and 10 are built, the others are neither decided nor begun. Each entry has the wish in the words of the person who had it, what happens today, and a first thought. "Today" was read in the
code at commit `c83e154`. Sizes are estimates: small is one place in the code, medium is server and page, large needs a design first.

The wishes about cards and kinds of documents that need a script are in the ticket MARG-JS.

| Nr. | Idea | Size | State |
|---|---|---|---|
| 1 | Show a file in the file manager | small | |
| 2 | Write several comments, send them at once | medium | done, 1 January 2027, in MARG-COMMENTING |
| 3 | Wait for one folder only, with a lock | large | |
| 4 | A card for every link | medium | done, 31 December 2026, in MARG-JS |
| 5 | What "Explained in" refers to | medium | |
| 6 | See which words a comment is about | small to medium | done, 1 January 2027, in MARG-COMMENTING |
| 7 | Mistake: a regular expression with a backquote breaks the colours | small | done, 31 December 2026 |
| 8 | Mistake: `.cc` files are no links | small | done, 31 December 2026 |
| 9 | Change the width of the two side columns | small to medium | done, 31 December 2026 |
| 10 | Copy a Markdown file, or its path | small | done, 31 December 2026 |
| 11 | Links in an SVG file that a text shows | small to medium | |

## 1. Show a file in the file manager

> add a "show in finder" option for files

**Today:** The menu of the right button has "Open on the right", "Open below", "Open as a tab here" and "Copy the link" (`web/src/shell/linkItems.ts`).

**First thought:** One more item in this menu, and in the menu of a tab. The browser cannot open a file manager, so the server has to start the program. Three conditions:

- Only for a request from the computer itself (`asker.local` in `pkg/server/server.go`). A visitor from the network must not open windows here, and does not see the item.
- Only for paths that `Repo.Known` accepts.
- The program gets the path as an argument, without a shell.

To find out: on macOS, `open -R` selects the file. On Linux, `xdg-open` opens the folder only, and selecting needs a call over D-Bus.

## 2. Write several comments, send them at once

> add "queuing comments" to send at once

**Today:** Each comment is saved when it is sent. `marginalia comments wait` ends with the first one that asks the LLM. So the LLM begins to answer while the reader still
writes the second one, which may change the meaning of the first.

**First thought:** Drafts are kept in the browser already and survive a reload (`web/src/state/drafts.ts`). A second button "Later" beside "Send" marks a draft as finished. The bar shows
"3 comments not sent", with "Send all". The server gets all in one request and writes them in one transaction, so that `wait` sees either none or all of them. It already prints all that wait.

**Open:** Should it be a setting, so that "Later" is what Enter does?

**Built** in MARG-COMMENTING, without a setting: Ctrl+Enter always sends, and Ctrl+Shift+Enter always means "Later".

## 3. Wait for one folder only, with a lock

> allow wiating / pending on subfolders (and exclusive lock / getting warnigns)

**Today:** `comments wait` and `comments pending` have no filter. That somebody waits is a file `watching`, touched each second (`Beat` in `pkg/comments/watch.go`). It does not say who or for
what. If two agents wait, both get the same comment, and both answer.

**First thought, in three parts:**

1. **Filter:** `marginalia comments wait docs/ pkg/server`, with the same patterns as `marginalia check`. This is small and useful alone. Comments on pages without a file need a rule: only a wait without a filter gets them.
2. **Who waits for what:** one small file for each waiting program, with its folders, a name and the time. If the folders of two overlap, the second one prints a warning. With `--exclusive`, it refuses to start. A file without a new time for 6 s counts for nothing, as today.
3. **Who answers what:** `wait` ends as soon as it has printed a comment. A lock on waiting alone therefore protects nothing during the minutes in which the answer is written. The *comment* has to be marked as taken, by whom and since when, until an answer comes or a time is over.
   The page could show "is being answered by …".

**Depends on it:** `m.comments.wait({ within })` in MARG-JS.

## 4. A card for every link

> hovering over code link (or link in general) shows the relevant part in a hoveer window (like functions)

**Today:** Only symbols and words of the glossary have a card. A link such as `pkg/server/read.go:179` has none (`showCard` in `web/src/shell/pointer.ts`).

**First thought:** A link to lines of source shows these lines, with some around them. A link to a heading shows the beginning of the section. A link to a text, a ticket or a commit shows its title and first paragraph.
`Card.tsx` gets these kinds. The table with all of them is in the guide of MARG-JS, section "Cards".

**Relation:** This is the first half of step 7 of MARG-JS. It needs no script and could be made first. Whoever makes it should use the same names for the kinds.

**Built** in MARG-JS, with words for scripts that change the cards: `marginalia help javascript`, "Cards". MARG-BOOKS added places in HTML texts, and MARG-DRAWINGS the links in diagrams.

## 5. What "Explained in" refers to

> the "explained in" in the Outline on code files for example, do they apply to the whole file? symbols in it? then we should highlight which parts things belong to

**Today:** It applies to the whole file. The list has the texts that contain the *name of the file*, such as `read.go` (`Project.OfFile` in `pkg/project/project.go`). Symbols do not count: a text that explains `getFile()` without
naming the file is not in the list. It is only on the page of the symbol. If a text says `read.go:179`, the number is thrown away. And if two files have the name that the text uses, it is counted for neither.

**First thought:**

- Keep the lines that a text names. `read.go:179-230` then belongs to the function at these lines.
- Add the texts that mention a symbol of the file, below this symbol in "Defined here".
- Two groups: "About this file" and "About parts of it".
- If the pointer rests on such a text, the lines or symbols that it is about are marked in the source. A small sign in the margin shows which parts are explained somewhere.

## 6. See which words a comment is about

> if a comment was created by highlighting, the highlighted section should be "visible", so we can see exactly what was commented upon.

**Today:** The words are saved (`sel` of a thread) and shown as a quotation in the comment. In the text itself, nothing is marked.

**First thought:** Mark them in the text, more strongly while the pointer is on the comment. The page already marks what other people have selected, with the browser's *CSS Custom Highlight API* (`::highlight(person-0)` in
`web/src/style/style.css`), which does not change the text's HTML. The same way fits here.

Two cases need care. A comment knows its lines and the words, but not at which place in the line they stand. If they occur twice in a paragraph, the first place would be marked, perhaps wrongly. New comments could save
the place as well. And if the words are no longer in the text, nothing is marked, and the quotation remains.

**Built** in MARG-COMMENTING. A new comment saves "the 2nd of 3 such places". If the number of places is another one now, nothing is marked.

## 7. Mistake: a regular expression with a backquote breaks the colours

> There's a synta highlighting bug here, I'm nt sure if that's a common one / how you would addres it (or if we should just change the original code)

**What one sees:** After a line such as this one, everything has the colour of a string, until the next backquote. From there on, strings look like code and code like strings.

```js
const m = /^([\w!#$%&'*+.^`|~-]+): (.*)$/.exec(line);
```

**Cause:** The highlighter (`web/src/text/highlight.ts`) has rules for comments, templates, strings and numbers of JavaScript and TypeScript, but none for regular expressions. It takes the backquote in the pattern for the
beginning of a template. Quotes and `//` in a pattern are misread in the same way, but only to the end of the line.

This is a common mistake of simple highlighters, because `/` has two meanings. `a / b` divides, `= /b/` begins a pattern. Which one it is depends on what stands before it.

**The code that is shown should stay as it is.** It is correct, and the next file would have the same problem. (`\x60` instead of the backquote would hide the mistake.)

**Tried:** a rule that accepts `/` as the beginning of a pattern only after an operator, an opening bracket, a comma, `=>`, or words such as `return`. `scripts/01-regular-expressions.mjs` compares it with TypeScript's own parser, on 96 files of
Marginalia's page and of `js/` in glimmung-os:

| | |
|---|---|
| regular expressions in the files | 165 |
| found by the rule | 161 |
| something else taken for one | 0 |

The four that it misses stand inside of `${…}` in a template. This is a second gap: the rule for templates goes from one backquote to the next, and a template inside of a template ends the outer one too early (12 places in these files).

**Repair, in two parts:** add the rule for patterns after the one for comments. Then read templates piece by piece, so that `${…}` is code again. The second part also gives colours and cards to the code inside of templates. Both need cases in `web/src/text/text.test.ts`.

**Built** in both parts. `scripts/03-colours.mjs` compares the colour of each token with TypeScript's parser, on the same 96 files: before, 2,431 of 98,788 tokens had a wrong colour, now none has. Names inside of `${…}` are links now, too.

## 8. Mistake: `.cc` files are no links

> I'm not sure why cc links here are not recognized

**What one sees:** In an answer, `src/surface.js:13-30` is a link, and `src/main.cc:714-718` is not, although the repository has both files.

**Cause:** A fixed list of endings decides what can be the name of a file. `cc` is not in it. The list exists three times:

| Place | Effect of a missing ending |
|---|---|
| `FILE` in `web/src/text/links.ts` | no link on the page |
| `file` in `pkg/check/check.go` | `marginalia check` does not report a dead reference |
| `fileName` in `pkg/project/project.go` | the file has no "Explained in" for this text |

Two more lists lack C++: `ENDINGS` in `web/src/text/highlight.ts`, so these files have no colours, and `cLike` in `pkg/names/patterns.go`, so the search by patterns finds no symbols in them.

**First thought:** Not one more ending, but no list for links. The page knows all files of the repository. A name with a dot becomes a link if exactly one file fits. `pick` checks this already.

**Tried:** `scripts/02-endings.py` counts which words would become links in addition.

| Repository | Texts | Links with today's endings | In addition |
|---|---|---|---|
| Marginalia | 68 | 628 | 7 |
| Glimmung OS | 162 | 2,253 | 16 |
| the project before it | 1,877 | 33,804 | 1,803, of these 578 to `.cc` and 153 to `.cpp` |

The middle column counts every word with a known ending, also those that lead nowhere. The 25 most frequent new words of the largest repository look like names of files, not like ordinary words.

**Repair:** remove the list from the first and the third place. `marginalia check` still needs one, because it reports files that do *not* exist, and "e.g" is not one: there `cc`, `cpp`, `hpp` and some others are added. The colours for C fit C++ with a few more
words. Symbols of C++ are a task of their own. Cases for the first two places belong into `web/src/text/references.json`, which both sides read.

**Built.** Any word with a dot can be a link, if there is such a file. Go has one pattern for this (`Written` in `pkg/links`) instead of two. `marginalia check` keeps a list of endings only for files that do not exist. On Marginalia and Glimmung OS it reports the same as before. C++ has colours of its own.

## 9. Change the width of the two side columns

> make the outline sidebar resizable (as well as the browser side bar on the left, which can also be collapsed

**Today:** Both widths are fixed in `web/src/style/style.css`.

| Column | Width | Hide it |
|---|---|---|
| list of files at the left (`#files`) | 244 px | the button "Files" in the bar; `/` shows it again |
| outline at the right of a view (`.side`) | 208 px | the button "Outline" of the view; hidden by itself if the view is narrower than 860 px |

**First thought:** A line at the edge that one can drag. The divider between two views does this already (`GutterView` in `web/src/dock/Dock.tsx`), with the pointer, with the arrow keys, and with a double click for the usual width. It can become a
component for all three.

- The widths belong into `Prefs` (`web/src/state/prefs.ts`), which the browser keeps. One width for the outlines of all views is enough.
- Smallest width about 160 px. Who drags the list further to the edge closes it. "Files" opens it with the width from before.
- The largest width leaves room for the text. For the outline, the limit of 860 px becomes a computation: the width of the view without the outline has to be at least 650 px.
- On a phone the list covers the page. There the width stays as it is.

**Built**, with two differences. The limit of 860 px stays, and instead the outline gives way: it leaves 450 px to the text. So an outline does not vanish in another view because it was made wider in this one. And the key `/` did not
open a hidden list, although the entry above says so: the code for the key was part of the list, and went away with it. It works now.

Names in the list that are shorter or say more, such as titles, are part of the ticket MARG-JS ("Names in the list of files").

## 10. Copy a Markdown file, or its path

> Add a "copy to clipboard" button for markdown files in marginaly

> and "copy absolute path" and "copy relative path" (maybe a little dropdown?)

**Built.** Above a Markdown file, as a page and as source, stands the button "Copy" with a small menu: the text, the relative path, the absolute path (`web/src/views/Copy.tsx`).

- **The absolute path is only for this computer.** The answer of `/api/file` has it in the field `full` if the question comes from `127.0.0.1`. Somebody else in the network could not use it, and it contains the name of the user's folder. So the menu has two lines there.
- **A page without TLS has no clipboard.** `navigator.clipboard` exists only for `https` and for this computer, so at `http://f.local:8767` every "Copy" of the page has failed until now with "The browser did not allow copying." `copy` in `overlay.ts` now puts the text into a field, selects it and calls `document.execCommand('copy')`. That call is marked as outdated, but without TLS there is no other. Tested in Chromium with `navigator.clipboard` taken away; other browsers were not tried.
- The text comes without the line break at the end of its last line.

## 11. Links in an SVG file that a text shows

> in svg diagrams, can we also add links and have them behave according to our tooltip behaviour?

**Today:** Names, files and links in Mermaid, in ```` ```svg ```` blocks and in `<svg>` of an HTML text have cards (MARG-DRAWINGS). An SVG *file* in the repository that a text shows as a picture, `![words](address)`, has none.

**First thought:** The page gets the source of the file from the server, and gives it to `<svg-picture>` (`web/src/text/svg.ts`), which does the rest. Two things are to be decided: a relative address in the drawing begins at the file of the drawing and
not at the text, and one can comment on a spot in such a picture today, which has to go on working.
