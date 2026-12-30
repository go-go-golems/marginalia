---
Title: 'Pictures and the studio in Marginalia: analysis, design and implementation'
Ticket: MARG-STUDIO
Status: active
Topics:
    - go
    - marginalia
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/comments/store.go
      Note: threads and messages; gets areas and format 4
    - Path: repo://pkg/server/watch.go
      Note: tells open pages what is new
    - Path: repo://pkg/server/write.go
      Note: accepts comments
    - Path: repo://web/src/navigation/address.ts
      Note: which view an address shows
    - Path: repo://web/src/views/FileView.tsx
      Note: shows a file; pictures are new here
ExternalSources: []
Summary: How Marginalia shows the pictures and texts of an art direction studio, and how a person comments on a spot in a picture
LastUpdated: 2026-12-30T16:00:00-05:00
WhatFor: To understand both systems, and to build or change this part
WhenToUse: Before working on comments on pictures, pkg/studio or the pages below /studio
---

# Pictures and the studio in Marginalia: analysis, design and implementation

## What this is about

Marginalia is a program that shows a git repository in the browser. A person reads its texts and its source there, and writes comments beside a line or a paragraph. A coding agent, a large language model that works in a terminal, reads these comments with a command and answers them. The answers appear in the browser.

An **art direction studio** is a way of working with several such agents on something that one judges by looking at it. The person who owns the project talks to one agent, the **art director**. The art director writes a **brief** for each piece of work and starts another agent, an **artist**, who does it. The artist changes the code of a world in 3D, takes pictures of it, looks at them, and changes the code again. In the evening there are a few hundred pictures, and one question: is this what we want?

The owner of the project has used two such studios. In both, they could see everything on a page and could comment on nothing in a useful way. So they pasted addresses and screenshots into the terminal of the art director: "but the white should be whiter", "what's the picture at the bottom of the brief, is it related?". This document describes how Marginalia learns to show a studio, and how a person points at a spot in a picture and says something about it.

After reading it you should be able to say what happens between "somebody drags a frame over a cliff in a picture" and "the art director reads what is wrong with it, and sees the same cliff". You should also know where each part of that is in the code.

The two chapters about the systems describe code that existed on 2026-12-30, Marginalia at commit `87416a6`. "The design" describes what this ticket builds. "Later" lists what it leaves out on purpose. What was tried before writing: reading copies of both real databases, and the measurements in "What is missing". Everything else in the design is a plan; the diary of this ticket says what became of it.

## The first system: a studio

### Who does what

There are three roles. Two of them are programs.

- The **owner** is a person. They say what the project is for, and what they like.
- The **art director** is one long session of an agent. It writes briefs, starts artists, looks at each round of pictures, writes to artists while they work, and decides what is taken into the project.
- An **artist** is an agent with a **persona**: a profession and a taste, for example "a lighting artist who has lit evenings for animated films". It works in a copy of the repository of its own, so that ten artists do not disturb each other.

One artist does one **work**, and each work has exactly one artist. Both share one name, such as `evening`, and one row in the studio's database, in the table `person`. This document says *work* for what is made and *artist* for who makes it, but in the database they are the same row. The table has one more row, with the name `director`: the art director takes pictures, too, and these need somebody to belong to. So "all works" always means: all rows of `person` except `director`.

### One round, from real data

A work goes on in **rounds**. In each round the artist changes something, says what, takes pictures from the same places as before, looks at them, and says what follows. This is round 12 of `evening`, a valley with the ribs of a great animal at sunset, as it is in the database of the first studio:

```
work      evening   "The last sun on the bones", chapter basin, model deepseek-4.1-flash
round     12
note      what the artist has changed, in their words
pictures  r12-2175.jpg   r12-2235.jpg   r12-2262.jpg   ...   sheet-r12.jpg
next      what the artist sees in them, and will do because of it
verdict   "The most beautiful work that has come out of this studio so far. ...
           Two small faults: a large flat leaf right in front at 2175, and
           bright rock behind the ribs at 2290."
```

Two things matter here. First, the art director's verdict names places: "at 2175", "behind the ribs at 2290". These numbers are meters along a trail, and each is a position of the camera. The names of the pictures have the same numbers. Second, `r12-2175.jpg` has a predecessor `r11-2175.jpg` and a successor. They show the same place in another state. This document calls such a series a **view**: the view `2175` of the work `evening` has one picture for each round.

