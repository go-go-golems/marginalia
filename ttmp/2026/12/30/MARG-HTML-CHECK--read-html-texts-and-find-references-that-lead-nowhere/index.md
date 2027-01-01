---
Title: Read HTML texts, and find references that lead nowhere
Ticket: MARG-HTML-CHECK
Status: complete
Topics:
    - go
    - marginalia
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: 'HTML files of a collection are texts, and marginalia check lists references that lead nowhere'
LastUpdated: 2026-12-30T13:30:14.097619719-05:00
WhatFor: ""
WhenToUse: ""
---

# Read HTML texts, and find references that lead nowhere

## Overview

HTML files of a collection are read as texts, with comments, an outline and links, and nothing in them runs. `marginalia check` lists references that lead nowhere, and asks
git's history so that it reports only what is surely wrong. It is merged, and described in `marginalia help configuration` and `marginalia help guidebook`.

- `design-doc/`: the guide, with what was decided and why
- `reference/01-diary.md`: what was done, and what went wrong

## Key Links

- **Related Files**: See frontmatter RelatedFiles field
- **External Sources**: See frontmatter ExternalSources field

## Status

Current status: **complete**

## Topics

- go
- marginalia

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
