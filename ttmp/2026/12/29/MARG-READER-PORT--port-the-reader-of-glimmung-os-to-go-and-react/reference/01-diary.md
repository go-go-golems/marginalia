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
