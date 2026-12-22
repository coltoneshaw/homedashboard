package score

import (
	"reflect"
	"slices"
	"testing"
)

// record is the outcomes of the record, oldest first.
func record(want ...Outcome) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		got := make([]Outcome, 0, len(f.Record))
		for _, m := range f.Record {
			got = append(got, m.Outcome)
		}
		if !slices.Equal(got, want) {
			t.Errorf("record is %v, want %v", got, want)
		}
	}
}

// markIs is one mark of the record, counted from the oldest.
func markIs(i int, from, to string, want Outcome) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if i >= len(f.Record) {
			t.Fatalf("the record holds %d marks, want mark %d", len(f.Record), i)
		}
		if got := f.Record[i]; got != (Mark{From: day(from), To: day(to), Outcome: want}) {
			t.Errorf("mark %d is %s to %s %q, want %s to %s %q", i, got.From, got.To, got.Outcome, from, to, want)
		}
	}
}

// streak is the streak and the best one.
func streak(count, best int) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.Streak != (Streak{Count: count, Best: best}) {
			t.Errorf("streak is %+v, want %d, best %d", f.Streak, count, best)
		}
	}
}

func missedLast(want bool) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.MissedLast != want {
			t.Errorf("missed last is %t, want %t", f.MissedLast, want)
		}
	}
}

func noCatchUp(t *testing.T, f Facts) {
	t.Helper()
	if f.CatchUp != nil {
		t.Errorf("catch-up is %+v, want none", *f.CatchUp)
	}
}

func noCaughtUpMark(t *testing.T, f Facts) {
	t.Helper()
	for _, m := range f.Record {
		if m.Outcome == CaughtUp {
			t.Errorf("the record holds a caught-up mark: %v", f.Record)
		}
	}
}

// Group B: ten miles a week (stands alone).
func TestTenMilesAWeek(t *testing.T) {
	t.Parallel()
	runCases(t, groupB())

	t.Run("a target of nothing leaves a week out", func(t *testing.T) {
		t.Parallel()
		// Three sessions a week with five days of one skipped: 3 x 2 / 7
		// is 0.857, down to nothing, so that week is neither hit nor missed.
		skips := []Skip{{From: day("2027-01-11"), To: day("2027-01-15")}}
		f := Score(threeAWeek(), target("3"), nil, ticksOn("2027-01-04", "2027-01-05", "2027-01-06"), nil, skips, day("2027-01-18"))
		for _, want := range []check{record(Hit, LeftOut), streak(1, 1), missedLast(false)} {
			want(t, f)
		}
	})

	t.Run("the slide falls back to two and three", func(t *testing.T) {
		t.Parallel()
		for _, s := range []Slide{{}, {PushAfter: 3, BehindAfter: 3}, {PushAfter: 2}, {PushAfter: 2, BehindAfter: 13}} {
			if push, behind := thresholds(s); push != 2 || behind != 3 {
				t.Errorf("%+v reads %d and %d, want 2 and 3", s, push, behind)
			}
		}
		if push, behind := thresholds(Slide{PushAfter: 1, BehindAfter: 12}); push != 1 || behind != 12 {
			t.Errorf("a slide in order reads %d and %d", push, behind)
		}
	})
}

