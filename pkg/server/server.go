// Package server answers the page. It listens on 127.0.0.1 only, and refuses requests
// that name another host or come from another site: what is written here is read by a
// program that can act on this machine.
//
// With names for the network, other computers can use it under these names, without a
// password: whoever is in this network can read and write comments. They do not see
// the source of the earlier project, nor notes without an author.
package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/presence"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/go-go-golems/marginalia/pkg/script"
	"github.com/go-go-golems/marginalia/pkg/search"
	"github.com/go-go-golems/marginalia/pkg/studio"
	"github.com/pkg/errors"
	"golang.org/x/sync/errgroup"
)

type Server struct {
	config   *config.Config
	repo     *repo.Repo
	store    *comments.Store
	names    *names.Names
	project  *project.Project
	presence *presence.Presence
	studio   *studio.Studio // or nil
	script   *script.Script // or nil
	search   *search.Search
	page     fs.FS    // the built page: index.html and assets/
	network  []string // names under which other computers may ask
	glossary Glossary
	hub      *hub
}

func New(ctx context.Context, c *config.Config, r *repo.Repo, s *comments.Store, own *script.Script, page fs.FS, network []string) (*Server, error) {
	changes, err := s.Changes(ctx)
	if err != nil {
		return nil, err
	}
	g, err := readGlossary(c)
	if err != nil {
		return nil, err
	}
	v := &Server{config: c, repo: r, store: s, names: names.New(c, r), project: project.New(c, r),
		presence: presence.New(), page: page, glossary: g, script: own}
	if own != nil {
		own.Attach(r, v.project, v.names)
	}
	v.search = search.New(c, r, v.project, v.names, own)
	if c.Studio != "" {
		v.studio = studio.Open(c.Path(c.Studio))
	}
	for _, n := range network {
		v.network = append(v.network, strings.ToLower(n))
	}
	v.hub = &hub{look: v.pulse, changes: changes, news: make(chan struct{})}
	return v, nil
}

// Run serves until the context ends. It calls ready when the page can be opened.
func (s *Server) Run(ctx context.Context, port int, ready func()) error {
	host := "127.0.0.1"
	if len(s.network) > 0 {
		host = "0.0.0.0"
	}
	l, err := (&net.ListenConfig{}).Listen(ctx, "tcp4", fmt.Sprintf("%s:%d", host, port))
	if errors.Is(err, syscall.EADDRINUSE) {
		return errors.Errorf("port %d is in use, perhaps by the page of another repository: choose another one", port)
	}
	if err != nil {
		return err
	}
	ready()
	g, ctx := errgroup.WithContext(ctx)
	h := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		// no limit for writing: the stream of events stays open
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	g.Go(func() error {
		if err := h.Serve(l); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})
	g.Go(func() error {
		<-ctx.Done()
		return h.Close()
	})
	g.Go(func() error { // the sources of names need some seconds: start them now
		s.names.Of("")
		if t := s.repo.TagNames(); len(t) > 0 {
			s.names.Of(t[len(t)-1])
		}
		s.names.Find("warm up")
		s.search.Find(ctx, search.Question{Typed: "warm up"})
		return nil
	})
	defer s.names.Close()
	defer s.search.Close()
	return g.Wait()
}

// Names are those of the source. They end with Run.
func (s *Server) Names() *names.Names { return s.names }

// Wrong is a request that cannot be answered: its code and why.
type Wrong struct {
	Code   int
	Why    string
	Failed []failed // of several things in one request, those that are wrong
}

type failed struct {
	Item int    `json:"item"` // its place in the request, from 0
	Why  string `json:"why"`
}

func wrong(code int, why string) Wrong { return Wrong{Code: code, Why: why} }

func (w Wrong) Error() string { return w.Why }

// asker is who asks, and what they may see.
type asker struct {
	id    string // empty: the browser has no cookie yet
	local bool
}

type answer func(r *http.Request, who asker) (any, error)

func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	for p, f := range map[string]answer{
		"GET /api/config":              s.getConfig,
		"GET /api/state":               s.getState,
		"GET /api/file":                s.getFile,
		"GET /api/name":                s.getName,
		"GET /api/find":                s.getFind,
		"GET /api/search":              s.getSearch,
		"GET /api/work":                s.getWork,
		"GET /api/page":                s.getPage,
		"GET /api/card":                s.getCard,
		"GET /api/old":                 s.getOld,
		"GET /api/files":               s.getFiles,
		"GET /api/threads":             s.getThreads,
		"GET /api/commit":              s.getCommit,
		"GET /api/studio":              s.getStudio,
		"GET /api/studio/work":         s.getStudioWork,
		"GET /api/studio/paper":        s.getStudioPaper,
		"POST /api/threads":            s.postThread,
		"POST /api/threads/{id}/{act}": s.postOnThread,
		"POST /api/send":               s.postAll,
		"POST /api/here":               s.postHere,
		"POST /api/me":                 s.postMe,
	} {
		m.HandleFunc(p, s.json(f))
	}
	m.HandleFunc("GET /api/threads/{id}/area", s.cutout)
	m.HandleFunc("GET /api/events", s.events)
	m.HandleFunc("GET /picture/{path...}", s.picture)
	m.HandleFunc("GET /gallery/{path...}", s.gallery)
	m.HandleFunc("GET /assets/", s.asset)
	m.HandleFunc("GET /", s.index)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-cache")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none';"+
			" object-src 'none'; base-uri 'none'; form-action 'none'; style-src 'self' 'unsafe-inline'")
		if !s.welcome(r) {
			send(w, http.StatusForbidden, map[string]string{"error": "Only for this machine."})
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead &&
			!strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			// a form of another site cannot send this type without asking first
			send(w, http.StatusForbidden, map[string]string{"error": "Refused."})
			return
		}
		m.ServeHTTP(w, r)
	})
}

