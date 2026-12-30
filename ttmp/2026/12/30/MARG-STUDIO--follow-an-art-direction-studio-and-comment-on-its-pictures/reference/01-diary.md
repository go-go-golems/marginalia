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
RelatedFiles:
    - Path: repo://pkg/comments/store.go
      Note: Format 4
    - Path: repo://pkg/picture/picture.go
      Note: Areas and cutouts
    - Path: repo://pkg/studio/things.go
      Note: Addresses of things in a studio
    - Path: repo://web/e2e/studio.test.ts
      Note: The studio in a browser
    - Path: repo://web/src/live/live.ts
      Note: News that were missed
    - Path: repo://web/src/picture/Stage.tsx
      Note: A picture with its frames
ExternalSources: []
Summary: How comments on pictures and the pages of a studio were built, with what went wrong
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

## Step 2: Comments on pictures

Any picture of a repository can now be opened and commented on, as a whole or at a spot. The agent reads where the picture is, which pixels are meant, and gets a file with what was in the frame. This part needs no studio and was built first for that reason.

### Prompt Context
**User prompt (verbatim):** see Step 1
**Assistant interpretation:** Steps 1 to 3 of the plan in the guide.
**Inferred user intent:** see Step 1
**Commit (code):** a249bd2 — "Comments on pictures: an area, the hash, and a cutout for whoever was not there"; 1f96124 — "The page shows pictures: a frame drawn on one says what a comment is about"

### What I did
- `pkg/picture`: `Area`, `Cut`, `Hash`, `Size`. It knows nothing of comments.
- `pkg/comments/store.go`: format 4 with `area` and `seen`; a file in format 3 goes on. `testdata/format-3.sql` is the old schema as the old program has made it, with a comment, a note, a person and a message that was taken back.
- `pkg/server`: `postThread` takes an area; `/api/file` compares the hash; `GET /api/threads/{id}/area`; `/picture/…?at=lab-01`.
- `marginalia comments pending|wait|show` prints the picture, the area in pixels and the cutout.
- `web/src/picture/`: the arithmetic of frames, and the stage. `web/src/views/PictureFile.tsx`. In a document, pressing a picture opens it.
- `web/e2e/pictures.test.ts`, with PNGs that the test makes itself (`web/e2e/png.ts`).

### Why
- The cutout has a margin and a frame, and is not only the area. A piece of 86 pixels without its surroundings does not say where one is.
- The hash is also kept for comments on the whole picture. So these say as well that the picture has changed.

### What worked
- The whole way ran in the browser test at the first try: draw, write, reload, save, read as an agent, answer, change the file, see how it was.

### What didn't work
- `TestPixels`: an area of a thousandth at the right edge became an empty rectangle, because both of its sides were rounded to 400. The beginning now stays inside of the picture.
- `DeleteNote` with the id of a comment deletes nothing, by design. My first version removed the cutout all the same. I saw it when I read the function again, and there is a test now.
- Two expectations of the browser test were wrong, not the page: with two open tabs there are two cutouts, and a press at 5 pixels is at 3 % and not at 0.

### What I learned
- A photograph can carry a note that it has to be turned. A browser turns it, Go does not. An area would then be cut out at the wrong place, so `Size` refuses such a picture: a place in percent is better than a wrong cutout.
- `dist/marginalia` in this folder is the program of a server that runs in another repository. `make build` would replace it, and its next command would change that repository's comments to format 4 while the running programs know only 3. All builds of this ticket go to another folder.

### What was tricky to build
- `On`, the place of a draft, had lines without exception. It is now a `Thing`, perhaps with lines (`On extends Thing`), and `linesOf` gives the lines or null. The two views with lines ask through it.
- An SVG is a picture and a source file. It opens as a picture, and "Source" shows its lines.

### What warrants a second pair of eyes
- `prepare` in `pkg/comments/store.go`: the change of the format, for the only copy of what people wrote.
- `turned` in `pkg/picture/picture.go` reads bytes of a file by offsets.

### What should be done in the future
- Pictures in HTML texts are shown but cannot be pressed yet.

### Code review instructions
- `pkg/server/write.go`, `postThread` and `cutOut`; then `web/src/picture/Stage.tsx`.
- `go test ./pkg/picture ./pkg/comments ./pkg/server`, then the browser test with `MARGINALIA=<a build of this branch> pnpm -C web test:browser`.

### Technical details
- What an agent reads:
  ```
  === 3111e4  docs/box.png
      picture:  /…/docs/box.png  (600 x 400)
      the area: from 150,100 to 270,180 in it
      cut out:  /…/.marginalia/areas/3111e4.jpg
  --- READER, 2026-12-30 15:53
  This box is too bright.
  ```

## Step 3: Reading a studio, and its place in the server

