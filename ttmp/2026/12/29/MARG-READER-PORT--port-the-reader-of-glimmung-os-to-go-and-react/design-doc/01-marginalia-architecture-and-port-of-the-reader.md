---
Title: 'Marginalia: architecture and port of the reader'
Ticket: MARG-READER-PORT
Status: active
Topics:
    - reader
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "What Marginalia is, how the server in Go and the page in React divide the work, and the steps from the reader of Glimmung OS to a tool for any repository."
LastUpdated: 2026-12-29T13:15:45.494965841-05:00
WhatFor: ""
WhenToUse: ""
---

# Marginalia: architecture and port of the reader

## What will work at the end

In the folder of any git repository, one runs

```text
$ marginalia serve
marginalia: http://127.0.0.1:8768/   glimmung-os, 641 files, 25 threads
```

and gets a page with the repository's texts and source code. Texts are typeset, names in the source
are links to their definitions, and one can write a comment beside each paragraph and line. Other
people who have the page open are visible with their pointer and selection. An LLM reads the comments
through the same program:

```text
$ marginalia comments wait
=== ffc2dd  reports/01-from-the-first-instruction.md:20-20
...
$ marginalia comments reply ffc2dd <<'END'
...
```

Everything that the reader of Glimmung OS can do today works in it, with the same comments. What is
special about Glimmung OS is no longer in the program but in one file of that repository.

## The present reader

The reader grew in the repository of Glimmung OS, in `reader/` (revision `2e32f90`). It has about 2,200 lines of
Python without any library, 4,500 lines of JavaScript without a build step, and 1,600 lines of CSS.
It is good to use. Three things stand against using it elsewhere:

1. **It knows its project.** The words "Glimmung OS", the folder `handbook/`, tags named `lab-01`, an
   earlier project called `devloop`, a switch between x86 and Arm, and a list of 57 processor
   registers are in its code.
2. **It is not a program that one can install.** It needs Python, its own folder, and a command line
   that nobody remembers.
3. **The page is written by hand.** `app.js`, `views.js` and `threads.js` keep the state of the page in
   variables and in the elements themselves. To bring a view up to date they compare JSON strings and
   replace HTML, and they have to take care that a half-written comment survives. Each new feature has
   to know about all of these cases.

This work moves it to a repository of its own, as a Go program with a page in TypeScript, React and
Redux, in the form of the other go-go-golems projects.

## One comment, from the page to the answer

This example names all parts. Ann reads lab 2 in Glimmung OS and asks about its first paragraph.

1. Her page has asked `GET /api/file?path=handbook/02-physical-memory.md`. The answer has the text of
   the file and the threads about it. A *thread* is a comment with its replies. The page has cut
   the text into *blocks*: headings, paragraphs, lists, tables, code. Each block knows on which line
   of the file it begins. Her paragraph begins on line 3 and ends on line 6.
2. She presses `+` beside it and writes. The page sends

   ```json
   POST /api/threads
   {"path": "handbook/02-physical-memory.md", "line": 3, "end": 6,
    "quote": ["A kernel needs memory all the time: for a program's stack, for a page table,", "..."],
    "text": "Why is this checked twice?", "ask": true}
   ```

   `quote` is the text of these lines as she saw it. The server compares it with the file. If
   somebody has changed the lines in the meantime, it refuses, and her text stays in the field.
3. The server writes the thread into an SQLite file, with the quote and three lines before and
   after it. That is how it finds the place again when lines are added above: `locate` looks for the
   same text, and among several copies takes the one with the most of the old surroundings.
4. Each open page holds a request to `/api/events` that never ends. The server notices that the
   file has changed and writes one line into each of them. The pages ask for what is new.
5. In a terminal, `marginalia comments wait` looks into the same SQLite file once a second. It prints the
   comment with the lines around it and ends. The LLM is woken by that and answers with `marginalia
   comments reply`. This is step 3 again, from another program.

