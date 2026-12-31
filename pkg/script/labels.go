package script

import (
	"context"
	"path"

	"github.com/bmatcuk/doublestar/v4"
)

// Labels are other names for files in the list at the left.
type Labels struct {
	Names    map[string]Label `json:"names"`    // by path
	Problems []string         `json:"problems"` // one for each rule with a mistake
}

type Label struct {
	Label string `json:"label,omitempty"`
	Side  string `json:"side,omitempty"` // in small letters at the right
}

// Labels asks the first rule that fits a file. They are computed once after a change.
func (s *Script) Labels(ctx context.Context) Labels {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.fresh(ctx)
	if err == nil && s.made.labels != nil {
		return *s.made.labels
	}
	out := &Labels{}
	if err == nil && len(s.rules.Sidebar) > 0 {
		err = s.rules.ask(ctx, limit, "labels", s.named(), out)
	}
	if err != nil {
		log.Warn().Err(err).Msg("the list of files has no names of its own")
		out.Problems = []string{"sidebar: " + err.Error()}
		s.tired(err)
	}
	if out.Names == nil {
		out.Names = map[string]Label{}
	}
	if out.Problems == nil {
		out.Problems = []string{}
	}
	s.made.labels = out
	return *out
}

type named struct {
	Rule int `json:"rule"`
	file
}

func (s *Script) named() []named {
	out, owner := []named{}, owners(s.project.Work())
	for _, p := range s.repo.Files("") {
		for i, r := range s.rules.Sidebar {
			if ok, _ := doublestar.Match(r.Files, p); !ok {
				continue
			}
			x := file{Path: p, Name: path.Base(p), Front: map[string]any{}, Ticket: owner(p)}
			if d, ok := s.project.Document(p); ok {
				x.Title, x.Front = d.Title, d.Front
			}
			out = append(out, named{i, x})
			break
		}
	}
	return out
}
