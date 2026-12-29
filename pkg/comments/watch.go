package comments

import (
	"encoding/json"
	"os"
	"path/filepath"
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
