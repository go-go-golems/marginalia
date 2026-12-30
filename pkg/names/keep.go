package names

import (
	"bufio"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-go-golems/marginalia/pkg/names/source"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/pkg/errors"
)

// ---- what a source has found, on disk

// Clang needs a minute for a large repository. So its facts are kept in the user's cache,
// one file for each source: `marginalia names show` and a server that starts again have
// them at once, as long as no file has changed.

type kept struct {
	file string
	key  string // everything on which the facts depend
}

// keep says where the facts of a source are kept. The earlier states of a repository are
// not: there can be many.
func (n *Names) keep(s configured, r *reading, in source.Input, at string) (kept, bool) {
	base, err := os.UserCacheDir()
	if err != nil || at != "" {
		return kept{}, false
	}
	self, err := os.Executable()
	if err != nil {
		return kept{}, false
	}
	hash := func(words ...any) string {
		b, _ := json.Marshal(words)
		h := sha256.Sum256(b)
		return hex.EncodeToString(h[:])
	}
	name := hash(n.config.Root, s.NameSource)[:24] + ".gob"
	return kept{filepath.Join(base, "marginalia", "names", name),
		hash(r.key, in.Files, n.config.CompileCommands, repo.StampOf(self))}, true
}

func (k kept) read() (*source.Facts, bool) {
	f, err := os.Open(k.file)
	if err != nil {
		return nil, false
	}
	defer func() { _ = f.Close() }()
	d, key, out := gob.NewDecoder(bufio.NewReader(f)), "", &source.Facts{}
	if d.Decode(&key) != nil || key != k.key || d.Decode(out) != nil {
		return nil, false
	}
	return out, true
}

func (k kept) write(facts *source.Facts) error {
	if err := os.MkdirAll(filepath.Dir(k.file), 0o700); err != nil {
		return errors.Wrap(err, "make the folder for names")
	}
	part, err := os.CreateTemp(filepath.Dir(k.file), strings.TrimSuffix(filepath.Base(k.file), ".gob")+"-")
	if err != nil {
		return errors.Wrap(err, "keep the names")
	}
	defer func() { _ = os.Remove(part.Name()) }()
	b := bufio.NewWriter(part)
	e := gob.NewEncoder(b)
	if err = e.Encode(k.key); err == nil {
		err = e.Encode(facts)
	}
	if err == nil {
		err = b.Flush()
	}
	if e := part.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(part.Name(), k.file)
	}
	return errors.Wrap(err, "keep the names")
}
