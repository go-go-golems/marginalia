package script

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/go-go-golems/marginalia/pkg/names"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/stretchr/testify/require"
)

// How long the answers take in a real repository: REPO=… go test -run TestTimes -v ./pkg/script
func TestTimes(t *testing.T) {
	root := os.Getenv("REPO")
	if root == "" {
		t.Skip("REPO names no repository with a script")
	}
	ctx := context.Background()
	took := func(what string, f func()) {
		from := time.Now()
		f()
		t.Logf("%-28s %6.1f ms", what, float64(time.Since(from).Microseconds())/1000)
	}
	var s *Script
	took("load", func() {
		c, own, err := Load(ctx, root)
		require.NoError(t, err)
		require.NotNil(t, own)
		s = own
		r, err := repo.New(c)
		require.NoError(t, err)
		s.Attach(r, project.New(c, r), names.New(c, r))
	})
	defer s.Close()
	took("read all files", func() { s.project.Work() })
	took("hand over the entries", func() { s.mu.Lock(); defer s.mu.Unlock(); require.NoError(t, s.fresh(ctx)) })
	took("folders", func() { s.Folders(ctx) })
	took("names of files", func() { s.Labels(ctx) })
	took("both again", func() { s.Folders(ctx); s.Labels(ctx) })
}
