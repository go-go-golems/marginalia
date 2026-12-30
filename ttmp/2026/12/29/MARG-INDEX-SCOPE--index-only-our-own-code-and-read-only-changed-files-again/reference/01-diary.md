---
Title: Diary
Ticket: MARG-INDEX-SCOPE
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
LastUpdated: 2026-12-29T22:49:55.446497347-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Step 1: Design

Manuel asked what it would take to use Marginalia for the earlier project, F12 OS. The first measurement decided the answer: opening a
diary entry took 23 seconds, and again so after each change of a file. Two proposals of Manuel's made the problem smaller: index only the
system's own code, and leave out other people's libraries.

This ticket builds both as settings, and removes the cost of a change. The design is written and reviewed.

### Prompt Context

**User prompt (verbatim):** "what about only indexing devloop code"
**User prompt (verbatim, meanwhile):** "don't scan other people's libraries either"
**User prompt (verbatim, meanwhile):** "what's an edit? a comment?"
**User prompt (verbatim, after the proposal):** "Ok, create a new docmgr ticket for it, with design doc + deepseek review, then implement with commits + diary (see skill), then a vault report + deepseek review."
**Assistant interpretation:** Build the setting for what is indexed and results that are kept for each file, in Marginalia, on a branch with a pull request. Do not touch F12 OS.
**Inferred user intent:** Marginalia is quick in a large repository while agents change files in it.

### What I did

- Measured on copies of F12 OS: complete, and with only `book/kern/devloop`, with and without `vendor/`.
- Took a processor profile of the request after a change of a C file, with a profiler that was added to a temporary build only.
- Wrote the design and gave it to DeepSeek (`scripts/01-design-review.sh`, `sources/design-review.txt`).
- Saved the present index of the pruned copy with `TestDump`: 76 MB, 1,323 files.

### Why

- The profile showed that half of the time after a change goes into searching the texts, which I had not suspected. An index of names that
  is quicker would have repaired only the other half.

### What worked

- The regular expressions depend on one file each, so their results can be kept without a rule for what a change affects.

### What didn't work

- The first measurement of "a comment" was wrong: the server had refused the comment with 409, because the request did not contain the
  commented line. The number looked right. The second try posted a comment and found it on the page.
- An attempt to change a file for the measurement failed because the folder did not exist, and the number was again plausible (1.6 s).
  The scripts print the state of each answer now.

### What I learned

- A comment is not a change of a file and costs nothing.

### What was tricky to build

- N/A

### What warrants a second pair of eyes

- The default for `without`: it takes the names of `vendor/` away from repositories that had them.

### What should be done in the future

- N/A

### Code review instructions

- Read the design; its table of times is what the work has to change.

### Technical details

- Review's points taken: 2 and 6 as mistakes, 5 as a weakness that is accepted, 1, 3, 4, 8, 11 and 12 as clarifications.

## Step 2: Which code is indexed

`source.only` and `source.without` exist, and `marginalia config` shows what they find. The index of the complete copy of F12 OS with these settings is
byte for byte the one that the program made before of a copy without the other files.

### Prompt Context

**User prompt (verbatim):** (see Step 1)
**Assistant interpretation:** The first part of the design.
**Inferred user intent:** Names of one's own code only.
**Commit (code):** 48b78d2 — "Settings source.only and source.without: which code is indexed"

### What I did

- `Config.Indexed` and `Config.Foreign` in `pkg/config/config.go`, asked in `Names.Paths`, `Names.facts` and `Project.find`.
- Rows `source only`, `source without` and `indexed code` in `marginalia config`: 2,060 files fit `book/kern/devloop`, 477 of all files fit `**/vendor`, 1,323 are indexed.

### Why

- One comparison of complete dumps says more than many examples: 76 MB with every link of every file.

### What worked

- The dumps were the same at the first try.

### What didn't work

- No failures observed.

### What I learned

- `doublestar` lets `a/**` fit `a` itself, so one pattern is enough for a folder and for a file.

### What was tricky to build

- A list that is missing and an empty list are different settings. YAML gives nil for the first.

### What warrants a second pair of eyes

- The default for `without`.

### What should be done in the future

- N/A

### Code review instructions

- `TestIndexed` in `pkg/config/config_test.go` has the cases for patterns.

### Technical details

- Paths with `/` or `./` at the beginning are an error, because they would never fit.

## Step 3: Only the changed file is read again

What depends on one file alone is kept for that file: definitions, what a text mentions, and an outline of each text. The rest is joined anew
each time, now for four files at once. After a change of a C file, a page of F12 OS needs 0.46 s instead of 5.7 s, and after a change of a text
0.17 s instead of 3.7 s.

### Prompt Context

