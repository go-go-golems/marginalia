---
Title: 'Fields and records: what a script knows about tickets and texts, and a search that uses it'
Ticket: MARG-FIELDS
Status: active
Topics:
    - marginalia
    - javascript
    - reader
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: 'Conditions in Ctrl-K, fields and records in scripts, and an index for words inside of texts'
LastUpdated: 2027-01-01T16:39:54.526657004-05:00
WhatFor: ""
WhenToUse: ""
---

# Fields and records: what a script knows about tickets and texts, and a search that uses it

## Overview

Ctrl-K takes conditions such as `status:active subject:power`. A script adds **fields** to tickets and texts, and makes **records** out of parts of texts, such as the steps
of a diary. Words inside of texts are found with an index of Bleve, also with another ending. It is built and tested.

- `design-doc/`: the guide to design and implementation
- `reference/01-diary.md`: what was done, and what went wrong
- `sources/01-guide-review.txt`: the questions of a newcomer about the first draft

## Key Links

- **Related Files**: See frontmatter RelatedFiles field
- **External Sources**: See frontmatter ExternalSources field

## Status

Current status: **active**

## Topics

- marginalia
- javascript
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
