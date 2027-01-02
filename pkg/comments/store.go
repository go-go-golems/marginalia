// Package comments keeps the comments, the notes that people write to themselves,
// and the people, in one SQLite file. The server and the command line both use it,
// so either works without the other running.
package comments

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"github.com/go-go-golems/marginalia/pkg/picture"
	"github.com/pkg/errors"
	_ "modernc.org/sqlite" // the driver
)

const (
	Reader  = "reader" // the author of what a person has written
	LLM     = "claude" // the author of an answer, as the file has it since its beginning
	Comment = "comment"
	Note    = "note" // to oneself. One without text is a bookmark
	Colours = 8
	version = 5
	around  = 3 // lines kept before and after the commented ones
)

const schema = `
CREATE TABLE threads (
  id TEXT PRIMARY KEY, kind TEXT NOT NULL,  -- 'comment', or 'note' to oneself
  path TEXT, line INTEGER, end INTEGER,     -- a file and its lines
  url TEXT, title TEXT,                     -- another page
  sel TEXT,                                 -- the words that were selected
  quote TEXT, before TEXT, after TEXT,      -- the lines as they were, in JSON
  "commit" TEXT, resolved INTEGER NOT NULL DEFAULT 0, ts REAL NOT NULL,
  area TEXT,                                -- a frame in a picture: [x, y, w, h], from 0 to 1
  seen TEXT,                                -- the picture's hash as it was
  nth TEXT);                                -- of several places with the words: [2, 3] is the 2nd of 3
CREATE TABLE messages (
  id INTEGER PRIMARY KEY, thread TEXT NOT NULL REFERENCES threads(id),
  author TEXT NOT NULL,                     -- 'reader', or 'claude': the LLM
  text TEXT NOT NULL, ts REAL NOT NULL,
  withdrawn INTEGER NOT NULL DEFAULT 0,     -- taken back before an answer
  person TEXT,                              -- NULL: the LLM, or from before
  ask INTEGER NOT NULL DEFAULT 1);          -- 0: for the other people only
CREATE INDEX by_thread ON messages(thread);
CREATE TABLE people (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, colour INTEGER NOT NULL,
  ts REAL NOT NULL);
` + sent

// What was saved already, by the name that the page gave it: see Write.Once.
const sent = `CREATE TABLE sent (once TEXT PRIMARY KEY, thread TEXT NOT NULL);
`

// What a file of an older format lacks. It goes through all steps from its own on.
var steps = map[int]string{
	3: "ALTER TABLE threads ADD COLUMN area TEXT; ALTER TABLE threads ADD COLUMN seen TEXT",
	4: "ALTER TABLE threads ADD COLUMN nth TEXT; " + sent,
}

var setVersion = "PRAGMA user_version = " + strconv.Itoa(version)

type Store struct {
	Folder string
	db     *sql.DB
}

// Area is a frame in a picture.
type Area = picture.Area

// Nth says which place with the words is meant, if there are several: {2, 3} is the 2nd of 3.
// They are counted in the text that a person sees of the lines.
type Nth [2]int

func (n Nth) Valid() bool { return n[0] >= 1 && n[0] <= n[1] }

type Message struct {
	ID     int64   `json:"id"`
	Author string  `json:"author"`
	Text   string  `json:"text"`
	TS     float64 `json:"ts"`
	Person *string `json:"person"`
	Ask    bool    `json:"ask"`
	Name   *string `json:"name"`
	Colour *int    `json:"colour"`
}

type Thread struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	Path     *string   `json:"path"`
	Line     *int      `json:"line"`
	End      *int      `json:"end"`
	URL      *string   `json:"url"`
	Title    *string   `json:"title"`
	Area     *Area     `json:"area"`
	Seen     *string   `json:"-"`
	Sel      *string   `json:"sel"`
	Nth      *Nth      `json:"nth"`
	Quote    []string  `json:"quote"`
	Before   []string  `json:"before"`
	After    []string  `json:"after"`
	Commit   *string   `json:"commit"`
	Resolved bool      `json:"resolved"`
	TS       float64   `json:"ts"`
	Messages []Message `json:"messages"`
	Waiting  bool      `json:"waiting"`
}

