---
Title: 'Links in diagrams: cards, symbols and source inside of Mermaid and SVG'
Ticket: MARG-DRAWINGS
Status: complete
Topics:
    - marginalia
    - reader
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Names, files and links in Mermaid and SVG drawings behave as in the text around them, and marginalia check reads them
LastUpdated: 2027-01-01T19:07:49.717133818-05:00
WhatFor: ""
WhenToUse: ""
---

# Links in diagrams: cards, symbols and source inside of Mermaid and SVG

## Overview

In a diagram, `map_image()` and `boot/image.c` are links with cards, as in a sentence, and so is what the author of the diagram makes a link. This works in Mermaid, in
```` ```svg ```` blocks and for `<svg>` in HTML texts. `marginalia check` reports what leads nowhere in them. It is merged. SVG *files* that a text shows are left for later: entry 11 in the list of ideas of MARG-UX.

- `design-doc/`: the guide to design and implementation
- `reference/01-diary.md`: what was done, and what went wrong
- `sources/01-guide-review.txt`: the questions of a newcomer about the first draft
- `scripts/`: what a shadow root does with events and styles, and a comparison of drawings with their images

## Key Links

- **Related Files**: See frontmatter RelatedFiles field
- **External Sources**: See frontmatter ExternalSources field

## Status

Current status: **complete**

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
