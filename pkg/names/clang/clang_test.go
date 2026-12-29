package clang

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// a name can mean several things
const sample = `#define TWICE(x) ((x) * 2)
struct box { int size; };
/* Adds one. */
static int add(int size) { return size + 1; }
int main(void) {
    struct box b = {.size = add(3)};
    int add = b.size; /* "add" is a variable here */
    return TWICE(add);
}
`

func TestTree(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("there is no clang")
	}
	d, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(d, "a.c"), []byte(sample), 0o600))
	u := compile(context.Background(), d, []string{"clang", "-std=c11", "a.c"})
	require.NotNil(t, u)
	for at, want := range map[spot][3]any{
		{"a.c", 6, 29}: {"function", 4, "call"},
		{"a.c", 7, 17}: {"member", 2, "use"},
		{"a.c", 8, 18}: {"local", 7, "use"},
		{"a.c", 4, 35}: {"parameter", 4, "use"},
	} {
		to := u.uses[at]
		require.NotEmpty(t, u.decls[to.key], at)
		require.Equal(t, want, [3]any{u.decls[to.key][0].kind, u.decls[to.key][0].line, to.how}, at)
	}
}

func TestForeignCommands(t *testing.T) {
	require.Equal(t, []string{"/usr/bin/clang-18", "a.c"}, safe("/r", []string{"/usr/bin/clang-18", "a.c"}))
	for _, bad := range []string{"/r/clang", "./clang", "../r/clang", "/bin/sh", "gcc", "/usr/bin/../../r/clang"} {
		require.Equal(t, []string{"clang", "a.c"}, safe("/r", []string{bad, "a.c"}), bad)
	}
	for _, bad := range []string{"-fplugin=x.so", "-load", "@more", "-B.", "--config=x"} {
		require.Nil(t, safe("/r", []string{"clang", bad, "a.c"}), bad)
	}
	require.Equal(t, []string{"clang", "-DX=a b", "c.c"}, split(`clang "-DX=a b"  c.c`))
}
