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
	for b.Loop() {
		n, t := New(c, r), time.Now()
		us := n.compile(context.Background(), "")
		b.ReportMetric(time.Since(t).Seconds(), "s-clang")
		t = time.Now()
		x := newIndex(code(r.Files("")), nil, func(p string) []string { return r.Lines(p, "") }, us)
		b.ReportMetric(time.Since(t).Seconds(), "s-index")
		b.ReportMetric(float64(len(x.order)), "names")
		t = time.Now()
		n.old.all()
		b.ReportMetric(time.Since(t).Seconds(), "s-earlier")
	}
}

func code(all []string) []string {
	var out []string
	for _, p := range all {
		if Code(p) {
			out = append(out, p)
		}
	}
	return out
}
