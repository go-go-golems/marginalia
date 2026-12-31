// Package check finds references in texts that lead nowhere. It reports only what is
// certainly dead: a tool that complains about correct texts is soon ignored.
package check

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/links"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/pkg/errors"
)

type Finding struct {
	Kind    string // file, line, heading, name or link
	Path    string
	Line    int
	Written string
	Problem string
	missing string // the path from the top of the repository, if it is a file
}

type Options struct {
	Paths   []string // files, folders or patterns; none for all collections
	Tickets bool
	// Own gives the words of a text that should lead somewhere by a rule of the script, and
	// do not, each with the problem. It can be nil.
	Own func(file, text string) map[string]string
}

type checker struct {
	config  *config.Config
	repo    *repo.Repo
	project *project.Project
	own     func(file, text string) map[string]string
	old     *links.Files
	worlds  map[string]links.World     // for each tag
	places  map[string]map[string]bool // of each text
	names   map[string][]Finding       // for each tag: names that nobody has looked up yet
	gone    *links.Files               // that were here once
	out     []Finding
}

// Run gives the findings, and how many texts it has read.
func Run(c *config.Config, r *repo.Repo, p *project.Project, o Options) ([]Finding, int, error) {
	texts, err := Texts(c, r, o)
	if err != nil {
		return nil, 0, err
	}
	k := &checker{c, r, p, o.Own, links.NewFiles(r.OldFiles()), map[string]links.World{}, map[string]map[string]bool{},
		map[string][]Finding{}, links.NewFiles(r.Deleted()), nil}
	for _, f := range texts {
		k.text(f)
	}
	if err := k.lookUp(); err != nil {
		return nil, 0, err
	}
	k.withoutIgnored()
	slices.SortStableFunc(k.out, func(a, b Finding) int {
		return cmp.Or(slices.Index(texts, a.Path)-slices.Index(texts, b.Path), a.Line-b.Line, strings.Compare(a.Kind, b.Kind))
	})
	return slices.CompactFunc(k.out, func(a, b Finding) bool { return a == b }), len(texts), nil
}

// Texts gives those that are read.
func Texts(c *config.Config, r *repo.Repo, o Options) ([]string, error) {
	out, used := []string{}, make([]bool, len(o.Paths))
	for _, f := range r.Files("") {
		if !c.IsText(f) || c.Foreign(f) {
			continue
		}
		wanted := false
		for i, p := range o.Paths {
			p = strings.TrimSuffix(strings.TrimPrefix(p, "./"), "/")
			if p == "." || f == p || strings.HasPrefix(f, p+"/") || (config.Patterns{p}).Place(f) >= 0 {
				wanted, used[i] = true, true
			}
		}
		if len(o.Paths) == 0 && c.Check.Without.Place(f) < 0 {
			ticket := strings.HasPrefix(f, "ttmp/")
			wanted = ticket && o.Tickets || !ticket &&
				slices.ContainsFunc(c.Collections, func(k config.Collection) bool { return k.Has(f) })
		}
		if wanted {
			out = append(out, f)
		}
	}
	if i := slices.Index(used, false); i >= 0 {
		return nil, errors.Errorf("there is no text %s", o.Paths[i])
	}
	return out, nil
}

func (k *checker) world(at string) links.World {
	w, ok := k.worlds[at]
	if !ok {
		w = links.World{Ours: links.NewFiles(k.repo.Files(at)), Old: k.old, Prefix: k.repo.Old}
		k.worlds[at] = w
	}
	return w
}

var (
	// A file that is not there is a mistake only if the word is surely a file. "e.g" is not.
	endings = regexp.MustCompile(`\.(?:c|cc|cpp|cxx|h|hh|hpp|hxx|S|ld|py|sh|md|mjs|js|jsx|ts|tsx|css|html|txt|cfg|go|mod|rs|yaml|yml|json|toml|sql)$`)
	more    = regexp.MustCompile(`\d+`)
	call    = regexp.MustCompile(`\b([A-Za-z_]\w{2,})\(\)`)
	kind    = regexp.MustCompile(`^(?:struct|union|enum) (\w+)$`)
	word    = regexp.MustCompile(`[A-Za-z_]\w+`)
)

