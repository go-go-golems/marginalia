---
Title: Settings in JavaScript
Slug: javascript
Short: A script in place of .marginalia.yaml, with rules for folders, pages, links, cards, search and tickets
Topics:
- marginalia
- configuration
- javascript
Commands:
- config
- pack
- serve
- types
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

A repository can have 149 tickets, and `/tickets` shows them as one long list. Whether they belong into folders by month, by topic or
by the beginning of their name is different in each repository. A file in YAML has values, but such a rule is a function. So a script
`.marginalia.js` can take the place of `.marginalia.yaml`:

```js
const { site, by } = require("marginalia");

module.exports = site("go-go-goja").tickets(t => t
  .folders(by.year)
  .folders(by.month, f => f.order("newest"))
  .folders(by.prefix, f => f.order("size")));
```

`/tickets` now has a folder for each year. In it are the months, and in a month there is one folder for all tickets that begin with `GOJA-`, one
for `XGOJA-` and so on. Each folder has a page of its own, such as `/tickets/2026/06/XGOJA`. `marginalia config` shows what the rules find:

```text
folders /tickets   2026 (149)   149 files   27 folders on all levels
```

`site(…)` begins a description, and each word adds something to it and gives it back. The script only describes. It runs once, when the
server or another command starts, and again after you have changed it. The functions in it, such as `by.month`, are kept, and run again when
files have changed.

## The words

Everything that `.marginalia.yaml` can say has a word here, with the same meaning. See `marginalia help configuration` for what each one does.

```js
const { site } = require("marginalia");

module.exports = site("Glimmung OS")
  .lead("Each lab adds one ability to an operating system.")
  .guide("handbook/README.md")
  .data(".marginalia")
  .collection("Labs", c => c
    .one("Lab")
    .files("handbook/[0-9][0-9]-*.md")
    .milestone("lab-")
    .home())
  .collection("Reports", c => c
    .files("reports/overview.md", "reports/*.md")
    .about("What was measured."))
  .collection("Labs on Arm", c => c
    .files("handbook/aarch64/**/*.md")
    .facet("arm"))
  .collection("Book", c => c
    .files("book/ch*.html")
    .style("book/book.css"))
  .source(s => s
    .first("boot", "nucleus")
    .apart("reader")
    .only("boot", "nucleus")
    .without("**/vendor"))
  .facet("x86")
  .facet("arm", "Arm")
  .earlier("devloop", "~/code/devloop")
  .glossary("docs/glossary.yaml")
  .compileCommands("out/compile_commands.json")
  .studio(".studio")
  .check(c => c.without("reports/**"))
  .names("**/*.go", n => n.use("go"))
  .names("**/*.lua", n => n.command("tools/lua-names", "{files}"));
```

- An object can stand in place of a function: `.collection("Reports", { files: "reports/*.md", about: "…" })`.
- `.names()` without a file turns the names off, and `.source(s => s.without())` turns off the usual list of other people's code.
- Programs for names need the same permission as with YAML: `marginalia names allow`.

## Folders

`.folders(rule)` stands in `.tickets(…)` or in a `.collection(…)`. The rule gets an entry, and gives the key of its folder:

| The rule gives | The entry is |
|---|---|
| a text or a number | in this folder |
| a list | in each of these folders |
| nothing, `""` or an empty list | in the last folder, "Other" |

A second `.folders(…)` divides each folder of the first. Written inside another one, it is the next level, too.

`by` has the usual rules: `by.year`, `by.month`, `by.day`, `by.topic`, `by.status` and `by.prefix`, the letters at the beginning of a ticket's
name. The last three need a ticket. A rule of your own is a function:

```js
const { site, by } = require("marginalia");

const MONTHS = ["January", "February", "March", "April", "May", "June",
  "July", "August", "September", "October", "November", "December"];

module.exports = site("go-go-goja")
  .tickets(t => t
    .where(x => x.status !== "draft")
    .order("newest")
    .folders(x => (x.open > 0 ? "With open tasks" : "Done"), f => f
      .about((key, some) => `${some.length} tickets`)
      .order((a, b) => (a < b ? 1 : -1)))
    .folders(by.month, f => f.title(m => MONTHS[+m - 1]))
    .folders(by.topic, f => f.above(20).rest("Without a topic")))
  .collection("Notes", c => c
    .files("notes/**/*.md")
    .about("What was read.")
    .folders(x => x.ticket?.id ?? x.path.split("/")[1]));
```

