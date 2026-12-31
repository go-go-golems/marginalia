---
Title: 'A JavaScript API for Marginalia: guide to design and implementation'
Ticket: MARG-JS
Status: active
Topics:
    - marginalia
    - go
    - javascript
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/config/config.go
      Note: settings that a script produces, too
    - Path: repo://pkg/doc/javascript.md
      Note: help page for scripts
    - Path: repo://pkg/project/project.go
      Note: tickets and texts that become entries
    - Path: repo://pkg/script/grammar.js
      Note: words that exist today
    - Path: repo://pkg/server/read.go
      Note: answers that get folders, links and views
    - Path: repo://ttmp/2026/12/31/MARG-JS--configure-and-run-marginalia-with-javascript/scripts/spike/grammar.js
      Note: grammar and builders of the spike
    - Path: repo://ttmp/2026/12/31/MARG-JS--configure-and-run-marginalia-with-javascript/scripts/spike/run.js
      Note: folders, pages, links, cards and views of the spike
    - Path: repo://web/src/shell/Card.tsx
      Note: card of a symbol today
    - Path: repo://web/src/text/links.ts
      Note: finds links in a text
ExternalSources: []
Summary: 'How a repository can describe folders, pages, links, cards and documents in JavaScript, and how a script can answer comments: explained for a newcomer, with examples that ran'
LastUpdated: 2026-12-31T11:01:19.960510431-05:00
WhatFor: ""
WhenToUse: ""
---

# A JavaScript API for Marginalia: guide to design and implementation

## What will work at the end

The repository go-go-goja has 149 tickets. Marginalia shows them today as one list with 149 lines.
compiler-toolkit has 263. With a file `.marginalia.js` at the top of the repository, its owner says how the
list is divided:

```js
const { site, by } = require("marginalia");

module.exports = site("go-go-goja").tickets(t =>
  t.folders(by.year)
   .folders(by.month, f => f.order("newest").title(m => MONTHS[m - 1]))
   .folders(by.prefix, f => f.above(20).order("size")));

const MONTHS = ["January", "February", "March", "April", "May", "June", "July",
  "August", "September", "October", "November", "December"];
```

The page then has these folders, and each has an address of its own:

```text
2026                           149  /tickets/2026
  July                           7  /tickets/2026/07
  June                          47  /tickets/2026/06
    XGOJA                       33  /tickets/2026/06/XGOJA
    GOJA                        11  /tickets/2026/06/GOJA
    xgoja                        1  /tickets/2026/06/xgoja
    BUMP                         1  /tickets/2026/06/BUMP
    Other                        1  /tickets/2026/06/-
  May                           17  /tickets/2026/05
  April                         28  /tickets/2026/04
    GOJA                        27  /tickets/2026/04/GOJA
    EVT                          1  /tickets/2026/04/EVT
  ...
```

