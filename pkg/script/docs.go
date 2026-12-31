package script

import (
	"context"
	"time"
)

// Docs are the names of what has an explanation for the readers: tickets, or "page
// Security", "param Security/many", "collection Labs", "link ticket", "view Diary".
func (s *Script) Docs(ctx context.Context) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.renew(ctx)
	out := []string{}
	for _, d := range s.rules.Docs {
		out = append(out, d.Of)
	}
	return out
}

// Doc asks for one explanation. It is nil if there is none with this name.
func (s *Script) Doc(ctx context.Context, of string) ([]Block, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.fresh(ctx); err != nil {
		return nil, err
	}
	var out []Block
	err := s.rules.ask(ctx, brief, "doc", map[string]any{"of": of, "today": time.Now().Format(time.DateOnly)}, &out)
	safe(out)
	return out, err
}