| In a folder | What it does |
|---|---|
| `title(key => …)` | what the page calls it; without it, the key |
| `about((key, some) => …)` | a sentence below its title, in Markdown; `some` are its entries |
| `order(…)` | the order of the folders: `"name"` (usual), `"newest"`, `"size"`, or a function that compares two keys |
| `above(20)` | this level is made only where there are more than 20 entries |
| `rest("…")` | the name of the last folder, for entries without a key |

| In the tickets, or in a collection | What it does |
|---|---|
| `where(x => …)` | only these entries are in the list |
| `order(…)` | the order of the entries: `"newest"`, `"oldest"`, `"name"`, or a function that compares two entries |

The list of files at the left shows the tickets in the same folders. Folders of a collection are only on its page.

The address of a folder is made from the keys, not from the titles: `/tickets/2026/06`. So a link to it stays right when its title changes.

An entry is only for reading. A field that it does not have is a mistake, not `undefined`.

| Of a ticket | |
|---|---|
| `id`, `title`, `status`, `about` | from its `index.md` |
| `date` | from its folder: `"2026-06-30"` |
| `topics` | a list |
| `open`, `done` | how many tasks |
| `path` | of its `index.md` |

| Of a text | |
|---|---|
| `path`, `title`, `about`, `words` | `words` is how many it has |
| `date` | from its front matter or its name, or `""` |
| `tag` | of its milestone, or `""` |
| `collection` | the name of its collection |
| `ticket` | the one in whose folder it is, or `null` |

Both have `fields`, which are your own. See "Fields" below.

## Pages of your own

A page can collect what belongs together, such as all tickets about security. It gets a place in the bar at the top:

```js
const { site, by, tickets, texts } = require("marginalia");

const security = tickets().where(t => t.topics.includes("security"));

module.exports = site("go-go-goja")
  .page("Security", p => p
    .at("/security")
    .about("What protects a host from the scripts that it runs.")
    .text(c => {
      const open = c.get(security).filter(t => t.open > 0);
      return `**${open.length}** tickets have open tasks.`;
    })
    .section("Newest", s => s
      .list(security.newest().take(3), t => ({ side: t.status })))
    .section("Open tasks", s => s
      .table(security.where(t => t.open > 0), {
        Ticket: t => `[${t.id}](/ticket/${t.id})`,
        Open: t => t.open,
      }))
    .section("Everything", s => s
      .folders(security, by.year, f => f.order("newest"))
      .facts({ Texts: c => c.get(texts()).length, Day: c => c.today })));
```

`tickets()` and `texts("Reports")` are **queries**: each describes a list, and is not the list itself. `texts()` has the texts of all
collections. A word gives a new query and leaves the old one as it was, so `security` can be used four times.

| Of a query | What it does |
|---|---|
| `where((x, c) => …)` | only these entries |
| `order(…)`, `newest()` | their order, as in a collection |
| `take(3)`, `take(c => …)` | only the first ones |

| In a page | What it does |
|---|---|
| `at("/security")` | its address; it must not be one that Marginalia has already |
| `about("…")` | a sentence below its title |
| `param(…)` | something that a reader can set, see below |
| `text(…)` | Markdown, or a function that gives it |
| `list(query, (x, c) => …)` | a line for each entry. The function can give `{ to, title, side, about }` and leave out what is to stay as usual. `to` is an address or an entry |
| `table(query, { Title: (x, c) => … })` | a row for each entry, with these columns, in Markdown |
| `folders(query, rule, f => …)` | the entries in folders, with the same words as in a list of tickets |
| `facts({ Name: c => … })` | a name and a value in each line; without a value there is no line. A function can give all of them |
| `section("Title", s => …)` | a part with a title, and all these blocks in it again |

The functions get the context `c` as their last argument. `c.get(query)` gives the entries of a query, `c.params` what the reader has set, and
`c.today` the day, such as `"2026-12-31"`. A page is made anew for each request and when a file changes.

A script gives text and no HTML: `<b>` appears as it is written. An address in `to` begins with `/`, `http://` or `https://`.

## What a reader can set

A page can have a slider, a choice and a check box:

```js
const { site, tickets, param } = require("marginalia");

const many = param("many", p => p.range(5, 50, 5).label("How many"));
const status = param("status", p => p
  .choice("any", "active", "complete"));
const open = param("open", p => p.toggle().label("With open tasks"));

const wanted = tickets()
  .where((t, { params }) =>
    (params.status === "any" || t.status === params.status) &&
    (!params.open || t.open > 0))
  .newest()
  .take(c => c.params.many);

module.exports = site("go-go-goja")
  .page("Recent work", p => p
    .at("/recent").param(many).param(status).param(open)
    .list(wanted, t => ({ side: `${t.id} · ${t.status}` })));
```

