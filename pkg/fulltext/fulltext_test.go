package fulltext

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const sample = `# Notes at night

The display keeps the package out of
deep idle until it is **off**.

## Restart

We start again. The package, a [table](x.md)
of states and more.

` + "```sh\n# deep\n```" + `

Deep water.

## Deep sleep of the package

Nothing.
`

// find gives the best place of a text, as the index does, but without Bleve.
func find(s, above string, words []string, blocks bool) (int, float64) {
	line, value := 0, 0.0
	for _, x := range cut(s) {
		n, v := place(s[x.from:x.to], strings.TrimSpace(above+"\n"+x.above), x.title != "", typedOf(words), blocks)
		if v > value {
			line, value = x.line+n, v
		}
	}
	return line, value
}

func TestPlace(t *testing.T) {
	low := strings.ToLower(sample)
	for _, c := range []struct {
		words []string
		line  int
		value float64
	}{
		{[]string{"package", "deep"}, 17, inHeading},
		{[]string{"display", "deep"}, 3, near}, // the first of two lines with one word each
		{[]string{"deep", "idle"}, 4, together},
		{[]string{"idle", "deep"}, 4, near},
		{[]string{"out", "of", "deep"}, 3, together}, // across the end of a line
		{[]string{"package out"}, 3, near},
		{[]string{"out of deep"}, 3, near},
		{[]string{"package deep"}, 0, 0},
		{[]string{"display", "nothing"}, 0, 0}, // in two sections
		{[]string{"art"}, 0, 0},                // not in start
		{[]string{"again", "states"}, 8, near},
		{[]string{"table", "water"}, 8, spread},
		{[]string{"restart", "water"}, 6, spread},
		{[]string{"notes", "nothing"}, 19, below}, // the title is above it
		{[]string{"notes", "power", "nothing"}, 19, below},
		{[]string{"notes", "sleep"}, 17, below},
		{[]string{"starting"}, 8, near}, // the same stem
		{[]string{"sleeping"}, 17, inHeading},
		{[]string{"potato"}, 0, 0},
		{[]string{"start again", "water"}, 8, spread}, // only words in quotes have to stand together
		{[]string{"again water"}, 0, 0},
	} {
		line, value := find(low, "notes on power", c.words, false)
		require.Equal(t, c.value, value, c.words)
		require.Equal(t, c.line, line, c.words)
	}
	_, value := find("```sh\n# deep water\n```", "", []string{"deep"}, false)
	require.Equal(t, near, value, "a comment in a listing is no heading")

	// the line itself has both words, and not only the one after it
	blocks := "\nparagraph 25\nparagraph 26\nparagraph 27\n"
	for typed, want := range map[string]int{"paragraph 26": 3, "27 paragraph": 4} {
		for _, b := range []bool{true, false} {
			line, _ := find(blocks, "", strings.Fields(typed), b)
			require.Equal(t, want, line, typed)
		}
	}
	_, value = find(blocks, "", []string{"25", "26"}, true)
	require.Equal(t, spread, value, "two blocks are two paragraphs")
	require.Equal(t, "paragraph 26", Excerpt(blocks, 3, []string{"26"}, true))
	line, _ := find("东京的天气", "", []string{"天气"}, false)
	require.Equal(t, 1, line, "a language without blanks")
}

func TestCut(t *testing.T) {
	got := []string{}
	all := "before\n# A\nx\n## B ##b\n~~~\n# no\n```\n~~~\n### C\n## D\n#no\n"
	for _, s := range cut(all) {
		got = append(got, strings.Join([]string{s.title, s.above, all[s.from:s.to]}, "|"))
	}
	require.Equal(t, []string{"||before\n", "A||# A\nx\n", "B ##b|A|## B ##b\n~~~\n# no\n```\n~~~\n", "C|A\nB ##b|### C\n", "D|A|## D\n#no\n"}, got)
	require.Len(t, cut(""), 1)
}

func TestForms(t *testing.T) {
	require.Equal(t, []string{"sleeping", "sleeps", "sleep"}, Forms([]string{"sleeping"}, "It Sleeps, then sleep."))
	require.Equal(t, []string{"deep idle"}, Forms([]string{"deep idle"}, "deep idling"))
}

