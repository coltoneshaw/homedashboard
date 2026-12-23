package score

import (
	"fmt"
	"testing"
)

// TestAShortPeriodKeepsItsTarget holds what every repeating goal says in a
// period cut short by the goal's start or its stop, and in the full periods
// around it. The number shown is always the goal's own target: a short
// period may soften the chip, never the target. Monday 4 January 2027
// begins a week; each weekly goal starts on Tuesday 5 January, each monthly
// one on Wednesday 20 January.
func TestAShortPeriodKeepsItsTarget(t *testing.T) {
	t.Parallel()
	weekly := func(c Counting, amount string, r Rhythm) (Definition, Track) {
		step := q("1")
		if c == CountSum {
			step = q("0.1")
		}
		return Definition{
			Shape: ShapeTotal, Direction: AtLeast, Counting: c, Step: step,
			Frame: FrameRepeating, Period: PeriodWeek, Rhythm: r,
			StartOn: day("2027-01-05"),
		}, target(amount)
	}
	monthly := func(dir Direction, amount string, r Rhythm) (Definition, Track) {
		return Definition{
			Shape: ShapeTotal, Direction: dir, Counting: CountSum, Step: q("1"),
			Frame: FrameRepeating, Period: PeriodMonth, Rhythm: r,
			StartOn: day("2027-01-20"),
		}, target(amount)
	}
	habitWeek, habitTrack := weekly(CountDays, "3", RhythmWeek)
	habitEach, _ := weekly(CountDays, "3", RhythmEach)
	milesDay, milesTrack := weekly(CountSum, "10", RhythmDay)
	milesWeek, _ := weekly(CountSum, "10", RhythmWeek)
	fixed, _ := weekly(CountDays, "3", RhythmEach)
	fixed.Weekdays = 1 | 4 | 16 // Monday, Wednesday, Friday
	booksMonth, booksTrack := monthly(AtLeast, "30", RhythmWeek)
	capMonth, capTrack := monthly(AtMost, "300", RhythmMonth)
	byDate := Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
		Frame: FrameByDate, Rhythm: RhythmWeek,
		StartOn: day("2027-01-05"), DueOn: day("2027-03-31"),
	}
	twoMiles, milesTrack2 := weekly(CountSum, "2", RhythmDay)
	fiveMiles, milesTrack5 := weekly(CountSum, "5", RhythmDay)
	fromSaturday := func(d Definition) Definition {
		return with(d, func(d *Definition) { d.StartOn = day("2027-01-09") })
	}
	stopped := func(d Definition) Definition {
		return with(d, func(d *Definition) { d.ScoreUntil = day("2027-01-13") })
	}

	ticked := ticksOn("2027-01-06", "2027-01-11", "2027-01-13")
	miles := []Entry{add("2027-01-06", "4"), add("2027-01-11", "3"), add("2027-01-13", "2")}
	books := []Entry{add("2027-01-21", "6"), add("2027-02-02", "9")}
	spend := []Entry{add("2027-01-21", "120"), add("2027-02-03", "50")}

	cases := []struct {
		name    string
		d       Definition
		trk     Track
		entries []Entry
		asOf    string
		want    string
	}{
		// A habit of 3 a week, judged by the week (rule 2).
		{"habit by the week, first day", habitWeek, habitTrack, ticked, "2027-01-05", "none/not_started done 0.0 of 3.0 (0) due 0.0 share 3.0 short 0 running Jan 5..Jan 10 0.0 of 3.0 left 0.0 ask 2.0 by Jan 10 streak 0/0"},
		{"habit by the week, mid first week", habitWeek, habitTrack, ticked, "2027-01-07", "on_track/ done 1.0 of 3.0 (333) due 0.0 share 3.0 short 0 running Jan 5..Jan 10 1.0 of 3.0 left 0.0 ask 1.0 by Jan 10 streak 0/0"},
		{"habit by the week, last day of first week", habitWeek, habitTrack, ticked, "2027-01-10", "on_track/ done 1.0 of 3.0 (333) due 0.0 share 3.0 short 0 running Jan 5..Jan 10 1.0 of 3.0 left 0.0 ask 1.0 by Jan 10 streak 0/0"},
		{"habit by the week, a full week", habitWeek, habitTrack, ticked, "2027-01-14", "on_track/ done 2.0 of 3.0 (666) due 0.0 share 3.0 short 0 running Jan 11..Jan 17 2.0 of 3.0 left 0.0 ask 1.0 by Jan 17 streak 0/0 [Jan 5..Jan 10 left_out]"},
		{"habit by the week, stopped mid-week", stopped(habitWeek), habitTrack, ticked, "2027-01-14", "on_track/ done 2.0 of 3.0 (666) due 0.0 share 3.0 short 0 running Jan 11..Jan 13 2.0 of 3.0 left 0.0 ask 0.0 by Jan 13 streak 0/0 [Jan 5..Jan 10 left_out]"},
		// A habit of 3 a week, paced item by item (rule 1).
		{"habit item by item, first day", habitEach, habitTrack, ticked, "2027-01-05", "none/not_started done 0.0 of 3.0 (0) due 0.0 share 1.0 short 0 ask 1.0 by Jan 7 streak 0/0"},
		{"habit item by item, mid first week", habitEach, habitTrack, ticked, "2027-01-07", "on_track/ done 1.0 of 3.0 (333) due 0.0 share 1.0 short 0 ask 1.0 by Jan 10 streak 0/0"},
		{"habit item by item, last day of first week", habitEach, habitTrack, ticked, "2027-01-10", "on_track/ done 1.0 of 3.0 (333) due 1.0 share 1.0 short 0 ask 1.0 by Jan 10 streak 0/0"},
		{"habit item by item, a full week", habitEach, habitTrack, ticked, "2027-01-14", "on_track/ done 2.0 of 3.0 (666) due 1.0 share 1.0 short 0 ask 1.0 by Jan 17 streak 0/0 [Jan 5..Jan 10 left_out]"},
		{"habit item by item, made on Saturday, Sunday", fromSaturday(habitEach), habitTrack, nil, "2027-01-10", "on_track/ done 0.0 of 3.0 (0) due 0.0 share 1.0 short 0 streak 0/0"},
		{"habit item by item, made on Saturday, one done, Sunday", fromSaturday(habitEach), habitTrack, ticksOn("2027-01-09"), "2027-01-10", "on_track/ done 1.0 of 3.0 (333) due 0.0 share 1.0 short 0 streak 0/0"},
		// Ten miles a week, paced by the day (rule 1).
		{"miles by the day, first day", milesDay, milesTrack, miles, "2027-01-05", "none/not_started done 0.0 of 10.0 (0) due 0.0 share 1.4 short 0 running Jan 5..Jan 5 0.0 of 1.5 left 0.0 ask 1.5 by Jan 5 streak 0/0"},
		{"miles by the day, mid first week", milesDay, milesTrack, miles, "2027-01-07", "on_track/ done 4.0 of 10.0 (400) due 2.8 share 1.4 short 0 running Jan 7..Jan 7 0.0 of 1.2 left 0.0 ask 1.2 by Jan 7 streak 0/0"},
		{"miles by the day, last day of first week", milesDay, milesTrack, miles, "2027-01-10", "push/ done 4.0 of 10.0 (400) due 7.1 share 1.4 short 2176 running Jan 10..Jan 10 0.0 of 4.5 left 0.0 ask 4.5 by Jan 10 streak 0/0"},
		{"miles by the day, a full week", milesDay, milesTrack, miles, "2027-01-14", "on_track/ done 5.0 of 10.0 (500) due 4.3 share 1.4 short 0 running Jan 14..Jan 14 0.0 of 1.3 left 0.0 ask 1.3 by Jan 14 streak 0/0 [Jan 5..Jan 10 left_out]"},
		{"miles by the day, stopped mid-week", stopped(milesDay), milesTrack, miles, "2027-01-14", "on_track/ done 5.0 of 10.0 (500) due 2.8 share 1.4 short 0 running Jan 13..Jan 13 2.0 of 1.2 left 0.0 met ask 0.0 by Jan 13 streak 0/0 [Jan 5..Jan 10 left_out]"},
		{"two miles by the day, made on Saturday, Sunday", fromSaturday(twoMiles), milesTrack2, miles, "2027-01-10", "on_track/ done 0.0 of 2.0 (0) due 0.3 share 0.3 short 1000 running Jan 10..Jan 10 0.0 of 0.5 left 0.0 ask 0.5 by Jan 10 streak 0/0"},
		{"five miles by the day, made on Saturday, Sunday", fromSaturday(fiveMiles), milesTrack5, nil, "2027-01-10", "push/ done 0.0 of 5.0 (0) due 0.7 share 0.7 short 1000 running Jan 10..Jan 10 0.0 of 1.4 left 0.0 ask 1.4 by Jan 10 streak 0/0"},
		// Ten miles a week, judged by the week (rule 2).
		{"miles by the week, first day", milesWeek, milesTrack, miles, "2027-01-05", "none/not_started done 0.0 of 10.0 (0) due 0.0 share 10.0 short 0 running Jan 5..Jan 10 0.0 of 10.0 left 0.0 ask 8.5 by Jan 10 streak 0/0"},
		{"miles by the week, last day of first week", milesWeek, milesTrack, miles, "2027-01-10", "on_track/ done 4.0 of 10.0 (400) due 0.0 share 10.0 short 0 running Jan 5..Jan 10 4.0 of 10.0 left 0.0 ask 4.5 by Jan 10 streak 0/0"},
		{"miles by the week, a full week", milesWeek, milesTrack, miles, "2027-01-14", "on_track/ done 5.0 of 10.0 (500) due 0.0 share 10.0 short 0 running Jan 11..Jan 17 5.0 of 10.0 left 0.0 ask 5.0 by Jan 17 streak 0/0 [Jan 5..Jan 10 left_out]"},
		// A habit on Monday, Wednesday and Friday.
		{"fixed days, first day", fixed, habitTrack, ticked, "2027-01-05", "none/not_started done 0.0 of 3.0 (0) due 0.0 share 1.0 short 0 running Jan 5..Jan 10 0.0 of 3.0 left 0.0 ask 1.0 by Jan 6 streak 0/0"},
		{"fixed days, last day of first week", fixed, habitTrack, ticked, "2027-01-10", "push/ done 1.0 of 3.0 (333) due 2.0 share 1.0 short 1000 running Jan 5..Jan 10 1.0 of 3.0 left 0.0 streak 0/0"},
		{"fixed days, nothing ticked, last day of first week", fixed, habitTrack, nil, "2027-01-10", "push/ done 0.0 of 3.0 (0) due 2.0 share 1.0 short 2000 running Jan 5..Jan 10 0.0 of 3.0 left 0.0 streak 0/0"},
		{"fixed days, nothing ticked, stopped mid-week", stopped(fixed), habitTrack, ticksOn("2027-01-06"), "2027-01-14", "push/ done 0.0 of 3.0 (0) due 1.0 share 1.0 short 1000 running Jan 11..Jan 13 0.0 of 3.0 left 0.0 ask 1.0 by Jan 13 streak 0/0 [Jan 5..Jan 10 left_out]"},
		{"fixed days, two missed, stopped on Friday", with(fixed, func(d *Definition) { d.ScoreUntil = day("2027-01-15") }), habitTrack, ticksOn("2027-01-06"), "2027-01-16", "push/ done 0.0 of 3.0 (0) due 2.0 share 1.0 short 2000 running Jan 11..Jan 15 0.0 of 3.0 left 0.0 ask 1.0 by Jan 15 streak 0/0 [Jan 5..Jan 10 left_out]"},
		{"fixed days, a full week", fixed, habitTrack, ticked, "2027-01-14", "on_track/ done 2.0 of 3.0 (666) due 2.0 share 1.0 short 0 running Jan 11..Jan 17 2.0 of 3.0 left 0.0 ask 1.0 by Jan 15 streak 0/0 [Jan 5..Jan 10 left_out]"},
		// Thirty a month paced by the week (rule 1), from the 20th.
		{"books by the month, first day", booksMonth, booksTrack, books, "2027-01-20", "none/not_started done 0.0 of 30.0 (0) due 0.0 share 6.4 short 0 running Jan 20..Jan 24 0.0 of 5.0 left 0.0 ask 5.0 by Jan 24 streak 0/0"},
		{"books by the month, last day of first month", booksMonth, booksTrack, books, "2027-01-31", "on_track/ done 6.0 of 30.0 (200) due 4.6 share 6.4 short 0 running Jan 25..Jan 31 0.0 of 5.0 left 0.0 ask 5.0 by Jan 31 streak 0/0"},
		{"books by the month, a full month", booksMonth, booksTrack, books, "2027-02-10", "on_track/ done 9.0 of 30.0 (300) due 7.5 share 7.5 short 0 running Feb 8..Feb 14 0.0 of 7.0 left 0.0 ask 7.0 by Feb 14 streak 0/0 [Jan 20..Jan 31 left_out]"},
		// A cap of 300 a month (rule 2), from the 20th.
		{"cap by the month, first day", capMonth, capTrack, spend, "2027-01-20", "on_track/ done 0.0 of 300.0 (0) due 0.0 share 300.0 short 0 running Jan 20..Jan 31 0.0 of 300.0 left 300.0 streak 0/0"},
		{"cap by the month, last day of first month", capMonth, capTrack, spend, "2027-01-31", "on_track/ done 120.0 of 300.0 (400) due 0.0 share 300.0 short 0 running Jan 20..Jan 31 120.0 of 300.0 left 180.0 streak 0/0"},
		{"cap by the month, a full month", capMonth, capTrack, spend, "2027-02-10", "on_track/ done 50.0 of 300.0 (166) due 0.0 share 300.0 short 0 running Feb 1..Feb 28 50.0 of 300.0 left 250.0 streak 0/0 [Jan 20..Jan 31 left_out]"},
		// A goal that does not repeat has no period to cut.
		{"by a date, mid first week", byDate, target("100"), miles, "2027-01-07", "on_track/ done 4.0 of 100.0 (40) due 0.0 share 8.1 short 0 running Jan 5..Jan 10 4.0 of 7.0 left 0.0 ask 3.0 by Jan 10 streak 0/0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := Score(tc.d, tc.trk, nil, tc.entries, nil, nil, day(tc.asOf))
			if got := shortPeriodLine(f); got != tc.want {
				t.Errorf("\n got %s\nwant %s", got, tc.want)
			}
		})
	}
}

// shortPeriodLine is every fact a screen reads, on one line.
func shortPeriodLine(f Facts) string {
	s := fmt.Sprintf("%s/%s done %s of %s (%d) due %s share %s short %d",
		f.Health, f.Reason, f.Done.Text(1), f.Of.Text(1), f.PerMille,
		f.Due.Text(1), f.Share.Text(1), f.ShortPerMille)
	if r := f.Running; r != nil {
		s += fmt.Sprintf(" running %s..%s %s of %s left %s", r.From.Short(), r.To.Short(),
			r.Done.Text(1), r.Of.Text(1), r.Left.Text(1))
		if r.Met {
			s += " met"
		}
	}
	if a := f.Ask; a != nil {
		s += fmt.Sprintf(" ask %s by %s", a.Amount.Text(1), a.By.Short())
	}
	s += fmt.Sprintf(" streak %d/%d", f.Streak.Count, f.Streak.Best)
	for _, m := range f.Record {
		s += fmt.Sprintf(" [%s..%s %s]", m.From.Short(), m.To.Short(), m.Outcome)
	}
	if f.ReachedTarget {
		s += " reached"
	}
	return s
}