A **sheet** puts the pictures of one round, and those of the round before, on one large image. The artist looks at sheets, because one image costs less than ten.

Besides the pictures there are **papers**: Markdown texts that belong to a work.

| Kind | Written by | What it is |
|---|---|---|
| `brief` | art director | what shall be made, what is wrong today, which views to take |
| `rules` | art director | the rules of the studio, the same for most works |
| `notes` | art director | directions between two sessions, or a message while the artist works, with the artist's answer below it |
| `report` | artist | what was made, what is open |

At the end the art director makes a **decision**: a work is `taken` into the project or put `aside`.

### Where all this is kept

The studio's tools are in the repository of the project, not in Marginalia: `worlds/studio/` in the project where both studios ran. `crew.sh` starts artists and passes messages on. `round.sh` takes the pictures of one round. `desk.mjs` collects what lies in the artists' folders into one database and serves a page, the **desk**.

```
 .studio/                              git does not see this folder
   studio.db                           a SQLite file: works, rounds, papers, tasks ...
   gallery/<work>/<time>-<name>.jpg    a copy of every picture, never changed again
   crew/<work>/                        the artist's copy of the repository, and its session

 artist ──round.sh──> crew/evening/persona/pictures/r12-2175.jpg, r12.txt, r12.next.txt
                              │
                       desk.mjs collects, every 3 seconds while it runs
                              v
                    gallery/evening/1798495241103-r12-2175.jpg   and rows in studio.db
```

These are the tables that this ticket reads. Times are milliseconds since 1970.

```
person   id, title, who, persona_id, model, thinking, chapter, why, works,
         seconds, steps, started, ended, task_id
round    person, key, n, at, note, next, said_note, said_next, verdict
picture  id, person, key, name, sheet, file, w, h, at
paper    person, kind, n, title, body, pictures, at
decision person, at, what, text
project  id, title, why, state, position          chapter  id, n, name, sentence, state
task     id, project, title, text, why, state, persona, person, created, changed
persona  id, name, profession, text, looks, hates, unknown, model, state
event    id, at, task, thing, what, text, made_by
sound    id, person, key, file, label             only in one of the two studios
```

A picture belongs to a round through `(person, key)`, and through nothing else. `key` is usually the number of the round as a text, but pictures that were taken outside of a round have a key such as `loose-1798494131219`, and the table `round` has a row for these as well, without a number. `file` is the path below `.studio/`. Its name begins with the time in milliseconds, so no two pictures share a file, and a file never gets other content.

## The second system: Marginalia

### The parts

```
 browser                                       the computer with the repository
 ┌──────────────────────────────┐   HTTP    ┌──────────────────────────────────┐
 │ web/src                      │ <───────> │ marginalia serve                 │
 │  navigation/ what an address │           │  pkg/server   answers as JSON    │
 │              shows           │           │  pkg/repo     files, git         │
 │  views/      one per tab     │  events   │  pkg/comments comments.db        │
 │  comments/   write, answer   │ <──────── │  pkg/config   .marginalia.yaml   │
 │  api/        questions       │           └───────────────┬──────────────────┘
 └──────────────────────────────┘                           │ .marginalia/comments.db
                                            ┌───────────────┴──────────────────┐
                                            │ marginalia comments wait | reply │
                                            │ in the terminal of an agent      │
                                            └──────────────────────────────────┘
```

The server and the commands never talk to each other. Both open the same SQLite file, so either works without the other.

- `pkg/config/config.go` reads `.marginalia.yaml`, a file at the top of a repository that says what is special there. An unknown key is an error.
- `pkg/repo/repo.go` gives files. `Files` asks git which files there are, and `Known(path)` says whether a path is one of them. The server opens only known files. The folder `.studio/` is ignored by git, so for `pkg/repo` it does not exist.
- `pkg/comments/store.go` keeps comments. More about it below.
- `pkg/server/server.go` has the table of addresses, and decides who may ask. `read.go` answers questions, `write.go` accepts comments, and `watch.go` tells open pages that something is new.
- `web/src/navigation/address.ts` turns an address such as `/src/pkg/repo/repo.go` into a value that says which view shows it. `web/src/views/View.tsx` chooses the component.

