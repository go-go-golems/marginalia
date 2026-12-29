// Package presence knows who is reading at this moment, and where. Only in memory:
// it is worth nothing after a restart.
package presence

import (
	"sort"
	"sync"
	"time"

	"github.com/go-go-golems/marginalia/pkg/comments"
)

const (
	gone = 15 * time.Second // without a message for so long, a window is forgotten
	most = 64               // windows
)

// A Spot is a line and a number of characters in it.
type Spot [2]int

func (s *Spot) ok() bool {
	return s != nil && s[0] >= 0 && s[1] >= 0 && s[0] < 1_000_000 && s[1] < 1_000_000
}

// A Place is what others see of a window. Without a path, somebody is on a page that
// is no file.
type Place struct {
	comments.Person
	Window string `json:"window"`
	Path   string `json:"path"`
	At     string `json:"at"`
	Point  *Spot  `json:"point"`
	From   *Spot  `json:"from"`
	To     *Spot  `json:"to"`

	when time.Time
}

type key struct{ person, window string }

type Presence struct {
	mu      sync.Mutex
	windows map[key]Place
	changed chan struct{} // closed when somebody has moved
	now     func() time.Time
}

func New() *Presence {
	return &Presence{windows: map[key]Place{}, changed: make(chan struct{}), now: time.Now}
}

func (p *Presence) tell() {
	close(p.changed)
	p.changed = make(chan struct{})
}

// Put says where a window is. False: there are too many windows.
func (p *Presence) Put(at Place) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	k := key{at.ID, at.Window}
	if _, ok := p.windows[k]; !ok && len(p.windows) >= most {
		return false
	}
	if !at.Point.ok() {
		at.Point = nil
	}
	if !at.From.ok() || !at.To.ok() {
		at.From, at.To = nil, nil
	}
	at.when = p.now()
	p.windows[k] = at
	p.tell()
	return true
}

func (p *Presence) Drop(person, window string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.windows[key{person, window}]; ok {
		delete(p.windows, key{person, window})
		p.tell()
	}
}

func (p *Presence) Rename(who comments.Person) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for k, w := range p.windows {
		if k.person == who.ID {
			w.Person = who
			p.windows[k] = w
		}
	}
	p.tell()
}

// Others gives what everybody else is doing, and a channel that is closed when that
// may have changed.
func (p *Presence) Others(who string) ([]Place, <-chan struct{}) {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := []Place{}
	for k, w := range p.windows {
		if p.now().Sub(w.when) > gone {
			delete(p.windows, k)
		} else if k.person != who {
			w.when = time.Time{} // two equal places are equal
			out = append(out, w)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID != out[j].ID {
			return out[i].ID < out[j].ID
		}
		return out[i].Window < out[j].Window
	})
	return out, p.changed
}
