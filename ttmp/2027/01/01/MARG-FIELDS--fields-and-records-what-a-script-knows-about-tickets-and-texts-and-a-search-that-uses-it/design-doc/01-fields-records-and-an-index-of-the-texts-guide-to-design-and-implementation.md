---
Title: 'Fields, records and an index of the texts: guide to design and implementation'
Ticket: MARG-FIELDS
Status: active
Topics:
    - marginalia
    - javascript
    - reader
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/fulltext/index.go
      Note: The index of Bleve
    - Path: repo://pkg/script/fields.go
      Note: Fields and records between Go and the script
    - Path: repo://pkg/script/packs/docmgr/records.js
      Note: Steps, tasks and types of docmgr
    - Path: repo://pkg/script/run.js
      Note: What is kept for each document
    - Path: repo://pkg/search/fields.go
      Note: Values, and lines that help with typing
    - Path: repo://pkg/search/typed.go
      Note: Words and conditions
ExternalSources: []
Summary: status:active can be typed, scripts add fields such as subject and records such as the steps of a diary, and an index of Bleve finds words inside of texts
LastUpdated: 2027-01-01T16:39:54.637405364-05:00
WhatFor: ""
WhenToUse: ""
---

# Fields, records and an index of the texts: guide to design and implementation

## What will work at the end

Marginalia shows the texts, the tickets and the source of a repository in the browser. Ctrl-K opens a window that finds all of them by their words. Two things
are missing there.

A reader cannot say: *only the active tickets*, or *only what is about power*. Marginalia knows that a ticket has a status. And the script of a repository may
know that the ticket `GOS-POWER-7` is about power. But neither can be typed.

And many things that a reader looks for are no texts. They are parts of texts: the steps of a diary, the tasks in a list, the decisions in a guide. Today each
of them is found only as some words inside of a text.

After this ticket, this can be typed:

```text
┌──────────────────────────────────────────────────────────────────────────┐
│ status:active subject:power wake                                         │
│ All 14   Tickets 2   Texts 3   Steps 5   In the texts 4                  │
├──────────────────────────────────────────────────────────────────────────┤
│ The laptop wakes up by itself                         POWER-7    Ticket  │
│ Step 4: The display wakes the package                 POWER-7    Steps   │
│ …                                                                        │
└──────────────────────────────────────────────────────────────────────────┘
```

`status` and `subject` are **fields**. A field has a name, and a ticket or a text has values for it. Marginalia brings some, such as `status`. A script adds others,
such as `subject`. Nobody has to know the values by heart: after `subject:` the window lists them, each with the number of its tickets.

"Steps" are **records**. A record is something inside of a text that gets a title and an address of its own. A script says what the records are.

## What a script can say

A script is `.marginalia.js`, or a folder `.marginalia.d` with several files. It describes the site of a repository with chained words. `marginalia help javascript`
explains all of them. This appears below:

- `s` is the site. Each of its words gives `s` again.
- An **entry** is something that a rule gets: a ticket `{ id, title, status, date, topics, open, … }`, a text `{ path, title, date, collection, ticket, … }`, or a
  document. A document is a text with its metadata, `front`, and its `sections`, each `{ title, level, text, … }`.
  Entries have names for what is in their line: `title`, and when they are in a list also `side`, the small words behind the title, and `about`, a sentence below.
- `folders(rule)` puts a list into folders: the rule gives the name of the folder for an entry, or several names. `own()` in a card is what Marginalia shows there
  by itself. `rank(rule)` in a search gives a number, with which the value of an entry is multiplied: 1 is usual.
- A **query** describes a list of entries, such as `tickets().newest()`. Pages and lists use queries.

From simple to complex. Each example is a complete file of `.marginalia.d`.

**A field.** What kind of work a ticket is stands in its ID: `BUG-12`, `IDEA-3`.

```js
export default s => s.field('kind', 'ticket', t => t.id.split('-')[0].toLowerCase());
```

Now `kind:bug` can be typed. The three arguments are the name, what has it, and a function that gives the value. A name can be said once for each kind of
thing: `subject` of tickets and `subject` of texts are two rules, and both are typed as `subject:`.

**Several values, or none.** A function can give a list. Nothing, `null` or an empty text mean that there is no value.

```js
const SUBJECTS = { power: /power|idle|wake/i, network: /tcp|wifi/i };

export default s =>
  s.field('subject', 'ticket', t =>
    Object.keys(SUBJECTS).filter(k => SUBJECTS[k].test(t.title)),
  );
```

**A field of texts.** The function gets the document. Here the field is a line of the block at the top of each text.