### How a comment on a line works today

A person presses the number of line 12 in a file. This is what follows.

1. The page makes a **draft** in its Redux store (`web/src/state/drafts.ts`). A draft has a text, and an `On`: the path, the first and last line, and the **quote**, which is the text of these lines.
2. The person writes and presses Ctrl+Enter. The page sends `POST /api/threads` with the path, the lines, the quote and the text.
3. `postThread` in `pkg/server/write.go` compares the quote with the file. If the lines have changed since, it answers with an error, and the draft stays.
4. `Store.NewThread` in `pkg/comments/store.go` writes a **thread**, which says what the comment is about, and its first **message**. It keeps the quote and three lines before and after it.
5. `marginalia comments wait`, which the agent has started, looks into the database once a second. It finds a thread that waits for an answer, prints it with its lines, and ends. The agent reads what was printed.
6. The agent changes something and runs `marginalia comments reply <id>`. That adds a message.
7. The server notices that `comments.db` has another time or size, and tells every open page. The page asks again and shows the answer.

Later, when the file has changed, `Thread.Locate` in `pkg/comments/locate.go` finds the quoted lines at their new place. If they are gone, the page shows them as they were. So a comment keeps what it was about, even when that no longer exists. The design below does the same for pictures.

### How a page stays up to date

While at least one page is open, the server looks for changes every 400 milliseconds (`hub` in `pkg/server/watch.go`). It makes a **pulse**: a few short values, one for each kind of thing that can change. `Tree` changes with the files, `Comments` with the comments. If the pulse differs from the last one, it is sent to all pages over a connection that stays open (`GET /api/events`). `web/src/live/live.ts` compares it with the previous pulse and marks only the matching answers as old. RTK Query, the library that asks the server, then asks again for those that are on the screen.

## What is missing, and how we know

Four observations decided the design. All come from the two studios as they were on 2026-12-30, with everything in their WAL: 31 and 10 works, 2142 and 449 pictures. The numbers can be made again with the scripts in this ticket's folder `scripts/`.

**The owner did not use the forms of the desk.** The desk has forms for new tasks and remarks, and it writes down in `event` who used them. Of 274 events, 207 are from the art director, 67 from the desk itself, and none from the owner. In the same days they wrote to the art director in the terminal, with addresses of the desk and with screenshots. So they did look at it. A form at a task was not what they needed. They needed to say something about what they were looking at.

**A picture is almost always one of a series.** Without the sheets and the art director's own pictures, the first studio has 1824. Of these, 1768 (97 %) show a view that occurs in more than one round. In the second it is 313 of 315 (99 %). The desk shows each round as a group of its own. To see whether a cliff became darker, one scrolls between two groups and remembers. A page that is ordered by view can put both pictures in one place.

**Words about a place in a picture are slow and get lost.** The art director's handbook has the experience: "A drawing on their own picture is the shortest way to say where, how much and how bright." The same is true for the owner. A frame over the cliff needs no "behind the ribs, on the left, the bright part".

**The desk rebuilt what Marginalia has.** `desk.mjs` and its page have their own Markdown (here `web/src/text/markdown.ts`), documents (`web/src/views/DocumentView.tsx`), unsent texts (`web/src/state/drafts.ts`), an inbox for the agent (`marginalia comments wait`) and access from other computers (`marginalia serve --network`). The only thing that Marginalia lacks is to treat a picture as something one can read and comment on, and to know what a studio is.

## The design

### What Marginalia does, and what it does not do

The line between the two systems goes between *showing* and *making*.

| Marginalia | The project |
|---|---|
| shows works, rounds, pictures, papers, tasks | starts and stops artists |
| takes comments, and hands them to the art director | decides what an artist is told |
| reads `studio.db` | writes `studio.db` |

Making stays in the project, because it depends on it: how a picture is taken, which models exist, what an artist may touch. There is a second reason, which is safety. `marginalia serve --network` lets every computer in the network use the page without a password. A page that can start programs would give this ability to everybody in the network. **No request to Marginalia ever starts a process of the studio.**

