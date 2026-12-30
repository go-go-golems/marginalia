package repo

import (
	"bufio"
	"os/exec"
	"regexp"
	"strings"
)

// Deleted gives all files that a commit before this one has removed or renamed.
func (r *Repo) Deleted() []string {
	return strings.Split(r.Git("-c", "core.quotePath=off", "log", "--no-renames", "--diff-filter=D", "--name-only", "--format=", "HEAD"), "\n")
}

var wholeWord = regexp.MustCompile(`[A-Za-z_]\w*`)

// Removed gives those of the words that stood in a line which a commit has removed. It
// reads the whole history, about 500 commits in a second. without are pathspecs.
func (r *Repo) Removed(words map[string]bool, without []string) (map[string]bool, error) {
	if r.Head() == "" { // no commit yet
		return nil, nil
	}
	args := []string{"-C", r.Root, "log", "--no-renames", "--no-color", "--no-ext-diff", "-p", "-U0", "--format=", "HEAD", "--", "."}
	c := exec.Command("git", append(args, without...)...) // #nosec G204 -- the words are ours or from the settings
	pipe, err := c.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := c.Start(); err != nil {
		return nil, err
	}
	out, in := map[string]bool{}, bufio.NewReader(pipe)
	for begin, removed := true, false; ; {
		// a line can be longer than the buffer; then it comes in parts
		part, more, err := in.ReadLine()
		if err != nil {
			break
		}
		if begin {
			removed = len(part) > 0 && part[0] == '-'
		}
		if removed {
			for _, w := range wholeWord.FindAll(part, -1) {
				if words[string(w)] {
					out[string(w)] = true
				}
			}
		}
		begin = !more
	}
	return out, c.Wait()
}
