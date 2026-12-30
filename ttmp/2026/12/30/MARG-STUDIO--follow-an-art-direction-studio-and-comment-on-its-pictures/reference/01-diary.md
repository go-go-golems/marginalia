---
Title: Diary
Ticket: MARG-STUDIO
Status: active
Topics:
    - go
    - marginalia
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "How comments on pictures and the pages of a studio were built, with what went wrong"
LastUpdated: 2026-12-30T15:41:24.729317956-05:00
WhatFor: ""
WhenToUse: ""
---

# Diary

## Goal

Marginalia shows what an art direction studio does, and a person can point at a spot in a picture and say something about it.

## Step 1: Guide and its review

The guide explains both systems to a newcomer, then the plan. Before writing it I measured what the plan depends on: how often a picture is one of a series, how long an artist is silent, and what happens to a database when somebody only reads it.

### Prompt Context
**User prompt (verbatim):** "Ok, create a new docmgr ticket for that then, Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable. 1 deepseek review.

Then implement, commit at appropriate intervals and keep a detailed diary as you work (using the diary format from the skill)

Finally,  write a detailed project report for the obsidian vault as a deep dive technical analysis blog post using a textbook writing style (no analogies, see skill).
 Commit and push the bsidian vault when done (go-go-parc vault).    (+ deepseek review)"
**Assistant interpretation:** "That" is the recommendation from the answer before: build the desk of a studio into Marginalia, and leave the making to the project. Of the five steps in it, I had proposed to do pictures and the read-only studio first, and to use them before building more. This ticket has these two.
**Inferred user intent:** To see what the studio is doing and to comment where they look, instead of pasting addresses and screenshots into a terminal.

### What I did
- Wrote `design-doc/01-pictures-and-the-studio-in-marginalia-analysis-design-and-implementation.md`, one review by DeepSeek (`sources/01-design-review.txt`), revised, uploaded to the reMarkable (`/ai/2026/12/30/MARG-STUDIO`).
- `scripts/01-views-in-several-rounds.py` and `scripts/02-pauses-between-signs.py` make the numbers in it again.
- Tried reading a copy of a studio's database with the same SQLite driver that Marginalia has.

### Why
- The page of a work is ordered by view and not by round. This is only right if views really come back, so it was counted first: 1768 of 1824 and 313 of 315 pictures.

### What worked
- The driver refuses writes with `mode=ro`, and all rows of the largest table take about 2 ms. So no clever queries are needed.

### What didn't work
- The first call of the review ended with exit code 0 and an empty file, as in the ticket before. The same call worked the second time. The cause is still not known.
- My first limit for "nothing new" was 10 minutes, with the sentence that 95 % of the pauses are shorter. The reviewer saw that this is only true for one of the two studios. Counted by work, 10 minutes would have marked 19 of 40 works, 15 minutes 12.

### What I learned
- Reading in WAL mode is not without traces: it creates an empty `-wal` file and touches `-shm`. A stamp made from these files would report news because we have looked.
- `cp studio.db` loses what is only in the WAL: 16 pictures in the first studio. `sqlite3 -readonly … ".backup copy.db"` does not.

### What was tricky to build
- One row of the table `person` is a work and an artist at the same time, and one row is neither. The first draft said this in two places, far apart, and the reviewer could not put them together.

### What warrants a second pair of eyes
- The change of `comments.db` from format 3 to 4. An installed program from before cannot open the file any more.

### What should be done in the future
- The parts under "Later" in `tasks.md`, after the first two have been used in a real studio.

### Code review instructions
- Read the guide from "The design".

### Technical details
- Of 274 events in both databases, 207 are from the art director, 67 from the desk, none from the user.
