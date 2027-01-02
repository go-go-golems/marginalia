---
Title: Search with Ctrl-K, and words for it in scripts
Ticket: MARG-SEARCH
Status: complete
Topics:
    - marginalia
    - reader
    - javascript
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Ctrl-K finds everything in a repository, and a script can add to it and order it
LastUpdated: 2027-01-01T19:07:48.893758802-05:00
WhatFor: ""
WhenToUse: ""
---

# Search with Ctrl-K, and words for it in scripts

## Overview

Ctrl-K opens a window that finds pages, tickets, texts, names of the source, files, commits and places inside of texts. The word `.search(…)` of a
script adds entries and answers, and says what comes first.

## Key Links

- [The guide](./design-doc/01-search-with-ctrl-k-guide-to-design-and-implementation.md): how it works and why
- [The diary](./reference/01-diary.md)
- `marginalia help javascript`, the part "What Ctrl-K finds"

## Status

Current status: **complete**

## Topics

- marginalia
- reader
- javascript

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
