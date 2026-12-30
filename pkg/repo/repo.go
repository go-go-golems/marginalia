// Package repo gives the files that are shown: ours as they are now, ours as they
// were at a milestone's tag, and those of an earlier project; and what has changed
// between commits.
//
// A path is relative to the top of the repository. One that begins with the name of
// the earlier project is a file of that one. "at" is a tag, such as lab-01, or
// empty for the files as they are now.
package repo

import (
	"bytes"
	"crypto/sha1" // #nosec G505 -- a stamp, not a protection
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/pkg/errors"
)

const (
	limit = 600_000                                    // bytes: a larger file is not shown
	empty = "4b825dc642cb6eb9a060e54bf8d69288fbee4904" // git's empty tree
	whole = 1_000_000_000                              // lines: a file that is new as a whole
)

var binary = regexp.MustCompile(`\.(png|jpe?g|gif|webp|pdf|fd|img|elf|wasm|woff2|zip)$`)

// Binary says whether a file is no text.
func Binary(path string) bool { return binary.MatchString(path) }

type Repo struct {
	Root      string
	Old       string // "devloop/", or empty without an earlier project
	oldRoot   string
	milestone *regexp.Regexp
	glob      string
	cache     string // for the files as they were at a tag

	files     kept[string, []string]
	old       kept[struct{}, []string]
	stamps    kept[struct{}, string]
	head      kept[struct{}, string]
	tags      kept[struct{}, []Tag]
	changed   kept[string, map[string][2]int]
	unpacking sync.Mutex
}

// A Tag is a milestone: its name and its commit.
type Tag struct{ Name, Commit string }

