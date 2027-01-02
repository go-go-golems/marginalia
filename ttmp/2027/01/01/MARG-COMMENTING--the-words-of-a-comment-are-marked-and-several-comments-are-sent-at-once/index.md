---
Title: The words of a comment are marked, and several comments are sent at once
Ticket: MARG-COMMENTING
Status: active
Topics:
    - marginalia
    - reader
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: The words that a comment is about are marked in the text, and several comments can be finished one by one and sent in one piece
LastUpdated: 2027-01-01T20:19:34.314902117-05:00
WhatFor: ""
WhenToUse: ""
---

# The words of a comment are marked, and several comments are sent at once

## Overview

Two entries of the list of ideas in MARG-UX, numbers 6 and 2.

The words that somebody has selected for a comment stay marked in the text, more strongly while the pointer is on the comment. A comment now saves which of several places is meant, for example "the 2nd of 3", and if the number of places
has changed, nothing is marked.

"Later" finishes a comment without sending it. The bar counts those, and "Send all" sends them in one request, which the server saves completely or not at all. So `marginalia comments wait` gives the LLM all of them at once.

`comments.db` has the format 5 now. Programs of before refuse such a file, so a server and the waiting commands are replaced together.

- `design-doc/`: the guide to design and implementation
- `reference/01-diary.md`: what was done, and what went wrong
- `sources/01-guide-review.txt`: the questions of a newcomer about the first draft
- `scripts/`: what becomes of a mark when the page around it changes

## Key Links

- **Related Files**: See frontmatter RelatedFiles field
- **External Sources**: See frontmatter ExternalSources field

## Status

Current status: **active**

## Topics

- marginalia
- reader

## Tasks

See [tasks.md](./tasks.md) for the current task list.

## Changelog

See [changelog.md](./changelog.md) for recent changes and decisions.

## Structure

- design/ - Architecture and design documents
- reference/ - Prompt packs, API contracts, context summaries
- playbooks/ - Command sequences and test procedures
- scripts/ - Temporary code and tooling
- various/ - Working notes and research
- archive/ - Deprecated or reference-only artifacts
