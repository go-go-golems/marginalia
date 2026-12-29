---
Title: Names from clang, Go, SCIP and other commands
Ticket: MARG-NAME-PLUGINS
Status: active
Topics:
    - marginalia
    - go
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://examples/python-names
      Note: An example of a command
    - Path: repo://pkg/config/allow.go
      Note: Permission
    - Path: repo://pkg/names/run.go
      Note: When a source runs
    - Path: repo://pkg/names/scip/scip.go
      Note: TypeScript and others
    - Path: repo://pkg/names/source/source.go
      Note: The interface
ExternalSources: []
Summary: 'Where the names in the source come from: an interface for clang, Go, SCIP indexes and other commands, and who may run them'
LastUpdated: 2026-12-29T15:20:15.775144379-05:00
WhatFor: ""
WhenToUse: ""
---

# Names from clang, Go, SCIP and other commands

## What will work at the end

In a Go file, one presses `Start` in `s.Start(ctx)` and gets the method of the right type, not another `Start` that happens to be
in the same folder. Its page lists every caller. The same works in TypeScript. For any other language, a repository can bring its own
command of some fifty lines.

```yaml
# .marginalia.yaml
names:
  - files: "**/*.go"
    use: go
  - files: "web/**/*.{ts,tsx}"
    use: scip
    command: [scip-typescript, index, --cwd, web, --output, "{out}"]
  - files: "**/*.py"
    command: [tools/python-names]
```

```text
$ marginalia names allow
/home/ann/shop may now run:
  go                    **/*.go             the go command, without downloads
  scip                  web/**/*.{ts,tsx}   scip-typescript index --cwd web --output {out}
  lines                 **/*.py             tools/python-names
$ marginalia names check
source  files  definitions  uses   wrong  seconds  problem
go      50     5133         14807  0      0.3
...
```

Without `names allow`, nothing runs, and names are found by searching the text.

## How it is today

The server keeps an *index*: every name that is defined in the source, and every place where it stands. The page
gets the links of a file from it, a name's page gets the callers. The index is made in `pkg/names/index.go`, in three steps:

1. **clang** reads each C file and prints its syntax tree. `clang.go` takes the definitions and uses from it. This is exact: clang knows
   that `size` in one line is a parameter and in another a member of a structure.
2. **Patterns** (`patterns.go`) find definitions in files that clang did not read: `^func (\w+)` in Go, `^class (\w+)` in Python.
3. **Words**: each word that has the name of a definition becomes a link to it, if some rules for the language allow it.

Steps 2 and 3 guess. In Go, `x.Close()` is left out, because nobody knows the type of `x`. If a package has two methods `Start`,
the nearer one is taken. I expected many wrong links from this. Measured afterwards on Marginalia, there are few: of 1,536 guessed links in Go at
places that have an exact one, 1,533 are right. But 668 of 2,204 are missing, and in `.tsx` files 642 of 1,117.

What clang gives is already nearly independent of clang: a list of definitions, each with a key, and a list of uses, each with the
key of its definition. This work makes that list the interface.

There is one more problem. The commands for clang come from `compile_commands.json`, which belongs to the repository. In a
repository that somebody has just downloaded, that file is not to be trusted. `safe` in `clang.go` refuses what is known to be
dangerous. With more languages and free commands, a list of dangerous options is not enough.

## What a source gives

```go
// A Source reads files of one kind and says what the names in them mean.
type Source interface {
	Read(ctx context.Context, in Input) (*Facts, error)
}

type Input struct {
	Root  string                // the folder: the repository, or a copy of it at a tag
	Files []string              // which ones to read, relative to Root, sorted
	Lines func(string) []string // the text of one
	Stamp func(string) string   // changes with the file
}

type Facts struct {
	Read map[string]bool // these files are done: no patterns for them
	Defs []Def           // in order
	Uses []Use
}

type Def struct {
	Key         string // the same for one thing, everywhere in these facts
	Name, Kind  string
	Path        string
	Line, Col   int    // from 1; Col counts characters
	First, Last int    // the lines of the whole definition; 0 if not known
	Of          string // the type that it belongs to
	Declared    bool   // only declared here, and defined elsewhere (C)
}

type Use struct {
	Key, Path string
	Line, Col int
	Call      bool
}
```

The key has a meaning only inside one `Facts`. Clang takes the linker's name or the place, Go takes the place of the definition, SCIP has
symbols of its own.

