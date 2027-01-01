---
Title: The file .marginalia.yaml
Slug: configuration
Short: What can be set for a repository
Topics:
- marginalia
- configuration
Commands:
- check
- config
- pack
- serve
- texts
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

Marginalia works in any git repository. A file `.marginalia.yaml` at its top says what is special there. All
keys are optional, and an unknown key is an error. A script can take its place, if the tickets or the texts belong into folders: see
`marginalia help javascript`.

```yaml
title: Glimmung OS              # default: the name of the folder
lead: Each lab adds one ability to an operating system.
guide: handbook/README.md       # a link below the lead
data: .marginalia               # here is comments.db; git ignores it
collections:                    # texts for a reader, in this order
  - name: Labs
    one: Lab                    # a tab says "Lab 2" for 02-memory.md
    files: handbook/[0-9][0-9]-*.md   # see "Collections"
    milestone: lab-             # text 02 belongs to the tag lab-02
    home: true                  # shown one by one on the first page
  - name: Reports
    files: [reports/overview.md, "reports/*.md"]   # in this order
    about: What was measured.   # gives it a page, /reports
  - name: Labs on Arm
    files: handbook/aarch64/**/*.md
    facet: arm                  # hidden when the switch shows only x86
  - name: Book
    files: book/ch*.html        # HTML is a text only in a collection
    style: book/book.css        # colours of the drawings in it
source:
  first: [boot, nucleus]        # folders that come first in the list
  apart: [reader]               # tools, not what the texts are about
  only: [boot, nucleus]         # names come only from this code
  without: ["**/vendor"]        # and never from here
facets:
  - {id: x86, label: x86}
  - {id: arm, label: Arm}
earlier:                        # a second one, only on this computer
  name: devloop
  path: ~/code/devloop
glossary: docs/glossary.yaml    # words with a link to a manual
compile_commands: out/compile_commands.json
studio: .studio                 # an art direction studio, see below
packs: [docmgr]                 # rules for tickets, see "Collections"
check:
  without: ["reports/**"]       # texts of their time: marginalia check
names:                          # see: marginalia help name-sources
  - {files: "**/*.go", use: go}
```

The server reads this file once, at its start: start it again after a change. Every other command reads it anew.

`earlier` is shown only on the computer itself, together with the comments on it. Other computers that use the page by `--network` see neither.

## Collections

A **collection** is a set of texts, and a text is a Markdown file (`.md`) or an HTML file (`.html`). Other files that fit the
pattern are not shown as texts; `marginalia config` counts them. Where a collection appears depends on two keys:

| Set | Where its texts are |
|---|---|
| `home: true` | one by one on the first page, with the first sentences of each |
| `about: …` | on a page of its own, in the bar and on the first page |
| neither | only in the list of files |

- `files` is one pattern or a list. `*` stays within a folder and `**` does not. The texts are in the order of the list, and by path within one
  pattern, where numbers count as numbers: `ch2` is before `ch10`. If a file fits several collections, the first one has it.
- `one` names a single text in its tab: with `one: Lab`, the tab of `02-physical-memory.md` says "Lab 2". Up to three digits at the
  beginning of the name are the number, so a date is none.
- The address comes from the name: "Work log" is `/work-log`. If that is the address of something else, it is below `/texts/`.

### HTML texts

An HTML file that is in no collection is source, like the `index.html` of a web application. One in a collection is read as a text, with
comments, an outline and links to the source:

- It looks like the other texts here. Classes, styles and scripts of the file are left out, and nothing in it can run. A figure that a
  script would fill shows only its caption. The button "Source" shows the file itself.
- A drawing (`<svg>`) is shown, and nothing in it can run. Names and files in its labels are links as in the text, and so is an `<a>` in it. `marginalia
  help guidebook` says more under "Diagrams".
- The colours of a drawing often come from a style sheet: name that file with `style`. It is used for the drawings and for nothing else. They
  follow light and dark of the system, not the switch of the page.
