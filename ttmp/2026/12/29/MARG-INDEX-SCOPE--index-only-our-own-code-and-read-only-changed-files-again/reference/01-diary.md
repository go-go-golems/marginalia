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
