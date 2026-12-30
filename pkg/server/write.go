package server

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/comments"
	"github.com/go-go-golems/marginalia/pkg/picture"
	"github.com/go-go-golems/marginalia/pkg/presence"
	"github.com/pkg/errors"
)

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

type ok struct {
	OK bool `json:"ok"`
}

const longest = 200_000 // bytes of a request

func (s *Server) read(r *http.Request, into any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, longest+1))
	if err != nil {
		return err
	}
	if len(b) > longest {
		return Wrong{http.StatusRequestEntityTooLarge, "This is too long."}
	}
	if json.Unmarshal(b, into) != nil {
		return Wrong{http.StatusBadRequest, "This is not JSON of the right form."}
	}
	return nil
}

// file checks a path and a milestone that somebody has sent.
func (s *Server) file(p, at string, who asker) error {
	switch {
	case !who.local && s.old(p):
		return Wrong{http.StatusForbidden, "This is only shown on the computer itself."}
	case at != "" && !s.repo.IsTag(at):
		return Wrong{http.StatusNotFound, "There is no such milestone."}
	case p != "" && !s.repo.Known(p, at):
		return Wrong{http.StatusNotFound, "There is no such file."}
	}
	return nil
}

var ourPage = regexp.MustCompile(`^/(?:[^/\\]|$)`)

func (s *Server) postThread(r *http.Request, who asker) (any, error) {
	var d struct {
		Kind, Text, Path, At, Sel, URL, Title string
		Line, End                             *int
		Quote                                 []string
		Area                                  *picture.Area
		Ask                                   *bool
	}
	if err := s.read(r, &d); err != nil {
		return nil, err
	}
	kind, text := comments.Comment, strings.TrimSpace(d.Text)
	if d.Kind == comments.Note {
		kind = comments.Note
	} else if text == "" { // a note without text is a bookmark
		return nil, Wrong{http.StatusBadRequest, "Nothing to save."}
	}
	if err := s.file(d.Path, d.At, who); err != nil {
		return nil, err
	}
	at := comments.Place{Path: d.Path, Sel: cut(strings.TrimSpace(d.Sel), 2000), Commit: d.At}
	if at.Commit == "" {
		at.Commit = s.repo.Head()
	}
	thing, err := s.find(r.Context(), d.URL)
	if err != nil {
		return nil, err
	}
	var on subject
	switch {
	case d.Path != "":
		on = s.subject(d.Path, d.At)
	case thing != nil: // its title is the one we know, and not one that was sent
		at.URL, at.Title, on = thing.Address, thing.Title, s.thingSubject(thing)
	case kind == comments.Note && d.URL != "":
		if !ourPage.MatchString(d.URL) {
			return nil, Wrong{http.StatusBadRequest, "This is not a page of ours."}
		}
		at.URL, at.Title = cut(d.URL, 500), cut(d.Title, 200)
	case d.URL != "":
		return nil, Wrong{http.StatusNotFound, "There is nothing to comment on at this address."}
	}
	if d.Line != nil && on.lines != nil {
		at.Lines = on.lines()
		if d.End == nil || *d.Line < 1 || *d.End < *d.Line || *d.End > len(at.Lines) {
			return nil, Wrong{http.StatusBadRequest, "There are no such lines."}
		}
		at.Line, at.End = *d.Line, *d.End
		if !slices.Equal(at.Lines[at.Line-1:at.End], d.Quote) {
			return nil, Wrong{http.StatusConflict,
				"These lines changed while you were writing. Select them again; your text is kept."}
		}
	}
	var seen []byte // read once: the hash and the cutout have to be of the same picture
	if on.picture != nil {
		b, err := on.picture()
		if err != nil {
			return nil, errors.Wrap(err, "read a picture")
		}
		seen, at.Seen = b, picture.Hash(b)
	}
	if d.Area != nil {
		if seen == nil || !d.Area.Valid() {
			return nil, Wrong{http.StatusBadRequest, "There is no such place in a picture."}
		}
		at.Area = d.Area
	}
	id, err := s.store.NewThread(r.Context(), kind, at, comments.Draft{Text: text, Author: comments.Reader,
		Person: who.id, Ask: d.Ask == nil || *d.Ask})
	if err == nil && d.Area != nil {
		s.cutOut(id, seen, *d.Area)
	}
	return map[string]string{"id": id}, err
}

// A subject is what a thread can be on a part of: lines of a text, or a picture.
type subject struct {
	lines   func() []string
	picture func() ([]byte, error)
}

func (s *Server) subject(path, at string) subject {
	on := subject{lines: func() []string { return s.repo.Lines(path, at) }}
	if isPicture(path) {
		on.picture = func() ([]byte, error) { return s.repo.Bytes(path, at) }
	}
	return on
}

