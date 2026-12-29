package clang

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/names/source"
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
	u := compile(context.Background(), d, d, []string{"clang", "-std=c11", "a.c"})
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

// CMake and others compile in a folder of their own, and name the files from there.
func TestDirectory(t *testing.T) {
	if _, err := exec.LookPath("clang"); err != nil {
		t.Skip("there is no clang")
	}
	top := t.TempDir()
	texts := map[string]string{
		"src/a.c":   "#include \"add.h\"\nint main(void) { return add(ONE); }\n",
		"inc/add.h": "int add(int);\n",
	}
	for root, build := range map[string]string{"in": "in/build", "out": "beside", "gone": "gone/build"} {
		root, build = filepath.Join(top, root), filepath.Join(top, build)
		in := source.Input{Root: root, All: []string{"inc/add.h", "src/a.c"}, Files: []string{"src/a.c"},
			Stamp: func(string) string { return "" },
			Lines: func(p string) []string { return strings.Split(texts[p], "\n") }}
		for p, s := range texts {
			require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o700))
			require.NoError(t, os.WriteFile(filepath.Join(root, p), []byte(s), 0o600))
		}
		file, err := filepath.Rel(build, filepath.Join(root, "src/a.c"))
		require.NoError(t, err)
		inc, err := filepath.Rel(build, filepath.Join(root, "inc"))
		require.NoError(t, err)
		if build != filepath.Join(top, "gone/build") {
			require.NoError(t, os.MkdirAll(build, 0o700))
		} else { // it was deleted, but these places do not need it
			file, inc = filepath.Join(root, "src/a.c"), filepath.Join(root, "inc")
		}
		b, err := json.Marshal([]command{{Directory: build, File: file,
			Arguments: []string{"clang", "-DONE=1", "-I" + inc, "-c", file}}})
		require.NoError(t, err)
		list := filepath.Join(top, "compile_commands.json")
		require.NoError(t, os.WriteFile(list, b, 0o600))
		f, err := New(root, list).Read(context.Background(), in)
		require.NoError(t, err)
		require.True(t, f.Read["src/a.c"] && f.Read["inc/add.h"], "%s: %v", build, f.Read)
		require.NotEmpty(t, f.Uses, build)
	}
}
