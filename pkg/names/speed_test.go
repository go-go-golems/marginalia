package names

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/stretchr/testify/require"
)

// BenchmarkRepo reads the names of the repository in MARGINALIA_REPO.
func BenchmarkRepo(b *testing.B) {
	root := os.Getenv("MARGINALIA_REPO")
	if root == "" {
		b.Skip("MARGINALIA_REPO is not set")
	}
	c, err := config.Load(root)
	require.NoError(b, err)
	r, err := repo.New(c)
	require.NoError(b, err)
	b.Setenv("XDG_CONFIG_HOME", b.TempDir())
	require.NoError(b, c.Allow(true))
	for b.Loop() {
		n, t := New(c, r), time.Now()
		n.Of("")
		b.ReportMetric(time.Since(t).Seconds(), "s-first")
		x, err := n.Complete(context.Background(), "")
		require.NoError(b, err)
		b.ReportMetric(time.Since(t).Seconds(), "s-complete")
		b.ReportMetric(float64(len(x.order)), "names")
		t = time.Now()
		n.old.all()
		b.ReportMetric(time.Since(t).Seconds(), "s-earlier")
		n.Close()
	}
}
