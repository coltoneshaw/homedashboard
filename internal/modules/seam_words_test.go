package modules_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// TestTheSeamsWordsAreTheKernels holds the words an offer states as plain
// strings in internal/home equal to the kernel's. internal/home cannot import
// score or types, so this package, which may import both sides, is where
// the two are compared.
func TestTheSeamsWordsAreTheKernels(t *testing.T) {
	t.Parallel()
	pairs := []struct {
		name       string
		seam, kern string
	}{
		{"shape total", home.GoalShapeTotal, string(score.ShapeTotal)},
		{"shape level", home.GoalShapeLevel, string(score.ShapeLevel)},
		{"at least", home.GoalAtLeast, string(score.AtLeast)},
		{"at most", home.GoalAtMost, string(score.AtMost)},
		{"latest", home.GoalLatest, string(score.Latest)},
		{"best", home.GoalBest, string(score.Best)},
		{"count sum", home.GoalCountSum, string(score.CountSum)},
		{"count days", home.GoalCountDays, string(score.CountDays)},
		{"frame by date", home.GoalFrameByDate, string(score.FrameByDate)},
		{"frame year", home.GoalFrameYear, string(score.FrameYear)},
		{"frame repeating", home.GoalFrameRepeating, string(score.FrameRepeating)},
		{"frame open", home.GoalFrameOpen, string(score.FrameOpen)},
		{"period day", home.GoalPeriodDay, string(score.PeriodDay)},
		{"period week", home.GoalPeriodWeek, string(score.PeriodWeek)},
		{"period month", home.GoalPeriodMonth, string(score.PeriodMonth)},
		{"period year", home.GoalPeriodYear, string(score.PeriodYear)},
		{"rhythm each", home.GoalRhythmEach, string(score.RhythmEach)},
		{"rhythm day", home.GoalRhythmDay, string(score.RhythmDay)},
		{"rhythm week", home.GoalRhythmWeek, string(score.RhythmWeek)},
		{"rhythm month", home.GoalRhythmMonth, string(score.RhythmMonth)},
		{"rhythm quarter", home.GoalRhythmQuarter, string(score.RhythmQuarter)},
		{"rhythm year", home.GoalRhythmYear, string(score.RhythmYear)},
		{"rhythm whole", home.GoalRhythmWhole, string(score.RhythmWhole)},
		{"hand none", home.GoalHandNone, string(types.HandNone)},
		{"hand beside", home.GoalHandBeside, string(types.HandBeside)},
	}
	for _, p := range pairs {
		t.Run(p.name, func(t *testing.T) {
			t.Parallel()
			if p.seam != p.kern {
				t.Errorf("the seam says %q where the kernel says %q", p.seam, p.kern)
			}
		})
	}
}
