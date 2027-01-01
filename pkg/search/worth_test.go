package search

import (
	"math"
	"testing"
)

func never(string) bool { return false }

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
		if got := worth(all, take(typed, never).words); math.Abs(got-want) > 1e-9 {
			t.Errorf("%q is worth %v, and not %v", typed, got, want)
		}
	}
	if got := worth(fields(asName, "Deep idle"), take("deep idle", never).words); got != 1 {
		t.Errorf("the whole title is worth %v", got)
	}
	// İ takes more room when it is small
	if got := worth(fields(asName, "İİ aDeep"), take("deep", never).words); got != .3 {
		t.Errorf("behind strange letters: %v", got)
	}
}