| In a parameter | What it does |
|---|---|
| `range(from, to, step)` | a slider; without `step` it moves by 1 |
| `choice("a", "b")` | one of these texts |
| `field("subject")` | one of the values of this field, or `""` for all; see "Fields" below |
| `toggle()` | yes or no |
| `label("…")` | what stands beside it; without it, the name |
| `start(…)` | the value until the reader sets another; usually the first one, or no |

What is set stands in the address, `/recent?many=20&status=active`, so that a link leads to exactly this list. A value there that the
parameter does not allow counts as not set.

## Words that become links

In a text, names of files and of the source are links already. A rule in the script can add other words, such as the names of tickets:

```js
const { site } = require("marginalia");

module.exports = site("go-go-goja")
  .link("ticket", l => l
    .match(/\bX?GOJA-\d+\b/)
    .to((m, repo) => repo.ticket(m[0]))
    .hint((m, t) => `${t.title} (${t.status})`)
    .must())
  .link("standard", l => l
    .match(/\bRFC ?(\d{3,5})\b/)
    .to(m => "https://www.rfc-editor.org/rfc/rfc" + m[1]))
  .link("plan", l => l
    .match("the plan")
    .within("docs/**")
    .to("/doc/docs/plan.md"));
```

| In a link | What it does |
|---|---|
| `match(/…/)`, `match("…")` | which words: a pattern, or exactly this text |
| `to((m, repo) => …)` | where they lead: an address, or an entry. If it gives nothing, this rule makes no link |
| `hint((m, x) => …)` | the first line of the card that appears when the pointer rests on the words; `x` is what `to` has given |
| `must()` | `marginalia check` reports words that this rule finds and that lead nowhere |
| `within("docs/**")` | only in these files |

`m` has what the pattern has matched, as in JavaScript: `m[0]` is all of it, `m[1]` the first part in parentheses, and `m.groups` has the parts
with a name. `repo.ticket("GOJA-068")` gives the ticket with this name, the newest if there are several, and `repo.text("docs/…")` the text
with this path. Both take a function, too, and give `null` if there is none. If texts say `GOJA-036` and the ticket is called
`GOJA-036-MOVE-JS`, then `repo.ticket(t => t.id.startsWith(m[0] + "-"))` finds it.

- The rules count in Markdown and HTML texts, in the labels of their diagrams, in comments, and on your own pages. They do not change the words of a text.
- Each different spelling is asked for once after a change, and the first rule that gives something for it wins. Such a link counts before the name
  of a file or of the source at the same place.
- The search itself runs in Go. So a pattern cannot look at what stands around it, with `(?<=…)` or `(?=…)`, and cannot repeat a part of
  itself with `\1`. Let it match all that matters: `/PR #(\d+)/` and not `/#(\d+)/`, which would also find an issue.

## Cards

When the pointer rests on a link for half a second, a card says what is there. Marginalia knows something about each kind:

| Kind | The card without a script |
|---|---|
| `symbol` | what it is, its comment and code, who calls it, where it is explained |
| `word` | what the glossary says |
| `file` | the lines that the link names, or the comment at the beginning of the file |
| `text` | title, `Summary` or first paragraph, path and number of words; also in the list of files; for a link to a heading, the beginning of this section; in an HTML text also a figure or a paragraph with an `id` |
| `ticket` | title, summary, status and tasks; also when the pointer rests on a ticket in the list of files at the left |
| `commit` | subject, date and number of files |

A script can add something, or show something else:

```js
const { site, tickets } = require("marginalia");

module.exports = site("go-go-goja")
  .card("ticket", c => c
    .text(t => `**${t.title}**`)
    .facts({
      Status: t => t.status,
      Begun: t => t.date,
      "Open tasks": t => t.open || null,
    })
    .text((t, { get }) => {
      const same = get(tickets()).filter(x => x.date === t.date);
      return `${same.length - 1} other tickets began on this day.`;
    }))
  .card("symbol", c => c
    .where(s => s.path.startsWith("pkg/xgoja/"))
    .own()
    .text("Part of xgoja. See `pkg/xgoja/doc.go`."));
```

| In a card | What it does |
|---|---|
| `where(x => …)` | only for these. Of the cards for one kind, the first that fits is used |
| `own()` | the place of what Marginalia shows without a script. Without this word, the card replaces it |
| `text`, `facts`, `list`, `table`, `folders`, `section`, `use` | the blocks of a page. In `text` and `facts`, the function gets what the link leads to, and then the context |

What the functions get:

| Kind | Fields |
|---|---|
| `ticket`, `file` | the same as in `tickets()` and `sidebar` |
| `text` | the same as a document in a `view`: the fields of `texts()`, and `name`, `front` and `sections` |
| `symbol` | `name`, `kind`, `path`, `line` and `about`, which is the comment above it |
| `word` | `word`, `about`, `url` and `from` |
| `commit` | `id`, `subject`, `date`, `about` and `files`, a number |
| the name of a `link` | `word`, as it stands in the text, and `to` |

- `c.from` in the context is the path of the text with the link. It is `""` in the list of files.
- The name of a `link` works like a kind, as does that of a `view` further below: `card("standard", …)` is for the links of the rule `standard`, also if they lead to another server. It
  counts before the card of the kind.
- The `hint` of a link is the first line of its card.
- The functions run when the pointer rests, and may take half a second.

So a card can say what a document is for, and what is in it:

```js
const { site } = require("marginalia");

module.exports = site("Marginalia")
  .card("text", c => c
    .where(d => d.front.DocType === "design-doc")
    .own()
    .facts({
      Status: d => d.front.Status,
      "When to use": d => d.front.WhenToUse,
    })
    .text(d => d.sections
      .filter(s => s.level === 2)
      .map(s => `- ${s.title}`)
      .join("\n")));
```

## Kinds of documents

A view says how documents of one kind are shown. This one is for diaries of docmgr: the newest step comes first and is open, and all others are closed.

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
        Changed: d => d.front.LastUpdated?.slice(0, 10),
      }))
    .section(/^Step \d+/, s => s
      .order("newest")
      .about(x => commit.exec(x.text)?.[1] ?? "no commit")
      .fold((x, all) => x !== all.at(-1)))
    .section(/^(Prompt Context|Technical details)$/, s => s.fold()));
```

| In a view | What it does |
|---|---|
| `files("…", "…")` | which documents. The first view that fits a document is used |
| `head(h => …)` | what stands above the text: the blocks of a page, and `own()` for the usual line with ticket and date |
| `section(/…/, s => …)` | what happens to the sections whose title fits the pattern, or is exactly this text |

| For a section | What it does |
|---|---|
| `fold()`, `fold((x, all) => …)` | closed at first: all of them, or those for which the function says `true` |
| `hide()`, `hide((x, all) => …)` | left out. A line above the text says how many, and shows them when it is pressed |
| `order("newest")` | the last one comes first. It can also be a function that compares two sections |
| `about((x, all) => …)` | a sentence below the title |

`all` has the sections that fit, in the order of the file. A section has `title`, `level`, `line`, `words` and `text`. The last two count everything
below the title, with the sections inside of it. A document has the same fields as in `texts()`, and `name`, `front` and `sections`.

- **A view does not change the text.** Comments stay at their lines, and **Source** shows the file as it is.
- Only the sections that fit change places, among those with the same section around them. All others stay where they are.
- A section with an open comment is neither closed nor left out, because somebody has to answer it. A link to a place in a closed section opens it.
- The title of the whole document, with one `#`, cannot be closed or left out.
- The name of a view works in `card("Diary", …)`: that card is for links to these documents, and counts before `card("text", …)`.
- In HTML texts, `head` works, and `sections` is empty.

## Names of the source

`symbols("pkg/server/*.go")` is a query like `tickets()`. It has the functions, types, constants and so on that these files define:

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
      Comment: s => s.about.split("\n")[0],
    }));
```

A symbol has `id`, `name`, `kind`, `path`, `line` and `about`, the comment above it. The kinds are `function`, `type`, `macro`, `constant`, `variable`
and `label`. In the `to` of a link, `repo.symbol("Meaning")` gives the symbol with this name, or `null`.

Some names are only known when a compiler has read the source, some seconds after the start. Then the pages are drawn again.

If several symbols have the name of a word in a text, Marginalia prefers functions to types and so on, and then takes the first. `choose` can decide
otherwise:

```js
const { site } = require("marginalia");

const ordinary = new Set(["run", "main", "init", "test"]);

module.exports = site("Glimmung OS")
  .source(s => s
    .only("boot", "nucleus")
    .choose((word, all, text) => {
      if (ordinary.has(word)) return null;
      const near = all.find(n => text.includes(n.path.split("/")[0]));
      return near ?? all[0];
    }));
```

It gets a word, all symbols with this name, and the whole text. `all[0]` is what Marginalia would take. The function gives one of them, or `null` for no
link. It counts for texts, comments and own pages, and not for links inside of the source, which a compiler decides. Here a symbol has no comment:
`about` is empty.

## Names in the list of files

The list at the left shows names of files, and some of them are long: `01-which-code-is-indexed-and-what-a-change-costs.md`. A rule
in `.sidebar(…)` can put the title of a document there, or anything else that is known of it:

```js
const { site } = require("marginalia");