func (k *checker) text(f string) {
	at := k.project.Tag(f)
	w, earlier := k.world(at), ""
	if k.config.Earlier != nil {
		earlier = strings.ToLower(k.config.Earlier.Name)
	}
	add := func(s said, kind, written, problem string, more ...any) {
		k.out = append(k.out, Finding{Kind: kind, Path: f, Line: s.line, Written: written, Problem: fmt.Sprintf(problem, more...)})
	}
	when := ""
	if at != "" {
		when = " at " + at
	}
	source := k.repo.Read(f, "")
	all, _ := read(f, source)
	nowhere := map[string]string{}
	if k.own != nil {
		nowhere = k.own(f, source)
	}
	for _, s := range all {
		if !s.url {
			for _, w := range links.Spelled(s.text, slices.Collect(maps.Keys(nowhere))) {
				add(s, "link", w, "%s", nowhere[w])
			}
		}
		if s.url {
			k.address(f, at, when, s, add)
			continue
		}
		old := earlier != "" && strings.Contains(strings.ToLower(s.near), earlier)
		for _, m := range links.Written.FindAllStringSubmatchIndex(s.text, -1) {
			p, written := s.text[m[2]:m[3]], s.text[m[0]:m[1]]
			if m[0] > 0 && strings.ContainsRune("/~$*{}<>@", rune(s.text[m[0]-1])) {
				continue // the end of a longer path that is not ours
			}
			to, several := w.Pick(p, f, old)
			if to == "" {
				// what came after the tag, or a file that is not in git, is no mistake
				if now, _ := k.world("").Pick(p, f, old); now == "" && !several && !old && endings.MatchString(p) && !k.there(p, f) {
					if problem := k.dead(p, f); problem != "" {
						add(s, "file", written, "%s", problem)
						k.out[len(k.out)-1].missing = path.Clean(p)
					}
				}
				continue
			}
			last := 0
			for _, n := range more.FindAllString(s.text[m[3]:m[1]], -1) {
				i, _ := strconv.Atoi(n)
				last = max(last, i)
			}
			if last > 0 {
				k.line(s, w, to, at, when, written, last, add)
			}
		}
		if old {
			continue
		}
		for _, m := range call.FindAllStringSubmatch(s.text, -1) {
			k.names[at] = append(k.names[at], Finding{Kind: "name", Path: f, Line: s.line, Written: m[1]})
		}
		if m := kind.FindStringSubmatch(s.text); m != nil && s.code {
			k.names[at] = append(k.names[at], Finding{Kind: "name", Path: f, Line: s.line, Written: m[1]})
		}
	}
}

type adder func(s said, kind, written, problem string, more ...any)

func (k *checker) line(s said, w links.World, to, at, when, written string, last int, add adder) {
	if w.Old.Has(to) {
		at, when = "", ""
	}
	if n := len(k.repo.Lines(to, at)); last > n {
		add(s, "line", written, "%s has %d lines%s", to, n, when)
	}
}

var instead = regexp.MustCompile(`(?:^|[/._-])[A-Z]{2,}(?:[._-]|$)`)

// dead says why a path in the words is surely a mistake. drivers/gpu/i915.c may be a file
// of Linux. It is ours if we once had it, or if we have the folder that it should be in.
func (k *checker) dead(p, f string) string {
	p = strings.TrimPrefix(p, "./")
	beside, ours := path.Join(path.Dir(f), p), k.world("").Ours
	switch in := path.Dir(p); {
	case in == "." || strings.HasPrefix(p, "../"):
		return ""
	case k.gone.Has(p) || k.gone.Has(beside):
		return "the file was removed or renamed"
	case instead.MatchString(p): // docs/NN-NAME.md stands for others
		return ""
	case ours.HasFolder(in) || ours.HasFolder(path.Dir(beside)):
		return "there is no such file"
	}
	return ""
}

// there: git may not know a file that a build has made.
func (k *checker) there(p, f string) bool {
	for _, x := range []string{p, path.Join(path.Dir(f), p)} {
		if _, err := os.Stat(filepath.Join(k.config.Root, filepath.FromSlash(x))); err == nil {
			return true
		}
	}
	return false
}

