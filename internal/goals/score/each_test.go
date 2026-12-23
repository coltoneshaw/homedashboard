package score

import (
	"slices"
	"testing"
)

// mondayAndWednesday is Finn's class: a habit on Monday and Wednesday from
// Monday 4 January 2027. Its target is its two days, whatever the track holds.
func mondayAndWednesday() Definition {
	return Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountDays, Step: q("1"),
		Frame: FrameRepeating, Period: PeriodWeek, Rhythm: RhythmEach, Weekdays: 1 | 4,
		StartOn: day("2027-01-04"),
	}
}

// weekOne is both days of the first week ticked, and then the ticks given.
func weekOne(more ...string) []Entry {
	return append(ticksOn("2027-01-04", "2027-01-06"), ticksOn(more...)...)
}

// threeAWeek is group C's habit: three times a week on any days, counted by
// the day, from Monday 4 January 2027. It stands alone.
func threeAWeek() Definition {
	return Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountDays, Step: q("1"),
		Frame: FrameRepeating, Period: PeriodWeek, Rhythm: RhythmWeek,
		StartOn: day("2027-01-04"),
	}
}

// Group C: three times a week (stands alone), and fixed days with no
// make-up day (adds up inside the week).
func TestThreeTimesAWeekAndFixedDays(t *testing.T) {
	t.Parallel()
	runCases(t, groupC())
	runCases(t, fixedDayEdges())
}

// groupC is group C's cases: the first table, then Finn's class.
func groupC() []scoreCase {
	weekOneThree := ticksOn("2027-01-05", "2027-01-06", "2027-01-08")
	weekTwoTwo := append(slices.Clone(weekOneThree), ticksOn("2027-01-12", "2027-01-14")...)
	anyDays := []scoreCase{
		{name: "none_yet_this_week", moments: at("2027-01-13", weekOneThree,
			family(FamilyStandsAlone), health(OnTrack, ReasonNone), running("0", "3"), streak(1, 1), record(Hit))},
		{name: "one_on_saturday_changes_nothing", moments: at("2027-01-16", append(slices.Clone(weekOneThree), tick("2027-01-12")),
			health(OnTrack, ReasonNone), running("1", "3"), ask("2", "2027-01-17"))},
		{name: "two_of_three_is_a_miss", moments: at("2027-01-18", weekTwoTwo,
			health(OnTrack, ReasonNone), record(Hit, Missed), missedLast(true), streak(0, 1))},
		{name: "done_this_week", moments: at("2027-01-22", append(slices.Clone(weekTwoTwo), ticksOn("2027-01-18", "2027-01-20", "2027-01-22")...),
			health(OnTrack, ReasonDone), streak(1, 1), met(true), missedLast(false))},
		{name: "two_ticks_on_one_day_count_once", moments: at("2027-01-06", ticksOn("2027-01-05", "2027-01-05", "2027-01-06"),
			running("2", "3"), done("2"), of("3"))},
		{name: "two_short_weeks_in_a_row", moments: at("2027-01-25", append(slices.Clone(weekTwoTwo), tick("2027-01-19")),
			health(Push, ReasonMissedRun), record(Hit, Missed, Missed))},
	}
	for i := range anyDays {
		anyDays[i].def, anyDays[i].trk = threeAWeek(), target("3")
	}

	wednesdayOff := []Skip{{From: day("2027-01-13"), To: day("2027-01-13")}}
	cases := []scoreCase{
		{name: "monday_is_not_due_while_it_runs", moments: at("2027-01-11", weekOne(),
			family(FamilyAddsUp), due("0"), done("0"), of("2"), health(OnTrack, ReasonNone),
			running("0", "2"), runningIn("2027-01-11", "2027-01-17"), ask("1", "2027-01-11"), share("1"))},
		{name: "a_missed_monday_is_a_push_from_tuesday", moments: at("2027-01-12", weekOne(),
			due("1"), done("0"), short(1000), health(Push, ReasonNone), ask("1", "2027-01-13"))},
		// The Thursday tick is in no fact: not done, not the last entry.
		{name: "a_thursday_tick_does_not_make_up_a_missed_monday", moments: at("2027-01-14", weekOne("2027-01-13", "2027-01-14"),
			due("2"), done("1"), running("1", "2"), met(false), short(1000), health(Push, ReasonNone), noAsk,
			lastOn("2027-01-13"), perMilleIs(500), duePerMille(1000))},
		{name: "a_late_tick_dated_monday_is_mondays", moments: at("2027-01-14", weekOne("2027-01-13", "2027-01-11"),
			due("2"), done("2"), short(0), health(OnTrack, ReasonDone), running("2", "2"), met(true), noAsk, reached(false))},
		{name: "neither_by_thursday_is_behind_and_monday_starts_clean", moments: []moment{
			{on: "2027-01-14", entries: weekOne(), want: []check{due("2"), done("0"), short(2000), health(Behind, ReasonNone), noAsk}},
			{on: "2027-01-18", entries: weekOne(), want: []check{
				due("0"), done("0"), health(OnTrack, ReasonNone), running("0", "2"), ask("1", "2027-01-18"),
				record(Hit, Missed), missedLast(true), streak(0, 1),
			}},
		}},
		{name: "a_skipped_scheduled_day_is_not_an_item", skips: wednesdayOff, moments: []moment{
			{on: "2027-01-14", entries: weekOne("2027-01-11"), want: []check{due("1"), done("1"), of("1"), running("1", "1"), health(OnTrack, ReasonDone), noAsk, streak(2, 2)}},
			{on: "2027-01-18", entries: weekOne("2027-01-11"), want: []check{due("0"), health(OnTrack, ReasonNone), running("0", "2"), record(Hit, Hit), streak(2, 2), missedLast(false)}},
		}},
		// Three ticks, one of them on a scheduled day.
		{name: "a_missed_day_misses_the_week", moments: []moment{
			{on: "2027-01-16", entries: weekOne("2027-01-13", "2027-01-14", "2027-01-15"), want: []check{due("2"), done("1"), health(Push, ReasonNone), lastOn("2027-01-13")}},
			{on: "2027-01-18", entries: weekOne("2027-01-13", "2027-01-14", "2027-01-15"), want: []check{
				due("0"), done("0"), health(OnTrack, ReasonNone), running("0", "2"), lastOn("2027-01-13"),
				record(Hit, Missed), streak(0, 1), missedLast(true),
			}},
		}},
	}
	for i := range cases {
		cases[i].def, cases[i].trk = mondayAndWednesday(), target("3")
	}
	return slices.Concat(anyDays, cases)
}

