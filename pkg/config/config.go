// Package config has the settings: what is special about one repository. They come from
// .marginalia.yaml, or from a script, which pkg/script runs.
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// Name of the file at the top of a repository.
const Name = ".marginalia.yaml"

// A Collection is a set of texts that belong together, such as the labs.
type Collection struct {
	Name string `yaml:"name" json:"name"`
	// One of them, for a tab: "Lab" gives "Lab 2" for 02-physical-memory.md.
	One string `yaml:"one" json:"one"`
	// Which files: handbook/[0-9][0-9]-*.md, or a list, whose order the texts then have.
	Files Patterns `yaml:"files" json:"files"`
	// A sentence for the top of the collection's page.
	About string `yaml:"about" json:"about"`
	// Texts of this collection are for one facet only.
	Facet string `yaml:"facet" json:"facet"`
	// Text 02 belongs to the tag <milestone>02.
	Milestone string `yaml:"milestone" json:"milestone"`
	// The first page shows these texts one by one.
	Home bool `yaml:"home" json:"home"`
	// A style sheet for the drawings in HTML texts.
	Style string `yaml:"style" json:"-"`
	// Its page, also if nothing leads there: see Page.
	Address string `yaml:"-" json:"address"`
	// The beginning of the addresses of its folders, which only a script can make.
	Below string `yaml:"-" json:"below"`
}

// Page is where the first page or the bar leads to for this collection, or "" if its
// texts are only in the list of files.
func (c Collection) Page() string {
	if c.Home || c.About != "" {
		return c.Address
	}
	return ""
}

// taken are the beginnings of other addresses. A name like that goes below /texts/.
var taken = strings.Fields("src doc name ticket commit tickets diary commits comments notes api assets picture texts studio gallery")

var (
	unword = regexp.MustCompile(`\W+$`) // the page makes its addresses with the same rule
	odd    = regexp.MustCompile(`[^\w\s-]`)
	spaces = regexp.MustCompile(`\s+`)
)

// addresses gives those of its page and of its folders. The first page has none below it.
func (c Collection) addresses() (string, string) {
	s := spaces.ReplaceAllString(strings.TrimSpace(odd.ReplaceAllString(strings.ToLower(c.Name), "")), "-")
	switch {
	case c.Home:
		return "/", "/texts/" + s
	case slices.Contains(taken, s):
		s = "texts/" + s
	}
	return "/" + s, "/" + s
}

var place = regexp.MustCompile(`^(/[\w-][\w.-]*)+$`)

// Taken says why a further page cannot have this address, or "" if it can.
func (c *Config) Taken(address string) string {
	if !place.MatchString(address) {
		return "an address is such as /security or /team/security"
	}
	first := strings.Split(address, "/")[1]
	if slices.Contains(taken, first) {
		return "/" + first + " belongs to Marginalia itself"
	}
	for _, k := range c.Collections {
		if k.Below == "/"+first {
			return fmt.Sprintf("it belongs to the collection %q", k.Name)
		}
	}
	if w := unword.ReplaceAllString(c.Milestone(), ""); first == w {
		return "the texts with a milestone have such addresses"
	}
	return ""
}

// Has says whether a file belongs to the collection.
func (c Collection) Has(path string) bool { return c.Files.Place(path) >= 0 }

// Patterns are one or more patterns for files. One alone needs no list.
type Patterns []string

func (p *Patterns) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.SequenceNode {
		return n.Decode((*[]string)(p))
	}
	one := ""
	err := n.Decode(&one)
	*p = Patterns{one}
	return err
}

func (p Patterns) String() string { return strings.Join(p, ", ") }

// MarshalJSON gives the page a text to show.
func (p Patterns) MarshalJSON() ([]byte, error) { return json.Marshal(p.String()) }

// Place is that of the first pattern that fits a file, or -1.
func (p Patterns) Place(path string) int {
	return slices.IndexFunc(p, func(one string) bool {
		ok, _ := doublestar.Match(one, path)
		return ok
	})
}

func (p Patterns) Valid() bool {
	return len(p) > 0 && !slices.ContainsFunc(p, func(one string) bool {
		return one == "" || !doublestar.ValidatePattern(one)
	})
}

// IsText says whether a file is shown as a text. Every other file is source. HTML is one
// only in a collection: the index.html of a web application is code.
func (c *Config) IsText(path string) bool {
	return strings.HasSuffix(path, ".md") || IsHTML(path) &&
		slices.ContainsFunc(c.Collections, func(k Collection) bool { return k.Has(path) })
}

func IsHTML(path string) bool { return strings.HasSuffix(path, ".html") }

