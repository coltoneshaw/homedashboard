package score

import "testing"

// TestAWhollySkippedWeekShowsItsOwnTarget holds the number a reader is shown
// for a weekly total whose running week is skipped from end to end: the
// goal's own target, never "of 0". Sunday evening and Monday morning are the
// two ends of a week; Monday 4 January 2027 begins the skipped one.
func TestAWhollySkippedWeekShowsItsOwnTarget(t *testing.T) {
	t.Parallel()
	week := Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("0.1"),
		Frame: FrameRepeating, Period: PeriodWeek, Rhythm: RhythmWeek,
		StartOn: day("2026-12-07"),
	}
	away := []Skip{{From: day("2027-01-04"), To: day("2027-01-10")}}
	miles := []Entry{add("2027-01-05", "5")}
	cases := []scoreCase{
		{name: "sunday_evening_of_the_skipped_week", def: week, trk: target("15"), skips: away, moments: at("2027-01-10", miles,
			running("5", "15"))},
		{name: "monday_morning_after_it", def: week, trk: target("15"), skips: away, moments: at("2027-01-11", miles,
			running("0", "15"))},
	}
	runCases(t, cases)
}
