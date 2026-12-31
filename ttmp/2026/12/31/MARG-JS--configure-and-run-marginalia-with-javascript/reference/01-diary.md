---
Title: Diary
Ticket: MARG-JS
Status: active
Topics:
    - marginalia
    - go
    - javascript
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/live/live.go
      Note: the direct API
    - Path: repo://pkg/script/run.js
      Note: divides lists into folders
    - Path: repo://pkg/script/script.go
      Note: loads and limits a script
    - Path: repo://ttmp/2026/12/31/MARG-JS--configure-and-run-marginalia-with-javascript/scripts/02-examples.sh
      Note: runs every example
    - Path: repo://ttmp/2026/12/31/MARG-JS--configure-and-run-marginalia-with-javascript/scripts/04-folder.sh
      Note: cases for a folder of scripts
    - Path: repo://ttmp/2026/12/31/MARG-JS--configure-and-run-marginalia-with-javascript/scripts/facts/main.go
      Note: limits of goja
    - Path: repo://ttmp/2026/12/31/MARG-JS--configure-and-run-marginalia-with-javascript/scripts/live/main.go
      Note: the direct API
    - Path: repo://web/src/pages/lists.tsx
      Note: lists and folders on the page
ExternalSources: []
Summary: 'How the guide for the JavaScript API came about: the spike, the wrong turns, and the wishes that were added'
LastUpdated: 2026-12-31T11:01:20.049025713-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

This diary records how the guide for a JavaScript API of Marginalia was made: what was tried, what was wrong at first, and what a
reviewer should look at.

## Step 1: Reading, a spike, and the guide

The question was whether a repository can describe its folders, pages and links in JavaScript, with go-go-goja. I read Marginalia and
go-go-goja first, and then wrote a small program outside of Marginalia, the *spike*. It runs the examples of the guide on the 149
tickets of go-go-goja, so that no example and no message in the guide is invented.

The result is the guide in `design-doc/`. Nothing in Marginalia itself was changed.

### Prompt Context

**User prompt (verbatim):**

```text
Ok, let's add a go-go-goja JS API to configure / run the system.

For exampe, i would like to be able to specify how to create subdirectories
for like, copious amounts ot tickets, or be abl eto create index pages, or
which symbolsl to turn into what, etc...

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

Create a new docmgr ticket for that and Create  a detailed analysis / design /
implementation guide that is for a new intern, explaining all the parts of the
system needed to understand what it is, with prose paragraphs and bullet point
sand pseudocode and diagrams and api references and file references. It should
be very clear and technical. Store in the ticket and the nupload to remarkable.
```

(The lines are wrapped here. The part from "Create a JS API" to "etc..." was pasted text.)

**Assistant interpretation:** A ticket and a guide for a newcomer. No implementation yet.

**Inferred user intent:** Decide about the form of the API before it is built, with a document that somebody else could build from.

### What I did

- Read `pkg/config`, `pkg/project`, `pkg/names`, `pkg/server`, `pkg/repo` and the page in `web/src`, at `c83e154`.
- Read `pkg/engine` and `pkg/runtimeowner` of go-go-goja.
- Wrote `scripts/spike/` (grammar, run, host), `scripts/live/` (the direct API) and `scripts/facts/` (limits of goja).
- Wrote 15 examples and 9 scripts with one mistake each, and ran them with `scripts/02-examples.sh`.
- Measured with 149, 2,086 and 10,132 tickets, and the size of the program with `scripts/03-size.sh`.

### Why

A guide without a running program would have contained at least five statements that are wrong. They are listed below.

### What worked

- One table of words gives the builders, the messages and later the declarations for an editor.
- 149 tickets are divided into folders in 3.6 ms, and handing them over takes 1.6 ms.
- The answers of an agent reach a comment through `marginalia/live`, on a repository made for the test.

### What didn't work

- **`vm.Interrupt` does not stop a regular expression.** `/^(a+)+$/` on 28 letters ran for 29 s with a limit of 200 ms. goja looks for an
  interrupt between two instructions, and a search is one instruction. `regexp2.DefaultMatchTimeout` of the library below it helps: 300 ms.
- **No reply was written, and no error appeared.** `c.line === 2` was false for a comment on line 2, because `Thread.Line` is a pointer
  in Go, and goja shows a pointer as an object.
- **Two folders had one address.** I made small letters of the keys, and go-go-goja has both `XGOJA-018` and `xgoja-jsverbs-…`.
- **The index of words counted a ticket twice** if a title has a word twice. The keys go through a `Set` now.
- **`Object.freeze` was slow:** 54 ms for 2,086 tickets, 20 ms with a Proxy that refuses to write.

### What I learned

- Three tickets of go-go-goja have the same name. Only the folder on the disk identifies a ticket.
- Go's own structures in a script are writable. `ticket.title = "mine"` changes the data of the server.
- Go refuses lookbehind in a pattern with the message "invalid named capture", which does not help anybody.

### What was tricky to build

Links are found in the browser today, but the functions of a script live in the server. Sending patterns to the browser would let a
foreign repository block the reader's page. The guide sends the *spellings* that the server has found, as it does for symbols already.

### What warrants a second pair of eyes

- A script runs without a permission, although its memory has no limit.
- The order of the locks: rules must never run inside of `Project.Work()`.
- The timer of the limit can fire just after a script has ended (see `limited` in the guide).

### What should be done in the future

The twelve steps in `tasks.md`, if the guide is accepted.

### Code review instructions

```text
cd scripts
./01-build.sh /tmp/marg-js
./02-examples.sh /tmp/marg-js PATH-OF-GO-GO-GOJA
```

Start with `spike/grammar.js`, then `spike/run.js`.

## Step 2: Cards and kinds of documents

While the guide was being written, a list of wishes arrived. Two of them belong into the API: what a card shows, and how a kind of
document is shown. They are in the spike and in the guide now. The other six change the page or the commands for everybody. They are
in the new ticket MARG-UX.

### Prompt Context

**User prompt (verbatim):**

```text
Features I am thinking of whilie using:

- add a "show in finder" option for files
- add "queuing comments" to send at once
- allow wiating / pending on subfolders (and exclusive lock / getting warnigns)
- hovering over code link (or link in general) shows the relevant part in a
  hoveer window (like functions)

- allow the JS API to specify tooltips for links / types of documents (say, a
  link to a ticket document could show information about the tickeet and such)
- allow the JS API to configure / override / extend the tooltips for say,
  source links or symbol links
- the "explained in" in the Outline on code files for example, do they apply to
  the whole file? symbols in it? then we should highlight which parts things
  belong to
- if a comment was created by highlighting, the highlighted section should be
  "visible", so we can see exactly what was commented upon.
- configuring out a type of document is rendered as well (in case for example I
  want to render diaries or their metadata in a certain way)

Some of these are JS API related and could be integrated/modify into your
current design, others you should note in a "UX improvement" ticket's idea list
(so we can come back to it later)
```

