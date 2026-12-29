# Marginalia

Read a repository's texts and source together, and talk about them beside the text. A person selects a line or a
paragraph and asks. A coding agent, or another person, answers in the same place.

![A lab at the left, the source it talks about at the right, with a question and its answer below a line](docs/images/lab-and-source.png)

A coding agent writes more text and code than one can follow in a terminal. Questions about it have a place: this line,
that paragraph. In a chat, the place has to be described again each time. Marginalia keeps the question at its line,
shows it to the agent together with the lines around it, and finds the line again after the file has changed.

## Features

- **Texts and source side by side.** Tabs and tiles can be dragged and split. `boot/image.c:90` and `map()` in a text are
  links without any markup.
- **Names.** Press one, and see its comment, its callers and every use. Go's type checker, clang and SCIP indexers (TypeScript and others) tell
  what a name means, or a small command of your own for any other language. Without them, the text is searched.
- **Comments** on lines, paragraphs or selected words, with answers that appear by themselves. Notes to oneself are private:
  the agent's commands leave them out.
- **Several people** in one document: names, colours, where the others point and what they select.
- **Versions.** A text about an earlier state links to the source of that state, by git tag.
- **The work itself:** tickets, tasks and diaries of [docmgr](https://github.com/go-go-golems/docmgr), commits, and what has changed.
- **Everything stays here.** One program, one SQLite file, no account, and no request to another site.

## Installation

From source, with the page inside. It needs Go and either Docker or Node with pnpm:

```bash
git clone https://github.com/go-go-golems/marginalia
cd marginalia
make build                       # builds the page in a container
BUILD_WEB_LOCAL=1 make build     # or with the pnpm of this computer
./dist/marginalia --version
```

`go install` gives a program without the page: its commands work, `serve` does not. There is no release yet.

## Quick start

```bash
cd some/git/repository
marginalia serve                 # http://127.0.0.1:8767
```

Without settings, it shows the Markdown files at the top and in `docs/`, and all of the source. Press a line number, or the
`+` beside a paragraph, and write a comment. Then, in another terminal:

```bash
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

## With a coding agent

Put this into the repository's `AGENTS.md` or `CLAUDE.md`:

```markdown
Readers comment on this repository with Marginalia. Run `marginalia help guidebook` once. Then keep
`marginalia comments wait` running in the background. It ends when somebody asks: answer with
`marginalia comments reply ID`, and start it again.
```

The guidebook (`marginalia help guidebook`, [as a file](pkg/doc/guidebook.md)) has the whole loop, what to do with requests that
change something, and how to write texts that link well.

## Commands

| Command | What it does |
|---|---|
| `marginalia serve` | shows the repository on a local page |
| `marginalia comments wait` | waits until somebody asks, prints it and ends |
| `marginalia comments pending`, `show ID`, `list` | print what waits, one comment, or all as rows |
| `marginalia comments reply ID`, `ask PATH LINES` | write an answer or a question, from standard input |
| `marginalia comments resolve ID` | marks one as resolved |
| `marginalia doing "NOW" "NEXT"` | shows on the page what is being worked on |
| `marginalia names find WORD`, `names show NAME` | look up a name, its callers and its uses |
| `marginalia names allow`, `names check` | let the programs for names run, and see what they find |
| `marginalia config` | shows the settings in force, and how many files each pattern finds |

`list`, `find` and `config` print rows; `--format json` changes their form. `wait`, `pending` and `show` print text, and with
`--with-glaze-output --format json` rows.

## Settings

A file `.marginalia.yaml` at the top of the repository is optional. It names collections of texts, for example the chapters of a
book, and what belongs to them:

```yaml
title: Glimmung OS
collections:
  - name: Labs
    one: Lab
    files: handbook/[0-9][0-9]-*.md
    milestone: lab-        # lab 2 talks about the source at the tag lab-02
    home: true
```

All keys are in `marginalia help configuration` ([as a file](pkg/doc/configuration.md)).

For exact links, run `marginalia names allow` once. Before that, Marginalia starts no program of a repository except git. How to add a language is in
`marginalia help name-sources` ([as a file](pkg/doc/name-sources.md)).

## Privacy and the network

The server listens on this computer only. `marginalia serve --network desk.local,192.168.0.10` lets other computers use it under these
names. **There is no password:** whoever is in that network can read the repository, and read and write comments.

Comments and notes are in `.marginalia/comments.db`, which git ignores. It is the only copy, so include it in a backup.

## Development

```bash
make lint test test-web          # everything but the browser
make build test-browser          # a browser without a window, on a repository that the tests make
make dev                         # the page while it is written, for a server on port 8768
```

```
cmd/marginalia/cmds   the commands
pkg/config            .marginalia.yaml
pkg/repo              files, tags, changes: everything from git
pkg/names             what the names in the source mean: the index, and when sources run
pkg/names/source      what a source has to give; clang, golang, scip and lines are four
pkg/project           collections, tickets, diaries, commits
pkg/comments          the database, and finding a comment's lines again
pkg/presence          who is here
pkg/server            HTTP
web/src/text          Markdown and source as HTML; knows neither React nor the server
web/src/dock          tabs and tiles
web/src/views, pages  what is in a tile
```

## License

MIT. See [LICENSE](LICENSE).
