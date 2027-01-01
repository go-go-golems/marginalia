package script

import (
	"context"
	"slices"
	"time"

	"github.com/pkg/errors"
)

// Search is what the script says about finding things of one kind.
type Search struct {
	Name    string `json:"name"`
	At      string `json:"at"`      // the line where it stands
	Entries []any  `json:"entries"` // of a kind of its own
	Answer  string `json:"answer"`  // the function for what is typed, or ""
	Start   bool   `json:"start"`   // it is shown before anything is typed
}

// Own says whether it is a kind that Marginalia does not have.
func (x Search) Own() bool { return len(x.Entries) > 0 || x.Answer != "" }

// Weight is what the rules say about one thing that is found.
type Weight struct {
	Rank  float64  `json:"rank"`
	Words []string `json:"words"`
}

// Found is a line of a kind of its own. It has an address, or a text to copy.
type Found struct {
	Line
	Copy   string `json:"copy"`
	Beside string `json:"beside"` // a second address
	Weight
}

// Place is a page, and Hash a commit, as a rule for searching gets them.
type Place struct {
	To    string `json:"to"`
	Title string `json:"title"`
	Side  string `json:"side"` // the folders above it
}

type Hash struct {
	ID      string `json:"id"`
	Subject string `json:"subject"`
	Date    string `json:"date"`
}

// Searches gives the rules, in the order of the script, and a number that is another one each time that
// their answers can be others.
func (s *Script) Searches(ctx context.Context) ([]Search, int) {
	defer s.lock(ctx)()
	_ = s.fresh(ctx) // who asks for an answer hears of it
	return s.rules.Searches, s.round
}

// Weigh asks what the script says about things of a kind that Marginalia has. They are paths for
// ticket, text, passage and file, and else what a rule gets. It gives nil for what is left out.
// Without typed, it is computed once after a change, and may take longer.
func (s *Script) Weigh(ctx context.Context, kind string, things []any, typed bool) ([]*Weight, error) {
	defer s.lock(ctx)()
	out := []*Weight{}
	err := s.find(ctx, kind, typed, "weigh", func(q map[string]any) {
		q["things"] = s.things(kind, things)
	}, &out)
	if err == nil && len(out) != len(things) {
		err = errors.Errorf("search %q has %d answers for %d things", kind, len(out), len(things))
	}
	return out, err
}

// Lines gives those of a kind of its own, without what it answers to a typed text.
func (s *Script) Lines(ctx context.Context, kind string) ([]Found, error) {
	defer s.lock(ctx)()
	out := []Found{}
	err := s.find(ctx, kind, false, "lines", func(map[string]any) {}, &out)
	return onlySafe(out), err
}

// Typed gives the lines with which a kind of its own answers a typed text.
func (s *Script) Typed(ctx context.Context, kind, typed string) ([]Found, error) {
	defer s.lock(ctx)()
	out := []Found{}
	err := s.find(ctx, kind, true, "typed", func(q map[string]any) { q["typed"] = typed }, &out)
	return onlySafe(out), err
}

// find asks the rule for one kind. One that took too long for a typed letter is not asked for the
// next ones: each of them would wait as long.
func (s *Script) find(ctx context.Context, kind string, typed bool, what string, more func(map[string]any), out any) error {
	err := s.fresh(ctx)
	n := slices.IndexFunc(s.rules.Searches, func(x Search) bool { return x.Name == kind })
	if n < 0 || err != nil {
		return errors.Wrapf(err, "search %q", kind)
	}
	d := limit
	if typed {
		d = brief
		if err := s.made.slow[kind]; err != nil {
			return err
		}
	}
	q := map[string]any{"n": n, "today": time.Now().Format(time.DateOnly)}
	more(q)
	if err = s.rules.ask(ctx, d, what, q, out); err == nil {
		return nil
	}
	s.tired(err)
	took := errors.As(err, new(slow))
	err = errors.Errorf("search %q: %s", kind, err)
	log.Warn().Err(err).Msg("this rule for searching does not count")
	if took && typed {
		if s.made.slow == nil {
			s.made.slow = map[string]error{}
		}
		s.made.slow[kind] = err
	}
	return err
}

func (s *Script) things(kind string, of []any) []any {
	out := slices.Clone(of)
	switch kind {
	case "text", "passage":
		all, owner := map[string]text{}, owners(s.project.Work())
		for _, some := range worldOf(s.project.Work()).Texts {
			for _, t := range some {
				if _, ok := all[t.Path]; !ok {
					all[t.Path] = t
				}
			}
		}
		for i, p := range of {
			t, ok := all[p.(string)]
			if !ok {
				t = loose(s.project, p.(string), owner)
			}
			out[i] = t
		}
	case "file":
		owner := owners(s.project.Work())
		for i, p := range of {
			out[i] = fileOf(s.project, p.(string), owner)
		}
	}
	return out
}

// onlySafe leaves out a line with an address that is something else, as safe does for blocks.
func onlySafe(all []Found) []Found {
	out := []Found{}
	for _, x := range all {
		if x.Copy == "" && !address.MatchString(x.To) {
			continue
		}
		if x.Beside != "" && !address.MatchString(x.Beside) {
			x.Beside = ""
		}
		out = append(out, x)
	}
	return out
}