**Assistant interpretation:** Extend the design with cards and views. Write the others down, and build none of them.

**Inferred user intent:** Keep the ideas without losing the thread of the present work.

### What I did

- Added `card` and `view` to the grammar, and the examples `14-cards.js` and `15-diary.js`.
- Let pages, cards and heads use the same blocks, with `own()` for what Marginalia shows itself.
- Created MARG-UX with one entry for each wish.

### What didn't work

- `order("newest")` for a whole view moved the section "Goal" of a diary to the end. The order belongs to the sections that fit one
  pattern. They change places among themselves, and the others stay.
- Card and view looked broken for a while. My own `grep` had removed the line with the result.

### What I learned

"Explained in" stands for the whole file: `Project.OfFile` looks for texts that contain the *name of the file*. Line numbers in these
texts are thrown away.

### What warrants a second pair of eyes

A view must not change the text, because comments remember lines and words. This excludes some ways of rendering a document.

## Step 3: Second reading

I reread the whole guide after the additions. The reading and one more run of the spike found these mistakes:

- The card for a link to a *document of a ticket*, one of the wishes, had no example. `14-cards.js` has it now, with the ticket behind
  `d.ticket`.
- The guide claimed two limits, but the spike had only one of them. Now it has both, with the protection against a late timer. The
  slow pattern in a rule ends with "match timeout after 200ms" and the place in the script.
- My edit of the spike failed once without my noticing, and the slow pattern ran for two minutes, until I stopped it. Tests of a limit
  now run below `timeout`.
- A mistake in the colours of source code was reported in the meantime. It is entry 7 of MARG-UX, with a tried rule.

After the changes, all examples gave the same output as before.

## Step 4: A folder with several files

One file can become long. The wish was a folder `.marginalia.d` whose files can import each other. The design has it now, and the spike runs
it. The guide got a section "Several files", example 16, two decisions, and an open question about the recognition of file names.

### Prompt Context

**User prompt (verbatim):** "allow .marginalia.d to contain multiple JS files (that can import) instead of a single file"

**A question that came shortly after (verbatim):** "is the list of supported files / how links are parsed something exposed in the JS API?"

**Assistant interpretation:** Every file directly in the folder is a part of the site, and `import` works between them. The question gets an answer
(no) and becomes open question 6 with a proposal. It does not change the design yet.

**Inferred user intent:** Large settings stay readable, and one can add a page by adding a file.

### What I did

- `scripts/spike/main.go` loads one file or a folder, with a loader of its own and `pkg/tsscript` of go-go-goja for `import`.
- `scripts/spike/grammar.js` joins the parts, and refuses what would depend on their order by accident.
- `scripts/04-folder.sh` tries 16 cases, most of them mistakes. `scripts/examples/16-folder/` is the example.
- All earlier examples gave the same output as before, apart from the message for a module that does not exist.

### What didn't work

- **The size of the program was measured wrongly.** `03-size.sh` imported the libraries without calling them, and the linker left out what nobody
  calls. The translator seemed to cost 16 KB. With real calls it is 4.0 MB, and the engine costs 0.8 MB instead of 0.7.
- **`require("./tools/pages.js")` stood in the guide, but the spike could not load any file.** It can now.
- A review of the pull request found two mistakes in the spike: the keys `.`, `..` and `-` were not changed for addresses, although the guide
  describes it, and `take(0)` gave everything. Both are repaired and tried in `04-folder.sh`.
- An edit script of mine wrote its own text over the guide. The guide had no uncommitted changes, so the commit had all of it.

### What I learned

- `require` of goja_nodejs looks at symbolic links on the disk, relative to the folder where the program was started, before it asks the loader.
- `BundleVirtualEntryFS` in go-go-goja reads a file with a full path from the disk, although it gets a file system of its own.

### What warrants a second pair of eyes

`tickets`, `source`, `lead` and `guide` may stand in one part only. This is stricter than necessary, and easier to loosen later than to tighten.

### Code review instructions

```text
cd scripts
./01-build.sh /tmp/marg-js
./04-folder.sh /tmp/marg-js PATH-OF-GO-GO-GOJA
```

## Step 5: Names in the list of files

The list at the left shows file names, and long ones fill three lines. A script can now say what stands there: the title of a document, something
from its metadata, or a fixed word. The first half of the request, the width of the two side columns, is entry 9 of MARG-UX.

### Prompt Context

**User prompt (verbatim):**

```text
UX: make the outline sidebar resizable (as well as the browser side bar on the
left, which can also be collapsed
Also make sure the JS API can configure how a file is represented in the
sidebar, instead of just the file name (for example, Markdown title, or from
the markdown metadata)
```

**Assistant interpretation:** "UX:" means the list of ideas, as for the earlier wishes. The names belong into the design of the API.

**Inferred user intent:** Find a document in the list by what it is about.

### What I did

- `sidebar` with `file`, `label` and `side` in the grammar, `_labels` in `run.js`, `labelled` in `main.go`, and `examples/17-sidebar.js`.
- Tried it on three repositories, with 63, 1,049 and 1,331 files. No function failed. 0, 19 and 128 files have no title and keep their names.

### What didn't work

- The first version took 105 ms for 1,049 files, because it searched the ticket of each file in the whole list. With a table it takes 36 ms.
- A misspelled field gave the same message for each file. The page has to show it once for each rule.

### What I learned

Labels are not unique within a folder: in the largest repository it happens in 14 folders. The page then has to show the file name as well.

## Step 6: A script in place of YAML

The guide was a design until here. Now its steps 1 to 4 are in Marginalia, beginning with what a script needs first: tickets with a date and topics,
and a package that runs `.marginalia.js` or the files of `.marginalia.d`. A script can say all that the YAML file can, and gives equal settings.

### Prompt Context

**User prompts (verbatim), three in a row:**

```text
ok after all this work, how would you proceed?
```

```text
is the first JS API slice delimited in the doc? How "thin" is it?
```

```text
Ok, do the  UX, do the 1-4. you can continue pushing to #9
```

**Assistant interpretation:** Build the three repairs of MARG-UX (entries 7, 8 and 9), then steps 1 to 4 of the guide, in pull request 9. The guide
does not call these steps a first slice, but says that they answer the first wish. No step from 5 on, and no names in the list at the left.

**Inferred user intent:** Use the API for the wish that began it, long lists of tickets, before more of it is built.

**Commits:** `b2f8ed3` "Tickets have a date and topics", `7ff5728` "A script in place of .marginalia.yaml, and folders in the data". The repairs of
MARG-UX are `0c4b127`.

### What I did

- `readFront` keeps plain lists. `Ticket` has `Date`, from the name of its folder, and `Topics`.
- `pkg/script`: `grammar.js` and `run.js` come from the spike, without the words that nothing uses yet. `load.go` has the runtime, `require` and the
  messages, `script.go` the limits, `folders.go` the entries and answers.