func New(c *config.Config) (*Repo, error) {
	r := &Repo{Root: c.Root}
	if m := c.Milestone(); m != "" {
		r.milestone = regexp.MustCompile("^" + regexp.QuoteMeta(m) + `\d+$`)
		r.glob = m + "*"
	}
	if c.Earlier != nil {
		r.Old, r.oldRoot = c.Earlier.Name+"/", c.Path(c.Earlier.Path)
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	r.cache = filepath.Join(base, "marginalia", filepath.Base(c.Root))
	if r.Git("rev-parse", "--git-dir") == "" {
		return nil, errors.Errorf("git does not know the repository %s", c.Root)
	}
	return r, nil
}

func git(root string, words ...string) string {
	// #nosec G204 -- the words are ours; a commit's name is checked by CommitOK
	c := exec.Command("git", append([]string{"-C", root}, words...)...)
	out, err := c.Output()
	if err != nil {
		return ""
	}
	return tidy(out)
}

// Git gives what git prints, or nothing if it fails.
func (r *Repo) Git(words ...string) string { return git(r.Root, words...) }

// OldGit is the same in the earlier project.
func (r *Repo) OldGit(words ...string) string { return git(r.oldRoot, words...) }

// valid UTF-8 with \n at the end of lines
func tidy(b []byte) string {
	s := strings.ToValidUTF8(string(b), "\uFFFD")
	if strings.Contains(s, "\r") {
		s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	}
	return s
}

// ---- where a file is

func (r *Repo) IsOld(path string) bool { return r.Old != "" && strings.HasPrefix(path, r.Old) }

func (r *Repo) place(path, at string) (string, string) {
	switch {
	case r.IsOld(path):
		return r.oldRoot, path[len(r.Old):]
	case at != "":
		return r.snapshot(at), path
	}
	return r.Root, path
}

// Full gives the file's place on the disk. The path has to be a known one.
func (r *Repo) Full(path, at string) string { return filepath.Join(r.place(path, at)) }

// Open opens a file. It cannot leave the repository's folder, whatever the path is.
func (r *Repo) Open(path, at string) (*os.File, error) { return os.OpenInRoot(r.place(path, at)) }

// Bytes gives a file as it is, also one that is no text.
func (r *Repo) Bytes(path, at string) ([]byte, error) {
	f, err := r.Open(path, at)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(f)
}

func (r *Repo) Read(path, at string) string {
	b, err := r.Bytes(path, at)
	if err != nil {
		return ""
	}
	return tidy(b)
}

func (r *Repo) Lines(path, at string) []string { return Split(r.Read(path, at)) }

// Split gives the lines of a text, without an empty one at its end.
func Split(text string) []string {
	out := strings.Split(text, "\n")
	if out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

// Stamp changes with the file.
func (r *Repo) Stamp(path, at string) string { return StampOf(r.Full(path, at)) }

func StampOf(full string) string {
	s, err := os.Stat(full)
	if err != nil {
		return "gone"
	}
	return fmt.Sprintf("%d-%d", s.ModTime().UnixNano(), s.Size())
}

func shown(root string, names []string) []string {
	sort.Strings(names)
	out := []string{}
	for i, p := range names {
		if p == "" || (i > 0 && names[i-1] == p) {
			continue
		}
		s, err := os.Lstat(filepath.Join(root, p))
		if err == nil && s.Mode().IsRegular() && (binary.MatchString(p) || s.Size() <= limit) {
			out = append(out, p)
		}
	}
	return out
}

func (r *Repo) Files(at string) []string {
	return r.files.within(at, time.Second, func() []string {
		if at != "" {
			return shown(r.snapshot(at),
				strings.Split(r.Git("ls-tree", "-r", "-z", "--name-only", at), "\x00"))
		}
		return shown(r.Root, strings.Split(
			r.Git("ls-files", "-z", "--cached", "--others", "--exclude-standard"), "\x00"))
	})
}

// OldFiles are those of the earlier project, or none if its folder is missing.
func (r *Repo) OldFiles() []string {
	return r.old.within(struct{}{}, 20*time.Second, func() []string {
		out := []string{}
		if r.Old == "" {
			return out
		}
		for _, p := range shown(r.oldRoot, strings.Split(r.OldGit("ls-files", "-z"), "\x00")) {
			if !binary.MatchString(p) {
				out = append(out, r.Old+p)
			}
		}
		return out
	})
}

// Has looks a file up in a sorted list.
func Has(sorted []string, path string) bool {
	i := sort.SearchStrings(sorted, path)
	return i < len(sorted) && sorted[i] == path
}

// Known says whether a file is one that is shown. Every path from outside has to
// pass here before it is opened.
func (r *Repo) Known(path, at string) bool {
	if r.IsOld(path) {
		return Has(r.OldFiles(), path)
	}
	return Has(r.Files(at), path)
}

// StampAll changes whenever one of our files, the index or the commit does.
func (r *Repo) StampAll() string {
	return r.stamps.within(struct{}{}, 400*time.Millisecond, func() string {
		h := sha1.New() // #nosec G401 -- a stamp, not a protection
		for _, p := range r.Files("") {
			_, _ = fmt.Fprint(h, p, r.Stamp(p, ""))
		}
		_, _ = fmt.Fprint(h, r.Head(), r.Tags())
		return hex.EncodeToString(h.Sum(nil))[:16]
	})
}

// ---- commits, and the tags of milestones

func (r *Repo) Head() string {
	return r.head.within(struct{}{}, time.Second, func() string {
		return strings.TrimSpace(r.Git("rev-parse", "--short", "HEAD"))
	})
}

// Tags gives the milestones in order.
func (r *Repo) Tags() []Tag {
	return r.tags.within(struct{}{}, time.Second, func() []Tag {
		out := []Tag{}
		if r.milestone == nil {
			return out
		}
		rows := r.Git("for-each-ref", "--sort=refname",
			"--format=%(refname:short) %(objectname) %(*objectname)", "refs/tags/"+r.glob)
		for _, row := range strings.Split(rows, "\n") {
			f := strings.Fields(row)
			if len(f) > 1 && r.milestone.MatchString(f[0]) {
				// an annotated tag has the commit behind its own name
				out = append(out, Tag{f[0], f[len(f)-1]})
			}
		}
		return out
	})
}

func (r *Repo) TagNames() []string {
	out := []string{}
	for _, t := range r.Tags() {
		out = append(out, t.Name)
	}
	return out
}

func (r *Repo) IsTag(name string) bool {
	for _, t := range r.Tags() {
		if t.Name == name {
			return true
		}
	}
	return false
}

// Before gives the milestone before this one, or git's empty tree.
func (r *Repo) Before(tag string) string {
	was := empty
	for _, t := range r.Tags() {
		if t.Name == tag {
			break
		}
		was = t.Name
	}
	return was
}

// snapshot is a folder with all files as they were at a tag. It has the commit's
// name, so it can never be out of date.
func (r *Repo) snapshot(tag string) string {
	commit := ""
	for _, t := range r.Tags() {
		if t.Name == tag {
			commit = t.Commit
		}
	}
	if commit == "" {
		return filepath.Join(r.cache, "none")
	}
	folder := filepath.Join(r.cache, commit)
	r.unpacking.Lock()
	defer r.unpacking.Unlock()
	if _, err := os.Stat(folder); err == nil {
		return folder
	}
	if err := os.MkdirAll(r.cache, 0o700); err != nil {
		return folder
	}
	part, err := os.MkdirTemp(r.cache, "part-")
	if err != nil {
		return folder
	}
	defer func() { _ = os.RemoveAll(part) }()
	pack, err := exec.Command("git", "-C", r.Root, "archive", commit).Output() // #nosec G204
	if err != nil {
		return folder
	}
	tar := exec.Command("tar", "-x", "-C", part) // #nosec G204
	tar.Stdin = bytes.NewReader(pack)
	if tar.Run() == nil {
		_ = os.Rename(part, folder)
	}
	return folder
}

var hash = regexp.MustCompile(`^[0-9a-f]{7,40}$`)

// CommitOK gives a name that may be handed to git, or HEAD.
func (r *Repo) CommitOK(name string) string {
	if hash.MatchString(name) || r.IsTag(name) {
		return name
	}
	return "HEAD"
}

func number(s string) int {
	n, _ := strconv.Atoi(s) // "-" stands for a binary file
	return n
}

// Numstat gives the lines that were added and removed in each file.
func (r *Repo) Numstat(words ...string) map[string][2]int {
	out := map[string][2]int{}
	all := append([]string{"diff", "--numstat", "--no-renames", "-z"}, words...)
	for _, row := range strings.Split(r.Git(all...), "\x00") {
		if f := strings.SplitN(row, "\t", 3); len(f) == 3 {
			out[f[2]] = [2]int{number(f[0]), number(f[1])}
		}
	}
	return out
}

// Changed gives the files that differ from a commit now, new ones included.
func (r *Repo) Changed(base string) map[string][2]int {
	return r.changed.while(base, r.StampAll(), func() map[string][2]int {
		all := r.Numstat(base)
		for _, p := range strings.Split(
			r.Git("ls-files", "-z", "--others", "--exclude-standard"), "\x00") {
			if p == "" {
				continue
			}
			if b, err := r.Bytes(p, ""); err == nil {
				all[p] = [2]int{bytes.Count(b, []byte("\n")), 0}
			}
		}
		here, out := r.Files(""), map[string][2]int{}
		for p, n := range all {
			if Has(here, p) {
				out[p] = n
			}
		}
		return out
	})
}

// A Hunk says that N lines from line At on are new or changed. Old is what stood
// there before.
type Hunk struct {
	At  int      `json:"at"`
	N   int      `json:"n"`
	Old []string `json:"old"`
}

var hunk = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

func (r *Repo) Hunks(path, base, at string) []Hunk {
	out := []Hunk{}
	if r.IsOld(path) || (at != "" && base == empty) {
		return out
	}
	if _, ok := r.Changed(base)[path]; at == "" && !ok {
		return out
	}
	if r.Git("ls-tree", "--name-only", base, "--", path) == "" {
		return []Hunk{{At: 1, N: whole, Old: []string{}}}
	}
	words := []string{"diff", "-U0", "--no-renames", base}
	if at != "" {
		words = append(words, at)
	}
	for _, row := range strings.Split(r.Git(append(words, "--", path)...), "\n") {
		if m := hunk.FindStringSubmatch(row); m != nil {
			first, n := number(m[1]), 1
			if m[2] != "" {
				n = number(m[2])
			}
			if n == 0 {
				first++
			}
			out = append(out, Hunk{At: first, N: n, Old: []string{}})
		} else if len(out) > 0 && strings.HasPrefix(row, "-") {
			h := &out[len(out)-1]
			h.Old = append(h.Old, row[1:])
		}
	}
	return out
}

type LogEntry struct {
	ID      string `json:"id"`
	When    string `json:"when"`
	Subject string `json:"subject"`
	TS      string `json:"ts"`
}

func (r *Repo) Log(n int) []LogEntry {
	out := []LogEntry{}
	rows := r.Git("log", fmt.Sprintf("-%d", n), "--format=%h%x1f%ar%x1f%s%x1f%ct")
	for _, row := range strings.Split(rows, "\n") {
		if f := strings.Split(row, "\x1f"); len(f) == 4 {
			out = append(out, LogEntry{f[0], f[1], f[2], f[3]})
		}
	}
	return out
}

// Commit is one commit: its message, the files it touched, and the changes.
type Commit struct {
	ID      string   `json:"id"`
	When    string   `json:"when"`
	Subject string   `json:"subject"`
	Body    string   `json:"body"`
	Files   [][4]any `json:"files"` // path, added, removed, whether it is here now
	Cut     bool     `json:"cut"`
	Diff    string   `json:"diff"`
}

func (r *Repo) Commit(name string) *Commit {
	if r.CommitOK(name) != name {
		return nil
	}
	f := strings.SplitN(strings.TrimSpace(
		r.Git("show", "-s", "--format=%h%x1f%ai%x1f%s%x1f%b", name)), "\x1f", 4)
	if len(f) < 3 {
		return nil
	}
	c := &Commit{ID: f[0], When: f[1], Subject: f[2], Files: [][4]any{}}
	if len(f) == 4 {
		c.Body = f[3]
	}
	here := r.Files("")
	stat := r.Git("show", "--format=", "--numstat", "--no-renames", name)
	for _, row := range strings.Split(stat, "\n") {
		if x := strings.Split(row, "\t"); len(x) == 3 {
			c.Files = append(c.Files, [4]any{x[2], x[0], x[1], Has(here, x[2])})
		}
	}
	c.Diff = r.Git("show", "--format=", "--no-renames", name)
	if most := []rune(c.Diff); len(most) > limit/2 {
		c.Cut, c.Diff = true, string(most[:limit/2])
	}
	return c
}
