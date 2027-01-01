---
Title: Sources of names
Slug: name-sources
Short: Exact links and callers for Go, TypeScript, C and any other language
Topics:
- marginalia
- names
- configuration
Commands:
- names
- config
Flags:
- repo
- remove
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

When one presses `now` in `n.now(at)`, Marginalia has to know which `now` is meant. That depends on the type of `n`, and
only a program that knows the language can tell. Such a program is a *source of names*. It reads the files and gives a list of
definitions and uses. From that list come the links, the callers and "every use".

Without a source, Marginalia searches the text for definitions and for words with the same name. That is mostly right where it makes
a link, but it leaves out many: in Marginalia's own Go code about 30 of 100, and nearly all calls of methods.

## Try it

```bash
marginalia names allow        # shows what would run, changes nothing
marginalia names allow --yes  # allows it: for the user to decide
marginalia names check        # runs it, and says what each has found
marginalia names show NAME
```

Without the permission, nothing runs. See "Permission" below.

What a source has found is kept in your cache folder, below `marginalia/names`. As long as no file, setting or program has changed, the
server and the commands read it from there: for 361 C files that took 4 seconds instead of 66. `names check` always runs the
sources, and `names check go` only that one.

Its columns: `definitions` and `uses` are what the source has found. `wrong` counts places where the name does not stand; they are not used, and a source
with many is broken. `unknown` counts uses without a definition, such as those of the C library: they are no links, and no reason to worry.
The first run reads everything, so set `source.only` first if the repository holds code of others.

## Settings

Without settings, clang reads `**/*.c` and Go reads `**/*.go`. Everything else is said in `.marginalia.yaml`, and then the two have to
be in the list, too:

```yaml
names:
  - files: "**/*.go"
    use: go
  - files: "web/**/*.{ts,tsx}"
    use: scip
    command: [web/node_modules/.bin/scip-typescript, index,
              --cwd, web, --output, "{out}"]
  - files: "**/*.py"
    command: [tools/python-names]
```

A source gets only the files that are indexed (`source.only` and `source.without`, see `marginalia help configuration`). By default
these are all but the ones in `vendor`, `third_party` and `node_modules`. It may still read others, such as the headers of a library, but
names in them have no cards.

An empty list, `names: []`, turns all of them off. If two sources read the same file, the first one is believed.
Restart `marginalia serve` after a change of the settings.

| `use` | What it needs | Notes |
|---|---|---|
| `clang` | clang, and `compile_commands:` for the options | Finds the headers by itself |
| `go` | the `go` command | Reads each folder with a `go.mod`. It downloads nothing: run `go mod download` once. Files behind a build tag are searched as text |
| `scip` | an indexer | `{out}` stands for the file that it has to write |
| `lines` | a command of your own | This is meant if `use` is missing |

`command` is a list of words. There is no shell, so `*`, `|` and `$HOME` have no meaning in it. A program with a `/` in its name is looked up from the
top of the repository, others in `PATH`.

## SCIP: TypeScript, Python, Java, Rust and more