**What a source says is checked.** A definition or use counts only if the file is one of ours, the line exists, and the name really
stands at that column as a whole word. This one rule covers a mistake in a plugin, columns that were counted in bytes, and an import under
another name (`import {map as m}`: the word is `m`, and the page would call it `map`). What fails is counted, and `names check`
shows the number and the first few.

**Several sources can read one file.** The first one in the settings that has read it is taken, and the others are ignored for this file.

## Four sources

### clang

As today, behind the interface. It gets all `.c` files and finds the headers by itself. It keeps the tree of each file until the
file, a header or its options change. `safe` stays: permission for a repository is given once, and `compile_commands.json` is made anew with each build.

### go

`golang.org/x/tools/go/packages` loads and checks all packages of a module. It is part of Marginalia, but it starts the `go` command. Each folder
with a `go.mod` is one module. I tried it on Marginalia itself: 28 packages, 0.2 s, and 1.3 s for the first time. All 14,807 uses of our own names
led to a definition, also those in other packages, which come from compiled data and not from the source.

- `GOPROXY=off`: a reader does not download anything. If a library is missing, names from it are unknown, and ours still work.
- `GOWORK=off`, unless the repository has a `go.work` of its own. Otherwise one in a folder above would be used, as on this computer.
- Tests are loaded, too. A file then appears in two packages; the places are the same, and duplicates are dropped.
- Files for another system or behind a build tag are not loaded. For them, patterns are used as before.
- A method that is called through an interface leads to the interface. Which types implement it is not shown.

### scip

