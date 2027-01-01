---
Title: 'Links in diagrams: guide to design and implementation'
Ticket: MARG-DRAWINGS
Status: active
Topics:
    - marginalia
    - reader
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/check/read.go
      Note: What the check reads in a diagram
    - Path: repo://pkg/htmltext/drawing.go
      Note: The image of an svg in an HTML text
    - Path: repo://web/e2e/drawings.test.ts
      Note: Tests in the browser, with attacks
    - Path: repo://web/src/shell/inside.ts
      Note: Finding the link across the edge of a shadow root
    - Path: repo://web/src/text/drawing.ts
      Note: Links and names in a drawing
    - Path: repo://web/src/text/svg.ts
      Note: The harmless copy of an SVG, in two shadow roots
ExternalSources: []
Summary: How Mermaid and SVG drawings get the links and cards of the text around them, safely, and how the check reads them
LastUpdated: 2027-01-01T17:34:54.555023445-05:00
WhatFor: ""
WhenToUse: ""
---

# Links in diagrams: guide to design and implementation

## What a reader gets

Marginalia is a program that shows the texts and the source of a repository in a browser. It knows the files of the repository and the names that its source
defines. So a text can say `` `Draw()` in src/image.go `` without writing a link: the page makes both words into links. When the pointer rests on one, a **card**
appears with the comment above the function, its first line, and where it is defined. A press opens the source in a tab, beside the text.

None of this worked in a diagram. This guide is about three changes:

1. In a **Mermaid** diagram, links and names behave as in the text around it.
2. So they do in an **SVG** drawing that is part of a text.
3. `marginalia check`, which reports references that lead nowhere, looks into diagrams, too.

An SVG file that a text shows as a picture, `![words](address)`, stays a picture. That can be a later step, and uses the same parts.

The guide was written before the code and revised after it. What is described is built. "Before" means the revision `58f3194`. Where the first plan was wrong, the text says so,
because the same idea would come to the next person, too.

## How a diagram came to the page before

A text comes from the server as its source. The page makes HTML from it, and puts this HTML into the page as a string. Three kinds of diagrams take different
ways, all in `web/src/text/`:

| In the file | What the page made of it | Links |
|---|---|---|
| ```` ```mermaid ```` in Markdown | `<mermaid-picture>` with the source inside, an element of our own. When it is in the page, it loads the library Mermaid, and puts the SVG that this draws in place of the source (`diagram.ts`) | `click A href "…"` makes an `<a>`. The browser followed it itself: the page was loaded anew, there was no card, and a relative address led to a wrong place |
| ```` ```svg ```` in Markdown | `<img src="data:image/svg+xml,…">` (`markdown.ts`) | none |
| `<svg>` in an HTML text | the same. The server makes the `<img>`, and puts the style sheet of the book into it (`pkg/htmltext/drawing.go`) | none |

