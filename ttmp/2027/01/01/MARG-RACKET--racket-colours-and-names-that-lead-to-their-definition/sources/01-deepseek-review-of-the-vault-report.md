# Review of the vault report by DeepSeek, as a newcomer

deepseek-4.1-flash through Pi, 2027-01-01, of the draft before its revision.

## What this is, in plain terms

Marginalia displays a git repository as web pages: text beside code, with comments and links from names in prose to definitions in code. This report describes adding support for an HTML compiler textbook. Five features are described: processor-specific sections, MathML formulas, figure previews, comments attached to a single code line, and Racket name links. The report says all five work and have tests, but the branch is not merged. It is a design-and-field-report, not an installation guide.

Trace a normal use: the server parses an HTML file into an allowlisted block tree, preserving MathML and marking sections with `only: "arm"` etc. The page renders blocks. A listing is one HTML string; code-line comments are drawn beside it through React portals. Clicking `sum_to` looks up the code index; for Racket, `racket-names` can supply exact uses from `check-syntax`, including prefix or struct-generated names.

A failure: line-based regexes cannot understand Racket brackets, so a local `define` can be mistaken for an exported one. The bracket reader handles nesting; `check-syntax` supplies exact bindings. For contract-wrapped or pattern-bound names, a binding is guessed and accepted only if the definition is later known to be a struct. Other failures: MathML was previously stripped for safety, portal insertion broke cursor/moved-element identity, and a CSS class collision went unseen.

**Actually run / validated:** the branch, unit tests, browser tests, examples, and manual observations. **Still open:** merge, chapters 3–9 (tables containing listings), method calls like `(send x area)`, retrying unexpandable files, and plain names inside HTML listings. “Try it” is a concrete experiment, not evidence that the whole book works.

## Where I had to guess or jump ahead

> “A comment is stored with such line numbers and the text of these lines. If the file changes later, Marginalia looks for the text again.”

I interpreted “looks for the text again” as re-anchoring by matching the quoted source, but the matching rules are unstated. I needed an earlier explanation of comment identity and what happens when duplicated lines move.

> “All blocks that follow get the field `only: "arm"`, until the next mark. The page already hid blocks with this field…”

I inferred this is a render-time filter, not server deletion. I needed a short architecture note saying filtering belongs to the page while sanitization belongs to the server.

> “Each line of the listing becomes an element with its number in the file… an effect adds an empty `<div class="incode">` behind each line that has a comment.”

I guessed that “behind” means visually below or alongside, not behind in z-order. I needed the DOM relationship and why an effect is necessary stated before the diagram.

> “For `s:sum-to` in line 5, check-syntax reports a *jump*.”

I assumed a jump is a source-location mapping from a use to a definition. The term arrives before its meaning is clear; a one-sentence definition was needed earlier.

> “The kinds of all definitions are known only at the end, and that is when the condition is checked.”

I inferred two passes: collect candidate uses, then validate after all definitions are classified. I needed the pipeline order spelled out before this exception.

I also jumped at “the page had looked for a link only at the first sign of a word.” “Sign” appears to mean character or source span, not a literal punctuation mark. A glossary would have helped.

## Pictures

I cannot see either picture. The descriptions suffice for the main claims—links, formula, listing, x86/Arm switch, inline comment, and the name card—but not for judging visual quality, spacing, or the reported 245-pixel tab shift. Those visual-regression claims remain unverified from the text alone.

## What I would try first

Start with the “Sums” example and the commands in “Try it”: run `racket-names` on `sum.rkt` and `main.rkt`, check column 27 and the contract-out case, then run `marginalia names check`. That isolates the most surprising machinery—Racket analysis and validation—before reviewing the browser-side portal behavior.

