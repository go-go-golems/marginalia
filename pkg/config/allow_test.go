package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAllow(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("HOME", home) // on a Mac the folder is below it
	load := func(root, settings string) *Config {
		require.NoError(t, os.WriteFile(filepath.Join(root, Name), []byte(settings), 0o600))
		c, err := Load(root)
		require.NoError(t, err)
		return c
	}
	a, b := t.TempDir(), t.TempDir()
	lua := `names: [{files: "*.lua", command: [tools/lua]}]`
	c := load(a, lua)
	require.False(t, c.Allowed(), "nothing runs by itself")
	require.NoError(t, c.Allow(true))
	require.True(t, load(a, lua+"\ntitle: Another title").Allowed())
	require.False(t, load(b, lua).Allowed(), "another repository")
	require.False(t, load(a, `names: [{files: "*.lua", command: [tools/lua, -x]}]`).Allowed(), "another command")
	require.False(t, load(a, lua+"\ncompile_commands: x.json").Allowed())
	require.NoError(t, load(b, "").Allow(true))
	require.True(t, load(a, lua).Allowed(), "the other one is kept")
	require.NoError(t, c.Allow(false))
	require.False(t, c.Allowed())
	at, err := allowedFile()
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(at, []byte("{"), 0o600))
	require.False(t, load(b, "").Allowed(), "a broken file allows nothing")
	require.Error(t, c.Allow(true), "and it is not overwritten")
}

func TestNames(t *testing.T) {
	d := t.TempDir()
	try := func(s string) (*Config, error) {
		require.NoError(t, os.WriteFile(filepath.Join(d, Name), []byte(s), 0o600))
		return Load(d)
	}
	c, err := try("")
	require.NoError(t, err)
	require.Len(t, c.Names, 2)
	c, err = try("names: []")
	require.NoError(t, err)
	require.Empty(t, c.Names)
	for _, bad := range []string{`{files: "*.c", use: gcc}`, `{files: "*.x"}`, `{use: go}`, `{files: "*.go", use: go, command: [x]}`,
		`{files: "*.ts", use: scip, command: [scip-typescript]}`, `{files: "[", use: go}`} {
		_, err := try("names: [" + bad + "]")
		require.Error(t, err, bad)
	}
}