An image is used on purpose. A browser runs no script in an image, loads nothing for it, and lets no link in it be pressed. Anybody who can write a comment
can write a ```` ```svg ```` block, and the page can do everything that its reader can do: a script in a drawing could write comments in their name.

The cards themselves are the same for every link. `shell/pointer.ts` listens to the whole document. It looks for the nearest `<a>` around the pointer that has certain attributes:

| Attribute | Meaning |
|---|---|
| `data-in` | the address in `href` is a page of ours: open it in a tab, and show a card for it |
| `data-id="src/image.go/Draw"` | the link is about this name: show its card |
| `data-rule`, `data-hint` | a script of the repository made the link, and has its own card |

An attempt showed that this is enough. In a page with a Mermaid diagram I added `data-in` and `data-id` to the `<a>` elements by hand. Card, menu of the right
button and press then worked as in the text. So the work is to *make* such links, and to make SVG safe enough to be more than an image. Only for SVG does `pointer.ts` have to change,
see "What it costs" below.

## What a word means: the context

Whether `Draw()` is a link depends on the text in which it stands. Everything that is needed to decide it is in one object, `Context` in `web/src/text/world.ts`. The part that shows a
text makes it, and each function that makes links gets it:

| Field | What it says |
|---|---|
| `world` | the repository: its settings, all its files, its lists of texts |
| `path` | the file in which the text stands. A relative address begins there |
| `at`, `files` | the milestone that the text belongs to, if there is one, and the files of that time |
| `meaning` | for each word that is a name of the source: what it is and where |
| `own` | for each word that a script of the repository makes a link: where it leads |
| `old` | the names that only an *earlier project* has. Some repositories continue another one, and their texts speak of both |

`meaning`, `own` and `old` come from the server, in answer to a question about the whole text. They can come after the text is on the screen.

## Links in a drawing

The file `web/src/text/drawing.ts` has one function that works on an SVG which is drawn already:

```ts
// Makes the links of a drawing ours, and names in its labels links. Gives how many there are then.
export function link(drawing: Element, ctx: Context): number;
```

It does two things.

**Links that the author wrote.** For each `<a>` it takes `href`, or if there is none `xlink:href`, as older programs write it. It asks the function `target(url, ctx)`, as for a link in
Markdown. An address of ours has the kind of page in front: a file of the source is at `/src/` and its path, a text at `/doc/` and its path. In a text in the folder `docs/`, this is what comes out:

| Written | `target(…)` gives | The element gets |
|---|---|---|
| `../boot/image.c#L4` | `{ in: "/src/boot/image.c#L4" }` | this `href`, and `data-in` |
| `https://example.com` | `{ out: … }` | the attributes `target="_blank"` and `rel="noopener noreferrer"` |
| `../boot/gone.c`, `javascript:…` | `null` | the `<a>` becomes a `<g>`, a `<tspan>` or a `<span>`, and what is in it stays |

**Names in labels.** A label is a piece of text in the drawing that is in no link: a text node, whatever is around it. In SVG this is mostly `<text>` or `<tspan>`. Mermaid also writes HTML
into a `<foreignObject>`, and because text nodes are what counts, this makes no difference. Each label goes through `refs(text, ctx, code, old)`. This function exists, and finds files, names and words
with a rule in the text of a document. It changes nothing: it gives a list of places, each with a beginning, an end and an address. `old` says whether the drawing names the earlier
project, and then the names of that one count, too. What is at such a place is put into a new `<a>`:

```
<text>calls map_image()</text>   →   <text>calls <a data-in data-id="boot/image.c/map_image" href="…">map_image</a>()</text>
```

The parameter `code` needs a decision. Text between backquotes is code, and there `Draw` alone is the function. In a sentence it has to be `Draw()`, because
"draw" and "start" are also English. A label has no backquotes. The rule is in `labelRefs`: **a label is read as a sentence, unless it is one word that can only be a name.** It can only be a name if it has an
underscore inside, or a capital letter *behind a small one or a digit*:

| Label | Read as | Link to a function of this name |
|---|---|---|
| `map_image`, `showCard`, `DocumentView` | name | yes |
| `Start`, `start`, `IO` | sentence | no. The author writes `Start()` |
| `calls showCard` | sentence | no. The author writes `calls showCard()` |

A label can be broken into several lines, each in an element of its own. A name that is broken is not found.

## How a drawing gets its context

The HTML of a text is a string, and React puts it into the page with the component `Html` (`shell/Html.tsx`). An element in it, such as `<mermaid-picture>`, knows
only what stands in the string. The context cannot stand there: it has thousands of files.

So each element of ours that is a drawing has a property `context`, and `drawing.ts` says which ones there are:

```ts
export interface Drawing extends HTMLElement { context: Context }
export const DRAWINGS = 'mermaid-picture, svg-picture';
```

`Html` got one more property, `ctx`. After React has changed the page, it gives the context to the drawings inside:

