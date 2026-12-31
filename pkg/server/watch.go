package server

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io/fs"
	"net/http"
	"reflect"
	"sync"
	"time"

	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/presence"
	"github.com/go-go-golems/marginalia/pkg/repo"
)

// Pulse has the stamps by which a page notices that something is new.
type Pulse struct {
	Tree     string   `json:"tree"`
	Comments string   `json:"comments"`
	Names    uint64   `json:"names"` // changes when more is known about them
	Studio   string   `json:"studio"`
	Watching bool     `json:"watching"`
	Doing    []string `json:"doing"`
	App      string   `json:"app"`
}

const (
	every = 400 * time.Millisecond // between two looks at the disk
	alive = 5 * time.Second        // a stream says something at least so often
)

// hub looks at the disk for all pages together, and only while one is open.
type hub struct {
	look    func(ctx context.Context, comments string) Pulse
	changes *comments.Changes

	mu    sync.Mutex
	last  Pulse
	pages int
	stop  context.CancelFunc
	news  chan struct{} // closed when last has changed
}

// now looks at the disk and tells the pages if something is new.
func (h *hub) now(ctx context.Context) (Pulse, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	stamp, err := h.changes.Stamp(ctx)
	if err != nil {
		return h.last, err
	}
	if p := h.look(ctx, stamp); !reflect.DeepEqual(p, h.last) {
		h.last = p
		close(h.news)
		h.news = make(chan struct{})
	}
	return h.last, nil
}

// join is called by each page that opens, and gives what it calls when it closes.
func (h *hub) join() func() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.pages++; h.pages == 1 {
		ctx, stop := context.WithCancel(context.Background())
		h.stop = stop
		go func() {
			for t := time.NewTicker(every); ; {
				select {
				case <-ctx.Done():
					t.Stop()
					return
				case <-t.C:
					if _, err := h.now(ctx); err != nil && ctx.Err() == nil {
						log.Warn().Err(err).Msg("cannot look for changes")
					}
				}
			}
		}()
	}
	return func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.pages--; h.pages == 0 {
			h.stop()
		}
	}
}

func (h *hub) latest() (Pulse, <-chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.last, h.news
}

func (s *Server) pulse(ctx context.Context, changes string) Pulse {
	// SQLite's counter begins anew with this program, the file's stamp does not
	news := ""
	if s.studio != nil {
		news = s.studio.Stamp()
	}
	tree := s.repo.StampAll()
	if s.script != nil { // new rules give other pages, although no text has changed
		tree += fmt.Sprintf("-%d", s.script.Version(ctx))
	}
	return Pulse{Studio: news, Tree: tree, Names: s.names.Version(), Comments: changes + "-" + repo.StampOf(s.store.File()),
		Watching: s.store.Watched(), Doing: s.store.Doing(), App: s.appStamp()}
}

// appStamp changes with the built page: index.html has the names of all other files,
// and these have hashes in them.
func (s *Server) appStamp() string {
	b, err := fs.ReadFile(s.page, "index.html")
	if err != nil {
		return "none"
	}
	h := fnv.New64a()
	_, _ = h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

// events is a stream: what is new now, then again whenever something changes, and
// "people" whenever somebody else moves, until the page goes away.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	if r.Method == http.MethodHead {
		return
	}
	who, out := s.who(r), http.NewResponseController(w)
	defer s.hub.join()()
	if _, err := s.hub.now(r.Context()); err != nil {
		return
	}
	var people []presence.Place
	var was *Pulse
	write := func(event string, x any) bool {
		b, err := json.Marshal(x)
		if err != nil {
			return false
		}
		_, err = fmt.Fprintf(w, "%sdata: %s\n\n", event, b)
		return err == nil && out.Flush() == nil
	}
	for {
		now, moved := s.presence.Others(who.id)
		for i := range now {
			if !who.local && s.old(now[i].Path) {
				now[i].Path = ""
			}
		}
		if people == nil || !reflect.DeepEqual(now, people) {
			if people = now; !write("event: people\n", now) {
				return
			}
		}
		pulse, news := s.hub.latest()
		if was == nil || !reflect.DeepEqual(pulse, *was) {
			if was = &pulse; !write("", pulse) {
				return
			}
		}
		select {
		case <-r.Context().Done():
			return
		case <-moved:
		case <-news:
		case <-time.After(alive): // it also finds windows that are gone
			if _, err := fmt.Fprint(w, ": still here\n\n"); err != nil || out.Flush() != nil {
				return
			}
		}
	}
}