// A Facet is a kind of reader for whom a part of a text is.
type Facet struct {
	ID    string `yaml:"id" json:"id"`
	Label string `yaml:"label" json:"label"`
}

// Earlier is a second repository. It is shown only on the computer itself.
type Earlier struct {
	Name string `yaml:"name" json:"name"`
	Path string `yaml:"path" json:"-"`
}

type Source struct {
	First []string `yaml:"first" json:"first"`
	// Folders that are not what the texts are about, such as tools. A text means a
	// name from there only if it mentions the folder.
	Apart []string `yaml:"apart" json:"apart"`
	// Patterns for the code whose names are indexed. A folder stands for all in it.
	Only    []string `yaml:"only" json:"-"`
	Without []string `yaml:"without" json:"-"`
}

// Check is for the command of this name.
type Check struct {
	// Patterns for texts that tell what was true at their time, such as a diary.
	Without Patterns `yaml:"without"`
}

// foreign are the usual folders for other people's code.
var foreign = []string{"**/vendor", "**/third_party", "**/node_modules"}

// Foreign says whether a file belongs to a library or something else that is left out:
// neither its names nor its texts explain anything here.
func (c *Config) Foreign(path string) bool { return within(c.Source.Without, path) }

// Indexed says whether the names in a file of code are ours to know.
func (c *Config) Indexed(path string) bool {
	return (len(c.Source.Only) == 0 || within(c.Source.Only, path)) && !c.Foreign(path)
}

// Count says how many of these files a pattern of Only or Without fits.
func Count(pattern string, paths []string) int {
	n := 0
	for _, p := range paths {
		if within([]string{pattern}, p) {
			n++
		}
	}
	return n
}

func within(patterns []string, path string) bool {
	return slices.ContainsFunc(patterns, func(p string) bool {
		ok, _ := doublestar.Match(strings.TrimSuffix(p, "/")+"/**", path)
		return ok
	})
}

// NameSource says who knows the names in some files. See: marginalia help name-sources
type NameSource struct {
	// Which files, as a pattern: **/*.go
	Files string `yaml:"files" json:"files"`
	// clang, go, scip, or lines for a command that prints JSON.
	Use string `yaml:"use" json:"use"`
	// For scip and lines: a program and its words. There is no shell.
	Command []string `yaml:"command" json:"command"`
}

// Out stands in the command of a scip source for the file that it has to write.
const Out = "{out}"

type Config struct {
	Root            string       `yaml:"-" json:"-"`
	From            string       `yaml:"-" json:"-"` // the file with the settings, or "" without one
	Title           string       `yaml:"title" json:"title"`
	Lead            string       `yaml:"lead" json:"lead"`
	Guide           string       `yaml:"guide" json:"guide"`
	Data            string       `yaml:"data" json:"-"`
	Collections     []Collection `yaml:"collections" json:"collections"`
	Source          Source       `yaml:"source" json:"source"`
	Facets          []Facet      `yaml:"facets" json:"facets"`
	Earlier         *Earlier     `yaml:"earlier" json:"earlier"`
	Glossary        string       `yaml:"glossary" json:"-"`
	CompileCommands string       `yaml:"compile_commands" json:"-"`
	Names           []NameSource `yaml:"names" json:"-"`
	Check           Check        `yaml:"check" json:"-"`
	// Packs of rules that count if there is no script. Without this line: docmgr, if there are
	// tickets. An empty list: none.
	Packs []string `yaml:"packs" json:"-"`
	// The folder of an art direction studio, with studio.db and gallery/.
	Studio string `yaml:"studio" json:"-"`
}

// FindRoot gives the top of the repository that contains a folder.
func FindRoot(from string) (string, error) {
	d, err := filepath.Abs(from)
	if err != nil {
		return "", err
	}
	for at := d; ; at = filepath.Dir(at) {
		if _, err := os.Stat(filepath.Join(at, ".git")); err == nil {
			return at, nil
		}
		if at == filepath.Dir(at) {
			return "", errors.Errorf("%s is not in a git repository", d)
		}
	}
}

var word = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

// Load reads the settings of the repository at root. The file may be missing.
func Load(root string) (*Config, error) {
	b, err := os.ReadFile(filepath.Join(root, Name))
	switch {
	case err == nil:
		return Read(root, Name, b)
	case os.IsNotExist(err):
		return Read(root, "", nil)
	}
	return nil, err
}