```js
export default s => s.field('type', 'text', d => d.front.DocType);
```

**Fields in folders, pages and cards.** An entry has its fields in `fields`. Each is a list, which can be empty.

```js
import { tickets } from 'marginalia';

export default s =>
  s
    .tickets(t => t.folders(x => x.fields.subject))
    .page('Power', p =>
      p.at('/power').list(tickets().where(t => t.fields.subject.includes('power'))),
    )
    .card('ticket', c => c.own().facts(t => t.fields));
```

`.facts(…)` takes a function here. It gives an object, and each name in it becomes a line. So a card shows all fields, also one that another file adds later.

**A page with a choice.** The reader chooses one of the values that there are.

```js
import { param, tickets } from 'marginalia';

const subject = param('subject', p => p.field('subject'));

export default s =>
  s.page('By subject', p =>
    p
      .at('/by-subject')
      .param(subject)
      .list(
        tickets().where(
          (t, c) => !c.params.subject || t.fields.subject.includes(c.params.subject),
        ),
      ),
  );
```

**Records.** The decisions of all guides, in one list. The function gets each document that fits the pattern, and gives its records.

```js
import { records } from 'marginalia';

export default s =>
  s
    .records('Decisions', 'docs/**/*.md', d =>
      d.sections
        .filter(x => /^Decision/.test(x.title))
        .map(x => ({ title: x.title, to: x })),
    )
    .page('Decisions', p => p.at('/decisions').list(records('Decisions').newest()));
```

`to: x` leads to the section. The name is also that of the kind in Ctrl-K.

**Records with more in them, and with fields.** What else a rule gives can be read in other rules. A field makes it something to type.

```js
const HASH = /\b[0-9a-f]{7,40}\b/g;

export default s =>
  s
    .records('Steps', 'ttmp/**/*diary*.md', d =>
      d.sections
        .filter(x => /^Step \d/.test(x.title))
        .map(x => ({ title: x.title, to: x, commits: x.text.match(HASH) ?? [] })),
    )
    .field('commit', 'Steps', r => r.commits)
    .search('Steps', x => x.rank(r => (r.commits.length ? 1.2 : 1)));
```

With `commit:13d14c3`, a reader finds the step of a diary that tells about this commit.

### The new words

| Word | What it does |
|---|---|
| `s.field(name, of, f)` | `name` is a word of letters, digits and `-`. `of` is `'ticket'`, `'text'`, or the name of records. `f` gives a text, a list of texts, or nothing |
| `s.records(name, files, f)` | `files` is a pattern or a list of them. `f` gets a document, and gives a list of records |
| `records(name)` | a query, as `tickets()` is one |
| `p.field(name)` | of a `param(…)`: its choices are the values of this field, and at first none is chosen |
| `.facts(f)` | a function in place of an object |
| `x.fields` | of a ticket, a text, a document, a file or a record |

**Lines in place of sections.** A list of tasks may have no heading at all. So a document has its whole `text`, too, and `to` can be the number of a line.

```js
const TASK = /^- \[(.)\] (.*)/;

export default s =>
  s.records('Tasks', '**/tasks.md', d =>
    d.text.split('\n').map((line, i) => {
      const [, mark, title] = TASK.exec(line) ?? [];
      return title && { title, to: i + 1, done: mark === 'x' };
    }),
  );
```

A record is an object with a `title`. Without `to` it leads to its document. `side` and `about` are as in each line, and `date` is that of the document or of its
ticket if there is none. All other names are the author's own. A list may have gaps: `null`, `false` and an empty text are left out.

A rule gets one thing and another rule gets another one:

| | The function of `records` | Every other rule, as `r` |
|---|---|---|
| gets | the document: `path`, `title`, `front`, `sections`, `text`, … | the record: `title`, `to`, `date`, and the author's own names |
| `ticket` | is a mistake, see "What is computed …" below | the ticket, or `null` |
| `fields` | is a mistake | of the record, its text and its ticket |

### What has a field

A field is said for one kind of thing, and what belongs to this thing has it, too:

```mermaid
flowchart LR
  T["ticket: status, topic, subject"] --> X["text in its folder: type"]
  T --> F[file in its folder]
  X --> R["record in this text: commit"]
```

So `subject:power` finds the tickets about power, the texts and files in their folders, the steps of their diaries, and words inside of these texts. If a text has
values of its own for a field, these count, and not those of the ticket. If its rule gives nothing for it, it has those of the ticket.

Marginalia has these fields without a script. They are only for typing, because entries have them already as `t.status` and so on. A script can replace
one of them with a field of its own.

