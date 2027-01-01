package check

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/marginalia/pkg/config"
	"github.com/go-go-golems/marginalia/pkg/project"
	"github.com/go-go-golems/marginalia/pkg/repo"
	"github.com/stretchr/testify/require"
)

func run(t *testing.T, files map[string]string, o Options) []string {
	d := t.TempDir()
	write := func(files map[string]string) {
		for p, s := range files {
			full := filepath.Join(d, p)
			require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o700))
			require.NoError(t, os.WriteFile(full, []byte(s), 0o600))
		}
	}
	git := func(words ...string) {
		c := exec.Command("git", append([]string{"-C", d, "-c", "user.name=T", "-c", "user.email=t@example.com"}, words...)...) // #nosec G204
		out, err := c.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	git("init", "-q")
	if s, ok := files["before"]; ok { // boot/image.c as it was, and a folder that is gone
		write(map[string]string{"boot/image.c": s, "away/x.c": "int x;\n", "a.min.js": "// " + strings.Repeat("long ", 20000) + "unmap()\n"})
		git("add", ".")
		git("commit", "-qm", "0")
		require.NoError(t, os.RemoveAll(filepath.Join(d, "away")))
		require.NoError(t, os.Remove(filepath.Join(d, "a.min.js")))
		require.NoError(t, os.Remove(filepath.Join(d, "boot/image.c")))
		git("add", ".")
		git("commit", "-qm", "1", "--allow-empty")
		delete(files, "before")
	}
	if s, ok := files["at lab-01"]; ok { // boot/image.c as it was then
		write(map[string]string{"boot/image.c": s, "boot/first.c": "int first;\n"})
		git("add", ".")
		git("commit", "-qm", "1")
		git("tag", "lab-01")
		require.NoError(t, os.Remove(filepath.Join(d, "boot/first.c")))
		delete(files, "at lab-01")
	}
	write(files)
	c, err := config.Load(d)
	require.NoError(t, err)
	r, err := repo.New(c)
	require.NoError(t, err)
	found, _, err := Run(c, r, project.New(c, r), o)
	require.NoError(t, err)
	out := []string{}
	for _, x := range found {
		out = append(out, fmt.Sprintf("%s %s:%d %s: %s", x.Kind, x.Path, x.Line, x.Written, x.Problem))
	}
	return out
}

const imageC = "/* maps all_pages */\nint map(void) {\n    return memcpy();\n}\n"

func TestDead(t *testing.T) {
	require.Equal(t, []string{
		"line docs/boot.md:4 boot/image.c:912: boot/image.c has 4 lines",
		"file docs/boot.md:5 boot/old.c: there is no such file",
		"file docs/boot.md:6 gone.md: there is no file docs/gone.md",
		"heading docs/boot.md:7 #pagin: docs/boot.md has no such place",
		"heading docs/boot.md:8 ../README.md#no: README.md has no such place",
		"file docs/boot.md:9 away/x.c: the file was removed or renamed",
		"name docs/boot.md:9 unmap: the source has this word no more",
		"line docs/boot.md:13 boot/image.c:90: boot/image.c has 4 lines",
		"line docs/boot.md:22 ../boot/image.c#L3-L9: boot/image.c has 4 lines",
	}, run(t, map[string]string{
		"boot/image.c": imageC, "README.md": "# Start\n", "before": "int old;\n",
		"docs/boot.md": `# Boot
<!-- [hidden](gone.md) -->
## Paging
See boot/image.c:912, and
the file ` + "`boot/old.c`" + ` here,
or [this](gone.md),
[that](#pagin),
[there](../README.md#no).
` + "`unmap()`" + ` is gone, away/x.c too.

- a list

` + "```c boot/image.c:90\nboot/none.c nothing()\n[x](gone.md)\n```" + `

~~~
gone()
~~~

[lines](../boot/image.c#L3-L9)
`,
	}, Options{}))
}

func TestAlive(t *testing.T) {
	require.Empty(t, run(t, map[string]string{
		"boot/image.c": imageC, "README.md": "# Start & go\n", "a/util.c": "", "b/util.c": "", "docs/x/n.md": "",
		".gitignore": "out/\n", "out/kept.txt": "", "boot/made/README.txt": "",
		"docs/boot.md": "---\nRelatedFiles: boot/gone.c\n---\n# Boot\n" +
			"`map()`, `memcpy()` and all_pages() are words of the source, `boot/image.c:4` its last line.\n" +
			"drivers/gpu/i915.c, boot/x86/start.c and kmalloc() are Linux's, boot/NN-NAME.c is many, /usr/boot/x.h and ~/boot/y.h the system's, old.c nobody's, util.c two.\n" +
			"[top](../README.md#start--go) [me](#boot) [folder](../boot) [site](https://example.com/x.md)\n" +
			"`[not](a-link.md)` out/boot.c out/kept.txt <a id=\"mark\"></a> [mark](#mark) [made](../out/api.html)\n",
	}, Options{}))
}

func TestCode(t *testing.T) {
	require.Equal(t, []string{"file a.md:3 gone.md: there is no file gone.md"}, run(t, map[string]string{"a.md": "# A\n\n" +
		"[x](gone.md) ```` ```svg ```` and `![x](address)`, `` ` `` and `[x](address)`, ``[`x`](address)``\n"}, Options{}))
}

