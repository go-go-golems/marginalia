---
Title: Diary
Ticket: MARG-NAME-PLUGINS
Status: active
Topics:
    - marginalia
    - go
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: ""
LastUpdated: 2026-12-29T15:20:15.858905154-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

<!-- What is the purpose of this reference document? -->

## Context

<!-- Provide background context needed to use this reference -->

## Quick Reference

<!-- Provide copy/paste-ready content, API contracts, or quick-look tables -->

## Usage Examples

<!-- Show how to use this reference in practice -->

## Related

<!-- Link to related documents or resources -->

## Step 1: Design

Manuel asked why Marginalia runs clang, and then whether other languages could give the same information. The answer was yes, and
this ticket is that work. The design names an interface, four sources behind it, and who may run commands.

Before writing it I tried both new sources in a scratch folder, because the design depends on how fast and how exact they are.

### Prompt Context

**User prompt (verbatim):** "oh cool, ok. can we maybe implement a "plugin" like system wher we can also provide navigation information for other languages?"
**User prompt (verbatim, after a proposal):** "perfect, create a ticket + design doc (+ deepseek review), implement (commits + diary), then write a vault report + deepseek review"
**Assistant interpretation:** Build the proposed system: an interface with clang behind it, Go, SCIP and free commands, and nothing runs in a repository that was not allowed.
**Inferred user intent:** The same quality of links in every language that he uses, and a way to add more.

### What I did

- Measured `go/packages` on Marginalia: 0.2 s, 1.3 s the first time. 14,807 of 14,807 uses found their definition.
- Ran `scip-typescript` 0.6.2 on `web/`: 5 s, 76 files, 20,754 places. Read `scip.proto` of version 0.10.
- Wrote the design, and gave it to DeepSeek (`scripts/01-design-review.sh`, `sources/design-review.txt`).

### Why

- 5 s for TypeScript decided that a page never waits for a source.

### What worked

- The review found that a use without a definition must not be an error, and that a failed source would never have been tried again after `npm install`.

### What didn't work

- Two points of the review were wrong: SCIP's field is called `position_encoding`, and uses do not come from compiled data. I checked both in the source.

### What I learned

- TypeScript 7 has no compiler in JavaScript any more; `scip-typescript` brings TypeScript 6 along.

### What was tricky to build

- N/A

### What warrants a second pair of eyes

- "Who may run commands" in the design.

### What should be done in the future

- N/A

### Code review instructions

- The table for SCIP in the design, beside `pkg/names/scip/scip.go`.

### Technical details

- N/A

## Step 2: Sources, commands and page

All four sources work, on real code and in tests. An open page gets better links when a source has finished, without a reload.

Before I moved clang, I wrote the whole index of Glimmung OS to a file, 17 MB of JSON. After each larger change I compared it.

### Prompt Context

**User prompt (verbatim):** (see Step 1)
**Assistant interpretation:** (see Step 1)
**Inferred user intent:** (see Step 1)
**Commit (code):** "Names from sources: clang, Go, SCIP and commands that print JSON", and "Help for sources of names, and whole signatures"

### What I did

- `pkg/names/source`: the interface, the check of places, and `Run` for commands. `clang`, `golang`, `scip`, `lines`: one package each.
- `pkg/names/run.go`: when a source runs. `pkg/config/allow.go`: permission.
- `examples/python-names`, `marginalia help name-sources`, `.marginalia.yaml` for Marginalia itself.

### Why

- A place counts only if the name stands there. That protects the index from mistakes in a foreign program, and it makes columns in the wrong unit visible in `names check`.

### What worked

- Go and TypeScript were right at the first run: 10,940 and 10,063 uses, none at a wrong place.
- The index of Glimmung OS: 12,446 entries, 17 different. All have to do with macros: 11 are members declared with `EFI`, for which the old index showed the code of another structure, and 6 are made by other macros. (I first wrote that all 17 were of the first kind. I had looked at only 8.)
- The first answer for Glimmung OS comes after 0.23 s. Before, it waited for clang, about 5 s.

### What didn't work

- Go needed 19 s in the first test. The versions of its libraries had just changed, and the `go` command compiled them anew. Afterwards 0.4 s.
- `limited`, the buffer with a limit, had `bytes.Buffer` embedded. So it had `ReadFrom`, and `io.Copy` would have written around the limit. I saw it when reading.
- `TestBackground`: "Condition never satisfied". A changed file in an unknown language still had a link, guessed from the word. In such a language not even comments are known, so nothing is guessed there now.
- `TestAllow`: `EOF .marginalia.yaml`. An empty settings file was an error, since the first version.
- A picture of the page showed `export function Frame(;` as a signature. The first line that ends with `{` was taken for the end. Now the brackets have to be closed.

### What I learned