Marginalia can read the database of an art direction studio while the artists write into it. It gives works, rounds, papers and pictures addresses, and a comment on one of them tells the art director whose work it is and where the picture is. Nothing in this part can start or change anything in a studio.

### Prompt Context
**User prompt (verbatim):** see Step 1
**Assistant interpretation:** Steps 4 and 5 of the plan in the guide.
**Inferred user intent:** see Step 1
**Commit (code):** de134bf — "A reader for the database of an art direction studio"; 38bbdc4 — "The studio in the server, and in what an agent reads of a comment"

### What I did
- `pkg/studio`: `Now` reads all tables in one transaction and keeps the result until `Stamp` changes. `Find` turns an address into a picture, a round, a paper or a work.
- `pkg/server/studio.go`: `/api/studio`, `/api/studio/work`, `/api/studio/paper`, `/gallery/…`. In `postThread` the studio is one more case of what a comment can be on.
- `marginalia comments` prints the title, the page, the work, the file, the area and the cutout. `marginalia config` says whether the studio can be read.
- `pkg/studio/testdata/studio.sql`: the real tables with two works that I made up. The browser tests use the same file.

### Why
- The title of a thread is made by the server. If the page sent it, anybody in the network could write "The cliff: round 12" on a comment about something else.
- The setting `studio` is not sent to the page, only that there is one. The path of a folder outside of the repository concerns nobody in the network.

### What worked
- The first run over both real studios: 2142 pictures in 10 ms, 449 in 3 ms. No file was missing, and `Find` found every picture by its address.
- The race detector had no complaints with a writer that adds a round every few microseconds.

### What didn't work
- The copied tables had `CREATE TABLE sqlite_sequence`, which SQLite makes itself: `SQL logic error: object name reserved for internal use: sqlite_sequence (1)`. The line is gone from the fixture.
- `Written` was the date of the file. For the two copies the page said "The last change was 17 minutes ago", and the studios had been quiet for a day. It is `Changed` now, the newest of all times in the data.
- A test said that the path of the studio must not be in `/api/config`, looked for `art`, and found it in `apart`.

### What I learned
- Reading creates an empty `studio.db-wal` and touches `studio.db-shm`. If the stamp counted these, each reading would be news, and the news would cause the next reading.

### What was tricky to build
- Go and the browser write the same address differently: Go leaves `:` and `@`, the browser does not. All comparisons in the page go through `targetOf`, which compares names and not addresses.

### What warrants a second pair of eyes
- `Studio.Find`: names from outside are only compared with known ones and never become a path. `Studio.Picture` uses `os.OpenInRoot`, so that a link inside of the gallery does not lead out of it either. The tests have both.
- Two changes within one tick of the file system's clock, in a WAL that is written over from its beginning, have the same stamp. The next change repairs it.

### What should be done in the future
- N/A

### Code review instructions
- `pkg/studio/studio.go`, then `things.go`; `go test -race ./pkg/studio ./pkg/server`.

### Technical details
- What the art director reads:
  ```
  === 5a21c0  The last sun on the bones: 2175, round 1
      page:     /studio/picture/evening/2001-r1-2175.jpg
      work:     evening
      picture:  /…/art/gallery/evening/2001-r1-2175.jpg  (300 x 200)
      the area: from 75,50 to 150,100 in it
      cut out:  /…/.marginalia/areas/5a21c0.jpg
  --- READER, 2026-12-30 16:09
  Much too bright.
  ```

## Step 4: The pages of a studio

There are three pages about the studio and one for each work. The page of a work is where one spends the time: a picture, the same view of all other rounds below it, and the arrow keys go through them. I looked at the pages with the data of both real studios before I wrote the tests, and changed four things because of what I saw.

### Prompt Context
**User prompt (verbatim):** see Step 1
**Assistant interpretation:** Step 6 of the plan in the guide, and the check with real data from step 7.
**Inferred user intent:** see Step 1
**Commit (code):** 4ce0dd2 — "Pages of a studio: what happens now, all works, the plan, and one work"

### What I did
- `web/src/studio/shots.ts` puts the pictures in order, by view and by round, and knows nothing of React. `look.ts` chooses the picture before the page goes to it.
- `web/src/studio/Overview.tsx`: Now, Works, Plan. `WorkPage.tsx`: one work.
- `Text` in `DocumentView.tsx` shows any text with its comments now, so a paper is read and commented on like a document.
- `web/e2e/studio.test.ts` with a desk that writes while the page is open.

### Why
- The guide had all rounds in full, one below the other. A work of the long walk has up to 181 pictures, and the largest ones are 70 MB together (152 pictures of `pasture`). Only the chosen round is shown in full, the others are a line each. A view with 12 rounds loads 4.3 MB.
- A picture and a round are places in the page of their work and have no pages of their own. So one moves between rounds without a new tab for each.

