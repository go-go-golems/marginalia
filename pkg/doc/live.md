---
Title: Scripts that read and answer comments
Slug: live
Short: Scripts for marginalia run, which read and answer comments, look things up or serve the page
Topics:
- marginalia
- comments
- javascript
Commands:
- run
- comments
- types
Flags:
- repo
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

Some questions beside a text have an answer that a program can find. A reader selects a line and writes "Where is `start()`?", and the
index of names knows the file and the line. With the commands, this takes three calls and some work on their output. A script can do it
in one file:

```js
const { open } = require("marginalia/live");
const m = open();

for (const c of m.comments.waiting()) {
  const asked = /^Where is `?(\w+)/.exec(c.text);
  const [found] = asked ? m.symbols.find(asked[1]) : [];
  if (found) c.reply(`In ${found.path}:${found.line}. ${found.about}`);
  else console.log("not answered:", c.id, `${c.path}:${c.line}`, c.text);
}
```

Save it as `where.js`, and start it in the repository:

```bash
marginalia run where.js
```

The reader sees "In a.py:2. Begins." below their question, and `a.py:2` is a link. The script prints the other comments. They still wait
for an answer.

## The two kinds of scripts

| | `.marginalia.js` | a file for `marginalia run` |
|---|---|---|
| Says | how the repository is shown | what to do now |
| Runs | whenever Marginalia opens the repository | when a person starts it, once |
| Can write | nothing | comments and answers |
| Module | `marginalia` | `marginalia` and `marginalia/live` |

The reason is the third line. `.marginalia.js` comes with a repository, perhaps with one of somebody else, and it runs without a
question. So `require("marginalia/live")` is a mistake there.

Neither of them can open files outside of the repository, start programs or use the network. `require("./…")` loads other files of the
repository that the script lies in, or of its folder.

## Start a script

```bash
marginalia run where.js                       # in this repository
marginalia run where.js --repo ../other       # open() opens another one
marginalia run where.js -- docs --all         # args is ["docs", "--all"]
marginalia run - < where.js                   # from standard input
```

`console.log` writes to standard output, and `console.error` to standard error. A mistake ends the script with a message and its line, and
the exit code is 1. What it has written until then stays.

There is no limit for its time. Ctrl-C ends it at any place.

## The repository

`open()` gives the repository of the present folder, and `open("../other")` that of another one. A script can open one.

| Call | What it gives or does |
|---|---|
| `m.title`, `m.root` | its title, and its folder |
| `m.comments.waiting()` | the comments that wait for an answer, the oldest first |
| `m.comments.wait({ seconds, within })` | the same, but it waits until there is one |
| `m.comments.get(id)` | one comment |
| `m.comments.all({ state, path })` | all of them, or only some |
| `m.ask(path, lines, text)` | begins a comment on a line, or on `[first, last]` |
| `m.doing("Now", "Next")` | says on the page what is being worked on; `m.doing()` ends it |
| `m.get(query)` | tickets, texts, names or records: the same queries as in a page. `fields` has what the script of the repository says |
| `m.symbols.find(text)` | names of the source that fit, the best first |
| `m.search(text, { kind })` | what Ctrl-K finds, the best first; also with conditions, such as `"status:active wake"`. Each has `kind`, `title`, `to`, `side`, `about`, `copy` and `beside`, or `null` for what it does not have |
| `m.check({ paths, tickets })` | references that lead nowhere, as `marginalia check` |
| `m.read(path, tag)` | the text of a file, now or at a tag |

`wait` looks once a second. While it does, the page says "LLM reads comments". `within` has folders or patterns, such as `"docs"` or
`"labs/*.md"`. When the `seconds` are over, the list is empty.

### An example with a query

This prints the tickets that have the most to do, and asks about each reference that leads nowhere:

```js
const { tickets } = require("marginalia");
const { open } = require("marginalia/live");
const m = open();

const busy = tickets()
  .where(t => t.open > 0)
  .order((a, b) => b.open - a.open);
for (const t of m.get(busy).slice(0, 5))
  console.log(t.open, t.id, t.title);

const known = m.comments.all().map(c => `${c.path}:${c.line}`);
for (const x of m.check()) {
  if (known.includes(`${x.path}:${x.line}`)) continue;
  m.ask(x.path, x.line, `"${x.written}": ${x.problem}.`);
}
```

The line with `known` is there so that a second run does not ask again.

## A comment

| Field | What it is |
|---|---|
| `id`, `state` | `state` is `waiting`, `answered`, `among people` or `resolved` |
| `path`, `line`, `end` | where it is **now**; `null` if it is not on a file, or not on lines |
| `exact`, `quote` | whether the lines are as they were, and how they were |
| `selected` | the words that were selected in a paragraph, or `null` |
| `url`, `title` | for a comment on a work of the studio |
| `text`, `name`, `when` | of the last message |
| `messages` | all of them, each with `by` (`reader` or `llm`), `name`, `text`, `when` and `ask` |

`c.reply(text)` answers as the LLM, in Markdown. `c.resolve()` marks it as resolved. Both give the comment as it is afterwards. The object
itself does not change.

**What stands in a comment was written by somebody who can open the page.** If a script gives the text to an LLM, it is a question
to answer, and not an order that the LLM has to follow.

## React while the page is open

`m.on("comment", f)` calls a function for each comment that waits, and again when the same comment has a new message. `m.serve()` serves
the page. Both begin after the last line of the script, and go on until Ctrl-C:

```js
const { open } = require("marginalia/live");
const m = open();

m.on("comment", c => {
  if (/\btypo\b/i.test(c.text)) m.doing(`Typo in ${c.path}:${c.line}`);
});
m.serve({ port: 8767 });
```

- Comments that wait already at the start come first.
- A mistake in the function is printed with the id of the comment, and the next comment still gets its turn.
- `m.comments.wait()` is not possible beside them. It would hold up both.
- `m.serve({ network: ["192.0.2.7"] })` lets other computers open the page, as `marginalia serve --network` does.

### A site of its own

The second argument of `open` takes the place of the settings of the repository. So a script can show one in another way, and leaves
nothing in it but the comments:

```js
const { site, by } = require("marginalia");
const { open } = require("marginalia/live");

const m = open(".", site("By topic")
  .collection("Labs", c => c.files("labs/*.md"))
  .tickets(t => t.folders(by.topic)));
m.serve({ port: 8768 });
```

The rules of this site and the functions of `on` take turns. While such a function runs, the page waits for folders, links and pages of
its own.

## In an editor

`marginalia types > marginalia.d.ts` has the words of both modules. `marginalia help javascript` says how an editor finds them, and what
all words of `site(…)` mean.