module.exports = site("Marginalia").sidebar(b => b
  .file("ttmp/**/{README,index,tasks,changelog}.md", f => f
    .label(d => d.name.replace(".md", "")))
  .file("ttmp/**/*diary*.md", f => f
    .label("Diary")
    .side(d => d.front.LastUpdated?.slice(0, 10)))
  .file("ttmp/**/*.md", f => f
    .label(d => d.title)
    .side(d => d.front.Status)));
```

`file(pattern, …)` is a rule for the files that fit the pattern. The first rule that fits is used, so special patterns stand before
general ones. `label` is what stands there in place of the name, and `side` is a short text in small letters at the right. Both take a
text or a function. If a function gives nothing, the file keeps its name.

| Of a file in the list | |
|---|---|
| `path`, `name` | `name` is the last part of the path |
| `title` | the line `Title:` at its top, or its first heading, or `""`; only a text has one |
| `front` | what stands between the `---` lines at its top, with the names from there: texts and lists |
| `ticket` | the one in whose folder it is, or `null` |

- The path appears when the pointer rests on the line. The field above the list finds a file by its path and by its label.
- If two files in one folder have the same label, their names stand behind it in small letters.
- The order stays that of the paths, and where files from everywhere stand together, such as below "Changed", the path stays, too.

## What Ctrl-K finds

Ctrl-K, or ⌘K on a Mac, opens a window that finds pages, tickets, texts, names of the source, files, commits and places inside of texts, the
best first. Conditions such as `status:active` are in "Fields" below. `.search(…)` adds entries of your own. This one is found by its title:

```js
const { site } = require("marginalia");

module.exports = site("Glimmung OS")
  .search("Shortcuts", f => f
    .entry("How to build the kernel", "/doc/docs/build.md"));
```

An entry can do something else than open a page. `copy` puts a text on the clipboard, and `beside` opens a second view to the right of the first:

```js
const { site } = require("marginalia");

module.exports = site("Glimmung OS")
  .search("Shortcuts", f => f
    .entry("Run all tests", { copy: "make test", words: "check verify" })
    .entry("Read the scheduler", {
      to: "/doc/docs/scheduler.md",
      beside: "/src/kernel/sched.c",
    })
    .start());
```

The name of a kind that Marginalia has already, such as `"ticket"`, says what of it is found and what comes first:

```js
const { site } = require("marginalia");

module.exports = site("Glimmung OS")
  .search("ticket", f => f.rank(t => (t.open ? 1.5 : 1)))
  .search("file", f => f.where(x => !x.path.startsWith("vendor/")));
```

Entries can come from a query, and can answer what is typed. With this script, `315` and Enter opens the journal entry with this number:

```js
const { site, texts, tickets } = require("marginalia");

module.exports = site("Glimmung OS")
  .collection("Journal", c => c.files("journal/*.md"))
  .search("Open tasks", f => f
    .entries(tickets().where(t => t.open).newest(), t => ({
      title: `${t.open} tasks: ${t.title}`,
      side: t.id,
    })))
  .search("Journal", f => f
    .answer((typed, c) => /^\d+$/.test(typed) &&
      c.get(texts("Journal")).find(x => x.path.includes(`-${typed}-`))));
```

| In a search | What it does |
|---|---|
| `entry("…", to)` | a line with this title. `to` is an address, or an object with more about the line |
| `entries(query, (x, c) => …)` | a line for each entry of a query. The function can give what is to be different in it |
| `answer((typed, c) => …)` | asked for each typed letter. It gives a line, an entry, a list of them, or nothing. They come first |
| `start()` | the lines are there before anything is typed |
| `where((x, c) => …)` | only these are found |
| `rank((x, c) => …)` | a number: 1 is usual, and with 2 an entry counts twice as much |

The first four are for kinds of your own. In `where` and `rank`, `x` is this:

| Kind | What the rule gets |
|---|---|
| `ticket`, `text`, `file`, `symbol` | the same as in `tickets()`, `texts()`, `sidebar` and `symbols(…)` |
| `passage`, a place inside of a text | the text |
| `page` | `to`, `title` and `side`, the folders above it |
| `commit` | `id`, `subject` and `date` |
| a kind of your own | the entry of the query; for `entry(…)`, the line |
| records | the record, see "Things inside of texts" below |

| In a line | |
|---|---|
| `title`, `side`, `about` | as in a list on a page |
| `to`, or `copy` | where it leads, or the text that it copies. A line has one of them |
| `beside` | what opens to the right of it |
| `words` | other words by which it is found: a text or several |

What has the typed words at its beginning is worth 0.8, and 0.6 if they stand at the beginning of a word further behind. A rank multiplies this. So
with 1.5 for open tickets, one of them with the word later in its title comes before a closed one that begins with it.

- There is one `.search(…)` for each kind. A second one is a mistake, so that the order of files does not matter.
- For files, names and commits, `where` and `rank` are asked about the best 200 that were found. There are too many to ask about all.
- To see what comes out, ask in a script: `open().search("idle", { kind: "ticket" })`. See `marginalia help live`.

## Fields

Ctrl-K has conditions: `status:active wake` finds only what belongs to active tickets. `status` is a **field**, which has a name and, for each
ticket, its values. Some are there without a script: `status`, `topic` and `ticket` of tickets, and `collection` of texts. A script can add
others. What kind of work a ticket is may stand in its name, as in `BUG-12`:

```js
const { site } = require("marginalia");

