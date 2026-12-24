package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

func TestStreakLabelIsTheWholePhrase(t *testing.T) {
	t.Parallel()
	repeating := func(p score.Period) score.Definition {
		return score.Definition{Frame: score.FrameRepeating, Period: p}
	}
	for _, tc := range []struct {
		name string
		n    int
		def  score.Definition
		want string
	}{
		{"weeks", 5, repeating(score.PeriodWeek), "5 week streak"},
		{"one week", 1, repeating(score.PeriodWeek), "1 week streak"},
		{"days", 3, repeating(score.PeriodDay), "3 day streak"},
		{"months", 2, repeating(score.PeriodMonth), "2 month streak"},
		{"one year", 1, repeating(score.PeriodYear), "1 year streak"},
		{"not repeating counts weeks", 4, score.Definition{}, "4 week streak"},
		{"none yet", 0, repeating(score.PeriodWeek), "0 week streak"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := streakLabel(tc.n, tc.def); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBesideReadsTheTargetOrTheUnit(t *testing.T) {
	t.Parallel()
	w := wording{unit: "pull-ups"}
	for _, tc := range []struct {
		name        string
		current, of quantity.Quantity
		hasTarget   bool
		headingDown bool
		want        string
	}{
		{"a total with a target", *whole(4), *whole(5), true, false, "of 5 pull-ups"},
		{"a total with no target", *whole(4), 0, false, false, "pull-ups"},
		{"a total of one", *whole(1), *whole(1), true, false, "of 1 pull-up"},
		{"a level heading down", *whole(14), *whole(10), true, true, "heading to 10 pull-ups"},
		{"a level with no target", *whole(14), 0, false, false, "pull-ups"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := w.beside(tc.current, tc.of, tc.hasTarget, tc.headingDown); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
