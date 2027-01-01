# Packs: scripts that come with Marginalia, and one for docmgr

This is the document workspace for ticket MARG-PACKS.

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

- Add documents: `docmgr doc add --ticket MARG-PACKS --doc-type design-doc --title "My Design"`
- Import sources: `docmgr import file --ticket MARG-PACKS --file /path/to/doc.md`
- Update metadata: `docmgr meta update --ticket MARG-PACKS --field Status --value review`