| Field | Of | Value |
|---|---|---|
| `status` | tickets | as in `index.md` |
| `topic` | tickets | each of its topics |
| `ticket` | tickets | its ID |
| `collection` | texts | the name of the collection |

## What can be typed

- `name:value` is a condition. All conditions have to be true.
- A value with blanks stands in quotes: `subject:"deep idle"`.
- Small and capital letters are the same. If there is a value that is exactly what was typed, only this one counts. If not, each value with a word that begins
  like this counts: `ticket:power` finds `POWER-7` and `GOS-POWER-7`.
- A word with a colon, but without a field of this name, is a word: `std::sort`, `https://…`.
- Conditions without words show all that fits, the newest first.
- Names in the source, commits and pages have no fields. With a condition they are not found.

The window helps with a kind of lines that is new, "Fields". If the last word is the beginning of a field's name, such as `sub`, there is a line `subject:`. After
`subject:` or `subject:po` there is a line for each value, at most twelve. Enter on such a line does not open anything. It writes the field or the value into what is
typed, and the window stays.

The number beside a value counts things on which the field was said and that fit the other conditions: for `subject` the tickets, and not their texts. Typed
words do not matter for it. Programs that search do not get these lines.

## Words inside of texts: an index

Today each typed letter reads through all texts. In the largest repository on this computer, 22 MB of Markdown, this takes about 30 ms. It is fast enough, but
it has two limits. It finds only the letters that were typed: `sleeping` does not find "sleep". And it does not know which of 300 places is a good one.

Bleve is a library for searching in Go. It keeps an **index**: for each word the texts in which it stands. Marginalia will use it for looking inside of texts, and only
there. Titles, IDs and names stay as they are: for some thousands of short texts, comparing each one is fast, and it finds `Idle` inside of `enterDeepIdle`.

What goes into the index:

- One entry for each **section** of a text: what stands between two headings. Its parts are its title, its words, and above it the title of the text and the
  headings around it.
- Each word as it is written, in small letters, and its **stem**, which is the word without its ending: `sleep` for "sleeping". The stems are those of English. In
  other languages a word is found as it is written.

A question goes through three stages:

```text
"sleeping display"
  1. Bleve:   sections that have all words: a word that begins like the typed one, or one with
              the same stem. At most 2,000, the best first
  2. ours:    the line in each section where most of the words stand together, and what this is
              worth: in the heading, as typed, within three lines, or anywhere in the section
  3. ours:    only the best section of each text, if the text fits all conditions
```

The second stage is needed because Bleve does not know lines. The index is small because it does not keep the positions of words: 22 MB for 22 MB of texts.

All words have to be in one section, or in the headings above it, but not all of them above. Until now they could be anywhere in a text. Those places were always the
last ones.

**Where it is, and when it is made.** The index lies in the folder for caches of the user, as the names of the source do already. It can be deleted at any time. With each
text, the index keeps its stamp, which is its time and its size. When somebody asks, only files with another stamp are read again. The first time takes 4 s for the largest
repository, and is done when the server starts. Who asks before it is ready gets everything else, and a note that the texts are still being read. An index that cannot be read is made again.

Two programs cannot have one index open. The second one waits for a moment, and then makes its own in memory.

## How it works

### In the script

`grammar.js` has the words, and makes plain data out of them: `fields: [{ name, of, get }]` and `records: [{ name, files, get }]`, where `get` is the number of a
function. `run.js` calls the functions. New there:

- Each entry gets `fields`. It is an object with one property for each field, which is computed when it is read for the first time.
- `records` in a query gives all records of this name.

**What is computed from one document is kept until this file changes.** A large repository has 500 diaries, and 20 MB of them. To cut all of them into steps again after
each change would take a second. So `run.js` keeps the results by path, together with the stamp of the file:

```js
const kept = new Map(); // path -> { stamp, results: Map(rule -> result or mistake) }
```

This is right only if the function depends on nothing but the document. So the document that it gets has no `ticket`: asking for it is a mistake, which says to use
the ticket of the record, `r.ticket`. The ticket is looked up when the record is used, and is never old. A field of a ticket is computed again after each change, because
tickets are few. The tag of a document comes from git and can change without the file, so it is a part of the stamp. When the script itself changes, there is a new
runtime, and nothing is kept.

**Time.** An answer of the script has 2 seconds, and some have less. The first use of `records('Steps')` has to read all diaries, which can take longer. Nobody who happens
to ask first should pay for it. So each document has a limit of its own, half a second, and its time does not count for the answer that needs it. A document that takes longer
is remembered as a mistake until it changes.