// groupB is group B's cases: Jo's ten miles a week from Monday 4 January
// 2027, step 0.1.
func groupB() []scoreCase {
	weeks := func(miles ...string) []Entry {
		out := make([]Entry, 0, len(miles))
		for i, m := range miles {
			out = append(out, add(day("2027-01-06").AddDays(7*i).String(), m))
		}
		return out
	}
	weekThreeOff := []Skip{{From: day("2027-01-18"), To: day("2027-01-24")}}
	fromWednesday := with(tenMilesAWeek(), func(d *Definition) { d.StartOn = day("2027-01-06") })
	endsWednesday := with(tenMilesAWeek(), func(d *Definition) { d.DueOn = day("2027-03-10") })

	cases := []scoreCase{
		{name: "first_week_nothing_yet", moments: at("2027-01-06", nil,
			family(FamilyStandsAlone), health(NoHealth, ReasonNotStarted), running("0", "10"), noStreak, ask("10", "2027-01-10"))},
		{name: "after_a_week_that_was_hit", moments: at("2027-01-14", weeks("10"),
			health(OnTrack, ReasonNone), streak(1, 1), record(Hit), markIs(0, "2027-01-04", "2027-01-10", Hit))},
		{name: "nine_of_ten_is_a_miss_and_the_week_starts_clean", moments: at("2027-01-18", weeks("10", "9"),
			health(OnTrack, ReasonNone), record(Hit, Missed), missedLast(true), streak(0, 1),
			running("0", "10"), runningIn("2027-01-18", "2027-01-24"), noCatchUp)},
		{name: "the_words_go_after_thursday", moments: at("2027-01-22", weeks("10", "9", "4"),
			health(OnTrack, ReasonNone), missedLast(false), running("4", "10"), ask("6", "2027-01-24"),
			done("4"), of("10"), perMilleIs(400), share("10"))},
		{name: "two_misses_in_a_row", moments: at("2027-01-25", weeks("10", "9", "7"),
			health(Push, ReasonMissedRun), missedLast(true), record(Hit, Missed, Missed))},
		{name: "one_hit_clears_it_mid_week", moments: at("2027-01-28", weeks("10", "9", "7", "10"),
			health(OnTrack, ReasonDone), streak(1, 1), missedLast(false), met(true), ask("0", "2027-01-31"))},
		{name: "three_misses_in_a_row", moments: at("2027-02-01", weeks("10", "9", "7", "0"),
			health(Behind, ReasonMissedRun))},
		{name: "a_skipped_week_is_stepped_over", skips: weekThreeOff, moments: at("2027-02-01", weeks("10", "9", "0", "6"),
			health(Push, ReasonMissedRun), record(Hit, Missed, Skipped, Missed))},
		{name: "nine_point_nine_is_a_miss", moments: at("2027-01-18", weeks("10", "9.9"),
			record(Hit, Missed))},
		{name: "a_late_entry_turns_a_miss_into_a_hit", moments: at("2027-01-18", append(weeks("10", "9"), add("2027-01-17", "1")),
			record(Hit, Hit), streak(2, 2), missedLast(false))},
		// The first window is Wednesday to Sunday: 10 x 5 / 7 = 7.142, down
		// to 7.1.
		{name: "a_goal_started_on_a_wednesday", def: fromWednesday, moments: []moment{
			{on: "2027-01-08", entries: []Entry{add("2027-01-07", "7.1")}, want: []check{runningIn("2027-01-06", "2027-01-10"), running("7.1", "7.1"), met(true)}},
			{on: "2027-01-11", entries: []Entry{add("2027-01-07", "7.1")}, want: []check{
				record(LeftOut), markIs(0, "2027-01-06", "2027-01-10", LeftOut), streak(0, 0), health(OnTrack, ReasonNone), running("0", "10"),
			}},
		}},
		// Friday to Sunday of week 2 not time: 10 x 4 / 7 = 5.714, down to 5.7.
		{name: "a_week_partly_skipped", skips: []Skip{{From: day("2027-01-15"), To: day("2027-01-17")}}, moments: []moment{
			{on: "2027-01-14", entries: weeks("10"), want: []check{running("0", "5.7")}},
			{on: "2027-01-18", entries: weeks("10", "6"), want: []check{record(Hit, Hit), streak(2, 2)}},
		}},
		// The last window is Monday to Wednesday: 10 x 3 / 7 = 4.285, down to 4.2.
		{name: "a_goal_that_ends_mid_week", def: endsWednesday, moments: []moment{
			{on: "2027-03-09", entries: []Entry{add("2027-03-08", "4.2")}, want: []check{runningIn("2027-03-08", "2027-03-10"), running("4.2", "4.2")}},
			{on: "2027-03-11", entries: []Entry{add("2027-03-08", "4.2")}, want: []check{
				markIs(9, "2027-03-08", "2027-03-10", LeftOut), noRunning, noAsk, done("4.2"), of("4.2"), missedLast(false),
			}},
		}},
	}
	for i := range cases {
		if cases[i].def == (Definition{}) {
			cases[i].def = tenMilesAWeek()
		}
		cases[i].trk = target("10")
	}
	return cases
}

// Group D: twenty minutes a day (stands alone).
func TestTwentyMinutesADay(t *testing.T) {
	t.Parallel()
	runCases(t, groupD())
}