A comment goes to the art director and not to the artist. The art director knows the brief and the other works, so it can turn "too bright" into a direction that fits. It also protects the artist's attention: every message to an artist interrupts a round.

The work has two parts, and the first is useful without the second:

1. **Pictures**: any picture in any repository can be opened and commented on, at a spot or as a whole.
2. **The studio**: if `.marginalia.yaml` says where a studio is, there are pages for it. Their pictures and texts can be commented on in the same way.

### Part 1: a comment on a picture

#### The area

A comment on a line needs two numbers. A comment on a spot in a picture needs four: where the frame begins, and how large it is. We keep them as fractions of the width and height, from 0 to 1, and call them the **area**.

```
 (0,0) ────────────────────────────┐        area = [0.12, 0.40, 0.18, 0.15]
   │                               │
   │        ribs                   │        x = 0.12    12 % from the left
   │   ┌────────┐                  │        y = 0.40    40 % from the top
   │   │ cliff  │                  │        w = 0.18    18 % of the width
   │   └────────┘                  │        h = 0.15    15 % of the height
   └───────────────────────────(1,1)
```

Fractions have three advantages over pixels. The page shows a picture smaller than it is, and does not have to convert. An SVG has no pixels. And an area means the same place in the next round of a view, also if that picture has more pixels. This last point needs the same framing: position, direction, lens and proportions. The name of a view stands for these, and nothing checks them. If the artist has moved the thing itself, the frame is where the thing was.

A comment without an area is about the picture as a whole.

#### What the picture was like

Lines of a file have a quote. A picture needs something for the same purpose, because `docs/images/page.png` can be made anew tomorrow, and "this button" is then somewhere else. At the moment of the comment the server keeps two things:

- the **hash** of the picture's bytes (SHA-256), in the database. If the picture now has another hash, it has changed since;
- a **cutout**: a small JPEG with the area, a margin around it, and a thin frame at its edges. It lies in `.marginalia/areas/<id of the thread>.jpg`.

Both, and the check that the area is possible, come from one reading of the file. If the server read it once for the hash and once for the cutout, the file could change in between, and the hash would belong to another picture than the cutout.

The cutout has two readers. The page shows it when the picture has changed: "This picture has changed since. It was:". The agent opens it to see what the person pointed at. It is a file and not a value in the database because an agent can only look at files.

The Go standard library reads PNG, JPEG and GIF. For WebP and SVG there is no cutout. The comment is saved with its area all the same; the agent then reads the area in percent instead of pixels, and the page says that the picture has changed without showing what it was.

#### The database

`threads` gets two columns, and the file's format goes from 3 to 4.

```sql
ALTER TABLE threads ADD COLUMN area TEXT;  -- [x, y, w, h], each from 0 to 1, in JSON
ALTER TABLE threads ADD COLUMN seen TEXT;  -- the hash of the picture when this was written
PRAGMA user_version = 4;
```

Today `Store.prepare` refuses every file with another version. `comments.db` is the only copy of what people wrote, so it must be carried over and not begun anew. `prepare` therefore gets a case for version 3 that runs these statements in the transaction it already has. After that, an older program refuses the file with "has the format 4, and this program knows only 3". This matters if two copies of the program use one repository: both have to be replaced together.

#### The page

A picture opens at the address that its file already has, `/src/docs/images/page.png`. Today this view is an empty source file. The new view shows the picture and takes areas. Its component is called the **stage**, and the studio's pages use the same one.

- Dragging over the picture makes an area, and a field for the comment opens below. A press without dragging makes a small area around that point.
- Every open comment with an area is a frame on the picture. Pressing the frame goes to the comment.
- A button makes a comment about the whole picture.
- In a document, pressing a picture opens it. Until now nothing happened.

```
 pointerdown ──> start = position in the picture, as fractions
 pointermove ──> area = the rectangle between start and here, kept within 0..1
 pointerup   ──> if smaller than 1 % in both directions, it was a press:
                     area = 6 % of the width and of the height around start,
                     moved inwards where it would leave the picture
                 draft begins with { path, area }
```

### Part 2: the studio

#### The setting

```yaml
studio: .studio        # the folder with studio.db and gallery/
```

