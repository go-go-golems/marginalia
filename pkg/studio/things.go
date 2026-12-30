package studio

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The states of a work.
const (
	Director = "director" // no work: the pictures that the art director takes
	Works    = "works"    // the artist is at work
	Waits    = "waits"    // for a judgement
	Taken    = "taken"    // into the project
	Aside    = "aside"
)

var (
	ofRound = regexp.MustCompile(`^r\d+-(.+)$|^round\d+/(.+)$`)
	camera  = regexp.MustCompile(`^-?[\d.]+(?:_-?[\d.]+)+$`) // 2290_-90: a place, and where one looks
)

// view says what a picture shows, from its name: r12-2290_-90.jpg is 2290:-90, as a brief
// writes it. The same view of another round has the same name.
func view(name string) string {
	name = strings.TrimSuffix(name, path.Ext(name))
	if m := ofRound.FindStringSubmatch(name); m != nil {
		name = m[1] + m[2]
	}
	if camera.MatchString(name) {
		name = strings.ReplaceAll(name, "_", ":")
	}
	return name
}

// given is the name under which a paper mentions a picture that came with it. The desk
// makes evening/1798493724940-brief-1-was.jpg from tmp/brief/was.jpg.
func given(file, paper string) string {
	if _, name, ok := strings.Cut(path.Base(file), "-"+paper+"-"); ok {
		return name
	}
	return path.Base(file)
}

// Work gives one by its name, or nil.
func (a *All) Work(id string) *Work { return a.named[id] }

func (w *Work) Paper(id string) *Paper {
	if i := slices.IndexFunc(w.Papers, func(p *Paper) bool { return p.ID == id }); i >= 0 {
		return w.Papers[i]
	}
	return nil
}

func (r *Round) name() string {
	switch {
	case r.N != nil:
		return "round " + strconv.Itoa(*r.N)
	case strings.HasPrefix(r.Key, "loose-"):
		return "outside of the rounds"
	}
	return r.Key
}

// A Thing is something that a comment can be on.
type Thing struct {
	Address string // as we write it, whatever was asked
	Title   string // "The last sun on the bones: 2175, round 12"
	Work    *Work
	Round   *Round   // of a picture, or the words of a round
	Picture *Picture // only of a picture
	Paper   *Paper   // only of a paper
}

// Address is that of a thing, from its kind and its names.
func Address(kind string, names ...string) string {
	out := "/studio/" + kind
	for _, n := range names {
		out += "/" + url.PathEscape(n)
	}
	return out
}

// Find gives what an address is, or nil. The names in it come from outside, so they are
// only compared with those that we know.
func (a *All) Find(address string) *Thing {
	u, err := url.Parse(address)
	if err != nil || u.Host != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil
	}
	kind, rest, _ := strings.Cut(strings.TrimPrefix(u.EscapedPath(), "/studio/"), "/")
	id, name, more := strings.Cut(rest, "/")
	id, err1 := url.PathUnescape(id)
	name, err2 := url.PathUnescape(name)
	w := a.named[id]
	if err1 != nil || err2 != nil || w == nil || !strings.HasPrefix(u.Path, "/studio/") {
		return nil
	}
	switch {
	case kind == "work" && !more:
		return &Thing{Address: Address(kind, id), Title: w.Title, Work: w}
	case kind == "round":
		if r := w.byKey[name]; r != nil {
			return &Thing{Address: Address(kind, id, name), Title: w.Title + ": " + r.name(), Work: w, Round: r}
		}
	case kind == "paper":
		if p := w.Paper(name); p != nil {
			return &Thing{Address: Address(kind, id, name), Title: w.Title + ": " + p.Title, Work: w, Paper: p}
		}
	case kind == "picture":
		for _, r := range w.Rounds {
			for _, p := range r.Pictures {
				if path.Base(p.File) == name {
					what := p.View
					if p.Sheet {
						what = "sheet"
					}
					return &Thing{Address: Address(kind, id, name), Title: w.Title + ": " + what + ", " + r.name(),
						Work: w, Round: r, Picture: p}
				}
			}
		}
	}
	return nil
}

// WorkOf gives the work that an address belongs to, also when it is no longer there. For
// an address outside of the studio it is empty.
func WorkOf(address string) string {
	rest, ok := strings.CutPrefix(address, "/studio/")
	_, rest, more := strings.Cut(rest, "/")
	id, _, _ := strings.Cut(rest, "/")
	id, err := url.PathUnescape(id)
	if !ok || !more || err != nil {
		return ""
	}
	return id
}
