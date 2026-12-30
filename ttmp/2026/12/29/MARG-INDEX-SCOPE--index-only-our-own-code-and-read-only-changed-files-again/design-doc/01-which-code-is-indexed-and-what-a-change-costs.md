---
Title: Which code is indexed, and what a change costs
Ticket: MARG-INDEX-SCOPE
Status: active
Topics:
    - marginalia
    - go
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/config/config.go
      Note: Which code is indexed
    - Path: repo://pkg/names/index.go
      Note: Joining the names
    - Path: repo://pkg/project/project.go
      Note: Mentions and outlines of texts
    - Path: repo://pkg/repo/cache.go
      Note: Results kept for each file
ExternalSources: []
Summary: A setting for the code whose names are indexed, and results that are kept for each file, so that a change costs only the changed file
LastUpdated: 2026-12-29T22:49:55.363667992-05:00
WhatFor: ""
WhenToUse: ""
---

# Which code is indexed, and what a change costs

## What will work at the end

A repository says which of its code is its own:

```yaml
# .marginalia.yaml
source:
  only: [book/kern/devloop]     # names come only from here; without it, from everywhere
  without: ["**/vendor"]        # and never from here
```

Every other file is still in the list, opens, can be found by its path and takes comments. Its words have no cards.
`marginalia config` shows how many files are indexed. When a file changes on the disk, the next page needs well under a second,
also in a repository with 400,000 lines of code of its own and 1,758 texts.

## The problem

Marginalia knows what a word in the source means because it has an **index of names**: for each name, where it is defined, which
comment explains it, and every place that uses it. A second search, through the texts, finds which text **mentions** a name or a
file. A page shows the result as "Explained in".

Both are computed from all files, and both are thrown away when any file changes. That was never noticed in Glimmung OS, which has
some 600 files. We then tried the project before it, called F12 OS here. It has 14,457 files, 7,408 of them code. A user opened a diary
entry of that project. These are the times on the desk computer, one request each:

| Situation | Everything indexed | Only its own system, without libraries |
|---|---|---|
| first entry after the start | 23.1 s | 3.6 to 4.9 s |
| the same entry again | 1.5 s | 0.06 s |
| after a new comment | not measured | 0.09 s |
| after another text changed | not measured | 3.9 s |
| after a code file changed | 26.4 s | 6.4 to 7.2 s |
| largest memory | 1.5 to 1.7 GB | 0.34 GB |

For the second column the other files were deleted in a copy. All sources for names (clang, Go and so on) were off, so this is only
the search in the text.

A comment is not a change in this sense. It goes into the database, and no file is touched. But an agent at work changes a file
every few seconds, and somebody who reads beside it waits each time.

So there are two separate problems. **Most of the code is not what a reader asks about**: copies of other people's sources,
generated archives, an older kernel for each chapter of a book. And **a change to one file costs as much as a change to all**.

## Where the time goes

A processor profile of the first request after a code change, 6.6 s in the second column:

| Part | Time | What it does |
|---|---|---|
| `Project.find` | 3.5 s | regular expressions over each line of every text |
| `names.newIndex`, of it | 2.9 s | |
| - `fromPatterns` | 0.8 s | regular expressions over each line of code: definitions |
| - `fromWords` | 1.8 s | each word of the code: which definition does it mean? |

The first two regular-expression parts have a useful property: **what they find in a file depends only on this file.** `fromWords`
is different. Whether the word `map` in `a.c` is a link depends on all definitions in all files, so its result for `a.c` can change
although `a.c` did not.

## Part 1: which code is indexed

`source.only` and `source.without` are lists of patterns, as in the other settings (`*` stays in a folder, `**` does not). A pattern
that fits a folder stands for everything in it. So `vendor` means the folder at the top, and `**/vendor` one at any depth.

Paths are those that git shows: from the top of the repository, with `/`. The pattern `P` is tried as `P/**`, which also fits `P`
itself. So `vendor` does not fit `vendor2/a.c`.