// The code in a line, as the page finds it: the marks at its end are as many as at its beginning.
func TestBackquotes(t *testing.T) {
	for in, want := range map[string]string{
		"a `b` c":                   "b",
		"a ``````b`````` c":         "b",
		"a ```` ```svg ```` c":      " ```svg ",
		"a ``b`c`` `d`":             "b`c|d",
		"a ``b``` c `d`":            "d",
		"a `````b```` c":            "",
		"a `` b":                    "",
		"`":                         "",
		"``````````":                "",
		"[`a`](b.md) ``[c](d.md)``": "[c](d.md)",
	} {
		code := []string{}
		for _, x := range pieces(in, 1) {
			if x.code {
				code = append(code, x.text)
			}
		}
		require.Equal(t, want, strings.Join(code, "|"), in)
	}
}

func FuzzPieces(f *testing.F) {
	f.Add("a ``````x`````` [b](c)\n`d`")
	f.Fuzz(func(_ *testing.T, s string) { pieces(s, 1) })
}

func TestHTML(t *testing.T) {
	require.Equal(t, []string{
		"heading book/ch1.html:2 #nowhere: book/ch1.html has no such place",
		"file book/ch1.html:3 boot/old.c: there is no such file",
		"name book/ch1.html:3 unmap: the source has this word no more",
	}, run(t, map[string]string{
		config.Name: "collections: [{name: Book, files: 'book/*.html'}]", "boot/image.c": imageC, "before": "void unmap(void);\n",
		"book/ch1.html": `<h1 id="ch1">One</h1>
<p><a href="#ch2">two</a> <a href="#nowhere">x</a> <a href="ch2.html#part">part</a></p>
<p><code>boot/old.c</code> <code>unmap()</code></p>
<pre>boot/example.c example()</pre>`,
		"book/ch2.html": `<h1 id="ch2">Two</h1><h2 id="part">Part</h2>`,
	}, Options{}))
}

func TestWhichTexts(t *testing.T) {
	files := func() map[string]string {
		return map[string]string{
			config.Name: "collections: [{name: All, files: '{docs,diary}/*.md'}]\ncheck: {without: 'diary/*'}",
			"docs/a.md": "[x](1.md)", "diary/a.md": "[x](2.md)", "other.md": "[x](3.md)", "ttmp/2026/12/30/T/a.md": "[x](4.md)",
		}
	}
	which := func(o Options) string {
		out := []string{}
		for _, s := range run(t, files(), o) {
			out = append(out, strings.Fields(s)[2])
		}
		return strings.Join(out, " ")
	}
	require.Equal(t, "1.md:", which(Options{}))
	require.Equal(t, "1.md: 4.md:", which(Options{Tickets: true}))
	require.Equal(t, "2.md: 3.md:", which(Options{Paths: []string{"diary/", "./other.md"}}), "named texts are read in any case")
	require.Equal(t, "4.md:", which(Options{Paths: []string{"ttmp/**/*.md"}}))
}

func TestMilestone(t *testing.T) {
	require.Equal(t, []string{
		"line labs/01-a.md:1 boot/image.c:4: boot/image.c has 1 lines at lab-01",
	}, run(t, map[string]string{
		config.Name: "collections: [{name: Labs, files: 'labs/*.md', milestone: lab-}]",
		"at lab-01": "int early;\n", "boot/image.c": imageC + "/* later */\n",
		"labs/01-a.md": "`boot/image.c:4` boot/first.c early() later() boot/new.c", "boot/new.c": "",
	}, Options{}))
}

func TestOwnLinks(t *testing.T) {
	own := func(file, text string) map[string]string {
		require.Contains(t, text, "```")
		return map[string]string{"X-1": "nowhere", "X-12": "nowhere, too"}
	}
	require.Equal(t, []string{"link docs/a.md:3 X-1: nowhere", "link docs/a.md:3 X-12: nowhere, too"},
		run(t, map[string]string{"docs/a.md": "# A\n\nX-1, `X-12` and AX-1, X-123. [X](http://example.com/X-1)\n\n```\nx\n```\n"}, Options{Own: own}))
}

func TestDiagrams(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg">
<a href="../boot/image.c#L40"><text>forty</text></a><a href="../boot/image.c#L1"><text>map() in boot/old.c</text></a>
<text>unmap() and boot/image.c</text><style>boot/old.c</style></svg>`
	require.Equal(t, []string{
		"file docs/a.md:6 boot/old.c: there is no such file",
		"name docs/a.md:6 unmap: the source has this word no more",
		"file docs/a.md:9 gone.md: there is no file docs/gone.md",
		"line docs/a.md:10 ../boot/image.c#L9: boot/image.c has 4 lines",
		"file docs/a.md:16 boot/old.c: there is no such file",
		"line docs/a.md:16 ../boot/image.c#L40: boot/image.c has 4 lines",
		"name docs/a.md:17 unmap: the source has this word no more",
		"file docs/b.html:3 boot/old.c: there is no such file",
		"line docs/b.html:3 ../boot/image.c#L40: boot/image.c has 4 lines",
		"name docs/b.html:4 unmap: the source has this word no more",
	}, run(t, map[string]string{
		".marginalia.yaml": "collections:\n  - {name: Docs, files: [\"docs/*.md\", \"docs/*.html\"]}\n",
		"boot/image.c":     imageC, "before": "int unmap;\n",
		"docs/a.md": `# A

` + "```mermaid" + ` One picture
flowchart LR
  %% unmap() was here
  A["unmap() in boot/old.c"] --> B[map in boot/image.c]
  B --> C{done?}
  click A href "b.html" "A hint for boot/old.c"
  click B "gone.md"
  link C "../boot/image.c#L9"
  click D call unfold()
` + "```" + `

` + "```svg" + `
` + svg + `
` + "```" + `

` + "```c" + `
unmap();
` + "```" + `
`,
		"docs/b.html": "<h1>B</h1>\n" + svg,
	}, Options{Paths: []string{"docs"}}))
}