- `config.Read` takes settings from any file. The script gives JSON with the names of the YAML file.
- `marginalia config` names the script and shows the folders of each list.
- Tried as the guide says: Marginalia's own settings as one script, then as two files. `marginalia config` prints the same rows, except the name of
  the file and the number of files. A misspelled `first` gives the message with file and line.

### Why

- The settings go through JSON and the old decoder, although a second way into `Config` would be shorter in Go. So a default or a check cannot exist
  for one of the two only. `TestSettings` fails if a key of `Config` has no word.
- No common snapshot of the entries yet: folders are its only user, and their result is kept.

### What worked

- Nearly all tests passed at the first run, because the spike had met these cases before: `XGOJA` beside `xgoja`, the keys `.`, `..` and `-`, an
  interpreter that cannot be stopped inside of a search.

### What didn't work

- I expected the oldest ticket first in a test; the list begins with the newest. I also expected `RelatedFiles` from an `index.md` in the ticket. They
  are only read from its other documents. Both times the test was wrong.
- A test wrote a file and asked at once. The answer was the old one: the list of files is kept for one second (`pkg/repo/repo.go`). The other tests
  wait for it, and now this one does.
- `vet: Folder redeclared in this block`: the constant for `.marginalia.d` and the type had one name. The constant is `FolderName`.

### What was tricky to build

- **A timer that fires just when the script ends** would stop the next one. `limited` has a lock for this. `TestLimitThatEndsTogetherWithTheScript`
  runs 3,000 scripts whose limit is about as long as they are, and after each of them the next one has to work.
- **Who asks may go.** The folders are kept for all, so they are computed without the context of the request (`context.WithoutCancel`). Otherwise, one
  closed tab could leave a mistake for the others.

### What warrants a second pair of eyes

- `source` in `load.go`: whether a script can really read nothing outside of the repository. There are tests with a path, a full path and a link.
- A script runs without a question. The reason is in the guide under "No permission for the script", and it has no limit for memory.

### Code review instructions

```text
GOWORK=off go test -race ./pkg/script ./pkg/config ./pkg/project
marginalia config        # in a repository with a .marginalia.js
```

Begin with `pkg/script/script.go`, then `run.js`.

## Step 7: Folders on the page

The lists of tickets and texts now show the folders, and each folder has a page. The first wish of the request works from the script to the address.

### Prompt Context

**User prompt (verbatim):** the third one in Step 6.

**Assistant interpretation:** Step 4 of the guide, with the help page that somebody needs to use steps 2 to 4.

**Inferred user intent:** Find one of many tickets by its month and its name.

**Commit (code):** see the changelog.

### What I did

- `web/src/pages/lists.tsx` has the rows of tickets and texts, the folders in a list, and the page of a folder. `work.tsx` became shorter.
- `folderAt` in `web/src/text/world.ts` finds the list and the way down for an address. `address.ts` has the kind `folder`.
- `pkg/doc/javascript.md`. `TestHelpPage` runs its examples and looks for each word and each field in it.
- `web/e2e/folders.test.ts`, with a repository whose settings are a script.
- Tried on a copy of go-go-goja's texts and Go files: `/tickets/2026/06/XGOJA` shows 33 tickets, the way at the top leads to `06` with 5 folders, and
  it is there again after a reload. The numbers are those of the list at the beginning of the guide.

### What didn't work

- The first run of the browser tests failed in all five cases with "Timeout 8000ms exceeded". The page had not been built: a test had a type without
  the new field, and `| tail` hid that the build ended with an error. The build now runs with `pipefail`.
- The help page said "28 folders on all levels". That was a guess in a text that looks like output. It is 27.
- A help text for the studio named `.marginalia.yaml`, although a script can name the studio, too.
- CodeQL refused the pull request: in the pattern for templates (`highlight.ts`, entry 7 of MARG-UX), `\#` could be read in two ways, and the number of
  ways doubles with each repetition. It could not become slow, because the end of the pattern always fits: 40,000 characters took 0.2 ms. The pattern
  has only one way now. The comparison with TypeScript's parser still finds no wrong colour, in 412,422 tokens.
- A script of mine that wraps long lines made one paragraph of the guide's list of open questions. The diff showed it before the commit.

### What I learned

The list on the first page and on `/tickets` had the ticket's name as key. Three tickets of go-go-goja are called `GOJA-053`. The path of `index.md`
is the key now. The page of a ticket still goes by its name, `/ticket/GOJA-053`, and shows only one of the three. This was so before.

### What should be done in the future

- Step 8: names in the list at the left. Step 11: new rules without a restart.
- An address for each of several tickets with one name.

### Code review instructions

```text
make build test-web test-browser
```

## Step 8: A report about steps 1 to 4, and the order of the rest

Before the other steps, the first four are described in a report for the Obsidian vault, and a second model has read it. The review found mistakes in
the report and two gaps in the code. The order in which the rest is built is not that of the guide, and this entry says why.

### Prompt Context

**User prompts (verbatim), in this order:**

> What's after 4?

> first,  write a detailed project report for the obsidian vault as a deep dive technical analysis blog post using a textbook writing style (no analogies, see skill).
>  Commit and push the bsidian vault when done (go-go-parc vault).    (+ deepseek review)
>
> then, just build the whole lthiing, you're doing great. commit at appropriate intervals and keep a detailed diary as you work (using the diary format from the skill)

**Assistant interpretation:** Write and publish the report. Then build steps 5 to 12 of the guide, with a commit for each part that works.

**Inferred user intent:** Have the complete JavaScript API, and be able to follow afterwards how it came about.

**Commit (code):** N/A, the report is in the vault.

### What I did

- Wrote "Folders from JavaScript rules, and limits for untrusted scripts" for the vault, with two pictures of the page.
- Measured again what it claims: the timer that fires just when a script ends (353 to 436 wrong stops in 200,000 runs without the lock, 0 with it),
  a pattern that needs 0.63 s for 22 letters and 2.21 s for 24, and the folders of go-go-goja at a fixed commit.
- Had it reviewed by DeepSeek. The review is `sources/01-report-review.txt`.

### Why this order

What remains does not depend on each other everywhere. What a reader sees soonest comes first:

1. names in the list of files (a half of step 8): needs no blocks,
2. new rules without a restart (step 11): it helps while trying everything after it,
3. index pages (step 6), because cards and views are made of its blocks,
4. links (step 5), cards (7), views (the rest of 8), parameters and symbols (9), and with each of them its part of the help (10),
5. the direct API (12), which uses all others.

### What didn't work

- The first version of the report mixed two time limits in one table, the one for a search and the one for a list. The review noticed that the numbers
  did not fit together.
- It said that some patterns are slow in goja because of what they contain. goja uses the library regexp2 for every pattern.
- An exercise named the present state of go-go-goja. That repository moves on: a fresh copy has 150 tickets, and the exercise says 149. It
  names a commit now.