Two programs therefore write to one file, and neither needs the other. That is why there is a
database at all, and why the command line does not go through the server.

## Parts

```mermaid
flowchart LR
  subgraph page [Page: TypeScript, React, Redux]
    V[views] --> S[Redux store]
    S --> Q[RTK Query]
    T[text: Markdown, highlighting] --> V
  end
  subgraph prog [marginalia: Go]
    H[server] --> R[repo: git and files]
    H --> N[names: clang, patterns]
    H --> P[project: collections, tickets]
    H --> C[comments: SQLite]
    H --> W[presence: memory]
    L[command line, Glazed] --> C
    L --> R
  end
  Q -- JSON --> H
  H -- events --> S
```

| Package | What it does | Comes from |
|---|---|---|
| `cmd/marginalia` | the commands | `server.py`, `comments.py` |
| `pkg/config` | reads `.marginalia.yaml` | new |
| `pkg/repo` | files now and at a tag, changes, commits | `tree.py` |
| `pkg/comments` | threads, people, notes; finds lines again | `store.py` |
| `pkg/names` | what the names in the source mean | `names.py` |
| `pkg/project` | collections, tickets, diaries, who mentions what | `project.py` |
| `pkg/presence` | who is here and where | `here.py` |
| `pkg/server` | HTTP: the API, events, who may ask | `server.py` |
| `internal/web` | the page inside the binary | new |
| `web/` | the page | `*.js`, `style.css` |

The packages in `pkg/` do not know HTTP, and only `server` and the commands know several of them.

## The file .marginalia.yaml

Without this file, Marginalia shows the repository with sensible defaults: `README.md` first, all
Markdown files, the source, and docmgr tickets if there is a `ttmp/`. The file of Glimmung OS says what
is special there:

```yaml
title: Glimmung OS
lead: Each lab adds one ability to an operating system that begins as an empty folder.
data: reader/private            # the folder with comments.db
collections:                    # texts for a reader, in this order
  - name: Labs
    one: Lab                    # the tab says "Lab 2"
    files: handbook/[0-9][0-9]-*.md
    milestone: lab-             # lab 02 belongs to the tag lab-02
    home: true
  - name: Additional documents
    files: handbook/additional-documents/**/*.md
  - name: Labs on Arm
    files: handbook/aarch64/**/*.md
    facet: arm
  - name: Reports
    one: Report
    files: reports/*.md
source:
  first: [boot, arch, nucleus, monitor, lib, user, services]
facets:                         # parts of a text for one kind of reader only
  - {id: x86, label: x86}
  - {id: arm, label: Arm}
earlier:                        # a second repository, shown only on this computer
  name: devloop
  path: ~/code/wesen/2026-12-24--f12-os/book/kern/devloop
glossary: reader/glossary.yaml  # words with a link to a manual
compile_commands: out/compile_commands.json
```

Four of these need an explanation:

- A **collection** is a set of texts that belong together. The reader had four of them in its code.
- A **milestone** is a tag that belongs to a numbered text. Lab 2 describes the source as it was at the tag
  `lab-02`, so its links lead to the files at that tag, and its end lists what changed since `lab-01`.
- A **facet** is a kind of reader for whom a part of a text is. `<!-- arm -->` in a text begins a part for
  Arm, and the switch at the top hides the others. A repository without facets has no switch.
- The **glossary** has words such as `CR3` with a sentence and the address of a manual. The 57 entries are
  now a JavaScript file in the reader, and become data.

Patterns follow `doublestar`: `*` stays within a folder, `**` does not. If a file fits several collections, the
first one has it. A text without a number has its file's name on the tab. A part for a facet ends at the
next such line, or at `<!-- both -->`; parts are not nested.

An unknown key in the file is an error that names the line. A spelling mistake would otherwise be a
setting that silently does nothing.

## The server

### The API stays as it is

