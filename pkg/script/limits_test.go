package script

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dop251/goja"
	"github.com/stretchr/testify/require"
	"golang.org/x/sync/errgroup"
)

// A timer may fire just when a script has ended. The next one must not be stopped by it.
func TestLimitThatEndsTogetherWithTheScript(t *testing.T) {
	vm, stopped := goja.New(), 0
	for i := range 3000 {
		done := limited(vm, time.Duration(i%60)*time.Microsecond)
		if _, err := vm.RunString("for (let i = 0; i < 40; i++);"); err != nil {
			stopped++
		}
		done()
		_, err := vm.RunString("1")
		require.NoError(t, err)
	}
	require.Positive(t, stopped)
	require.Less(t, stopped, 3000)
}

// Many ask at once, while files change.
func TestManyAsk(t *testing.T) {
	_, s, d := attached(t, with(tickets, files{Name: `const { site, by } = require("marginalia");
module.exports = site("x").tickets(t => t.folders(by.year).folders(by.topic));`}))
	var all errgroup.Group
	for i := range 50 {
		all.Go(func() error {
			if i%10 == 0 {
				p := filepath.Join(d, "ttmp/2026/02/03/XG-10--b/index.md")
				if err := os.WriteFile(p, []byte(aTicket("XG-10", "active", "js")), 0o600); err != nil {
					return err
				}
			}
			for range 5 {
				f := s.Folders(context.Background())["/tickets"]
				if f.Error != "" || len(f.Folders) != 2 {
					t.Errorf("%+v", f)
				}
			}
			return nil
		})
	}
	require.NoError(t, all.Wait())
}