// groupD is group D's cases: twenty minutes a day from 4 January 2027.
func groupD() []scoreCase {
	daily := Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
		Frame: FrameRepeating, Period: PeriodDay, Rhythm: RhythmDay,
		StartOn: day("2027-01-04"),
	}
	minutes := func(each ...string) []Entry {
		out := make([]Entry, 0, len(each))
		for i, m := range each {
			if m != "0" {
				out = append(out, add(day("2027-01-04").AddDays(i).String(), m))
			}
		}
		return out
	}
	cases := []scoreCase{
		{name: "today_is_never_counted", moments: at("2027-01-05", minutes("20", "0"),
			family(FamilyStandsAlone), health(OnTrack, ReasonNone), running("0", "20"), record(Hit), streak(1, 1))},
		{name: "one_missed_day_changes_no_status", moments: at("2027-01-06", minutes("20", "10", "0"),
			health(OnTrack, ReasonNone), missedLast(true), record(Hit, Missed))},
		{name: "doing_todays_drops_the_words", moments: at("2027-01-06", minutes("20", "10", "20"),
			health(OnTrack, ReasonDone), missedLast(false), streak(1, 1))},
		{name: "two_missed_days", moments: at("2027-01-07", minutes("20", "10", "0", "0"),
			health(Push, ReasonMissedRun))},
		{name: "three_missed_days", moments: at("2027-01-08", minutes("20", "10", "0", "5", "0"),
			health(Behind, ReasonMissedRun))},
		{name: "today_done_clears_three_misses", moments: at("2027-01-08", minutes("20", "10", "0", "5", "20"),
			health(OnTrack, ReasonDone), streak(1, 1))},
		{name: "never_logged", moments: []moment{
			{on: "2027-01-05", want: []check{health(NoHealth, ReasonNotStarted), record(Missed), missedLast(true)}},
			{on: "2027-01-06", want: []check{health(Push, ReasonMissedRun)}},
		}},
	}
	for i := range cases {
		cases[i].def, cases[i].trk = daily, target("20")
	}
	return cases
}

// The 2.3 rows of group I: edits, starts, ends and the calendar under rule 2.
func TestEditsUnderRuleTwo(t *testing.T) {
	t.Parallel()
	runCases(t, groupI())

	t.Run("a_later_edit_does_not_rewrite_an_earlier_day", func(t *testing.T) {
		t.Parallel()
		// Three a week, changed to four from Monday 7 June 2027.
		four := []Revision{{EffectiveOn: day("2027-06-07"), Field: FieldTarget, OldMilli: q("3")}}
		ticked := ticksOn("2027-03-02", "2027-03-03", "2027-03-04", "2027-03-29", "2027-03-30")
		with := Score(threeAWeek(), target("4"), nil, ticked, four, nil, day("2027-03-31"))
		without := Score(threeAWeek(), target("3"), nil, ticked, nil, nil, day("2027-03-31"))
		if !reflect.DeepEqual(with, without) {
			t.Errorf("31 March reads %+v with the later edit, and %+v without it", with, without)
		}
		running("2", "3")(t, with)
	})

	t.Run("the_order_of_entries_does_not_matter", func(t *testing.T) {
		t.Parallel()
		entries := []Entry{add("2027-01-06", "10"), add("2027-01-13", "4"), add("2027-01-15", "5"), add("2027-01-20", "7")}
		want := Score(tenMilesAWeek(), target("10"), nil, entries, nil, nil, day("2027-01-25"))
		health(Push, ReasonMissedRun)(t, want)
		reversed := slices.Clone(entries)
		slices.Reverse(reversed)
		shuffled := []Entry{entries[2], entries[0], entries[3], entries[1]}
		for _, order := range [][]Entry{reversed, shuffled} {
			if got := Score(tenMilesAWeek(), target("10"), nil, order, nil, nil, day("2027-01-25")); !reflect.DeepEqual(got, want) {
				t.Errorf("in another order it reads %+v, want %+v", got, want)
			}
		}
	})
}

