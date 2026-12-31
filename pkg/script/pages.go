package script

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"time"
)

// brief is the limit for what is computed for each request.
const brief = 500 * time.Millisecond

// PageHead is a page as the bar shows it.
type PageHead struct {
	Title   string `json:"title"`
	Address string `json:"address"`
}

type Page struct {
	Title  string  `json:"title"`
	About  string  `json:"about"`
	Params []Param `json:"params"`
	Blocks []Block `json:"blocks"`
}

// Param is something that a reader can set. It has a range, or a choice, or neither: then
// it is yes or no.
type Param struct {
	Name   string          `json:"name"`
	Label  string          `json:"label"`
	Range  []float64       `json:"range,omitempty"` // from, to, step
	Choice []string        `json:"choice,omitempty"`
	Start  json.RawMessage `json:"start"`
	Value  json.RawMessage `json:"value"`
}

// Pages gives the own pages, in the order of the script.
func (s *Script) Pages(ctx context.Context) []PageHead {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.renew(ctx)
	out := []PageHead{}
	for _, p := range s.rules.Pages {
		out = append(out, PageHead{p.Name, p.Address})
	}
	return out
}

// Page computes a page anew for each request, with what the reader has set. It gives nil if
// there is none with this address.
func (s *Script) Page(ctx context.Context, address string, set url.Values) (*Page, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.fresh(ctx)
	n := slices.IndexFunc(s.rules.Pages, func(p pageRule) bool { return p.Address == address })
	if n < 0 {
		return nil, nil
	}
	values := map[string]string{}
	for k := range set {
		values[k] = set.Get(k)
	}
	out := &Page{}
	if err == nil {
		err = s.rules.ask(ctx, brief, "page", map[string]any{"n": n, "set": values, "today": time.Now().Format(time.DateOnly)}, out)
	}
	if err != nil {
		return nil, err
	}
	safe(out.Blocks)
	return out, nil
}

// Words are the texts of the page, for looking up what names in them mean.
func (p *Page) Words() string { return p.About + "\n" + Words(p.Blocks) }