```tsx
useLayoutEffect(() => {
  if (!ctx) return;
  for (const e of box.current!.querySelectorAll<Drawing>(DRAWINGS)) e.context = ctx;
}, [html, ctx]);
```

A drawing can get a context several times: the meaning of names may come later than the text. It must not make links in what has links already. So it keeps what it was made of,
and begins from there each time. For Mermaid this is the SVG as a string, as the library gave it. For `<svg-picture>` it is the source in the address of the `<img>`.

Some pages make a new object with the same content each time they are drawn. `same(a, b)` therefore compares the seven fields, each with `===`. If all are the same, nothing happens.

`Html` is given `ctx` where a whole block is drawn: in a document, in comments, on pages of a script, in cards, and for the messages of commits. In headings and
lines of a table there are no diagrams.

## An SVG that is not an image

The string stays nearly as it was:

```html
<svg-picture><img src="data:image/svg+xml,…" alt="…"></svg-picture>
```

`<svg-picture>` (`web/src/text/svg.ts`) is a second element of ours. When it gets its context, it reads the source out of the `<img>`, builds a harmless copy, and calls `link` for that. **If
`link` gives 0, the image stays.** Links that lead nowhere are no links by then, so a drawing with only such ones is also shown as an image. A drawing that has nothing to press is thus shown as before, to the pixel.
The image stays, too, if the source is no correct XML, or has more than 500,000 letters: an image that large is drawn faster.

### The copy

The browser parses the source with `DOMParser`. The result is a document of its own, in which nothing runs. From it, a new tree is written with elements and
attributes from two lists, `ELEMENTS` and `ATTRIBUTES` in `svg.ts`. This is how HTML texts are read, too: what is not named does not get out.

- **Elements**: shapes, groups, text, gradients, patterns, markers, masks, filters, `use`, `image`, `a`, `style` and animations. What is not in the list goes with everything in it. For example
  `script`; `foreignObject`, which can hold any HTML; and `title`, which the browser would show beside our card. The name of the whole drawing becomes its `aria-label`.
- **Attributes**: those for geometry and for looks, `id`, `class` and `style`. Therefore no `onclick`, and no `data-…`: a drawing must not say itself that it is a link of ours.
- **Addresses** are `href`, and `xlink:href` only if there is no `href`, as in a browser. The copy has only `href`. In an `<a>` anything may stand for the moment, because `link` asks the function `target(…)` for each. In
  `<image>`, only a picture that is in the address itself (`data:image/png`, `jpeg`, `gif`, `webp`). Everywhere else only `#id`, a place in the same drawing.
- **Animations** may not change an address: `<set attributeName="href" to="javascript:…">` is an old trick.

There is a second fence, which exists already: the server sends a *Content Security Policy*, with which the browser runs no script that is written into a page, follows no
`javascript:` address and loads nothing from other computers.

### Why it gets a shadow root, and then a second one

A drawing in the page shares two things with it. Its `<style>` counts for the whole page: a rule `p { color: red }` would colour all paragraphs, and our rule for
`.box` would colour its boxes. And its ids are those of the page: two drawings with `id="arrow"` would use the same arrow.

A **shadow root** is a part of the page with styles and ids of its own. An element with a shadow root does not show what is
written in it, here the `<img>`, unless there is a `<slot>` in the root. So "the image stays" means: a `<slot>` in place of the copy.

An image also inherits nothing from the page, and nothing in it can leave its frame. Two lines do the same for our element: `all: initial`, and `contain: content`. The second one holds back even an element with
`position: fixed`, which could otherwise lie on top of the whole page.

The first plan had one shadow root with these two lines and the styles of the drawing. It was not safe. A style sheet in a shadow root can speak of the element that *has* the root, with `:host`, and a rule
with `!important` in it is stronger than ours:

```css
:host { position: fixed !important; inset: 0 !important; contain: none !important }
```

