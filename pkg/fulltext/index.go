// Package fulltext finds the places in texts where some words stand together, with an index
// on the disk. The index depends on nothing but the files, and can be deleted at any time.
package fulltext

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/analysis"
	"github.com/blevesearch/bleve/v2/index/scorch"
	"github.com/blevesearch/bleve/v2/mapping"
	"github.com/blevesearch/bleve/v2/registry"
	"github.com/blevesearch/bleve/v2/search/query"
	"github.com/pkg/errors"
)

const (
	// It changes with what is in the index, or with how words are made. An older index is deleted.
	version = "1"
	most    = 2000                   // sections are looked at closely
	every   = 100000                 // of them, if not all texts count
	batch   = 1 << 20                // bytes are written at once
	patient = 300 * time.Millisecond // for an index that another program may have open
	known   = "texts"                // the key for what is in the index
)

// Text is a text that can be found.
type Text struct {
	Path, Stamp, Title string
	Low                func() string // what it says, in small letters. It is asked only if the stamp is new
	Blocks             bool          // each line is a paragraph of its own
}

// Place is the best one of a text. Value is between 0 and 1.
type Place struct {
	Path  string
	Line  int
	Value float64
}

// state says what the index has of a text.
type state struct {
	Stamp    string `json:"stamp"`
	Sections int    `json:"sections"`
}

// Index is that of one repository. Its methods can be called at the same time.
type Index struct {
	bleve bleve.Index

	writes sync.Mutex // one Update after the other
	mu     sync.Mutex // for what follows
	has    map[string]state
	texts  map[string]*text
}

type text struct {
	Text
	once     sync.Once
	low      string
	sections []section
}

func (t *text) read() {
	t.once.Do(func() {
		t.low = t.Low()
		t.sections = cut(t.low)
	})
}

// analyzer gives each word as it is written, and its stem.
type analyzer struct{}

func (analyzer) Analyze(in []byte) analysis.TokenStream {
	out, s, n := analysis.TokenStream{}, string(in), 0
	each(s, func(a, b int) {
		n++
		w := s[a:b]
		for i, term := range []string{w, stem(w)} {
			if i == 0 || term != w {
				out = append(out, &analysis.Token{Start: a, End: b, Term: []byte(term), Position: n, Type: analysis.AlphaNumeric})
			}
		}
	})
	return out
}

const ours = "marginalia"

func init() {
	if err := registry.RegisterAnalyzer(ours, func(map[string]any, *registry.Cache) (analysis.Analyzer, error) { return analyzer{}, nil }); err != nil {
		panic(err)
	}
}

// The parts of a section, and how much a word counts in each.
var parts = map[string]float64{"title": 3, "text": 1, "above": 0.5}

func described() mapping.IndexMapping {
	d := bleve.NewDocumentStaticMapping()
	for name := range parts {
		f := bleve.NewTextFieldMapping()
		f.Analyzer, f.Store, f.IncludeInAll, f.IncludeTermVectors, f.DocValues = ours, false, false, false, false
		d.AddFieldMappingsAt(name, f)
	}
	m := bleve.NewIndexMapping()
	m.DefaultAnalyzer, m.DefaultMapping = ours, d
	return m
}

// Open opens the index in this folder, or makes a new one. Without a folder, or if another program
// has it open, the index is in memory. Then the error says why, and the index can be used.
func Open(folder string) (*Index, error) {
	x := &Index{has: map[string]state{}, texts: map[string]*text{}}
	err := x.open(folder)
	if err == nil {
		return x, nil
	}
	if folder == "" {
		err = nil
	}
	b, wrong := bleve.NewMemOnly(described())
	if wrong != nil {
		return nil, errors.Wrap(wrong, "an index in memory")
	}
	x.bleve = b
	return x, err
}

func (x *Index) open(folder string) error {
	if folder == "" {
		return errors.New("no folder")
	}
	others, _ := filepath.Glob(filepath.Join(folder, "*"))
	for _, o := range others {
		if filepath.Base(o) != version {
			_ = os.RemoveAll(o)
		}
	}
	at, config := filepath.Join(folder, version), map[string]any{"bolt_timeout": patient.String()}
	b, err := bleve.OpenUsing(at, config)
	if err != nil && strings.Contains(err.Error(), "timeout") {
		return errors.New("another program has the index of the texts open")
	}
	if err == nil {
		var all []byte
		if all, err = b.GetInternal([]byte(known)); err == nil && all != nil {
			err = json.Unmarshal(all, &x.has)
		}
		if err != nil {
			_ = b.Close()
		}
	}
	if err != nil { // there is none, or it is broken
		if err := os.RemoveAll(at); err != nil {
			return errors.Wrap(err, "the index of the texts")
		}
		if err := os.MkdirAll(folder, 0o750); err != nil {
			return errors.Wrap(err, "the index of the texts")
		}
		x.has = map[string]state{}
		if b, err = bleve.NewUsing(at, described(), scorch.Name, scorch.Name, config); err != nil {
			return errors.Wrap(err, "the index of the texts")
		}
	}
	x.bleve = b
	return nil
}

func (x *Index) Close() error {
	x.writes.Lock()
	defer x.writes.Unlock()
	return errors.Wrap(x.bleve.Close(), "the index of the texts")
}

func id(path string, n int) string { return path + "#" + strconv.Itoa(n) }

