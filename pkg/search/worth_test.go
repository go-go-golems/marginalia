package search

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestWordsOf(t *testing.T) {
	for typed, want := range map[string][]string{
		"":                       {},
		"  Deep  idle ":          {"deep", "idle"},
		`the "Deep  Package" c8`: {"the", "deep package", "c8"},
		`"deep pack`:             {"deep pack"}, // while one types
		`""`:                     {},
	} {
		if got := wordsOf(typed); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %q, and not %q", typed, got, want)
		}
	}
}

func TestWorth(t *testing.T) {
	all := append(append(fields(asName, "Deep idle on the laptop", "POWER-7"), fields(asMore, "kernel/enterDeepState.c")...),
		fields(asAbout, "What keeps it awake")...)
	for typed, want := range map[string]float64{
		"power-7":     1,
		"power":       .8,
		"deep":        .8,
		"deep idle":   .8, // together they begin the title
		"idle deep":   .7,
		"lap":         .6,
		"aptop":       .3,
		"7":           .6,
		"kernel":      .48,
		"state":       .36,
		"awake":       .18,
		"deep awake":  .49,
		"deep potato": 0,
		"a":           .3,
	} {
		if got := worth(all, wordsOf(typed)); math.Abs(got-want) > 1e-9 {
			t.Errorf("%q is worth %v, and not %v", typed, got, want)
		}
	}
	if got := worth(fields(asName, "Deep idle"), wordsOf("deep idle")); got != 1 {
		t.Errorf("the whole title is worth %v", got)
	}
	// İ takes more room when it is small
	if got := worth(fields(asName, "İİ aDeep"), wordsOf("deep")); got != .3 {
		t.Errorf("behind strange letters: %v", got)
	}
}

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

func TestPassage(t *testing.T) {
	low := strings.ToLower(sample)
	for typed, want := range map[string]struct {
		line  int
		value float64
	}{
		"package deep":     {17, inHeading},
		"display deep":     {3, near}, // where the longest of them is
		"deep idle":        {4, together},
		"idle deep":        {4, near},
		"out of deep":      {4, together}, // across the end of a line
		`"package out"`:    {3, near},
		`"out of deep"`:    {4, near}, // across the end of a line
		`"package deep"`:   {0, 0},
		"display nothing":  {3, far},
		"art":              {0, 0}, // not in start
		"again states":     {9, near},
		"idle until water": {4, far},
		"potato":           {0, 0},
		`""`:               {0, 0},
	} {
		if line, value := passage(low, wordsOf(typed), false); line != want.line || value != want.value {
			t.Errorf("%s: line %d, %v, and not %v", typed, line, value, want)
		}
	}
	if _, value := passage("```sh\n# deep water\n```", []string{"deep"}, false); value != near {
		t.Error("a comment in a listing is no heading")
	}
	// the line itself has both words, and not only the one after it
	blocks := "\nparagraph 25\nparagraph 26\nparagraph 27\n"
	for typed, want := range map[string]int{"paragraph 26": 3, "27 paragraph": 4, "25 26": 0} {
		if line, _ := passage(blocks, wordsOf(typed), true); line != want && want > 0 {
			t.Errorf("%s: line %d, and not %d", typed, line, want)
		}
		if line, _ := passage(blocks, wordsOf(typed), false); line != want && want > 0 {
			t.Errorf("%s, as lines of a paragraph: line %d, and not %d", typed, line, want)
		}
	}
	if _, value := passage(blocks, wordsOf("25 26"), true); value != far {
		t.Error("two blocks are two paragraphs")
	}
	// the words in quotes stand together, and the other one far from them
	apart := "deep idle\n\nidle\n\npower\ndeep\n\nidle\n"
	for typed, want := range map[string]float64{`"deep idle" power`: far, `power "deep idle"`: far, `"idle power"`: 0, `"power deep" idle`: far, `"deep power" idle`: 0} {
		if _, value := passage(apart, wordsOf(typed), false); value != want {
			t.Errorf("%s: %v, and not %v", typed, value, want)
		}
	}
	if _, value := passage(apart, wordsOf(`"power deep" idle`), true); value != 0 {
		t.Error("two blocks are two paragraphs, also for words in quotes")
	}
	if s := excerpt(blocks, 3, []string{"26"}, true); s != "paragraph 26" {
		t.Errorf("one block: %q", s)
	}
	if line, _ := passage("东京的天气", []string{"天气"}, false); line != 1 {
		t.Error("a language without blanks")
	}
}

func TestExcerpt(t *testing.T) {
	for line, want := range map[int]string{
		4:  "The display keeps the package out of deep idle until it is off.",
		8:  "We start again. The package, a table of states and more.",
		17: "Deep sleep of the package",
	} {
		if got := excerpt(sample, line, []string{"deep"}, false); got != want {
			t.Errorf("line %d: %q", line, got)
		}
	}
	long := strings.Repeat("before it ", 60) + "the needle " + strings.Repeat("behind it ", 60)
	got := excerpt("\n"+long, 2, []string{"needle"}, false)
	if !strings.HasPrefix(got, "… before") && !strings.HasPrefix(got, "… it") || !strings.Contains(got, "the needle") || !strings.HasSuffix(got, " …") || len(got) > 210 {
		t.Errorf("%q", got)
	}
	got = excerpt("deeper "+long+"| so deep needle |", 1, []string{"deep", "needle"}, false)
	if !strings.HasSuffix(got, "so deep needle") {
		t.Errorf("where the words are as typed: %q", got)
	}
	if s := section(sample, 8); s != "Restart" {
		t.Errorf("the section is %q", s)
	}
	if s := section(sample, 3); s != "" {
		t.Errorf("below the title: %q", s)
	}
}
