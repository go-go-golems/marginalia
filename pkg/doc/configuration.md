---
Title: The file .marginalia.yaml
Slug: configuration
Short: What can be set for a repository
Topics:
- marginalia
- configuration
Commands:
- config
- serve
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

Marginalia works in any git repository. A file `.marginalia.yaml` at its top says what is special there. All
keys are optional, and an unknown key is an error.

```yaml
title: Glimmung OS              # default: the name of the folder
lead: Each lab adds one ability to an operating system.
guide: handbook/README.md       # a link below the lead
data: .marginalia               # the folder with comments.db; git ignores it
collections:                    # texts for a reader, in this order
  - name: Labs
    one: Lab                    # the tab says "Lab 2" for 02-physical-memory.md
    files: handbook/[0-9][0-9]-*.md
    milestone: lab-             # text 02 belongs to the tag lab-02
    home: true                  # shown one by one on the first page
  - name: Labs on Arm
    files: handbook/aarch64/**/*.md
    facet: arm                  # hidden when the switch shows only x86
source:
  first: [boot, nucleus]        # folders that come first in the list
  apart: [reader]               # a text means their names only if it mentions the folder
  only: [boot, nucleus]         # names come only from this code; default: from all
  without: ["**/vendor"]        # and never from here
facets:
  - {id: x86, label: x86}
  - {id: arm, label: Arm}
earlier:                        # a second repository, shown only on this computer
  name: devloop
  path: ~/code/devloop
glossary: docs/glossary.yaml    # words with a link to a manual
compile_commands: out/compile_commands.json
names:                          # who tells what a name means: marginalia help name-sources
  - {files: "**/*.go", use: go}
```

A collection with `about` has a page of its own and an entry in the bar. The others are only in the list of files.

In patterns, `*` stays within a folder and `**` does not. If a file fits several collections, the first one has it.

A line `<!-- arm -->` in a text begins a part for the facet `arm`. It ends at the next such line, or at
`<!-- both -->`.

`only` and `without` say which code is **indexed**: whose names have cards and links. All other files are still listed, open and take comments. A
pattern that fits a folder stands for everything in it, and `without` wins over `only`. Texts in `without` do not appear under "Explained in".
Without a setting, `without` is `["**/vendor", "**/third_party", "**/node_modules"]`; an empty list turns that off. In a large repository, index
your own code only: the first page then comes sooner, and less memory is needed.

`marginalia config` shows what is in force and how many files each pattern finds.