// groupI is group I's rule 2 rows that are one goal scored on some days.
func groupI() []scoreCase {
	// Three a week, raised to four from Monday 7 June 2027.
	four := []Revision{{EffectiveOn: day("2027-06-07"), Field: FieldTarget, OldMilli: q("3")}}
	// Three a week, changed on Wednesday 16 June 2027 to twelve a month.
	monthly := with(threeAWeek(), func(d *Definition) { d.Period, d.Rhythm = PeriodMonth, RhythmMonth })
	toMonthly := []Revision{
		{EffectiveOn: day("2027-06-16"), Field: FieldPeriod, OldText: "week"},
		{EffectiveOn: day("2027-06-16"), Field: FieldRhythm, OldText: "week"},
		{EffectiveOn: day("2027-06-16"), Field: FieldTarget, OldMilli: q("3")},
	}
	everyWeek := func(from, to string) []Entry {
		var out []Entry
		for wk := day(from); !wk.After(day(to)); wk = wk.AddDays(7) {
			out = append(out, tick(wk.String()), tick(wk.AddDays(1).String()), tick(wk.AddDays(2).String()))
		}
		return out
	}
	beforeTheChange := append(everyWeek("2027-01-04", "2027-06-07"), ticksOn("2027-06-14", "2027-06-15")...)
	restarted := with(threeAWeek(), func(d *Definition) { d.StartOn, d.StreakFrom = day("2027-01-11"), day("2027-04-05") })
	fromTuesday := with(threeAWeek(), func(d *Definition) { d.StartOn = day("2026-12-15") })
	before := []Mark{
		{From: day("2026-12-07"), To: day("2026-12-13"), Outcome: Hit},
		{From: day("2026-12-14"), To: day("2026-12-20"), Outcome: Hit},
		{From: day("2026-12-21"), To: day("2026-12-27"), Outcome: Hit},
	}
	cutBefore := append(slices.Clone(before), Mark{From: day("2026-12-28"), To: day("2026-12-30"), Outcome: LeftOut})
	missedBefore := []Mark{
		{From: day("2026-12-14"), To: day("2026-12-20"), Outcome: Missed},
		{From: day("2026-12-21"), To: day("2026-12-27"), Outcome: Missed},
		{From: day("2026-12-28"), To: day("2027-01-03"), Outcome: Missed},
	}

	return []scoreCase{
		{
			name: "a_window_is_judged_by_the_target_in_force_on_its_last_day", def: threeAWeek(), trk: target("4"), revisions: four,
			moments: at("2027-06-14", ticksOn("2027-05-31", "2027-06-01", "2027-06-02", "2027-06-07", "2027-06-08", "2027-06-09"),
				markIs(10, "2027-05-31", "2027-06-06", Hit), markIs(11, "2027-06-07", "2027-06-13", Missed), running("0", "4")),
		},
		{name: "a_period_changed_mid_week", def: monthly, trk: target("12"), revisions: toMonthly, moments: []moment{
			// The day before, the change is not yet looked at.
			{on: "2027-06-15", entries: beforeTheChange, want: []check{
				family(FamilyStandsAlone), runningIn("2027-06-14", "2027-06-20"), running("2", "3"), streak(23, 23),
			}},
			// The new stretch starts again: the rest of June is left out, and
			// nothing from the weeks before is read.
			{on: "2027-07-05", entries: beforeTheChange, want: []check{
				record(LeftOut), markIs(0, "2027-06-16", "2027-06-30", LeftOut), streak(0, 0),
				runningIn("2027-07-01", "2027-07-31"), running("0", "12"), health(NoHealth, ReasonNotStarted),
			}},
		}},
		// Twelve hit weeks from 11 January, then the streak is started again
		// from 5 April and the week after it is hit.
		{
			name: "the_streak_starts_again_from_a_chosen_day", def: restarted, trk: target("3"),
			moments: at("2027-04-12", everyWeek("2027-01-11", "2027-04-05"),
				streak(1, 1), record(Hit, Hit, Hit, Hit, Hit, Hit, Hit, Hit, Hit, Hit, Hit, Hit),
				markIs(0, "2027-01-18", "2027-01-24", Hit), markIs(11, "2027-04-05", "2027-04-11", Hit)),
		},
		{name: "a_repeat_counts_on_from_the_goal_before_it", def: threeAWeek(), trk: Track{HasTarget: true, Target: q("3"), Before: before}, moments: []moment{
			{on: "2027-01-11", entries: everyWeek("2027-01-04", "2027-01-04"), want: []check{streak(4, 4), record(Hit)}},
			{on: "2027-01-06", entries: everyWeek("2027-01-04", "2027-01-04"), want: []check{streak(4, 4), noStreakRecord}},
		}},
		{
			name: "a_repeat_does_not_count_on_once_the_streak_is_started_again", trk: Track{HasTarget: true, Target: q("3"), Before: before},
			def:     with(threeAWeek(), func(d *Definition) { d.StreakFrom = day("2027-01-04") }),
			moments: at("2027-01-11", everyWeek("2027-01-04", "2027-01-04"), streak(1, 1)),
		},
		// The goal before ended on a Wednesday and this one starts on one:
		// both cut-down windows are stepped over.
		{
			name: "a_repeat_steps_over_the_cut_down_windows_at_the_join", trk: Track{HasTarget: true, Target: q("3"), Before: cutBefore},
			def: with(threeAWeek(), func(d *Definition) { d.StartOn = day("2026-12-30") }),
			moments: at("2027-01-11", append(ticksOn("2026-12-31"), everyWeek("2027-01-04", "2027-01-04")...),
				record(LeftOut, Hit), streak(4, 4)),
		},
		// The run of misses never reads Before: three missed weeks there and
		// one here is one miss.
		{
			name: "a_repeat_starts_its_run_of_misses_clean", def: threeAWeek(), trk: Track{HasTarget: true, Target: q("3"), Before: missedBefore},
			moments: at("2027-01-11", ticksOn("2027-01-05"), record(Missed), health(OnTrack, ReasonNone), missedLast(true), streak(0, 0)),
		},
		{
			name: "a_habit_set_up_on_a_tuesday", def: fromTuesday, trk: target("3"),
			moments: at("2026-12-28", ticksOn("2026-12-16", "2026-12-17", "2026-12-18", "2026-12-21", "2026-12-22", "2026-12-23"),
				record(LeftOut, Hit), markIs(0, "2026-12-15", "2026-12-20", LeftOut), markIs(1, "2026-12-21", "2026-12-27", Hit), streak(1, 1)),
		},
	}
}

