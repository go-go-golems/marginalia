package source

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"github.com/pkg/errors"
)

const (
	longest = 2 * time.Minute
	most    = 256 << 20 // bytes of an output
)

// Paths gives the files as a command gets them, one in a line.
func Paths(files []string) string {
	var b strings.Builder
	for _, p := range files {
		if !strings.Contains(p, "\n") {
			b.WriteString(p + "\n")
		}
	}
	return b.String()
}

// Run gives what a command prints. When the context ends or it takes too long, it
// is stopped together with everything that it has started.
func Run(ctx context.Context, dir string, words []string, input string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, longest)
	defer cancel()
	c := exec.CommandContext(ctx, words[0], words[1:]...) // #nosec G204 -- only for a repository that was allowed
	c.Dir = dir
	c.Stdin = strings.NewReader(input)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error { return syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
	c.WaitDelay = time.Second // a child of it may still hold the output open
	out, say := &limited{left: most}, &limited{left: 4 << 10, quiet: true}
	c.Stdout, c.Stderr = out, say
	err := c.Run()
	switch {
	case ctx.Err() == context.DeadlineExceeded:
		return nil, errors.Errorf("%s took more than %s", words[0], longest)
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case err != nil:
		if s := strings.TrimSpace(say.b.String()); s != "" {
			return nil, errors.Errorf("%s: %s: %s", words[0], err, s)
		}
		return nil, errors.Wrap(err, words[0])
	}
	return out.b.Bytes(), nil
}

// limited has no ReadFrom, or a copy would go around its limit.
type limited struct {
	b     bytes.Buffer
	left  int
	quiet bool // drop the rest instead of failing
}

func (l *limited) Write(b []byte) (int, error) {
	n := min(len(b), l.left)
	l.left -= n
	_, _ = l.b.Write(b[:n])
	if n < len(b) && !l.quiet {
		return n, errors.New("the output is too long")
	}
	return len(b), nil
}
