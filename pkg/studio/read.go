package studio

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"

	"github.com/pkg/errors"
)

// All is what a studio's database has. Times are in milliseconds since 1970.
type All struct {
	There    bool    // there is a database, and it has works
	Changed  int64   // when somebody has done something. The file's own date is that of a copy
	Works    []*Work // in the order of their beginning
	Projects []Project
	Tasks    []Task
	Personas []Persona
	Chapters []Chapter
	Events   []Event // the newest first

	named map[string]*Work
}

// Head says about a work what fits on a card. A work has one artist, and both have one
// name, which is ID.
type Head struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Who      string `json:"who"`     // the artist, in words
	Persona  string `json:"persona"` // the id of one of the personas, or empty
	Model    string `json:"model"`
	Thinking string `json:"thinking"`
	Chapter  string `json:"chapter"`
	Why      string `json:"why"`
	Seconds  int    `json:"seconds"`
	Steps    int    `json:"steps"`
	Started  int64  `json:"started"`
	Ended    int64  `json:"ended"`
	State    string `json:"state"`
	Sign     int64  `json:"sign"` // when the last round or picture came
}

type Work struct {
	Head
	Rounds    []*Round   `json:"rounds"` // in the order of time
	Papers    []*Paper   `json:"papers"`
	Decisions []Decision `json:"decisions"`

	byKey map[string]*Round
}

// A Round has the artist's words, and those of the art director for the owner.
type Round struct {
	Key      string     `json:"key"`
	N        *int       `json:"n"` // none: pictures that belong to no round
	At       int64      `json:"at"`
	Note     string     `json:"note"`     // what the artist has changed
	Next     string     `json:"next"`     // what they see, and will do
	Said     string     `json:"said"`     // what the art director says that one sees
	Verdict  string     `json:"verdict"`  // how good it is
	Follows  string     `json:"follows"`  // and what follows from it
	About    string     `json:"about"`    // another work, for pictures of the art director
	Pictures []*Picture `json:"pictures"` // a sheet is one of them
	Sounds   []Sound    `json:"sounds"`
}

type Picture struct {
	File  string `json:"file"` // in the gallery: evening/1798495241103-r12-2175.jpg
	Name  string `json:"name"` // as the artist has called it: r12-2175.jpg
	View  string `json:"view"` // what it shows, also in other rounds; empty for a sheet
	Sheet bool   `json:"sheet"`
	W     int    `json:"w"`
	H     int    `json:"h"`
	At    int64  `json:"at"`
	Text  string `json:"text,omitempty"` // only of one that came with a paper
}

type Sound struct {
	File  string `json:"file"`
	Label string `json:"label"`
}

type Paper struct {
	ID       string    `json:"id"` // brief-1
	Kind     string    `json:"kind"`
	Title    string    `json:"title"`
	Body     string    `json:"-"`
	Pictures []Picture `json:"pictures"`
	At       int64     `json:"at"`
}

type Decision struct {
	At   int64  `json:"at"`
	What string `json:"what"` // taken or aside
	Text string `json:"text"`
}

type Project struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Why   string `json:"why"`
	State string `json:"state"`
}

type Task struct {
	ID      int64  `json:"id"`
	Project string `json:"project"`
	Title   string `json:"title"`
	Text    string `json:"text"`
	Why     string `json:"why"`
	State   string `json:"state"`
	Persona string `json:"persona"`
	Work    string `json:"work"`
	Changed int64  `json:"changed"`
}

type Persona struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Profession string `json:"profession"`
	Text       string `json:"text"`
	Looks      string `json:"looks"`
	Hates      string `json:"hates"`
	Model      string `json:"model"`
	State      string `json:"state"`
}

type Chapter struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Sentence string `json:"sentence"`
	State    string `json:"state"`
}

type Event struct {
	At   int64  `json:"at"`
	Task int64  `json:"task"`
	What string `json:"what"`
	Text string `json:"text"`
	By   string `json:"by"`
}

const (
	director = "director" // the row of the art director, who takes pictures as well
	gallery  = "gallery/"
)

