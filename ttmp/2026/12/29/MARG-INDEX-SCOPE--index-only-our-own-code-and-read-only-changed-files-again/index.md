---
Title: Index only our own code, and read only changed files again
Ticket: MARG-INDEX-SCOPE
Status: complete
Topics:
    - marginalia
    - go
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: 'source.only and source.without say whose names have links; only changed files are read again'
LastUpdated: 2026-12-29T22:49:55.276430713-05:00
WhatFor: ""
WhenToUse: ""
---

# Index only our own code, and read only changed files again

## Overview

A repository can hold much code of others. `source.only` and `source.without` say whose names have cards and links, and after a change only the changed files are
read again: 0.46 s instead of 5.7 s in a large repository. It is merged, and described in `marginalia help configuration` under "Indexed code".

- `design-doc/`: the guide, with what was decided and why
- `reference/01-diary.md`: what was done, and what went wrong

## Key Links

- **Related Files**: See frontmatter RelatedFiles field
- **External Sources**: See frontmatter ExternalSources field

## Status

Current status: **complete**

## Topics

- marginalia
- go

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
