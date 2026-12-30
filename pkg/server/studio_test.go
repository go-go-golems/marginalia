package server

import (
	"database/sql"
	"image/color"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite" // the driver
)

// withStudio has the studio of pkg/studio/testdata outside of the repository, and two of
// its files.
func withStudio(t *testing.T) (fixture, *sql.DB) {
	t.Helper()
	f := startWith(t, settings+"studio: ../art\n")
	folder := filepath.Join(filepath.Dir(f.root), "art")
	for name, text := range map[string]string{
		"gallery/evening/5001-r2-2175.jpg": aPicture(t, color.RGBA{200, 100, 0, 255}), "gallery/evening/a.html": "<b>",
		"gallery/director/1.mp3": "sound",
	} {
		full := filepath.Join(folder, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(text), 0o600))
	}
	require.NoError(t, os.Symlink("../../studio.db", filepath.Join(folder, "gallery/evening/out.jpg")))
	desk, err := sql.Open("sqlite", "file:"+filepath.Join(folder, "studio.db")+"?_pragma=journal_mode(wal)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = desk.Close() })
	tables, err := os.ReadFile("../studio/testdata/studio.sql")
	require.NoError(t, err)
	_, err = desk.Exec(string(tables))
	require.NoError(t, err)
	return f, desk
}

func TestStudio(t *testing.T) {
	f, desk := withStudio(t)
	type overview struct {
		There bool
		Works []struct {
			ID, State, Words, Verdict string
			N, Pictures, Open         int
			Last                      *struct{ File string }
		}
		Latest []struct {
			Work, Title, Key string
			Pictures         []struct{ File string }
		}
		Tasks, Events, Personas, Chapters, Projects []any
	}
	var a overview
	f.ok(request{path: "/api/studio"}, &a)
	require.True(t, a.There)
	require.Len(t, a.Works, 3)
	evening := a.Works[1]
	require.Equal(t, "evening", evening.ID)
	require.Equal(t, "taken", evening.State)
	require.Equal(t, 2, evening.N)
	require.Equal(t, 6, evening.Pictures)
	require.Equal(t, "evening/5002-r2-2290_-90.jpg", evening.Last.File, "and not the sheet")
	require.Equal(t, "The cliff is lower.", evening.Words)
	require.Equal(t, "It is in the world.", evening.Verdict)
	require.Equal(t, "mist", a.Latest[0].Work, "the newest round first")
	require.Len(t, a.Latest[1].Pictures, 2, "without the sheet")
	require.Len(t, a.Tasks, 2)

	var c struct{ Studio bool }
	f.ok(request{path: "/api/config"}, &c)
	require.True(t, c.Studio)
	require.NotContains(t, f.do(request{path: "/api/config"}).Body.String(), "/art", "where it is concerns nobody")

	// what a comment is on is found by us, and its title is ours
	var made struct{ ID string }
	const picture = "/studio/picture/evening/5001-r2-2175.jpg"
	say := func(body string) *http.Response {
		return f.do(request{path: "/api/threads", body: body, cookie: ann}).Result()
	}
	f.ok(request{path: "/api/threads", cookie: ann,
		body: `{"url":"` + picture + `","title":"<b>","text":"too bright","area":[0.1,0.1,0.5,0.5]}`}, &made)
	require.Equal(t, 200, say(`{"url":"/studio/round/evening/2","sel":"The cliff is lower.","text":"is it?"}`).StatusCode)
	require.Equal(t, 200, say(`{"url":"/studio/paper/evening/brief-1","line":5,"end":5,"quote":["Only the bones have sun."],"text":"and the pool?"}`).StatusCode)
	require.Equal(t, 409, say(`{"url":"/studio/paper/evening/brief-1","line":5,"end":5,"quote":["Everything has sun."],"text":"x"}`).StatusCode)
	require.Equal(t, 400, say(`{"url":"/studio/round/evening/2","area":[0,0,1,1],"text":"x"}`).StatusCode, "a round is no picture")
	for _, gone := range []string{"/studio/picture/evening/x.jpg", "/studio/work/nobody", "/studio/works"} {
		require.Equal(t, 404, say(`{"url":"`+gone+`","text":"x"}`).StatusCode, gone)
	}

	var w struct {
		Title, State string
		Place        struct{ Name string }
		Rounds       []struct{ Pictures []struct{ View string } }
		Tasks        []any
		Threads      []struct {
			ID, URL, Title string
			Cutout         bool
		}
	}
	f.ok(request{path: "/api/studio/work?id=evening", cookie: bob}, &w)
	require.Equal(t, "The Basin", w.Place.Name)
	require.Len(t, w.Threads, 3)
	require.Equal(t, "The last sun on the bones: 2175, round 2", w.Threads[0].Title)
	require.True(t, w.Threads[0].Cutout)
	require.Len(t, w.Tasks, 1)
	f.ok(request{path: "/api/studio"}, &a)
	require.Equal(t, 3, a.Works[1].Open)

	var p struct {
		Text, Title, Of string
		Threads         []struct {
			At    int
			Exact bool
		}
		Pictures []struct{ Name, File string }
	}
	f.ok(request{path: "/api/studio/paper?id=evening&paper=brief-1"}, &p)
	require.Contains(t, p.Text, "Only the bones have sun.")
	require.Equal(t, "was.jpg", p.Pictures[0].Name)
	require.Len(t, p.Threads, 1)
	require.True(t, p.Threads[0].Exact && p.Threads[0].At == 5)

	// the art director writes the brief anew, and the line moves
	_, err := desk.Exec("UPDATE paper SET body = '# The last sun' || char(10) || body WHERE kind = 'brief'")
	require.NoError(t, err)
	f.ok(request{path: "/api/studio/paper?id=evening&paper=brief-1"}, &p)
	require.Equal(t, 6, p.Threads[0].At)

	require.Equal(t, 404, f.do(request{path: "/api/studio/work?id=nobody"}).Code)
	require.Equal(t, 404, f.do(request{path: "/api/studio/paper?id=evening&paper=brief-2"}).Code)
}

func TestGallery(t *testing.T) {
	f, _ := withStudio(t)
	r := f.do(request{path: "/gallery/evening/5001-r2-2175.jpg"})
	require.Equal(t, 200, r.Code)
	require.Equal(t, "image/jpeg", r.Header().Get("Content-Type"))
	require.Contains(t, r.Header().Get("Cache-Control"), "immutable")
	require.Equal(t, "audio/mpeg", f.do(request{path: "/gallery/director/1.mp3"}).Header().Get("Content-Type"))
	for _, p := range []string{"evening/a.html", "evening/out.jpg", "evening/none.jpg", "..%2fstudio.db", "evening", "evening/..%2f..%2f..%2frepo/a.png"} {
		r := f.do(request{path: "/gallery/" + p})
		require.NotEqual(t, 200, r.Code, p)
		require.NotContains(t, r.Header().Get("Cache-Control"), "immutable", p)
	}
	require.Equal(t, 403, f.do(request{path: "/gallery/evening/5001-r2-2175.jpg", host: "evil.example"}).Code)
}

func TestWithoutStudio(t *testing.T) {
	f := start(t)
	var a struct {
		There bool
		Works []any
	}
	f.ok(request{path: "/api/studio"}, &a)
	require.False(t, a.There)
	require.NotNil(t, a.Works, "a list, and not null")
	require.Equal(t, 404, f.do(request{path: "/api/studio/work?id=evening"}).Code)
	require.Equal(t, 404, f.do(request{path: "/gallery/evening/a.jpg"}).Code)
}