// States are the words that State gives.
var States = []string{"waiting", "answered", "among people", "resolved"}

// State says where a comment stands. Waiting is for the LLM. Among people, the LLM is not
// asked.
func (t *Thread) State() string {
	switch {
	case t.Resolved:
		return "resolved"
	case t.Waiting:
		return "waiting"
	case t.Messages[len(t.Messages)-1].Author == Reader:
		return "among people"
	}
	return "answered"
}

type Person struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Colour int    `json:"colour"`
}

// Open opens the file in a folder, and makes both if they are missing.
func Open(ctx context.Context, folder string) (*Store, error) {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, err
	}
	s := &Store{Folder: folder}
	// The journal is SQLite's default, so that every change alters the file itself:
	// the server notices news by its time and size. A transaction takes the lock
	// at its beginning, because another program may write at the same moment.
	q := url.Values{"_pragma": {"busy_timeout(10000)", "foreign_keys(1)"}, "_txlock": {"immediate"}}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: s.File()}).EscapedPath()+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	s.db = db
	if err := s.prepare(ctx); err != nil {
		_ = db.Close()
		return nil, errors.Wrap(err, s.File())
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }
func (s *Store) File() string { return filepath.Join(s.Folder, "comments.db") }

func (s *Store) prepare(ctx context.Context) error {
	return s.do(ctx, func(tx *sql.Tx) error {
		var v int
		if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
			return err
		}
		if v == version {
			return nil
		}
		if v == 0 {
			if _, err := tx.ExecContext(ctx, schema); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, setVersion); err != nil {
				return err
			}
			return s.ignore()
		}
		// the file is the only copy of what people wrote, so it goes on
		at := v
		for ; steps[at] != ""; at++ {
			if _, err := tx.ExecContext(ctx, steps[at]); err != nil {
				return err
			}
		}
		if at != version {
			return errors.Errorf("has the format %d, and this program knows only %d", v, version)
		}
		_, err := tx.ExecContext(ctx, setVersion)
		return err
	})
}

// The notes are private, so git should not see the folder.
func (s *Store) ignore() error {
	f := filepath.Join(s.Folder, ".gitignore")
	if _, err := os.Stat(f); err == nil {
		return nil
	}
	return os.WriteFile(f, []byte("*\n"), 0o600)
}

