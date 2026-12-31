# Changelog

## 2026-12-31

- Initial workspace created

## 2026-12-31

Guide to design and implementation, with a spike that runs its examples on 149 tickets

## 2026-12-31

Cards and kinds of documents are part of the design; other wishes went to MARG-UX

## 2026-12-31

A folder .marginalia.d with several files that import each other; two findings of the review repaired in the spike; sizes measured again

## 2026-12-31

Names in the list of files: sidebar, file, label, side; example 17

## 2026-12-31

Built steps 1 to 4: date and topics of a ticket, .marginalia.js and .marginalia.d, folders in the data and on the page; help page javascript

## 2026-12-31

Names in the list of files (second half of step 8); the runtime gets the entries once after each change; what took too long is tried again

### Related Files

- pkg/script/labels.go — asks the first rule that fits a file
- pkg/script/world.go — what the rules get

## 2026-12-31

New rules without a restart (step 11): a changed script is loaded into a new runtime; mistakes and new settings are shown on the page

### Related Files

- pkg/script/origin.go — compares and loads the files of a script

## 2026-12-31

Pages that a script describes, with queries, blocks and parameters (step 6, and the parameters of step 9)

### Related Files

- pkg/script/pages.go — computes a page

## 2026-12-31

Words that become links by a rule of the script (step 5)

### Related Files

- pkg/script/words.go — searches and asks the rules

## 2026-12-31

Cards for every kind of link, which a script can change (step 7)

### Related Files

- pkg/server/card.go — own contents of cards

## 2026-12-31

Views: how documents of one kind are shown (step 8, first half)

### Related Files

- pkg/script/views.go — finds the view and its sections

## 2026-12-31

Symbols as a query, repo.symbol and choose: step 9 is complete

### Related Files

- pkg/script/symbols.go — looks up symbols, asks choose

## 2026-12-31

marginalia types, and doc for the readers: step 10 is complete

### Related Files

- pkg/script/types.go — declarations from the grammar and the Go types

## 2026-12-31

marginalia run and the module marginalia/live: step 12, the last one, is complete

### Related Files

- pkg/live/live.go — the module
- pkg/script/program.go — runs a script that a person starts

## 2026-12-31

Second review: overlapping links, words in descriptions of folders, and comments that are open while the rules change

### Related Files

- pkg/script/blocks.go — words of folders
- web/src/text/links.ts — overlaps
