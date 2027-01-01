package search

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/fulltext"
)

// An answer waits so long for texts that are new. Then it does without them, and says so.
const moment = 300 * time.Millisecond

// texts is the index for words inside of texts. It is made right beside the answers: the first time
// takes some seconds in a large repository.
type texts struct {
	mu       sync.Mutex
	index    *fulltext.Index
	last     *reading
	complete bool // answers wait until it is right
	closed   bool
}

// reading makes the index right for one state of the repository.
type reading struct {
	of   *made
	stop func()
	done chan struct{} // closed at its end
	err  error         // to be read after that
}

// Complete makes each answer wait until all texts were read. It is for programs.
func (s *Search) Complete() { s.texts.complete = true }

// Close ends what is done beside the answers. Later answers have nothing from inside of texts.
func (s *Search) Close() {
	x := &s.texts
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.closed = true; x.index == nil {
		return
	}
	if x.last != nil {
		x.last.stop()
		<-x.last.done
	}
	if err := x.index.Close(); err != nil {
		log.Warn().Err(err).Msg("the index of the texts did not end well")
	}
	x.index = nil
}

// folder is where the index lies, or "".
func (s *Search) folder() string {
	base, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	h := sha256.Sum256([]byte(s.config.Root))
	return filepath.Join(base, "marginalia", "texts", hex.EncodeToString(h[:])[:24])
}

// read gives the index, and whether it is right for m. It is nil if there can be none.
func (s *Search) read(ctx context.Context, m *made) (*fulltext.Index, bool, error) {
	x := &s.texts
	x.mu.Lock()
	if x.closed {
		x.mu.Unlock()
		return nil, true, nil
	}
	if x.index == nil {
		i, err := fulltext.Open(s.folder())
		if err != nil {
			log.Info().Err(err).Msg("the index of the texts is in memory")
		}
		if i == nil {
			x.mu.Unlock()
			return nil, true, err
		}
		x.index = i
	}
	if x.last == nil || x.last.of != m {
		if x.last != nil {
			x.last.stop()
		}
		own, stop := context.WithCancel(context.Background())
		x.last = &reading{of: m, stop: stop, done: make(chan struct{})}
		go func(index *fulltext.Index, r *reading) {
			defer close(r.done)
			at := time.Now()
			err := index.Update(own, s.all(m))
			if own.Err() != nil { // another one has begun, or the program ends
				return
			}
			if r.err = err; err != nil {
				log.Warn().Err(err).Msg("the index of the texts is not complete")
			} else if d := time.Since(at); d > moment {
				log.Info().Stringer("index", index).Dur("took", d).Msg("the texts were read")
			}
		}(x.index, x.last)
	}
	index, last, late := x.index, x.last, (<-chan time.Time)(nil)
	if !x.complete {
		late = time.After(moment)
	}
	x.mu.Unlock()
	select {
	case <-last.done:
		return index, true, last.err
	case <-late:
	case <-ctx.Done():
	}
	return index, false, nil
}

// all gives every text to the index, also those that a rule leaves out: the index depends only on
// the files.
func (s *Search) all(m *made) []fulltext.Text {
	out := make([]fulltext.Text, 0, len(m.paths))
	for _, p := range m.paths {
		d, _ := s.project.Document(p)
		out = append(out, fulltext.Text{Path: p, Stamp: s.repo.Stamp(p, ""), Title: clean.Replace(d.Title), Blocks: config.IsHTML(p), Low: func() string {
			_, low := s.project.Plain(p)
			return low
		}})
	}
	return out
}

// places gives the best place of each text that has all words in one of its sections, and fits. The second value
// says whether all texts were looked at.
func (s *Search) places(ctx context.Context, m *made, words []string, wants []fits) ([]entry, bool, error) {
	index, ready, err := s.read(ctx, m)
	if index == nil || err != nil {
		return nil, ready, err
	}
	var fits func(string) bool
	if len(m.texts) < len(m.paths) || len(wants) > 0 { // a rule leaves some out
		fits = func(p string) bool { return m.text[p] != nil && m.text[p].fits(wants) }
	}
	all, err := index.Find(ctx, words, fits)
	out := []entry{}
	for _, p := range all {
		if m.text[p.Path] == nil {
			continue
		}
		e := *m.text[p.Path]
		e.value, e.line = p.Value*e.rank, p.Line
		e.To += fmt.Sprintf("#L%d", e.line)
		out = append(out, e)
	}
	return out, ready, err
}

// quote adds the words that stand there.
func (s *Search) quote(e *entry, words []string) {
	all, _ := s.project.Plain(e.key)
	e.About = fulltext.Excerpt(all, e.line, words, config.IsHTML(e.key))
	if h := fulltext.Heading(all, e.line); h != "" && h != e.About {
		e.Side += " › " + h
	}
}
