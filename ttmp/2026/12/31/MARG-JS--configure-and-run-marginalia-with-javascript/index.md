---
Title: Configure and run Marginalia with JavaScript
Ticket: MARG-JS
Status: complete
Topics:
    - marginalia
    - go
    - javascript
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: 'Design of a JavaScript API with go-go-goja: folders for tickets, index pages, links, cards, kinds of documents, and scripts that answer comments'
LastUpdated: 2026-12-31T11:01:19.769107187-05:00
WhatFor: ""
WhenToUse: ""
---

# Configure and run Marginalia with JavaScript

## Overview

A repository should be able to say in JavaScript how Marginalia shows it: folders for many tickets, index pages, which words become links,
what appears when the pointer rests on a link, and how a kind of document looks. Programs and agents should be able to answer comments
with the same language.

**All twelve steps of the guide are built.** They are in pull request 9 of Marginalia. Read the guide in `design-doc/` first. Its section
"What was built differently" has the differences between the design and the program, and the diary in `reference/` how each step went. The
programs in `scripts/` are from before the implementation: they ran the examples on a repository with tickets.

## Key Links

- **Related Files**: See frontmatter RelatedFiles field
- **External Sources**: See frontmatter ExternalSources field

## Status

Current status: **complete**

## Topics

- marginalia
- go
- javascript

## Tasks

See [tasks.md](./tasks.md) for the current task list.

## Changelog

See [changelog.md](./changelog.md) for recent changes and decisions.

## Structure

- design-doc/ - the guide
- reference/ - the diary
- scripts/ - the spike, the examples and the measurements