The new server answers the same requests with the same JSON as the Python one, except for the additions
below. So the two servers can be compared with each other before a new page exists:

| Request | Answer |
|---|---|
| `GET /api/state?base=` | files, tags, changes since `base`, counts of threads, what waits, who I am |
| `GET /api/file?path=&at=&base=` | text, threads with their place, changed lines, names and their places |
| `GET /api/name?id=&at=` | definition, comment, callers, uses |
| `GET /api/find?q=` | names that contain `q` |
| `GET /api/work` | collections, tickets, commits |
| `GET /api/files?at=`, `/api/old` | the files at a tag; the files of the earlier project |
| `GET /api/threads`, `/api/commit?id=` | all threads; one commit |
| `POST /api/threads`, `/api/threads/{id}/{act}` | write; `act` is `message`, `edit`, `withdraw`, `resolve`, `delete` |
| `POST /api/me`, `/api/here` | my name and colour; where I am |
| `GET /api/events` | the stream |

Two things are added: `GET /api/config` with what the page has to know from `.marginalia.yaml`, and in
`/api/work` the list `collections` in place of `labs` and `reports`.

**This gives us the most important test.** A script asks both servers for every file, every name and every
list of Glimmung OS and compares the answers. There are 641 files, and for each one the places of all
names in it. No test that I could write by hand would cover as much. It compares the parsed values and not the
bytes, since Go and Python write the same JSON differently. It works only while the Python server exists, so its
result is recorded in this ticket.

The new page runs only with the new server, because it needs `/api/config` and `collections`.

### Who may ask

The rules are taken over unchanged, because comments are read by a program that can act on the
computer:

- The server listens on 127.0.0.1. With `--network f.local`, others in the network can use it under that name.
- A request is refused if its `Host` is another name, or if it comes from another site's page. Without the
  first rule, a web page could let its own name point to 127.0.0.1 and read everything.
- A request with content has to be `application/json`, which another site's page cannot send without asking first.
- The earlier project and old notes without an author go only to the address 127.0.0.1.
- A person is a random number in a cookie, `SameSite=Lax`. It prevents mistakes, not attacks.

The cookie keeps its present name `reader` during the port. Cookies do not distinguish ports, so on the
same address both servers see the same person, and nobody has to choose a name again.

### Waiting for a change

An event stream waits for one of two things: that somebody has moved, or that 0.4 seconds are over. Only
the second one looks at the disk. In Python each stream did that by itself. In Go one goroutine
does it for all, and the streams wait on a channel that is closed at each change. With no page open
it does not look at all.

What is looked at is a stamp of the time and size of every file that git knows or does not ignore, of the
commit and of the milestones' tags, and SQLite's own counter of changes (`PRAGMA data_version`). The event
only says that something is new. The page then asks again for what is on its screen, also when it has just
connected or was hidden before.

Places of people are kept in memory. A window repeats its place every 5 seconds and is forgotten after 15. It
sends at most one place every 80 ms.

### Where a comment goes when its text has changed

`locate` gives lines and whether they are exact. If the text is gone, the thread stands where its
surroundings are, or at its old line, and shows the text as it was under "These lines have changed since". A
thread is never hidden. A comment written while looking at an older state keeps that commit, and is shown in all
states of the file.

A comment waits if somebody has asked since the LLM's last answer. `comments wait` only reads. Two LLMs that
wait at the same time would both see it, and nothing prevents that both answer. There is one today.

### The comments' file

The program uses `modernc.org/sqlite`, a translation of SQLite into Go. It needs no C compiler, so the binary can
be built for other systems, and `trellis`, `publish-vault` and others use it already.

**The format stays at version 3 until the old reader is gone.** Then both programs can use the file at the
same time, which is what makes it possible to try the new one with real comments while it is being
built. The old page notices a change by the time and the size of the file, so the journal mode has to
stay SQLite's default, too: with the other one (WAL), new comments would first go into a second file. Each connection
waits up to 10 seconds for a lock, and a change takes the lock at its beginning.

