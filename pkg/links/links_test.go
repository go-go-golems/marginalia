package links

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReferences(t *testing.T) {
	type one struct {
		In, Written, Leads, Why string
		Old                     bool
	}
	var all struct {
		Files   []string
		Earlier struct {
			Name  string
			Files []string
		}
		Pick, Words, Target, Slug, Spelled []one
	}
	b, err := os.ReadFile("../../web/src/text/references.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(b, &all))
	w := World{NewFiles(all.Files), NewFiles(all.Earlier.Files), all.Earlier.Name + "/"}
	require.NotEmpty(t, all.Pick)
	for _, x := range all.Pick {
		p, _ := w.Pick(x.Written, x.In, x.Old)
		require.Equal(t, x.Leads, p, "%+v", x)
	}
	require.NotEmpty(t, all.Words)
	for _, x := range all.Words {
		found := []string{}
		for _, m := range Written.FindAllStringSubmatch(x.Written, -1) {
			if p, _ := w.Pick(m[1], x.In, x.Old); p != "" {
				found = append(found, p)
			}
		}
		require.Equal(t, x.Leads, strings.Join(found, " "), "%+v", x)
	}
	for _, x := range all.Target {
		p, hash, ok := w.Target(x.Written, x.In)
		if a, b := Lines(hash); b != "" {
			hash = "L" + a + "-" + b
		}
		if hash != "" {
			p += "#" + hash
		}
		if !ok {
			p = ""
		}
		require.Equal(t, x.Leads, p, "%+v", x)
	}
	require.NotEmpty(t, all.Spelled)
	for _, x := range all.Spelled {
		require.Equal(t, x.Leads, strings.Join(Spelled(x.Written, strings.Split(x.In, "|")), "|"), "%+v", x)
	}
	for _, x := range all.Slug {
		require.Equal(t, x.Leads, Slug(x.Written))
	}
	_, several := w.Pick("util.c", "docs/boot.md", false)
	require.True(t, several)
}