Without it, nothing of what follows exists: no page, no entry in the bar. The path can also lead out of the repository. That is useful for looking at the studio of another working copy.

#### Reading a database that somebody else writes

A new package `pkg/studio` reads `studio.db`. The desk writes into the same file at the same time, so three properties of SQLite matter.

The desk's file is in **WAL mode**. In this mode a change is first written to a second file, `studio.db-wal`, and later copied into `studio.db`. Readers and the writer do not wait for each other. It follows that `studio.db` alone can be old: in the first studio it has 2126 of the 2142 pictures, and the last 16 are only in the WAL. So a copy for a test is not made with `cp`, but by SQLite, which reads both files and can do so while the desk writes: `sqlite3 -readonly studio.db ".backup copy.db"`.

We open the file with `mode=ro`. SQLite then refuses every write, whatever our code does. I tried this with a copy: a `DELETE` ends with "attempt to write a readonly database", and `studio.db` keeps its time and size. But one thing does change. A reader in WAL mode creates an empty `studio.db-wal` if there is none, and touches `studio.db-shm`, a file that all readers share.

This third property is a trap for the **stamp**, the short value that tells whether there is news. A stamp from the times of all three files would change because we have read. The page would ask again, we would read again, and so on without end. The stamp is therefore made from `studio.db` and from `studio.db-wal`, and an empty WAL counts as a missing one. `studio.db-shm` is never looked at.

Reading everything is fast enough to do at once: all rows of the largest table, `picture`, took about 2 milliseconds on the laptop where this was written. So `pkg/studio` has no clever queries. It reads all tables in one transaction, builds Go values, and keeps them until the stamp changes.

```
func (s *Studio) Now(ctx) (*All, error):
    stamp = s.Stamp()
    if s.kept != nil and s.keptStamp == stamp:  return s.kept
    db = open("studio.db", mode=ro)             # opened anew each time: the desk can
    tx = db.Begin()                             # replace the file (desk.mjs import)
        read chapters, works, rounds, pictures, papers, decisions, tasks, ...
    all = join(...)
    s.kept, s.keptStamp = all, stamp
    return all
```

If the folder or the database is missing, the answer is an empty studio with `there: false`, and the page says so. A studio's database appears with the first artist, so its absence is an ordinary state.

#### What is computed

Four things are not in the database and are computed in `pkg/studio`. The page gets the results, so that the rules are in one place and have tests.

**The view of a picture** comes from its name. The round does not: it comes from `key`, also when the name says something else.

| Name | View |
|---|---|
| `r12-2175.jpg` | `2175` |
| `r12-2290_-90.jpg` | `2290:-90` |
| `round3/190.jpg` | `190` |
| `r4-mirror.jpg` | `mirror` |
| `sheet-r12.jpg` | none: the column `sheet` says that it is a sheet |
| `base/812.jpg`, or any other name | the name without its ending: `base/812` |

`2290_-90` is a camera at 2290 meters that looks 90 degrees to the left. In briefs the same position is written `2290:-90`, because `:` is not good in file names. The page shows the form with `:`, so that a word in the brief and the label of a picture are the same.

**The state of a work**: `works` while the artist is at work; otherwise what the newest decision after the end says, `taken` or `aside`; otherwise `waits`, for the art director's judgement. The art director is in the table `person` as well, for the pictures that they take themselves, and has the state `director`.

**The last sign**: the time of the newest round or picture. The handbook tells of an artist who thought for 170 steps while nothing appeared, and nobody noticed. *Now* always shows how old the last sign of an artist at work is, and marks it when it is more than 15 minutes. This is a hint to look, and not an alarm: an artist who thinks for a quarter of an hour may be right to do so. The limit is a compromise. In the 40 works with a beginning and an end, a limit of 15 minutes would have marked 12, one of 10 minutes 19, and one of 20 minutes 6 (`scripts/02-pauses-between-signs.py` in this ticket).

**The title of a thing**, in words: "The last sun on the bones: 2175, round 12". It is what the art director reads above a comment.

#### Every thing has an address

Comments on files are found by their path. Things of a studio have no path in the repository, so each has an address of the page instead. The table `threads` already has the columns `url` and `title`, for bookmarks of pages. A comment on a studio's thing uses them. A bookmark is a thread of the kind `note`, a comment one of the kind `comment`, so the two stay apart.

