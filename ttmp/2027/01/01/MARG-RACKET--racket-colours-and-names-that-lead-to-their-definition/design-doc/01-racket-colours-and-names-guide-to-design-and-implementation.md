---
Title: 'Racket: colours and names, guide to design and implementation'
Ticket: MARG-RACKET
Status: active
Topics:
    - marginalia
    - reader
    - go
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://examples/python-names
      Note: the model for racket-names
    - Path: repo://examples/racket-names
      Note: the exact program
    - Path: repo://pkg/names/index.go
      Note: the index, and what a document can mean
    - Path: repo://pkg/names/patterns.go
      Note: names without a source
    - Path: repo://pkg/names/racket.go
      Note: definitions and words from the brackets
    - Path: repo://web/src/text/highlight.ts
      Note: the table of languages
    - Path: repo://web/src/text/links.ts
      Note: which words become links
ExternalSources: []
Summary: 'How Marginalia shows Racket: colours, a reader for its brackets, and a program that asks check-syntax what each name means'
LastUpdated: 2027-01-01T09:51:45.05831441-05:00
WhatFor: ""
WhenToUse: ""
---

# Racket: colours, and names that lead to their definition

## Executive summary

Marginalia shows a repository beside the texts about it. A word in a text, such as `map_image()`, is a link to the place that defines it. For
Racket this does not work: a `.rkt` file is shown without colours, and no name in it is known. This guide describes three additions:

1. **Colours** for Racket in files and in the listings of a text.
2. **Names without a program of Racket**: a small reader for the brackets of the language finds the definitions, and a word such as
   `interp-Lvar` counts as one word.
3. **Exact names**: a program `examples/racket-names`, which asks Racket itself what each name means.

The occasion is a book about compilers whose readers write a compiler in Racket. It comes with about 80 files of code. A reader of chapter 2
meets `interp_Lvar` in a sentence, and wants to see that function.

## What is there today

### Names

A **name** is a word that is defined somewhere in the code: a function, a type, a macro. Package `pkg/names` keeps an index of them, which
answers two questions: what does the word at this place of a file mean, and what can a document mean by this word?

The index has two sources of facts. A **source** in the sense of the settings is a program that reads the code as a compiler does, and tells
each definition and each use. Where there is none, or it has failed, or the user has not allowed it, the index searches the text by itself:

| Step | Function | Today |
|---|---|---|
| Which lines define something? | `byPattern` in `patterns.go` | a list of regular expressions for each ending, such as `^def (\w+)\(` |
| Which words are in a file? | `words` in `patterns.go` | letters, digits and `_`, without comments and strings |
| Which definition does a word mean? | `means` in `index.go` | one in the same file, or else in the same folder |
| Which words of a document are names? | `Meaning` in `index.go` | the expression `[A-Za-z_][A-Za-z0-9_]+` |

`marginalia help name-sources` describes the sources. One of them, `lines`, is any program that prints a JSON object in each line.
`examples/python-names` is such a program.

### Colours

`web/src/text/highlight.ts` has a table of languages. Each has some rules (comment, string, number), its keywords and its types. The function
`highlight` goes through a text once, tries the rules at each place, and then the expression for a name. It is the same for all languages:
letters, digits, `_` and `$`.

## What is different in Racket

```racket
#lang racket
(provide total)

;; What the whole cart costs.
(define (total cart)
  (for/sum ([x (in-list (all-items cart))]) (item-price x)))

(define cart%
  (class object%
    (super-new)
    (define/public (empty?) #t)))
```

- **A name can have almost any sign in it.** `all-items`, `empty?` and `for/sum` are one word each. In C, `all-items` is a subtraction.
  Only blanks, brackets, quotes, `,`, `;` and `|` end a name.
- **A call has its bracket before the name**: `(total cart)` and not `total(cart)`. All rules of today look behind the name.
- **Everything has the same form.** Which bracket is a definition depends on its first word and on where it stands. `(define x 1)` at the
  top defines a name for other files, and within a function a local one. A regular expression for one line cannot see this.
- **A word behind a quote is no name.** `'read` is a symbol, which is data.

So a list of regular expressions, as for the other languages, would be wrong often. But it is easy to find the matching brackets, and then all four
questions have simple answers.

## Design

### 1. A reader for brackets

New file `pkg/names/racket.go`. `read(text)` makes a tree of a file:

```go
// piece is a word of Racket, or a list with what is in it.
type piece struct {
	text      string // "" for a list
	line, col int    // where it begins
	last      int    // the line where it ends
	items     []piece
	quoted    bool   // it is data, and no name
}
```

For `(define (total cart) …)` in line 5, this is a list from line 5 to line 6 with three items: the word `define`, a list, and a list. The reader
knows comments (`;`, `#|…|#` within each other, and `#;`, which takes away the next piece), strings, signs such as `#\(`, and quotes. It never
fails: a bracket without an end ends at the end of the file.

Two functions use the tree.

`definitions(pieces)` goes through what stands at the top of a file, and into `module`, `module+` and `begin`:

| Form | Name | Kind |
|---|---|---|
| `(define (f x) …)`, `(define ((f x) y) …)` | the first word in the innermost list | function |
| `(define f (lambda …))`, also `λ` and `case-lambda` | `f` | function |
| `(define c% (class …))` | `c%` | type |
| `(define x …)`, `(define-values (x y) …)` | `x`, `y` | variable |
| `(define-syntax …)`, `(define-syntax-rule (m …) …)` | `m` | macro |
| `(struct point (x y))`, `(struct circle point (r))` | `point`, `circle` | type |
| `(define/public (m x) …)` and its relatives in a `class` | `m` | function |