func TestExcerpt(t *testing.T) {
	for line, want := range map[int]string{
		4:  "The display keeps the package out of deep idle until it is off.",
		8:  "We start again. The package, a table of states and more.",
		17: "Deep sleep of the package",
	} {
		if got := Excerpt(sample, line, []string{"deep"}, false); got != want {
			t.Errorf("line %d: %q", line, got)
		}
	}
	long := strings.Repeat("before it ", 60) + "the needle " + strings.Repeat("behind it ", 60)
	got := Excerpt("\n"+long, 2, []string{"needle"}, false)
	if !strings.HasPrefix(got, "… before") && !strings.HasPrefix(got, "… it") || !strings.Contains(got, "the needle") || !strings.HasSuffix(got, " …") || len(got) > 210 {
		t.Errorf("%q", got)
	}
	got = Excerpt("deeper "+long+"| so deep needle |", 1, []string{"deep", "needle"}, false)
	if !strings.HasSuffix(got, "so deep needle") {
		t.Errorf("where the words are as typed: %q", got)
	}
	if s := Heading(sample, 8); s != "Restart" {
		t.Errorf("the section is %q", s)
	}
	if s := Heading(sample, 3); s != "" {
		t.Errorf("below the title: %q", s)
	}
}

// texts gives what the index gets: path, stamp and what it says.
func texts(all ...[3]string) []Text {
	out := []Text{}
	for _, t := range all {
		out = append(out, Text{Path: t[0], Stamp: t[1], Title: strings.ToUpper(t[0]), Low: func() string { return strings.ToLower(t[2]) }})
	}
	return out
}

func paths(t *testing.T, x *Index, words ...string) []string {
	t.Helper()
	all, err := x.Find(context.Background(), words, nil)
	require.NoError(t, err)
	out := []string{}
	for _, p := range all {
		out = append(out, p.Path)
	}
	return out
}

func TestIndex(t *testing.T) {
	ctx, folder := context.Background(), t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(folder, "0"), nil, 0o600)) // of an earlier version
	x, err := Open(folder)
	require.NoError(t, err)
	a, b := [3]string{"a.md", "1", "# Display\n\nIt sleeps at night.\n\n## Power\n\nThe enter_deep_idle of a CPU.\n"}, [3]string{"b.md", "1", "Sleep well."}
	require.NoError(t, x.Update(ctx, texts(a, b)))
	require.Equal(t, "3 sections of 2 texts", x.String())
	require.ElementsMatch(t, []string{"a.md", "b.md"}, paths(t, x, "sleeping"))
	require.Equal(t, []string{"a.md"}, paths(t, x, "deep_id"))
	require.Equal(t, []string{"a.md"}, paths(t, x, "deep", "of", "a", "cp"))
	require.Equal(t, []string{"a.md"}, paths(t, x, "display", "idle"), "the title of the text is above")
	require.Empty(t, paths(t, x, "of"), "it is in nearly every text")
	require.Empty(t, paths(t, x, "of a cpu is"))
	require.Equal(t, []string{"b.md"}, paths(t, x, "b", "sleep"), "the title of the file")
	all, err := x.Find(ctx, []string{"sleep"}, func(p string) bool { return p == "b.md" })
	require.NoError(t, err)
	require.Len(t, all, 1)

	// another program gets one in memory
	y, err := Open(folder)
	require.ErrorContains(t, err, "another program")
	require.NoError(t, y.Update(ctx, texts(b)))
	require.Equal(t, []string{"b.md"}, paths(t, y, "sleep"))
	require.NoError(t, y.Close())

	// only a text with another stamp is read again
	require.NoError(t, x.Close())
	x, err = Open(folder)
	require.NoError(t, err)
	a[1], a[2] = "2", "Nothing but a potato."
	b[2] = "It is not read."
	require.NoError(t, x.Update(ctx, texts(a, b)))
	require.Equal(t, []string{"a.md"}, paths(t, x, "potato"))
	require.Empty(t, paths(t, x, "idle"))
	require.NoError(t, x.Update(ctx, texts(a)))
	require.Empty(t, paths(t, x, "sleep"), "it is not there any more")
	require.Equal(t, "1 sections of 1 texts", x.String())

	// what was asked to end writes what it has
	stopped, stop := context.WithCancel(ctx)
	stop()
	require.ErrorIs(t, x.Update(stopped, texts(a, b)), context.Canceled)
	require.NoError(t, x.Close())
	require.NoFileExists(t, filepath.Join(folder, "0"))

	// a broken one is made again
	require.NoError(t, os.WriteFile(filepath.Join(folder, version, "index_meta.json"), []byte("{"), 0o600))
	x, err = Open(folder)
	require.NoError(t, err)
	require.Equal(t, "0 sections of 0 texts", x.String())
	require.NoError(t, x.Close())

	// without a folder
	x, err = Open("")
	require.NoError(t, err)
	require.NoError(t, x.Close())
}
