package server

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/htmltext"
	"github.com/go-go-golems/marginalia/pkg/links"
	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/go-go-golems/marginalia/pkg/script"
)

const (
	cardLines  = 20  // of a file, at most
	cardLetter = 600 // of a section or a comment; it ends with the paragraph
)

// cardAnswer is what appears when the pointer rests on a link. A block of the kind "own" is
// for a symbol or a word, about which the page knows how to show more than blocks can.
type cardAnswer struct {
	Path    string                 `json:"path,omitempty"` // relative links lead from here
	Blocks  []script.Block         `json:"blocks"`
	Meaning map[string]names.Brief `json:"meaning"`
	Own     map[string]script.Link `json:"own"`
}

// getCard: kind and id say what the link leads to (of a ticket, its ID or its index.md), place is what stands behind the #, and
// from is the text with the link. facet is the kind of reader, if one is chosen. If a rule of the script has made it: rule, word and to.
// The kind "doc" is for a part of the script itself, such as "page Security".
func (s *Server) getCard(r *http.Request, _ asker) (any, error) {
	q := r.URL.Query()
	if q.Get("kind") == "doc" {
		b := s.explained(r.Context(), q.Get("id"))
		if len(b) == 0 {
			return nil, Wrong{http.StatusNotFound, "There is no explanation."}
		}
		return s.withMeaning(r.Context(), "", b), nil
	}
	l := script.Rest{Kind: q.Get("kind"), From: q.Get("from"), Rule: q.Get("rule"), Word: q.Get("word"), To: q.Get("to")}
	own, base, err := s.ownCard(&l, q.Get("id"), q.Get("place"), q.Get("at"), q.Get("facet"))
	if err != nil {
		return nil, err
	}
	blocks := own
	if s.script != nil {
		of, err := s.script.Card(r.Context(), l)
		switch {
		case err != nil:
			blocks = append([]script.Block{{Kind: "mistake", Text: err.Error()}}, own...)
		case of != nil:
			blocks = []script.Block{}
			for _, b := range of {
				if b.Kind == "own" {
					blocks = append(blocks, own...)
				} else {
					blocks = append(blocks, b)
				}
			}
		}
	}
	if l.Rule != "" {
		blocks = append(blocks, s.explained(r.Context(), "link "+l.Rule)...)
	}
	return s.withMeaning(r.Context(), base, blocks), nil
}

func (s *Server) withMeaning(ctx context.Context, base string, blocks []script.Block) cardAnswer {
	words := script.Words(blocks)
	meaning, _ := s.meaning(ctx, s.names.Of(""), words)
	return cardAnswer{base, blocks, meaning, s.own(ctx, base, words).To}
}

// explained is what the script says about one of its parts, or why it cannot.
func (s *Server) explained(ctx context.Context, of string) []script.Block {
	if s.script == nil {
		return nil
	}
	b, err := s.script.Doc(ctx, of)
	if err != nil {
		return []script.Block{{Kind: "mistake", Text: err.Error()}}
	}
	return b
}

// ownCard says what Marginalia itself shows, and completes l for the script.
func (s *Server) ownCard(l *script.Rest, id, place, at, facet string) ([]script.Block, string, error) {
	none := Wrong{http.StatusNotFound, "There is no such thing."}
	switch l.Kind {
	case "":
		return []script.Block{}, "", nil
	case "symbol":
		d := s.detail(id, at)
		if d == nil {
			return nil, "", none
		}
		x := script.Symbol{ID: d.ID, Name: d.Name, Kind: d.Kind, Path: d.Path, Line: d.Line}
		if len(d.Comments) > 0 {
			x.About, _ = d.Comments[0][0].(string)
		}
		l.Thing = x
		return []script.Block{{Kind: "own"}}, "", nil
	case "word":
		e, ok := s.glossary[id]
		if !ok {
			return nil, "", none
		}
		l.Thing = script.Word{Word: id, About: e.About, URL: e.URL, From: e.From}
		return []script.Block{{Kind: "own"}}, "", nil
	case "commit":
		c := s.repo.Commit(id)
		if c == nil {
			return nil, "", none
		}
		date, _, _ := strings.Cut(c.When, " ")
		l.Thing = script.Commit{ID: c.ID, Subject: c.Subject, Date: date, About: c.Body, Files: len(c.Files)}
		return []script.Block{title(c.Subject), facts("Commit", c.ID, "Date", date, "Files", strconv.Itoa(len(c.Files)))}, "", nil
	case "ticket":
		all := s.project.Work().Tickets
		// An ID can belong to several tickets, and its page shows the first one. The list of
		// files names the index.md.
		i := slices.IndexFunc(all, func(t project.Ticket) bool { return t.ID == id || t.Index == id })
		if i < 0 {
			return nil, "", none
		}
		t, done := all[i], 0
		page := "/ticket/" + url.PathEscape(t.ID)
		if all[slices.IndexFunc(all, func(x project.Ticket) bool { return x.ID == t.ID })].Index != t.Index {
			page = "/doc/" + (&url.URL{Path: t.Index}).EscapedPath()
		}
		l.Path = t.Index
		for _, x := range t.Tasks {
			if x.Done {
				done++
			}
		}
		tasks := ""
		if len(t.Tasks) > 0 {
			tasks = fmt.Sprintf("%d of %d done", done, len(t.Tasks))
		}
		return []script.Block{title(t.Title), text(t.About), facts("Ticket", "["+plain(t.ID)+"]("+page+")", "Status", t.Status, "Tasks", tasks)}, t.Index, nil
	case "text", "file":
		if !s.repo.Known(id, at) {
			return nil, "", none
		}
		l.Path = id
		if d, ok := s.project.Document(id); ok && at == "" && l.Kind == "text" {
			l.Lines = s.repo.Lines(id, "")
			return s.textCard(id, cmp.Or(d.Title, path.Base(id)), d.About, d.Words, place, facet), id, nil
		}
		l.Kind = "file"
		return s.fileCard(id, at, place), id, nil
	}
	return nil, "", Wrong{http.StatusBadRequest, "There is no such kind of card."}
}