`scripts/03-one-root-or-two.mjs` tries it. With one root, this drawing covers the whole window, and everything that one presses is in it. So there are two roots, one in the other:

```
<svg-picture>
  outer root     our frame:  :host { all: initial; display: block; contain: content }
    <div>
      inner root   our look for links, and the styles of the drawing
        <svg>        the copy
```

In the inner root, `:host` is the `<div>`, and that is inside the frame, whatever the drawing says about it. The same style sheet then makes the drawing flat, and nothing else changes.

One thing in the styles has to be written differently. In an image, `:root` is the `<svg>`, and style sheets often keep their colours there: `:root { --ink: #333 }`. In a shadow root, `:root` is nothing. Each
`:root` is replaced by `:host > svg`. That is a search for one word, not a reader for CSS. If it is wrong somewhere, for example in a string, then a colour in this drawing is wrong, and nothing outside of it.

### What it costs: events

A shadow root hides its elements from the page. A listener of the document sees `<svg-picture>` as `event.target`, and not the `<a>` in it. `scripts/01-what-a-shadow-root-does.mjs`
shows what comes through:

| Event | At the document |
|---|---|
| press, right button | comes, and `event.composedPath()[0]` is the real element |
| `pointerover` from outside into the drawing | comes, and `composedPath()[0]` is the real element, too |
| `pointerover` from one element of the drawing to another | **does not come**: seen from outside, the pointer stays on the same element |

The last one matters. The pointer enters the drawing beside a link, goes to the link, and no card would appear. So the inner root listens itself. If the pointer *came from* another element in the same root
(`event.relatedTarget`), `<svg-picture>` sends an event `inside`, with the original one as its `detail`. These are exactly the moves that do not reach the document, so no move is heard twice. `pointer.ts` gives both
kinds to the same function.

`pointer.ts` also asks "in which view is this link?" with `link.closest('.dview')`, and `closest` ends at the shadow root. Two functions in `web/src/shell/inside.ts` know the way out:

- `realTarget(event)` gives the element that an event is really for.
- `up(element, selector)` is `closest`, but goes on with the element that holds the root.

They take the place of `event.target` and `closest` where a link can be in a drawing: in `pointer.ts`, `linkItems.ts` and `textMenu.ts`.

### Other ways

| Way | Why not |
|---|---|
| Put the copy into the page without a shadow root, and rename ids, classes and the selectors in the style sheet | It needs a reader for CSS. Where that one is wrong, a drawing changes the page |
| Keep the image, and lay invisible fields over the links | The place of a word is known only after the same copy was laid out with the same style. A reader could not see what is a link |
| Let the server write the copy, as for the rest of an HTML text | Comments and Markdown are made into HTML in the browser. There would be two lists of what is allowed, and the weaker one decides |
| Mermaid in a shadow root, too | It makes its own ids for each diagram, and its rules count only below them. It works today |

### An image needs more than a page

Comparing copies and images showed a mistake that was older than this work. A browser draws an `<svg>` in a page without further words. As an image it is a file of its own, and has to say that it is SVG:
`xmlns="http://www.w3.org/2000/svg"`. In a book with 200 drawings in ```` ```svg ```` blocks, none had it, and all were shown as broken images. `asImage` in `markdown.ts` now adds what is missing. The server did so already for
HTML texts.

## The check

`marginalia check` reads each text on the server, in `pkg/check/read.go`. It leaves out what stands between ```` ``` ````, because that is an example. A diagram is not an example, so now it is read. From it,
the check takes the same two things as the page: addresses, and words.

- **Mermaid**: the address in `click A href "…"`, `click A "…"` and `link A "…"`. Every other line counts as words, except comments (`%%`).
- **SVG**, in both kinds of texts: the addresses of `<a>`, and the words in `<text>`. `htmltext.Read` finds them, and gives the line of each. Its new field `Drawn` has the words. They are not in `Said`, the words of the
  text itself, because the page also uses that one for "Explained in", the list of texts that explain a file.