// Read takes settings in YAML, which come from this file. JSON is YAML, too.
func Read(root, from string, b []byte) (*Config, error) {
	c := &Config{Root: root, From: from}
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)                                  // a spelling mistake must not do nothing silently
	if err := d.Decode(c); err != nil && err != io.EOF { // an empty file
		return nil, errors.Wrap(err, from)
	}
	if c.Title == "" {
		c.Title = filepath.Base(root)
	}
	if c.Data == "" {
		c.Data = ".marginalia"
	}
	if c.CompileCommands == "" {
		c.CompileCommands = "compile_commands.json"
	}
	if c.Names == nil { // an empty list turns them off
		c.Names = []NameSource{{Files: "**/*.c", Use: "clang"}, {Files: "**/*.go", Use: "go"}}
	}
	for i := range c.Names {
		if c.Names[i].Use == "" {
			c.Names[i].Use = "lines"
		}
	}
	if len(c.Collections) == 0 {
		c.Collections = []Collection{{Name: "Documents", Files: Patterns{"*.md", "docs/**/*.md", "doc/**/*.md"}}}
	}
	for i := range c.Collections {
		c.Collections[i].Address, c.Collections[i].Below = c.Collections[i].addresses()
	}
	if c.Facets == nil {
		c.Facets = []Facet{}
	}
	if c.Source.First == nil {
		c.Source.First = []string{}
	}
	if c.Source.Apart == nil {
		c.Source.Apart = []string{}
	}
	if c.Source.Without == nil { // an empty list turns it off
		c.Source.Without = foreign
	}
	return c, errors.Wrap(c.check(), from)
}

func (c *Config) check() error {
	facets := map[string]bool{"": true}
	for _, f := range c.Facets {
		// it becomes part of a class name and of <!-- arm --> in a text
		if !word.MatchString(f.ID) || f.ID == "all" {
			return errors.Errorf("%q cannot be the id of a facet", f.ID)
		}
		facets[f.ID] = true
	}
	milestone := ""
	for _, k := range c.Collections {
		if k.Name == "" || !k.Files.Valid() {
			return errors.Errorf("the collection %q needs a name and a pattern", k.Name)
		}
		if !facets[k.Facet] {
			return errors.Errorf("%q has the unknown facet %q", k.Name, k.Facet)
		}
		if k.Milestone != "" {
			if milestone != "" {
				return errors.Errorf("only one collection can have milestones")
			}
			milestone = k.Milestone
			if w := unword.ReplaceAllString(milestone, ""); w == "" || slices.Contains(taken, w) {
				return errors.Errorf("%q cannot begin the tags: /%s/ is another page", milestone, w)
			}
		}
	}
	for _, p := range slices.Concat(c.Source.Only, c.Source.Without) {
		if strings.Trim(p, "/") == "" || p[0] == '/' || strings.HasPrefix(p, "./") || !doublestar.ValidatePattern(p) {
			return errors.Errorf("%q is not a pattern for a path from the top of the repository", p)
		}
	}
	if w := c.Check.Without; len(w) > 0 && !w.Valid() {
		return errors.Errorf("check: %q has no pattern for texts", w)
	}
	for _, n := range c.Names {
		if err := n.check(); err != nil {
			return err
		}
	}
	if c.Earlier != nil && (!word.MatchString(c.Earlier.Name) || c.Earlier.Path == "") {
		return errors.Errorf("earlier needs a name of small letters and a path")
	}
	return nil
}

func (n NameSource) check() error {
	if n.Files == "" || !doublestar.ValidatePattern(n.Files) {
		return errors.Errorf("names: %q is not a pattern for files", n.Files)
	}
	runs := n.Use == "scip" || n.Use == "lines"
	switch {
	case !runs && n.Use != "clang" && n.Use != "go":
		return errors.Errorf("names: %q is not one of clang, go, scip and lines", n.Use)
	case runs && (len(n.Command) == 0 || n.Command[0] == ""):
		return errors.Errorf("names: %s for %s needs a command", n.Use, n.Files)
	case !runs && len(n.Command) > 0:
		return errors.Errorf("names: %s takes no command", n.Use)
	case n.Use == "scip" && !strings.Contains(strings.Join(n.Command, " "), Out):
		return errors.Errorf("names: the command for %s needs %s, the file to write", n.Files, Out)
	}
	return nil
}

// Milestone is the beginning of the tags that belong to numbered texts, or "".
func (c *Config) Milestone() string {
	for _, k := range c.Collections {
		if k.Milestone != "" {
			return k.Milestone
		}
	}
	return ""
}

// Path makes a path of the file absolute: ~ is the home, the rest is relative to
// the repository.
func (c *Config) Path(p string) string {
	if rest, ok := strings.CutPrefix(p, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(c.Root, p)
}