// ---- who may ask

// asksAs: another site's page, or a name that resolves here, may not ask.
func asksAs(r *http.Request, hosts []string) bool {
	host := strings.ToLower(r.Host)
	if i := strings.LastIndex(host, ":"); i >= 0 {
		host = host[:i]
	}
	if !slices.Contains(hosts, host) {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	return err == nil && u.Host == r.Host
}

// local: anybody can write any name into a request, so the address counts.
func local(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	return err == nil && host == "127.0.0.1" && asksAs(r, []string{"127.0.0.1", "localhost"})
}

func (s *Server) welcome(r *http.Request) bool { return local(r) || asksAs(r, s.network) }

const cookie = "reader"

var secretForm = regexp.MustCompile(`^[0-9a-f]{32}$`)

func secret(r *http.Request) string {
	if c, err := r.Cookie(cookie); err == nil && secretForm.MatchString(c.Value) {
		return c.Value
	}
	return ""
}

func (s *Server) who(r *http.Request) asker {
	a := asker{local: local(r)}
	if x := secret(r); x != "" {
		a.id = comments.Public(x)
	}
	return a
}

func (s *Server) old(p string) bool { return s.repo.IsOld(p) }

// ---- answers

func send(w http.ResponseWriter, code int, body any) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(body); err != nil {
		http.Error(w, "This could not be written.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write(b.Bytes())
}

func (s *Server) json(f answer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		who := s.who(r)
		body, err := any(nil), error(nil)
		if at := r.URL.Query().Get("at"); at != "" && !s.repo.IsTag(at) {
			err = wrong(http.StatusNotFound, "There is no such milestone.")
		} else if !who.local && s.asksOld(r) {
			err = wrong(http.StatusForbidden, "This is only shown on the computer itself.")
		} else {
			body, err = f(r, who)
		}
		var x Wrong
		switch {
		case errors.As(err, &x):
			send(w, x.Code, struct {
				Error  string   `json:"error"`
				Failed []failed `json:"failed,omitempty"`
			}{x.Why, x.Failed})
		case err != nil && r.Context().Err() == nil:
			log.Error().Err(err).Str("path", r.URL.Path).Msg("no answer")
			send(w, http.StatusInternalServerError, map[string]string{"error": "Something went wrong here. See the server's log."})
		case err == nil:
			send(w, http.StatusOK, body)
		}
	}
}

func (s *Server) asksOld(r *http.Request) bool {
	for _, vs := range r.URL.Query() {
		if slices.ContainsFunc(vs, s.old) {
			return true
		}
	}
	return false
}

var pictures = map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".gif": "image/gif", ".webp": "image/webp", ".svg": "image/svg+xml"}

func isPicture(p string) bool { return pictures[strings.ToLower(path.Ext(p))] != "" }

func noPicture(w http.ResponseWriter) {
	send(w, http.StatusNotFound, map[string]string{"error": "There is no such picture."})
}

func (s *Server) picture(w http.ResponseWriter, r *http.Request) {
	p, at := r.PathValue("path"), r.URL.Query().Get("at")
	if !isPicture(p) || (s.old(p) && !local(r)) || (at != "" && !s.repo.IsTag(at)) || !s.repo.Known(p, at) {
		noPicture(w)
		return
	}
	f, err := s.repo.Open(p, at)
	if err != nil {
		noPicture(w)
		return
	}
	defer func() { _ = f.Close() }()
	show(w, r, f, pictures[strings.ToLower(path.Ext(p))])
}

// cutout is what a comment was about, for a picture that has changed since.
func (s *Server) cutout(w http.ResponseWriter, r *http.Request) {
	ts, err := s.visible(r.Context(), s.who(r)) // a note belongs to its author
	id := r.PathValue("id")
	if err != nil || !slices.ContainsFunc(ts, func(t thread) bool { return t.ID == id }) {
		noPicture(w)
		return
	}
	f, err := s.store.OpenCutout(id)
	if err != nil {
		noPicture(w)
		return
	}
	defer func() { _ = f.Close() }()
	show(w, r, f, "image/jpeg")
}

func show(w http.ResponseWriter, r *http.Request, f *os.File, kind string) {
	changed := time.Time{}
	if i, err := f.Stat(); err == nil {
		changed = i.ModTime()
	}
	w.Header().Set("Content-Type", kind)
	http.ServeContent(w, r, "", changed, f)
}

func (s *Server) asset(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "max-age=31536000, immutable") // its name has a hash in it
	http.FileServerFS(s.page).ServeHTTP(w, r)
}

// index is the page for every address that is not another thing. The page decides
// what to show there.
func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		send(w, http.StatusNotFound, map[string]string{"error": "There is no such thing."})
		return
	}
	b, err := fs.ReadFile(s.page, "index.html")
	if err != nil {
		http.Error(w, "The page has not been built. Run: go generate ./internal/web", http.StatusServiceUnavailable)
		return
	}
	x := secret(r)
	if x == "" {
		n := make([]byte, 16)
		if _, err := rand.Read(n); err != nil {
			http.Error(w, "no random numbers", http.StatusInternalServerError)
			return
		}
		x = hex.EncodeToString(n)
	}
	// Lax: a link from another site must bring the cookie along, or it would be
	// replaced here and the person would be somebody new. The same one is sent again
	// with each page, so its year begins anew.
	http.SetCookie(w, &http.Cookie{Name: cookie, Value: x, Path: "/", HttpOnly: true, // #nosec G124 -- there is no TLS
		SameSite: http.SameSiteLaxMode, MaxAge: 31536000})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}