### What I learned

The review also found two gaps in the code:

- `TestSettings` compares a setting only with "not empty". A setting with a usual value would not be missed if it had no word.
- When a rule takes too long because the computer is busy, the message is kept until a file changes.

Both are repaired in Step 9.

### What should be done in the future

- Steps 5 to 12, in the order above.

### Technical details

- Report: `Projects/2026/12/31/PROJECT REPORT - Marginalia - Folders from JavaScript rules, and limits for untrusted scripts.md` in the vault.

## Step 9: One handover for all rules, and names in the list of files

The list at the left can show the titles of documents. Behind this is a change that all further steps need: the runtime gets the entries of the
repository once after a change, and every question uses them. Until now, each question about a list brought its own entries along.

### Prompt Context

**User prompt (verbatim):** the second one in Step 8. The wish itself is in Step 5: "make sure the JS API can configure how a file is represented in
the sidebar".

**Assistant interpretation:** The second half of step 8 of the guide, and the common snapshot that the guide calls `fresh`.

**Inferred user intent:** Recognise a document in the list without reading a long file name.

**Commit (code):** "Names in the list of files, and one handover of the entries"

### What I did

- `pkg/script/script.go` has `Script`, which lives as long as the program, and `load.go` has `rules`, one runtime with what it describes. One lock
  belongs to all of it. `fresh` gives the entries to the runtime if `StampAll` has changed.
- `world.go` has what the rules get. A text names its ticket by path, so that `x.ticket` is the same object as the ticket in the list of tickets.
- `labels.go` finds the first rule for each file and asks for all files in one call. `Project.Document` gives title and front matter of any text, also
  of one that belongs to no collection.
- `report.go` makes the rows of `marginalia config`. The command only prints them.
- `FileList.tsx`: `Files` for the files of one place, `Anywhere` for lists in which only the path says which file it is.
- The two gaps of Step 8. A setting has to differ from the usual one in `TestSettings`, and that is checked in nested settings as well. A result that
  took too long is computed again after 30 seconds.

### Why

- **Where does the mistake stand?** Once above the list for each rule. In a repository with 1,030 documents, one wrong field would otherwise give 1,030
  equal messages.
- **Why is a constant text also kept as a function?** The data calls functions "fn 3". If `.label("fn 3")` were a text in the data, it would call one.

### What worked

- `TestTimes` measures a real repository: `REPO=… go test -run TestTimes -v ./pkg/script`. For go-go-goja with 150 tickets and 1,030 documents: loading
  8.4 ms, reading all files 231 ms, handing over 4.4 ms, folders 5.2 ms, names of files 60.3 ms, both again 0.0 ms.
- In the browser test, a title with `<b>` in it appears letter by letter.

### What didn't work

- `vet: load redeclared in this block`: a helper of the tests had the name of the new function. It is `newRules` now.

### What was tricky to build

- **The order of the locks.** The lock of the script is taken first, then those of project and repository. So `Project.Work()` may be called while the
  script's lock is held, and nothing in `project` may ever ask the script.
- **Whoever asks may go.** `call` goes on without the context of the request, for every question. Before, only the folders had this protection.

### What warrants a second pair of eyes

- `Script.fresh` and `tired`: whether each way through them ends with entries and results of the same moment.

### What should be done in the future

- N/A

### Code review instructions

```text
GOWORK=off go test ./pkg/script
marginalia config        # the row "sidebar"
```

Begin with `script.go`, then `labels.go` and `FileList.tsx`.

## Step 10: New rules without a restart

Somebody who writes a rule wants to see at once what it does. Until now they had to stop the server and start it again. Now the page shows the new
rules about half a second after the file is saved.

### Prompt Context

**User prompt (verbatim):** the second one in Step 8.

**Assistant interpretation:** Step 11 of the guide, earlier than there, because it helps with all steps that follow.

**Inferred user intent:** Try rules while looking at the page.

**Commit (code):** "New rules from a script without a restart"

### What I did

- `pkg/script/origin.go`: `origin` remembers from what a script was made: which of the three names there are, the parts, and each file that was asked
  for, with its stamp. `changed` compares, and `renew` loads everything into a new runtime.
- The stamp for the page (`Tree` in `watch.go`) contains the version of the rules. So a page that is open asks again for everything that depends on
  files, now also for the settings, because these say what is wrong with the script.
- `Problems` in `App.tsx` shows the message below the bar.
- `by` and the module itself answer for names that they do not have: `by has no "statuss". Did you mean "status"?`.

### Why

- **Why do new settings not count at once?** Collections, the sources of names and the folder of comments are read at the start, and much is made from
  them. The page says that a new start is needed. All of the old script counts until then. A mixture, new rules with old settings, could name a
  collection that the server does not have.
- **Why does a missing file belong to what is remembered?** `import "./lib/x.js"` fails, somebody creates `x.js`, and only this file is new.

### What worked

- 20 goroutines ask for folders and names for 1.2 seconds while an imported file changes again and again, with `-race`. Each answer has its folder.

### What didn't work

- My first version kept the old stamps of files that the failed attempt had not asked for. If one of them had changed as well, the comparison would have
  found a change every 200 ms and loaded the script again each time. I noticed it while reading. The stamps are taken anew now, and a test looks at
  the version after two such intervals.
- The browser test expected "Did you mean" for `by.statuss` and got ".folders() needs a function". The object `by` was the only one without such an
  answer.

### What was tricky to build

- **The stamp is taken before the file is read.** The other way round, a change between the two would be lost: the stamp would be that of the new
  file, and the content that of the old one.
- **Closing the old runtime.** Nobody may still be computing in it. Every question holds the script's lock from beginning to end, so `renew`, which
  runs under the same lock, is alone.

### What warrants a second pair of eyes

- `renew` runs at the beginning of each question and then takes its time: 8 ms for loading, at most 2 seconds for a script that does not end.

### What should be done in the future

- N/A

### Code review instructions

```text
GOWORK=off go test -race ./pkg/script -run New
```

Then change `.marginalia.js` while a page is open.

## Step 11: Pages of a script, with parameters

A script can now describe whole pages: text, lists, tables, folders, facts and sections, made from queries about tickets and texts. A page can have
sliders, choices and check boxes, whose values stand in its address. Examples 5, 8 and 12 of the guide run on a copy of go-go-goja and give the numbers
that the guide printed from the trial program: 23 tickets about security, 13 of them with open tasks.

### Prompt Context

**User prompt (verbatim):** the second one in Step 8. While I worked on it, two more came:

> how far are we into it?

> Add a "copy to clipboard" button for markdown files in marginaly

> and "copy absolute path" and "copy relative path" (maybe a little dropdown?)

