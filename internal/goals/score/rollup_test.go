package score

import (
	"slices"
	"testing"
)

// The rolling-up rows of group J.
func TestRollup(t *testing.T) {
	t.Parallel()
	of := func(hs ...Health) []Facts {
		out := make([]Facts, 0, len(hs))
		for _, h := range hs {
			out = append(out, Facts{Health: h})
		}
		return out
	}

	t.Run("rollup_counts_each_status_and_names_the_worst", func(t *testing.T) {
		t.Parallel()
		facts := of(OnTrack, NoHealth, OnTrack, Push, Behind, OnTrack, Over, NoHealth, OnTrack)
		want := Rollup{OnTrack: 4, Push: 1, Behind: 1, Over: 1, None: 2, Worst: Over}
		if got := Count(facts); got != want {
			t.Errorf("rolled up %+v, want %+v", got, want)
		}
		reversed := slices.Clone(facts)
		slices.Reverse(reversed)
		if got := Count(reversed); got != want {
			t.Errorf("reversed it rolls up %+v, want %+v", got, want)
		}
		withoutOver := slices.DeleteFunc(slices.Clone(facts), func(f Facts) bool { return f.Health == Over })
		if got := Count(withoutOver); got.Worst != Behind || got.Over != 0 {
			t.Errorf("without the over it rolls up %+v", got)
		}
		if got := Count(of(OnTrack, Push, NoHealth)); got.Worst != Push {
			t.Errorf("a push is the worst of %+v", got)
		}
		if got := Count(of(OnTrack, NoHealth)); got.Worst != OnTrack {
			t.Errorf("on track is the worst of %+v", got)
		}
	})

	t.Run("rollup_of_nothing", func(t *testing.T) {
		t.Parallel()
		if got := Count(nil); got != (Rollup{Worst: NoHealth}) {
			t.Errorf("nothing rolls up to %+v", got)
		}
		if got := Count(of(NoHealth, NoHealth, "")); got != (Rollup{None: 3, Worst: NoHealth}) {
			t.Errorf("only none rolls up to %+v", got)
		}
	})
}
