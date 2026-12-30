package names

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/stretchr/testify/require"
)

// TestDump writes the whole index of the repository in MARGINALIA_REPO to the file
// MARGINALIA_DUMP, to compare two states of this package.
func TestDump(t *testing.T) {
	root, to := os.Getenv("MARGINALIA_REPO"), os.Getenv("MARGINALIA_DUMP")
	if root == "" || to == "" {
		t.Skip("MARGINALIA_REPO and MARGINALIA_DUMP are not set")
	}
	c, err := config.Load(root)
	require.NoError(t, err)
	r, err := repo.New(c)
	require.NoError(t, err)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	require.NoError(t, c.Allow(true))
	n := New(c, r)
	defer n.Close()
	x, err := n.Complete(context.Background(), "")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(to, dump(t, x), 0o600))
}

func dump(t *testing.T, x *Index) []byte {
	t.Helper()
	out := map[string]any{}
	for p := range x.lines {
		out[p] = x.File(p)
	}
	for id := range x.names {
		out[id] = x.Detail(id)
	}
	b, err := json.MarshalIndent(out, "", " ")
	require.NoError(t, err)
	return b
}