**Assistant interpretation:** Step 6 of the guide, and the parameters of step 9 with it. The button for copying is entry 10 of the ticket MARG-UX and has a
commit of its own, `94e3be2`.

**Inferred user intent:** A page such as "everything about security" that keeps itself up to date.

**Commit (code):** "Pages that a script describes, with parameters"

### What I did

- `grammar.js`: `page`, `section`, `param`, the blocks, and queries. A query is a description, `{ from: "q 0", where: "fn 3" }`, and each word makes a
  new one.
- `run.js`: `context` computes each query at most once for an answer; `draw` turns blocks into data; `valueOf` reads what stands in the address.
- `blocks.go`, `pages.go`: the types, `GET /api/page`, and `safe`, which removes addresses that are neither ours nor `http(s)`.
- `config.go`: `Taken` says why a page cannot have an address.
- Page: `pages/blocks.tsx` draws blocks, `pages/own.tsx` has the controls, `state/params.ts` holds what is set, and `urlOf` in `address.ts` is the one place
  that puts an address together.

### Why

- **Why is `safe` in Go?** The script runs in the same runtime as `run.js`. It can replace `RegExp.prototype.test`, and then a check in JavaScript
  says yes to `javascript:alert(1)`. The test does exactly this.
- **Why is what is set no part of the view's key?** The dock opens one view for each key. With the values in it, each move of the slider would open a
  tab.
- **Why does the link in the bar go back to the start values?** An address says everything that is set. `/recent` without a "?" is the page as at the
  start, wherever the link stands.

### What worked

| On a copy of go-go-goja, 149 tickets | Time | Answer |
|---|---|---|
| `/security`, the first question after the start | 191 ms | 1.6 kB |
| `/recent?many=5&status=active` | 9 ms | 1.0 kB |
| `/index`, 986 lines in folders by letter and word | 64 to 70 ms | 159 kB |

The first question contains reading all files. The limit for a page is 500 ms.

### What didn't work

- Sections were empty. `block(n, "section", s)` copied `s` into a new object, and the blocks that came later went to the old one. The Go test with
  a section in it showed this at once.
- `npx prettier --write ../pkg/script/*.js`, called in `web/`, took the usual settings and not those of `web/package.json`, and put double quotes
  everywhere. The next script of edits looked for text with single quotes, stopped at its first one, and left the server's part undone. The error stood
  in the output above a hundred lines from the tests, so I saw it one command later. The call needs `--config package.json`.
- `texts()` gave the texts in the order of the collections' names, because Go writes a map in the order of its keys. Now it is the order of the
  script.
- Two mistakes were in the browser test itself: `*starts*` becomes `<i>` here and not `<em>`, and the sample repository has a ticket of its own, whose
  folder "A" stood before "About".

### What I learned

- `history.replaceState` after 150 ms of rest, together with the question to the server, is enough: the slider moves at once from the state of the
  component, and the history of the browser gets no entries.

### What was tricky to build

- **When may the control forget what the reader has moved?** Until the answer arrives, the control shows its own value. If it forgets with each answer, an
  answer to an earlier position moves the slider back under the pointer. So it forgets only if the answer is for what is set now (`currentData`) and
  no timer waits.

### What warrants a second pair of eyes

- `safe` and `address` in `blocks.go`: `//example.com` and `/\\example.com` lead to another server and are removed. Are there other forms?
- `followFocus` in `open.ts` now compares whole addresses.

### What should be done in the future

- Names of tickets in tables become links with step 5.

### Code review instructions

```text
GOWORK=off go test ./pkg/script -run "Page|Param"
marginalia help javascript      # "Pages of your own", "What a reader can set"
```

Then write example 8 of the guide into `.marginalia.js` of a copy of a repository, move the slider, and copy the address into another window.

## Step 12: Words that become links

A rule of the script can make links from words such as `GOJA-068` or `RFC 9110`, in texts, comments and own pages, and `marginalia check` reports words
that should lead somewhere and do not. The server searches with Go's patterns and sends the spellings that it found. The browser looks for exactly these.

### Prompt Context

**User prompt (verbatim):** the second one in Step 8.

**Assistant interpretation:** Step 5 of the guide.

**Inferred user intent:** Names of tickets and standards in texts are links, without anybody writing Markdown for them.

**Commit (code):** "Words that become links by a rule of the script"

### What I did

- `words.go`: `prepare` makes a pattern of Go from that of JavaScript, `questions` finds the spellings that nobody has asked for yet, and `Links` asks
  the rules for them. Answers are kept until a file changes.
- `pkg/links`: `Whole` and `Spelled`. The page has the same in `spelled` in `text/links.ts`, and both are tested with the new part `spelled` of
  `references.json`.
- `pkg/check`: findings of the kind `link`. The checker does not know the script. It gets a function.
- `marginalia config` counts the texts of each link.

### Why

- **Why does the script not get the text?** Then each rule would search in JavaScript, whose patterns can take very long, and for each text. Now a rule is
  asked once for a spelling, however many texts have it.
- **Why does the message say what to write instead?** Go calls `(?<=PR )` an "invalid named capture". An author would look for a name.

### What worked

On a copy of go-go-goja, with about 1,050 texts:

| Link | Texts | Different words |
|---|---|---|
| ticket, by its exact name | 220 | 35 |
| ticket, or the beginning of its name | 500 | 81 |
| standard (`RFC …`) | 27 | 81 |
| pull request (`PR #…`) | 29 | 13 |

`marginalia config` reads all texts for this table and takes 1.4 seconds.

### What didn't work

- The example of the guide, `repo.ticket(m[0])`, left most names of tickets without a link. `marginalia check --tickets` listed `GOJA-036` 86 times, and
  the ticket is called `GOJA-036-MOVE-JS-BOBATEA`. The examples of the guide were tried with a name that is a plain number. `repo.ticket` takes
  a function now.
- Two of my tests expected the wrong words: goja says "Cannot read property 'here' of undefined" without "TypeError" when a rule is caught in our own
  code, and the lines of the checker's tests begin with the kind.

### What I learned

- The field name `links` was taken in the answer for a file. I noticed it in the type of the page, `FileAnswer`, before it could overwrite anything.

### What was tricky to build

- **Borders of words.** `/G-\d/` finds `G-1` in `XG-1`. If the server accepts that, the page would make a link of another `G-1` in the same text, for
  which nobody asked. So both sides use one rule, and letters such as "ß" count, too.

### What warrants a second pair of eyes

- `prepare` in `words.go`: which patterns of JavaScript does Go read differently, without a message? I know of `\s`, which is narrower in Go.

### What should be done in the future

- Messages of commits and the pages of tickets have no own links yet.

### Code review instructions

```text
GOWORK=off go test ./pkg/script ./pkg/links ./pkg/check -run "Link|Refer"
marginalia help javascript      # "Words that become links"
```

## Step 13: Cards for every kind of link