`flowchart`, `subgraph` and `style` are words then, too. This does no harm, because the rules for words are those for sentences, and these report only three things: a path with a folder that exists or existed, a file
name that the repository had once, and `name()` if the source had this name once. A keyword of Mermaid has no `()` and no ending.

A diagram is often older than the source that it shows. So the check may find more than the links do. It was compared with the version before it, in the texts with diagrams of five repositories:

| Repository | Findings before | Now |
|---|---|---|
| geppetto | 32 | 36 |
| go-go-goja | 117 | 119 |
| esp32-s3-m5 | 17 | 17 |
| compiler-toolkit | 47 | 47 |
| a folder of 500 notes | 121 | 125 |

Six of the ten new ones are right: functions and files that are gone. The four in the notes are wrong. These notes describe other repositories, and a path there begins with `scripts/`, a folder that the
notes have, too. The same happens in sentences, so it is a question for the rule and not for diagrams.

For an HTML text there was one more gap. A book has a file for each chapter, and a link `#ch6` in one of them can mean a place in another. The server knows which, and changes the address (`Options.Link` in
`pkg/htmltext`). It did not do so in a drawing. The function `drawing` in `pkg/htmltext/drawing.go` now does it for each `<a>`, before the page sees the image.

## Order of the work

1. `drawing.ts`: `link` and the rule for labels. `ctx` for `Html`. `<mermaid-picture>` uses both. This is useful alone.
2. `<svg-picture>`: the copy, the two shadow roots, `up` and `inside` for `pointer.ts`, `linkItems.ts` and `textMenu.ts`.
3. The server: `Options.Link` in drawings, the words and links of drawings, and the check.
4. Help: `guidebook.md` for writers, `configuration.md` for the check, README.

## How it is tested

- **Without a browser** (`web/src/text/text.test.ts`): which part of a label is a link; the strings for both elements. Tests of these files run without a page, so `link` itself cannot be tested there.
- **In a browser** (`web/e2e/drawings.test.ts`), for Mermaid, ```` ```svg ```` and `<svg>` in HTML: the card of a name after the pointer *went through* the drawing; the menu; a press
  opens a tab and does not load the page; a dead link is words; a second drawing with the same ids keeps its own; a drawing without links is still an `<img>`.
- **Attacks**, in a comment: `onload`, `<script>`, `<foreignObject>`, `javascript:` in `href`, `xlink:href` and `<set>`, `data-ticket`, a style sheet with `p { display: none }`, and one with the `:host` from above.
  None of it may be in the page afterwards, and nothing may run.
- **The same look**: `scripts/02-copy-and-image.mjs` opens the texts of a repository, and compares each copy with its image. In the 44 texts of a book, all 199 drawings with a link had the size of their image and, after a
  blur of two pixels, no different place. Without the blur there are differences at edges, because the two lie some tenths of a pixel apart.
- **Server** (`pkg/htmltext`, `pkg/check`): lines of links and words in drawings, `#ch6`, and findings in both kinds of diagrams.

Playwright has one trap. Before it presses a link, it asks the page which element is at that place. For an `<a>` in a `<text>` it takes the answer for another element that lies on top, and waits until the time is over. The tests therefore
move the mouse themselves, to the middle of the link.

To try it by hand: put a ```` ```mermaid ```` block with the name of a function and `()` into any text of a repository, run `marginalia serve` there, and rest the pointer on the name. A card has to appear.

## What stays open

- An SVG file that a text shows as a picture has no links. The server would have to give its source to the page, and `<svg-picture>` could do the rest.
- Text in a drawing cannot be selected for a comment on these words. In Mermaid it can, in SVG neither before nor after this change.
- CSS `@import` and fonts of a drawing are not loaded. In an image they are not, either.
- A name that stands in a box links only the word. The whole box is a link if the author writes `click`.