| Address | What it is | A comment can also have |
|---|---|---|
| `/studio/work/evening` | the work as a whole | |
| `/studio/picture/evening/1798495241103-r12-2175.jpg` | one picture | an area |
| `/studio/round/evening/12` | the words of a round, and the verdict | selected words, in `sel` |
| `/studio/paper/evening/brief-1` | a paper | lines and selected words, as in a file |

The words of a round are a few sentences, so a comment on them needs no line numbers: it keeps the words that were selected. A paper is a longer text, and the art director can still change it. For the server it is a list of lines like a file, so the quote, the lines around it and `Thread.Locate` work without a change.

The server does not believe an address that is sent to it. `Studio.Find(address)` returns the thing or nothing, and the title that is saved is the one that `Find` gives, not one from the browser. So the art director never reads a name that somebody has invented.

```
type Thing struct {
    Title   string    // "The last sun on the bones: 2175, round 12"
    Work    *Work     // whose it is
    Picture *Picture  // of a picture
    Round   *Round    // of the words of a round
    Paper   *Paper    // of a paper; its text has the lines
}
```

#### The pages

**Now**, at `/studio`, answers "what is going on?" in this order: who is at work, with their newest picture, their last words and their last sign; which works wait for a judgement; the newest rounds of all works; what has happened to the tasks.

**Works**, at `/studio/works`, has one card for each work, in groups by state, with the newest picture and the last verdict.

**Plan**, at `/studio/plan`, has the projects with their tasks, and the personas.

**A work**, at `/studio/work/evening`, is the page this ticket is about.

```
┌ The last sun on the bones ───────────────────────── Compare │ Papers ┐
│ a lighting artist · deepseek-4.1-flash · basin · taken      │ Brief  │
│                                                             │ Rules  │
│ [2175] 2235  2262  2290:-90  2326  2368:95  2440  sheets    │ Report │
│ ┌─────────────────────────────────────────────────────────┐ │        │
│ │                                                         │ │ Task   │
│ │              the stage: view 2175, round 12             │ │ ...    │
│ │        ┌──────┐                                         │ │        │
│ │        └──────┘  a comment                              │ │        │
│ └─────────────────────────────────────────────────────────┘ │        │
│  r1  r2  r3  r4  r5  r6  r7  r8  r9  r10  r11 [r12]         │        │
│                                                             │        │
│  comments on this picture                                   │        │
│  said about this view in other rounds                       │        │
│                                                             │        │
│  Round 12   changed: ...   sees: ...   verdict: ...         │        │
│  Round 11   ...                                             │        │
└─────────────────────────────────────────────────────────────┴────────┘
```

One chooses a view above the stage and a round below it. The left and right arrow keys go from round to round, so one sees the place change. *Compare* lays the picture of another round over the first, with a slider that says how much of each is visible.

A comment belongs to one picture, but it is about a place that comes back. If somebody said in round 9 that the cliff is too bright, the question in round 12 is whether it still is. So the stage also shows the comments from other rounds of the same view: as dashed frames at the same area, and below under "Said about this view in other rounds".

**A paper**, at `/studio/paper/evening/brief-1`, is shown by the component that shows documents, `web/src/views/DocumentView.tsx`. It opens as a tab, so it can stand beside the pictures. Pictures that came with a paper are at its end, each with the name under which the text mentions it. The name is in the name of the file: `1798493724940-brief-1-was.jpg` was `tmp/brief/was.jpg` for the artist. The owner's question "what's the picture at the bottom of the brief, is it related?" shows that a picture without a name is not understood.

#### What the art director reads

`marginalia comments wait` prints a comment on a file with its lines. For a picture it prints where the picture is, where the area is, and where the cutout is:

```
=== 3fa91c  The last sun on the bones: 2175, round 12
    page:     /studio/picture/evening/1798495241103-r12-2175.jpg
    work:     evening
    picture:  /home/…/.studio/gallery/evening/1798495241103-r12-2175.jpg  (1434 x 896)
    the area: from 172,358 to 430,493 in it
    cut out:  /home/…/.marginalia/areas/3fa91c.jpg
--- READER (Ada), 2026-12-30 16:20
This cliff is as bright as the ribs. Only the bones should have sun.
```