// noStreakRecord holds that nothing has finished yet.
func noStreakRecord(t *testing.T, f Facts) {
	t.Helper()
	if len(f.Record) != 0 {
		t.Errorf("record is %v, want empty", f.Record)
	}
}

// TestASkippedWindowHasItsOwnMark holds, for a weekly count, a habit on
// fixed days, a paced repeating goal and the activity streak, that a finished
// window every day of which is skipped reads skipped, one cut down reads left
// out, one that is both reads skipped, and that the streak and the run of
// misses step over each alike.
func TestASkippedWindowHasItsOwnMark(t *testing.T) {
	t.Parallel()
	weekly := with(threeAWeek(), func(d *Definition) { d.StartOn = day("2027-01-06") })
	fixed := with(mondayAndWednesday(), func(d *Definition) { d.StartOn = day("2027-01-05") })
	paced := with(monthlyCap(), func(d *Definition) { d.StartOn = day("2026-05-15") })
	open := with(wrensLog(), func(d *Definition) { d.StartOn = day("2027-01-06") })
	firstWeek := []Skip{{From: day("2027-01-06"), To: day("2027-01-10")}}
	secondWeek := []Skip{{From: day("2027-01-11"), To: day("2027-01-17")}}
	thirdWeek := []Skip{{From: day("2027-01-18"), To: day("2027-01-24")}}
	three := func(mondays ...string) []Entry {
		out := make([]Entry, 0, 3*len(mondays))
		for _, m := range mondays {
			out = append(out, ticksOn(m, day(m).AddDays(2).String(), day(m).AddDays(4).String())...)
		}
		return out
	}

	cases := []scoreCase{
		{name: "a weekly count", def: weekly, trk: target("3"), moments: []moment{
			{on: "2027-01-25", entries: three("2027-01-11", "2027-01-18"), want: []check{record(LeftOut, Hit, Hit), streak(2, 2)}},
		}},
		{name: "a weekly count, the cut-down week skipped", def: weekly, trk: target("3"), skips: firstWeek, moments: []moment{
			{on: "2027-01-25", entries: three("2027-01-11", "2027-01-18"), want: []check{record(Skipped, Hit, Hit), streak(2, 2)}},
		}},
		// A hit, a skipped week and a hit are two in a row; a miss, a
		// skipped week and a miss are two misses in a row.
		{name: "a weekly count, a whole week skipped", def: weekly, trk: target("3"), skips: thirdWeek, moments: []moment{
			{on: "2027-02-01", entries: three("2027-01-11", "2027-01-25"), want: []check{record(LeftOut, Hit, Skipped, Hit), streak(2, 2)}},
			{on: "2027-02-01", entries: ticksOn("2027-01-06"), want: []check{record(LeftOut, Missed, Skipped, Missed), health(Push, ReasonMissedRun)}},
		}},
		// Five days of seven skipped cut three a week to nothing (0.857
		// down to the step): left out, and stepped over alike.
		{name: "a weekly count, a week cut to nothing", def: weekly, trk: target("3"), skips: []Skip{{From: day("2027-01-20"), To: day("2027-01-24")}}, moments: []moment{
			{on: "2027-02-01", entries: three("2027-01-11", "2027-01-25"), want: []check{record(LeftOut, Hit, LeftOut, Hit), streak(2, 2)}},
			{on: "2027-02-01", entries: ticksOn("2027-01-06"), want: []check{record(LeftOut, Missed, LeftOut, Missed), health(Push, ReasonMissedRun)}},
		}},
		{name: "a habit on fixed days", def: fixed, trk: target("2"), moments: []moment{
			{on: "2027-01-25", entries: ticksOn("2027-01-06", "2027-01-11", "2027-01-13", "2027-01-18", "2027-01-20"), want: []check{record(LeftOut, Hit, Hit), streak(2, 2)}},
		}},
		{name: "a habit on fixed days, the cut-down week skipped", def: fixed, trk: target("2"), skips: []Skip{{From: day("2027-01-05"), To: day("2027-01-10")}}, moments: []moment{
			{on: "2027-01-25", entries: ticksOn("2027-01-11", "2027-01-13", "2027-01-18", "2027-01-20"), want: []check{record(Skipped, Hit, Hit), streak(2, 2)}},
		}},
		// Its two days of the week of 18 January skipped and the rest of
		// that week not: a week with no item left is skipped all the same.
		{name: "a habit on fixed days, both its days skipped", def: fixed, trk: target("2"), skips: []Skip{
			{From: day("2027-01-18"), To: day("2027-01-18")}, {From: day("2027-01-20"), To: day("2027-01-20")},
		}, moments: []moment{
			{on: "2027-02-01", entries: ticksOn("2027-01-06", "2027-01-11", "2027-01-13", "2027-01-25", "2027-01-27"), want: []check{record(LeftOut, Hit, Skipped, Hit), streak(2, 2)}},
		}},
		{name: "a paced repeating goal", def: paced, trk: target("300"), moments: []moment{
			{on: "2026-08-03", entries: []Entry{add("2026-06-10", "200"), add("2026-07-10", "200")}, want: []check{record(LeftOut, Hit, Hit), streak(2, 2)}},
		}},
		{name: "a paced repeating goal, the cut-down month skipped", def: paced, trk: target("300"), skips: []Skip{{From: day("2026-05-15"), To: day("2026-05-31")}}, moments: []moment{
			{on: "2026-08-03", entries: []Entry{add("2026-06-10", "200"), add("2026-07-10", "200")}, want: []check{record(Skipped, Hit, Hit), streak(2, 2)}},
		}},
		{name: "a paced repeating goal, a whole month skipped", def: monthlyCap(), trk: target("300"), skips: []Skip{{From: day("2026-06-01"), To: day("2026-06-30")}}, moments: []moment{
			{on: "2026-08-03", entries: []Entry{add("2026-05-10", "200"), add("2026-06-10", "400"), add("2026-07-10", "200")}, want: []check{record(Hit, Skipped, Hit), streak(2, 2)}},
		}},
		{name: "the activity streak", def: open, trk: target("100"), moments: []moment{
			{on: "2027-01-25", entries: []Entry{add("2027-01-12", "1"), add("2027-01-19", "1")}, want: []check{record(LeftOut, Hit, Hit), streak(2, 2)}},
		}},
		{name: "the activity streak, the cut-down week skipped", def: open, trk: target("100"), skips: firstWeek, moments: []moment{
			{on: "2027-01-25", entries: []Entry{add("2027-01-12", "1"), add("2027-01-19", "1")}, want: []check{record(Skipped, Hit, Hit), streak(2, 2)}},
		}},
		{name: "the activity streak, a whole week skipped", def: open, trk: target("100"), skips: secondWeek, moments: []moment{
			{on: "2027-02-01", entries: []Entry{add("2027-01-19", "1"), add("2027-01-26", "1")}, want: []check{record(LeftOut, Skipped, Hit, Hit), streak(2, 2), health(NoHealth, ReasonNone)}},
		}},
	}
	runCases(t, cases)
}