[SCIP](https://github.com/scip-code/scip) is a format for an index of names, defined with Protocol Buffers. There are programs that write it for TypeScript,
Python, Java, Rust and more. The command writes a file, and `{out}` in it stands for the file's name. Marginalia reads it with the
format's own Go library, which adds two modules.

I tried `scip-typescript` 0.6.2 on our page: 76 files, 20,754 places, 5 s. What I saw, and what follows:

| Seen | What we do |
|---|---|
| Columns begin at 0 and are counted in UTF-16 units; other programs use bytes | Convert with the line's text, as the file says in `position_encoding` |
| Paths are relative to `project_root`, here `web/` | Put its place in the repository in front |
| No difference between a call and another use | It is a call if `(` follows, also behind `<T>`, or if `<` stands before the name of a function: `<Frame>` |
| An arrow function is a `Constant`, but it has a range for the whole definition | A constant with such a range is a function |
| 962 places have two symbols, such as a parameter and the property it is taken from | Definitions first, then the first use |
| `local 4` means something else in each file | The file's path is part of the key |

### lines

For everything else. The command runs in the repository's folder and gets the files on its standard input, one path in a line. It prints one JSON object
in a line:

```json
{"def": "shop.Cart.add", "name": "add", "kind": "function", "path": "shop/cart.py", "line": 12, "col": 9, "last": 20, "of": "Cart"}
{"use": "shop.Cart.add", "path": "shop/main.py", "line": 7, "col": 6, "call": true}
```

`col` may be left out; then the first place of the name in the line is taken. (For a use the name is that of its definition, so the definition has to be in the output, before or after it.) `last` may be left out, too; then a function ends before the
next one. A file counts as read if a line mentions it. So a command can skip a file that it does not understand, and patterns are used there.
An unknown key or kind is an error, with the number of the line. A use whose definition is not in the output is left out and counted: most programs meet names
of libraries.

`examples/python-names` is such a command, with Python's own `ast` module. It is a real one, and also the pattern for others.

## When a source runs

The TypeScript indexer needs 5 s. Today, a page waits until clang has finished. An LLM changes files all the time while somebody
reads, so with this indexer each page would wait 5 s, again and again.

So the server never waits for a source:

1. A page asks for a file. The index is made from the facts that are there. At the beginning there are none, and patterns are used.
2. If a file has changed since a source read it, the source is started in the background. It runs once at a time, and at most two sources run together.
3. When it has finished, a number goes up. That number is part of what the server already sends to each open page when something
   changes, so the page asks for its file again and gets better links.

**Facts are used only for a file that still is as it was when it was read.** If somebody adds a line at the top, all columns and lines below are
wrong. So for this file, patterns are used until the source has read it again. The other files keep their exact links. One of them can be out of date for these seconds, if the change gave a name another meaning. A use whose definition
is in the changed file has no target meanwhile, and there the word is looked up.

A command that fails is started again when a file changes, or after a minute: a library may have been installed. Its last facts are dropped, and the error is in the log and in
`names check`. A command has two minutes, and then it is stopped with everything it has started.

On the command line it is the other way round: `names show`, `find` and `check` wait, because their answer is printed only once.

For a tag, such as `lab-02`, the same happens in the copy of the repository at this tag. A script of the repository is always
taken from the present state. A copy has no `node_modules`, so types from libraries are missing there.

## Who may run commands

`marginalia names allow` writes the repository's folder and a hash of its settings for names into `allowed.json` in the user's
configuration folder (`~/.config/marginalia/`). A repository cannot write there. If the settings change, for example after `git pull`,
the hash is another one, and nothing runs until the user has looked again. This is how `direnv` does it.

This holds for all four sources, clang and Go, too. Both only read, but they take options from the repository.

What it does not do: if `tools/python-names` itself changes, that is not noticed. Permission means that one trusts the people who write to this
repository, as with `make`. The hash is there so that a *new* command does not start unseen.

If nothing is allowed, `serve` says so in one line, with the command to type. A name's page says "found by searching the text", as
today.

**What changes for those who use it now:** C names in Glimmung OS need `marginalia names allow` once.

## Without settings

If `.marginalia.yaml` has no `names:`, it is as if it had clang for `**/*.c` and Go for `**/*.go`. An empty list turns both off.

## Decisions

**Commands, and not Go plugins or WebAssembly.** The programs that know a language are written in that language. A command and lines of
JSON need no library on either side, and one can try them in a terminal.

**No language servers.** They answer questions about one place. For "who calls this" for all names, one would ask 15,000 times, and each server
needs its own settings and time to start. They would be right for a program in which one edits.

**Go is built in.** `scip-go` exists. But the built-in one needs no installation, and most of our repositories are in Go.

**Facts of the whole repository, and not of one changed file.** Simpler, and Go needs 0.2 s. Clang keeps its trees by itself.
If TypeScript becomes too slow, a source can do the same.

**A check for the place instead of trust.** See above.

## Steps

1. `Source`, `Facts` and the check; clang behind it. The index of Glimmung OS is the same as before, compared by a script.
2. Sources in the background, with the number for open pages.
3. Settings, `names allow`, `names check`.
4. Go.
5. `lines`, with the example for Python.
6. SCIP, with TypeScript.
7. Help page `name-sources`, guidebook, browser test. Marginalia's own `.marginalia.yaml` uses Go and TypeScript.

## Tests

- **The same index.** All links and names of Glimmung OS, before and after step 1, as JSON. There must be no difference.
- **Go and TypeScript against Marginalia itself.** Every use has a definition, and no fact is thrown away without a reason that I can name.
- **Wrong facts:** outside the repository, behind the end of the file, in the middle of a word, an unknown kind, a use without a definition.
- **A slow command:** the page answers at once, and again with better links when the command has finished. A stopped one leaves no process behind.
- **Permission:** nothing runs without it, or after a change of the settings.
- **SCIP** with a small file made by the test, with characters outside of ASCII and with both ways to write a range.

## What could go wrong

- **Links change while one reads.** At the start a page shows guessed links for a moment. Text and scroll position stay.
- **Memory.** The TypeScript indexer is a Node program with a few hundred megabytes. It runs only after a change and only while a page is open.
- **Many changes in a short time** start the indexer again and again, one after the other. If that disturbs, a pause before the start would help. Not measured.

## What the review changed

[DeepSeek's review](../sources/design-review.txt) led to four changes: uses without a definition are counted and not an error, a failed source is tried again after a
minute, one broken Go module does not spoil the others, and `first<T>()` is a call. Much of the rest was already so, but this text had not said it: keys of two sources are kept
apart, the whole group of processes is stopped, the index is written to a private folder, and a path counts only if it is in the list of our files.

I did not follow it in two points. It wanted a list of permitted options for clang. But a repository with permission can run its own commands, so such a list
would protect nothing more. And it wanted a lock on the versions of all files. A stamp from before the start does the same: what changed since is not used.

## Not part of this

Implementations of an interface, types of variables on hover, signatures from the index, an index that is made on another computer, and permission from within the page.