func (s *Store) do(ctx context.Context, f func(tx *sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := f(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func now() float64 { return float64(time.Now().UnixMicro()) / 1e6 }

// ---- people

// Public is what others may know about the cookie of a browser.
func Public(secret string) string {
	h := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(h[:])[:12]
}

// Person gives name and colour. Who has not chosen a name has an empty one.
func (s *Store) Person(ctx context.Context, id string) (Person, error) {
	p := Person{ID: id}
	err := s.db.QueryRowContext(ctx, "SELECT name, colour FROM people WHERE id = ?", id).
		Scan(&p.Name, &p.Colour)
	if errors.Is(err, sql.ErrNoRows) {
		n, _ := strconv.ParseUint(id, 16, 64)
		p.Colour = int(n % Colours) // #nosec G115 -- less than 8
		return p, nil
	}
	return p, err
}

func (s *Store) SetPerson(ctx context.Context, p Person) error {
	_, err := s.db.ExecContext(ctx, "INSERT OR REPLACE INTO people VALUES (?, ?, ?, ?)",
		p.ID, p.Name, p.Colour, now())
	return err
}

// ---- reading

func list(s sql.NullString) []string {
	var out []string
	if s.Valid {
		_ = json.Unmarshal([]byte(s.String), &out)
	}
	return out
}

// Threads gives every thread, oldest first, with its messages. kind: only
// comments, only notes, or empty for both. A comment waits if somebody has asked the
// LLM since its last answer.
func (s *Store) Threads(ctx context.Context, kind string) ([]Thread, error) {
	// one statement reads one state of the file, and needs no lock for writing
	rows, err := s.db.QueryContext(ctx, `
SELECT t.id, t.kind, t.path, t.line, t.end, t.url, t.title, t.sel, t.quote, t.before,
  t.after, t."commit", t.resolved, t.ts, t.area, t.seen, t.nth,
  m.id, m.author, m.text, m.ts, m.person, m.ask, p.name, p.colour
FROM threads t JOIN messages m ON m.thread = t.id LEFT JOIN people p ON p.id = m.person
WHERE NOT m.withdrawn AND (?1 = '' OR t.kind = ?1) ORDER BY t.ts, t.id, m.id`, kind)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []Thread{}
	for rows.Next() {
		var t Thread
		var m Message
		var quote, before, after, area, nth sql.NullString
		if err := rows.Scan(&t.ID, &t.Kind, &t.Path, &t.Line, &t.End, &t.URL, &t.Title,
			&t.Sel, &quote, &before, &after, &t.Commit, &t.Resolved, &t.TS, &area, &t.Seen, &nth,
			&m.ID, &m.Author, &m.Text, &m.TS, &m.Person, &m.Ask, &m.Name, &m.Colour); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].ID != t.ID {
			t.Quote, t.Before, t.After = list(quote), list(before), list(after)
			if area.Valid {
				if err := json.Unmarshal([]byte(area.String), &t.Area); err != nil {
					return nil, errors.Wrapf(err, "the area of %s", t.ID)
				}
			}
			if nth.Valid {
				if err := json.Unmarshal([]byte(nth.String), &t.Nth); err != nil {
					return nil, errors.Wrapf(err, "the place of the words of %s", t.ID)
				}
			}
			out = append(out, t)
		}
		last := &out[len(out)-1]
		last.Messages = append(last.Messages, m)
	}
	for i := range out {
		out[i].Waiting = waits(&out[i])
	}
	return out, rows.Err()
}

func waits(t *Thread) bool {
	if t.Kind != Comment || t.Resolved {
		return false
	}
	for i := len(t.Messages) - 1; i >= 0 && t.Messages[i].Author == Reader; i-- {
		if t.Messages[i].Ask {
			return true
		}
	}
	return false
}

// Thread gives one of them, or nil.
func (s *Store) Thread(ctx context.Context, id string) (*Thread, error) {
	all, err := s.Threads(ctx, "")
	for i := range all {
		if all[i].ID == id {
			return &all[i], nil
		}
	}
	return nil, err
}

// ---- writing

var mention = regexp.MustCompile(`(?i)(?:^|\W)@llm\b`)

// asks: whether a message is for the LLM, by the checkbox or by @llm in it.
func asks(text string, ask bool) bool { return ask || mention.MatchString(text) }

// A Draft is what somebody has written, before it is saved.
type Draft struct {
	Text   string
	Author string
	Person string // empty for the LLM
	Ask    bool
}

// say adds a message. One from a person opens the thread again.
func say(ctx context.Context, tx *sql.Tx, thread string, d Draft) error {
	var person any
	if d.Person != "" {
		person = d.Person
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO messages (thread, author, text, ts, person, ask)
VALUES (?, ?, ?, ?, ?, ?)`, thread, d.Author, d.Text, now(), person, asks(d.Text, d.Ask))
	if err != nil || d.Author != Reader {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE threads SET resolved = 0 WHERE id = ?", thread)
	return err
}

// A Place is what a thread is about. Lines are those of the whole file.
type Place struct {
	Path, URL, Title, Sel, Commit string
	Line, End                     int // from 1; 0 for the file as a whole
	Lines                         []string
	Nth                           *Nth   // which place with the words Sel; nil if nobody has counted
	Area                          *Area  // of a picture; nil for all of it
	Seen                          string // the hash of the picture
}

// A Write is one thing to save: a new thread, a message on one, or another text for a message.
type Write struct {
	Thread  string // empty: a new one
	Kind    string // of a new one: Comment or Note
	At      Place  // what a new one is about
	Message int64  // another text for this message; 0: one message more
	Draft   Draft
	// A name that nothing else has, or empty. What is sent a second time under it is not
	// saved again: from another window, or because the answer to the first one was lost.
	Once string
}

// Refused says which of several things cannot be saved: a message that is not its author's to
// change, or that has been answered.
type Refused struct{ Items []int }

func (r Refused) Error() string { return fmt.Sprintf("cannot be changed: %v", r.Items) }

// SaveAll saves all of them or nothing, so who waits for comments gets all of them at once. It
// gives the thread of each.
func (s *Store) SaveAll(ctx context.Context, ws []Write) ([]string, error) {
	ids, refused := make([]string, len(ws)), []int(nil)
	err := s.do(ctx, func(tx *sql.Tx) error {
		for i, w := range ws {
			was, err := before(ctx, tx, w.Once)
			if err != nil {
				return err
			}
			if was != "" {
				ids[i] = was
				continue
			}
			ids[i] = w.Thread
			done := true
			switch {
			case w.Thread == "":
				ids[i], err = begin(ctx, tx, w.Kind, w.At, w.Draft)
			case w.Message != 0:
				done, err = one(ctx, tx, "UPDATE messages SET text = ?4, ts = ?5, ask = ?6"+own+" AND NOT withdrawn",
					w.Message, w.Thread, w.Draft.Person, w.Draft.Text, now(), asks(w.Draft.Text, w.Draft.Ask))
			default:
				err = say(ctx, tx, w.Thread, w.Draft)
			}
			if err != nil {
				return err
			}
			if !done {
				refused = append(refused, i)
			}
			if w.Once != "" {
				if _, err := tx.ExecContext(ctx, "INSERT INTO sent VALUES (?, ?)", w.Once, ids[i]); err != nil {
					return err
				}
			}
		}
		if refused != nil {
			return Refused{refused}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// Sent says whether something was saved under this name.
func (s *Store) Sent(ctx context.Context, once string) (bool, error) {
	was, err := before(ctx, s.db, once)
	return was != "", err
}

// before gives the thread of what was saved under this name, or nothing.
func before(ctx context.Context, db interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, once string) (string, error) {
	var thread string
	if once == "" {
		return "", nil
	}
	err := db.QueryRowContext(ctx, "SELECT thread FROM sent WHERE once = ?", once).Scan(&thread)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return thread, err
}

func (s *Store) NewThread(ctx context.Context, kind string, at Place, d Draft) (string, error) {
	ids, err := s.SaveAll(ctx, []Write{{Kind: kind, At: at, Draft: d}})
	if err != nil {
		return "", err
	}
	return ids[0], nil
}

func begin(ctx context.Context, tx *sql.Tx, kind string, at Place, d Draft) (string, error) {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b)
	null := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	var line, end, quote, before, after any
	if at.Line > 0 {
		if at.End < at.Line || at.End > len(at.Lines) {
			return "", errors.Errorf("there are no lines %d to %d", at.Line, at.End)
		}
		text := func(ls []string) any {
			j, _ := json.Marshal(append([]string{}, ls...))
			return string(j)
		}
		line, end = at.Line, at.End
		quote = text(at.Lines[at.Line-1 : at.End])
		before = text(at.Lines[max(0, at.Line-1-around) : at.Line-1])
		after = text(at.Lines[at.End:min(len(at.Lines), at.End+around)])
	}
	var area, nth any
	if at.Area != nil {
		j, err := json.Marshal(at.Area)
		if err != nil {
			return "", err
		}
		area = string(j)
	}
	if at.Nth != nil {
		j, err := json.Marshal(at.Nth)
		if err != nil {
			return "", err
		}
		nth = string(j)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO threads
(id, kind, path, line, end, url, title, sel, quote, before, after, "commit", ts, area, seen, nth)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, kind, null(at.Path), line, end, null(at.URL),
		null(at.Title), null(at.Sel), quote, before, after, null(at.Commit), now(), area, null(at.Seen), nth); err != nil {
		return "", err
	}
	return id, say(ctx, tx, id, d)
}

func (s *Store) Say(ctx context.Context, thread string, d Draft) error {
	_, err := s.SaveAll(ctx, []Write{{Thread: thread, Draft: d}})
	return err
}

// Only its author can change a message, and only until the LLM has answered. One
// without a person is from before, when there was only one reader.
const own = ` WHERE id = ?1 AND thread = ?2 AND author = 'reader'
 AND (person IS NULL OR person = ?3)
 AND id > (SELECT COALESCE(MAX(id), 0) FROM messages WHERE thread = ?2 AND author <> 'reader')`

// one changes one row. True if there was such a row.
func one(ctx context.Context, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, q string, args ...any) (bool, error) {
	r, err := db.ExecContext(ctx, q, args...)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n == 1, err
}

// Withdraw takes a message back, or brings it back. The text stays in the file, and
// nobody is shown it. True if it was done.
func (s *Store) Withdraw(ctx context.Context, thread string, message int64, person string, value bool) (bool, error) {
	return one(ctx, s.db, "UPDATE messages SET withdrawn = ?4"+own, message, thread, person, value)
}

// Edit changes a message. True if it was done.
func (s *Store) Edit(ctx context.Context, thread string, message int64, d Draft) (bool, error) {
	_, err := s.SaveAll(ctx, []Write{{Thread: thread, Message: message, Draft: d}})
	if errors.As(err, &Refused{}) {
		return false, nil
	}
	return err == nil, err
}

func (s *Store) Resolve(ctx context.Context, thread string, value bool) error {
	_, err := s.db.ExecContext(ctx, "UPDATE threads SET resolved = ? WHERE id = ?", value, thread)
	return err
}

func (s *Store) EditNote(ctx context.Context, thread, text string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE messages SET text = ? WHERE thread =
(SELECT id FROM threads WHERE id = ? AND kind = 'note')`, text, thread)
	return err
}

func (s *Store) DeleteNote(ctx context.Context, thread string) error {
	gone := int64(0) // a comment is not deleted, and keeps its cutout
	err := s.do(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE thread =
(SELECT id FROM threads WHERE id = ? AND kind = 'note')`, thread); err != nil {
			return err
		}
		done, err := tx.ExecContext(ctx, "DELETE FROM threads WHERE id = ? AND kind = 'note'", thread)
		if err == nil {
			gone, err = done.RowsAffected()
		}
		return err
	})
	if err != nil || gone == 0 {
		return err
	}
	if err := os.Remove(s.Cutout(thread)); !os.IsNotExist(err) {
		return err
	}
	return nil
}

// ---- what a picture was like

// Cutout is the file with what a comment was about. It is a file, because an agent can
// only look at files. There is none for a kind of picture that cannot be cut.
func (s *Store) Cutout(thread string) string { return filepath.Join(s.Folder, "areas", thread+".jpg") }

// OpenCutout opens it. The name of a thread cannot lead out of the folder.
func (s *Store) OpenCutout(thread string) (*os.File, error) {
	return os.OpenInRoot(filepath.Join(s.Folder, "areas"), thread+".jpg")
}

func (s *Store) HasCutout(thread string) bool {
	_, err := os.Stat(s.Cutout(thread))
	return err == nil
}

func (s *Store) SaveCutout(thread string, b []byte) error {
	f := s.Cutout(thread)
	if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
		return err
	}
	return os.WriteFile(f, b, 0o600)
}
