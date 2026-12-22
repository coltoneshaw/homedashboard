package score

import (
	"slices"
	"testing"
)

// wrensLog is Wren's reading log: a count, open ended, with a target of 100
// (an open-ended goal has no status with or without one), from Monday 4
// January 2027.
func wrensLog() Definition {
	return Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
		Frame: FrameOpen, Rhythm: RhythmWhole, StartOn: day("2027-01-04"),
	}
}

// Group L: a goal with no status shows the streak instead.
func TestAGoalWithNoStatus(t *testing.T) {
	t.Parallel()
	runCases(t, groupL())
}

// groupL is group L's cases.
func groupL() []scoreCase {
	read := []Entry{add("2027-01-05", "30"), add("2027-01-13", "20"), add("2027-01-21", "25")}
	fromWednesday := with(wrensLog(), func(d *Definition) { d.StartOn = day("2027-01-06") })
	noTarget := Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
		Frame: FrameRepeating, Period: PeriodMonth, Rhythm: RhythmMonth, StartOn: day("2027-01-01"),
	}
	janAndFeb := []Entry{add("2027-01-15", "4"), add("2027-02-15", "2")}
	cases := []scoreCase{
		{name: "three_weeks_running", moments: at("2027-01-27", read,
			family(FamilyNone), health(NoHealth, ReasonNone), streak(3, 3), record(Hit, Hit, Hit), missedLast(false), noCatchUp, noAsk)},
		{name: "an_empty_week_ends_it", moments: at("2027-02-01", read,
			streak(0, 3), record(Hit, Hit, Hit, Missed), health(NoHealth, ReasonNone), missedLast(false))},
		{name: "the_running_week_counts_once_it_holds_an_entry", moments: at("2027-01-27", slices.Concat(read, []Entry{add("2027-01-26", "5")}),
			streak(4, 4))},
		{name: "a_first_part_week_counts_when_it_holds_an_entry", def: fromWednesday, moments: at("2027-01-13",
			[]Entry{add("2027-01-07", "10"), add("2027-01-12", "10")},
			record(Hit), markIs(0, "2027-01-06", "2027-01-10", Hit), streak(2, 2))},
		{name: "a_first_part_week_is_left_out_when_empty", def: fromWednesday, moments: at("2027-01-13",
			[]Entry{add("2027-01-12", "10")}, record(LeftOut), streak(1, 1))},
		{name: "a_skipped_week_is_stepped_over", skips: []Skip{{From: day("2027-01-11"), To: day("2027-01-17")}}, moments: at("2027-01-25",
			[]Entry{add("2027-01-05", "30"), add("2027-01-21", "25")}, record(Hit, Skipped, Hit), streak(2, 2))},
		{name: "a_total_with_no_target_counts_its_own_period", def: noTarget, trk: Track{}, moments: []moment{
			{on: "2027-03-10", entries: janAndFeb, want: []check{streak(2, 2), running("0", "0"), health(NoHealth, ReasonNone), record(Hit, Hit)}},
			{on: "2027-03-10", entries: slices.Concat(janAndFeb, []Entry{add("2027-03-05", "3")}), want: []check{streak(3, 3), running("3", "0"), health(NoHealth, ReasonNone)}},
		}},
	}
	for i := range cases {
		if cases[i].def == (Definition{}) {
			cases[i].def, cases[i].trk = wrensLog(), target("100")
		}
	}
	return cases
}

// TestTheActivityStreakAtTheEdges holds what group L does not reach: a goal
// past its end, a goal before it starts, and the goals that have none.
func TestTheActivityStreakAtTheEdges(t *testing.T) {
	t.Parallel()
	byDate := Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
		Frame: FrameByDate, Rhythm: RhythmWhole, StartOn: day("2027-01-04"), DueOn: day("2027-01-20"),
	}
	cases := []scoreCase{
		// A total by a date with no target has no status. Its last week is
		// cut short by the end date: a hit with an entry, left out without.
		{name: "past the end there is no running week", def: byDate, trk: Track{}, moments: []moment{
			{on: "2027-02-01", entries: []Entry{add("2027-01-05", "1"), add("2027-01-12", "1"), add("2027-01-19", "1")}, want: []check{
				family(FamilyNone), record(Hit, Hit, Hit), markIs(2, "2027-01-18", "2027-01-20", Hit), streak(3, 3),
			}},
			{on: "2027-02-01", entries: []Entry{add("2027-01-05", "1"), add("2027-01-12", "1")}, want: []check{record(Hit, Hit, LeftOut), streak(2, 2)}},
		}},
		{name: "before it starts", def: wrensLog(), trk: target("100"), moments: at("2027-01-01", nil, noStreak)},
		{
			name: "a level with no end counts its readings", trk: Track{HasTarget: true, Start: q("65"), Target: q("100")}, def: best(),
			moments: at("2027-01-27", lifts(), streak(3, 3), record(Hit, Hit, Hit), health(NoHealth, ReasonNone)),
		},
	}
	runCases(t, cases)
}