[SCIP](https://github.com/scip-code/scip) is a file format for such lists, and there are indexers for many languages. Marginalia was tested with
`scip-typescript` 0.6.2. The others should work, but nobody has tried.

```bash
cd web && pnpm add -D @sourcegraph/scip-typescript
```

SCIP does not say whether a use is a call. Marginalia takes it for one if `(` follows, or for a React component if it is written `<Frame>`.

## A command of your own

The command runs at the top of the repository. It gets the paths of the files on its standard input, one in a line, and prints one JSON
object in a line, for each definition and each use:

```json
{"def":"Cart.add","name":"add","kind":"function","path":"a.py","line":12}
{"use":"Cart.add","path":"b.py","line":7,"col":6,"call":true}
```

| Key | Meaning |
|---|---|
| `def`, `use` | Any text that is the same for the definition and its uses |
| `name` | The word that stands there |
| `kind` | `function`, `type`, `macro`, `constant`, `variable`, `label`, `member`, `parameter` or `local` |
| `path`, `line` | Relative to the top of the repository; lines begin at 1 |
| `col` | Begins at 1 and counts characters, not bytes. Without it, the first place of the name in the line is taken |
| `last` | The last line of the definition. Without it, a function ends before the next one |
| `of` | The type to which a method or member belongs |
| `call` | Whether the use is a call. Callers are found by it |

- Order does not matter. A use whose definition is not in the output, for example of a library, is left out.
- A file that the command does not mention is searched as text. So leave out what you cannot read.
- Errors belong on standard error, and an exit code other than 0 means that nothing of the output is used.
- An unknown key or kind is an error with the number of its line.
- After two minutes the command is stopped, with everything that it has started.

[`examples/python-names`](https://github.com/go-go-golems/marginalia/blob/main/examples/python-names) does this for Python in about 100 lines. It leaves out
`x.close()` if it does not know what `x` is: no link is better than a wrong one.

[`examples/racket-names`](https://github.com/go-go-golems/marginalia/blob/main/examples/racket-names) is the one for Racket:

```yaml
names:
  - files: "**/*.rkt"
    command: [tools/racket-names]
```

- It needs the full Racket, with `drracket/check-syntax`, the library behind the arrows of DrRacket.
- It expands a file, and so runs the macros in it, as each compilation does.
- A file without `#lang` is left out, and so is one that cannot be expanded, for example because a library is missing. Both are searched as text.
- A use of `item-price`, which `(struct item (price))` has made, leads to `item`. In `(send x add)`, `add` has no link, unless `x` is `this`.
- The first run is slow: 42 seconds for 80 files with 10,000 lines. What it finds is kept in `~/.cache/racket/marginalia-racket-names`, and a
  file is read again only if it or a file that it requires has changed.

To try your command by hand:

```bash
git ls-files '*.py' | tools/python-names | head
marginalia names check
```

`wrong` in the table counts places where the name does not stand. They are not used, and the first three are shown. Often the columns
were counted in bytes, or from 0.

## When a source runs

A source runs in the background when a file has changed and somebody has a page open. The page does not wait. It shows what is known, and gets
the better links when the source has finished. While a changed file has not been read again, its names are searched in the text.

`marginalia names show`, `find` and `check` do wait.

If a command fails, the server's log has the reason, and so has `names check`. It is started again when a file changes, or after a minute. The same holds for a source that
could read only some files, for example because a library is missing.

A page that is open notices the permission by itself.

## Permission

A source is a program, and the repository says which one. So nothing runs before you have said `marginalia names allow --yes` in that
repository. This is written in your own configuration folder (`~/.config/marginalia/allowed.json` on Linux), where a repository cannot write. It holds for the
present settings: if a `git pull` brings another command, names are searched as text again until you have looked.

It does not protect you from changes *inside* a program of the repository, such as `tools/python-names`, or in its build files. Allow only what you would also build.
`marginalia names allow --remove` takes the permission away.

## Troubleshooting

| Problem | Cause | Solution |
|---|---|---|
| "Found by searching the text" on a name's page | No permission, no source for this file, or the source has failed | `marginalia names check` |
| It worked before, and `names check` says that nothing may run | The settings for names have changed | Read them, then `marginalia names allow --yes` |
| go: `downloading go1.27.0 … toolchain not available` | A `go.mod` asks for a newer Go than this computer has, and Marginalia lets Go download nothing | Install that Go, or call `go version` once in that folder, which fetches it. Or leave Go out: a list `names:` with the other sources |
| go: `requires newer Go version go1.27 (application built with go1.26)` | Marginalia itself was built with an older Go, and reads the newer source only in part | Build Marginalia with the newer Go |
| go: `could not import …` | A library is not on this computer | `go mod download` |
| scip: `did not write its index` | `{out}` is at the wrong place in the command | Run the command by hand with a file name |
| A method called through an interface has few callers | The call belongs to the method of the interface | Look at the interface's method |
| No links at an earlier tag for TypeScript libraries | The copy of the tag has no `node_modules` | None |

## See Also

- `marginalia help configuration`: all other settings
- `marginalia help guidebook`: how a coding agent uses names
