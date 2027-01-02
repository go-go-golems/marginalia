package comments

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

type fixture struct {
	*Store
	t   *testing.T
	ctx context.Context
}

func open(t *testing.T, folder string) fixture {
	t.Helper()
	s, err := Open(context.Background(), folder)
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Close() })
	return fixture{s, t, context.Background()}
}

func (f fixture) one(id string) *Thread {
	f.t.Helper()
	t, err := f.Thread(f.ctx, id)
	require.NoError(f.t, err)
	return t
}

func (f fixture) ask(text, person string, ask bool) string {
	f.t.Helper()
	id, err := f.NewThread(f.ctx, Comment, Place{}, Draft{text, Reader, person, ask})
	require.NoError(f.t, err)
	return id
}

func (f fixture) say(id, text, author, person string, ask bool) {
	f.t.Helper()
	require.NoError(f.t, f.Say(f.ctx, id, Draft{text, author, person, ask}))
}

func (f fixture) did(ok bool, err error) bool {
	f.t.Helper()
	require.NoError(f.t, err)
	return ok
}

func TestWaiting(t *testing.T) {
	f := open(t, t.TempDir())
	id := f.ask("why?", "", true)
	require.True(t, f.one(id).Waiting)
	f.say(id, "so", LLM, "", true)
	require.False(t, f.one(id).Waiting)
	require.NoError(t, f.Resolve(f.ctx, id, true))
	f.say(id, "and this?", Reader, "", true)
	require.True(t, f.one(id).Waiting, "a new question opens it again")
	require.False(t, f.one(id).Resolved)
	require.NoError(t, f.Resolve(f.ctx, id, true))
	require.False(t, f.one(id).Waiting)
}

func TestAmongPeople(t *testing.T) {
	f := open(t, t.TempDir())
	ann, bob := Public(strings.Repeat("a", 32)), Public(strings.Repeat("b", 32))
	id := f.ask("what do you think?", ann, false)
	require.False(t, f.one(id).Waiting)
	f.say(id, "me@llm.example is no question", Reader, bob, false)
	require.False(t, f.one(id).Waiting)
	f.say(id, "and you, @LLM?", Reader, bob, false)
	require.True(t, f.one(id).Waiting)
	f.say(id, "among ourselves again", Reader, ann, false)
	require.True(t, f.one(id).Waiting, "the question before it has no answer yet")
	f.say(id, "I think so.", LLM, "", true)
	require.False(t, f.one(id).Waiting)
	f.say(id, "thanks", Reader, ann, false)
	require.False(t, f.one(id).Waiting)
	m := f.one(id).Messages
	require.True(t, f.did(f.Edit(f.ctx, id, m[len(m)-1].ID, Draft{"thanks. Why?", Reader, ann, true})))
	require.True(t, f.one(id).Waiting)
}

func TestOnlyTheAuthor(t *testing.T) {
	f := open(t, t.TempDir())
	ann, bob := Public(strings.Repeat("a", 32)), Public(strings.Repeat("b", 32))
	require.Equal(t, "3ba3f5f43b92", ann, "as the reader in Python calculates it")
	id := f.ask("mine", ann, true)
	m := f.one(id).Messages[0]
	require.Nil(t, m.Name)
	p, err := f.Person(f.ctx, ann)
	require.NoError(t, err)
	require.Empty(t, p.Name)
	require.NoError(t, f.SetPerson(f.ctx, Person{ann, "Ann", 3}))
	require.Equal(t, "Ann", *f.one(id).Messages[0].Name)
	require.False(t, f.did(f.Edit(f.ctx, id, m.ID, Draft{Text: "x", Person: bob})))
	require.False(t, f.did(f.Edit(f.ctx, id, m.ID, Draft{Text: "x"})))
	require.False(t, f.did(f.Withdraw(f.ctx, id, m.ID, bob, true)))
	require.True(t, f.did(f.Edit(f.ctx, id, m.ID, Draft{Text: "changed", Person: ann})))
	require.True(t, f.did(f.Withdraw(f.ctx, id, m.ID, ann, true)))
	require.Nil(t, f.one(id), "nothing in it is left")
	require.False(t, f.did(f.Edit(f.ctx, id, m.ID, Draft{Text: "x", Person: ann})))
	require.True(t, f.did(f.Withdraw(f.ctx, id, m.ID, ann, false)))
	require.Equal(t, "changed", f.one(id).Messages[0].Text)
	f.say(id, "an answer", LLM, "", true)
	require.False(t, f.did(f.Edit(f.ctx, id, m.ID, Draft{Text: "x", Person: ann})))
	require.False(t, f.did(f.Withdraw(f.ctx, id, m.ID, ann, true)))
	// one without a person is from before: anybody can change it
	old := f.ask("old", "", true)
	require.True(t, f.did(f.Edit(f.ctx, old, f.one(old).Messages[0].ID, Draft{Text: "y", Person: bob})))
}