// address checks the address of a link. It leads to a file of today, also in a text that
// belongs to a tag. Only the lines are those at the tag.
func (k *checker) address(f, at, when string, s said, add adder) {
	w := k.world("")
	url := k.project.Elsewhere(f, s.text)
	to, hash, ok := w.Target(url, f)
	switch {
	case to == "" || strings.HasPrefix(to, ".."): // another site, or a page of the server
		return
	case !ok:
		if !w.Ours.HasFolder(to) && !k.there(to, "") {
			add(s, "file", s.text, "there is no file %s", to)
			k.out[len(k.out)-1].missing = to
		}
		return
	case hash == "":
		return
	}
	if a, b := links.Lines(hash); a != "" && !k.config.IsText(to) {
		n, _ := strconv.Atoi(cmp.Or(b, a))
		if !k.world(at).Ours.Has(to) {
			at, when = "", ""
		}
		k.line(s, w, to, at, when, s.text, n, add)
		return
	}
	if !k.config.IsText(to) {
		return
	}
	if k.places[to] == nil {
		_, k.places[to] = read(to, k.repo.Read(to, ""))
	}
	// GitHub writes a--b for "a & b", and the page finds both
	if !k.places[to][hash] && !k.places[to][dashes.ReplaceAllString(hash, "-")] {
		add(s, "heading", s.text, "%s has no such place", to)
	}
}

var dashes = regexp.MustCompile(`-+`)

// lookUp keeps the names that were in the source once and are in it no more. A word in a
// comment is enough. The index of names could not decide it, because memcpy() is right
// though somebody else defines it, and so are the names of Linux in a text about Linux.
func (k *checker) lookUp() error {
	missing := map[string]bool{}
	for at, all := range k.names {
		here := map[string]bool{}
		for _, x := range all {
			here[x.Written] = true
		}
		k.sift(here, at)
		if at != "" {
			k.sift(here, "") // what came after the tag is no mistake
		}
		k.names[at] = slices.DeleteFunc(all, func(x Finding) bool { return !here[x.Written] })
		maps.Copy(missing, here)
	}
	if len(missing) == 0 {
		return nil
	}
	without := []string{":(exclude)ttmp"}
	for _, x := range []string{"md", "html", "txt", "json", "lock", "svg", "csv", "xml"} {
		without = append(without, ":(exclude)*."+x)
	}
	for _, x := range k.config.Source.Without {
		x = strings.TrimSuffix(strings.TrimSuffix(x, "/**"), "/")
		without = append(without, ":(exclude,glob)"+x, ":(exclude,glob)"+x+"/**")
	}
	removed, err := k.repo.Removed(missing, without)
	if err != nil {
		return errors.Wrap(err, "the history of the repository")
	}
	for _, all := range k.names {
		for _, x := range all {
			if removed[x.Written] {
				x.Problem = "the source has this word no more"
				k.out = append(k.out, x)
			}
		}
	}
	return nil
}

// sift deletes the words that are in the source.
func (k *checker) sift(words map[string]bool, at string) {
	for _, f := range slices.Concat(k.repo.Files(at), k.repo.OldFiles()) {
		if len(words) == 0 {
			return
		}
		if strings.HasSuffix(f, ".md") || k.config.IsText(f) || strings.HasPrefix(f, "ttmp/") {
			continue
		}
		for _, w := range word.FindAllString(k.repo.Read(f, at), -1) {
			delete(words, w)
		}
	}
}

// withoutIgnored drops files that git is told to ignore: a build makes them.
func (k *checker) withoutIgnored() {
	paths := []string{}
	for _, x := range k.out {
		// one path outside of the repository, and git refuses all of them
		if x.missing != "" && !strings.HasPrefix(x.missing, "..") {
			paths = append(paths, x.missing)
		}
	}
	ignored := map[string]bool{}
	for some := range slices.Chunk(paths, 500) {
		words := append([]string{"-c", "core.quotePath=off", "check-ignore", "--no-index", "--"}, some...)
		for _, p := range strings.Split(k.repo.Git(words...), "\n") {
			ignored[p] = p != ""
		}
	}
	k.out = slices.DeleteFunc(k.out, func(x Finding) bool { return ignored[x.missing] })
}
