package comments

import (
	"context"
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
