package goals

import (
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
)

// The two definitions the tables of 03 section 15 are about: a count by a
// date, which adds up, and a weekly habit, which stands alone.
var (
	addsUpMonthly = score.Definition{Shape: score.ShapeTotal, Frame: score.FrameYear, Rhythm: score.RhythmMonth}
	weeklyHabit   = score.Definition{Shape: score.ShapeTotal, Frame: score.FrameRepeating, Period: score.PeriodWeek, Rhythm: score.RhythmWeek}
	onFixedDays   = score.Definition{Shape: score.ShapeTotal, Frame: score.FrameRepeating, Period: score.PeriodWeek, Weekdays: 1 | 4 | 16}
)

func TestToneFollowsTheRule(t *testing.T) {
	t.Parallel()
	addsUp := func(h score.Health, r score.Reason) score.Facts {
		return score.Facts{Family: score.FamilyAddsUp, Health: h, Reason: r}
	}
	alone := func(h score.Health, r score.Reason) score.Facts {
		return score.Facts{Family: score.FamilyStandsAlone, Health: h, Reason: r}
	}
	for _, tc := range []struct {
		name  string
		facts score.Facts
		def   score.Definition
		label string
		tone  string
	}{
		// 03 section 15.1, a goal that adds up.
		{"adds up, not started", addsUp(score.NoHealth, score.ReasonNotStarted), addsUpMonthly, "Not started", toneQuiet},
		{"adds up, on track", addsUp(score.OnTrack, score.ReasonNone), addsUpMonthly, "On track", toneCalm},
		{"adds up, done", addsUp(score.OnTrack, score.ReasonDone), addsUpMonthly, "Done this month", toneCalm},
		{"adds up, reached", addsUp(score.OnTrack, score.ReasonReached), addsUpMonthly, "Reached", toneGood},
		{"adds up, push", addsUp(score.Push, score.ReasonNone), addsUpMonthly, "Needs a push", toneAttention},
		{"adds up, behind", addsUp(score.Behind, score.ReasonNone), addsUpMonthly, "Behind", toneAlert},
		{"adds up, overdue", addsUp(score.Behind, score.ReasonOverdue), addsUpMonthly, "Overdue", toneAlert},
		{"adds up, below the floor", addsUp(score.Behind, score.ReasonBelowFloor), addsUpMonthly, "Below the floor", toneAlert},
		{"adds up, the wrong way", addsUp(score.Behind, score.ReasonWrongWay), addsUpMonthly, "Behind", toneAlert},
		{"adds up, over", addsUp(score.Over, score.ReasonNone), addsUpMonthly, "Over", toneAttention},
		{"adds up, a cap passed", addsUp(score.Over, score.ReasonCapPassed), addsUpMonthly, "Over this month", toneAttention},

		// 03 section 15.2, a goal that stands alone.
		{"alone, not started", alone(score.NoHealth, score.ReasonNotStarted), weeklyHabit, "Not started", toneQuiet},
		{"alone, on track", alone(score.OnTrack, score.ReasonNone), weeklyHabit, "On track", toneCalm},
		{"alone, done", alone(score.OnTrack, score.ReasonDone), weeklyHabit, "Done this week", toneCalm},
		{"alone, push", alone(score.Push, score.ReasonMissedRun), weeklyHabit, "Pick it back up", toneAttention},
		{"alone, behind", alone(score.Behind, score.ReasonMissedRun), weeklyHabit, "Start a new streak", toneAttention},
		{"alone, a cap passed", alone(score.Over, score.ReasonCapPassed), weeklyHabit, "Over this week", toneAttention},

		// A habit on fixed days is worded as one that stands alone, whatever
		// its family.
		{"fixed days, behind", addsUp(score.Behind, score.ReasonNone), onFixedDays, "Start a new streak", toneAttention},

		// 03 section 15.3: no status, no chip.
		{"no status", score.Facts{Family: score.FamilyNone, Health: score.NoHealth}, addsUpMonthly, "", toneQuiet},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			label, tone := chip(tc.facts, tc.def, false)
			if label != tc.label || tone != tc.tone {
				t.Errorf("chip is %q in %s, want %q in %s", label, tone, tc.label, tc.tone)
			}
		})
	}
}

func TestWordsNeverScold(t *testing.T) {
	t.Parallel()
	healths := []score.Health{score.OnTrack, score.Push, score.Behind, score.Over, score.NoHealth}
	reasons := []score.Reason{
		score.ReasonNone, score.ReasonNotStarted, score.ReasonDone, score.ReasonReached, score.ReasonOverdue,
		score.ReasonBelowFloor, score.ReasonWrongWay, score.ReasonCapPassed, score.ReasonMissedRun,
	}
	for _, def := range []score.Definition{weeklyHabit, onFixedDays} {
		for _, h := range healths {
			for _, r := range reasons {
				label, tone := chip(score.Facts{Family: score.FamilyStandsAlone, Health: h, Reason: r}, def, false)
				lower := strings.ToLower(label)
				for _, word := range []string{"failed", "missed", "behind", "!"} {
					if strings.Contains(lower, word) {
						t.Errorf("%s (%s) reads %q, which says %q", h, r, label, word)
					}
				}
				if tone == toneAlert {
					t.Errorf("%s (%s) is drawn in alert; a goal that stands alone never is", h, r)
				}
			}
		}
	}
}