This output is not invented. A small program for this ticket, the *spike*, ran the file above on the real
tickets (see [Measurements](#measurements)).

The same file can also

- make index pages, such as "Security", "Recent work with a slider for the number", or an index of all words
  in titles;
- say which words in a text become links, and where they lead: `GOJA-068` to a ticket, `RFC 9110` to the
  standard;
- decide which of several functions with the same name a text means;
- say what appears when the pointer rests on a link to a ticket, a text, a file or a symbol: replace it, or
  add to it;
- say how a kind of document is shown, for example diaries with the newest step first and the others closed;
- say how a file is named in the list at the left, for example with its title instead of its file name;
- contain everything that `.marginalia.yaml` can say today.

If one file becomes too long, a folder `.marginalia.d` takes its place. It holds several files, and they can
import each other (see [Several files](#several-files)).

A second part of the API is for programs and agents that *do* something while Marginalia is in use. It answers
comments, begins new ones, looks up names and starts the server:

```js
const { open } = require("marginalia/live");
const m = open();

for (const c of m.comments.wait())
  if (c.line === 2) c.reply("The value 0 says that nothing failed.");
```

```text
$ marginalia run triage.js
```

## Scope

This document explains the parts of Marginalia that the work touches, then the design, then the steps of the
implementation. It is written for somebody who knows Go and JavaScript, but has seen neither Marginalia nor
go-go-goja. **Steps 1 to 4 of the [Implementation steps](#implementation-steps) are in Marginalia since 31
December 2026:** a script in place of the YAML file, and folders. `marginalia help javascript` explains what
exists. Everything else is a design. For it there is the spike in `scripts/` of this ticket: about 1,100 lines
that run the examples of this guide. [What was built differently](#what-was-built-differently) lists where the
code and this design part.

Each statement about the present code was read in Marginalia at commit `c83e154`. Numbers were measured on 31
December 2026 on one desktop computer. Where something is a proposal or a guess, the text says so.

One word of the request needs an interpretation. "Subdirectories for tickets" can mean two things:

- **Folders on the page.** The files stay where they are, and the page groups them. This is what the guide
  designs.
- **Folders on the disk.** These are made by `docmgr`, before Marginalia sees the files. It has an option for
  them already: `docmgr ticket create-ticket --path-template "{{YYYY}}/{{MM}}/{{DD}}/{{TICKET}}--{{SLUG}}"`.
  Marginalia finds a ticket in every folder below `ttmp/` whose name begins with a digit, however deep it
  lies.

I chose the first one, because one ticket can then be in several folders, a new division moves no files, and
no link breaks. If the second one was meant, the change belongs in docmgr.

## Terms

| Term | Meaning here |
|---|---|
| **Text** | A Markdown or HTML file that Marginalia shows for reading. |
| **Collection** | A set of texts that belong together, such as "Reports". It is defined by patterns for file names. |
| **Ticket** | A folder below `ttmp/` with an `index.md` that has a line `Ticket:`. docmgr makes them. |
| **Entry** | One thing in a list: a ticket, a text of a collection, or a symbol. |
| **Symbol** | A definition in the source, such as the function `getFile`. Marginalia's Go code calls it a *name*. |
| **Folder** | A group of entries on the page, with a title and an address. It is not a directory. |
| **Script** | The file `.marginalia.js`, or all files in the folder `.marginalia.d` together. |
| **Part** | One file that lies directly in `.marginalia.d`. |
| **Builder** | An object whose methods describe something and give the builder back: `f.above(20).order("size")`. |
| **IR** | Intermediate representation: the plain data that the builders produce. Go reads it. |
| **Query** | A description of a list of entries, such as `tickets().newest().take(3)`. |
| **Block** | A part of a page or a card: some text, a list, a table. |
| **Rule** | A function of the script that Marginalia calls later, such as the one that gives the month of a ticket. |
| **Runtime** | One JavaScript interpreter with its variables. |
| **Host** | The Go program around it, here `marginalia`. |

## Marginalia today

### From a request to a page

Marginalia is one Go program. `marginalia serve` starts an HTTP server on the user's computer and serves a
page made with React. The page asks for JSON and draws everything itself. Every address except those below
`/api/` gets the same `index.html` (`index` in `pkg/server/server.go:336`). The page's own code then decides
what the address means (`parse` in `web/src/navigation/address.ts`).

```text
 the repository                    marginalia serve                    browser
 ──────────────                    ────────────────                    ───────
 .marginalia.yaml ───────────────> pkg/config    Config ─┐
                                                         │
 *.md, *.html ──┐                  pkg/project   Work ───┤
 ttmp/.../*.md ─┼──> pkg/repo ───>  texts, tickets       ├─> pkg/server ──> page
 *.go, *.c, … ──┘    files,        pkg/names     Index ──┤    GET /api/...   web/src
                     stamps         symbols, uses        │
 .marginalia/                                            │
   comments.db <─────────────────> pkg/comments  Store ──┘
                                        ^
                                        └── marginalia comments wait, reply, ask
```

Take the address `/tickets` as an example. It needs these steps:

1. `parse` finds `/tickets` in its table `PLAIN` and gives `{ kind: 'plain', page: '/tickets' }`.
2. `WorkView` in `web/src/views/PageViews.tsx` asks `GET /api/work`.
3. `getWork` in `pkg/server/read.go:281` calls `Project.Work()`.
4. `Work()` in `pkg/project/project.go:53` reads all collections and tickets, or gives the result of the last
   time.
5. `Tickets` in `web/src/pages/work.tsx:173` draws one row for each ticket. There is no grouping in it:

```tsx
export const Tickets = ({ d }: { d: Work }) => (
  <Page>
    <h1>Tickets</h1>
    {d.tickets.map(t => (
      <TicketRow key={t.id} t={t} />
    ))}
  </Page>
);
```

### Settings

`config.Load(root)` in `pkg/config/config.go` reads `.marginalia.yaml` into a structure `Config`. It refuses
unknown keys, fills in defaults, gives each collection an address, and checks the values. The file may be
missing. The only caller outside of tests is `common.Config` in `cmd/marginalia/cmds/common/common.go:47`. All
commands go through it, so this is the one place where a second kind of settings file has to be connected.

The settings may name programs, for example `scip-typescript`, which finds the symbols in TypeScript. Such a
program runs only after `marginalia names allow`. This permission is a file in the *user's* folder with a hash
of what the repository wants to run (`pkg/config/allow.go`). The reason is that somebody can clone a foreign
repository and start Marginalia in it. Reading its texts must not run its programs.

### Tickets and texts

`Project.tickets()` looks for files that fit `^ttmp/\d.*/index\.md$`. For each, it reads the block between the
two `---` lines (`readFront` in `pkg/project/front.go`), the list of files, the tasks and the steps of the
diary. Two things that folders need are missing in the result:

- **The date.** It is only in the path: `ttmp/2026/06/14/XGOJA-018--…`.
- **The topics.** `readFront` keeps lines such as `Title: …` and lists of small records, but drops plain list
  items such as `- security`.

A third fact matters for addresses. **The name of a ticket is not unique.** go-go-goja has three tickets with
the name `GOJA-053`. Only `Base`, the folder on the disk, identifies a ticket.

### Links in a text

A text says "see `pkg/server/read.go:179`" or "`getFile()` answers it", without any Markdown link. Marginalia
makes links from both. The work is divided:

- The **server** knows the symbols. With each text it sends `meaning`: for each word of the text that is the
  name of a symbol, which symbol that is (`Index.Meaning` in `pkg/names/index.go:500`).
- The **browser** finds the places. `refs()` in `web/src/text/links.ts:58` searches a piece of text for file
  names, for words with an entry in `meaning`, and for words of the glossary.
- The command **`marginalia check`** finds references that lead nowhere. It uses the same rules, written a
  second time in Go (`pkg/links`, `pkg/check`). Both read the same test cases in
  `web/src/text/references.json`.

If several symbols have the name that a word has, `Meaning` takes the first of the best kind: a function
before a variable, for example. It leaves out folders that the settings call `apart`. A repository cannot
influence the choice in any other way.

### Cards and the frame of a document

When the pointer rests for 550 ms on a symbol or on a word of the glossary, a *card* appears: `usePointer` in
`web/src/shell/pointer.ts` notices it, and `web/src/shell/Card.tsx` draws it. For a symbol, it asks `GET
/api/name` and shows the kind, the comment, the code, and lists such as "Called by" (`NameDetails` in
`web/src/pages/NamePage.tsx`). **Links to a ticket, a text, a file or a commit have no card.** The function
`showCard` returns if a link has neither `data-id` nor `data-reg`.

A document is drawn by `web/src/views/DocumentView.tsx`. It divides the text into blocks, each with its first
and last line. Comments are attached to these lines. Above the text stands `Origin`: the ticket, the kind of
document and the date, or the commit of a report. What `Origin` shows is fixed in the code. Headings can be
closed already, by hand.

### Changes and caches

While a page is open, the server computes, at most every 400 ms, a *stamp* of all files: a text that is
another one as soon as any file has changed (`StampAll` in `pkg/repo/repo.go:224`). `repo.OnChange[V]` keeps
one result as long as the stamp stays the same. `Work()` is kept that way.

`OnChange.Get` holds a lock while it computes. This has a consequence for our design. If a rule ran inside of
the computation of `Work()` and asked for `Work()` itself, it would wait for its own lock forever. **Rules
therefore run after `Work()` is finished, and get their data as arguments.**

### What YAML cannot say

A setting in YAML is a value. "The month is characters 5 to 7 of the date" is a computation. One could invent
a key `by: month`, and then `by: prefix`, and then `above: 20`, and would end with a small language inside
YAML, without variables or error messages. Two existing settings already stand at this border: `one: Lab`
takes the text "Lab 2: " off the beginning of titles, and `names` brings programs of its own. The request asks
for real functions, so the settings need a real language.

## goja and go-go-goja

### An interpreter as a library

**goja** is a JavaScript interpreter written in Go. It is a library: `goja.New()` gives a runtime,
`vm.RunString("1 + 1")` gives a value. There is no Node.js, no browser, and no second process. A new runtime
contains only the language: `Map`, `RegExp`, `JSON`, `Proxy`. It has no files, no network and no timers,
because these are not part of JavaScript. Whoever embeds goja decides what is added.

This is why goja fits here. A script in a bare runtime can compute, and nothing else.

A Go function becomes a JavaScript function with `vm.Set("add", func(a, b int) int { return a + b })`. In the
other direction, `goja.AssertFunction(v)` turns a JavaScript value into something that Go can call. When
JavaScript throws an exception, Go gets an `error` with the place: `at 03-unknown-field.js:4`.

### One goroutine for each runtime

A goja runtime may be used by one goroutine at a time. An HTTP server answers every request in a goroutine of
its own. Two requests that call into the same runtime would damage it.

**go-go-goja** solves this and some other tasks around goja. Its package `pkg/engine` makes a runtime together
with an *owner*: one goroutine that alone touches the runtime. Others hand their work over and wait:

```go
v, err := rt.Owner.Call(ctx, "folders",
	func(ctx context.Context, vm *goja.Runtime) (any, error) {
		return vm.RunString("1 + 1") // runs in the owner's goroutine
	})
```

`Call` is in `pkg/runtimeowner/runner.go` of go-go-goja. One property is easy to overlook: when `ctx` ends,
`Call` returns with an error, **but the JavaScript goes on**. To stop it, somebody has to call
`vm.Interrupt(reason)`, which is one of the few methods that another goroutine may use.

### Modules

`require("marginalia")` is how a script gets our functions. Node.js has made this form common, and the package
`goja_nodejs/require` implements it. A *native module* is a name and a Go function that fills the object
`exports`:

```go
engine.NativeModuleRegistrar{
	ModuleName: "marginalia",
	Loader: func(vm *goja.Runtime, module *goja.Object) {
		exports := module.Get("exports").(*goja.Object)
		_ = exports.Set("site", …)
	},
}
```

go-go-goja has modules for files, programs, databases and HTTP. Its engine offers some of them by default. Our
script must not get them, so all defaults are switched off. Only `console.log` comes back, with a function of
ours that writes to Marginalia's log:

```go
f, err := engine.NewRuntimeFactoryBuilder(
	engine.WithImplicitDefaultRegistryModules(false),
	engine.WithDataOnlyDefaultRegistryModules(false),
	engine.WithoutDefaultGlobals(engine.DefaultGlobals()...),
	engine.WithRequireOptions(require.WithLoader(ownFiles)),
).WithModules(registrar).Build()
rt, err := f.NewRuntime()
```

`WithoutDefaultGlobals` is in no released version of go-go-goja yet, only on its branch `main`. The spike uses
`v0.10.8-0.20261108231830-9d7ede7027c7`.

### Proxy

A `Proxy` is an object whose every access goes through a function. The builders use it for one purpose, good
messages. When a script writes `t.folder(…)` instead of `t.folders(…)`, plain JavaScript says "Object has no
member 'folder'". With a Proxy, our function gets the word `"folder"` and can answer:

```text
Misuse: .tickets() has no "folder". Did you mean "folders"?
  It has: doc, folders, order, where, use
  at 01-unknown-word.js:4
```

### Limits of the interpreter

These were tried with the version named above (`scripts/facts/main.go`).

| Subject | Result |
|---|---|
| `Proxy`, `WeakMap`, named groups, lookbehind, `async` functions, `Object.groupBy` | work |
| `import` and `export` | syntax error in goja; a translator turns them into `require` and `exports` before, see [Several files](#several-files) |
| `async function*` | "Async generators are not supported yet" |
| `Intl`, `structuredClone` | do not exist |
| an endless loop, `Interrupt` after 200 ms | stopped after 200 ms |
| `/^(a+)+$/` on 24 letters and a `b`, `Interrupt` after 200 ms | **stopped after 1.9 s** |
| the same on 28 letters, with `regexp2.DefaultMatchTimeout` | stopped after 300 ms |
| memory | no setting for a limit (searched for in the source) |

The second line about time surprised me. goja looks for an interrupt between two instructions of its own, and
one search with a regular expression is a single instruction. The time of this pattern grows four times with
every two letters: 0.12 s for 20, 0.47 s for 22, 1.9 s for 24. With 28 letters it was 29 s.

The third line is the remedy. goja searches with the library `regexp2`, which has a time limit of its own: the
variable `regexp2.DefaultMatchTimeout`, "forever" by default. goja does not set it, and its documentation does
not mention it. With 200 ms, the search ends with a `RangeError`, and after it the interrupt works. **Both
limits together stop everything that only takes time.**

## Requirements for the API

The request brings these guidelines, word for word:

```text
Create a JS API based on a fluent builder pattern around a core grammar of
composable components that can be customized with lambdas (that can be run at
build time, but also at runtime depending on the component / grammar), with an
IR / DAG pattern, or a more direct one (say, mutations) if used for runtime
stuff like an agent interacting with the environment. You don't need to build
your own parser or interpreter, JS even if not sandboxed is fine. The JS can
define parameters (sliders, etc...). Implementation can use proxy objects to
return better diagnostics when the API is used improperly. You can use
"fragments" to extend individual components methods / attributes.
Output only examples, from simple to complex, on how to manage this.

Also allow  different objects / constructs to take a doc() method with object
doc({}) or doc(x => ...) in order to have dynamic docs, to do rich doc /
highlights / autocomplete / etc...
```

| Guideline | Where in this design |
|---|---|
| fluent builders, a grammar of components | `site`, `collection`, `tickets`, `folder`, `page`, `link`, `card`, `view`, `sidebar`, `source`, `names`, `param` |
| lambdas at build time and at run time | [When a function runs](#when-a-function-runs) |
| IR / DAG | [The data between script and program](#the-data-between-script-and-program), queries |
| direct, with mutations | the module `marginalia/live` |
| parameters | `param`, example 8 |
| proxies for diagnostics | [Messages for mistakes](#messages-for-mistakes) |
| fragments | `fragment` and `.use`, example 9 |
| `doc()` | example 10, and [Documentation from the grammar](#documentation-from-the-grammar) |

glimmung-os has a public file `js/grammar.js` that follows the same guidelines for another subject. Its form
was the model: one table of words, Proxy builders, functions replaced by numbers in the data. The code is not
shared, because nearly all of it is about that subject.

## Examples from simple to complex

The examples are files in `scripts/examples/` and have run in the spike, except where it says "not run". The
data that came out is real, its arrangement as text is mine. Long outputs are shortened.

### Example 1: a site with two collections

This file says the same as a YAML file would. A component can be described with a function that gets a
builder, or with an object.

```js
const { site } = require("marginalia");

module.exports = site("Glimmung OS")
  .lead("Each lab adds one ability to an operating system.")
  .collection("Labs", c => c
    .files("handbook/[0-9][0-9]-*.md")
    .one("Lab")
    .milestone("lab-")
    .home())
  .collection("Reports", {
    files: ["reports/overview.md", "reports/*.md"],
    about: "What was measured.",
  });
```

### Example 2: tickets by month

```js
const { site, by } = require("marginalia");

module.exports = site("go-go-goja")
  .tickets(t => t.folders(by.month));
```

`by.month` is an ordinary function, `x => x.date.slice(5, 7)`. The object `by` contains the ones that
everybody needs: `year`, `month`, `day`, `status`, `topic`, `prefix`.

### Example 3: several levels

This is the file from the beginning of this guide. Each further `.folders(…)` divides the folders before it.
`.above(20)` divides only folders with more than 20 entries. That is why June and April have folders for
prefixes, and January, with 6 tickets, has none.

### Example 4: folders by topic, with a sentence

A function may give several keys. The ticket is then in several folders. The numbers of the folders add up to
more than 149.

```js
module.exports = site("go-go-goja").tickets(t => t
  .where(x => x.status !== "draft")
  .order("newest")
  .folders(x => x.topics, f => f
    .title(topic => topic[0].toUpperCase() + topic.slice(1))
    .about((topic, some) => {
      const open = some.filter(x => x.status === "active").length;
      return `${open} of ${some.length} are still active.`;
    })
    .order("size")
    .rest("Without a topic")));
```

```text
Goja           92   43 of 92 are still active.
Xgoja          58   27 of 58 are still active.
Architecture   50   25 of 50 are still active.
Tooling        30   13 of 30 are still active.
Go             27   10 of 27 are still active.
```

### Example 5: an index page

`tickets()` is a *query*: a description of a list, not the list. `.where(…)` gives a new query and leaves the
old one as it was. So `security` can be used three times.

```js
const { site, tickets } = require("marginalia");

const security = tickets().where(t => t.topics.includes("security"));

module.exports = site("go-go-goja")
  .page("Security", p => p
    .at("/security")
    .about("What protects a host from the scripts that it runs.")
    .text(c => {
      const all = c.get(security), open = all.filter(t => t.open > 0);
      return `${all.length} tickets, ${open.length} with open tasks.`;
    })
    .section("Newest", s => s.list(security.newest().take(3)))
    .section("Open tasks", s => s.table(
      security.where(t => t.open > 0).newest().take(3),
      { Ticket: t => t.id, Title: t => t.title, Open: t => t.open })));
```

```text
Security
What protects a host from the scripts that it runs.
23 tickets, 13 with open tasks.

Newest
  Integrate merged PR 98 with generalized OIDC …   XGOJA-PR98-INTEGRATION-…
  Resolve origin main merge across generalized …   XGOJA-MAIN-MERGE-…
  Single-node hostauth production hardening        XGOJA-HOSTAUTH-PROD-…

Open tasks
  Ticket                              Title                            Open
  XGOJA-HOSTAUTH-PROD-HARDENING-001   Single-node hostauth …           1
  XGOJA-TINYIDP-PROD-AUTH             Production tiny-idp …            4
  XGOJA-PERSONAL-INBOX-TUTORIAL       Personal Knowledge Inbox …       5
```

### Example 6: words that become links

```js
const { site } = require("marginalia");
const RFC = "https://www.rfc-editor.org/rfc/rfc";

module.exports = site("go-go-goja")
  .link("ticket", l => l
    .match(/\bX?GOJA-\d+\b/)
    .to((m, repo) => repo.ticket(m[0]))
    .hint((m, t) => `${t.title} (${t.status})`)
    .must())
  .link("standard", l => l
    .match(/\bRFC ?(\d{3,5})\b/)
    .to(m => RFC + m[1]))
  .link("pull request", l => l
    .match(/\bPR #(\d+)\b/)
    .to(m => "https://github.com/go-go-golems/go-go-goja/pull/" + m[1]));
```

The text "See GOJA-068 and GOJA-9999, RFC 9110 and RFC9110. PR #106 did it, issue #12 not." gives:

```text
GOJA-068    /ticket/GOJA-068
            Harden replapi runtime lifecycle, session ownership, … (complete)
GOJA-9999   nothing, and because of must(), `marginalia check` reports it
RFC 9110    https://www.rfc-editor.org/rfc/rfc9110
RFC9110     https://www.rfc-editor.org/rfc/rfc9110
PR #106     https://github.com/go-go-golems/go-go-goja/pull/106
```

`#12` is no link, because the pattern asks for `PR` before it.

### Example 7: which symbol a word means

`choose` gets a word, all symbols of that name, and the text around it. It gives one of them, or `null` for no
link. (The spike only reads this file. The function is not called there.)

```js
const ordinary = new Set(["run", "main", "init", "test"]);

module.exports = site("Glimmung OS").source(s => s
  .only("boot", "nucleus")
  .choose((word, all, text) => {
    if (ordinary.has(word)) return null;
    const near = all.find(n => text.includes(n.path.split("/")[0]));
    return near ?? all[0];
  }));
```

### Example 8: a page with a slider

```js
const { site, tickets, param } = require("marginalia");

const many = param("many", p => p.range(5, 50, 5).label("How many"));
const status = param("status", p => p.choice("any", "active", "complete"));

const wanted = tickets()
  .where((t, { params }) =>
    params.status === "any" || t.status === params.status)
  .newest()
  .take(({ params }) => params.many);

module.exports = site("go-go-goja")
  .page("Recent work", p => p
    .at("/recent").param(many).param(status)
    .list(wanted, t => ({ side: `${t.id} · ${t.status}` })));
```

The page shows a slider and a choice above the list. Their values are in the address,
`/recent?many=5&status=active`, so that a link leads to exactly this list.

### Example 9: a fragment

A fragment adds words to components. It can be a file of its own and serve several repositories.

```js
const { site, by, fragment } = require("marginalia");

const dated = fragment("dated", {
  tickets: {
    byDate(t, { months = [] } = {}) {
      t.folders(by.year, f => f.order("newest"))
       .folders(by.month, f => f.order("newest")
         .title(m => months[m - 1] ?? m));
    },
  },
  page: {
    counted(p, query, words) {
      p.text(c => `**${c.get(query).length}** ${words}`);
    },
  },
});

module.exports = site("go-go-goja")
  .use(dated)
  .tickets(t => t.byDate({ months: ["Jan", "Feb", "Mar", "Apr", "May"] }));
```

The words belong to this `site`. A second one in the same runtime does not have them. For something that is
needed only once, `.use(fn)` with a plain function is enough: `t.use(newestFirst)`.

### Example 10: documentation

Every component takes `doc()` with a text, an object, or a function that is asked each time the documentation
is shown.

```js
module.exports = site("go-go-goja")
  .link("ticket", l => l
    .doc({
      text: "The name of a ticket opens its page.",
      example: "GOJA-069",
      see: "docs/tickets.md",
    })
    .match(/\bX?GOJA-\d+\b/)
    .to((m, repo) => repo.ticket(m[0])))
  .page("Security", p => p
    .doc(c => `Made from ${c.get(tickets()).length} tickets.`)
    .at("/security").text("…"));
```

### Example 11: an agent answers comments

The module `marginalia/live` changes things at once. There is no description and no IR.

```js
const { open } = require("marginalia/live");
const m = open();

m.doing("Answer what waits");
for (const c of m.comments.wait()) {
  console.log(`${c.id} ${c.path}:${c.line} ${c.text}`);
  if (c.line === 2) c.reply("The value 0 says that nothing failed.");
}
console.log(m.comments.waiting().length, "left");
m.doing();
```

The spike ran it on a copy of a repository with two waiting comments. The first got its answer:

```text
4e3f6e boot/image.c:2 Question 2
b95469 boot/image.c:3 Question 3
1 left
```

### Example 12: an index of words

This is the index at the end of a book, made from the titles of tickets. The inner function gets the keys of
the outer folders as its second argument.

```js
const small = new Set(["and", "for", "from", "into", "the", "with"]);
const words = t => t.title.toLowerCase().match(/[a-z]{3,}/g)
  ?.filter(w => !small.has(w)) ?? [];
const letter = w => w[0].toUpperCase();

module.exports = site("go-go-goja")
  .page("Index", p => p
    .at("/index")
    .about("Every word in the title of a ticket.")
    .folders(tickets(), t => words(t).map(letter), f => f
      .folders((t, [a]) => words(t).filter(w => letter(w) === a))));
```

```text
473 words
O   object 2, oidc 4, onboarding 1, onto 1, options 1, origin 5, …
V   validating 1, verb 3, verbs 3, visual 1
```

### Example 13: a page about the source

`symbols("pkg/server/*.go")` is a query like `tickets()`. This page about Marginalia itself lists the
functions that answer requests.

```js
const { site, symbols } = require("marginalia");

const handlers = symbols("pkg/server/*.go")
  .where(s => s.kind === "function" && /^(get|post)[A-Z]/.test(s.name))
  .order((a, b) => (a.name < b.name ? -1 : 1));

module.exports = site("Marginalia")
  .page("Handlers", p => p
    .at("/handlers")
    .text(c => `The server has ${c.get(handlers).length} handlers.`)
    .table(handlers, {
      Handler: s => s.name,
      Place: s => `${s.path}:${s.line}`,
    }));
```

```text
The server has 17 handlers.
Handler     Place
getCommit   pkg/server/read.go:274
getConfig   pkg/server/read.go:56
getFile     pkg/server/read.go:179
…
```

### Example 14: cards for tickets and symbols

A card is made of the same blocks as a page. Its functions get the thing that the link leads to. `.own()` is
the place of what Marginalia shows by itself. The first card replaces that, because it does not contain
`.own()`. The second one is for documents that belong to a ticket: it adds two lines about the ticket. The
third one adds a line to symbols of one folder.

```js
const { site, tickets } = require("marginalia");

module.exports = site("go-go-goja")
  .card("ticket", c => c
    .text(t => `**${t.title}**`)
    .facts({
      Status: t => t.status,
      Begun: t => t.date,
      Topics: t => t.topics.join(", "),
      "Open tasks": t => t.open || null,
    })
    .text((t, { get }) => {
      const same = get(tickets()).filter(x => x.date === t.date);
      return `${same.length - 1} other tickets began on this day.`;
    }))
  .card("text", c => c
    .where(d => d.ticket)
    .own()
    .facts({
      Ticket: d => `${d.ticket.id}, ${d.ticket.title}`,
      Status: d => `${d.ticket.status}, ${d.ticket.open} tasks open`,
    }))
  .card("symbol", c => c
    .where(s => s.path.startsWith("pkg/xgoja/"))
    .own()
    .text("Part of xgoja. See `pkg/xgoja/doc.go`."));
```

A link to `GOJA-068` then shows this. The line "Open tasks" is missing, because its function gave `null`.

```text
Harden replapi runtime lifecycle, session ownership, and HTTP safety
Status   complete
Begun    2026-07-15
Topics   goja, repl, replapi, lifecycle, persistent-repl, http, …
1 other tickets began on this day.
```

And a link to the design document of this ticket shows, below what Marginalia tells about any text:

```text
Ticket   GOJA-068, Harden replapi runtime lifecycle, session ownership, …
Status   complete, 0 tasks open
```

### Example 15: how diaries are shown

A `view` belongs to files. It puts something above the text, and says what happens to sections whose title
fits a pattern.

```js
const { site } = require("marginalia");

const commit = /\*\*Commit \(code\):\*\* *(.+)/;

module.exports = site("Marginalia")
  .view("Diary", v => v
    .files("ttmp/**/reference/*diary*.md")
    .head(h => h
      .own()
      .facts({
        Steps: d => d.sections.filter(s => /^Step/.test(s.title)).length,
        Words: d => d.sections.filter(s => s.level === 2)
          .reduce((n, s) => n + s.words, 0),
        Changed: d => d.front.LastUpdated?.slice(0, 10),
      }))
    .section(/^Step \d+/, s => s
      .order("newest")
      .about(x => commit.exec(x.text)?.[1] ?? "no commit")
      .fold((x, all) => x !== all.at(-1)))
    .section(/^(Prompt Context|Technical details)$/, s => s.fold()));
```

For the diary of the ticket MARG-STUDIO in Marginalia, the spike gives:

```text
MARG-STUDIO · reference · 2026-12-30
Steps    8
Words    4332
Changed  2026-12-30

Goal                                                             open
Step 8: Two findings of the review                               open
Step 7: Pull request, and a finding of the scanner               closed
  the commit "Cutouts are opened within their folder"
Step 6: Report for the vault                                     closed
…
Step 1: Guide and its review                                     closed
  no commit
```

In my first version, `order` stood at the view and turned all sections around. "Goal" was then the last one.
It belongs to a pattern: the sections that fit change places among themselves, and all others stay.

### Example 16: a folder of scripts

This is the folder `scripts/examples/16-folder/`:

```text
.marginalia.d/
  10-site.js         gives the site
  20-tickets.js      folders for tickets
  30-security.js     a page
  40-open.js         another page
  lib/months.js      used by 20
  lib/queries.js     used by 30 and 40
```

```js
// 10-site.js
import { site } from "marginalia";

export default site("go-go-goja").lead("JavaScript for programs in Go.");

// 20-tickets.js
import { by } from "marginalia";
import { monthName } from "./lib/months.js";

export default s => s.tickets(t => t
  .folders(by.year)
  .folders(by.month, f => f.order("newest").title(monthName)));

// 30-security.js
import { security } from "./lib/queries.js";

export default s => s.page("Security", p => p
  .at("/security")
  .list(security.newest().take(3)));

// lib/queries.js
import { tickets } from "marginalia";

export const security = tickets().where(t => t.topics.includes("security"));
```

One file gives the site. Each of the others gives a function that gets this site and adds to it. `40-open.js`
imports the same `security` and continues it with `.where(t => t.open > 0)`. In the data, both pages begin
with the same query, as if everything stood in one file.

### Example 17: names in the list of files

The list at the left shows `01-a-javascript-api-for-marginalia-guide-to-design-and-implementation.md` in three
lines. This script shows the title of the document, and its status from the block between the `---` lines:

```js
const { site } = require("marginalia");

module.exports = site("Marginalia")
  .sidebar(b => b
    .file("ttmp/**/{README,index,tasks,changelog}.md", f => f
      .label(d => d.name.replace(".md", "")))
    .file("ttmp/**/*diary*.md", f => f
      .label("Diary")
      .side(d => d.front.LastUpdated?.slice(0, 10)))
    .file("ttmp/**/*.md", f => f
      .label(d => d.title)
      .side(d => d.front.Status)));
```

```text
MARG-INDEX-SCOPE
  design-doc
    Which code is indexed, and what a change costs        active
  reference
    Diary                                             2026-12-29
  README
  changelog
  index
  tasks
```

### Example 18: a server with its own reaction

Both halves together. The script opens the repository with a site of its own, reacts to new comments, and
serves the page. It was a sketch until the last step of the implementation, and runs now.

```js
const { site, by } = require("marginalia");
const { open } = require("marginalia/live");

const m = open(".", site("Shop").tickets(t => t.folders(by.topic)));

m.on("comment", c => {
  if (/\btypo\b/i.test(c.text)) m.doing(`Typo in ${c.path}:${c.line}`);
});
m.serve({ port: 8767 });
```

## Design

### Two modules

| | `marginalia` | `marginalia/live` |
|---|---|---|
| Purpose | describes how a repository is shown | does something now |
| Used in | `.marginalia.js` | a file that the user starts with `marginalia run` |
| Runs | whenever Marginalia opens the repository | once |
| Result | data and rules | comments, answers, a running server |
| Can write | nothing | comments, through the same Go functions as the commands |
| Permission | none needed | the user has started it |

The separation follows from the last line. `.marginalia.js` comes with a repository, perhaps with one of
somebody else. A file for `marginalia run` is started like any program. `require("marginalia/live")` in
`.marginalia.js` therefore fails.

### From the script to the page

```text
 .marginalia.js
      │  1 runs once, when the repository is opened
      v
 builders (grammar.js) ──── a mistake: message with line, Marginalia stops
      │
      │  2 module.exports = site(…)
      v
 IR, plain data                          functions, by number
 { tickets: { folders: [                 fn 0: x => x.date.slice(0, 4)
     { by: "fn 0" },                     fn 1: x => x.date.slice(5, 7)
     { by: "fn 1", title: "fn 2" }]}}    fn 2: m => MONTHS[m - 1]
      │                                       ^
      │  3 pkg/script reads the IR            │ stay in the runtime
      ├──────────────> config.Config          │
      │                as from YAML           │
      v                                       │
 script.Script ── 4 "folders", "page", ───────┘
      ^             "links", "card",     run.js calls them, gives JSON
      │             "view", "choose"
      │
 pkg/server, pkg/check: with each request, or once for each change
```

Step 3 divides the IR into two parts. Title, collections, source folders and programs for names become the
`Config` that the rest of Marginalia knows already. Nothing there has to learn about scripts. Folders, pages,
links, cards, views and `choose` are new, and their functions stay in the runtime.

### Several files

A repository has *one* of these three: `.marginalia.yaml`, `.marginalia.js`, or a folder `.marginalia.d`. The
rules for the folder are:

- **Every `.js` file directly in the folder is a part.** The parts run in the order of their names. A number
  in front, such as `20-`, makes the order visible.
- **Folders below it are for helpers.** `lib/months.js` runs only when a part imports it. The name `lib` has
  no special meaning.
- **A part exports a function that gets the site.** One part may export the site itself, and it does not
  matter which one. If none does, the title is the name of the repository's folder, as with a YAML file
  without `title`.
- **All parts share one runtime.** A file that two parts import runs once, and both get the same objects.

```text
 for each part, by name:   run it, and what it imports   ──> site or function
 the site = the only one that was exported, or site(<name of the folder>)
 for each function, by name:   function(site)
 then as with one file: check, IR
```

The order matters where the order in one file matters: pages in the bar, collections, and the first link or
card that fits. It must not matter by accident. Two calls of `.tickets(…)` *add* levels of folders. In one
file, one sees both. In two files, renaming a file would turn "year, month" into "month, year". Therefore
`tickets`, `source`, `sidebar`, `lead`, `guide` and all other words that say one thing may stand in one part
only:

```text
Misuse: .tickets(…) stands in two files. The other place is
  .marginalia.d/20-tickets.js:3
  at .marginalia.d/40-more.js:2
```

**`import` and `export`.** goja does not know them. go-go-goja has a translator in `pkg/tsscript`, made with
the library esbuild. The loader sends every script through it, also a single `.marginalia.js`. It turns
`import` into `require` and adds a table of the original lines, which goja reads. So messages name the line
that the author wrote. `require` and `module.exports` work as before, and both forms can be mixed between
files.

Only names that begin with `./` or `../` are files. `"marginalia"` is our module, and everything else is a
mistake, also a package such as `lodash`: nobody has installed packages for a `.marginalia.d`.

**What a file does not export.** In JavaScript, a misspelled name from `require` is `undefined`, and the
mistake appears later at another place. What one file gives to another therefore stands behind the same kind
of Proxy as the entries:

```text
Misuse: ./lib/months.js has no "monthNam". Did you mean "monthName"?
  It has: monthName
  at .marginalia.d/10-a.js:4
```

Three details of the loader:

- `require` in goja_nodejs resolves links on the disk before it asks for the file, relative to the folder
  where the program was *started*. The loader replaces this with a plain joining of paths. `os.OpenInRoot`
  then decides whether a link leaves the repository.
- The translator can also put all files into one. I did not use this: its resolver in go-go-goja leaves full
  paths such as `/home/…` to esbuild, which reads them from the disk (tried with a file outside of the
  repository). With one translation for each file, every file passes through our loader.
- Two files that need each other's values while they load fail with "Cannot access a variable before
  initialization" and a place. If they use them only inside of functions, it works.

### The data between script and program

This is the IR of the first example, printed by the spike:

```json
{
  "title": "go-go-goja",
  "tickets": {
    "folders": [
      { "by": "fn 0" },
      { "by": "fn 1", "order": "newest", "title": "fn 2" },
      { "by": "fn 3", "above": 20, "order": "size" }
    ]
  },
  "queries": []
}
```

Why is there data in the middle, and not Go functions that the builders call directly? There are three
reasons:

- **Go can look at it before anything runs.** The page in example 13 needs symbols. Go sees `"from": "symbols
  pkg/server/*.go"` in the queries, looks up only these, and hands them over. A page without such a query
  costs no look at the index.
- **It can be checked and shown.** `marginalia config` lists the folders, pages and links without running a
  rule. A test compares it with an expected file.
- **It can be compared.** When the script changes, Go sees whether only rules are new or also settings that
  need a restart.

Queries form a graph. In example 5, two queries begin with the same one:

```text
 q 0  tickets
  └─ q 1  where fn 0            (security)
      ├─ q 2  newest ── q 3  take 3        "Newest"
      └─ q 4  where fn 2 ── q 5  newest ── q 6  take 3    "Open tasks"
```

The data has them as a list, and `from` names the one before. A page computes each of them at most once,
however many parts use it. For this to be right, a query must never change after it was made. `.where(…)`
gives a new one. The builders for components are different: they do change while the script describes them,
because nobody uses them a second time.

### When a function runs

| Function | Runs | Gets | Gives |
|---|---|---|---|
| `c => c.files(…)`, all that describe | once, while the script is loaded | a builder | nothing |
| `folders(by)` | once for each entry after a change | entry, outer keys | a key, several, or nothing |
| `folder.title`, `.about` | once for each folder after a change | key, entries | text |
| `where`, `order`, `take` of a query | when a page is asked for | entry, context | boolean, number |
| `page.text`, a column, a row | when a page is asked for | context or entry | text or object |
| `link.to`, `.hint` | when a text is asked for, once for each different spelling | match, `repo` | address, entry or `null` |
| the functions of a card | when the pointer rests on a link | thing, context | text or value |
| the functions of a view | when a document is asked for | document or section, context | text, value or boolean |
| `label`, `side` of a file | once for each file that fits, after a change | file | text or nothing |
| `source.choose` | when a text is asked for, once for each word | word, symbols, text | a symbol or `null` |
| `doc(fn)` | when documentation is shown | context | text or object |

The *context* `c` has `params`, the values that the reader has set, `today` as `"2026-12-31"`, and
`get(query)`, which gives the entries of a query.

`folders(by)` and a folder's functions get no context, on purpose. Their result is kept until a file changes.
If one depended on the present day, it would be wrong after midnight. A page is computed for each request, so
there `today` is right.

### What the functions get

A ticket, a text and a symbol are objects with these fields:

| | Fields |
|---|---|
| ticket | `id`, `title`, `status`, `date`, `topics`, `open`, `done`, `about`, `path` |
| text | `path`, `title`, `about`, `date`, `tag`, `words`, `collection`, `ticket`: the ticket whose folder contains it, or `null` |
| symbol | `id`, `name`, `kind`, `path`, `line` |
| file | `path`, `line`, `end`, `text` of these lines |
| document | `path`, `title`, `front`, `ticket`, `sections` |
| file in the list at the left | `path`, `name`, `title`, `front`, `ticket` |
| section | `title`, `level`, `line`, `end`, `text`, `words` |
| place elsewhere, in the card of a link | `written`, `to` |

`open` and `done` are the numbers of tasks. `front` has what stands between the two `---` lines of a document,
under the names that it has there. (The spike has fewer fields.)

Go writes all entries as JSON, and the runtime reads them. goja could also show Go's own structures to the
script without a copy. I tried that. A script can then write `ticket.title = "mine"`, and **Go's own data has
changed**, for every later request. The copy costs 1.6 ms for 149 tickets.

Each copied entry stands behind a Proxy, for a reason that appeared with the first mistake. `x.topic` instead
of `x.topics` gives `undefined` in JavaScript. All 149 tickets would silently land in "Other". With the Proxy:

```text
tickets: a ticket has no "topic". Did you mean "topics"?
  It has: id, title, status, date, topics, open
  at 04-nearly-a-field.js:4
```

My first version made the entries unchangeable with `Object.freeze`, for every object and list in them. For
2,086 tickets, this took more than half of the time for handing over (54 ms, now 20 ms). The Proxy refuses to
write as well, and costs something only when a script looks at an entry.

### Folders

A folder has a key, a title, an address, a number, and either further folders or a list of entries. This is
the algorithm:

```text
split(entries, levels, address, outer):
  if there is no level left:        return the list of entries
  level = first of levels
  if count(entries) <= level.above: return split(entries, other levels, …)
  for each entry:
    keys = the different, non-empty keys of level.by(entry, outer)
    put the entry into the group of each key, or into "rest" without any
  for each group:
    a folder with title(key), about(key, entries), address + "/" + key
    and in it split(group, other levels, …)
  sort the folders; "rest" comes last, whatever the order is
```

Details that are easy to get wrong, and each of them was wrong once in the spike or in its plan:

- **An entry counts once for each folder.** In example 12, a title with the word "object" twice gave this key
  twice, and the ticket stood twice in the folder. The keys go through a `Set`.
- **Addresses keep capital letters.** My first version made small letters of the keys. go-go-goja has tickets
  `XGOJA-018` and `xgoja-jsverbs-…`, and both folders had the address `/tickets/2026/06/xgoja`.
- **A key can contain anything.** It is encoded with `encodeURIComponent`. That leaves `.` and `..` as they
  are, and a browser removes these from an address. These two and `-`, the address of the rest, get a `~` in
  front, and so does every key that begins with `~`.
- **An entry is known by its path, not by its ticket name**, because three tickets are called `GOJA-053`.

`/tickets/2026/06` shows its folders, or its entries if it has none, and above them the way back: Tickets ›
2026 › June. On `/tickets`, folders are closed and show their number. A folder that no longer exists says so
and offers the next one above it.

A collection has folders in the same way, below its own address: `/reports/2026`. The collection with
`.home()` has the address `/`, so its folders stand below `/texts/<name>/`.

### Pages

A page is a list of *blocks*. Go gives them to the browser as data, and React draws them with the parts that
the pages of Marginalia already have (`Page`, `Section`, `Row`, `Line` in `web/src/pages/parts.tsx`):

| Word | Block | Drawn as |
|---|---|---|
| `text(markdown)` | `{ text }` | Markdown, with links as in every text |
| `list(query, row)` | `{ rows: [{ to, title, side, about }] }` | `Row` |
| `table(query, columns)` | `{ head, body }` | a table |
| `folders(query, by, …)` | `{ folders }` | headings with lists |
| `section(title, …)` | `{ section, blocks }` | `Section` |

A script cannot give HTML. Everything passes through the Markdown of Marginalia, which shows `<script>` as
text. So a page of a foreign repository can contain wrong statements, but it cannot run anything in the
browser.

The address of a page must not be one that exists already. `config.go` has the list `taken` for this. Two
pages with one address, or a page and a collection, are a mistake and stop the start.

### Links

This is the most delicate part, because the present links are found in the browser, but the functions of the
script are in the server. The work is divided like this:

1. The server takes the text of a file and searches it with the pattern of each link, **in Go**.
2. For each different spelling that it finds, it calls `to(match, repo)` once, and `hint`.
3. With the file, it sends what came out: `{"RFC 9110": {"to": "https://…"}, "GOJA-068": {"to":
   "/ticket/GOJA-068", "hint": "…"}}`.
4. The browser looks for exactly these spellings in the text, the longest first, and makes the links. It never
   sees a pattern.

```text
 server                                          browser
 text ──Go regexp──> "GOJA-068" ──to()──┐
                     "GOJA-9999" ─to()─ null     refs() searches for the
                     "RFC 9110" ──to()──┤        spellings that it got
                                        v
                     links: { "GOJA-068": …, "RFC 9110": … } ───> <a href=…>
```

The present `meaning` works the same way: the server sends what words mean, the browser finds them.

**Why Go's patterns?** `match` gets a JavaScript regular expression, but only its text and flags go to Go.
There are two reasons. Go's search always ends in time. And Go refuses *lookbehind*, `(?<=PR )#(\d+)`, which
means "`#106`, but only after `PR `". With it, the server would send the spelling `#106`, and the browser
would make a link of every `#106`, also after "issue". Without it, the spelling contains everything that the
decision needs: `PR #106`. Go's own message for lookbehind is misleading: "invalid named capture". The script
loader has to recognise this case and say what to write instead.

Some rules complete this:

- Allowed flags are `i`, `m` and `s`. `g` changes nothing, and others are refused.
- If a spelling begins or ends with a letter, a digit or `_`, the browser accepts it only at the border of a
  word. Otherwise `GOJA-06` would be found in `GOJA-068`.
- `to` may give an address that begins with `/`, `http://` or `https://`, or an entry. Go checks this.
  `javascript:…` never reaches the page.
- The own links come before file names, symbols and the glossary, if both begin at the same place.
- `null` means that this rule makes no link. Others may still make one.
- **The text itself never changes.** A rule cannot replace "RFC 9110" by "HTTP Semantics (RFC 9110)". Comments
  remember lines and selected words. If the page showed other words than the file has, they would lose their
  place. The hint is the place for more information.
- Comments get the same treatment as texts, as `meant` in `pkg/server/read.go:120` does it for symbols today.

`marginalia check` calls the same Go function. For links with `must()`, it reports each spelling that got
`null`:

```text
kind  path          line  written    problem
link  docs/plan.md  12    GOJA-9999  the link "ticket" leads nowhere
```

### Cards

`card(kind, how)` says what appears for a link of this kind. The kinds are `symbol`, `word` (of the glossary),
`file`, `text`, `ticket` and `commit`. Two further names are possible: that of a `view`, for links to such
documents, and that of a `link`, for places on other servers. `card("Diary", …)` is for all diaries,
`card("standard", …)` for the RFCs of example 6.

If several cards fit, one of a view or a link wins over one of a kind. Among the others, the first in the
script whose `where` agrees is used. Two cards are never combined. To see what a link shows, one has to look
at one place only.

`.own()` stands for the content without a script. This one word covers the three wishes:

| Wish | Script |
|---|---|
| configure, override | a card without `.own()` |
| extend below | `.own().text(…)` |
| extend above | `.text(…).own()` |

Today, only symbols and words have a content of their own. The step for cards therefore begins with a simple
content for the other kinds, which also helps repositories without a script:

| Kind | Own content |
|---|---|
| file | the lines that the link names, or the first comment of the file |
| text | title, first paragraph, number of words; for a link to a heading, the beginning of that section |
| ticket | title, status, tasks, first paragraph |
| commit | subject, date, number of files |

How it works:

1. The pointer rests on a link. The browser asks `GET /api/card?address=/ticket/GOJA-068&from=docs/plan.md`.
   If the link comes from a rule, the request also has the rule's name and the spelling.
2. The server finds the thing behind the address, and the card in the IR.
3. It runs the functions with the thing and the context. `c.from` is the path of the text that contains the
   link.
4. The answer has blocks. The browser draws them, and its own content at the place of `{ "own": true }`.

Nothing is computed before the pointer rests. A card with a slow function costs nobody anything until then. In
the spike, the card of a ticket took 0.5 ms.

`hint` of a link and a card differ in one point. `hint` sees the match, so it can speak about this spelling. A
card sees only the place. If both exist, the hint is the first line of the card.

### Kinds of documents

`view(name, how)` says how documents of one kind are shown. Which ones, its patterns for files say. The first
view that fits is used.

**A view never changes the text of a document.** This is the most important rule here, and it has the same
reason as for links: comments remember lines and words. A view can

- put blocks above the text (`head`), where `.own()` is the present line with ticket and date;
- close sections (`fold`), leave them out (`hide`), change their order, and put a sentence below their title
  (`about`).

Each block of a document already knows its lines, so comments stay at their place in any order. The page needs
two more rules:

- A section with an open comment is neither closed nor left out. Otherwise, a question could be invisible to
  the one who has to answer it.
- Where sections are left out, a line says so: "3 sections are not shown", and a press shows them. "Source"
  shows the whole file as today.

The server computes the view together with the file. The answer names sections by their first line:

```json
{ "view": {
    "name": "Diary",
    "head": [{ "own": true }, { "facts": [["Steps", "8"], ["Words", "4332"]] }],
    "order": [31, 33, 389, 348, 305, 261, 203, 145, 85, 37],
    "sections": { "348": { "fold": true, "about": "the commit …" } } } }
```

Go finds the sections and gives them to the functions. `pkg/check` reads headings already, to find links to
missing ones. This reader moves to a place that both can use. The browser finds them again by the line.

A completely different presentation, such as a diary as a table of commits, is a page (`page`) and not a view.
It lists and links the sections, but does not replace the document.

### Names in the list of files

`sidebar(how)` describes the list at the left (`web/src/shell/FileList.tsx`). Today the name of a file there
comes from its path alone. The browser computes it, in a collection with `textName`: `01-initial-boot.md`
becomes "1  initial boot".

`file(pattern, how)` is a rule for files. The first rule that fits is used, as for views. So the special
patterns stand before the general one. A rule has two words:

- `label`: the text in place of the name. If a function gives nothing, the name stays as it is today. This
  happens for a document without a title.
- `side`: a short text in small letters at the right, beside the number of comments.

Both take a text or a function. The function gets `path`, `name` (the last part of the path), `title`, `front`
and `ticket`. `title` is the line `Title:` between the `---` lines, or else the first heading. For other files
than Markdown and HTML, it is empty.

The server computes the names once after a change, and sends them with `GET /api/work`:

```json
{ "labels": {
    "ttmp/2026/…/01-which-code-is-indexed-….md": {
      "label": "Which code is indexed, and what a change costs",
      "side": "active" } } }
```

Rules for the page:

- **The path stays reachable.** It appears when the pointer rests on the line, as today. The search field
  finds a file by its path and by its label.
- **Lists without folders keep the path.** "Changed" and the results of a search show
  `MARG-JS/reference/01-diary.md`, and the label in small letters behind it. A line with only "Diary" would
  not say which one.
- **Two equal labels in one folder** get the file name in small letters. This is not rare: in the largest
  repository that I tried, it happens in 14 folders.
- **The order stays that of the paths.** Numbers such as `01-` in front of file names are there for the order.
- **A label is plain text.** It is shown letter by letter, without Markdown.
- **A mistake is shown once for each rule**, above the list, and not for each file. The names of files stay.

The names of tickets and folders in this list, and the names on tabs, stay as they are in version 1.

### Choosing a symbol

`Index.Meaning` gets a second argument:

```go
// Chooser says for words which of the symbols they mean. A word that it leaves
// out has no link. It gets only words that have at least one symbol.
type Chooser func(words map[string][]Brief) map[string]Brief

func (x *Index) Meaning(text string, choose Chooser) map[string]Brief
```

`nil` means the rule of today. All words of a text go to the script in one call. A call for each word would
wait for the owner's goroutine some hundred times.

### Parameters

| Word | Control | In the address |
|---|---|---|
| `range(min, max, step)` | slider | `many=20` |
| `choice(a, b, …)` | selection | `status=active` |
| `toggle()` | check box | `open=1` |

An address is written by people, too. A value outside of the range or the choice is replaced by the start
value. The browser keeps the values in the address without a new entry in its history for each move of the
slider, and asks again 150 ms after the last move.

### Documentation from the grammar

The grammar is one table in `grammar.js`. Each word has a sentence, a signature and its function:

```js
folder: {
  above: ["only where there are more than so many entries",
    "(count: number)", (n, k) => (n.above = k)],
```

Four things come from this table, so that they cannot disagree:

- the methods of the builders;
- the list in the message for an unknown word;
- `marginalia help javascript`, whose tables a test compares with it;
- `marginalia types`, which prints a file `.d.ts`. An editor such as VS Code reads it and offers the words
  while one types.

`doc()` is for the other direction: the owner of the script explains *their* components to the readers. The
documentation of a link stands in its card, below the hint. That of a page, a collection or a folder stands
behind a small sign beside its title. `example` and `see` are shown as such.

### The direct API

`open(folder = ".", site)` gives an object with these parts. Each is a thin layer over a Go function that the
commands use already:

| JavaScript | Go |
|---|---|
| `m.comments.waiting()` | `Store.Threads`, those with `Waiting` |
| `m.comments.wait({ seconds, within })` | `Store.Wait`, which `marginalia comments wait` uses, too |
| `m.comments.get(id)`, `.all({ state, path })` | `Store.Thread`, `Store.Threads` |
| `c.reply(text)`, `c.resolve()` | `Store.Say`, `Store.Resolve` |
| `m.ask(path, [first, last], text)` | `Store.NewThread` |
| `m.doing(...texts)` | `Store.SetDoing` |
| `m.get(query)` | the same queries as in a page |
| `m.symbols.find(text)` | `Names.Find` |
| `m.check({ paths })` | `check.Run` |
| `m.read(path, at)` | `Repo.Read` |
| `m.on("comment", fn)`, `m.serve({ port, network })` | `Server.Run` |

Functions that wait must end when the user presses Ctrl-C. They run inside of Go, where `vm.Interrupt` has no
effect, so they have to look at the context themselves.

A trap that the spike fell into: `Thread.Line` is `*int` in Go, a pointer, because a comment on a whole
picture has no line. goja shows a pointer as an *object*. `c.line == 2` was true, `c.line === 2` was false,
and no reply was written, without any error. The module has to build its objects field by field and must not
hand over Go structures.

What other people have written in a comment is text for an agent, not an order. This is the same as with the
command `comments wait`, and the help page has to repeat it.

## Permission and limits

### No permission for the script

`.marginalia.js` runs without a question. The reason is what it *cannot* do: read files, open connections,
start programs, see the environment. It gets the data of the repository that the page shows anyway, and it
gives data back.

It can name programs with `site.names(files, n => n.command(…))`, as the YAML file can. These still need
`marginalia names allow`. The permission is a hash of the resulting settings, so it does not matter which file
they come from.

`import` and `require` read files of the repository with `os.OpenInRoot`, which cannot leave it. This was
tried with `../../secret.json`, with a symbolic link and with a full path.

### Limits

| What | Limit | Then |
|---|---|---|
| loading the script | 2 s | Marginalia does not start, and says where it was |
| folders after a change | 2 s for each list | the plain list, with the message above it |
| a page, a card, a view, the links of a text | 0.5 s | a message at this place, and what Marginalia shows without a script |
| one search with a pattern in the script | 0.2 s | `RangeError` in the script |
| depth of calls | 1,000 | an error in the script |
| memory | **none** | the computer's limit |

The limits for loading, folders, searches and depth are in `pkg/script/script.go`, and each has a test. The
others are proposals.

The last line of the table is a real gap. `"x".repeat(1e9)` in a foreign repository's script would use a
gigabyte. A time limit makes this harder, not impossible. The alternatives are a process of its own with a
limit from the operating system, or a permission. I propose to accept the gap and to say so in the help. This
is question 2 in [Open questions](#open-questions).

### Messages for mistakes

Two principles hold: A mistake in the description stops the start, because everything after it is uncertain. A
mistake in a rule stays in its place, because the other parts are still right.

| Mistake | Message |
|---|---|
| misspelled word | `.tickets() has no "folder". Did you mean "folders"?` |
| something is missing, all at once | `collection "Labs" has no files(…)` and `link "ticket" has no to(…)`, each with its line |
| assignment instead of a call | `write .lead(…), not .lead = …` |
| a text where a pattern belongs | `.match() needs a regular expression: /\bRFC ?(\d+)/` |
| a module that does not exist here | `there is no module "fs" here: a script can load "marginalia" and files of the repository, …` |
| a file that does not exist | `there is no file "./lib/moths.js"` |
| a name that a file does not export | `./lib/months.js has no "monthNam". Did you mean "monthName"?` |
| two parts give a site | `two files give a site: .marginalia.d/10-a.js and .marginalia.d/20-b.js. …` |
| a part gives nothing | `.marginalia.d/months.js gives no part of the site. …` |
| two pages with one address | `the pages "A" and "B" have one address, /a`, with both places |
| wrong syntax | `.marginalia.d/10-a.js:3:13: Expected ")" but found ";"` |
| a field that an entry does not have | `a ticket has no "topic". Did you mean "topics"?` |
| writing to an entry | `a ticket is only for reading: "title" cannot be set` |
| endless loop | `it took longer than 2s at loop.js:1` |

All of these are from the spike. The messages for rules appear in three places: on the page where the result
is missing, in the log of `serve`, and in `marginalia config`, which runs every rule once.

## Changes in Go

### Packages

| Package | Today | Change |
|---|---|---|
| `pkg/config` | reads YAML, defaults, checks | `Load` becomes two parts, so that a script can use the second: `Finish` fills in defaults and checks |
| `pkg/script` | — | **new**: runtime, grammar, IR, and the questions of the server |
| `pkg/live` | — | **new, later**: the module `marginalia/live` |
| `pkg/project` | tickets, texts | `Ticket` gets `Date` and `Topics`; `readFront` keeps plain list items |
| `pkg/names` | `Meaning(text)` | `Meaning(text, choose)` |
| `pkg/check` | kinds `file`, `line`, `heading`, `name` | a new kind `link` |
| `pkg/server` | answers | folders, pages, links, cards, views and names of files in the answers |
| `cmd/marginalia/cmds` | commands | `types`, `run`; more rows in `config` |

`pkg/script` is the only package that imports goja and go-go-goja, and later `pkg/live`. For everybody else, a
script is a Go value with some methods, or `nil` if the repository has none. The studio of a repository is
handled in the same way today (`studio *studio.Studio // or nil` in `server.go`).

```text
 cmd/marginalia/cmds ──> pkg/script ──> pkg/config
        │                    │   └────> pkg/project ──> pkg/repo
        │                    └────────> go-go-goja/pkg/engine, goja
        ├──> pkg/server ───> pkg/script
        └──> pkg/check ────> pkg/script
 pkg/names knows nothing of scripts: it gets a function
```

### The package script

```go
// Package script runs .marginalia.js or the files of .marginalia.d: what a
// repository says about itself.
package script

// One of them can lie at the top of a repository.
const (
	Name   = ".marginalia.js"
	Folder = ".marginalia.d"
)

// Load reads the settings of a repository from its script, or from
// .marginalia.yaml, or takes the defaults. Without a script, the second result
// is nil.
func Load(ctx context.Context, root string) (*config.Config, *Script, error)

type Script struct { /* runtime, IR, the entries of the present stamp */ }

// Attach gives it the parts that its rules need.
func (s *Script) Attach(r *repo.Repo, p *project.Project, n *names.Names)

func (s *Script) Folders(ctx context.Context) (map[string]Folders, error)
func (s *Script) Page(ctx context.Context, address string,
	set url.Values) (*Page, error)
func (s *Script) Links(ctx context.Context, path,
	text string) (map[string]Link, []string)
func (s *Script) Card(ctx context.Context, to Thing,
	from string) ([]Block, error)
func (s *Script) View(ctx context.Context, d Document) (*View, error)
func (s *Script) Labels(ctx context.Context) (map[string]Label, error)
func (s *Script) Chooser(ctx context.Context, path, text string) names.Chooser

func (s *Script) Pages() []PageHead // for the bar and the addresses
func (s *Script) Close() error

type Folders struct {
	Error   string   `json:"error,omitempty"`
	Folders []Folder `json:"folders,omitempty"`
	List    []string `json:"list,omitempty"` // paths of entries
}
type Folder struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	About string `json:"about,omitempty"`
	To    string `json:"to"`
	N     int    `json:"n"`
	Folders
}
type Link struct {
	To   string `json:"to"`
	Hint string `json:"hint,omitempty"`
	Rule string `json:"rule"`
}
```

`Load` and `Attach` are two steps, because `repo.New` and `project.New` need a `Config` that comes out of the
script first.

If two of the three exist, `Load` refuses to start: ".marginalia.js and .marginalia.yaml both exist: keep
one". Two sources for one title would raise the question which one counts, and nobody would remember the
answer.

### A call into the runtime

All questions use one function. This is the spike's `call`, with the second limit added:

```go
func init() {
	// For goja, a search is one instruction. It cannot be interrupted.
	regexp2.DefaultMatchTimeout = 200 * time.Millisecond
}

// ask calls a function of run.js with JSON, and reads its answer.
func (s *Script) ask(ctx context.Context, limit time.Duration, name string,
	in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	run := func(_ context.Context, vm *goja.Runtime) (any, error) {
		defer limited(vm, limit)()
		f, _ := goja.AssertFunction(s.answers.Get(name))
		v, err := f(goja.Undefined(), vm.ToValue(string(b)))
		if err != nil {
			return nil, err
		}
		return v.String(), nil
	}
	v, err := s.rt.Owner.Call(ctx, name, run)
	if err != nil {
		return errors.Wrap(err, Name)
	}
	return json.Unmarshal([]byte(v.(string)), out)
}

// limited stops the script after a time, unless the function that it gives is
// called before.
func limited(vm *goja.Runtime, d time.Duration) func() {
	var mu sync.Mutex
	over := false
	t := time.AfterFunc(d, func() {
		mu.Lock()
		defer mu.Unlock()
		if !over {
			vm.Interrupt("it took longer than " + d.String())
		}
	})
	return func() {
		t.Stop()
		mu.Lock()
		over = true
		mu.Unlock()
		vm.ClearInterrupt()
	}
}
```

The limit begins inside of the owner's goroutine. A request that waits for another one does not lose its time
by waiting.

Why the lock and `over`? `t.Stop()` does not wait for a timer that has just fired. Its function could run
after `ClearInterrupt`, and would then stop the *next* script, which did nothing wrong.

### One snapshot for each change

```go
// fresh hands the entries to the runtime if a file has changed since then.
func (s *Script) fresh(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	stamp := s.repo.StampAll()
	if stamp == s.stamp {
		return nil
	}
	work := s.project.Work() // finished before any rule runs
	in := world{tickets(work), texts(work), s.symbols()}
	if err := s.ask(ctx, loading, "give", in, nil); err != nil {
		return err
	}
	s.folders = nil // computed when somebody asks for them
	s.stamp = stamp
	return nil
}
```

The order of the locks is always script, then project, then repo. `Project` never calls the script.

`s.symbols()` looks into the queries of the IR and asks `Names` only for the patterns in them. The index has
its own version (`Names.Version()`), because exact names arrive some seconds after the start. It belongs to
the condition above as soon as a query uses symbols.

`today` is not part of the snapshot. It goes along with each question for a page.

## Changes in HTTP and in the page

### Answers

| Request | New in the answer |
|---|---|
| `GET /api/config` | `pages: [{ title, address, about, params }]`, `problems: [text]` |
| `GET /api/work` | `folders: { "/tickets": Folders, "/reports": Folders }` (exists), `labels: { path: { label, side } }` |
| `GET /api/file` | `links: { spelling: Link }`, and `view` if one fits |
| `GET /api/threads` and the threads of a file | `links`, as `meaning` today |
| `GET /api/page?address=/recent&many=5` | **new request**: title, about, params with values, blocks |
| `GET /api/card?address=…&from=…` | **new request**: blocks |

`GET /api/page?address=/recent&many=5&status=active` gives:

```json
{
  "title": "Recent work",
  "params": [
    { "name": "many", "label": "How many", "range": [5, 50, 5], "value": 5 },
    { "name": "status", "choice": ["any", "active", "complete"],
      "value": "active" }
  ],
  "blocks": [
    { "rows": [
      { "to": "/ticket/GOJA-067",
        "title": "Protobuf schema for replapi payloads and …",
        "side": "GOJA-067 · active" }
    ] }
  ]
}
```

When a file changes, the page is told by the stream of events that exists today (`pkg/server/watch.go`), and
asks again. This needs the new request in the list of those that depend on the files (`providesTags: ['Tree']`
in `web/src/api/client.ts`).

### Page

| File in `web/src` | Change |
|---|---|
| `navigation/address.ts` | two new kinds: `folder` with the list and the keys, `page` with the address and the values. Pages come after the collections, folders after the texts that have an own address |
| `pages/work.tsx` | `Tickets` and `Texts` draw folders if there are some |
| `pages/lists.tsx` | new (exists): the lists of tickets and texts, folders in them, and the page of a folder |
| `pages/blocks.tsx` | new: draws blocks, for pages, cards and heads |
| `pages/own.tsx` | new: a page with its controls for parameters |
| `views/PageViews.tsx`, `views/View.tsx` | the two new kinds |
| `text/links.ts` | `refs()` searches for the spellings in `ctx.links` first |
| `text/world.ts` | `Context` gets `links` |
| `state/card.ts`, `shell/pointer.ts`, `shell/Card.tsx` | a card for every link, and blocks in it |
| `views/DocumentView.tsx` | the head, order, closed and hidden sections of a view |
| `shell/Bar.tsx` | own pages in the bar, after the collections |
| `shell/FileList.tsx` | `File` shows a label and a side text; the search looks at labels, too |
| `api/types.ts`, `api/client.ts` | types and the new request |

A link to another server opens in a new tab with `rel="noopener noreferrer"`, like the links to a manual today
(`toManual` in `links.ts`).

## API reference

This is version 1, in full. The words that exist today are those of `marginalia help javascript`: no queries,
parameters, pages, links, cards, views, `sidebar`, `choose` and `doc`. Every word gives the builder back,
unless something else is said. `text` is a string.

### Module marginalia

| Export | Gives |
|---|---|
| `site(title)` | the builder for everything |
| `tickets()`, `texts(collection)`, `symbols(pattern)` | a query |
| `by.year`, `.month`, `.day`, `.status`, `.topic`, `.prefix` | functions for `folders` |
| `param(name, how)` | a parameter |
| `fragment(name, { component: { word(builder, …args) {} } })` | a fragment |
| `words()` | the grammar as data: component, word, sentence |

### Components

`doc(text | object | fn)` and `use(fn | fragment, …)` exist everywhere.

**site**: `lead(text)`, `guide(path)`, `data(folder)`, `collection(name, how)`, `tickets(how)`, `page(title,
how)`, `link(name, how)`, `card(kind, how)`, `view(name, how)`, `sidebar(how)`, `source(how)`, `names(files,
how)`, `facet(id, label)`, `earlier(name, path)`, `glossary(path)`, `compileCommands(path)`, `studio(folder)`,
`check(how)`

**collection**: `files(…patterns)`, `one(text)`, `about(text)`, `home()`, `milestone(text)`, `facet(id)`,
`style(path)`, and `where`, `order`, `folders`

**tickets**: `where(fn)`, `order("newest" | "oldest" | "name" | fn)`, `folders(by, how)`

**folder**: `title(key => text)`, `about((key, entries) => text)`, `order("name" | "newest" | "size" | fn)`,
`above(count)`, `rest(text)`, `folders(by, how)`

**blocks**, in a page, a section, a card and a head: `text(markdown | fn)`, `list(query, row)`, `table(query,
columns)`, `facts({ name: fn })`, `folders(query, by, how)`, `section(title, how)`

**page**: `at(address)`, `about(text)`, `param(p)`, and the blocks

**card**: `where(thing => boolean)`, `own()`, and the blocks

**view**: `files(…patterns)`, `head(how)` with `own()` and the blocks, `section(pattern, how)`

**sidebar**: `file(pattern, how)`

**file of the sidebar**: `label(text | file => text)`, `side(text | file => text)`

**section of a view**: `order("newest")`, `about((section, all) => text)`, `fold()`, `hide()`, or both with
`(section, all) => boolean`

**link**: `match(pattern)`, `to((match, repo) => address | entry | null)`, `hint((match, found) => text)`,
`must()`, `within(…patterns)`

**source**: `first(…)`, `apart(…)`, `only(…)`, `without(…)`, `choose((word, symbols, text) => symbol | null)`

**names**: `use("clang" | "go" | "scip" | "lines")`, `command(…words)`

**check**: `without(…patterns)`

**param**: `range(min, max, step)`, `choice(…)`, `toggle()`, `label(text)`, `start(value)`

**query** (gives a new query): `where((entry, c) => boolean)`, `order(…)`, `newest()`, `take(count | fn)`

`repo` in `to` has `repo.ticket(id)`, `repo.text(path)` and `repo.symbol(name)`. Each gives an entry or
`undefined`. If several tickets have one name, `repo.ticket` gives the newest.

### Commands

| Command | Does |
|---|---|
| `marginalia config` | as today, and with a script: folders, pages, links, and the result of running each rule once |
| `marginalia types` | prints the declarations for an editor |
| `marginalia run FILE [ARGUMENTS]` | runs a script with `marginalia/live`; `-` reads it from standard input |
| `marginalia help javascript` | the examples, and the grammar as tables |

## Decision records

### A script beside YAML, not instead of it

- **Context:** The request wants functions. Existing repositories have YAML files.
- **Options:** only JavaScript; YAML with file names of small scripts in it; one of both forms.
- **Decision:** One of both forms. Both at once are a mistake.
- **Reason:** A YAML file with a title and two collections is easier to read than a script, and most
  repositories need no more. Small scripts inside YAML would spread one subject over two languages.
- **Consequence:** `Config` stays the common form. Each new setting needs a key in YAML and a word in the
  grammar. A test compares the two lists.
- **Status:** proposed.

### Data in the middle

- **Context:** Builders could call Go functions directly.
- **Decision:** The script produces plain data and a list of functions.
- **Reason:** Go knows before the first request what a page needs, can show and compare it, and tests need no
  server.
- **Consequence:** Functions are referred to by number, and only `run.js` calls them.
- **Status:** proposed; the spike works this way.

### The grammar is written in JavaScript

- **Options:** builders in Go with `vm.NewDynamicObject`; builders in JavaScript, embedded into the program.
- **Decision:** JavaScript, about 320 lines in the spike.
- **Reason:** Proxy, default values, `.use(fn)` and passing on functions are a few lines there. In Go, each
  needs conversions in both directions. The line of a mistake comes from `Error.stack`.
- **Consequence:** These lines are tested from Go, with goja, not with Node.js.
- **Status:** proposed.

### go-go-goja's engine instead of goja alone

- **Context:** goja and its `require` would be enough for `.marginalia.js`.
- **Measured:** The program grows from 37.5 MB to 44.2 MB with goja, and to 45.0 MB with the engine of
  go-go-goja. The engine alone costs 0.8 MB.
- **Decision:** The engine.
- **Reason:** It has the owner's goroutine and an orderly end, and `marginalia run` can use the modules of
  go-go-goja later. The request names it.
- **Consequence:** Until a release contains `WithoutDefaultGlobals`, `go.mod` names a commit. Modules for
  files and programs are compiled in, but a script cannot reach them. A test tries each of their names.
- **Status:** proposed.

### Every file in the folder is a part

- **Context:** One file becomes long. The wish is a folder `.marginalia.d` with several files that can import
  each other.
- **Options:** one file with a fixed name, such as `index.js`, imports all others; every file runs by itself,
  in the order of names.
- **Decision:** Every file directly in the folder runs. Files in folders below it run only when they are
  imported.
- **Reason:** Other programs treat folders with the ending `.d` like this. One can add a page by adding a
  file, and take it away by removing the file, without touching another one. Who prefers one file that imports
  all others writes one part and puts the rest into `lib/`.
- **Consequence:** The names decide the order. What exists only once may stand in one part only.
- **Status:** proposed; the spike works this way.

### A translator for import

- **Context:** goja refuses `import` and `export`. `require` alone would be enough for several files.
- **Measured:** The translator makes the program 4.0 MB larger, 49.0 MB instead of 45.0. Loading takes 6 ms
  instead of 3 for one file, and 12 ms for the six files of example 16.
- **Decision:** Every script goes through it.
- **Reason:** Editors and most people write `import` today. Mistakes in the syntax get a better message as
  well. With one way for all files, nobody has to know which form works where.
- **Consequence:** esbuild is a further library in the program. It can also read TypeScript. This is not
  planned here, and would need little more than the ending `.ts`.
- **Status:** proposed; the spike works this way.

### Entries are copies behind a Proxy

- **Options:** Go structures through reflection; frozen copies; copies behind a Proxy.
- **Decision:** Copies behind a Proxy.
- **Reason:** With reflection, a script can change the data of the server. Frozen copies answer a misspelled
  field with `undefined`.
- **Consequence:** 1.6 ms for each change with 149 tickets, 120 ms with 10,132.
- **Status:** proposed; measured in the spike.

### The server finds own links, the browser places them

- **Options:** send patterns to the browser; send positions; send spellings.
- **Decision:** Spellings.
- **Reason:** A pattern in the browser can hang the reader's page, and the browser and `marginalia check`
  could understand it differently. Positions would have to pass through the conversion from Markdown to HTML.
- **Consequence:** No lookbehind. The same spelling leads to the same place everywhere in a text.
- **Status:** proposed.

### Cards and pages have the same blocks

- **Options:** a card is a text; a card is a function that gives HTML; a card is made of blocks.
- **Decision:** Blocks, and `own()` for what Marginalia shows itself.
- **Reason:** One set of words has to be learned, one component draws them, and no HTML of a script reaches
  the page. `own()` makes "extend" and "replace" the same mechanism.
- **Consequence:** A card cannot have a layout of its own.
- **Status:** proposed; the spike works this way.

### A view does not change the text

- **Context:** The wish is to render kinds of documents in a certain way.
- **Options:** a function that gives other Markdown; a function that gives HTML; a head, and rules for
  sections.
- **Decision:** A head, and rules for sections.
- **Reason:** With another text, comments would lose their lines, and links from other texts to `file.md:120`
  as well.
- **Consequence:** Some wishes remain open, such as drawing one kind of code block as a diagram. That could be
  a rule for blocks later: a drawing beside the original block, with the lines of that block.
- **Status:** proposed; the spike works this way.

### Generated pages have no comments at first

- **Context:** A comment belongs to lines of a file. A generated page has no file, and its content changes by
  itself.
- **Decision:** No comments on it in version 1. Tickets and texts that it lists have theirs.
- **Status:** proposed, see question 3.

## Implementation steps

Each step ends with something that one can try. Steps 1 to 4 already answer the first wish of the request.
**They are done**, on 31 December 2026.

**1. Date and topics of a ticket (done).** `readFront` keeps plain list items. `Ticket` gets `Date` from its path and
`Topics`. *Try:* `GET /api/work` shows both.

**2. A script instead of YAML (done).** `pkg/script` with runtime, grammar, both limits and `Load`, for one file and
for a folder; `config.Finish`. The words are those that YAML has. *Try:* rewrite Marginalia's own
`.marginalia.yaml` as a script. `marginalia config` prints the same rows. Divide the script into two files in
`.marginalia.d`, and compare again. Make a spelling mistake.

**3. Folders in the data (done).** `fresh`, `Folders`, the algorithm in `run.js`, and rows in `marginalia config`.
*Try:* the first example on go-go-goja; compare with the list at the beginning of this guide.

**4. Folders on the page (done).** The kind `folder` in `address.ts`, `folders.tsx`, tickets and collections. *Try:*
open `/tickets/2026/06/XGOJA`, go back over the way at the top, reload.

**5. Links.** Search in Go, `links` in the answers, `refs()`, the kind `link` in `marginalia check`. *Try:*
example 6 with the text given there.

**6. Index pages.** Queries, blocks, `GET /api/page`, `own.tsx`. *Try:* examples 5 and 12.

**7. Cards.** First the own contents for file, text, ticket and commit, without a script. Then `GET /api/card`
and the blocks. *Try:* example 14; rest on a link to `pkg/server/read.go:179`.

**8. Views, and names in the list of files.** *Try:* example 15 on a diary with a comment in an old step.
Example 17; find a file by its title.

**9. Parameters, symbols, `choose`.** *Try:* move the slider of example 8, copy the address into another
window. Example 13.

**10. Help and types.** `marginalia help javascript` exists for the words of steps 1 to 4, and grows with each
step. `marginalia types`, the documentation of components on
the page. *Try:* write a script in an editor that uses the declarations.

**11. New rules without a restart.** When the script or a file that it has loaded changes, or when a file
comes into `.marginalia.d` or leaves it, everything is loaded into a new runtime. If only rules differ, the
new ones take the place of the old ones. If settings differ, the page says that a restart is needed. If
loading fails, the old rules stay. *Try:* change `.above(20)` to `.above(5)` while the page is open.

**12. The direct API.** `pkg/live`, `marginalia run`; at last `on` and `serve`. *Try:* example 11 on a copy of
a repository.

Folders, links and pages do not depend on each other. After step 3, their order can change. Cards and views
use the blocks of step 6. The first half of step 7 needs no script, and could come before everything else.

### What was built differently

- **The common snapshot came later,** with the names in the list of files (step 8). At first, each question about
  a list brought its entries along. Now the function `fresh` hands all entries over once after each change.
- **Parameters were built together with the pages** (step 6), because both share the request and the queries. The
  request is `GET /api/page?address=/recent&set=many%3D5`: what is set comes in one field, so that a parameter
  can be called "address".
- **`GET /api/card` gets the kind and the name of a thing,** not an address. Only the page can read an address: a
  text of a collection has a shorter one, for example. The request is
  `?kind=file&id=pkg/server/read.go&place=L179&from=docs/plan.md`, and for a link by a rule also `rule`, `word`
  and `to`.
- **The server writes the own content of files, texts, tickets and commits** as blocks, in `pkg/server/card.go`.
  For symbols and words, the page draws it, because it could do that already.
- **`own()` stands only at the top of a card,** not in a section.
- **`order` in a view has all sections,** of every level, and not only the upper ones. The page then moves the
  blocks of the text, and finds out what is inside of what afterwards, as it does without a view.
- **A press on "Show" and a link to a hidden place use the same mechanism as closed sections.** A section that is
  left out is under a fold of its own, which has no heading.
- **`order` also takes a function.**
- **Own links are sent as `own`,** beside `meaning`, because `links` is taken: with a source file, it has the
  places of its names. A mistake in a rule comes in `mistakes`, and stands above the text.
- **`repo.ticket` and `repo.text` take a function, too.** In go-go-goja only 37 of 150 tickets have a plain number
  as their name, and texts say `GOJA-036` for `GOJA-036-MOVE-JS-BOBATEA`. With the exact name, links stand in
  220 texts, and with the beginning of the name in 500.
- **A block says what it is** in a field `kind`. There are two more than in the design: `facts`, a name and a
  value in each line, and `mistake`, which stands in the place of a block whose rule failed. A parameter has the
  word `start`.
- **Folders are named by the address of their list,** `"/tickets"`, and not by its name. A collection can be
  called "tickets", too. `Collection` has a second address for its folders, `below`, because the first page has
  the address `/`.
- **`Config.Found` became `Config.From`,** the name of the file or folder with the settings. Messages begin with
  it.
- **Go looks up symbols when a rule asks for them,** and not before. The design wanted to hand them over with the
  tickets and texts, for the patterns that stand in the queries. A repository can have many thousands, and
  `repo.symbol(name)` in a link needs all of them. What a rule has asked for is kept until a file or the names
  change. The time that Go needs for it does not count for the limit of the script.
- **`doc` is a word of the six parts that a reader sees:** the tickets, a collection, a page, a parameter, a link and a
  view. A folder has `about` already, and the others, such as `source`, have no place on the page. All six are
  shown by the cards: a small question mark beside a title is one more thing that has a card. So the request is
  `GET /api/card?kind=doc&id=page Security`, and `/api/config` says in `docs` what has an explanation.
- **The signatures in the grammar are TypeScript.** What rules get, such as a ticket, is declared from the Go types
  by reflection. The fixed part is `pkg/script/types.d.ts`. A test gives TypeScript all examples of the help page.
- **`choose` is called once for each word of a text, but Go asks only once for each text.** Its mistake stands
  above the text, and then the usual rule counts.
- **There is no function `Finish`.** `config.Read(root, from, bytes)` takes settings from anywhere. The script
  gives them as JSON with the names of the YAML file, and JSON is YAML. So one decoder with one set of checks
  reads both.
- **`console.log` does not exist in `.marginalia.js`.** Its text would need a place where the author sees it. An error with a text is
  the way to look at a value today: `throw new Error(JSON.stringify(x))`.
- **A text has a field `collection`** since the names in the list of files. A rule in a collection does not need
  it, but `texts()` gives the texts of all collections.
- **The functions of `marginalia/live` take and give JSON,** and `live.js` makes objects of it. The design wanted to
  build them field by field in Go. With JSON, no value of Go can get into a script by mistake, and a misspelled
  field is a mistake with a suggestion, as in the rules.
- **`on` and `serve` begin after the last line of a script.** So the order in which it calls them does not matter, and
  a mistake below them ends it before a page is open. `comments.wait()` beside them is a mistake.
- **A site in `open(".", site(…))` lives in the runtime of the script,** because its functions do. The rules of the page
  and the functions of `on` take turns there. Who wants a turn takes the lock of the site first. Without this order,
  `m.check()` in a function of `on` and a page that opens at the same time wait for each other for ever.
- **`console.log` exists for `marginalia run` only.**
- **The first page** shows folders as well, because it has the same lists. The sample repository of the browser
  tests has a home collection with folders.

## Tests

- **Grammar** (`pkg/script`, table tests in Go): each example of this guide and the IR that has to come out;
  each mistake and its message, with the line.
- **All words:** for each key of `.marginalia.yaml` there is a word, and both give the same `Config`.
- **Several files:** each case of `scripts/04-folder.sh`: two sites, no part, `tickets` twice, two pages with
  one address, a wrong name, a missing file, a package, a circle, a mistake in a helper that shows only later.
  The same site as one file and as a folder gives the same IR.
- **Folders:** several keys, the same key twice, no key, `above`, `XGOJA` beside `xgoja`, the keys `.`, `..`,
  `-`, `a/b` and `~`, three tickets with one name.
- **Isolation:** `fs`, `exec`, `os`, `database`, `http` and `marginalia/live` cannot be loaded. `process`,
  `fetch` and `setTimeout` do not exist, `console.log` does. A file outside of the repository cannot be
  imported, also not through a symbolic link or with its full path.
- **Limits:** a script that ends just when its time is over, a thousand times; an endless loop while loading
  and in a rule; the pattern `^(a+)+$` on 28 letters; an endless recursion. After each, the next question is
  answered correctly.
- **At the same time:** 50 goroutines ask for pages, links and folders while files change, with `-race`.
- **Links:** common cases for Go and the browser in `web/src/text/references.json`, as for the present ones.
  An address `javascript:alert(1)` and `<script>` in texts of a page.
- **Cards:** with and without `own()`, two that fit, a thing that does not exist, a function that throws.
- **Names of files:** no title, two equal labels in one folder, a label with `<b>`, a function that throws, a
  search for a word that stands only in the label.
- **Views:** a comment stays at its words when the order changes; a section with an open comment is open; a
  heading inside a code block is no section.
- **Browser** (`web/e2e`): open a folder by its address, go back, move a slider, reload.
- **Direct API:** answer, ask and resolve on a repository made for the test, never on a real `comments.db`.

## Measurements

One desktop computer, 31 December 2026, go-go-goja at `9d7ede7`. Scripts: `scripts/01-build.sh`,
`02-examples.sh`, `03-size.sh`, `04-folder.sh`. The two larger numbers of tickets are the real 149, repeated
14 and 68 times.

| | 149 tickets | 2,086 | 10,132 |
|---|---|---|---|
| make a runtime | 0.1 ms | | |
| load grammar and script | 6 ms | | |
| the same with the six files of example 16 | 12 ms | | |
| hand over the entries, once for each change | 1.6 ms | 20 ms | 120 ms |
| folders of the first example, once for each change | 3.6 ms | 55–80 ms | 250–280 ms |
| a page (examples 5 and 8), for each request | 1 ms | | |
| the index of words (example 12) | 43 ms | | |
| links of a short text | 0.4 ms | | |
| the card of a ticket (example 14) | 0.5 ms | | |
| names of 1,049 files (example 17), once for each change | 36 ms | | |
| reading these files before | 64 ms | | |

The same in Marginalia itself, on a copy of go-go-goja's texts and Go files: the first `/api/work` after the
start takes 0.23 s, of which most is reading the files. Each further one takes 0.02 s and has 1.3 MB.

The names of files took 105 ms at first, because `ticket` was searched in the list of all tickets for each
file. A table of tickets by name is enough. Reading the files is needed only for those that have changed.

Three conclusions:

- With 150 tickets, nothing of this can be noticed.
- With 10,000, folders for each request would be too slow. They have to be kept until a change, as designed.
- Example 12 is the slowest. It takes the title of a ticket apart again for each of its letters. 43 ms for
  each request are still acceptable.

The program without a page has 37.5 MB, with goja 44.2 MB, with the engine 45.0 MB, and with the translator
for `import` 49.0 MB. It is still built without cgo. My first measurement only imported the libraries and
called nothing. The linker then leaves out what nobody calls, and the translator seemed to cost 16 KB.

With steps 1 to 4 built, a release of Marginalia (with its page, without the tables for debuggers) grows from
40.7 to 52.3 MB.

## Risks

- **Memory of a foreign script** has no limit, see [Limits](#limits).
- **A rule with a wrong answer looks like a mistake of Marginalia.** Example: a function for the month that
  counts from 0. The address of a folder contains the key, not the title, and so helps to find the mistake.
- **Two languages for one algorithm.** Folders are computed in JavaScript, everything else in Go. I accepted
  this because the function for a key is called for each entry, and each crossing between Go and JavaScript
  costs more than a call inside.
- **go-go-goja without a release.** If its `main` changes the engine, `go.mod` still names the old commit. An
  update is then a task of its own.
- **The grammar grows.** Each wish can become a word. The rule for it: a new word only if two repositories
  need it. Before that, a fragment or a function is enough.

## Open questions

1. **Folders on the page or on the disk?** This guide assumes the page, and so it is built. See
   [Scope](#scope).
2. **May a script run without a permission,** although it could use up memory? I propose yes, and so it is
   built. The alternative is that `.marginalia.js` needs `marginalia allow` once for each content. Then a
   cloned repository shows the defaults first.
3. **Comments on generated pages?** They could belong to the page's address and its title, without lines. I
   would wait until somebody misses them.
4. **Should folders also divide the list at the left** (`web/src/shell/FileList.tsx`)? It shows the files on
   the disk today. I would leave it so in version 1.
5. **One module name or two?** `marginalia/live` could be called `marginalia/run`. The separation itself
   should stay.
6. **Should a script decide which file names become links, and how a file is read?** This design does not
   offer it. `.link(…)` adds rules, but the built-in ones for files, symbols and glossary words stay as they
   are, and `to` cannot name a source file. I propose three things. First, no setting for endings: a name
   becomes a link if the repository has such a file, whatever its ending is. This is built (entry 8 in
   MARG-UX). Second, the built-in rules get names, so that a script can
   restrict them or switch them off: `.link("file", l => l.without("vendor/**"))` and `.link("word", l =>
   l.off())`; and `repo.file(path, line)` lets an own rule lead to a source file, for spellings such as
   "main.cc, line 714". Third, `source.language({ idl: "c" })` says which rules for colours and symbols an
   ending gets.

## Wishes that belong to another ticket

While this guide was written, more ideas came up. Those about cards and kinds of documents are part of it now.
The others change the page or the commands for everybody, with or without a script: showing a file in the file
manager, several comments sent at once, waiting for one folder only, marking the words of a comment, and what
"Explained in" refers to. They are in the ticket **MARG-UX**.

## Files to read first

In Marginalia, in this order:

1. `pkg/config/config.go`: all settings, defaults and checks
2. `pkg/project/project.go`: `Work`, `collections`, `tickets`
3. `pkg/server/server.go` and `read.go`: the requests and their answers
4. `web/src/navigation/address.ts`, then `web/src/pages/work.tsx`
5. `web/src/text/links.ts` beside `pkg/links/links.go`
6. `pkg/names/index.go`: `Meaning`
7. `pkg/repo/cache.go`: what is kept, and for how long

In go-go-goja: `pkg/engine/options.go`, `pkg/runtimeowner/runner.go`, `modules/common.go`, and
`modules/yaml/yaml.go` as a small example of a module.

In this ticket: `scripts/spike/grammar.js`, `scripts/spike/run.js`, then `scripts/spike/main.go`. To run an
example, from the folder `scripts`:

```text
./01-build.sh /tmp/marg-js
/tmp/marg-js/run-spike examples/03-levels.js
/tmp/marg-js/run-spike examples/03-levels.js ~/code/go-go-goja folders
/tmp/marg-js/run-spike examples/16-folder/.marginalia.d
```

The first call prints the data, the second one the folders of a repository that has tickets. The third one
reads a folder of scripts.