func title(s string) script.Block { return script.Block{Kind: "text", Text: "**" + plain(s) + "**"} }
func text(s string) script.Block  { return script.Block{Kind: "text", Text: s} }

// plain keeps the words of a title from being Markdown.
var signs = regexp.MustCompile("[*`\\[\\]]")

func plain(s string) string { return signs.ReplaceAllString(s, "") }

// facts leaves out what is not known.
func facts(pairs ...string) script.Block {
	b := script.Block{Kind: "facts"}
	for p := range slices.Chunk(pairs, 2) {
		if x := [2]string(p); x[1] != "" {
			b.Facts = append(b.Facts, x)
		}
	}
	return b
}

// textCard is about the section or the figure at place, or about the whole text.
func (s *Server) textCard(p, name, about string, words int, place, facet string) []script.Block {
	switch {
	case place == "":
	case config.IsHTML(p):
		all := s.project.Blocks(p, strings.Join(s.repo.Lines(p, ""), "\n"))
		if at := htmltext.At(all, place, facet, cardLetter); at != nil {
			return []script.Block{{Kind: "part", Parts: at}, facts("In", plain(name))}
		}
	default:
		lines := s.repo.Lines(p, "")
		for _, x := range links.Sections(lines) {
			if links.Slug(x.Title) == place {
				return []script.Block{title(x.Title), text(beginning(lines[x.First:x.Last])), facts("In", plain(name))}
			}
		}
	}
	return []script.Block{title(name), text(about), facts("File", p, "Words", strconv.Itoa(words))}
}

// beginning gives whole paragraphs, and never a part of a block of code.
func beginning(lines []string) string {
	n, open := 0, false
	for i, l := range lines {
		if t := strings.TrimSpace(l); strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			open = !open
		} else if t == "" && !open && n >= cardLetter {
			return strings.Join(lines[:i], "\n")
		}
		n += len(l)
	}
	return strings.Join(lines, "\n")
}

var lineRange = regexp.MustCompile(`^L(\d+)(?:-L?(\d+))?$`)

// fileCard shows the lines that the link names, or the first comment of the file.
func (s *Server) fileCard(p, at, place string) []script.Block {
	if repo.Binary(p) {
		return []script.Block{title(p)}
	}
	lines := s.repo.Lines(p, at)
	if m := lineRange.FindStringSubmatch(place); m != nil {
		first, _ := strconv.Atoi(m[1])
		last, _ := strconv.Atoi(m[2])
		if m[2] == "" { // one line alone says little
			first, last = first-2, first+7
		}
		first = max(first, 1)
		last = min(last, first+cardLines-1, len(lines))
		if first <= last {
			return []script.Block{code(p, first, last, lines[first-1:last])}
		}
	}
	about := firstComment(lines)
	if about == "" {
		return []script.Block{title(p), facts("Lines", strconv.Itoa(len(lines)))}
	}
	return []script.Block{title(p), text(about), facts("Lines", strconv.Itoa(len(lines)))}
}

// code is drawn like code in a text that names its place.
func code(p string, first, last int, lines []string) script.Block {
	fence := "```"
	for strings.Contains(strings.Join(lines, "\n"), fence) {
		fence += "`"
	}
	language := strings.TrimPrefix(p[strings.LastIndex(p, "/")+1:], ".")
	if i := strings.LastIndex(language, "."); i >= 0 {
		language = language[i+1:]
	}
	return text(fmt.Sprintf("%s%s %s:%d-%d\n%s\n%s", fence, language, p, first, last, strings.Join(lines, "\n"), fence))
}

var (
	// lines that can stand above the comment that explains a file
	before = regexp.MustCompile(`^(\s*$|#!|//go:|// \+build|/[/*] eslint|# -\*-|package |#(include|pragma|ifndef|define)\b|<!DOCTYPE|['"]use )`)
	mark   = regexp.MustCompile(`^\s*(?://+!?|#+|--|;+)(?:\s(.*)|)$`)
	star   = regexp.MustCompile(`(?m)^[ \t]*\*+[ \t]?`)
	around = [][2]string{{"/*", "*/"}, {"<!--", "-->"}, {`"""`, `"""`}}
)

// firstComment is the one that explains a file. A comment below the first code explains
// that code, and does not count.
func firstComment(lines []string) string {
	i := slices.IndexFunc(lines, func(l string) bool { return !before.MatchString(l) })
	if i < 0 {
		return ""
	}
	for _, a := range around {
		if after, ok := strings.CutPrefix(strings.TrimSpace(lines[i]), a[0]); ok {
			all, _, _ := strings.Cut(after+"\n"+strings.Join(lines[i+1:], "\n"), a[1])
			return strings.TrimSpace(beginning(strings.Split(star.ReplaceAllString(all, ""), "\n")))
		}
	}
	out := []string{}
	for _, l := range lines[i:] {
		m := mark.FindStringSubmatch(l)
		if m == nil {
			break
		}
		out = append(out, m[1])
	}
	return strings.TrimSpace(beginning(out))
}