### Names in the source

For C, `clang` prints the tree that it builds from a file, as JSON, with the place of each name and of its
declaration. The options come from the entry of the file in `compile_commands.json`, plus `-fsyntax-only`. A file that
does not compile, and every file if there is no clang, is read with patterns like the rest. Everything else is found with patterns, and the page says so. Both are ported as they are. One
file's tree can be 100 MB of JSON, so the Go version reads it as a stream. It must read the elements in the order in
which they are written: clang leaves out a file name or line number that is the same as in the place before.

Patterns for Go and TypeScript are added, since Marginalia should be able to show itself. A real
analysis of Go with `go/types` would be better. It is not part of this work.

## The page

### What is in Redux

React draws the page from a state. The question is where each piece of state lives:

| State | Where | Why |
|---|---|---|
| answers of the server | RTK Query's cache | it knows what is loaded, for whom, and what is out of date |
| tiles and tabs | slice `dock` | several parts open views; it is saved |
| what is being written | slice `drafts` | it must survive that its paragraph is drawn again |
| theme, facet, folded parts, base | slice `prefs` | it is saved |
| which answers have been read | slice `seen` | it is saved |
| who else is here | slice `people` | it arrives with the events |
| scroll position, pointer, selection | the browser, refs | they change many times a second, and nothing else is drawn from them |

`drafts` is the piece that pays for the change. In the present reader, the text is in the field, so a
view with an unsent comment cannot be drawn again; a notice says "the text here has changed" instead. With
the text in the store, the paragraph can be drawn at any time. A draft also has the lines that it is about, as text.
When the file changes, it moves to the nearest place with this text. If there is none, it stays at its old
line. It is never thrown away.

One listener holds the event stream. When the server says that the files changed, it marks the
answers of `/api/file` and `/api/work` as out of date, and RTK Query asks again for those that are on the
screen. A hidden window closes the stream and asks every 5 seconds: a browser allows only six connections to one server.

### Text as HTML

`text.js` turns Markdown and source into HTML strings. It has 650 lines and tests, and it handles what our
texts really contain: references such as `boot/image.c:90-94,120`, names with `()`, notes for facets.

It is ported to TypeScript as it is and **continues to produce strings, one for each block and each line**. React
draws the blocks and puts each string into its element. The usual advice against this is right: whoever puts text
into HTML without escaping it lets a comment run a program in other people's pages. Here all text goes
through one function `esc`, in one file, and the server's Content-Security-Policy forbids inline scripts as a
second barrier. It also gets `object-src`, `base-uri` and `form-action`, which the present one lacks. A link in a text
can only lead to a page of ours or to `http` and `https`, and a test tries `javascript:` and a quotation mark
in an address. The other way is a library such as `react-markdown` with extensions of our own. It would
rebuild 650 tested lines around another syntax tree, and draw a file with 3,000 lines as some ten
thousand components.

### Tiles

The present dock places all views flat in one element and calculates their positions, so that a view
that moves to another tile is not taken out of the page and keeps its scroll position. In React the same is
true under two conditions. All views are children of one element, so that none gets another parent. And they stay in the
order in which they were opened: React would move the elements themselves when the order of the children changes, and a
moved element loses its scroll position. Only CSS says where a view is. A test drags a tab and looks at the scroll
position. The calculations on
the tree are pure functions and are ported with their tests. The drag of a tab stays outside of React's state
until it ends.

### Look

`style.css` and the colours are taken over with their class names. The page should look the same on the day
of the change. That is also a test: pictures of both can be compared.

## The command line

All commands are Glazed commands, so each list can be printed as a table, JSON or CSV.