**The sections** of a document come from Go only when a rule reads them. A field that looks at `front` needs none.

### In Go

| File | What is new |
|---|---|
| `pkg/fulltext/` | the index: `Open`, `Update`, `Find`, `Close`; words and stems; the best line of a section |
| `pkg/script/fields.go` | `Fields`, `ValuesOf` and `Records`: the questions to the script; documents, files and stamps for `run.js` |
| `pkg/search/typed.go` | takes what was typed apart into words and conditions |
| `pkg/search/fields.go` | the values of each entry, the fields of Marginalia, and the lines of the kind "Fields" |
| `pkg/search/passage.go` | goes away: `fulltext` does this |

The answer of `GET /api/search` gets one new property in a line: `fill`, the text that is to stand in the input after this line was chosen.

A record is found by its title, and less by `side` and `about`. Words in its text are found as before, as a place in the text. That only the best section of each text
is shown counts for these places, and not for records: a diary can have ten steps in the list.

**In a program.** A script for `marginalia run` has a runtime of its own, and the rules of the repository run in another one. A program reads `t.fields` and
`records('Steps')` all the same: `run.js` asks Go for what the other runtime has found, once after each change.

### Mistakes

| Mistake | What happens |
|---|---|
| a name such as `my field`, or `of` for which there are no records | the script does not load, and the message has the line |
| a field or records said twice | as with pages: the message has both places. In a pack, that of the repository counts |
| the function of a field of tickets throws an error | the field has no values at all, and the window for searching says why. A page or a folder that reads it shows the mistake in its place |
| the function of a field of texts throws an error | only this text has no value. The window names the first three texts |
| the function of records throws an error for one document | there are no records of this name from this document. The window names the document and the line |
| `t.fields.subjcet` | "fields has no "subjcet". Did you mean "subject"?" |

`marginalia config` has a row for each field and for all records: how many values, how many things, and the first mistake.

## The pack for docmgr

A pack is a set of rules that comes with Marginalia. That for docmgr counts by itself in a repository with tickets and no script. It gets:

- a part `records`: **Steps** of diaries, and **Tasks** of `tasks.md`, with a field `task` that is `open` or `done`. Finished tasks come later in the list;
- a field `type` for the `DocType` of a text, such as `design-doc`;
- on the card of a ticket, all fields that a script has added.

The first draft of this guide also had the last steps on the page "Now". The page "Diary", which Marginalia has without a script, shows them already.

If a repository says `.records('Tasks', …)` itself, it takes the place of the pack's. Then the pack's rules that read its own tasks go, too: the field `task` and the rank.

## Decisions

**Fields are said for kinds of things, and not for pages or for the window.** One function serves the window, folders, pages and cards. The other way would be a list of
filters for each place, and the rules would be written several times.

**What belongs to a ticket has its fields.** Who types `subject:power` wants what was written about it, and not only the tickets.

**Records are data, not texts.** They have no page of their own. The text stays the only place where something is written, and the record leads there.

**A rule for records sees only its document.** The price is that it cannot use the ticket. What we get is that a change of one file costs the time of one file.

**Bleve only for words inside of texts.** It could do all of Ctrl-K. But then the rank of a rule, `where` and the fields would have to be written into the index, and a
change of a script would mean building it again. As it is, the index depends only on the files.

**No search by meaning yet.** Bleve can keep vectors, but only with a library in C++. Marginalia is one program without other parts.

## Steps

1. `pkg/fulltext` with tests: words, stems, sections, lines, changes of files, a second program, a broken index. Then `pkg/search` uses it.
2. Fields and records in the grammar, in `run.js` and in Go, with the types and each example of this guide as a test.
3. Conditions, and the kind "Fields", in `pkg/search` and in the window.
4. The pack for docmgr, `marginalia config`, help pages, a test in the browser.
5. Measure with the largest repository: the first start, one typed letter, the change of one file.

## What it costs

Measured with the largest repository on this computer: about 1,950 texts, 166 tickets, 1,577 steps and 1,935 tasks, with fields for both tickets and texts.

| | |
|---|---|
| the first reading of all texts | 4.7 s, once, beside everything else |
| an answer to a typed word | 15 to 48 ms |
| an answer to conditions | 3 to 12 ms |
| the first answer after a file has changed | 0.7 s, and 0.4 s without fields and records |

The 0.3 s more are spread over all texts and records, which go from the script to Go again. No single part is slow.

## Not in this ticket

- A search across several repositories, and a search by meaning.
- Conditions such as `-status:done` and `date>2026-12`.
- Help with typing mistakes, which Bleve could give.
- Fields of commits and of names in the source.
