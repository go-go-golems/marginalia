package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/script"
	"github.com/stretchr/testify/require"
)

func TestFolders(t *testing.T) {
	folders := func(f fixture) map[string]script.Folders {
		var x struct {
			Folders map[string]script.Folders `json:"folders"`
		}
		require.NoError(t, json.Unmarshal(f.do(request{path: "/api/work"}).Body.Bytes(), &x))
		return x.Folders
	}
	f := startFrom(t, script.Name, `const { site, by } = require("marginalia");
module.exports = site("Sample")
  .collection("Labs", c => c.files("labs/*.md").home().folders(x => x.title[0]))
  .tickets(t => t.folders(by.year).folders(by.topic));`)
	p := "ttmp/2026/12/30/A-1--first/index.md"
	full := filepath.Join(f.root, p)
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
	require.NoError(t, os.WriteFile(full, []byte("---\nTicket: A-1\nTopics: [boot]\n---\n"), 0o600))
	require.Equal(t, map[string]script.Folders{
		"/": {Folders: []script.Folder{{Title: "L", To: "/texts/labs/L", N: 1, Folders: script.Folders{List: []string{"labs/01-start.md"}}}}},
		"/tickets": {Folders: []script.Folder{{Title: "2026", To: "/tickets/2026", N: 1, Folders: script.Folders{
			Folders: []script.Folder{{Title: "boot", To: "/tickets/2026/boot", N: 1, Folders: script.Folders{List: []string{p}}}}}}}},
	}, folders(f))
	require.Empty(t, folders(start(t)), "without a script, no list is divided")
}
