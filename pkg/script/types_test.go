package script

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// The file is what marginalia types prints. web/src/types.test.ts reads the examples of the
// help page with it. After a change: UPDATE=1 go test ./pkg/script -run TestTypes
func TestTypes(t *testing.T) {
	t.Parallel()
	const file = "testdata/marginalia.d.ts"
	is, err := Types(context.Background())
	require.NoError(t, err)
	if os.Getenv("UPDATE") != "" {
		require.NoError(t, os.WriteFile(file, []byte(is), 0o600))
	}
	was, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, string(was), is)
	require.NotRegexp(t, `(?m)^    \w+: (this|Query<T>);$`, is, "a word without its arguments")
	require.NotContains(t, is, "/*builders*/", "all places are filled")
}
