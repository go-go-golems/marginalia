// Package studio reads what an art direction studio has done: its works with their
// rounds, pictures and papers. A program of the project writes all that, the desk, and
// it may do so while we read. Nothing here ever writes, and nothing starts a program.
package studio

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/pkg/errors"
	_ "modernc.org/sqlite" // the driver
)

// A Studio is a folder with studio.db and gallery/. It may be missing: the first artist
// makes it.
type Studio struct {
	Folder string

	mu    sync.Mutex
	kept  *All
	stamp string
}

func Open(folder string) *Studio { return &Studio{Folder: folder} }

func (s *Studio) file() string { return filepath.Join(s.Folder, "studio.db") }

// Stamp changes when somebody has written into the database. Their changes are first in
// studio.db-wal. To read creates that file as well, empty, and touches studio.db-shm:
// what we do ourselves must not be news.
func (s *Studio) Stamp() string {
	out := ""
	for _, end := range []string{"", "-wal"} {
		if i, err := os.Stat(s.file() + end); err == nil && i.Size() > 0 {
			out += fmt.Sprintf("%d.%d ", i.Size(), i.ModTime().UnixNano())
		} else {
			out += "none "
		}
	}
	return out
}

// written is the time of the last change, or zero.
func (s *Studio) written() time.Time {
	var last time.Time
	for _, end := range []string{"", "-wal"} {
		if i, err := os.Stat(s.file() + end); err == nil && i.Size() > 0 && i.ModTime().After(last) {
			last = i.ModTime()
		}
	}
	return last
}

// Now gives everything as it is. The result is kept until the stamp changes, and nobody
// may change it.
func (s *Studio) Now(ctx context.Context) (*All, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	stamp := s.Stamp() // before reading: what changes meanwhile is news again
	if s.kept != nil && s.stamp == stamp {
		return s.kept, nil
	}
	a, err := s.read(ctx)
	if err != nil {
		return nil, errors.Wrap(err, s.file())
	}
	s.kept, s.stamp = a, stamp
	return a, nil
}

// read opens the file anew each time, because the desk can put another one in its place.
func (s *Studio) read(ctx context.Context) (*All, error) {
	if _, err := os.Stat(s.file()); err != nil {
		if os.IsNotExist(err) {
			err = nil
		}
		return &All{}, err
	}
	q := url.Values{"mode": {"ro"}, "_pragma": {"busy_timeout(3000)"}}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: s.file()}).EscapedPath()+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	defer func() { _ = db.Close() }()
	tx, err := db.BeginTx(ctx, nil) // one transaction sees one state
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	a := &All{}
	if err := a.load(ctx, tx); err != nil {
		return nil, err
	}
	if a.There {
		a.Written = s.written().UnixMilli()
	}
	return a, nil
}

// Picture opens a file of the gallery. The path cannot lead out of it.
func (s *Studio) Picture(name string) (*os.File, error) {
	return os.OpenInRoot(filepath.Join(s.Folder, "gallery"), filepath.FromSlash(name))
}

// Bytes reads a file of the gallery.
func (s *Studio) Bytes(name string) ([]byte, error) {
	f, err := s.Picture(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(f)
}

// Place is where a file of the gallery is on the disk.
func (s *Studio) Place(name string) string {
	return filepath.Join(s.Folder, "gallery", filepath.FromSlash(name))
}