module.exports = site("Glimmung OS")
  .field("kind", "ticket", t => t.id.split("-")[0].toLowerCase());
```

Now `kind:bug` can be typed. `field` takes the name, what has it, and a function that gives the value. It can also give a list, or nothing:

```js
const { site, tickets, param } = require("marginalia");

const SUBJECTS = { power: /power|idle|wake/i, network: /tcp|wifi/i };
const subject = param("subject", p => p.field("subject"));

module.exports = site("Glimmung OS")
  .field("subject", "ticket", t =>
    Object.keys(SUBJECTS).filter(k => SUBJECTS[k].test(t.title)))
  .field("type", "text", d => d.front.DocType)
  .tickets(t => t.folders(x => x.fields.subject))
  .card("ticket", c => c.own().facts(t => t.fields))
  .page("Power", p => p
    .at("/power")
    .list(tickets().where(t => t.fields.subject.includes("power"))))
  .page("By subject", p => p
    .at("/by-subject")
    .param(subject)
    .list(tickets().where((t, c) => !c.params.subject ||
      t.fields.subject.includes(c.params.subject))));
```

- Every other rule reads the values in `fields`. Each is a list, which can be empty. A name that no field has is a mistake.
- **What belongs to a ticket has its fields**: the texts and files in its folder. So `subject:power` finds them, too. If a text has values by a
  rule of its own, only these count. The same name can be said for tickets and for texts.
- `facts` with a function shows all fields, also one that is added later.
- `p.field("subject")` in a `param` offers the values that there are, and at first none of them. Then the parameter is `""`.

A field of texts gets the document with `front`, `sections` and `text`, which is the whole file. It is computed again only when this file changes.
Therefore it cannot ask for the `ticket`, which can change without it.

| Typed | What it finds |
|---|---|
| `status:active` | everything with this value, the newest first |
| `status:active wake` | the same, but only with this word |
| `subject:"deep idle"` | a value with a blank |
| `ticket:power` | if no value is exactly this: each with a word that begins like it, such as `OS-POWER-7` |
| `subject:` | everything that has a subject |

The window helps: after `sub` there is a line `subject:`, and after `subject:` a line for each value with the number of things that have it.
Commits, pages and names of the source have no fields, and a condition leaves them out. A word with a colon that is no field, such as `std::sort`,
stays a word.

## Things inside of texts

The steps of a diary, the decisions in a guide or the tasks in a list are **records**: each gets a title and an address, and becomes a kind of its
own in Ctrl-K. This rule makes a record of each heading that begins with "Decision":

```js
const { site, records } = require("marginalia");

module.exports = site("Glimmung OS")
  .records("Decisions", "docs/**/*.md", d => d.sections
    .filter(x => /^Decision/.test(x.title))
    .map(x => ({ title: x.title, to: x })))
  .page("Decisions", p => p
    .at("/decisions")
    .list(records("Decisions").newest()));
```

`records` of the site takes a name, a pattern for the files or a list of them, and a function. It gets each document, and gives a list. `records`
of the module is a query, as `tickets()` is.

A rule can give more than a title, and other rules can read it. A field makes it something to type:

```js
const { site } = require("marginalia");

const HASH = /\b[0-9a-f]{7,40}\b/g, TASK = /^- \[(.)\] (.*)/;