**User prompt (verbatim):** (see Step 1)
**Assistant interpretation:** The second part of the design, with proof that nothing else has changed.
**Inferred user intent:** No waiting while agents work.

### What I did

- `repo.PerFile` in `pkg/repo/cache.go`; `listen` and `outlineOf` in `pkg/project/project.go`; `scan`, `means` and `fromWords` in `pkg/names`.
- Compared after each step: the dump of F12 OS, the dump of Glimmung OS with clang, the lists of both, and the answers for all 614 files of Glimmung OS.
- `scripts/02-measure.sh` with the program before and the new one; output in `sources/measurements.txt`.

### Why

- Links are not kept. They depend on all files, and a rule for what a change affects could be wrong without anybody noticing.

### What worked

- Every comparison was the same at the first try.

### What didn't work

- The first version needed 0.9 to 1.3 s after a change of code, above the 1 s that I had expected. Part of that was the measurement: `careful.sh` gives
  2.5 processors and the lowest priority. The other part was real: memory for each word, and paths taken apart for each comparison.
- The repair for the words at first helped only files in plain ASCII. Many C files here have a `—` in a comment. The profile still showed 1.1 s in the slow way.
- My script asked for the lists only once, after a change. That measured the first time and not a change: 0.63 s instead of 0.19 s.
- `make lint` found a line that gofmt writes in another way.

### What I learned

- The lists and tickets read all their texts after each change, too. That was not in the design.

### What was tricky to build

- `fromWords` decided for each word by a chain of conditions. To ask only once for each different word, everything that decides had to go into one value,
  `question`: the word, a dot before it and what stands before that, and which kinds are allowed.
- The stamp has to be taken before the file is read. The other way round, a change in between would be lost.

### What warrants a second pair of eyes

- `PerFile.All`, and that nobody changes the results. The tests run with the race detector.

### What should be done in the future

- Sources such as clang still read again in the background after a change.

### Code review instructions

- Start with `PerFile` in `pkg/repo/cache.go`, then `TestKept` in `pkg/names` and `pkg/project`: after each change they compare with an index made of nothing.
- `go test -race ./...`

### Technical details

- A processor profile needs `net/http/pprof`. It was added with `go build -overlay`, so the repository has no trace of it.

## Step 4: README, help and report

The README names the settings, and so do the help pages. The report for the vault is written and reviewed.

### Prompt Context

**User prompt (verbatim):** "does docs / README need an update?"
**User prompt (verbatim):** "the images in the README are broken btw", and later "nvm my browser glitched i guess"
**Assistant interpretation:** Bring README and help up to date with this work; look at the pictures.
**Inferred user intent:** Somebody new finds the settings.
**Commit (code):** c2b0c1d — "Names: only changed files are read again, and four are joined at a time"

### What I did

- README: what is left out, and the two settings. Help: `configuration`, `name-sources`, and a row for "No name in a file is a link" in the guidebook.
- Opened the README on GitHub in a browser without a window: all four pictures load.
- Report, with DeepSeek's review (`scripts/03-report-review.sh`, `sources/report-review.txt`).

### Why

- The README had been written in another pull request, which was merged meanwhile. So `main` is merged into this branch.

### What worked

- N/A

### What didn't work

- The report said of the comparison of the 76 MB that it tests the keeping of results. It does not: both programs had just started. The review found the contradiction.

### What I learned

- The comparison after changes exists only for small repositories.

### What was tricky to build

- N/A

### What warrants a second pair of eyes

- N/A

### What should be done in the future

- Glimmung OS uses the new program only after a new build and a restart of its server.

### Code review instructions

- `marginalia help configuration`

### Technical details

- N/A

## Step 5: Codex's comment on the pull request

One comment, and it was right. A file that is left out no longer started its source again when it changed. A Go file that is not indexed can define a type that
decides which method an indexed file calls, so the link stayed on the old method.

### Prompt Context

**User prompt (verbatim, for the pull requests before):** "did we address code review comment in #1 (merged) and #2 ?"
**Assistant interpretation:** Look at the comments of a pull request, too, not only at its checks.
**Inferred user intent:** No known mistakes in what is merged.

### What I did

- A test with a source that counts its starts, `TestLeftOutButRead`: it failed (1 start instead of 2). In `Names.facts`, a file that fits the source's
  pattern counts for its key now, indexed or not. The source is still given only the indexed ones.

### Why

- "Which names are shown" and "what a result depends on" are two questions. I had answered both with one condition.

### What worked

- N/A

### What didn't work

- The design named clang's headers as a dependency, and headers were safe by another pattern. I did not ask the same question for Go.

### What I learned

- N/A

### What was tricky to build

- N/A

### What warrants a second pair of eyes

- N/A

### What should be done in the future

- N/A

### Code review instructions

- `pkg/names/run.go`, `facts`.

### Technical details

- N/A