- A formula is [MathML](https://developer.mozilla.org/docs/Web/MathML), which the browser draws itself. Programs such as Temml and pandoc make it
  from LaTeX. Sizes, columns (`text-align` in the `style` of an `<mtd>`) and the colour gray stay, and other colours go. A name in
  `<mtext><code>` can become a link.
- A link `#ch6` to a place that is not in the file, but in exactly one other text of the collection, leads there. Other addresses are
  relative to the file. If a book is built into another folder, links that are meant from there lead nowhere.
- When the pointer rests on a link to a place, such as `#fig-2-3`, the card shows what is there: the figure, table, listing or paragraph with
  this `id`, or the beginning of the section below a heading.
- A comment belongs to lines of the file, as in Markdown. A file of one single long line shows all its comments at the end.
- In a listing (`<pre>`), one can comment on each line, or on several with a drag over their `+`. Such a comment stands below its line. It is the
  same for code in Markdown.

**Tickets** of docmgr need no collection. Each `ttmp/<date>/<folder>/index.md` with a `Ticket:` in its front matter is one. The page has
them in `/tickets`, and the steps of their diaries in `/diary`. So call a diary of your own something else than "Diary".
If there are tickets, a set of rules for them counts by itself: the pack `docmgr`. It puts them into folders by day, gives them cards and a page "Now",
begins their diaries with the newest step, and lets Ctrl-K find steps and tasks. `packs: []` turns it off. `marginalia help javascript` says what is
in it, and how a script uses or changes it.

`marginalia texts` lists all of it in the reader's order.

## Pictures

Every picture of the repository (PNG, JPEG, GIF, WebP, SVG) opens as one, and needs no setting. A frame that is drawn on it says what a
comment is about. The comment also keeps a copy of that place, in the folder `areas` beside `comments.db`, since a picture is often made anew.

## A studio

In an **art direction studio**, an art director lets several artists work, for example coding agents that build a scene. After each round of work
an artist takes pictures, and the art director judges them. `studio` names the folder where the studio keeps this:

| In the folder | What it is |
|---|---|
| `studio.db` | SQLite, with the tables `person`, `round`, `picture`, `paper`, `decision`, `project`, `task`, `persona`, `chapter`, `event`, and perhaps `sound` |
| `gallery/` | the pictures and sounds that it names |

The folder can be outside of the repository, and it need not exist yet. Marginalia only reads it, also while somebody writes there, and starts
none of the studio's programs. With the setting, the bar has a page "Studio":

- **Now**: who is at work, whose work waits, and the newest pictures.
- **Works**: all of them. One work shows a picture large and the same view of its other rounds below it. The arrow keys go from round to round,
  and with Shift through the pictures of one round. The names of the pictures say what belongs together: `r12-gate.jpg` and `r13-gate.jpg` are the
  view `gate` in rounds 12 and 13.
- **Plan**: the projects with their tasks, and the artists that can be asked.

`pkg/studio/testdata/studio.sql` in Marginalia's source has the tables with an example.

## Folders of the source

`first` are the folders that come first in the list of files. `apart` are folders such as tools, which the texts are not about: a text
means a name from there only if it mentions the folder.

## Facets

A line `<!-- arm -->` in a text begins a part for the facet `arm`. It ends at the next such line, or at
`<!-- both -->`. In an HTML text, the mark can also stand in a line with other things, but not inside of a paragraph, a list or a table: these
are hidden as a whole or not at all. Another comment there, such as `<!-- made by a program -->`, means nothing.

## Texts of their time

`marginalia check` finds references that lead nowhere, in texts and in the diagrams in them. A diary or a dated report is right when it names a file that is gone by now.
`check.without` is a pattern or a list for such texts. Tickets are left out without a setting; `--tickets` reads them.

## Indexed code

`only` and `without` say which code is **indexed**: whose names have cards and links. All other files are still listed, open and take comments. A
pattern that fits a folder stands for everything in it, and `without` wins over `only`. Texts in `without` do not appear under "Explained in".
Without a setting, `without` is `["**/vendor", "**/third_party", "**/node_modules"]`; an empty list turns that off. In a large repository, index
your own code only: the first page then comes sooner, and less memory is needed.

`marginalia config` shows what is in force, how many files each pattern finds, and where the page shows them.
