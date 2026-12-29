---
Title: Diary
Ticket: MARG-READER-PORT
Status: active
Topics:
    - reader
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: ""
LastUpdated: 2026-12-29T13:15:45.578976427-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

How the reader of Glimmung OS became Marginalia: what was tried, what failed, and why things are as they are.

## Step 1: Design, its review, and the comments on the command line

The reader is about 8,400 lines of Python and plain JavaScript inside another repository. It becomes a Go program with a
React page. I began with a design document and with the parts that can be tested without a page: the settings, the
access to git, and the comments.

At the end of this step, `marginalia comments` works on the real comments of Glimmung OS. For all 23 of them it
prints the same as the Python program.

### Prompt Context

**User prompt (verbatim):** "We created ~/code/wesen/go-go-golems/marginalia, make it a go-go-golems go project, like some of the other recent ones, and use glazed, typescript / react / redux. Create a new docmgr ticket in that repo, create a detailed design doc (+ deepseek review), then implement, commit + diary (see skills), then when done, write a vault report (+ deepseek review). While developing, run a version on this repo, use the sqlite as needed. That way I can validate while you are working / when you ask me for confirmation."

**Assistant interpretation:** Port all of the reader. "This repo" is Glimmung OS, where the reader runs now. Both programs run side by side until Manuel agrees to change over.

**Inferred user intent:** A tool for any repository, with the usual tools of go-go-golems, and nothing lost from the present reader or its comments.

### What I did

- Wrote the design, and had it read by DeepSeek (`scripts/01-design-review.sh`, answer in `sources/design-review.txt`).
- Used the scaffold of the skill `go-go-golems-project-setup`, with Glazed 1.5.0.
- `pkg/config` reads `.marginalia.yaml`. `pkg/repo` is the port of `tree.py`, `pkg/comments` that of `store.py`, and `cmd/marginalia/cmds/comments` that of `comments.py`.
- Copied `comments.db` with SQLite's backup function before the new program opened it for the first time.

### Why

- The JSON and the file of comments stay the same, so that the two programs can be compared on real data.
- The file stays at format 3, and its journal stays the default one. The Python program is still running and would refuse another format.

### What worked

- All 23 threads print the same with `show`, apart from the date, which now has a day. Reading did not change a byte of the file (compared with sha256).
- Six writers at once, each with its own connection, lose nothing (`TestTwoProgramsAtOnce`).

### What didn't work

- `TestLocate` failed: a changed function was found two lines too low, at 4 to 5 instead of 2 to 3. When the text is gone, I had counted the surroundings as if they followed at once. The Python code counts them after as many lines as the text had. The ported test found it.
- `go mod tidy` ran before the commands existed and removed what they need: `missing go.sum entry for module providing package gopkg.in/natefinch/lumberjack.v2`. Running it again repaired that.
- `make lint` built both tools each time and took 71 seconds. It now builds golangci-lint only if its version is another one.

### What I learned

- SQLite counts changes for each connection (`PRAGMA data_version`). That is better than the file's time and size: resolving a comment can leave the size as it was. The idea came from the review.
- A Glazed command can print text for people and give rows to programs. Both are one command with `--with-glaze-output`.

### What was tricky to build

- Two programs write to one file. A transaction that first reads and then writes can fail in the middle, because the other one has written in between. So each takes the lock at its beginning (`_txlock=immediate`), and waits for it up to 10 seconds.

### What warrants a second pair of eyes

- `own` in `pkg/comments/store.go`: who may change a message, and until when.

### What should be done in the future

- N/A

### Code review instructions

- Begin with `pkg/comments/store.go`, then `locate.go`.
- `go test ./pkg/...`, then `marginalia comments list --state all` in a repository with comments.

### Technical details

- `.marginalia.yaml` of Glimmung OS finds 9 labs, 2 additional documents, 12 labs on Arm and 13 reports.

## Step 2: The server, and its comparison with the one in Python

The second part answers the page: files with their comments, names, the project's lists, people, and a stream of
changes. A script asked both servers 1,811 questions about Glimmung OS and compared the answers.

