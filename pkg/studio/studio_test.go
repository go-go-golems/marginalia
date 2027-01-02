package studio

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// made is a studio whose desk is still running: its database is open for writing.
func made(t *testing.T) (*Studio, *sql.DB) {
	t.Helper()
	s := Open(t.TempDir())
	desk, err := sql.Open("sqlite", "file:"+s.file()+"?_pragma=journal_mode(wal)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = desk.Close() })
	tables, err := os.ReadFile("testdata/studio.sql")
	require.NoError(t, err)
	_, err = desk.Exec(string(tables))
	require.NoError(t, err)
	return s, desk
}

func now(t *testing.T, s *Studio) *All {
	t.Helper()
	a, err := s.Now(context.Background())
	require.NoError(t, err)
	return a
}

func TestView(t *testing.T) {
	for name, want := range map[string]string{
		"r12-2175.jpg": "2175", "r12-2290_-90.jpg": "2290:-90", "r3-190_30_-8.jpg": "190:30:-8", "round3/190.jpg": "190",
		"r4-mirror.jpg": "mirror", "r4-cell_two.png": "cell_two", "base/812.jpg": "base/812", "cell-two.png": "cell-two",
		"r7-0_1.5.jpg": "0:1.5",
	} {
		require.Equal(t, want, view(name), name)
	}
	require.Equal(t, "was.jpg", given("evening/1798493724940-brief-1-was.jpg", "brief-1"))
	require.Equal(t, "other.jpg", given("evening/other.jpg", "brief-1"))
}

func TestWork(t *testing.T) {
	s, _ := made(t)
	a := now(t, s)
	require.True(t, a.There)
	require.Equal(t, int64(21000), a.Changed)
	require.Equal(t, Director, a.Work(director).State)
	require.Equal(t, Works, a.Work("mist").State)
	w := a.Work("evening")
	require.Equal(t, Taken, w.State, "the last decision counts")
	require.Equal(t, int64(5003), w.Sign)
	keys, papers := []string{}, []string{}
	for _, r := range w.Rounds {
		keys = append(keys, r.Key)
	}
	for _, p := range w.Papers {
		papers = append(papers, p.ID)
	}
	require.Equal(t, []string{"1", "loose-3000", "2"}, keys)
	require.Equal(t, []string{"brief-1", "report-1", "rules-1"}, papers)
	two := w.Rounds[2]
	require.Len(t, two.Pictures, 3)
	require.Equal(t, "2290:-90", two.Pictures[1].View)
	require.Equal(t, "evening/5002-r2-2290_-90.jpg", two.Pictures[1].File)
	require.True(t, two.Pictures[2].Sheet)
	require.Empty(t, two.Pictures[2].View)
	require.Equal(t, "was.jpg", w.Papers[0].Pictures[0].Name)
	require.Len(t, a.Tasks, 2)
	require.Equal(t, "evening", a.Tasks[0].Work)
	require.Len(t, a.Events, 1)
}

func TestFind(t *testing.T) {
	s, _ := made(t)
	a := now(t, s)
	for address, title := range map[string]string{
		"/studio/work/evening":                                 "The last sun on the bones",
		"/studio/round/evening/2":                              "The last sun on the bones: round 2",
		"/studio/round/director/first%20look":                  "Art director: first look",
		"/studio/paper/evening/brief-1":                        "The last sun on the bones: Brief",
		"/studio/picture/evening/5002-r2-2290_-90.jpg":         "The last sun on the bones: 2290:-90, round 2",
		"/studio/picture/evening/5003-sheet-r2.jpg":            "The last sun on the bones: sheet, round 2",
		"/studio/picture/evening/3000-base-812.jpg":            "The last sun on the bones: base/812, outside of the rounds",
		"/studio/work/nobody":                                  "",
		"/studio/work/evening/more":                            "",
		"/studio/round/evening/9":                              "",
		"/studio/paper/evening/brief-2":                        "",
		"/studio/picture/mist/5002-r2-2290_-90.jpg":            "",
		"/studio/picture/evening/..%2fevening%2f5003-r2.jpg":   "",
		"/studio/work/evening?x=1":                             "",
		"//studio/work/evening":                                "",
		"http://a.example/studio/work/evening":                 "",
		"/tickets":                                             "",
		"/studio/work/evening#t-1":                             "",
		"/studio":                                              "",
		"/studio/":                                             "",
		"/studio/work/":                                        "",
		"/studio/sound/evening/1":                              "",
		"/studio/round/evening/loose-3000/5002-r2-2290_90.jpg": "",
	} {
		x := a.Find(address)
		if title == "" {
			require.Nil(t, x, address)
			continue
		}
		require.NotNil(t, x, address)
		require.Equal(t, title, x.Title)
		require.Equal(t, address, x.Address)
	}
}

// To look must not be news, or the pages would ask without end.
func TestReadingLeavesNoTrace(t *testing.T) {
	s, desk := made(t)
	was := s.Stamp()
	a := now(t, s)
	require.Equal(t, was, s.Stamp())
	require.Same(t, a, now(t, s), "it is not read again")

	_, err := desk.Exec("UPDATE person SET title = 'The first sun' WHERE id = 'evening'")
	require.NoError(t, err)
	require.NotEqual(t, was, s.Stamp())
	require.Equal(t, "The first sun", now(t, s).Work("evening").Title, "what is only in the WAL counts")

	require.NoError(t, desk.Close()) // the desk ends, and SQLite removes the WAL
	require.NoFileExists(t, s.file()+"-wal")
	was = s.Stamp()
	require.Equal(t, "The first sun", now(t, s).Work("evening").Title)
	s.kept = nil
	now(t, s)
	require.Equal(t, was, s.Stamp(), "an empty WAL that a reader makes is none")
}

// The desk writes two rows in each transaction. We see both or none.
func TestWhileTheDeskWrites(t *testing.T) {
	s, desk := made(t)
	stop, done := make(chan struct{}), make(chan error, 1)
	go func() {
		for i := 100; ; i++ {
			select {
			case <-stop:
				done <- nil
				return
			default:
			}
			key := strconv.Itoa(i)
			if _, err := desk.Exec(`BEGIN IMMEDIATE; INSERT INTO round (person, key, n, at) VALUES ('mist', ?1, ?1, ?1);
INSERT INTO picture (person, key, name, sheet, file, at) VALUES ('mist', ?1, 'r' || ?1 || '-1.jpg', 0, 'gallery/mist/' || ?1 || '.jpg', ?1); COMMIT`, key); err != nil {
				done <- err
				return
			}
		}
	}()
	seen := 0
	for end := time.Now().Add(400 * time.Millisecond); time.Now().Before(end); {
		w := now(t, s).Work("mist")
		require.GreaterOrEqual(t, len(w.Rounds), seen)
		seen = len(w.Rounds)
		for _, r := range w.Rounds {
			require.Len(t, r.Pictures, 1, r.Key)
		}
	}
	close(stop)
	require.NoError(t, <-done)
	require.Greater(t, seen, 1)
}

// The desk writes into the file, waits for the disk, and only then others can see it. Who reads
// in between gets the old state, and must not keep it as the new one.
func TestWhatTheDeskHasSavedIsSeen(t *testing.T) {
	s, desk := made(t)
	ctx, stop := context.WithCancel(context.Background())
	var others sync.WaitGroup
	for range 3 {
		others.Go(func() {
			for ctx.Err() == nil {
				_, _ = s.Now(ctx)
			}
		})
	}
	defer others.Wait()
	defer stop()
	for i := range 60 {
		note := fmt.Sprint("note ", i)
		_, err := desk.Exec("UPDATE round SET note = ?", note)
		require.NoError(t, err)
		require.Equal(t, note, now(t, s).Work("mist").Rounds[0].Note)
	}
}

func TestNoStudio(t *testing.T) {
	s := Open(filepath.Join(t.TempDir(), "later"))
	require.False(t, now(t, s).There)
	require.Nil(t, now(t, s).Find("/studio/work/evening"))
	require.NoDirExists(t, s.Folder, "it is not ours to make")

	s = Open(t.TempDir()) // the desk has just begun to make it
	require.NoError(t, os.WriteFile(s.file(), nil, 0o600))
	require.False(t, now(t, s).There)

	require.NoError(t, os.WriteFile(s.file(), []byte("this is no database, but long enough to be read as one"), 0o600))
	_, err := s.Now(context.Background())
	require.Error(t, err)
}

// An older desk has no sounds. Anything else that is missing is an error with its name.
func TestOtherTables(t *testing.T) {
	s, desk := made(t)
	_, err := desk.Exec("DROP TABLE sound")
	require.NoError(t, err)
	require.NotNil(t, now(t, s).Work("evening"))
	_, err = desk.Exec("ALTER TABLE round RENAME COLUMN verdict TO judgement")
	require.NoError(t, err)
	_, err = s.Now(context.Background())
	require.ErrorContains(t, err, "verdict")
}

func TestPicture(t *testing.T) {
	s, _ := made(t)
	inside := filepath.Join(s.Folder, "gallery", "evening")
	require.NoError(t, os.MkdirAll(inside, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(inside, "a.jpg"), []byte("a"), 0o600))
	require.NoError(t, os.Symlink(s.file(), filepath.Join(inside, "link.jpg")))
	f, err := s.Picture("evening/a.jpg")
	require.NoError(t, err)
	require.NoError(t, f.Close())
	for _, name := range []string{"../studio.db", "evening/../../studio.db", "evening/link.jpg", s.file()} {
		_, err := s.Picture(name)
		require.Error(t, err, name)
	}
}