Until now, only names of the source and words of the glossary had a card. Now a link to a file, a text, a ticket or a commit has one, too, in every
repository. A script can add to a card or replace it.

### Prompt Context

**User prompt (verbatim):** the second one in Step 8.

**Assistant interpretation:** Step 7 of the guide.

**Inferred user intent:** See what a link leads to without leaving the text, and decide what is worth showing.

**Commit (code):** "Cards for every kind of link, which a script can change"

### What I did

- `pkg/server/card.go`: `ownCard` says what Marginalia shows by itself, and `getCard` puts it at the place of `own()`.
- `pkg/links/sections.go`: `Sections` divides a Markdown text at its headings. The views of the next step need it, too.
- `pkg/script/cards.go`: `Card` hands over the thing behind the link. Tickets are known to the script already, so for them only the path is sent.
- The page: `state/card.ts` has a kind, a name and a place instead of two special cases. `aboutOf` in `shell/pointer.ts` makes them from a link.

### Why

- **Why does the card appear all at once?** The own content of a symbol and the blocks of the script come from two requests. If the card appeared with
  the first one, it would grow under the pointer. It waits for both.
- **Why is no request sent for a link to another server?** Without a card or a hint for its rule there is nothing to show. The page knows from
  `/api/config` for which names the script has cards.

### What worked

Example 14 of the guide on the copy of go-go-goja. The card of `GOJA-068` says "complete", "2026-07-15" and "1 other tickets began on this day", as the
guide does.

| Request | First | Second |
|---|---|---|
| ticket, with the card of the script | 602 ms | 11 ms |
| text, own content and facts of the script | 31 ms | 9 ms |
| lines of a file | 11 ms | 2 ms |
| commit | 23 ms | 27 ms |

The 602 ms are the first question of all to this server: it reads 1,050 texts and gives them to the script.

### What didn't work

- **The first comment of a file was often not about the file.** For `pkg/server/read.go` the card said "Glossary has words with a link to a manual", which
  explains a type in line 24. Now a comment counts only if nothing but `package`, `#include` and the like stands above it.
- **The first card was mostly empty space.** Texts have the margins of a page, 34 pixels at the left and 100 below. A picture showed that, no test did.
- Tests with wrong expectations: the link of `map_image()` has no parentheses, the name of a symbol is `a.py/start` and not `a.py:start`, and
  `HEAD` is a valid name for a commit.
- The first version of the browser test needed 14 seconds, because each card waits for 550 ms and goes after 350 ms. Now the browser shows four cards, and
  24 requests in Go check the content in a tenth of a second.

### What was tricky to build

- **Code in a card.** The lines of a file are sent as Markdown with a fence. A file that contains three backticks would end the fence. So
  the fence gets longer until the lines do not contain it.

### What warrants a second pair of eyes

- `getCard` and access: other computers may not ask for files of the earlier project. The check looks at every value of the request, and `id` is
  a value with the whole path.

### What should be done in the future

- Links in lists, such as the page of all tickets, have no cards.
- A link to a picture could show the picture.

### Code review instructions

```text
GOWORK=off go test ./pkg/server -run Card
marginalia serve      # rest on any link in a text
```

## Step 14: Views for kinds of documents

A script can say how documents of one kind are shown. The example is a diary such as this one: the newest step comes first and is open, all others are
closed, and below each title stands its commit. The text itself stays as it is, and so do the lines of all comments.

### Prompt Context

**User prompt (verbatim):** the second one in Step 8.

**Assistant interpretation:** The first half of step 8 of the guide.

**Inferred user intent:** Long documents of one kind should show first what one looks for.

**Commit (code):** "Views: how documents of one kind are shown"

### What I did

- `pkg/script/views.go` finds the view for a file and gives its sections to the script. The answer names sections by their first line.
- `view` in `run.js` asks the rules, and computes the new order.
- `pkg/check` finds headings with `links.Sections` now, too. Its own copy of the pattern is gone.
- The page: `views/sections.ts` moves blocks (`inOrder`), knows what is closed at first (`shutBy`), and finds the part for a line (`partAt`).

### Why

- **Why does the page compute "closed" and the server not?** A comment can arrive while the document is open. Then its section has to open, without a new
  answer about the view.
- **Why is what the reader has closed no longer a list?** A list of closed sections cannot say "the script closes this one, and the reader has opened it".
  Now it is a table from section to yes or no, and what is not in it is as the script says.

### What worked

The diaries in the copy of go-go-goja, 143 of them, with example 15:

| Diary | Sections | `GET /api/file` |
|---|---|---|
| 170,745 bytes, the largest | 398 | 94 to 109 ms |
| 62,951 bytes | 146 | 40 to 71 ms |
| 24,570 bytes | 48 | 23 to 38 ms |

### What didn't work

- Three places took it for granted that a block further down has a higher line: the place of a comment (`findLast`), a link to a line, and the selection of
  text over several blocks. With the newest step first, a comment on step 1 would have been drawn below another paragraph. I found them by looking for
  `findLast` and `at(-1)` before the first test, and a browser test now looks at the paragraph above a comment.
- The block above the text was drawn in one row, because the style sheet has a class `head` already, for comments. A picture showed it.
- `newest` could not use the orders for tickets and texts. They compare dates, and a section has none.
- I counted lines wrongly in two tests.

### What I learned

- The spike put only sections of the upper two levels into the order. With all levels it is simpler: the page moves blocks, and what is inside of
  what follows from the new order by itself.

### What was tricky to build

- **What is left out has a heading, too.** A closed section hides what is below its heading. For a section that is left out, the heading has to go as well.
  It is now under a fold of its own, which has no heading. Then everything else works without a special case: a link into it opens it, and "Show"
  opens all of them.

### What warrants a second pair of eyes

- `shutBy`: may a note of one's own hold a section open, too? Now only comments do, because nobody has to answer a note.

### What should be done in the future

- Sections of HTML texts.
- A view reads the whole text of each section, also if no rule uses it. For the largest diary, that is most of the time.

### Code review instructions

```text
GOWORK=off go test ./pkg/script -run View
cd web && npx vitest run src/views
```

## Step 15: Symbols as a query, and which of them a word means

Rules can now ask for the names in the source. `symbols("pkg/server/*.go")` is a query like `tickets()`, `repo.symbol("Meaning")` finds one for a link,
and `choose` decides which of several symbols with one name a word in a text means. With this, step 9 of the guide is complete.

### Prompt Context

**User prompt (verbatim):** the second one in Step 8.

**Assistant interpretation:** The rest of step 9 of the guide: examples 13 and 7.

**Inferred user intent:** Pages about the source that stay right without anybody writing them, and fewer wrong links.

**Commit (code):** "Symbols: rules about the names in the source"

### What I did

