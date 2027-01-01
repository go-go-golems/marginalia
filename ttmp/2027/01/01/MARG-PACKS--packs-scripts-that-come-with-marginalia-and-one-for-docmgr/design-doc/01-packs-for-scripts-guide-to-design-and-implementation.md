---
Title: Packs for scripts, guide to design and implementation
Ticket: MARG-PACKS
Status: active
Topics:
    - marginalia
    - javascript
    - reader
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/script/docmgr_test.go
      Note: What each of its rules gives
    - Path: repo://pkg/script/grammar.js
      Note: 'pack, below and whole: the two layers'
    - Path: repo://pkg/script/origin.go
      Note: Which packs count without a script
    - Path: repo://pkg/script/packs.go
      Note: Loading and copying packs
    - Path: repo://pkg/script/packs/docmgr/index.js
      Note: The pack for docmgr
ExternalSources: []
Summary: A pack is a set of rules for scripts that comes with Marginalia and lies below what a repository says itself; the first one is for docmgr
LastUpdated: 2027-01-01T16:18:40.157053496-05:00
WhatFor: ""
WhenToUse: ""
---

# Packs for scripts: guide to design and implementation

## The problem

Marginalia shows a git repository in the browser: its texts, its source and its tickets. A **ticket** is a folder that the
program docmgr has made, such as `ttmp/2026/06/30/GOJA-069--tree-shaking/`. In it are `index.md` (title, status), `tasks.md`,
`changelog.md`, and folders with guides and a diary. Many repositories have such tickets, and some have more than a hundred.

Without settings, `/tickets` is one long list. A repository can have a script that changes this. The script is one file, `.marginalia.js`, or
a folder `.marginalia.d` with several. Each file in the folder exports a function that gets `s`, the description of the **site**, and says something
about it with words such as `.tickets(…)`:

```js
// .marginalia.d/30-tickets.js
import { by } from "marginalia";
export default s => s.tickets(t => t.folders(by.month));
```

With about 250 lines, tickets become pleasant to read: folders by day, a card that appears when the pointer rests on a ticket, diaries
with the newest step first. Nothing in these lines is about one repository. Still, each repository has to copy them, and the copies grow apart.

A **pack** is a set of such functions that comes with Marginalia. One line uses it.

## What a user writes

From simple to complex. Each example is a complete file that lies directly in `.marginalia.d`. Only such files describe the site. Files in a
folder below it, such as `.marginalia.d/lib/`, are there for `import`, and may export anything.

**All of it.**

```js
import docmgr from "marginalia/docmgr";
export default s => s.use(docmgr());
```

`marginalia/docmgr` is inside of the program, and not a file of the repository. `.use(…)` exists already: it takes functions that
describe a part of the site.

**Only some parts.** Each part of the pack has a name.

```js
import docmgr from "marginalia/docmgr";
export default s => s.use(docmgr.cards, docmgr.diary);
```

**With something of your own.** What the repository says itself takes the place of what the pack says with the same word. Here the tickets have
folders by topic, and everything else is from the pack:

```js
import { by } from "marginalia";
import docmgr from "marginalia/docmgr";
export default s => s
  .use(docmgr())
  .tickets(t => t.folders(by.topic));
```

It makes no difference which of the two comes first, or whether they stand in two files.

**A pack of your own.** It is a file of the repository. If several repositories want it, each has a copy, or git brings it there as a submodule.

```js
// .marginalia.d/lib/house.js
import { pack } from "marginalia";
export default pack("house", p => p
  .part("links", "RFCs open at their editor", s => s.link("rfc", l => l
    .match(/\bRFC ?(\d+)\b/)
    .to(m => "https://www.rfc-editor.org/rfc/rfc" + m[1])))
  .part("words", "our glossary", s => s.glossary("docs/glossary.yaml")));
```

`part` takes a name, a sentence about it, and a function that gets the site. Another file says `s.use(house.links)` for one part, or `s.use(house())` for
all of them. The built-in pack is made in the same way, with the same words.

**To change the pack itself**, copy it:

```text
marginalia pack copy docmgr
```