The last line comes from the tree. So "who calls this?" knows in which function a use stands.

`wordsOf(pieces)` gives all words that are not quoted. In the record `word`, the field `b1` is the token before it. For the first word of a list this is `(`,
and `fromWords` takes such a use for a call.

### 2. Words of a document

`Meaning` looks for words with a second expression if the repository has Racket files:

```go
racketWord = regexp.MustCompile("[^\\s()\\[\\]{}\"',`;|]+")
```

A sign at its end that belongs to the sentence goes: `total.` is `total`. `empty?` is tried as it is first.

**`_` for `-`.** The book says `assign_homes`, and the code that it gives to its readers has `assign-homes`. One text serves for readers of
Python and of Racket. So a word with `_` that is not defined is looked up once more with `-`, and only among names from Racket files.

On the page, `refs` in `links.ts` decides which words of a piece of code become links. It gets one more rule for names that are defined in a `.rkt` file: the
whole piece is the name, or the name follows a `(` or `[`.

### 3. Colours

`LANG.racket` with rules of its own, and two new fields for a language: `id`, the expression for a name, and `lisp`, which says that the bracket of a call stands
before the name.

### 4. The exact program

Racket has a library for this: `drracket/check-syntax`, which the editor DrRacket uses to draw its arrows. It expands a file, which means that it runs
the macros, and then reports for each name what it is bound to. For the file above and a second one that uses it:

```
def  total   75-80                       this file defines it here
jump total   231-236   /…/cart.rkt       it is defined in that file
arrow 70-71 -> 90-91                     a local name, and one of its uses
```

`examples/racket-names` turns this into the lines that Marginalia reads. It has to do three things beyond that:

- **Names with a contract.** `(provide (contract-out [struct point …]))` exports another name, `provide/contract-id-point.1`, and the program takes the
  original one out of it. For `(point x)` in a pattern of `match`, check-syntax then says nothing. There the program asks for the binding of the word, and
  takes it only if it is a struct.
- **Parts of a word.** `(struct item (price))` makes `item-price`. A use of it is one of `item`, at the place of this part. In the same way, `c:total` is `total`
  behind a prefix. So the page looks for a link anywhere within a word of Racket.
- **Kind and last line.** check-syntax gives only the place of the name. The program also reads the file without expanding it, and looks for
  the form around that place.
- **Methods.** check-syntax does not know them, because `(define/public (m) …)` becomes a list of closures. Within a class, the program takes
  a word that is the name of one of its methods, and for which check-syntax reports nothing. `(send x m)` is left out unless `x` is `this`, as the class of `x` is not known.
- **Memory.** For the code of the book, a run takes 42 seconds, and a source starts again after each change. So the program keeps what it
  has found for a file, in `~/.cache/racket/marginalia-racket-names`, with a hash of the program itself, of this file and of all files that it requires. It reads a file again only if one of them has changed.

A file that cannot be expanded is left out, and Marginalia searches it as text. This is the common case for a compiler that somebody is just
writing, and for a library that is not installed.

## Decisions

| Question | Decision | Why |
|---|---|---|
| Regular expressions or a tree? | A tree | Whether `define` is at the top is a question about brackets |
| Is the exact program a part of Marginalia, as `use: go` is? | No, an example to copy | It needs Racket, and can be read and changed in the repository that uses it. Python is the same |
| `interp-Lvar` in a sentence, without backquotes? | No link | The rule of today: outside of code, a name needs its brackets |
| What `item-price` means, made by `(struct item (price))` | `item`, if the exact program runs | check-syntax itself says that this part of the word is the struct. |
| A method that several classes have, in a text | No link, unless a function has the name, too | In the book's code, `interp_exp` is a method of 19 classes, and one plain function has this name |
| Scheme, Lisp, Clojure | Not now | Their definitions have other forms. Colours work for what is called `scheme` in a listing |

## Security

The program runs macros of the repository, as each compilation does. So it is a source like the others: nothing runs before
`marginalia names allow`. The reader for brackets runs nothing. Its depth is limited, since a file with a million brackets must not exhaust the
stack.

## Implementation plan

1. `racket.go`, its tests, and the three places that use it: `byPattern`, `words`, `comment` (`;` begins one).
2. `Meaning` and `refs`, with tests on both sides.
3. Colours.
4. `examples/racket-names`, with a test in `pkg/names/lines` that is left out where Racket is not installed.
5. Help: `name-sources.md`, `configuration.md`.
6. A trial with the code of the book.

## Test strategy

- The reader: each kind of comment, string, sign and quote; a file that ends within one of them; 100,000 open brackets.
- Definitions: a row of the table above for each form, and the same forms within a function, where they are none.
- Every `.rkt` file of the book's code: each name that the program finds has to stand where it says (`source.Stands`), and the definitions of
  both ways are compared.
- In a browser: a listing with colours, and a link from a sentence to a Racket function and back.

## Open questions

- Marginalia keeps the whole result of a source until any file changes. Whether it should also keep it for each file, so that other sources need no
  memory of their own. For now only this one is slow.

## References

- [drracket/check-syntax](https://docs.racket-lang.org/drracket-tools/Accessing_Check_Syntax_Programmatically.html)
- `examples/python-names` and `pkg/names/lines/lines_test.go`
- MARG-BOOKS, the ticket for the other four additions
