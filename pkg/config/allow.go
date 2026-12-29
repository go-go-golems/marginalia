package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/pkg/errors"
)

// Programs run for a repository only if the user has allowed it. This is written in the
// user's own folder, where a repository cannot write: its path, and a hash of what it
// wants to run. With other settings it has to be allowed again.

func allowedFile() (string, error) {
	d, err := os.UserConfigDir()
	return filepath.Join(d, "marginalia", "allowed.json"), err
}

func readAllowed() (map[string]string, string, error) {
	out := map[string]string{}
	at, err := allowedFile()
	if err != nil {
		return out, at, err
	}
	b, err := os.ReadFile(at)
	if os.IsNotExist(err) {
		return out, at, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &out)
	}
	return out, at, errors.Wrap(err, at)
}

// wants is the same as long as the same programs are to run.
func (c *Config) wants() string {
	b, _ := json.Marshal([]any{c.Names, c.CompileCommands})
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func (c *Config) place() string {
	if p, err := filepath.EvalSymlinks(c.Root); err == nil {
		return p
	}
	return c.Root
}

// Allowed says whether the programs for names may run in this repository.
func (c *Config) Allowed() bool {
	all, _, err := readAllowed()
	return err == nil && all[c.place()] == c.wants()
}

// Allow writes the permission for the present settings, or takes it away.
func (c *Config) Allow(yes bool) error {
	all, at, err := readAllowed()
	if err != nil {
		return err
	}
	if delete(all, c.place()); yes {
		all[c.place()] = c.wants()
	}
	b, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
		return errors.Wrap(err, "make the folder for permissions")
	}
	part, err := os.CreateTemp(filepath.Dir(at), "allowed-")
	if err != nil {
		return errors.Wrap(err, "write the permission")
	}
	defer func() { _ = os.Remove(part.Name()) }()
	_, err = part.Write(append(b, '\n'))
	if e := part.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(part.Name(), at)
	}
	return errors.Wrap(err, "write the permission")
}