A code file is **indexed** if `only` is empty or fits, and `without` does not fit. `without` wins. What a code file is stays as it was:
its ending has patterns for definitions, or a source for names is responsible for it. There are two questions, `Config.Indexed(path)`
with both lists and `Config.Foreign(path)` with `without` alone. They are asked in three places:

1. `Names.now`, where the list of files for the index is made.
2. `Names.facts`, where a source such as clang gets its list of files. Clang does not parse a library then. It still reads the
   library's headers when our file includes them, because it cannot understand our file otherwise. What it says about names in them is
   ignored, because the index already ignores every place in a file that it does not have. A file that is left out can still decide what a name in
   another one means, such as a type in the same Go package. So a change to it starts the source again. The first version forgot this, and Codex
   found it in the pull request (`TestLeftOutButRead`).
3. `Project.find`, for texts, with `Foreign`: a library's own README does not explain our names. `only` does not count here. It says
   where the code is, and the texts are usually somewhere else.

**Default.** Without a setting, `without` is `["**/vendor", "**/third_party", "**/node_modules"]`. These are the usual folder names for
other people's code. A list replaces the default, and an empty list turns it off, as with `names`.

What a reader loses: in our code, the call `mbedtls_ssl_init()` has no card, because its definition is in a library. This is what Manuel
asked for. The file can still be opened. If somebody needs a library's names, they write `without: []`.

A misspelt `only` would hide everything without a word, and a misspelt `without` nothing. So `marginalia config` gets rows for `source only`, `source without` and
`indexed code`, with the number of files, and an invalid pattern is an error when the settings are read.

The earlier project (`earlier:`) has an index of its own and is not affected.

## Part 2: a change costs only the changed file

`pkg/repo` gets one small type:

```go
// PerFile keeps what was found in each file until that file changes.
type PerFile[V any] struct { ... }

// All gives the results for these files, in their order. It reads only those that
// have changed, some at the same time, and forgets files that are not in the list.
// So each PerFile belongs to one question about the files as they are now, and is
// always asked with the complete list. Several requests may ask at once: they wait
// for each other. find runs in several goroutines.
func (k *PerFile[V]) All(r *Repo, paths []string, find func(path, text string) V) []V
```

A file counts as changed when its stamp (time of the last change, and size) is another one. The stamp is taken **before** the file is
read. If the file changes in between, the newer text is kept with the older stamp. The next request sees another stamp and reads it
again. The other way round, the older text would stay. A file that could not be read is not kept.

One weakness is new. If a file changes and keeps both its size and its time to the nanosecond, the old result stays until the file changes again
or Marginalia is started again. Until now a change to any other file repaired that. Only a program that sets the time back on purpose
does this, or two writes within one tick of the system's clock, some milliseconds, with a read between them. `make` has the same
weakness. We accept it.

The results are shared by all later calls, so nobody may change them.

It is used in three places:

| What | Kept for each file | Then, each time |
|---|---|---|
| names | its lines, and the definitions found by patterns | define all, join all words |
| mentions | all words in the text that could be a name or a file, with their lines | put into two maps; a file name has to fit exactly one file |
| outlines of texts | title, first paragraph, number of words, steps, tasks | the lists, the tickets, and titles beside mentions |

**Joining the words** (`fromWords`) is still done for every file after a code change. It gets cheaper in two ways:

- In one file, the same word is looked up again and again. The candidates for a word in a file are found once and kept while this file
  is worked on.
- The result for one file does not touch another file, so several files are done at the same time. At most four, because this runs on
  a desk computer beside other work.

The words themselves are not kept. Cutting a file into words was only 0.4 s of the 8.1 s in the profile. Keeping some
two million words of about 80 bytes would need about 160 MB.

An index for a tag, an earlier state of the files, never changes. Its parts are not kept.

### Why the links are not kept, too