This writes the files of the pack to `.marginalia.d/docmgr/`. Then `import docmgr from "./docmgr/index.js"` uses the copy. It does not change any more when
Marginalia is updated.

**Nothing at all.** A repository that has tickets and no script uses the pack by itself. So `marginalia serve` shows tickets well in a repository that
nobody has prepared. Who does not want it writes one line in `.marginalia.yaml`, the file for settings without a script:

```yaml
packs: []
```

The list has names of built-in packs. `packs: [docmgr]` is what a repository with tickets has without this line. Another name is an error. A script does not
read this file, so there the pack has to be named with `.use(…)`.

## The two layers

What a script says is kept in a **node**, a plain object: `{ tickets: {…}, pages: […], cards: […] }`. At the end, `described` in
`pkg/script/grammar.js` checks it and gives it to Go. Today, all files write into one node. Some words can be said only once. If two
files say `.tickets(…)`, that is a mistake, because otherwise the order of the files would decide.

With packs, this rule would make the third example a mistake. So each pack writes into a node of its own, which lies **below** that of
the repository. `.use(docmgr())` calls the functions of the pack with a site whose words go to the lower node. When all files have
spoken, `whole(site)` makes one node from them:

| Word | The repository has it, too | Only the pack has it | Two packs have it, and the repository has not |
|---|---|---|---|
| `tickets`, `lead`, `source` and others that are said once | the one of the repository counts, as a whole | the one of the pack | a mistake |
| `page`, `link`, `view`, `search`, `collection`, which have names | one with the same name counts, as a whole; for a page also one with the same address | added after those of the repository | with the same name a mistake, otherwise both |
| `card`, and the rules in `sidebar`, of which the first that fits is used | its rules come first | after them | both, in the order in which the packs are used |

"As a whole" means that nothing is mixed inside of a word. A repository that says `.tickets(t => t.order("name"))` loses the folders of the pack. Mixing
would need a rule for each inner word, and nobody could say what comes out without trying it.

An example. The repository has a card for tickets about security, and uses the pack:

```js
export default s => s
  .use(docmgr())
  .card("ticket", c => c
    .where(t => t.topics.includes("security"))
    .text(t => `**${t.title}**: ask before you change it.`));
```

The list of cards is then: this one, and after it those of the pack. For a ticket about security the first one fits. For
all others, Marginalia goes on and finds the card of the pack.

Two packs are not above or below each other, so nothing could decide between them. As with other mistakes in a description, the script does not
load then. The message names both packs, and says what can be done: say it yourself, or use only some parts.

A pack can use another one. Then the other one lies below it.

`marginalia config` shows what has happened:

```text
pack docmgr   tickets, links, cards, diary, files, now
              .tickets(…) at .marginalia.d/30-tickets.js:3 takes the place of its own
```

In a repository without a script it says:

```text
pack docmgr   tickets, links, cards, diary, files, now
              because there are tickets and no script. Without it: packs: [] in .marginalia.yaml
```

## The pack for docmgr

It uses only the public words. Whatever it does, a repository can do, too, and change after copying it.

| Part | What it does |
|---|---|
| `tickets` | folders by day, the newest first, each with the titles of its tickets. If there are more than 30 tickets, folders by month stand around them |
| `links` | the ID of a ticket in a text opens the ticket. `GOJA-036` also finds `GOJA-036-MOVE-JS`. An ID without a ticket stays a word |
| `cards` | a card for a ticket: title, summary, status, tasks, topics. Cards for its texts: open tasks, the last change, or for a guide its summary, what it is for and its chapters |
| `diary` | diaries begin with the newest step, and the others are closed. Their card has the last step |
| `files` | the list of files at the left shows titles in place of names |
| `now` | a page "Now": tickets with open tasks, and active ones where nothing is left to do |

The texts were written by many people and programs over years. So each rule has to expect that a field is missing or has another form:
`RelatedFiles` can be a list of `{ Path, Note }`, a list of texts, or nothing, and a path in it can begin with `repo://`, with `/` or with `../`.
A path becomes a link only if it can lead somewhere.