// fixedDayEdges is what group C's named cases do not reach for fixed days.
func fixedDayEdges() []scoreCase {
	return []scoreCase{
		{
			name: "the target is the weekdays whatever the track holds", def: mondayAndWednesday(), trk: Track{},
			moments: at("2027-01-07", weekOne(), family(FamilyAddsUp), of("2"), done("2"), health(OnTrack, ReasonDone),
				func(t *testing.T, f Facts) {
					t.Helper()
					if !f.HasTarget {
						t.Error("a habit on fixed days has no target")
					}
				}),
		},
		{name: "nothing ticked yet", def: mondayAndWednesday(), trk: target("2"), moments: []moment{
			{on: "2027-01-04", want: []check{due("0"), health(NoHealth, ReasonNotStarted), ask("1", "2027-01-04")}},
			{on: "2027-01-05", want: []check{due("1"), health(Push, ReasonNone)}},
			// A tick on a day that is not scheduled does not start it.
			{on: "2027-01-11", entries: ticksOn("2027-01-05"), want: []check{due("0"), health(NoHealth, ReasonNotStarted)}},
		}},
		// Started on a Wednesday: the first week still asks for both its
		// scheduled days, and only Wednesday can come due.
		{
			name: "a week clipped by the start", def: with(mondayAndWednesday(), func(d *Definition) { d.StartOn = day("2027-01-06") }), trk: target("2"),
			moments: at("2027-01-07", nil, of("2"), due("1"), health(Push, ReasonNone), runningIn("2027-01-06", "2027-01-10"), noAsk),
		},
		// Ends on a Monday: past it there is no running week and no ask. The
		// last week still asks for both its scheduled days.
		{name: "past its end date", def: with(mondayAndWednesday(), func(d *Definition) { d.DueOn = day("2027-01-11") }), trk: target("2"), moments: []moment{
			{on: "2027-01-11", entries: weekOne(), want: []check{of("2"), running("0", "2"), ask("1", "2027-01-11")}},
			{on: "2027-01-20", entries: weekOne(), want: []check{of("2"), due("1"), health(Push, ReasonNone), noRunning, noAsk}},
		}},
		{
			name: "a week with every scheduled day skipped", def: mondayAndWednesday(), trk: target("2"),
			skips:   []Skip{{From: day("2027-01-11"), To: day("2027-01-17")}},
			moments: at("2027-01-14", weekOne(), of("0"), due("0"), health(OnTrack, ReasonNone), noAsk, perMilleIs(0)),
		},
		{
			name: "the last tick of the goal before", def: mondayAndWednesday(), trk: Track{BeforeLastOn: day("2026-12-30")},
			moments: at("2027-01-05", ticksOn("2027-01-05"), lastOn("2026-12-30")),
		},
	}
}

// yearOfTrips is four trips in 2027, counted each one: one comes due at the
// end of 1 April, 1 July, 30 September and 31 December.
func yearOfTrips() Definition {
	return Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
		Frame: FrameYear, Rhythm: RhythmEach,
		StartOn: day("2027-01-01"), DueOn: day("2027-12-31"),
	}
}

// TestEachOne holds a total and a level counted item by item: group H's
// four trips, and the edges of the spread.
func TestEachOne(t *testing.T) {
	t.Parallel()
	runCases(t, eachOneCases())

	t.Run("a spread of nothing", func(t *testing.T) {
		t.Parallel()
		trip := []Entry{add("2027-02-14", "1")}
		f := Score(yearOfTrips(), target("0"), nil, trip, nil, nil, day("2027-05-01"))
		for _, want := range []check{due("0"), of("0"), health(OnTrack, ReasonReached), noAsk} {
			want(t, f)
		}
	})
}