- `pkg/names`: `Index.In` gives the names that some files define, `Index.Named` all with one name, and `Index.Meaning` takes a `Chooser`.
- `pkg/script/symbols.go`: `rules.symbols`, which `run.js` calls when a rule needs symbols, and `Script.Choose`.
- `pkg/server/read.go`: `meaning` asks the script, for texts, comments, own pages and cards.
- `marginalia config` says what `choose` changes: how many words lead to another symbol, and how many nowhere.

### Why

- **Why does Go look symbols up only when a rule asks?** The design wanted to hand them over with the tickets, for the patterns in the queries. But
  `repo.symbol(name)` needs all of them, and a repository can have many thousands.
- **Why does that time not count for the limit?** It is not the fault of the script. The timer now stops while Go works (`timer.without`).
- **Why does Go ask once for each text and not for each word?** Each question to the script costs a change between Go and JavaScript, and a text has
  hundreds of words.

### What worked

On a copy of Marginalia itself, with 2,031 names, measured with `curl` on this computer:

| Request | First time | Later |
|---|---|---|
| the page of example 13, 19 handlers | 26 to 53 ms | 5 to 11 ms |
| a page that counts all names | 32 to 43 ms | 2 to 4 ms |
| the guide of this ticket, 99,378 bytes, 435 words with a meaning, with example 7 | 166 to 170 ms | 45 to 50 ms |

In the 29 texts where example 7 changes something, 157 words lead to another symbol than before, and 33 nowhere.

### What didn't work

- **A first `choose` asked for a restart.** It left an empty `source: {}` in the settings, and new rules with other settings need a new start. I noticed
  it when I corrected a sentence in the guidebook about restarts, and wrote a test that failed:

  ```text
  expected: map[string]names.Brief{}
  actual  : map[string]names.Brief(nil)
  ```

- **New rules would have lost the names.** I had put them beside the list of the script's files, and new rules get a new list. The first
  `symbols(…)` after a change would have used a nil pointer. They now belong to the rules, and go over to the next ones. The same test covers it.
- `TestNewRulesWhileOthersAsk` failed once under the race detector: `"3" is not greater than "3"`. It counted how many new rules arrive in 1.2 seconds,
  and the computer was busy. It now waits for five changes, however long they take.
- One browser test failed once, at `chromium.launch()`, before any page was open. It has passed each time since, and I do not know the reason.
- `order("name")` said that a symbol has no `title`. For a symbol it now takes the name.

### What I learned

- The usual order ignores small and large letters: `getA` comes before `Run`. My test expected the other order.
- The tests of `pkg/script` took 11 to 14 seconds, because those that wait for a time limit ran one after the other. In parallel they take 4.5.

### What was tricky to build

- **Some names come later.** At the start, patterns find names, and some seconds later a compiler knows them better. Pages with symbols have to change
  then, and all others must not be computed again. So the answers depend on the version of the names only after a rule has asked for a symbol.

### What warrants a second pair of eyes

- `timer.without` in `pkg/script/load.go`: the timer may fire just when it is stopped. Then `Stop` says so, and the script ends as it would have.
- `choose` sees a symbol without its comment, because looking up all comments for each text would take longer. `about` is empty there, and the help
  says so.

### What should be done in the future

- N/A

### Code review instructions

```text
GOWORK=off go test ./pkg/script -run "Symbol|Choose|NewRules"
GOWORK=off go test ./pkg/server -run Meaning
```

## Step 16: Types for an editor, and explanations for the readers

Both parts of this step are about help. `marginalia types` tells an editor which words a script can use, so that a mistake is marked while one types.
`doc` tells the readers of the page what a part of it is for. The types come from the same table as the builders, so they cannot disagree with them.

### Prompt Context

**User prompt (verbatim):** the second one in Step 8.

**Assistant interpretation:** Step 10 of the guide, with example 10.

**Inferred user intent:** Somebody who writes a script should not have to look up each word, and somebody who reads the page should not have to
ask its author.

**Commit (code):** "Types for an editor, and explanations for the readers"

### What I did

- Each word in `grammar.js` has its arguments now, as TypeScript writes them, beside its sentence.
- `pkg/script/types.go` joins three things: the fixed part `types.d.ts`, the words of the table, and what rules get. The last comes from the Go
  types (`ticket`, `text`, `Symbol` and so on) by reflection.
- `web/src/types.test.ts` gives all examples of the help page to TypeScript, and five typical mistakes.
- `doc` in the grammar, `answers.doc` in `run.js`, `Script.Docs` and `Script.Doc`, and in the page the component `Why`.

### Why

- **Why cards and not a new kind of window?** A card already opens at rest or by a press, closes with Escape, draws blocks and knows links. The sign
  `?` only had to be added to what has a card, in `shell/pointer.ts`.
- **Why a file in `testdata`, if the command computes its output each time?** The test in the page needs it and runs without Go. And a change of the API
  shows in a review.

### What worked

- TypeScript finds all five mistakes, and says the right word for four of them:

  ```text
  Property 'ticket' does not exist on type 'SiteBuilder'. Did you mean 'tickets'?
  Property 'topic' does not exist on type 'Ticket'. Did you mean 'topics'?
  Argument of type '"newst"' is not assignable to parameter of type …
  Property 'nme' does not exist on type 'File'. Did you mean 'name'?
  Property 'lines' does not exist on type 'SourceSymbol'. Did you mean 'line'?
  ```

- The object form is checked, too: in `{ above: "3" }` it wants a number. The type `How<B>` takes the first argument of each word.

### What didn't work

- **An example of the help page was unclean.** `MONTHS[m - 1]` computes with a text. JavaScript does that, and TypeScript marks it. It is `+m - 1` now.
- **I wrote messages from memory, and two were wrong.** The help said that TypeScript suggests `date` for `state`, and a test expected a suggestion for
  `c.nme`. There is none in either case. The help now has a message from the test.
- **The security scan on GitHub failed for the push before this step:** `G602 (CWE-118): slice index out of range` in `pkg/server/card.go`, at
  `pairs[i+1]`. The function always gets pairs, so nothing was wrong at run time. It now uses `slices.Chunk`. The scan runs here in a few seconds, and
  belongs to the checks before a push.

### What I learned

- TypeScript 7 is a program and has no interface for other programs that I could use here. The test starts `tsc`, which takes 0.35 seconds.
- VS Code does not complain about parameters without a type in a file without a project. The test uses the same setting.

### What was tricky to build

- **What a function in a block gets depends on the place.** On a page it gets the context, on a card first the thing and then the context, and in a
  section the same as around it. `Given` is a list of arguments with names, and each builder of blocks has it as a parameter of its type. So the editor
  shows `(thing: Ticket, c: Context)` in a card for tickets.

### What warrants a second pair of eyes

- The words of a fragment are unknown to TypeScript, and it marks them. I found no way for a plain JavaScript file that keeps the check of all other
  words.

### What should be done in the future

- Sentences for the fields of a ticket, a text and so on. Now an editor shows only their names and types.

### Code review instructions