One could also keep the links of each file and compute only those that a change affects. This needs a rule for what a change affects: a new
macro `SIZE` in one header can turn a word into a link in any C file. A mistake in this rule shows as a wrong link that disappears after a restart. That
is hard to notice and hard to find. With the parts above, the index is always joined from scratch, so there is no such rule.
What clang and the other sources say is no such part: it can depend on several files. It keeps its own rule, which this work does not change:
it counts only for files that are as they were when the source read them, and a changed header starts the source again. If the measured time is not good enough, this decision is open again.

### Other ways

- **Show the old index and compute the new one behind it.** The page would be there at once, with links to lines that have
  moved. It hides the cost and does not lower it: an agent that saves a file every second keeps the processor busy.
- **Keep the index on the disk.** It helps only the first request after a start, and needs a format with versions.
- **An index for each folder**, so that each chapter's kernel has its own names. Not needed when only one of them is indexed.

## How we know that it is right

`TestDump` writes a complete index to a file: every link of every file and everything about every name. Two comparisons:

1. The copy with the other files deleted, with the program of today, against the complete copy with `only` and `without`, with the new
   program. **Both files have to be the same**, byte for byte. `TestDump` writes only indexed
   files, in the order of their names. This tests both parts at once. Sources are off, because clang would miss the deleted headers.
2. Glimmung OS with clang and Go, before and after, with `without: []`.

A new test changes files in a small repository in several ways (a changed line, a new file, a deleted one, a definition that moves
to another file) and compares the index that has kept its parts with a new one after each step. The same for mentions and titles, also when a file appears that
an unchanged text already names.
It runs with Go's race detector, because of the work at the same time.

## What we expect

These are guesses from the profile, to be compared with measurements: after a text changed, below 0.3 s; after a code file
changed, below 1 s; first entry, below 3 s.

## What was measured

`scripts/02-measure.sh`, output in `sources/measurements.txt`. The program before has a copy with only the same code, because it has no
setting. Each number is the middle one of three, or of two for the lists.

| Situation | Before, everything indexed | Before, only the same code | Now |
|---|---|---|---|
| first entry after the start | 23.1 s | 4.2 s | 1.4 s |
| the same entry again | 1.5 s | 0.02 to 0.06 s | 0.01 to 0.06 s |
| after another text changed | not measured | 3.7 s | 0.17 s |
| after a code file changed | 26.4 s | 5.7 s | 0.46 s |
| lists and tickets, after a text changed | not measured | 0.42 s | 0.19 s |
| largest memory | 1.5 to 1.7 GB | 0.37 GB | 0.37 GB |

With 2.5 processors and the lowest priority, a change of code took 1.0 to 1.2 s.

The index of the complete copy is the same as that of the pruned one, 76 MB, byte for byte. Glimmung OS with clang has the same index as before
(10,156 names from clang), and the answers for all its 614 files are the same.

Three things came out differently from the plan. The titles became part of an outline, because the lists and tickets read all their texts again, too.
And two costs in joining the words were not in the plan: each word got memory of its own, and comparing two paths took both apart. Avoiding them
brought the processor time for one change of code from 2.4 s to below 1.9 s, spread over four files at a time.

## Steps

1. Settings, `Config.Indexed`, the three places, `marginalia config`. Try: the row `indexed code`.
2. `PerFile`, with mentions and titles. Try: change a text and open another one.
3. The names: kept definitions, candidates once for each word, four files at a time. Try: change a C file.
4. Compare the dumps, measure, help pages.

## Not part of this

- The old reader of F12 OS stays as it is, and nothing changes in that repository.
- Sources such as clang still read all their files again after a change. They do so in the background, and nobody waits for them.
- Diaries in one file for each entry, links such as "section 13.4", books, runs on the laptop.

## What the review changed

DeepSeek read the first version without knowing the code (`sources/design-review.txt`). Two of its twelve points were mistakes in the design:
one function for two different questions, and a failed read that would have been kept as an empty file. The weakness of the stamps
was not written down. Six points asked for things that were meant but not said; they are said now. Its
objection to comparing the dumps does not hold, because only indexed files are in them.