All of C, the assembly files, the documents, tickets, commits, comments and three earlier states of the source came out the
same. What still differs is wanted.

### Prompt Context

**User prompt (verbatim):** (see Step 1)
**Assistant interpretation:** Port the server, and prove that nothing is lost.
**Inferred user intent:** To validate the new program on this repository while it grows.

### What I did

- `pkg/names` (from `names.py`), `pkg/project` (from `project.py`), `pkg/presence` (from `here.py`), `pkg/server` (from `server.py`), `marginalia serve`.
- `scripts/02-compare-servers.py`. Its last output is in `sources/compare-servers.txt`.
- `glossary.yaml` for Glimmung OS, made from `manuals.js`: 57 registers and instructions.

### Why

- The API stays the same, because then a script can compare the servers. No test that I could write by hand would ask 1,811 questions.

### What worked

- Reading all names of Glimmung OS takes 5.3 s, and 14.8 s in Python: clang 4.7 and 11.9 s, the index 0.2 and 1.7 s, the earlier project 0.4 and 1.2 s. Both ask clang for three files at a time. It happens at the start, and when a header changes.
- After that both are quick: a lab takes 10 and 15 ms, `image.c` 3 and 9 ms.

### What didn't work

- The comparison found three mistakes of mine. An empty list of files was left out for lab 6. Names inside `${}` in JavaScript were lost, because I skipped the whole string. And a regular expression with a backquote in it, such as ``/[`]/``, began a string that never ended: of 449 links in `text.js`, 300 were left. Skipping a string, a template and a regular expression each needs its own function.

### What I learned

- What still differs: words inside JavaScript's strings are no links any more (53 answers), and Go and TypeScript files have names now (5 answers).
- `compile_commands.json` belongs to the repository, and the Python program ran whatever command stands in it. For any repository, that would let a stranger's file start a program. Now only a clang outside the repository is run, and without plugins (`safe` in `pkg/names/clang.go`).

### What was tricky to build

- Clang prints a file or line only if it differs from the place before. So places have to be read in the order in which they were printed, also those that nobody needs.

### What warrants a second pair of eyes

- `safe` in `pkg/names/clang.go`: whether another option of clang can run something.
- `welcome`, `local` and `asksOld` in `pkg/server/server.go`.

### What should be done in the future

- A header change makes the next file wait up to 5 s. The Python version has the same delay, and longer.

### Code review instructions

- `pkg/server/server.go`, then `server_test.go`, whose first test is a table of who may ask what.
- `python3 scripts/02-compare-servers.py` while both servers run.

### Technical details

- Accepted differences are written at the top of the script.

## Step 3: The page in React, one program, README and guidebook

The page is rewritten in TypeScript with React and Redux Toolkit, and it is inside the program. What the old page could do is
there: reading, comments, notes, several people, tabs and tiles. It runs on Glimmung OS with its real comments, on port 8768,
beside the old reader.

During this step two wishes came in: documents for a coding agent, and a clean structure on a side branch. The code is on
`task/port-reader`, so that `main` gets it as one first pull request.

### Prompt Context

**User prompt (verbatim):** "also add a great README.md and a great guidebook (as a glazed help document) explaining how to use it (for a coding agent like you)."
**User prompt (verbatim):** "also refactor things into a clean composable elegant design (in the frontend for example, and use typescript), so that we have a really solid and nice codebase. Work on a sidebranch so we can do an initial PR into main (in case you haven't already pushed) when we're done"
**Assistant interpretation:** No line by line translation. Parts with one task each, and a dependency in one direction only.
**Inferred user intent:** A program that others can use and change, and that a coding agent can use without help.
**Commit (code):** b22ae64 — "The page in React: reading, writing, people and the dock, with browser tests", and the commit after it for the program, README and guidebook.

### What I did

- `web/src`: `text` and `dock/tree.ts` are plain functions, `state` is the store, `views` and `pages` are what a tile shows, `shell` is what is around them.
- `web/e2e`: 20 browser tests in five files. Each file makes a small repository, a server and a database of its own, so they run at the same time.
- `cmd/build-web`, `marginalia names find|show`, workflows, `README.md`, `pkg/doc/guidebook.md`.

### Why

- The places of other people move many times a second. They are drawn past React (`people/flags.ts`), because otherwise each movement would draw a whole text again.
- Texts are HTML from strings, as before. So their links have no handlers of their own, and `shell/pointer.ts` handles them in one place for the whole page.

### What worked

- 17 of the 20 browser tests passed when they ran for the first time.
- Drawing takes as long as before. Middle of five runs, old and new page: `js/grammar.js` 167 and 194 ms, lab 1 250 and 249 ms. `libregexp.c` with 3,511 lines, from an empty window: 742 and 793 ms, one run each.
- All pages of Glimmung OS open in a dark window of 420 pixels without an error and without something that sticks out.

### What didn't work

- Each address showed the first page. When the first data arrived, the saved focus wrote its own address over the one that was asked for. Now `followFocus` in `navigation/open.ts` opens the address first and follows afterwards.
- A comment that somebody had unfolded by hand stayed open after "Resolve": `Timeout 8000ms exceeded … waiting for locator('.thread.done:not([open])')`.
- `make lint` rejected `os.Getenv` in `cmd/build-web`: "use Glazed config/env middleware or an explicit command field". It is a tool for the build, so glazed-lint no longer looks at it.
- `goreleaser check`: "yaml: line 15: did not find expected ',' or ']'", since `{{.Version}}` stood in a list without quotes.

### What I learned

- The old page remembered the position of a covered tab in pixels. In a wider tile the lines wrap differently, and another paragraph was at the top (11 before, 13 after). Now the paragraph is remembered.
- A browser context that is closed does not run `pagehide`, a closed page does. In a test, a person who left was still there.

### What was tricky to build

- Views must not be moved in the page when they change their tile, or they lose their scroll position. So all views, tabs and gutters are children of one element, in the order in which they were opened, and are placed by numbers.

### What warrants a second pair of eyes

- `shell/pointer.ts` (200 lines) knows the most about other parts.
- `Scroller` in `views/Frame.tsx`: a class, because only that can look at the page just before React changes it.

### What should be done in the future

- `quickjs.c` with 66,211 lines is not shown by either page.
- The release workflow has never run. `goreleaser check` says the file is valid, and that `brews` and `snapshot.name_template` are deprecated. Both are from the template.

### Code review instructions

- `web/src/App.tsx`, `state/store.ts`, `views/FileView.tsx`, then `web/e2e/reading.test.ts`.
- `make build lint test test-web test-browser`.

### Technical details

- The program with the page has 49 MB. Without debugging data (`-s -w`, as in a release) it is smaller; not measured.

## Step 4: Report, and what may be published

The report for the vault is written and was read by DeepSeek. Before the branch was pushed for the first time, I looked at what it
would make public.

### Prompt Context

**User prompt (verbatim):** (see Step 1)
**Assistant interpretation:** Write the report, have it read once, repair what a newcomer does not understand, then push and open the pull request.
**Inferred user intent:** Durable knowledge, and a first version on GitHub.

### What I did

- Report "A port that two programs had to agree on" in the vault. The review is in `sources/report-review.txt`.
- Repaired after it: what a link, a tile and "the same form" mean, how the comparison was run, and the story of the 327 pixels.
- Tried the experiment at the end of the report: with lines added above, the comment moves from line 2 to 4, and with another text in the line the output says `(changed since; it was 2-2)`.

### What didn't work

- `sources/compare-servers.txt` listed names of files and functions from the earlier project, which is not public. This repository is. The branch had not been pushed, so I rewrote its commits without these lines.
- The first review was empty, since I had given it 280 seconds. With 600 it answered.

### What should be done in the future

- The change over in Glimmung OS (task s1rt) waits for Manuel. The ticket stays open until then.
- `scripts/02-compare-servers.py` prints such names again when it runs: do not commit its full output.