### What worked
- With the real data each page is there in less than half a second, and all its pictures in one second.
- No smaller copies of the pictures are needed. The strip loads the same files that the arrow keys show large, so the next one is already there.

### What didn't work
- `studio.test.ts` failed once in four runs, when others ran beside it: a new round did not appear within 8 seconds. This was no matter of patience. `live.ts` took the first state that it heard as known. What had changed between loading the page and beginning to listen was missed until something else changed, also for files and comments, and it has been so since the page exists. A test that holds back `/api/events` failed each time before the repair and passes now.
- `pictures.test.ts` failed once in eight runs: `.thread` is also the field that one writes in, so the test did not wait for the saved comment. The tests look for `details.thread` now.
- The strip of rounds was below the edge of the window, because the picture took all of the height.
- Two works have the title "A cup", by two artists. The cards show the short name as well.

### What I learned
- Of two failures that came only now and then, one had a real cause in the page, and the other was an error of the test. Both looked the same in the log.

### What was tricky to build
- The page follows the newest round. But somebody who is writing about a picture must keep it, or their frame would be on another one. So the picture is, in this order: the one that was chosen, the one that has a draft, the newest one.
- A comment of another round is on a picture that is not shown. `arrive` first chooses the picture (`lookFor`), and then looks for the comment in the page.

### What warrants a second pair of eyes
- `once` in `web/src/live/live.ts`, since all news go through it.
- `useArrows` listens on the whole document, only while the page of the work is the one in use.

### What should be done in the future
- See "Later" in `tasks.md`. First this should be used with a studio that is at work.

### Code review instructions
- `web/src/studio/shots.ts` with its test, then `WorkPage.tsx`.
- `MARGINALIA=<a build of this branch> pnpm -C web test:browser`

### Technical details
- | Page | first content | with all pictures | pictures |
  |---|---|---|---|
  | `/studio`, long walk | 369 ms | 845 ms | 4, 1.3 MB |
  | `/studio/works` | 312 ms | 798 ms | 6, 1.4 MB |
  | a view with 12 rounds | 458 ms | 987 ms | 13, 4.3 MB |
  | `/studio/plan` | 131 ms | 598 ms | none |

  The second column includes 500 ms in which nothing more was loaded, that is how the script knows the end.

## Step 5: Help pages, and a picture that showed two flaws

The guidebook tells an agent how to read a comment on a picture, and what an art director does with one on a work. The settings and the README describe both parts. While I took a picture for the README I saw that the number of a frame covered what the frame was about.

### Prompt Context
**User prompt (verbatim):** see Step 1
**Assistant interpretation:** Step 8 of the plan in the guide.
**Inferred user intent:** see Step 1
**Commit (code):** b7fbd34 — "Help for comments on pictures and for studios"

### What I did
- `pkg/doc/guidebook.md`: "A comment on a picture", "You are the art director of a studio", and a warning that all programs on one `comments.db` have to be replaced together.
- `pkg/doc/configuration.md`: "Pictures", "A studio" and the key `studio`. `README.md`: the same for people.
- `web/pictures.mjs` takes `docs/images/picture.png` as well.

### Why
- The README shows no picture of a studio. The two that I have belong to another project, and its pictures are not mine to publish here.

### What worked
- `TestExamplesFit` found my example with a line that a terminal would have broken.

### What didn't work
- The number in a frame covered the "1" of a processor in the picture. It is above the frame now, and inside only at the upper edge.
- I looked for the comments of a clone in `.marginalia/`, and there was no such folder. Its settings say `data: reader/private`. For a moment I did not know which file my program had changed. It was the clone's own. The one of the original was as before: format 3, 25 threads, written on 29 December.
- The page called the words of the art director those of "The artist", and wrote "iphone-noise, iphone-noise" for a round without a number.

### What I learned
- A clone is only a safe place for a trial if `data` is a path inside of it. An absolute path there would have led my build to the live file, and changed its format. Look at `marginalia config` first.

### What was tricky to build
- N/A

### What warrants a second pair of eyes
- The three steps for the art director in the guidebook. No art director has used them yet.

### What should be done in the future
- `dist/marginalia` and `dist/marginalia-live` run in another repository with the old format. Replace both together.

### Code review instructions
- `marginalia help guidebook`, `marginalia help configuration`

### Technical details
- N/A

## Step 6: Report for the vault

The report explains the two parts to somebody who knows neither Marginalia nor the studios. It is built around what I had believed and what turned out differently.

### Prompt Context
**User prompt (verbatim):** see Step 1
**Assistant interpretation:** A textbook-style report without analogies, one review by DeepSeek, then commit and push the vault.
**Inferred user intent:** The knowledge should outlive this ticket.
**Commit (code):** N/A in this repository. The report is in the vault `go-go-parc`, `Projects/2026/12/30/PROJECT REPORT - Marginalia - Pointing at a place in a picture that somebody is still changing.md`.

