package htmltext

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAt(t *testing.T) {
	long := strings.Repeat("x", 600)
	all := Read(`<article id="ch1"><p>Part I</p><h1 id="title">A</h1>
<p>Words <a id="word"></a>here.</p>
<figure id="fig"><pre><code>a
b</code></pre><figcaption>Figure 1</figcaption></figure>
<h2 id="two">Two</h2><h3 id="below">Below</h3><p>one</p><!-- x86 --><p>`+long+`</p><!-- arm --><p>arm</p><!-- both --><p>last</p>
<h3>Next</h3><p>not this</p>
<h2 id="empty">Empty</h2><h2 id="end">End</h2><hr><p>of it</p></article>`, Options{Facets: []string{"x86", "arm"}}).Blocks
	for of, want := range map[string]string{
		"fig": "a b Figure 1", "word": "Words here.", "two": "Two|Below|one|x86", "two arm": "Two|Below|one|arm|last",
		"two x86": "Two|Below|one|x86", "below arm": "Below|one|arm|last", "empty": "Empty", "end": "End||of it",
		"none": "", "": "", "ch1": "", "title": "",
	} {
		id, facet, _ := strings.Cut(of, " ")
		got := []string{}
		for _, b := range At(all, id, facet, 600) {
			got = append(got, strings.Replace(strings.Join(strings.Fields(b.Text), " "), long, "x86", 1))
		}
		require.Equal(t, want, strings.Join(got, "|"), of)
	}
}
