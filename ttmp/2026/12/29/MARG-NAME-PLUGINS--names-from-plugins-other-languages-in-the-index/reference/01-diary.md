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
