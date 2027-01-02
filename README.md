# Marginalia

**Read a repository's texts and source side by side, and ask about any line. Your coding agent answers right there.**

![A text at the left, the source it talks about at the right, and a question with its answer below a line](docs/images/lab-and-source.png)

A coding agent writes more text and code than one can follow in a terminal. Questions about it have a place: this line, that
paragraph. In a chat, one has to describe the place again each time.

In Marginalia, you press the line and ask. The agent gets the question together with the lines around it, and its answer
appears below the line. When the file changes, the question moves along with its line.

It is one program with one SQLite file. There is no account, and the page asks no other site for anything.

[Quick start](#quick-start) · [With a coding agent](#with-a-coding-agent) · [Commands](#commands) · [Settings](#settings) ·
[Privacy](#privacy-and-the-network) · [Development](#development)

## What it does

### Every name is a link

Press a name, and see its comment, who calls it, what it calls, where it is used, and which texts explain it. `boot/image.c:90` and
`map()` in a text or a comment are links, too, without any markup. So are they in a diagram, both Mermaid and SVG.

![The card of the function map: its comment, its signature, its callers and the texts that explain it](docs/images/name.png)

Go's type checker, clang and [SCIP](https://github.com/scip-code/scip) indexers, such as the one for TypeScript, tell what a name means. For another language, a
small command of your own can do it. There are examples for [Python](examples/python-names) and [Racket](examples/racket-names). Without any of them, the
text is searched, which finds fewer links.

![A diagram of Marginalia's parts in a text. Each box names a file, and the card of one shows how the file begins](docs/images/diagram.png)

Libraries in `vendor/` and similar folders have no such links, and a setting limits them to your own code. So a large repository stays quick: with 14,457
files, 1,323 of them indexed, a page takes about half a second after a source file has changed.

### Texts in Markdown and in HTML

A book whose chapters are HTML files reads like any other text here: comments on each paragraph and on each line of a listing, an outline, links to
the source, formulas, and drawings in their own colours. A link to a figure or a section shows it in a card. If a book is for two processors, a switch
hides the parts about the other one. Scripts in it never run, so an interactive figure shows only its caption.

### Texts that stay true

`marginalia check` lists what a reader could follow into nothing: files, lines, headings and names that are gone. It ends with an error if
there are any, so an agent or a build can use it. It reads diagrams, too.

```console
$ marginalia check docs --format csv
kind,path,line,written,problem
line,docs/boot.md,14,boot/image.c:912,boot/image.c has 340 lines
name,docs/boot.md,22,map_all,the source has this word no more
marginalia: 2 references in 9 texts lead nowhere
```

It asks git's history whether the repository ever had a name. So a text may mention functions of other projects.

### Pictures

Press a picture in a text, or open one from the list of files. Draw a frame on it and write what you mean: the agent gets the file, the place in
pixels, and a small picture of what is in the frame. When the picture is made anew, the comment still shows what it was about.

![A frame on a picture, and a comment below it](docs/images/picture.png)

### A studio at work

Some projects have an art director and artists, all of them agents, who build something in rounds and take pictures of it. With one setting,
Marginalia shows such a studio: who is at work, what is new, and each view through all rounds, one key press apart. A comment on a picture, on the
words of a round or on a brief goes to the art director, who decides what the artist will hear. Marginalia only reads the studio's database.

### Several people in one text

Everybody has a name and a colour. You see where the others point and what they select. People can also talk without the
agent: it is asked only if you want that, or write `@llm`.

![Bob has commented on a paragraph and selects words in the next one](docs/images/people.png)

Notes to yourself are private. The agent's commands leave them out.

### The work around the code

Tickets, tasks and diaries of [docmgr](https://github.com/go-go-golems/docmgr), commits, and what has changed since. A text about an earlier state
of the source can link to exactly that state, by a git tag.

The tickets need no settings: they are in folders by day, a card says what is in each of them, and a page "Now" has what is not finished. These rules
are a script that comes with Marginalia, and a repository can use parts of it or change a copy.

![The tickets in folders by day, in dark colours, and the card of one of them](docs/images/tickets.png)

### One window to find it

Ctrl-K (⌘K on a Mac) finds pages, tickets, texts, names of the source, files, commits, and places inside of texts. Enter opens the best one,
Ctrl-Enter opens it beside what you read, and Tab goes from kind to kind. Words in quotes belong together: `"deep idle"`.

![The window of Ctrl-K: for one word it has a ticket, texts, names of the source and files](docs/images/search.png)

Conditions make the list shorter: `status:active` shows what belongs to active tickets, and `task:open battery` the tasks that are left. A script of the
repository can add fields such as `subject`, and say which parts of a text can be found by themselves, such as the steps of a diary.

Tabs and tiles can be dragged, split and moved with the keyboard. So can the edges of the list of files and of the outline. The right button on a tab
closes all others, or those on its left or right. `/` filters the list of files.

## Installation

There is no release yet. Build it from source, with Go and either Docker or Node with pnpm:

```bash
git clone https://github.com/go-go-golems/marginalia
cd marginalia
make build                       # builds the page in a container
BUILD_WEB_LOCAL=1 make build     # or with the pnpm of this computer
cp dist/marginalia ~/.local/bin/ # or to another folder in your PATH
```

`go install` gives a program without the page: its commands work, `serve` does not.

## Quick start

```bash
cd some/git/repository
marginalia texts                 # what a reader will find, in order
marginalia names allow --yes     # optional: exact links, see below
marginalia serve                 # http://127.0.0.1:8767
```

Without settings, it shows the Markdown files at the top and in `docs/` or `doc/`, and all of the source. Press a line number, or the
`+` beside a paragraph or a line of a listing, and write a comment. Then, in another terminal:

```console
$ marginalia comments pending
=== 2bfca5  boot/image.c:80-80
    78 | /* ---- page tables ---- */
    79 | /* Not every processor knows pages of 1 GiB, so 2 MiB is the largest we use. */
>   80 | int map(struct region *r, u64 root, u64 v, u64 p, u64 bytes, u64 rights) {
    81 |     while (bytes) {
--- READER (Ann), 2026-12-29 14:12
What does `map()` do if a part of the file is empty? It gets 0 bytes then.

1 waiting for an answer

$ marginalia comments reply 2bfca5 <<'END'
Nothing: the loop ends before its first step. `map_image()` calls it once for each part.
END
```

The answer appears in the browser at once.

If you select some words first, with the right mouse button on them, the comment is about these words. They stay marked in the text, more strongly
while the pointer is on the comment.

If you have more than one thing to say, press "Later" instead of "Comment", or Ctrl+Shift+Enter. The comment is finished then, and stays in your browser.
The bar at the top counts them, and "Send all" sends them together. So an agent that waits gets all of them at once, and does not answer the first while you still write the last.

![Two finished comments in a text, and "Send all" in the bar at the top](docs/images/later.png)

`marginalia names allow --yes` lets clang, the `go` command or what the settings name run in this repository. Without `--yes` it only shows
them. Before that, Marginalia starts no program of a repository except git. `marginalia names check` shows what they find.

## With a coding agent

An agent can also set up a repository. Tell it:

> Set up Marginalia for this repository and serve it: `marginalia help guidebook`.

For the comments, put this into the repository's `AGENTS.md` or `CLAUDE.md`:

```markdown
Readers comment on this repository with Marginalia. Run `marginalia help guidebook` once. Then keep
`marginalia comments wait` running in the background. It ends when somebody asks: answer all that it
prints with `marginalia comments reply ID`, and start it again. After a change to code or texts, call `marginalia check`.
```

The agent only has to be able to run commands. The guidebook (`marginalia help guidebook`, [as a file](pkg/doc/guidebook.md)) is written for the agent. It has
the whole loop, what to do with requests that change something, and how to write texts that link well.

## Commands

| Command | What it does |
|---|---|
| `marginalia serve` | shows the repository on a local page |
| `marginalia comments wait` | waits until somebody asks, prints all that wait for an answer, and ends |
| `marginalia comments pending`, `show ID`, `list` | print what waits, one comment, or all as rows |
| `marginalia comments reply ID`, `ask PATH LINES` | write an answer or a question, from standard input |
| `marginalia comments resolve ID` | marks one as resolved |
| `marginalia run FILE` | runs a script that reads and answers comments, or serves the page: `marginalia help live` |
| `marginalia doing "NOW" "NEXT"` | shows on the page what is being worked on |
| `marginalia names find WORD`, `names show NAME` | look up a name, its callers and its uses |
| `marginalia names allow`, `names check` | show and allow the programs for names, and see what they find |
| `marginalia config` | shows the settings in force, what they find, and where the page shows it |
| `marginalia pack list`, `pack copy` | rules for scripts that come with Marginalia, such as those for docmgr |
| `marginalia texts` | lists the texts and tickets as a reader finds them |
| `marginalia check` | lists references in the texts to files, lines, headings and names that are gone |

`list`, `find`, `texts`, `check` and `config` print rows; `--format json` changes their form. `wait`, `pending` and `show` print text, and with
`--with-glaze-output --format json` rows. A row of `wait` and `pending` has only the last message of the comment.

## Settings

A file `.marginalia.yaml` at the top of the repository is optional. It names collections of texts in Markdown or HTML, for example the
chapters of a book, and what belongs to them:

```yaml
title: Glimmung OS
collections:
  - name: Labs
    one: Lab
    files: handbook/[0-9][0-9]-*.md
    milestone: lab-        # lab 2 talks about the source at the tag lab-02
    home: true
  - name: Book
    files: book/ch*.html
    style: book/book.css   # colours for the drawings in it
source:
  only: [boot, nucleus]    # names come only from this code; default: from all
  without: ["**/vendor"]   # and never from here
names:                     # who tells what a name means
  - files: "**/*.go"
    use: go
  - files: "**/*.py"
    command: [tools/python-names]
```

A long list of tickets or texts can be divided into folders. Which one an entry belongs to is a rule, so it needs a script,
`.marginalia.js`, in place of the YAML file:

```js
const { site, by } = require("marginalia");

module.exports = site("go-go-goja").tickets(t => t
  .folders(by.year)
  .folders(by.month, f => f.order("newest")));
```

- The script can say all that YAML can: `marginalia help javascript` ([as a file](pkg/doc/javascript.md)). It cannot read files outside of the
  repository, start programs or use the network.
- A script for `marginalia run` can also read and answer comments: `marginalia help live` ([as a file](pkg/doc/live.md)).
- `marginalia types > marginalia.d.ts` lets an editor offer the words of a script and mark mistakes.
- It can also make pages of its own, turn words into links, fill the cards, show documents of one kind in another way, and choose what a name in a
  text means. For Ctrl-K, it can add fields, entries, and parts of texts such as the decisions in a guide.
- Rules that several repositories need can be a pack. The one for docmgr comes with Marginalia: `marginalia pack list`.
- `studio: .studio` names the folder of an art direction studio.
- In a large repository, set `source.only` first. `marginalia config` shows the number of files as `indexed code`.
- All keys: `marginalia help configuration` ([as a file](pkg/doc/configuration.md))
- Names in more languages: `marginalia help name-sources` ([as a file](pkg/doc/name-sources.md))

## Privacy and the network

The server listens on this computer only. `marginalia serve --network desk.local,192.168.0.10` lets other computers use it under these
names. **There is no password:** whoever is in that network can read the repository, and read and write comments.

Comments and notes are in `.marginalia/comments.db`, which git ignores. It is the only copy, so include it in a backup. What Marginalia can compute
again, such as the index of the texts, is in your cache folder, `~/.cache/marginalia` on Linux.

## Development

```bash
make lint test test-web          # everything but the browser
make build test-browser          # a browser without a window, on a repository that the tests make
make dev                         # the page while it is written, for a server on port 8768
```

The server is Go with the standard library's HTTP. The page is TypeScript with React and Redux, and is built into the program.

```mermaid
flowchart LR
  P["web/src/main.tsx"] --> S["pkg/server/server.go"]
  S --> T["pkg/project/project.go"]
  S --> F["pkg/search/search.go"]
  S --> N["pkg/names/names.go"]
  S --> J["pkg/script/script.go"]
  S --> C["pkg/comments/store.go"]
  T --> G[(git)]
  C --> D[(comments.db)]
  A["marginalia comments"] -->|an agent| C
```

```
cmd/marginalia/cmds   the commands
pkg/config            .marginalia.yaml, and what the user has allowed
pkg/script            .marginalia.js: runs it, and asks its rules for folders, links, cards and pages
pkg/script/packs      rules that come with Marginalia
pkg/live              scripts for marginalia run
pkg/repo              files, tags, changes: everything from git
pkg/names             what the names in the source mean: the index, and when sources run
pkg/names/source      what a source has to give; clang, golang, scip and lines are four
pkg/project           collections, tickets, diaries, commits
pkg/search            what Ctrl-K finds: conditions, what comes first
pkg/fulltext          an index for places inside of texts
pkg/comments          the database, and finding a comment's lines again
pkg/htmltext          an HTML file as blocks, with only what may stay
pkg/links             where a reference leads; web/src/text has the same rule
pkg/check             references that lead nowhere
pkg/picture           size, frame and cutout of a picture
pkg/studio            reads the database of an art direction studio
pkg/presence          who is here
pkg/server            HTTP
web/src/text          Markdown and source as HTML; knows neither React nor the server
web/src/shell         the frame of the page: links, cards, menus, Ctrl-K
web/src/dock          tabs and tiles
web/src/views, pages  what is in a tile
web/pictures.mjs      takes the pictures of this page again
```

The pictures show [Glimmung OS](https://github.com/go-go-golems/glimmung-os), an operating system for one laptop. Marginalia began as the page on which its labs are read.

## License

MIT. See [LICENSE](LICENSE).