### What I did
- Three figures from the copy of the first studio, with a comment that I wrote for them.
- One review (`sources/02-report-review.txt`), one revision. Then I looked at the report in Marginalia itself, with its figures and diagrams.

### Why
- The branch is not pushed. So "Try it" begins with an experiment that needs only `sqlite3`.

### What worked
- The experiment was made for the report and says more than my notes: the time of `-shm` changes with each reading only while no other program has the database open. With a writer it stayed as it was. A watcher that includes `-shm` can therefore seem correct in a test with a writer.

### What didn't work
- The first call of the review was empty with exit code 0, for the third time in two tickets. The second one worked.
- In the draft the hash seemed to explain how a comment gets to a later round. It does not: each round has new files. The reviewer had expected a wrong thing in round 12.
- The first diagram went from left to right and was too small to read.

### What I learned
- N/A

### What was tricky to build
- N/A

### What warrants a second pair of eyes
- N/A

### What should be done in the future
- After a push of this branch, the report could link to the code.

### Code review instructions
- N/A

### Technical details
- N/A

## Step 7: Pull request, and a finding of the scanner

The branch is pull request 7. One of its nine checks failed: gosec saw a path that is made from a word of the request.

### Prompt Context
**User prompt (verbatim):** "yes" (to the question whether to push `task/studio` and open a pull request into `main`)
**Assistant interpretation:** Push, open the pull request, and see that its checks pass. Not merge.
**Inferred user intent:** N/A
**Commit (code):** the commit "Cutouts are opened within their folder"

### What I did
- `Store.OpenCutout` uses `os.OpenInRoot`, as `Studio.Picture` does. `GET /api/threads/{id}/area` opens cutouts with it.

### Why
- The finding was no hole: the id must be that of a comment that the reader may see, and a test tries `..%2fx`. But a safeguard at the place where the file is opened is better than a remark for the scanner.

### What worked
- The scanner of the check, in its own image, reports G703 before the change and nothing after it.

### What didn't work
- The gosec on this computer is older and does not know G703. It reported nothing in both cases.
- Two scans of everything at the same time, without a limit and without a build cache, brought the load of the computer to 127. They were stopped. One after the other, for two packages and with `--cpus 3`, both took about a minute.

### What I learned
- The pre-push hook of `lefthook.yml` runs `goreleaser --clean`, which empties `dist/`. Here the hooks are not installed. Where they are, a push would delete a program that runs from there.

### What was tricky to build
- N/A

### What warrants a second pair of eyes
- N/A

### What should be done in the future
- Do not run programs that are in use from `dist/`.

### Code review instructions
- `go test ./pkg/comments -run TestCutout`

### Technical details
- N/A

## Step 8: Two findings of the review

Codex had reviewed the pull request three minutes after it was opened. I had only watched the checks, said that it was ready, and saw the two findings when I was asked for them. Both were right, and each was a part of something larger.

### Prompt Context
**User prompt (verbatim):** "did you address the code review findings?"
**Assistant interpretation:** Check the findings on pull request 7 and repair what is wrong.
**Inferred user intent:** N/A
**Commit (code):** the commits "Comments on the earlier project stay on this computer" and "A new round leaves alone what one writes about a round"

### What I did
- `Server.withheld` in `pkg/server/read.go`: a comment on the earlier project is only shown on this computer. `visible` and `getState` ask it.
- `writtenOn` in `web/src/studio/shots.ts`: a draft on a picture or a round, also an answer to a comment on one, keeps the page where it is.

### Why
- The finding was about cutouts: `GET /api/threads/{id}/area` did not ask whether the picture belongs to the earlier project. Pictures of that project are not listed (`binary` in `pkg/repo/repo.go`), so nobody can comment on one today, and there is no such cutout. But the same question was missing for all comments, and there it mattered: `/api/threads` gave the quoted lines and those around them to the network. This has been so since before this branch.
- The second finding was about a comment on a round. An answer had the same fault.

### What worked
- Both tests failed before the repair: the network got `int old_thing(void) {`, and the field was gone while the test typed.

### What didn't work
- My first repair was only in `visible`. The test also asks `/api/state`, which goes through the comments by itself and still named the file.
- The test looked for "old" and found the name of a field, as in Step 3 with "art" and "apart".

### What I learned
- Checks that pass and a review without findings are two things. `gh pr checks` does not show comments.

### What was tricky to build
- N/A

### What warrants a second pair of eyes
- Whether other answers of the server name files of the earlier project. `/api/events` hides them already.

### What should be done in the future
- N/A

### Code review instructions
- `go test ./pkg/server -run TestCommentsOnTheEarlierProject`; `web/e2e/studio.test.ts`, "a new round leaves alone …"

### Technical details
- In glimmung-os, which has an earlier project and is open to the network, no comment is on a file of it. So nothing was shown there.