// eachOneCases is group H's four trips and the edges of the spread.
func eachOneCases() []scoreCase {
	trip := []Entry{add("2027-02-14", "1")}
	march := []Skip{{From: day("2027-03-01"), To: day("2027-03-31")}}
	cases := []scoreCase{
		{name: "four_trips_in_a_year", def: yearOfTrips(), trk: target("4"), moments: []moment{
			{on: "2027-04-01", want: []check{family(FamilyAddsUp), due("0"), health(NoHealth, ReasonNotStarted), ask("1", "2027-04-01"), share("1")}},
			{on: "2027-04-02", want: []check{due("1"), short(1000), health(Push, ReasonNone)}},
			{on: "2027-07-02", want: []check{due("2"), short(2000), health(Behind, ReasonNone), duePerMille(500)}},
			{on: "2027-07-02", entries: trip, want: []check{due("2"), done("1"), of("4"), perMilleIs(250), short(1000), health(Push, ReasonNone), ask("1", "2027-07-01"), noRunning}},
			{on: "2027-10-01", entries: trip, want: []check{due("3"), health(Behind, ReasonNone), ask("1", "2027-07-01")}},
			{on: "2027-12-31", entries: trip, want: []check{due("3")}},
			{on: "2028-01-01", entries: trip, want: []check{due("4"), health(Behind, ReasonOverdue)}},
			{on: "2027-10-01", entries: []Entry{add("2027-02-14", "4")}, want: []check{health(OnTrack, ReasonReached), reached(true), noAsk}},
		}},
		// With March skipped there are 334 days to spread over, and the first
		// trip is due at the end of the 83rd of them: 59 in January and
		// February, then the 24th day of April.
		{name: "skipped days are not days to spread over", def: yearOfTrips(), trk: target("4"), skips: march, moments: []moment{
			{on: "2027-04-24", want: []check{due("0"), ask("1", "2027-04-24")}},
			{on: "2027-04-25", want: []check{due("1"), health(Push, ReasonNone)}},
		}},
		{
			name: "every day skipped", def: yearOfTrips(), trk: target("4"),
			skips: []Skip{{From: day("2027-01-01"), To: day("2027-12-31")}}, moments: []moment{
				{on: "2027-08-01", want: []check{due("0"), health(NoHealth, ReasonNotStarted), ask("1", "2027-12-31")}},
				{on: "2027-08-01", entries: trip, want: []check{due("0"), health(NoHealth, ReasonNone), ask("1", "2027-12-31")}},
			},
		},
		// Two a year, each one, inside a repeating year: the first is due at
		// the end of the 182nd day, 1 July, and the year starts clean.
		{
			name: "two a year in a repeating year", trk: target("2"),
			def: Definition{
				Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
				Frame: FrameRepeating, Period: PeriodYear, Rhythm: RhythmEach, StartOn: day("2027-01-01"),
			},
			moments: []moment{
				{on: "2027-07-01", want: []check{due("0"), health(NoHealth, ReasonNotStarted)}},
				{on: "2027-07-02", want: []check{due("1"), health(Push, ReasonNone)}},
				{on: "2027-07-02", entries: []Entry{add("2027-03-03", "2")}, want: []check{health(OnTrack, ReasonDone), reached(false), noAsk}},
				{on: "2028-01-01", entries: []Entry{add("2027-03-03", "1")}, want: []check{due("0"), done("0"), health(OnTrack, ReasonNone), ask("1", "2028-07-01")}},
			},
		},
		// A step of half a unit: 2.5 is five items, and 1.2 done is two.
		{
			name: "an amount is so many steps of the unit", trk: target("2.5"),
			def: with(yearOfTrips(), func(d *Definition) { d.Step = q("0.5") }),
			moments: at("2027-12-01", []Entry{add("2027-05-05", "1.2")},
				due("2"), share("0.5"), done("1.2"), short(2000), health(Behind, ReasonNone), ask("0.5", "2027-08-07")),
		},
		// More items than days, six over three: three come due at the end of
		// the first day, two at the end of the second, the last on the third.
		{
			name: "more items than days", trk: target("6"),
			def: with(yearOfTrips(), func(d *Definition) { d.DueOn = day("2027-01-03") }), moments: []moment{
				{on: "2027-01-01", want: []check{due("0"), ask("1", "2027-01-01")}},
				{on: "2027-01-02", want: []check{due("3")}},
				{on: "2027-01-03", want: []check{due("5"), health(Behind, ReasonNone)}},
			},
		},
		// A level counted each one: 1,000 to 1,004 by the end of 2027.
		{
			name: "a level by each one", trk: Track{HasTarget: true, Start: q("1000"), Target: q("1004")},
			def: with(yearOfTrips(), func(d *Definition) { d.Shape, d.Direction, d.Counting, d.Aggregate = ShapeLevel, "", "", Latest }),
			moments: at("2027-07-02", []Entry{add("2027-02-14", "1001")},
				current("1001"), done("1"), of("4"), due("2"), health(Push, ReasonNone), ask("1", "2027-07-01")),
		},
	}
	return cases
}