## How it works inside

**Loading.** `require` in `pkg/script/load.go` gives `marginalia` itself, or files of the repository. A name `marginalia/…` is now looked up among the
built-in packs, too. Their files are inside of the program (`go:embed`, folder `pkg/script/packs/`). In the runtime they have
absolute paths, such as `/marginalia/docmgr/cards.js`. All files of the repository have relative ones there, such as `.marginalia.d/lib/house.js`, so the two
cannot be confused. A script can load a pack by its name only, and not one of its files. A file of a built-in pack can load its neighbours and `marginalia`,
and nothing from the repository. A copied pack is a part of the repository, and can load what any script can.

**Marking.** `.use(…)` has to know that something is from a pack. `pack(…)` gives a function that has each part as a field. When it is called, it gives itself. A
`WeakMap` in the grammar says for the function that it stands for all parts, and for each field that it stands for this one. Everything else in a pack,
such as `docmgr.card`, is a mistake with "Did you mean". For each site and pack, the grammar keeps the parts that were used. A part that is used twice
counts once, so `docmgr()` in one file and `docmgr.cards` in another are no mistake.

**Without a script.** `origin.load` in `pkg/script/origin.go` gives no rules today if there is no script. Now it reads the settings as before, and
decides which packs count:

```text
settings = .marginalia.yaml, or the usual ones
packs    = settings.packs, if it is written there
         | [docmgr], if there is a ticket
         | []
if packs is empty: no rules, as today
else: a runtime that runs  s => s.use(each pack)
      its rules count, its settings do not: those are in the file
```

A ticket is there if `ttmp/<date>/<folder>/index.md` exists with a line `Ticket:` at its top. The search stops at the first ticket.

**Mistakes.** A mistake in a rule of a pack looks like any other: the page shows the message, with the place `marginalia/docmgr/cards.js:12`. The
other rules still count.

**While the server runs.** Settings are what `.marginalia.yaml` can say, too, such as collections. Much is made from them at the start. Rules can change
at any time.

| What happens | What follows |
|---|---|
| a script appears, and has only rules | it takes the place of the automatic pack at once |
| a script appears, and has settings, or there is `.marginalia.yaml` beside it | the page shows a message, and the rules from before still count |
| the script goes away, and had only rules | the automatic pack counts at once, if there are tickets |
| the script goes away, and had settings | the page says that the script is gone, and that Marginalia has to be started again |
| `.marginalia.yaml` changes | nothing until the next start, as today |

## Decisions

**Scripts and not Go.** Marginalia could show all tickets like this without any script. But then a repository could only switch it on and off. With a pack,
each rule can be read, replaced and copied.

**No pack from the network.** `marginalia/…` has only what is in the program. A script runs as soon as somebody starts Marginalia in a
repository, so it must not load code from elsewhere. Own packs are files of the repository.

**On by itself.** Most repositories with tickets have no settings for Marginalia, and nobody would look for a pack there. The price is that a page "Now"
appears that nobody has asked for. `marginalia config` says why it is there, and how to switch it off.

**The pack sets no collections.** A collection decides which texts are checked and where they are listed. That stays with the repository.

## Steps

1. `pack` in the grammar, the lower node, `whole`, with tests that use packs of their own.
2. Built-in packs: loading, places in messages, `marginalia pack list` and `pack copy`, types.
3. The parts for docmgr, tested with a small repository, and tried with all repositories on this computer that have tickets.
4. Use without a script, `packs` in YAML, the line in `marginalia config`.
5. Help page, browser test, README.

Each step has its own commit, and after each, all tests pass.

## Tests

- Grammar: each line of the table above, in both orders of the files; two packs that say the same; a part that is used twice.
- Loading: a pack cannot load a file of the repository; a mistake in a pack names its file; an unknown part gets "Did you mean".
- Copy: a repository with a copied pack has the same rules and settings as with the built-in one. Only the places in messages are others.
- Without a script: with tickets, without them, with `packs: []`, and a script that comes later.
- docmgr: each card, the diary, the labels and the links; texts with missing or odd fields.