| Command | What it does |
|---|---|
| `marginalia serve [--port] [--network NAME ...]` | the server |
| `marginalia comments list [--state waiting\|open\|all]` | threads as rows |
| `marginalia comments wait`, `pending`, `show ID` | for reading, with the lines around |
| `marginalia comments reply ID`, `ask PATH LINES`, `resolve ID` | text comes from standard input |
| `marginalia doing [TASK ...]` | the small tracker at the bottom right |
| `marginalia names find WORD`, `names show ID` | the index, without the page |
| `marginalia config` | the settings in force, and where each comes from |

`--repo` names another folder. Without it, the repository is the one that contains the current folder.
`wait`, `pending` and `show` print text by default, because an LLM reads them; with
`--with-glaze-output` they give rows.

## Decisions

**Go and not Python.** One binary without an environment, and the form of the other projects. The price is a port
of 2,200 lines that work.

**The same API first, improvements later.** Some of the answers could be better: `/api/state` has 34 KB and is
sent at each change. While two halves are being replaced, each difference would have two possible
causes. So they change afterwards.

**No compatibility for later.** There is one user of the old format. After the change, the reader is removed from
Glimmung OS, and the comments' file moves on with a normal migration.

**React for the structure, strings for the text.** See above.

## Steps

Each one ends with something that can be tried, and with a commit.

1. **Project.** The scaffold of go-go-golems, `config`, `repo`, and `marginalia config`.
2. **Comments on the command line.** `comments` with its tests, and all `comments` commands. To try: `marginalia comments
   list` in Glimmung OS shows the real threads.
3. **Server.** `names`, `project`, `presence`, `server`. Comparison with the Python server for all of Glimmung OS.
4. **Page: reading.** Tiles, documents, source, lists, names, find. To try: port 8768 beside the old reader.
5. **Page: writing.** Threads, drafts, notes, the menu of the right button, people, tracker, live changes. The browser tests of the
   reader are ported and pass.
6. **One binary.** The page inside, `build-web`, help pages, lint, GitHub Actions.
7. **Change over.** Glimmung OS uses Marginalia on port 8767, and `reader/` is removed there. **This step waits for
   Manuel's yes.**
8. **Report.**

From step 4 on, a version runs on Glimmung OS with the real comments.

## Tests

- **Unit tests in Go** for each package. Those of `store.py` and `names.py` are ported.
- **Comparison** of both servers, as described. Accepted differences are listed in the script, each with its reason.
- **Unit tests in TypeScript** (vitest) for `text`, the dock's tree and the slices.
- **In a browser** (Playwright), against a server with a temporary comments' file and a small repository made
  by the test: reading, writing, two people, narrow windows. The present test uses Glimmung OS itself; a
  small repository makes it independent.

## What could go wrong

- **Two programs write to the real comments.** A mistake in the new one could damage them. So the tests never use the real
  file, and before the first start on it, it is copied.
- **clang's tree is read differently.** The comparison covers this.
- **The page feels slower.** A file with 3,000 lines is the hard case. I measure the time to draw the longest
  file of Glimmung OS in both pages, and accept at most 100 ms more.
- **It gets large.** The present reader fits into a head. The Go and TypeScript code should not have more than about twice its
  lines. If it does, something was built that nobody asked for.

## Not part of this

A login, comments on GitHub, several repositories in one server, editing files in the page, and a real
analysis of Go and TypeScript.

## What the review changed

[DeepSeek's review](../sources/design-review.txt) came before the page was begun. It corrected three
things: the claim that each half can run with the old other half, the order of the views in React, and drafts that
were tied to a line number. It also asked how the present reader behaves in cases that this document
had left out: comments whose text is gone, what the server looks at, when a person is forgotten, and how patterns
overlap. That is written down now.

I did not follow it in one point: `comments wait` does not reserve a comment for one LLM.

## Open questions

- Should comments be in git? Today they are private and have no backup. A command `marginalia comments export` that writes the public threads
  as text would be small. It waits for a decision.
- Releases with Homebrew, as for the other projects, need credentials in Vault. The configuration is
  prepared by the scaffold, and is not switched on here.