// each calls f for every row.
func each(ctx context.Context, tx *sql.Tx, q string, f func(scan func(...any) error) error) error {
	rows, err := tx.QueryContext(ctx, q)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := f(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (a *All) load(ctx context.Context, tx *sql.Tx) error {
	tables := map[string]bool{}
	if err := each(ctx, tx, "SELECT name FROM sqlite_master WHERE type = 'table'", func(scan func(...any) error) error {
		var name string
		err := scan(&name)
		tables[name] = true
		return err
	}); err != nil || !tables["person"] {
		return err // without tables, the desk is just making them
	}
	a.There, a.named = true, map[string]*Work{}
	for _, f := range []func(context.Context, *sql.Tx) error{a.works, a.rounds, a.pictures, a.papers, a.decisions, a.plan} {
		if err := f(ctx, tx); err != nil {
			return err
		}
	}
	if tables["sound"] { // newer than the rest
		if err := a.sounds(ctx, tx); err != nil {
			return err
		}
	}
	for _, w := range a.Works {
		w.finish()
		a.Changed = max(a.Changed, w.Sign, w.Ended)
	}
	for _, e := range a.Events {
		a.Changed = max(a.Changed, e.At)
	}
	return nil
}

func (a *All) works(ctx context.Context, tx *sql.Tx) error {
	return each(ctx, tx, `SELECT id, COALESCE(title, id), COALESCE(who, ''), COALESCE(persona_id, ''), COALESCE(model, ''),
COALESCE(thinking, ''), COALESCE(chapter, ''), COALESCE(why, ''), COALESCE(works, 0), COALESCE(seconds, 0), COALESCE(steps, 0),
COALESCE(started, 0), COALESCE(ended, 0) FROM person ORDER BY started, id`, func(scan func(...any) error) error {
		w := &Work{Rounds: []*Round{}, Papers: []*Paper{}, Decisions: []Decision{}, byKey: map[string]*Round{}}
		busy := false
		err := scan(&w.ID, &w.Title, &w.Who, &w.Persona, &w.Model, &w.Thinking, &w.Chapter, &w.Why, &busy,
			&w.Seconds, &w.Steps, &w.Started, &w.Ended)
		switch {
		case w.ID == director:
			w.State = Director
		case busy:
			w.State = Works
		}
		a.Works, a.named[w.ID] = append(a.Works, w), w
		return err
	})
}

func (a *All) rounds(ctx context.Context, tx *sql.Tx) error {
	return each(ctx, tx, `SELECT person, key, n, COALESCE(at, 0), COALESCE(note, ''), COALESCE(next, ''), COALESCE(said_note, ''),
COALESCE(said_next, ''), COALESCE(about, ''), COALESCE(verdict, '') FROM round ORDER BY at, n`, func(scan func(...any) error) error {
		r, of := &Round{Pictures: []*Picture{}, Sounds: []Sound{}}, ""
		if err := scan(&of, &r.Key, &r.N, &r.At, &r.Note, &r.Next, &r.Said, &r.Follows, &r.About, &r.Verdict); err != nil {
			return err
		}
		if w := a.named[of]; w != nil {
			w.Rounds, w.byKey[r.Key] = append(w.Rounds, r), r
		}
		return nil
	})
}

func (a *All) pictures(ctx context.Context, tx *sql.Tx) error {
	return each(ctx, tx, `SELECT person, key, name, COALESCE(sheet, 0), file, COALESCE(w, 0), COALESCE(h, 0), COALESCE(at, 0)
FROM picture ORDER BY at, id`, func(scan func(...any) error) error {
		p, of, key := &Picture{}, "", ""
		if err := scan(&of, &key, &p.Name, &p.Sheet, &p.File, &p.W, &p.H, &p.At); err != nil {
			return err
		}
		p.File = strings.TrimPrefix(p.File, gallery)
		if !p.Sheet {
			p.View = view(p.Name)
		}
		if w := a.named[of]; w != nil && w.byKey[key] != nil {
			r := w.byKey[key]
			r.Pictures = append(r.Pictures, p)
		}
		return nil
	})
}

func (a *All) sounds(ctx context.Context, tx *sql.Tx) error {
	return each(ctx, tx, "SELECT person, key, file, COALESCE(label, '') FROM sound ORDER BY id", func(scan func(...any) error) error {
		s, of, key := Sound{}, "", ""
		if err := scan(&of, &key, &s.File, &s.Label); err != nil {
			return err
		}
		s.File = strings.TrimPrefix(s.File, gallery)
		if w := a.named[of]; w != nil && w.byKey[key] != nil {
			w.byKey[key].Sounds = append(w.byKey[key].Sounds, s)
		}
		return nil
	})
}

func (a *All) papers(ctx context.Context, tx *sql.Tx) error {
	return each(ctx, tx, `SELECT person, kind, n, COALESCE(title, ''), COALESCE(body, ''), COALESCE(pictures, '[]'), COALESCE(at, 0)
FROM paper ORDER BY at, kind, n`, func(scan func(...any) error) error {
		p, of, n, pictures := &Paper{Pictures: []Picture{}}, "", "", ""
		if err := scan(&of, &p.Kind, &n, &p.Title, &p.Body, &pictures, &p.At); err != nil {
			return err
		}
		p.ID = p.Kind + "-" + n
		if err := json.Unmarshal([]byte(pictures), &p.Pictures); err != nil {
			return errors.Wrapf(err, "the pictures of %s, %s", of, p.ID)
		}
		for i := range p.Pictures {
			q := &p.Pictures[i]
			q.File = strings.TrimPrefix(q.File, gallery)
			q.Name = given(q.File, p.ID)
		}
		if w := a.named[of]; w != nil {
			w.Papers = append(w.Papers, p)
		}
		return nil
	})
}

func (a *All) decisions(ctx context.Context, tx *sql.Tx) error {
	return each(ctx, tx, "SELECT person, at, what, COALESCE(text, '') FROM decision ORDER BY at, id", func(scan func(...any) error) error {
		d, of := Decision{}, ""
		if err := scan(&of, &d.At, &d.What, &d.Text); err != nil {
			return err
		}
		if w := a.named[of]; w != nil {
			w.Decisions = append(w.Decisions, d)
		}
		return nil
	})
}

func (a *All) plan(ctx context.Context, tx *sql.Tx) error {
	if err := each(ctx, tx, "SELECT id, title, COALESCE(why, ''), COALESCE(state, '') FROM project ORDER BY position, id", func(scan func(...any) error) error {
		var p Project
		err := scan(&p.ID, &p.Title, &p.Why, &p.State)
		a.Projects = append(a.Projects, p)
		return err
	}); err != nil {
		return err
	}
	if err := each(ctx, tx, `SELECT id, COALESCE(project, ''), title, COALESCE(text, ''), COALESCE(why, ''), COALESCE(state, ''),
COALESCE(persona, ''), COALESCE(person, ''), COALESCE(changed, 0) FROM task ORDER BY position, id`, func(scan func(...any) error) error {
		var t Task
		err := scan(&t.ID, &t.Project, &t.Title, &t.Text, &t.Why, &t.State, &t.Persona, &t.Work, &t.Changed)
		a.Tasks = append(a.Tasks, t)
		return err
	}); err != nil {
		return err
	}
	if err := each(ctx, tx, `SELECT id, name, COALESCE(profession, ''), COALESCE(text, ''), COALESCE(looks, ''), COALESCE(hates, ''),
COALESCE(model, ''), COALESCE(state, '') FROM persona ORDER BY name`, func(scan func(...any) error) error {
		var p Persona
		err := scan(&p.ID, &p.Name, &p.Profession, &p.Text, &p.Looks, &p.Hates, &p.Model, &p.State)
		a.Personas = append(a.Personas, p)
		return err
	}); err != nil {
		return err
	}
	if err := each(ctx, tx, "SELECT id, COALESCE(name, id), COALESCE(sentence, ''), COALESCE(state, '') FROM chapter ORDER BY n", func(scan func(...any) error) error {
		var c Chapter
		err := scan(&c.ID, &c.Name, &c.Sentence, &c.State)
		a.Chapters = append(a.Chapters, c)
		return err
	}); err != nil {
		return err
	}
	return each(ctx, tx, `SELECT COALESCE(at, 0), COALESCE(task, 0), COALESCE(what, ''), COALESCE(text, ''), COALESCE(made_by, '')
FROM event ORDER BY id DESC LIMIT 60`, func(scan func(...any) error) error {
		var e Event
		err := scan(&e.At, &e.Task, &e.What, &e.Text, &e.By)
		a.Events = append(a.Events, e)
		return err
	})
}

// finish computes what no table has.
func (w *Work) finish() {
	w.Sign = w.Started
	for _, r := range w.Rounds {
		w.Sign = max(w.Sign, r.At)
		for _, p := range r.Pictures {
			w.Sign = max(w.Sign, p.At)
		}
	}
	slices.SortStableFunc(w.Papers, func(a, b *Paper) int { return cmp.Compare(order(a.Kind), order(b.Kind)) })
	if w.State == "" {
		w.State = Waits
		if n := len(w.Decisions); n > 0 && w.Decisions[n-1].At >= w.Ended {
			w.State = w.Decisions[n-1].What
		}
	}
}

// the brief first, and the rules, which are the same for most, last
func order(kind string) int {
	if i := slices.Index([]string{"brief", "notes", "report", "answer"}, kind); i >= 0 {
		return i
	}
	return 9
}
