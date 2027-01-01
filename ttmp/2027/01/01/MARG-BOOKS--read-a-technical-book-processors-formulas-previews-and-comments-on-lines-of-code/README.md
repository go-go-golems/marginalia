# Read a technical book: processors, formulas, previews and comments on lines of code

This is the document workspace for ticket MARG-BOOKS.

## Structure

- **design/**: Design documents and architecture notes
- **reference/**: Reference documentation and API contracts
- **playbooks/**: Operational playbooks and procedures
- **scripts/**: Utility scripts and automation
- **sources/**: External sources and imported documents
- **various/**: Scratch or meeting notes, working notes
- **archive/**: Optional space for deprecated or reference-only artifacts

## Getting Started

Use docmgr commands to manage this workspace:

- Add documents: `docmgr doc add --ticket MARG-BOOKS --doc-type design-doc --title "My Design"`
- Import sources: `docmgr import file --ticket MARG-BOOKS --file /path/to/doc.md`
- Update metadata: `docmgr meta update --ticket MARG-BOOKS --field Status --value review`