// Update makes the index right for these texts, and forgets all others. It reads only those with
// another stamp. What is written before the context ends stays.
func (x *Index) Update(ctx context.Context, all []Text) error {
	x.writes.Lock()
	defer x.writes.Unlock()
	now := make(map[string]*text, len(all))
	x.mu.Lock()
	for _, t := range all {
		if was := x.texts[t.Path]; was != nil && was.Stamp == t.Stamp && was.Title == t.Title {
			now[t.Path] = was
			continue
		}
		now[t.Path] = &text{Text: t}
	}
	x.texts = now
	has := make(map[string]state, len(x.has))
	for p, s := range x.has {
		has[p] = s
	}
	x.mu.Unlock()

	b, size := x.bleve.NewBatch(), 0
	write := func() error {
		if b.Size() == 0 {
			return nil
		}
		list, err := json.Marshal(has)
		if err != nil {
			return errors.Wrap(err, "the index of the texts")
		}
		b.SetInternal([]byte(known), list)
		if err := x.bleve.Batch(b); err != nil {
			return errors.Wrap(err, "the index of the texts")
		}
		x.mu.Lock()
		x.has = make(map[string]state, len(has))
		for p, s := range has {
			x.has[p] = s
		}
		x.mu.Unlock()
		b, size = x.bleve.NewBatch(), 0
		return nil
	}
	for p, s := range has {
		if now[p] == nil {
			for n := range s.Sections {
				b.Delete(id(p, n))
			}
			delete(has, p)
		}
	}
	for _, t := range all {
		was := has[t.Path]
		if was.Stamp == t.Stamp {
			continue
		}
		if err := ctx.Err(); err != nil {
			_ = write()
			return err
		}
		c := now[t.Path]
		c.read()
		for n, s := range c.sections {
			words := c.low[s.from:s.to]
			if s.title != "" { // the heading counts as the title only
				words = words[end(words, 0):]
			}
			if err := b.Index(id(t.Path, n), map[string]any{"title": s.title, "text": words, "above": c.above(s)}); err != nil {
				return errors.Wrap(err, t.Path)
			}
		}
		for n := len(c.sections); n < was.Sections; n++ {
			b.Delete(id(t.Path, n))
		}
		has[t.Path] = state{t.Stamp, len(c.sections)}
		if size += len(c.low); size > batch {
			if err := write(); err != nil {
				return err
			}
		}
	}
	return write()
}

func (t *text) above(s section) string {
	title := strings.ToLower(t.Title)
	if title == s.title || strings.HasPrefix(s.above, title) {
		title = ""
	}
	return strings.TrimSpace(title + "\n" + s.above)
}

// Find gives the best place of each text that has all these words, in small letters, in one of its
// sections. Some of them can be in the headings above it. fits says which texts count; nil: all.
func (x *Index) Find(ctx context.Context, words []string, fits func(path string) bool) ([]Place, error) {
	some := typedOf(words[:min(len(words), 32)])
	q := asked(some)
	if q == nil {
		return []Place{}, nil
	}
	size := most
	if fits != nil {
		size = every
	}
	r, err := x.bleve.SearchInContext(ctx, bleve.NewSearchRequestOptions(q, size, 0, false))
	if err != nil {
		return nil, errors.Wrap(err, "words in the texts")
	}
	x.mu.Lock()
	texts := x.texts
	x.mu.Unlock()
	best, looked := map[string]Place{}, 0
	for _, h := range r.Hits {
		i := strings.LastIndexByte(h.ID, '#')
		p := h.ID[:i]
		t := texts[p]
		if t == nil || fits != nil && !fits(p) {
			continue
		}
		if looked++; looked > most {
			break
		}
		t.read()
		n, err := strconv.Atoi(h.ID[i+1:])
		if err != nil || n >= len(t.sections) { // it is being read again
			continue
		}
		s := t.sections[n]
		line, value := place(t.low[s.from:s.to], t.above(s), s.title != "", some, t.Blocks)
		if value == 0 {
			continue
		}
		// of two that are as good, the one that Bleve finds better
		if value += 0.01 * h.Score / r.MaxScore; value > best[p].Value {
			best[p] = Place{p, s.line + line, value}
		}
	}
	out := make([]Place, 0, len(best))
	for _, p := range best {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Place) int { return cmp.Or(cmp.Compare(b.Value, a.Value), cmp.Compare(a.Path, b.Path)) })
	return out, nil
}

// asked is the question to Bleve: all words that are not too short. It is nil if there are none.
func asked(words []typed) query.Query {
	all := []query.Query{}
	for _, t := range words {
		for _, w := range t.parts {
			if first, _ := utf8.DecodeRuneInString(w); len(w) < tiny && !alone(first) {
				continue
			}
			some := []query.Query{}
			for name, counts := range parts {
				begins := bleve.NewPrefixQuery(w)
				begins.SetField(name)
				begins.SetBoost(counts)
				some = append(some, begins)
				if t.stem != "" {
					same := bleve.NewTermQuery(t.stem)
					same.SetField(name)
					same.SetBoost(counts)
					some = append(some, same)
				}
			}
			all = append(all, bleve.NewDisjunctionQuery(some...))
		}
	}
	if len(all) == 0 {
		return nil
	}
	return bleve.NewConjunctionQuery(all...)
}

// String says how much there is.
func (x *Index) String() string {
	x.mu.Lock()
	defer x.mu.Unlock()
	n := 0
	for _, s := range x.has {
		n += s.Sections
	}
	return fmt.Sprintf("%d sections of %d texts", n, len(x.has))
}