```text
GOWORK=off go test ./pkg/script -run "Types|Help" && GOWORK=off go test ./pkg/server -run Expl
cd web && npx vitest run src/types.test.ts
```

## Step 17: Scripts that act: marginalia run

The last step is a second module. `.marginalia.js` describes, and cannot change anything. A file for `marginalia run` is started by a person, and with
`marginalia/live` it can read and answer comments, look things up, and serve the page. With this, all twelve steps of the guide are built.

### Prompt Context

**User prompt (verbatim):** the second one in Step 8.

**Assistant interpretation:** Step 12 of the guide, with examples 11 and 18.

**Inferred user intent:** An agent or a person should be able to do work on many comments with one script, instead of one command for each.

**Commit (code):** "marginalia run: scripts that read and answer comments"

### What I did

- `pkg/live` has the module: `live.js` with the words, `live.go` with the repository, `on` and `serve`, and `comments.go` with a comment as data.
- `pkg/script/program.go` runs such a file. It shares the runtime, `require` and the messages for mistakes with `.marginalia.js`, but has no limit
  for the time.
- The loop of `comments wait`, the words for the state of a comment, and the part of `check` that asks the script moved from the commands to
  `pkg/comments` and `pkg/script`. Commands and scripts now use the same functions.
- `marginalia types` declares the second module, too. `marginalia help live` is a page of its own.

### Why

- **Why JSON between Go and the script?** The spike handed over structures of Go. `Thread.Line` is a pointer there, and `c.line === 2` was false without
  any message. A function that can only give JSON cannot do that.
- **Why a separate package?** `pkg/script` is needed by the server. The module needs the server for `serve`. In one package, both would import each other.
- **Why do `on` and `serve` start after the last line?** Otherwise a function of `on` could run while the script is still at work, in the middle of
  another function. JavaScript has no protection against that, and people do not expect it.

### What worked

- Example 11 ran without a change. Example 18 needed no change, either.
- Ctrl-C ends a script at every place that I tried: an endless loop, `wait()`, a loop in a `catch` behind it, a function of `on`, and a rule of its own site.
  The test gives each of them 0.2 seconds, and all end in less than 2.
- The help page has four examples, and `TestHelp` runs all of them.

### What didn't work

- **A test opened the wrong repository.** I had written `open(".", site(…))`, and `"."` meant the folder in which the *process* runs. For `go test` that is
  `pkg/live`, so the script opened Marginalia's own repository, with its real comments. The test would have answered them. I saw it from a message that
  made no sense, `there is no file "a.py" in the repository`, although the script had just found a name in that file. The database was empty and older than the
  test, so nothing was lost. Two changes followed: a relative folder now counts from `--repo`, and the tests run in an empty folder outside of any repository.
- **`Object.freeze` on a list from Go** gave `TypeError: Host object field 0 cannot be made read-only`. `args` was the only value that did not go through JSON.
- **I used words that do not exist, five times:** `.pattern()` for `.match()`, `p.get()` on a page, `m.get(q => …)`, `.names([])`, and the address `/texts`, which
  Marginalia uses itself. Each time the message named the line, and four times also what is needed instead. This was the first long use of these messages by
  somebody who did not look up the words first.

### What I learned

- The runtime of go-go-goja knows from the context whether a call comes from inside. Then it runs at once and does not wait for its turn. So the
  context has to be passed on, and a plain `context.Background()` in the wrong place would stop everything.

### What was tricky to build

- **Two locks in two orders.** The page takes the lock of the script and then waits for the runtime. A function of `on` has the runtime, and `m.check()` in it
  wanted the lock. `Program.Do` now takes the lock first, and marks the context, so that `Links` knows that its caller has it. I took this out once to see
  the test fail: it does, after its 10 seconds.
- **The time limit of a rule takes Ctrl-C away.** Both use the same signal of goja, and a rule clears it at its end. If the user stopped the script
  meanwhile, the signal is now set again.

### What warrants a second pair of eyes

- `Script.lock` in `pkg/script/program.go`: only `Links` uses it, because only `check` calls the script from inside. Another function of `marginalia/live` that
  asks the own site would need it, too.

### What should be done in the future

- The page waits while a function of `on` runs, if the site is from the same script. A function that takes a minute would be felt. None does today.
- A script cannot start programs. An agent that wants to call another one still needs the commands.

### Code review instructions

```text
GOWORK=off go test -race ./pkg/live ./pkg/script
marginalia help live
marginalia run - <<< 'console.log(require("marginalia/live").open().title)'
```

## Step 18: What the second review found

Codex read the pull request again after step 12 and found three mistakes. All three are in places where a link of the script meets something that was there
before it: other links in the same words, folders, and comments that are open while the script changes.

### Prompt Context

**User prompt (verbatim):** "address code review issues and answer them after pushing"

**Assistant interpretation:** Check each comment on pull request 9, repair what is right, push, and answer each comment.

**Inferred user intent:** The pull request should be ready to merge, and a reader of it should see what became of each comment.

**Commit (code):** "Links of a script: overlaps, descriptions of folders, and open comments"

### What I did

- `refs` in `web/src/text/links.ts` compares each link with the last one that *stays*. Before, it compared with the one before it in the list, also if that
  one had just been dropped. A rule for `see boot/image.c or boot/image.h` gave the whole phrase, and then `boot/image.h` a second time.
- `Words` in `pkg/script/blocks.go` goes through folders at every depth. The page shows their descriptions with links, but Go did not look there for words.
- The list of comments is fetched again when the rules change.

### Why

- **Why four queries, if the comment names one?** A paper and a work of the studio, and a document at an old tag, have links by the script, too, and were not
  fetched again either. The text of an old tag does not change, but the rule does.

### What worked

- Each repair has a test that failed before it.

### What didn't work

- **My first test for the comments passed without the repair.** It wrote a comment while the page was open. The news about that comment came late, and made the page
  fetch everything again just when the rule changed. The stream `/api/events` showed that a new rule changes only `tree`. Now the comment is there before
  the page opens.
- **One browser test failed once, and I do not know why.** In a run of all tests, beside the Go tests and linters, `studio.test.ts` waited 8 seconds in vain for a
  new round of the artist. The repairs change when the studio's pages are fetched, so I repeated this test: 4 times alone, and 7 times under load with
  the program from before the repairs and with the new one. It passed each time. A guess of mine, that a slow first `/api/state` hides the news, was
  wrong: the page shows nothing until it is there.

### What I learned

- A test for "the page notices this" has to make sure that nothing else happens at the same time.

### What was tricky to build

- Nothing in the repairs. The third one needed the right test.

### What warrants a second pair of eyes

- Every change of a file now fetches the list of comments again, if it is open. The server computes it from its database in one request.

### What should be done in the future

- N/A

### Code review instructions

```text
GOWORK=off go test ./pkg/script -run Pages
cd web && npx vitest run src/text/text.test.ts
```