func TestNotes(t *testing.T) {
	f := open(t, t.TempDir())
	id, err := f.NewThread(f.ctx, Note, Place{Path: "a.c"}, Draft{"", Reader, "", true})
	require.NoError(t, err)
	c := f.ask("a comment", "", true)
	require.False(t, f.one(id).Waiting)
	require.NoError(t, f.EditNote(f.ctx, id, "new"))
	require.NoError(t, f.EditNote(f.ctx, c, "new"))
	require.Equal(t, "new", f.one(id).Messages[0].Text)
	require.Equal(t, "a comment", f.one(c).Messages[0].Text)
	require.NoError(t, f.DeleteNote(f.ctx, c))
	require.NoError(t, f.DeleteNote(f.ctx, id))
	require.Nil(t, f.one(id))
	require.NotNil(t, f.one(c))
}

func TestTwoProgramsAtOnce(t *testing.T) {
	d := t.TempDir()
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			s, err := Open(context.Background(), d)
			if err != nil {
				t.Error(err)
				return
			}
			defer func() { _ = s.Close() }()
			for range 5 {
				if _, err := s.NewThread(context.Background(), Comment, Place{},
					Draft{"x", Reader, "", true}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	all, err := open(t, d).Threads(context.Background(), "")
	require.NoError(t, err)
	require.Len(t, all, 30)
	b, err := os.ReadFile(filepath.Join(d, ".gitignore"))
	require.NoError(t, err)
	require.Equal(t, "*\n", string(b))
	_, err = os.Stat(filepath.Join(d, "comments.db-wal"))
	require.True(t, os.IsNotExist(err), "the pages would not notice a change")
}

func TestUnknownFormat(t *testing.T) {
	f := open(t, t.TempDir())
	_, err := f.db.Exec("PRAGMA user_version = 9")
	require.NoError(t, err)
	_, err = Open(f.ctx, f.Folder)
	require.ErrorContains(t, err, "format 9")
}

func TestLocate(t *testing.T) {
	was := []string{"int a;", "int start(void) {", "    return 7;", "}", "int b;"}
	f := open(t, t.TempDir())
	id, err := f.NewThread(f.ctx, Comment, Place{Path: "x.c", Line: 2, End: 3, Lines: was},
		Draft{"?", Reader, "", true})
	require.NoError(t, err)
	th := f.one(id)
	at := func(lines ...string) []any {
		a, b, exact := th.Locate(lines)
		return []any{a, b, exact}
	}
	require.Equal(t, []any{2, 3, true}, at(was...))
	require.Equal(t, []any{4, 5, true}, at(append([]string{"/* new */", ""}, was...)...))
	require.Equal(t, []any{2, 3, false}, at(was[0], was[1], "    return 8;", was[3], was[4]))
	require.Equal(t, []any{1, 1, false}, at())
	// a common line that has lost its surroundings is another one
	brace := &Thread{Line: new(2), Quote: []string{"}"}, Before: []string{"a", "b"}, After: []string{"c"}}
	_, _, exact := brace.Locate([]string{"x", "}", "y"})
	require.False(t, exact)
	_, err = f.NewThread(f.ctx, Comment, Place{Path: "x.c", Line: 5, End: 6, Lines: was}, Draft{})
	require.Error(t, err)
}

func TestChanges(t *testing.T) {
	f := open(t, t.TempDir())
	c, err := f.Changes(f.ctx)
	require.NoError(t, err)
	defer func() { _ = c.Close() }()
	stamp := func() string {
		s, err := c.Stamp(f.ctx)
		require.NoError(t, err)
		return s
	}
	a := stamp()
	require.Equal(t, a, stamp())
	id := f.ask("x", "", true)
	b := stamp()
	require.NotEqual(t, a, b, "changed by another connection of this program")
	other := open(t, f.Folder)
	require.NoError(t, other.Resolve(f.ctx, id, true)) // the file keeps its size
	require.NotEqual(t, b, stamp(), "changed by another program")
}

// older makes a folder with a file of an older format.
func older(t *testing.T, format string) string {
	t.Helper()
	folder := t.TempDir()
	old, err := os.ReadFile("testdata/" + format + ".sql")
	require.NoError(t, err)
	db, err := sql.Open("sqlite", filepath.Join(folder, "comments.db"))
	require.NoError(t, err)
	_, err = db.Exec(string(old))
	require.NoError(t, err)
	require.NoError(t, db.Close())
	return folder
}

// The file is the only copy of what people wrote.
func TestFormat3(t *testing.T) {
	folder := older(t, "format-3")
	for range 2 { // the second time it is in the new format already
		f := open(t, folder)
		all, err := f.Threads(f.ctx, "")
		require.NoError(t, err)
		require.Len(t, all, 2)
		c, note := all[0], all[1]
		require.True(t, c.Resolved)
		require.Equal(t, []string{"    pass"}, c.Quote)
		require.Equal(t, []string{"def start():"}, c.Before)
		require.Equal(t, "Ann", *c.Messages[0].Name)
		require.Equal(t, "Because.", c.Messages[1].Text)
		require.Len(t, c.Messages, 2)
		require.Equal(t, "/tickets", *note.URL)
		require.Nil(t, c.Area)
		require.True(t, f.did(f.Withdraw(f.ctx, "c00001", 3, "aaaaaaaaaaaa", false)), "what was taken back is there, too")
		require.True(t, f.did(f.Withdraw(f.ctx, "c00001", 3, "aaaaaaaaaaaa", true)))
	}
	f := open(t, folder)
	id, err := f.NewThread(f.ctx, Comment, Place{Path: "a.png", Area: &Area{0.1, 0.2, 0.3, 0.4}, Seen: "hash"}, Draft{"here", Reader, "", true})
	require.NoError(t, err)
	require.Equal(t, Area{0.1, 0.2, 0.3, 0.4}, *f.one(id).Area)
	require.Equal(t, "hash", *f.one(id).Seen)
}

func TestFormat4(t *testing.T) {
	folder := older(t, "format-4")
	for range 2 {
		f := open(t, folder)
		c, picture := f.one("c00001"), f.one("c00002")
		require.Equal(t, "pass", *c.Sel)
		require.Nil(t, c.Nth, "nobody has counted then")
		require.True(t, c.Waiting)
		require.Equal(t, Area{0.1, 0.2, 0.3, 0.4}, *picture.Area)
		require.Equal(t, "Too dark", picture.Messages[0].Text)
	}
	f := open(t, folder)
	id, err := f.NewThread(f.ctx, Comment, Place{Path: "a.py", Sel: "the", Nth: &Nth{2, 3}}, Draft{"which?", Reader, "", true})
	require.NoError(t, err)
	require.Equal(t, Nth{2, 3}, *f.one(id).Nth)
	was, err := f.Sent(f.ctx, "a")
	require.NoError(t, err)
	require.False(t, was)
}

func TestNth(t *testing.T) {
	for n, ok := range map[Nth]bool{{1, 1}: true, {2, 3}: true, {3, 3}: true, {0, 0}: false, {0, 1}: false, {4, 3}: false, {-1, 2}: false, {1, 0}: false} {
		require.Equal(t, ok, n.Valid(), n)
	}
}

// Who waits gets all of them, and not the first ones.
func TestSaveAll(t *testing.T) {
	f := open(t, t.TempDir())
	first := f.ask("why?", "ann", false) // nobody waits for the LLM yet
	got, other := make(chan []Thread), open(t, f.Folder)
	go func() { // as Wait, but without a pause between two looks
		for {
			if ts, err := other.Waiting(f.ctx); err != nil || len(ts) > 0 {
				got <- ts
				return
			}
		}
	}()
	ws := []Write{
		{Thread: first, Draft: Draft{"and here?", Reader, "ann", true}},
		{Thread: first, Message: f.one(first).Messages[0].ID, Draft: Draft{"why not?", Reader, "ann", false}},
	}
	for range 40 {
		ws = append(ws, Write{Kind: Comment, At: Place{Path: "a.py"}, Draft: Draft{"x", Reader, "ann", true}})
	}
	ids, err := f.SaveAll(f.ctx, ws)
	require.NoError(t, err)
	require.Len(t, <-got, 41)
	require.Equal(t, first, ids[0])
	require.Equal(t, first, ids[1])
	require.Equal(t, "why not?", f.one(first).Messages[0].Text)
	require.Equal(t, "and here?", f.one(first).Messages[1].Text)
	require.Equal(t, "a.py", *f.one(ids[41]).Path)
}

func TestSaveAllOrNothing(t *testing.T) {
	f := open(t, t.TempDir())
	hers, his := f.ask("hers", "ann", true), f.ask("his", "bob", true)
	f.say(his, "because", LLM, "", true)
	require.NoError(t, f.Resolve(f.ctx, his, true))
	ws := []Write{
		{Kind: Comment, Draft: Draft{"new", Reader, "ann", true}},
		{Thread: his, Message: f.one(his).Messages[0].ID, Draft: Draft{"not yours", Reader, "ann", true}},
		{Thread: his, Draft: Draft{"and now?", Reader, "ann", true}},
		{Thread: hers, Message: f.one(hers).Messages[0].ID, Draft: Draft{"changed", Reader, "ann", true}},
		{Thread: his, Message: f.one(his).Messages[0].ID, Draft: Draft{"answered", Reader, "bob", true}},
	}
	_, err := f.SaveAll(f.ctx, ws)
	require.Equal(t, Refused{[]int{1, 4}}, err, "all that are wrong, and not only the first")
	all, err := f.Threads(f.ctx, "")
	require.NoError(t, err)
	require.Len(t, all, 2)
	require.Equal(t, "hers", f.one(hers).Messages[0].Text)
	require.Len(t, f.one(his).Messages, 2)
	require.True(t, f.one(his).Resolved)

	ids, err := f.SaveAll(f.ctx, []Write{ws[0], ws[2], ws[3]})
	require.NoError(t, err)
	require.Len(t, ids, 3)
	require.Equal(t, "changed", f.one(hers).Messages[0].Text)
	require.False(t, f.one(his).Resolved, "a message of a person opens it again")
}

// Two windows send the same, or one sends it again because it has not heard of the first time.
func TestOnce(t *testing.T) {
	f := open(t, t.TempDir())
	his := f.ask("his", "bob", true)
	named := func(once, text string) Write {
		return Write{Once: once, Kind: Comment, Draft: Draft{text, Reader, "ann", true}}
	}
	ws := []Write{named("a", "first"), {Once: "b", Thread: his, Draft: Draft{"and here?", Reader, "ann", true}}}
	type result struct {
		ids []string
		err error
	}
	got := make(chan result)
	for range 2 {
		other := open(t, f.Folder)
		go func() {
			ids, err := other.SaveAll(f.ctx, ws)
			got <- result{ids, err}
		}()
	}
	one, two := <-got, <-got
	require.NoError(t, one.err)
	require.NoError(t, two.err)
	require.Equal(t, one.ids, two.ids)
	count := func() int {
		all, err := f.Threads(f.ctx, "")
		require.NoError(t, err)
		n := 0
		for _, th := range all {
			n += len(th.Messages)
		}
		return n
	}
	require.Equal(t, 3, count())
	// one more in the same request is saved
	ids, err := f.SaveAll(f.ctx, append(ws, named("c", "second"), named("", "no name"), named("", "no name")))
	require.NoError(t, err)
	require.Equal(t, one.ids, ids[:2])
	require.Equal(t, 6, count())

	// what was refused has not been sent
	hers := Write{Once: "d", Thread: his, Message: f.one(his).Messages[0].ID, Draft: Draft{"x", Reader, "ann", true}}
	_, err = f.SaveAll(f.ctx, []Write{named("e", "third"), hers})
	require.Equal(t, Refused{[]int{1}}, err)
	for once, want := range map[string]bool{"a": true, "b": true, "c": true, "d": false, "e": false, "": false} {
		was, err := f.Sent(f.ctx, once)
		require.NoError(t, err)
		require.Equal(t, want, was, once)
	}
}

func TestNearest(t *testing.T) {
	lines := strings.Split("a\n}\nb\n}\nc\n}", "\n")
	for _, c := range []struct {
		quote string
		line  int
		want  int
	}{
		{"b", 3, 3}, {"b", 1, 3}, {"b", 99, 3}, {"b\n}", 6, 3}, {"}", 6, 6}, {"}", 5, 4}, {"}", 1, 2},
		{"d", 1, 0}, {"c\n}\n", 5, 0}, {"}\na", 1, 0},
	} {
		require.Equal(t, c.want, Nearest(lines, strings.Split(c.quote, "\n"), c.line), c)
	}
	require.Zero(t, Nearest(lines, nil, 1))
	require.Zero(t, Nearest(nil, []string{"a"}, 1))
}

func TestCutout(t *testing.T) {
	f := open(t, t.TempDir())
	c := f.ask("here", "", true)
	note, err := f.NewThread(f.ctx, Note, Place{}, Draft{"here", Reader, "", false})
	require.NoError(t, err)
	for _, id := range []string{c, note} {
		require.NoError(t, f.SaveCutout(id, []byte("jpeg")))
		require.NoError(t, f.DeleteNote(f.ctx, id))
	}
	require.FileExists(t, f.Cutout(c), "a comment is not deleted")
	require.NoFileExists(t, f.Cutout(note))

	r, err := f.OpenCutout(c)
	require.NoError(t, err)
	require.NoError(t, r.Close())
	require.NoError(t, os.WriteFile(filepath.Join(f.Folder, "other.jpg"), []byte("jpeg"), 0o600))
	_, err = f.OpenCutout("../other")
	require.ErrorContains(t, err, "escapes", "only from its folder")
}