// cutOut keeps what an area was like. The comment is saved already and is worth more:
// without a cutout it only says where in the picture something is.
func (s *Server) cutOut(thread string, b []byte, a picture.Area) {
	if _, ok := picture.Size(b); !ok {
		return // an SVG, for example
	}
	c, err := picture.Cut(b, a)
	if err == nil {
		err = s.store.SaveCutout(thread, c)
	}
	if err != nil {
		log.Warn().Err(err).Str("thread", thread).Msg("there is no cutout for this comment")
	}
}

func (s *Server) postOnThread(r *http.Request, who asker) (any, error) {
	var d struct {
		ID    *int64
		Text  string
		Ask   *bool
		Value *bool
	}
	if err := s.read(r, &d); err != nil {
		return nil, err
	}
	ctx, id, act := r.Context(), r.PathValue("id"), r.PathValue("act")
	ts, err := s.visible(ctx, who)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(ts, func(t thread) bool { return t.ID == id })
	if i < 0 {
		// A thread whose only message was taken back is not visible, and Undo brings it
		// back. The store looks whose message it is.
		if act == "withdraw" && d.ID != nil && d.Value != nil && !*d.Value {
			if done, err := s.store.Withdraw(ctx, id, *d.ID, who.id, false); done || err != nil {
				return ok{true}, err
			}
		}
		return nil, Wrong{http.StatusNotFound, "There is no such comment."}
	}
	draft := comments.Draft{Text: strings.TrimSpace(d.Text), Author: comments.Reader, Person: who.id,
		Ask: d.Ask == nil || *d.Ask}
	value := d.Value == nil || *d.Value
	nothing := Wrong{http.StatusBadRequest, "Nothing to save."}
	done := true
	if ts[i].Kind == comments.Note {
		switch act {
		case "edit":
			err = s.store.EditNote(ctx, id, draft.Text)
		case "delete":
			err = s.store.DeleteNote(ctx, id)
		default:
			return nil, nothing
		}
		return ok{true}, err
	}
	switch {
	case act == "withdraw" && d.ID != nil:
		done, err = s.store.Withdraw(ctx, id, *d.ID, who.id, value)
	case act == "edit" && d.ID != nil && draft.Text != "":
		done, err = s.store.Edit(ctx, id, *d.ID, draft)
	case act == "resolve":
		err = s.store.Resolve(ctx, id, value)
	case act == "message" && draft.Text != "":
		err = s.store.Say(ctx, id, draft)
	default:
		return nil, nothing
	}
	if err == nil && !done {
		err = Wrong{http.StatusConflict, "It is not yours, or has been answered."}
	}
	return ok{true}, err
}

// ---- people

var windowForm = regexp.MustCompile(`^[0-9a-f]{8}$`)

var again = Wrong{http.StatusBadRequest, "Load the page again first."}

// postHere: a window says where its person is, or that it is gone.
func (s *Server) postHere(r *http.Request, who asker) (any, error) {
	var d struct {
		presence.Place
		Gone bool
	}
	if err := s.read(r, &d); err != nil {
		return nil, err
	}
	if who.id == "" || !windowForm.MatchString(d.Window) {
		return nil, again
	}
	if d.Gone {
		s.presence.Drop(who.id, d.Window)
		return ok{true}, nil
	}
	if err := s.file(d.Path, d.At, who); err != nil {
		return nil, err
	}
	me, err := s.store.Person(r.Context(), who.id) // whatever name was sent does not count
	if err != nil {
		return nil, err
	}
	d.Person = me
	if !s.presence.Put(d.Place) {
		return nil, Wrong{http.StatusTooManyRequests, "Too many people are here."}
	}
	return ok{true}, nil
}

func (s *Server) postMe(r *http.Request, who asker) (any, error) {
	var d struct {
		Name   string
		Colour *int
	}
	if err := s.read(r, &d); err != nil {
		return nil, err
	}
	name := cut(strings.Join(strings.Fields(d.Name), " "), 40)
	switch {
	case who.id == "":
		return nil, again
	case name == "":
		return nil, Wrong{http.StatusBadRequest, "A name needs at least one letter."}
	case slices.Contains([]string{"llm", "you"}, strings.ToLower(name)):
		return nil, Wrong{http.StatusBadRequest, "This name would be mistaken for somebody else."}
	}
	me, err := s.store.Person(r.Context(), who.id)
	if err != nil {
		return nil, err
	}
	me.Name = name
	if d.Colour != nil && *d.Colour >= 0 && *d.Colour < comments.Colours {
		me.Colour = *d.Colour
	}
	if err := s.store.SetPerson(r.Context(), me); err != nil {
		return nil, errors.Wrap(err, "save a name")
	}
	s.presence.Rename(me)
	return me, nil
}