The art director opens the cutout and sees the cliff. `work:` is the name that the project's own command needs, so the next step is short:

```sh
studio/crew.sh tell evening "The cliff in this frame is as bright as the ribs. …" \
    /home/…/.marginalia/areas/3fa91c.jpg
marginalia comments reply 3fa91c <<< "I have told evening. Look at round 13."
```

The reply appears beside the picture. This is the whole way from a frame to a direction, and Marginalia did not have to know `crew.sh` for it.

#### Files of the gallery

The page needs the pictures themselves. `GET /gallery/evening/1798495241103-r12-2175.jpg` gives a file below `gallery/`. Three rules protect it: only endings of pictures and sounds are answered; the file is opened with `os.OpenInRoot`, which refuses every path that leads out of the folder, also through a symbolic link; and the answer has the content type of its ending. Since a file in the gallery never changes, the browser may keep it for a year. Going through twelve rounds is then immediate the second time.

## Interfaces

### HTTP

| Request | Answer |
|---|---|
| `GET /api/config` | as before, and `studio: true` if there is one |
| `GET /api/state` | as before, and `studio`: the stamp. `answers` and `queue` also have `url` and `title` |
| `GET /api/file?path=docs/a.png` | as before. A thread has `area`, and `exact` is false if the picture has changed |
| `GET /api/threads/{id}/area` | the cutout. A private note is shown only to its author |
| `GET /api/studio` | the overview for *Now*, *Works* and *Plan* |
| `GET /api/studio/work?id=evening` | one work with its rounds, pictures, papers without their texts, and threads |
| `GET /api/studio/paper?id=evening&paper=brief-1` | a paper in the form of `/api/file`, so that the same component shows it |
| `GET /gallery/{work}/{file}` | a picture or a sound |
| `POST /api/threads` | additionally `area`, and `url` for comments |

A comment on a picture of the studio is sent like this:

```json
{ "url": "/studio/picture/evening/1798495241103-r12-2175.jpg",
  "area": [0.12, 0.40, 0.18, 0.15],
  "text": "This cliff is as bright as the ribs.", "ask": true }
```

`postThread` checks in this order. Each failure is a sentence for the reader, and their draft stays.

```
if url given:   thing = studio.Find(url)        or 404 "There is no such thing in the studio."
if area given:  each number within 0..1, w and h above 0, and the frame inside the picture
                the target is a picture         or 400 "There is no such place in the picture."
if lines given: the target has lines, and they equal the quote    or 409, as today
save the thread; then write the cutout
```

The cutout is written after the thread. If that fails, for example because the disk is full, the comment is still saved, and the server's log says why there is no cutout.

A bookmark of a page (`kind: note` with `url` and `title`) works as before, for all pages.

### Go

```go
package picture                                   // knows pictures, and nothing of comments

type Area [4]float64                              // x, y, w, h: fractions of the picture
func (a Area) Valid() bool
func (a Area) In(w, h int) image.Rectangle        // in pixels
func Cut(r io.Reader, a Area) ([]byte, error)     // a JPEG with margin and frame
func Hash(b []byte) string

package studio                                    // reads a studio, and never writes

func Open(folder string) *Studio                  // the folder may be missing
func (s *Studio) Stamp() string
func (s *Studio) Now(ctx context.Context) (*All, error)
func (s *Studio) File(name string) (*os.File, error)   // of the gallery
func (a *All) Find(address string) *Thing
```

### The page

`On` in `web/src/state/drafts.ts` always has lines today. It becomes two types: a `Thing` says what a comment is about, and an `On` is a thing with lines.

```ts
export type Area = [x: number, y: number, w: number, h: number];
export interface Thing {          // a file or a page, and perhaps a part of it
  path?: string;  url?: string;  sel?: string;  area?: Area;
}
export interface On extends Thing { at: string; line: number; end: number; quote: string[] }
```

## Implementation

The steps are in the order of their dependencies. Each ends with something one can use and a commit.

**1. Areas in the store.** `pkg/picture` with its tests; format 4 with the change from 3; `Place.Area`, `Place.Seen`, `Thread.Area`. *Test:* a database in format 3 with a comment, a note and a person is opened, and nothing is lost.