module.exports = site("Glimmung OS")
  .records("Steps", "ttmp/**/*diary*.md", d => d.sections
    .filter(x => /^Step \d/.test(x.title))
    .map(x => ({
      title: x.title, to: x, commits: x.text.match(HASH) ?? [],
    })))
  .field("commit", "Steps", r => r.commits)
  .search("Steps", f => f.rank(r => (r.commits.length ? 1.2 : 1)))
  .records("Tasks", "**/tasks.md", d => d.text.split("\n")
    .map((line, i) => {
      const [, mark, title] = TASK.exec(line) ?? [];
      return title && { title, to: i + 1, done: mark === "x" };
    }))
  .field("task", "Tasks", r => (r.done ? "done" : "open"));
```

With `commit:13d14c3`, a reader finds the step that tells about this commit, and with `task:open battery` what is still to do.

| In a record | |
|---|---|
| `title` | needed |
| `to` | a section, the number of a line, or an address. Without it, the record leads to its document |
| `side`, `about` | as in a list on a page. Without `side` it is the name of the ticket |
| `date` | such as `"2026-12-31"`; without it, that of the document or of its ticket |
| other names | what you like |
| `path`, `ticket`, `fields` | are there for other rules, and cannot be given |

- Something in the list that is `null`, `undefined`, `false` or an empty text is left out.
- A rule may take half a second for one document. Its result is kept until this file changes, so it cannot ask for the `ticket`. Other rules can,
  with `r.ticket`.
- A mistake in one document leaves out only the records of this one. The window and `marginalia config` name it.
- `where` and `rank` in a `.search(…)` with the same name count for the records. Words in the text of a section are found as "In the texts".
- A program for `marginalia run` can use both: `m.get(records("Steps"))`, and `fields`. See `marginalia help live`.

## Several files

A folder `.marginalia.d` can take the place of the one file. All `.js` files directly in it describe the repository, in the order of
their names. Each exports a function that gets the site. Files in a folder below it are only for `import`:

```js
// .marginalia.d/10-texts.js
export default s => s
  .collection("Reports", { files: "reports/*.md", about: "Results." });
```

```js
// .marginalia.d/20-tickets.js
import { by } from "marginalia";
import { monthName } from "./lib/months.js";

export default s => s.tickets(t => t
  .folders(by.month, f => f.title(monthName)));
```

```js
// .marginalia.d/lib/months.js
const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun",
  "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
export const monthName = m => MONTHS[+m - 1];
```

- One of the files may export a site instead: `export default site("Its name")`. Without that, the title is the name of the folder.
- Words that can be said once, such as `lead` and `tickets`, may stand in one file only. Otherwise the order of the files would decide.
- `import` and `require` both work. They load `marginalia`, the packs that come with it, and files of this repository, and nothing else.
- Only one of `.marginalia.yaml`, `.marginalia.js` and `.marginalia.d` can be there.

## Own words

`.use(f)` calls `f` with the place where it stands, so a function can hold what several places need. A **fragment** adds new words:

```js
const { site, by, fragment } = require("marginalia");

const dated = fragment("dated", {
  tickets: {
    byDate(t) {
      t.folders(by.year, f => f.order("newest")).folders(by.month);
    },
  },
});
const usual = s => s.lead("Questions in the margin.").guide("README.md");

module.exports = site("Sample")
  .use(dated, usual)
  .tickets(t => t.byDate());
```

`words()` gives all words of the grammar with a sentence about each, for a tool that wants to show them.

## Packs

A **pack** is a set of rules that many repositories can use. One comes with Marginalia, for the tickets of docmgr:

```js
// .marginalia.d/40-docmgr.js
import docmgr from "marginalia/docmgr";

export default s => s.use(docmgr());
```

`docmgr()` is all of it. Each part can also be used alone: `s.use(docmgr.cards, docmgr.diary)`.

| Part | What it does |
|---|---|
| `tickets` | tickets in folders by day, and above 30 tickets also by month |
| `links` | the ID of a ticket in a text opens the ticket. `GOJA-036` finds `GOJA-036-MOVE-JS`, too |
| `cards` | cards for tickets, and for their tasks, changes, guides and references |
| `diary` | diaries begin with the newest step, and the others are closed |
| `files` | titles in place of names in the list of files |
| `now` | a page "Now": tickets with open tasks, and active ones where nothing is left to do |

**A repository that has tickets and no script uses this pack by itself.** To see tickets without it, write `packs: []` in `.marginalia.yaml`.
A script has to name the pack, as above. If a collection has the address `/now` already, it keeps it, and the page of the pack is left out.

What the repository says takes the place of what a pack says with the same word. So this one has folders by topic, and everything else from
the pack. It makes no difference which of the two comes first, or in which file they are:

```js
import { site, by } from "marginalia";
import docmgr from "marginalia/docmgr";

