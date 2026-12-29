package source

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPlaces(t *testing.T) {
	s := `/* ü 🚀 */ map(remap, map2, map)`
	require.Equal(t, 11, Column(s, "map"))
	require.Equal(t, 15, Column(s, "remap"))
	require.Equal(t, 22, Column(s, "map2"))
	require.Equal(t, 0, Column(s, "ma"))
	require.Equal(t, 11, FromBytes(s, strings.Index(s, "map")))
	require.Equal(t, 11, FromUTF16(s, 11), "the rocket has two units")
	for col, ok := range map[int]bool{11: true, 28: true, 17: false, 22: false, 0: false, 31: false, 99: false} {
		require.Equal(t, ok, Stands([]string{s}, 1, col, "map"), col)
	}
	require.False(t, Stands([]string{s}, 2, 1, "map"))
	require.False(t, Stands([]string{s}, 1, 11, ""))
}

func TestRun(t *testing.T) {
	out, err := Run(context.Background(), t.TempDir(), []string{"cat"}, Paths([]string{"a b", "c\nd", "e"}))
	require.NoError(t, err)
	require.Equal(t, "a b\ne\n", string(out))
	_, err = Run(context.Background(), ".", []string{"sh", "-c", "echo no such type >&2; exit 3"}, "")
	require.ErrorContains(t, err, "no such type")
	_, err = Run(context.Background(), ".", []string{"/there/is/no/program"}, "")
	require.Error(t, err)
}

// what a command has started ends with it
func TestStop(t *testing.T) {
	at := filepath.Join(t.TempDir(), "child")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() {
		_, err := Run(ctx, ".", []string{"sh", "-c", "sleep 60 & echo $! > " + at + ".part; mv " + at + ".part " + at + "; wait"}, "")
		done <- err
	}()
	var b []byte
	require.Eventually(t, func() bool { b, _ = os.ReadFile(at); return len(b) > 0 }, 5*time.Second, 5*time.Millisecond)
	cancel()
	require.ErrorIs(t, <-done, context.Canceled)
	child, err := strconv.Atoi(strings.TrimSpace(string(b)))
	require.NoError(t, err)
	require.Eventually(t, func() bool { return gone(child) }, 5*time.Second, 5*time.Millisecond)
}

// gone: a process that has ended may wait for a moment until somebody takes note of it
func gone(pid int) bool {
	s, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	return syscall.Kill(pid, 0) != nil || err == nil && strings.Contains(string(s), ") Z ")
}

func TestLimit(t *testing.T) {
	l := &limited{left: 3}
	_, err := l.Write([]byte("abcd"))
	require.Error(t, err)
	require.Equal(t, "abc", l.b.String())
}

func TestEnds(t *testing.T) {
	d := []Def{{Kind: "function", Path: "a", Line: 5}, {Kind: "function", Path: "a", Line: 2}, {Kind: "type", Path: "a", Line: 3},
		{Kind: "function", Path: "b", Line: 1, Last: 1}}
	Ends(d, func(string) []string { return make([]string, 9) })
	require.Equal(t, []int{9, 4, 0, 1}, []int{d[0].Last, d[1].Last, d[2].Last, d[3].Last})
}