**2. Pictures in the server and the commands.** `postThread`, `getFile`, the route for the cutout, what `comments wait` and `show` print. *Test:* a comment with an area on a PNG; the PNG is replaced; `exact` is false and the cutout still shows the old one. An area that leaves the picture is refused.

**3. The stage in the page.** `web/src/picture/` with the stage and its arithmetic, `FileView` for pictures, pressable pictures in documents. *Test:* a unit test for the arithmetic; in the browser, drag a frame, write, and find it again after loading the page anew.

**4. `pkg/studio`.** Setting, reading, stamp, views, states, `Find`. *Test:* a small database made in the test, in WAL mode, with a writer that goes on while we read. The stamp is the same before and after reading.

**5. The studio in the server.** The three answers, the gallery, comments on things, the pulse. *Test:* a path with `..`, a symbolic link out of the gallery and a file ending in `.html` are all refused.

**6. The pages.** Addresses, *Now*, *Works*, *Plan*, a work, a paper; the entry in the bar. *Test:* in the browser, open a work, go through the rounds, compare, comment, let the command answer, and see the answer.

**7. Real data.** Copies of both databases, with their WAL, and the real galleries. How long does a page take? Does each view have the pictures it should have?

**8. Texts.** The help pages `guidebook` and `configuration`, the README, and pictures for it.

### Where to begin

```sh
git switch task/studio
make lint test test-web                      # must pass before you change something
sed -n 1,200p pkg/comments/store.go          # the store, which step 1 changes
sqlite3 -readonly <project>/.studio/studio.db '.schema'
```

Never point a program that you are building at a `comments.db` that somebody uses: it would be changed to the new format, and the installed program could not open it any more. The tests make repositories of their own.

## What can go wrong

| Situation | What happens |
|---|---|
| The desk does not run | Nothing is collected, so nothing new appears. *Now* shows when the database was last changed. |
| The desk's program writes while we read | Nobody waits. We see the state before or after a transaction, never a part of it. |
| A column that we need is missing | The answer is an error with the name of the column. A missing table `sound` is normal. |
| The studio is deleted | The comments stay, with their titles and cutouts. The page of the work says that it is no longer there. |
| Two people comment on the same spot | Two threads, two frames. |
| A picture is replaced while somebody writes | The comment is saved with the hash of the new picture. The person looked at the old one. This is possible for files of the repository and is accepted; in a gallery it cannot happen. |

## Decisions

**In Marginalia, and not a separate tool.** A separate tool would need documents, comments, drafts, live updates, people and commands for an agent. All of that exists here. The cost is that a program for reading repositories now knows the tables of a studio. It stays small because it is one package and a few pages, and because without the setting nothing of it is active.

**Read the database, and do not define another format.** Two real studios with 41 works exist in this format, so everything can be tried with real data today. The other way would be that studios write files in a format of Marginalia. That is cleaner and would have to be built in the project first. If a third project wants a studio, this should be decided again.

**An address, and not a new kind of thread.** A column for the studio in `threads` would need new rules everywhere that threads are listed, linked and answered. An address needs none, because lists and links already use `url`.

**Fractions, and not pixels.** See above. The cost is that a program that wants pixels needs the size of the picture. The command prints both.

**Pictures at full size, without smaller copies.** Small versions of the pictures would make the pages lighter. Whether that is needed is measured in step 7, and not assumed here.

## Later

These parts were agreed on, but come after this ticket. The first two parts should be used in a real studio before more is built on them.

- **What became of a comment.** Today the art director says it in a reply. A link from the comment to the round that answered it would let one check it at a glance.
- **The wall.** Marking pictures as "more like this", and a page with all of them that the art director reads before writing a brief. "This is my favourite aesthetic" was one of the messages that the owner wrote in the terminal.
- **The desk's commands** (`show`, `say`, `decide`, `task`, `persona` and others) as `marginalia studio …`. Then `desk.mjs` can go, and Marginalia writes the database. Until then its rules and its schema belong to the project.
- **One runner for artists** that several projects share, with a command for the camera from each project.
- **Drawing** on a picture, **reading an artist's session**, and a **link for guests** that only shows.