- The guesses were better than I thought. In Go, 1,533 of 1,536 guessed links with an exact counterpart are right, but 668 of 2,204 are missing. In `.tsx` files 642 of 1,117 are missing.

### What was tricky to build

- Which facts are still true? A stamp of each file is taken before a source starts. Facts count only for files with the same stamp now. So it does not matter when during the run a file changes.
- A stopped command leaves its children behind, as `npx` would. Each one runs in a process group of its own, and the group is stopped. `TestStop` starts a child and looks for it.

### What warrants a second pair of eyes

- `facts` and `run` in `pkg/names/run.go`: the lock, `busy` and `news`.
- `kindOf` and `called` in `pkg/names/scip/scip.go`: SCIP does not say everything, and the rest is a guess. Only `scip-typescript` was tried.

### What should be done in the future

- Other indexers. A pause before a start, if many quick changes disturb.
- Characters beyond 16 bits before a name in the same line: the server counts characters, the page counts UTF-16 units, so the link is missing. Old, and rare.

### Code review instructions

- `pkg/names/source/source.go`, then `lines/lines.go` as the smallest source, then `run.go`.
- `go test ./pkg/names/... ./pkg/config`, `marginalia names allow && marginalia names check`.

### Technical details

- To compare two states of the index: `MARGINALIA_REPO=… MARGINALIA_DUMP=out.json go test ./pkg/names -run TestDump`.

## Step 3: Report

The report is in the vault, and DeepSeek has read it once. It found that the numbers of the comparison did not fit those of `names check`, because I had not said what was counted.

### Prompt Context

**User prompt (verbatim):** (see Step 1)
**Assistant interpretation:** (see Step 1)
**Inferred user intent:** Knowledge that is useful beyond this program.

### Evidence and commits

- `sources/report-review.txt`, from `scripts/02-report-review.sh`.
- Pull request 2, on top of pull request 1.

### Noteworthy decisions or failures

- Before publishing I listed the 17 differences again and found that my explanation was true for 11 of them only.

### Remaining requirements and next action

- `marginalia names allow` for Glimmung OS, by Manuel.

## Step 4: Codex's review of both pull requests

Codex had left two comments on pull request 1 and three on pull request 2. Pull request 1 was merged before I had read them. All five were right. They are repaired here, on the branch of pull request 2, each with a test that failed before.

### Prompt Context

**User prompt (verbatim):** "did we address code review comment in #1 (merged) and #2 ?"
**User prompt (verbatim):** "just the real one, but the codex one"
**Assistant interpretation:** Check each comment by Codex, and repair those that are right. Leave the other findings alone.
**Inferred user intent:** No known mistakes in what is merged.

### What I did

- Undo after taking back the only message of a comment: `postOnThread` looked for the comment among the visible ones, and it was not there any more (`pkg/server/write.go`).
- `directory` in `compile_commands.json` was ignored, so files compiled in `build/` were searched as text (`pkg/names/clang`).
- Links from one Go module to another were missing (`pkg/names/golang`).
- A source that had read only some files was not tried again (`pkg/names/run.go`).
- An open page did not notice `names allow` (`Names.Version`).
- Two browser tests failed on busy machines, one here and one on GitHub. The cause was in the page: `/` and the keys that move a tab set the focus a frame later, so what was typed in between was lost. The focus is set at once now (`FileList.tsx`, `Dock.tsx`).
- `go-jose` 4.1.6 and `mongo-driver` 1.17.7. The dependency check on GitHub could run for the first time, and named the first one. Both come with Glazed; `govulncheck` says that we do not call the faulty code.
- The browser test "where the other points" had failed on GitHub: the person of the test before was still there. The test waits now.

### Why

- A second try after a minute must not make each open page ask again. So the version changes only if the result is another one.

### What worked

- `names check` on Marginalia and Glimmung OS gives the same numbers before and after.

### What didn't work

- For Go, Codex proposed to collect the definitions of all modules first. With that alone the test still failed. Go's compiled data has the line of a definition but not its column: `c.go:7:1` for a name in column 6. Such uses are now found by line and name, and left out if two definitions fit.

### What I learned

- A pull request can have comments although all its checks are looked at. I had read the checks only.

### What was tricky to build

- The folder of a command in the copy of an earlier state: it is the same folder inside the copy. If it does not exist, clang runs at the top.

### What warrants a second pair of eyes

- `defined` in `pkg/names/golang/golang.go`.

### What should be done in the future

- The secret scan fails on `main` after each merge: "BASE and HEAD commits are the same". Its settings fit only pull requests.

### Code review instructions

- `go test ./pkg/server ./pkg/names/...`: `TestTalk`, `TestDirectory`, `TestGo`, `TestHalfRead`, `TestPermissionWhileOpen`.

### Technical details

- N/A
