package comments

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Two small files beside the comments tell the page what the LLM does: "watching"
// is touched while it waits for a comment, and doing.json has its tasks.

func (s *Store) beat() string  { return filepath.Join(s.Folder, "watching") }
func (s *Store) tasks() string { return filepath.Join(s.Folder, "doing.json") }

// Beat says that somebody waits for comments now.
func (s *Store) Beat() error { return os.WriteFile(s.beat(), nil, 0o600) }

func (s *Store) Watched() bool {
	f, err := os.Stat(s.beat())
	return err == nil && time.Since(f.ModTime()) < 6*time.Second
}

// SetDoing writes the tasks that the LLM works on, the present one first.
func (s *Store) SetDoing(tasks []string) error {
	b, err := json.Marshal(append([]string{}, tasks...))
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.tasks()+".new", b, 0o600); err != nil {
		return err
	}
	return os.Rename(s.tasks()+".new", s.tasks())
}

// Doing reads them. A list that nobody has changed for an hour counts for nothing:
// its writer may be gone.
func (s *Store) Doing() []string {
	out := []string{}
	f, err := os.Stat(s.tasks())
	if err != nil || time.Since(f.ModTime()) > time.Hour {
		return out
	}
	if b, err := os.ReadFile(s.tasks()); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

// Waiting gives the comments that ask the LLM and have no answer yet, the oldest first.
func (s *Store) Waiting(ctx context.Context) ([]Thread, error) {
	all, err := s.Threads(ctx, Comment)
	out := all[:0]
	for _, t := range all {
		if t.Waiting {
			out = append(out, t)
		}
	}
	return out, err
}

// Wait looks once a second until a comment waits, and says on the page that somebody does.
// fits can leave some out; nil: all of them count.
func (s *Store) Wait(ctx context.Context, fits func(*Thread) bool) ([]Thread, error) {
	for {
		ts, err := s.Waiting(ctx)
		if err != nil {
			return nil, err
		}
		if fits != nil {
			ts = slices.DeleteFunc(ts, func(t Thread) bool { return !fits(&t) })
		}
		if len(ts) > 0 {
			return ts, nil
		}
		if err := s.Beat(); err != nil {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
