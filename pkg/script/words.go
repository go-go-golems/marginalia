package script

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/links"
	"github.com/pkg/errors"
)

// Links says where words of a text lead. A script gives the pattern, and Go searches with
// it, because its search always ends in time. The page never sees the pattern: it gets the
// spellings that were found, and looks for them in the text.
type Links struct {
	To       map[string]Link   // by spelling
	Nowhere  map[string]string // spellings that must lead somewhere and do not: by which rule
	Problems []string          // one for each rule with a mistake
}

type Link struct {
	To   string `json:"to"`
	Hint string `json:"hint,omitempty"`
	Rule string `json:"rule"` // which has made it
}

type linkRule struct {
	Name  string `json:"name"`
	At    string `json:"at"`
	Match struct {
		Text   string `json:"text"` // exactly this, or
		Source string `json:"source"`
		Flags  string `json:"flags"`
	} `json:"match"`
	Must    bool            `json:"must"`
	Within  config.Patterns `json:"within"`
	pattern *regexp.Regexp
}

type asked struct {
	rule     int
	spelling string
}

type answered struct {
	Link
	Problem string `json:"problem"`
}

var (
	behind  = regexp.MustCompile(`\(\?<[=!]`)
	ahead   = regexp.MustCompile(`\(\?[=!]`)
	repeats = regexp.MustCompile(`\\[1-9k]`)
	letter  = regexp.MustCompile(`\\u\{?([0-9A-Fa-f]{4,6})\}?`)
)

func (l *linkRule) written() string {
	if l.Match.Text != "" {
		return l.Match.Text
	}
	return "/" + l.Match.Source + "/" + l.Match.Flags
}

// prepare makes a pattern of Go from that of JavaScript.
func (l *linkRule) prepare() error {
	if l.Match.Text != "" {
		l.pattern = regexp.MustCompile(regexp.QuoteMeta(l.Match.Text))
		return nil
	}
	source, written := l.Match.Source, l.written()
	flags := strings.ReplaceAll(l.Match.Flags, "g", "") // all of them are searched anyway
	if other := strings.Trim(flags, "ims"); other != "" {
		return errors.Errorf("%s has the flag %q. A pattern can have g, i, m and s here", written, other)
	}
	switch {
	case behind.MatchString(source):
		return errors.Errorf("%s looks at what stands before it, with (?<=…) or (?<!…). That is not possible here: "+
			"let the pattern match all of it, and take a part with ( ) and m[1]", written)
	case ahead.MatchString(source):
		return errors.Errorf("%s looks at what stands behind it, with (?=…) or (?!…). That is not possible here: "+
			"let the pattern match more, or give nothing in to()", written)
	case repeats.MatchString(source):
		return errors.Errorf(`%s repeats a part of itself, such as \1. That is not possible here`, written)
	}
	source = letter.ReplaceAllString(source, `\x{$1}`)
	if flags != "" {
		source = "(?" + flags + ")" + source
	}
	p, err := regexp.Compile(source)
	if err != nil {
		return errors.Errorf("%s is no pattern: %s", written, strings.TrimPrefix(err.Error(), "error parsing regexp: "))
	}
	if p.MatchString("") {
		return errors.Errorf("%s fits an empty text, too", written)
	}
	l.pattern = p
	return nil
}

type question struct {
	N      int               `json:"n"`
	M      []*string         `json:"m"`
	Groups map[string]string `json:"groups"`
	key    asked
}

// questions are the spellings in a text that nobody has asked for yet, and found all
// spellings, by rule.
func (s *Script) questions(file, text string) ([]question, [][]string) {
	out, found, asking := []question{}, make([][]string, len(s.rules.Links)), map[asked]bool{}
	for i, l := range s.rules.Links {
		if len(l.Within) > 0 && l.Within.Place(file) < 0 {
			continue
		}
		for _, m := range l.pattern.FindAllStringSubmatchIndex(text, -1) {
			if !links.Whole(text, m[0], m[1]) {
				continue // the end of XGOJA-068 is not GOJA-068
			}
			k := asked{i, text[m[0]:m[1]]}
			if slices.Contains(found[i], k.spelling) {
				continue
			}
			found[i] = append(found[i], k.spelling)
			if _, ok := s.made.links[k]; ok || asking[k] {
				continue
			}
			asking[k] = true
			q := question{N: i, M: []*string{}, Groups: map[string]string{}, key: k}
			for g, name := range l.pattern.SubexpNames() {
				var part *string
				if m[2*g] >= 0 {
					p := text[m[2*g]:m[2*g+1]]
					part = &p
					if name != "" {
						q.Groups[name] = p
					}
				}
				q.M = append(q.M, part)
			}
			out = append(out, q)
		}
	}
	return out, found
}

// Links asks the rules for each spelling once after a change. file is where the text
// stands, or "" if it is no file.
func (s *Script) Links(ctx context.Context, file, text string) Links {
	out := Links{map[string]Link{}, map[string]string{}, []string{}}
	defer s.lock(ctx)()
	err := s.fresh(ctx)
	if len(s.rules.Links) == 0 {
		return out
	}
	if err == nil {
		err = s.made.noLinks
	}
	if err != nil {
		out.Problems = append(out.Problems, "links: "+err.Error())
		return out
	}
	ask, found := s.questions(file, text)
	if len(ask) > 0 {
		said := []answered{}
		if err := s.rules.ask(ctx, brief, "links", ask, &said); err != nil {
			s.made.noLinks = err
			s.tired(err)
			out.Problems = append(out.Problems, "links: "+err.Error())
			return out
		}
		if s.made.links == nil {
			s.made.links = map[asked]answered{}
		}
		for i, a := range said {
			if !address.MatchString(a.To) {
				a.To = ""
			}
			s.made.links[ask[i].key] = a
		}
	}
	for i, some := range found {
		for _, w := range some {
			a := s.made.links[asked{i, w}]
			if a.Problem != "" && !slices.Contains(out.Problems, a.Problem) {
				out.Problems = append(out.Problems, a.Problem)
			}
			if _, ok := out.To[w]; a.To != "" && !ok {
				out.To[w] = Link{a.To, a.Hint, s.rules.Links[i].Name}
			}
		}
	}
	for i, some := range found {
		for _, w := range some {
			if _, ok := out.To[w]; !ok && s.rules.Links[i].Must {
				out.Nowhere[w] = s.rules.Links[i].Name
			}
		}
	}
	return out
}

// Lost gives the words of a text that should lead somewhere by a link of the script and do
// not, each with the problem, for marginalia check. The second are mistakes in rules.
func (s *Script) Lost(ctx context.Context, file, text string) (map[string]string, []string) {
	own, out := s.Links(ctx, file, text), map[string]string{}
	for w, rule := range own.Nowhere {
		out[w] = fmt.Sprintf("the link %q leads nowhere", rule)
	}
	return out, own.Problems
}
