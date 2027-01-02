package server

import (
	"context"
	"encoding/json"
	"fmt"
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

const (
	longest = 200_000 // bytes of a request
	most    = 100     // things in one that saves several, as in web/src/comments/actions.ts
)

func (s *Server) read(r *http.Request, into any) error { return readUpTo(longest, r, into) }

func readUpTo(longest int64, r *http.Request, into any) error {
	b, err := io.ReadAll(io.LimitReader(r.Body, longest+1))
	if err != nil {
		return err
	}
	if int64(len(b)) > longest {
		return wrong(http.StatusRequestEntityTooLarge, "This is too long.")
	}
	if json.Unmarshal(b, into) != nil {
		return wrong(http.StatusBadRequest, "This is not JSON of the right form.")
	}
	return nil
}

// file checks a path and a milestone that somebody has sent.
func (s *Server) file(p, at string, who asker) error {
	switch {
	case !who.local && s.old(p):
		return wrong(http.StatusForbidden, "This is only shown on the computer itself.")
	case at != "" && !s.repo.IsTag(at):
		return wrong(http.StatusNotFound, "There is no such milestone.")
	case p != "" && !s.repo.Known(p, at):
		return wrong(http.StatusNotFound, "There is no such file.")
	}
	return nil
}

var ourPage = regexp.MustCompile(`^/(?:[^/\\]|$)`)

// A newThread is a comment or a note as the page sends it.
type newThread struct {
	Kind, Text, Path, At, Sel, URL, Title string
	Line, End                             *int
	Quote                                 []string
	Nth                                   *comments.Nth
	Area                                  *picture.Area
	Ask                                   *bool
}

// An onThread is an answer, or another text for a message.
type onThread struct {
	ID   *int64
	Text string
	Ask  *bool
}

func draft(text string, ask *bool, who asker) comments.Draft {
	return comments.Draft{Text: strings.TrimSpace(text), Author: comments.Reader, Person: who.id, Ask: ask == nil || *ask}
}

var nothing = wrong(http.StatusBadRequest, "Nothing to save.")

// A write is ready to be saved. after is for what does not belong into the database.
type write struct {
	comments.Write
	after func(thread string)
}

func (s *Server) postThread(r *http.Request, who asker) (any, error) {
	var d newThread
	if err := s.read(r, &d); err != nil {
		return nil, err
	}
	w, err := s.checkThread(r.Context(), d, who)
	if err != nil {
		return nil, err
	}
	ids, err := s.save(r.Context(), []write{w})
	if err != nil {
		return nil, err
	}
	return map[string]string{"id": ids[0]}, nil
}

func (s *Server) save(ctx context.Context, ws []write) ([]string, error) {
	all := make([]comments.Write, len(ws))
	for i, w := range ws {
		all[i] = w.Write
	}
	ids, err := s.store.SaveAll(ctx, all)
	if err != nil {
		return nil, err
	}
	for i, w := range ws {
		if w.after != nil {
			w.after(ids[i])
		}
	}
	return ids, nil
}

// postAll saves several things at once, or none of them, and then says which ones are wrong. So
// an LLM that waits for comments is not woken by the first one.
func (s *Server) postAll(r *http.Request, who asker) (any, error) {
	var d struct {
		Items []struct {
			newThread
			Thread, Act, Once string
			ID                *int64
		}
	}
	// what can be sent one by one can also be sent together
	if err := readUpTo(most*longest, r, &d); err != nil {
		return nil, err
	}
	if len(d.Items) == 0 {
		return nil, nothing
	}
	if len(d.Items) > most {
		return nil, wrong(http.StatusRequestEntityTooLarge, "These are too many at once.")
	}
	ctx := r.Context()
	ts, err := s.visible(ctx, who)
	if err != nil {
		return nil, err
	}
	ws, bad := make([]write, len(d.Items)), []failed{}
	for i, x := range d.Items {
		x.Once = cut(x.Once, 100)
		// what it was about can be different by now, or answered
		if was, err := s.store.Sent(ctx, x.Once); err != nil {
			return nil, err
		} else if was {
			ws[i].Once = x.Once
			continue
		}
		if x.Thread == "" {
			ws[i], err = s.checkThread(ctx, x.newThread, who)
		} else {
			ws[i].Write, err = checkOn(ts, x.Thread, x.Act, onThread{x.ID, x.Text, x.Ask}, who)
		}
		ws[i].Once = x.Once
		var w Wrong
		if errors.As(err, &w) {
			bad = append(bad, failed{i, w.Why})
		} else if err != nil {
			return nil, err
		}
	}
	ids := []string{}
	if len(bad) == 0 {
		ids, err = s.save(ctx, ws)
		var no comments.Refused
		if errors.As(err, &no) {
			for _, i := range no.Items {
				bad = append(bad, failed{i, notYours.Why})
			}
		} else if err != nil {
			return nil, err
		}
	}
	switch len(bad) {
	case 0:
		return map[string][]string{"ids": ids}, nil
	case 1:
		return nil, Wrong{http.StatusConflict, "Nothing was sent, because one of them cannot be saved.", bad}
	}
	return nil, Wrong{http.StatusConflict, fmt.Sprintf("Nothing was sent, because %d of them cannot be saved.", len(bad)), bad}
}

// checkThread says what is to be saved for a new comment or note. It only reads.
func (s *Server) checkThread(ctx context.Context, d newThread, who asker) (write, error) {
	out, none := write{}, write{}
	out.Kind, out.Draft = comments.Comment, draft(d.Text, d.Ask, who)
	if d.Kind == comments.Note {
		out.Kind = comments.Note
	} else if out.Draft.Text == "" { // a note without text is a bookmark
		return none, nothing
	}
	if err := s.file(d.Path, d.At, who); err != nil {
		return none, err
	}
	at := comments.Place{Path: d.Path, Sel: cut(strings.TrimSpace(d.Sel), 2000), Commit: d.At}
	if at.Commit == "" {
		at.Commit = s.repo.Head()
	}
	if d.Nth != nil {
		if at.Sel == "" || !d.Nth.Valid() {
			return none, wrong(http.StatusBadRequest, "There is no such place of these words.")
		}
		at.Nth = d.Nth
	}
	thing, err := s.find(ctx, d.URL)
	if err != nil {
		return none, err
	}
	var on subject
	switch {
	case d.Path != "":
		on = s.subject(d.Path, d.At)
	case thing != nil: // its title is the one we know, and not one that was sent
		at.URL, at.Title, on = thing.Address, thing.Title, s.thingSubject(thing)
	case out.Kind == comments.Note && d.URL != "":
		if !ourPage.MatchString(d.URL) {
			return none, wrong(http.StatusBadRequest, "This is not a page of ours.")
		}
		at.URL, at.Title = cut(d.URL, 500), cut(d.Title, 200)
	case d.URL != "":
		return none, wrong(http.StatusNotFound, "There is nothing to comment on at this address.")
	}
	if d.Line != nil && on.lines != nil {
		at.Lines = on.lines()
		if d.End == nil || *d.Line < 1 || *d.End-*d.Line+1 != len(d.Quote) {
			return none, wrong(http.StatusBadRequest, "There are no such lines.")
		}
		// somebody may have written above them since the page has looked
		if at.Line = comments.Nearest(at.Lines, d.Quote, *d.Line); at.Line == 0 {
			return none, wrong(http.StatusConflict,
				"These lines changed while you were writing. Select them again; your text is kept.")
		}
		at.End = at.Line + len(d.Quote) - 1
	}
	var seen []byte // read once: the hash and the cutout have to be of the same picture
	if on.picture != nil {
		b, err := on.picture()
		if err != nil {
			return none, errors.Wrap(err, "read a picture")
		}
		seen, at.Seen = b, picture.Hash(b)
	}
	if d.Area != nil {
		if seen == nil || !d.Area.Valid() {
			return none, wrong(http.StatusBadRequest, "There is no such place in a picture.")
		}
		at.Area = d.Area
		out.after = func(thread string) { s.cutOut(thread, seen, *d.Area) }
	}
	out.At = at
	return out, nil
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

var (
	noComment = wrong(http.StatusNotFound, "There is no such comment.")
	notYours  = wrong(http.StatusConflict, "It is not yours, or has been answered.")
)

// checkOn says what is to be saved for an answer, or for another text of a message. ts are the
// threads that this person may see.
func checkOn(ts []thread, id, act string, d onThread, who asker) (comments.Write, error) {
	w := comments.Write{Thread: id, Draft: draft(d.Text, d.Ask, who)}
	i := slices.IndexFunc(ts, func(t thread) bool { return t.ID == id })
	switch {
	case i < 0:
		return w, noComment
	case ts[i].Kind != comments.Comment || w.Draft.Text == "":
		return w, nothing
	case act == "message":
		return w, nil
	case act == "edit" && d.ID != nil && *d.ID != 0:
		w.Message = *d.ID
		return w, nil
	}
	return w, nothing
}

func (s *Server) postOnThread(r *http.Request, who asker) (any, error) {
	var d struct {
		onThread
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
		return nil, noComment
	}
	value := d.Value == nil || *d.Value
	switch {
	case ts[i].Kind == comments.Note && act == "edit":
		err = s.store.EditNote(ctx, id, strings.TrimSpace(d.Text))
	case ts[i].Kind == comments.Note && act == "delete":
		err = s.store.DeleteNote(ctx, id)
	case ts[i].Kind == comments.Note:
		err = nothing
	case act == "withdraw" && d.ID != nil:
		var done bool
		if done, err = s.store.Withdraw(ctx, id, *d.ID, who.id, value); err == nil && !done {
			err = notYours
		}
	case act == "resolve":
		err = s.store.Resolve(ctx, id, value)
	default:
		var w comments.Write
		if w, err = checkOn(ts, id, act, d.onThread, who); err == nil {
			_, err = s.store.SaveAll(ctx, []comments.Write{w})
		}
		if errors.As(err, &comments.Refused{}) {
			err = notYours
		}
	}
	if err != nil {
		return nil, err
	}
	return ok{true}, nil
}

// ---- people

var windowForm = regexp.MustCompile(`^[0-9a-f]{8}$`)

var again = wrong(http.StatusBadRequest, "Load the page again first.")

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
		return nil, wrong(http.StatusTooManyRequests, "Too many people are here.")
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
		return nil, wrong(http.StatusBadRequest, "A name needs at least one letter.")
	case slices.Contains([]string{"llm", "you"}, strings.ToLower(name)):
		return nil, wrong(http.StatusBadRequest, "This name would be mistaken for somebody else.")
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