export default site("go-go-goja")
  .use(docmgr())
  .tickets(t => t.folders(by.topic))
  .card("ticket", c => c
    .where(t => t.topics.includes("security"))
    .text(t => `**${t.title}**: ask before you change it.`));
```

| Word | If a pack and the repository both have it |
|---|---|
| `tickets`, `source`, `lead` and others that are said once | that of the repository counts, as a whole |
| `page`, `link`, `view`, `search` and `collection`, which have a name | one with the same name counts as a whole, for a page also one with the same address. The others stay |
| `card`, and the rules in `sidebar` | those of the repository are tried first, and then those of the pack |

If two packs have the same, and the repository does not say it, this is a mistake. `marginalia config` shows which parts of a pack are used, and what
takes their place.

To change a pack, copy it into the repository. `marginalia pack copy docmgr` writes it to `.marginalia.d/docmgr`, and says what to write in the script.
A copy stays as it is when Marginalia is updated. `marginalia pack list` shows all parts.

`pack(…)` makes one of your own. Its files belong to the repository, so several repositories can have a copy:

```js
import { site, pack } from "marginalia";

const house = pack("house", p => p
  .part("rfc", "RFCs open at their editor", s => s
    .link("rfc", l => l
      .match(/\bRFC ?(\d+)\b/)
      .to(m => "https://www.rfc-editor.org/rfc/rfc" + m[1])))
  .part("words", "the words of our manual", s => s
    .glossary("docs/glossary.yaml")));

export default site("Sample").use(house.rfc, house.words);
```

`part` takes a name, a sentence for those who look for it, and a function that gets the site. `house()` would be both parts.

## Explanations for the readers

`doc` says to the readers what something is for. A page, a parameter, the tickets, a collection and a view then have a small question mark
beside their title, and a link has the explanation in its card:

```js
const { site, tickets } = require("marginalia");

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
    .at("/security")
    .text("Nothing yet."));
```

It takes a text in Markdown, an object, or a function that gives one of them. The function is asked each time somebody opens the explanation. `see` is
a file of the repository or an address.

## In an editor

`marginalia types` prints all words with their arguments as TypeScript declarations. An editor such as VS Code then offers the words while you type,
shows the sentence about each, and marks what is wrong:

```text
marginalia types > marginalia.d.ts
```

The script begins with two lines for the editor. For Marginalia they are only comments:

```js
// @ts-check
/// <reference path="./marginalia.d.ts" />
const { site, tickets } = require("marginalia");

module.exports = site("go-go-goja")
  .page("Newest", p => p
    .at("/newest")
    .list(tickets().newest().take(10), t => ({ side: t.status })));
```

With `t.topic` in place of `t.topics`, for example, the editor says: *Property 'topic' does not exist on type 'Ticket'. Did you mean 'topics'?*

- A part in `.marginalia.d` says what it gets: `/** @type {import("marginalia").Part} */` above `export default s => …`.
- An editor does not know the words of a fragment, and marks them.
- The file belongs to the version of Marginalia that has printed it. Print it again after an update.

## Mistakes

A mistake in the description stops the command, and its message names the line:

```text
.marginalia.d: .source() has no "frist". Did you mean "first"?
  It has: first, apart, only, without, use
  at .marginalia.d/20-code.js:2
```

A mistake in a rule shows only when it runs. Then the list is there without folders, the page shows the message above it, and
`marginalia config` has it, too. The other lists keep their folders. A mistake in a rule for names stands above the list of files, and one
in a block of a page stands in its place there. One in `.search(…)` is a line in the window of Ctrl-K, and this kind is found as without the rule.

## Limits

A script runs whenever you start Marginalia in its repository, and nobody asks you before. So it can do very little:

- It has no files, network, programs, timers or environment. `require` reads files of the repository, also through a link only if that stays
  inside.
- Loading it may take 2 seconds, and so may each list, and the names of all files together. A page may take half a second, and so may
  the answer of a `.search(…)` to a typed letter. A search with a regular expression may take
  0.2 seconds. What took too long is tried again after half a minute, or when a file changes.
- Memory has no limit of its own. A script that fills it can stop Marginalia.

A script for `marginalia run` can do more, because a person starts it: `marginalia help live`.

## Changing the script

While the server runs, you can change the script and look at the page: the new rules take the place of the old ones as soon as a file is
saved. This holds for each file that the script imports, and for files that come into `.marginalia.d` or leave it.

- If there is a mistake in it, the page shows the message at its top, and the rules from before still count.
- If the settings are others than at the start, such as another title or another collection, the page says that Marginalia has to be started
  again. Until then, all of the old script counts.
