package score

import (
	"slices"
	"testing"
)

// hundredByMarch is group A's goal: a hundred by the end of March, paced by
// the month. Five whole months, so the share is 20.
func hundredByMarch() Definition {
	return Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
		Frame: FrameByDate, Rhythm: RhythmMonth,
		StartOn: day("2026-11-01"), DueOn: day("2027-03-31"),
	}
}

// monthEnds is 20 saved on the last day of each of the first n months.
func monthEnds(n int) []Entry {
	all := []Entry{
		add("2026-11-30", "20"), add("2026-12-31", "20"), add("2027-01-31", "20"),
		add("2027-02-28", "20"), add("2027-03-31", "20"),
	}
	return all[:n]
}

// Group A: a hundred by the end of March, 20 a month (adds up).
func TestAHundredByTheEndOfMarch(t *testing.T) {
	t.Parallel()
	runCases(t, groupA())
}

// groupA is group A's cases.
func groupA() []scoreCase {
	d, trk := hundredByMarch(), target("100")
	cases := []scoreCase{
		{name: "nothing_due_nothing_saved", moments: at("2026-11-20", nil,
			family(FamilyAddsUp), due("0"), share("20"), health(NoHealth, ReasonNotStarted), running("0", "20"), met(false))},
		{name: "paid_on_the_last_day_of_the_month", moments: at("2026-11-30", monthEnds(1),
			due("0"), health(OnTrack, ReasonNone), running("20", "20"), met(true), ask("0", "2026-11-30"))},
		{name: "a_month_short_on_the_first", moments: at("2026-12-01", nil,
			due("20"), short(1000), health(Push, ReasonNone), running("0", "25"), duePerMille(200), perMilleIs(0))},
		{name: "a_quarter_of_a_share_short", moments: at("2026-12-15", []Entry{add("2026-12-10", "15")},
			due("20"), short(250), health(OnTrack, ReasonNone), running("15", "25"), ask("10", "2026-12-31"),
			done("15"), of("100"), perMilleIs(150), lastOn("2026-12-10"))},
		{name: "two_months_short", moments: at("2027-02-01", monthEnds(1),
			due("60"), short(2000), health(Behind, ReasonNone), running("0", "40"))},
		{name: "half_a_share_short", moments: at("2027-03-15", append(monthEnds(3), add("2027-02-28", "10")),
			due("80"), short(500), health(OnTrack, ReasonNone), running("0", "30"))},
		{name: "exactly_one_share_short", moments: at("2027-03-15", monthEnds(3),
			due("80"), short(1000), health(Push, ReasonNone), running("0", "40"))},
		{name: "the_last_share_is_due_on_the_end_date", moments: at("2027-03-31", monthEnds(4),
			due("80"), short(0), health(OnTrack, ReasonNone), running("0", "20"), daysLeft(0), ask("20", "2027-03-31"))},
		{name: "overdue_the_day_after", moments: at("2027-04-01", monthEnds(4),
			due("100"), duePerMille(1000), health(Behind, ReasonOverdue), daysLeft(-1), reached(false),
			runningIn("2027-03-01", "2027-03-31"), running("0", "20"))},
		{name: "reached", moments: at("2027-04-01", monthEnds(5),
			health(OnTrack, ReasonReached), reached(true), perMilleIs(1000), done("100"))},
		{name: "paid_on_the_last_day_every_month_is_never_behind", moments: []moment{
			{on: "2026-12-01", entries: monthEnds(1), want: []check{health(OnTrack, ReasonNone), due("20"), short(0)}},
			{on: "2027-01-01", entries: monthEnds(2), want: []check{health(OnTrack, ReasonNone), due("40")}},
			{on: "2027-02-01", entries: monthEnds(3), want: []check{health(OnTrack, ReasonNone), due("60")}},
			{on: "2027-03-01", entries: monthEnds(4), want: []check{health(OnTrack, ReasonNone), due("80")}},
			{on: "2027-03-31", entries: monthEnds(5), want: []check{health(OnTrack, ReasonReached), reached(true), due("80")}},
		}},
	}
	for i := range cases {
		cases[i].def, cases[i].trk = d, trk
	}
	return cases
}

// twelveAYear is group E's goal: twelve a year from 1 January 2027, paced by
// the month, so the share is 1.
func twelveAYear() Definition {
	return Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
		Frame: FrameRepeating, Period: PeriodYear, Rhythm: RhythmMonth,
		StartOn: day("2027-01-01"),
	}
}

// oneEachMonth is one logged on the 10th of each of the first n months of 2027.
func oneEachMonth(n int) []Entry {
	months := []string{"01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12"}
	out := make([]Entry, 0, n)
	for _, m := range months[:n] {
		out = append(out, add("2027-"+m+"-10", "1"))
	}
	return out
}

// Group E: twelve a year, paced and not.
func TestTwelveAYear(t *testing.T) {
	t.Parallel()
	runCases(t, groupE())

	t.Run("the weights of a year set up in june", func(t *testing.T) {
		t.Parallel()
		sl := slicesOf(RhythmMonth, day("2027-06-15"), day("2027-12-31"), nil)
		if sl[0].Weight != 533_333 || weightOf(sl) != 6_533_333 {
			t.Errorf("June weighs %d of %d, want 533333 of 6533333", sl[0].Weight, weightOf(sl))
		}
	})
}

// groupE is group E's cases.
func groupE() []scoreCase {
	d, trk := twelveAYear(), target("12")
	june := twelveAYear()
	june.StartOn = day("2027-06-15")
	quarterly := twelveAYear()
	quarterly.Rhythm = RhythmQuarter
	whole := hundredByMarch()
	whole.Rhythm = RhythmWhole

	cases := []scoreCase{
		{name: "nothing_due_in_january", moments: at("2027-01-20", nil,
			family(FamilyAddsUp), due("0"), share("1"), health(NoHealth, ReasonNotStarted), running("0", "1"))},
		{name: "januarys_is_not_due_on_the_31st", moments: at("2027-01-31", nil,
			due("0"), health(NoHealth, ReasonNotStarted))},
		// 12 over the 11 months left is 1.090, up to a whole one.
		{name: "a_push_on_the_first_of_february", moments: at("2027-02-01", nil,
			due("1"), short(1000), health(Push, ReasonNone), running("0", "2"))},
		{name: "two_in_february_catches_up", moments: at("2027-02-15", []Entry{add("2027-02-03", "1"), add("2027-02-12", "1")},
			due("1"), health(OnTrack, ReasonNone), running("2", "2"), met(true))},
		// 9 over 5 months is 1.8.
		{name: "behind_in_august", moments: at("2027-08-15", oneEachMonth(3),
			due("7"), short(4000), health(Behind, ReasonNone), running("0", "2"))},
		{name: "on_pace_in_august", moments: at("2027-08-15", oneEachMonth(7),
			due("7"), short(0), health(OnTrack, ReasonNone), running("0", "1"))},
		{name: "the_last_one_is_due_on_the_31st", moments: at("2027-12-31", oneEachMonth(11),
			due("11"), health(OnTrack, ReasonNone), running("0", "1"), ask("1", "2027-12-31"))},
		{name: "a_missed_year_then_a_clean_start", moments: at("2028-01-01", oneEachMonth(11),
			due("0"), done("0"), of("12"), health(OnTrack, ReasonNone), running("0", "1"),
			runningIn("2028-01-01", "2028-01-31"), reached(false),
			record(Missed), missedLast(true), streak(0, 0))},
		// The year is cut to 200 days of 365. It shows its own 12 and is
		// paced at its ordinary rate: 12 x 200 / 365 = 6.57, down to 6.
		// June weighs 16 of 30 days, so W is 6,533,333.
		{name: "set_up_in_june", def: june, moments: []moment{
			{on: "2027-07-01", want: []check{of("12"), due("0.489"), health(NoHealth, ReasonNotStarted), running("0", "1")}},
			{on: "2027-08-01", want: []check{of("12"), due("1.408"), share("0.918"), health(Push, ReasonNone), running("0", "2")}},
			// That year was cut down, so its mark is left out: neither a hit
			// nor a miss.
			{on: "2028-01-01", want: []check{record(LeftOut), missedLast(false), streak(0, 0)}},
			{on: "2028-01-01", entries: oneEachMonth(12), want: []check{record(LeftOut), streak(0, 0)}},
		}},
		{name: "four_a_year_by_the_quarter", def: quarterly, trk: target("4"), moments: []moment{
			{on: "2027-04-01", want: []check{due("1"), share("1"), health(Push, ReasonNone)}},
			{on: "2027-07-01", want: []check{due("2"), health(Behind, ReasonNone)}},
		}},
		// Not paced, the year is its own rhythm and stands alone: nothing is
		// said until the year ends.
		{name: "not_paced_stays_quiet", def: with(d, func(d *Definition) { d.Rhythm = RhythmYear }), moments: []moment{
			{on: "2027-08-15", entries: oneEachMonth(3), want: []check{family(FamilyStandsAlone), health(OnTrack, ReasonNone), running("3", "12"), ask("9", "2027-12-31")}},
			{on: "2027-12-30", entries: oneEachMonth(3), want: []check{family(FamilyStandsAlone), health(OnTrack, ReasonNone), running("3", "12")}},
		}},
		{name: "a_hundred_by_march_not_paced", def: whole, trk: target("100"), moments: []moment{
			{on: "2027-03-01", want: []check{family(FamilyAddsUp), due("0"), share("100"), health(NoHealth, ReasonNotStarted), running("0", "100")}},
			{on: "2027-03-01", entries: []Entry{add("2027-01-05", "10")}, want: []check{due("0"), health(OnTrack, ReasonNone), running("10", "100"), ask("90", "2027-03-31")}},
			{on: "2027-04-01", entries: []Entry{add("2027-01-05", "10")}, want: []check{due("100"), health(Behind, ReasonOverdue)}},
		}},
	}
	for i := range cases {
		if cases[i].def == (Definition{}) {
			cases[i].def = d
		}
		if !cases[i].trk.HasTarget {
			cases[i].trk = trk
		}
	}
	return cases
}

// monthlyCap is group F's goal paced by the week: a cap of 300 a month from
// May 2026. June 2026 begins on a Monday: four whole weeks and two days.
func monthlyCap() Definition {
	return Definition{
		Shape: ShapeTotal, Direction: AtMost, Counting: CountSum, Step: q("1"),
		Frame: FrameRepeating, Period: PeriodMonth, Rhythm: RhythmWeek,
		StartOn: day("2026-05-01"),
	}
}

// Group F: a cap of 300 a month, paced by the week (adds up in the month)
// and not paced (stands alone).
func TestACapOfThreeHundredAMonth(t *testing.T) {
	t.Parallel()
	runCases(t, groupF())

	t.Run("the weights of june and july", func(t *testing.T) {
		t.Parallel()
		if w := weightOf(slicesOf(RhythmWeek, day("2026-06-01"), day("2026-06-30"), nil)); w != 4_285_714 {
			t.Errorf("June 2026 by the week weighs %d, want 4285714", w)
		}
		if w := weightOf(slicesOf(RhythmWeek, day("2026-07-01"), day("2026-07-31"), nil)); w != 4_428_570 {
			t.Errorf("July 2026 by the week weighs %d, want 4428570", w)
		}
	})
}

// groupF is group F's cases.
func groupF() []scoreCase {
	may := []Entry{add("2026-05-12", "120"), add("2026-05-26", "80")}
	weekOne := []Entry{add("2026-06-02", "40"), add("2026-06-06", "50")}
	weekTwo := append(slices.Clone(weekOne), add("2026-06-10", "40"))

	cases := []scoreCase{
		{name: "under_the_first_weeks_share", moments: at("2026-06-03", weekOne[:1],
			family(FamilyAddsUp), due("0"), share("70"), health(OnTrack, ReasonNone),
			running("40", "70"), left("30"), met(false), noAsk)},
		// 140 less 90.
		{name: "the_first_week_went_over_its_share", moments: at("2026-06-08", weekOne,
			due("70"), health(Over, ReasonNone), running("0", "50"), left("50"), short(0))},
		{name: "the_second_week_made_it_up", moments: at("2026-06-15", weekTwo,
			due("140"), health(OnTrack, ReasonNone), running("0", "80"), left("80"))},
		{name: "the_whole_cap_is_passed", moments: at("2026-06-18", append(slices.Clone(weekTwo), add("2026-06-17", "180")),
			due("140"), done("310"), health(Over, ReasonCapPassed), running("180", "80"), left("0"), perMilleIs(1000))},
		{name: "over_a_share_is_never_a_push", moments: at("2026-06-22", append(slices.Clone(weekTwo), add("2026-06-19", "120")),
			due("210"), health(Over, ReasonNone), running("0", "30"), left("30"))},
		// July 2026 begins on a Wednesday: five days of a week, three whole
		// weeks and five days more, W 4,428,570. The first part-week may take
		// 300 x 714,285 / 4,428,570.
		{name: "a_kept_month_then_a_clean_start", moments: at("2026-07-01", append(slices.Clone(may), add("2026-06-20", "280")),
			due("0"), done("0"), health(OnTrack, ReasonNone), running("0", "48.387"), left("48.387"),
			runningIn("2026-07-01", "2026-07-05"), record(Hit, Hit), missedLast(false), streak(2, 2))},
		{name: "a_month_over_then_a_clean_start", moments: at("2026-07-01", append(slices.Clone(may), add("2026-06-20", "310")),
			due("0"), done("0"), health(OnTrack, ReasonNone), running("0", "48.387"),
			record(Hit, Missed), missedLast(true), streak(0, 1))},
	}
	for i := range cases {
		cases[i].def, cases[i].trk = monthlyCap(), target("300")
	}
	return slices.Concat(cases, capNotPacedCases())
}

// capNotPacedCases is group F's cap with rhythm month: it stands alone, and a
// month is kept or over as a whole.
func capNotPacedCases() []scoreCase {
	def := with(monthlyCap(), func(d *Definition) { d.Rhythm = RhythmMonth })
	june := []Entry{add("2026-06-10", "310")}
	july := append(slices.Clone(june), add("2026-07-10", "320"))
	cases := []scoreCase{
		{name: "under_the_cap_mid_month", moments: at("2026-06-18", []Entry{add("2026-06-10", "250")},
			family(FamilyStandsAlone), health(OnTrack, ReasonNone), running("250", "300"), left("50"), met(false), noAsk, record(Hit))},
		{name: "over_the_cap_mid_month", moments: at("2026-06-18", june,
			health(Over, ReasonCapPassed), left("0"), noAsk)},
		{name: "one_month_over_starts_clean", moments: at("2026-07-01", june,
			health(OnTrack, ReasonNone), record(Hit, Missed), missedLast(true), streak(0, 1), running("0", "300"), left("300"))},
		{name: "two_months_over_is_a_push", moments: at("2026-08-01", july,
			health(Push, ReasonMissedRun), record(Hit, Missed, Missed), missedLast(true))},
		{name: "three_months_over_is_behind", moments: at("2026-09-01", append(slices.Clone(july), add("2026-08-10", "305")),
			health(Behind, ReasonMissedRun), record(Hit, Missed, Missed, Missed))},
		{name: "a_kept_month_clears_it", moments: at("2026-09-01", append(slices.Clone(july), add("2026-08-10", "290")),
			health(OnTrack, ReasonNone), record(Hit, Missed, Missed, Hit), streak(1, 1), missedLast(false))},
	}
	for i := range cases {
		cases[i].def, cases[i].trk = def, target("300")
	}
	return cases
}

// TestRuleOneAtTheEdges holds what the named cases do not reach: skipped
// days, a window with no time left in it, an edit in the middle of a rhythm,
// and days before a goal starts and after a repeating one ends.
func TestRuleOneAtTheEdges(t *testing.T) {
	t.Parallel()
	d, trk := hundredByMarch(), target("100")
	december := []Skip{{From: day("2026-12-01"), To: day("2026-12-31")}}
	always := []Skip{{From: day("2026-10-01"), To: day("2027-04-30")}}
	ended := twelveAYear()
	ended.DueOn = day("2027-06-30")
	sessions := Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountDays, Step: q("1"),
		Frame: FrameRepeating, Period: PeriodMonth, Rhythm: RhythmWeek, StartOn: day("2027-02-01"),
	}
	closedEarly := with(twelveAYear(), func(d *Definition) { d.StartOn, d.ScoreUntil = day("2027-03-01"), day("2027-02-01") })

	cases := []scoreCase{
		// No share is spread over a skipped month: 100 over four months.
		{name: "a skipped month is not time", def: d, trk: trk, skips: december, moments: []moment{
			{on: "2026-12-15", want: []check{due("25"), share("25"), health(Push, ReasonNone), running("0", "0"), met(true)}},
			{on: "2027-01-01", entries: monthEnds(1), want: []check{due("25"), short(200), health(OnTrack, ReasonNone), running("0", "27")}},
			{on: "2027-02-01", entries: monthEnds(1), want: []check{due("50"), short(1200), health(Push, ReasonNone)}},
		}},
		{
			name: "two skips over the same days count once", def: d, trk: trk,
			skips:   append(slices.Clone(december), Skip{From: day("2026-12-10"), To: day("2026-12-20")}),
			moments: at("2027-01-01", nil, due("25"), share("25")),
		},
		{name: "every day left is skipped", def: d, trk: trk, skips: always, moments: []moment{
			{on: "2026-12-15", want: []check{due("0"), share("0"), short(0), health(NoHealth, ReasonNotStarted)}},
			{on: "2026-12-15", entries: monthEnds(1), want: []check{due("0"), health(NoHealth, ReasonNone), running("0", "0")}},
			{on: "2027-04-01", entries: monthEnds(1), want: []check{due("100"), health(Behind, ReasonOverdue)}},
			{on: "2027-04-01", entries: monthEnds(5), want: []check{health(OnTrack, ReasonReached)}},
		}},
		{name: "before it starts", def: d, trk: trk, moments: at("2026-10-15", nil,
			due("0"), health(NoHealth, ReasonNotStarted), running("0", "20"), runningIn("2026-11-01", "2026-11-30"))},
		// The year ends on 30 June. It shows its own 12 and is paced at its
		// ordinary rate: 181 days of 365, 5.950 down to 5. Past the end date
		// a repeating goal has no running rhythm and is not overdue; cut
		// short, it is never behind, only push.
		{name: "a paced year past its end date", def: ended, trk: target("12"), moments: []moment{
			{on: "2027-07-15", entries: oneEachMonth(2), want: []check{of("12"), due("5"), done("2"), health(Push, ReasonNone), noRunning, noAsk, daysLeft(-15)}},
			{on: "2027-07-15", entries: oneEachMonth(5), want: []check{of("12"), health(OnTrack, ReasonNone), reached(false), noRunning}},
			{on: "2027-07-15", entries: []Entry{add("2027-06-10", "12")}, want: []check{health(OnTrack, ReasonDone), reached(false), noRunning}},
			{on: "2027-06-30", entries: oneEachMonth(5), want: []check{health(OnTrack, ReasonNone), running("0", "0"), met(true)}},
		}},
		// Raised to 150 from 16 January. Of January's share 15 of 31 days
		// had come due: 100 x 2,483,870 / 5,000,000 = 49.677. The other
		// 100.323 is spread over 16 days of January and two months
		// (W 2,516,129), so on 1 February 20.579 more has come due.
		{
			name: "a target raised in the middle of a month", def: d, trk: target("150"),
			revisions: []Revision{{EffectiveOn: day("2027-01-16"), Field: FieldTarget, OldMilli: q("100")}},
			moments: []moment{
				{on: "2027-01-10", want: []check{of("100"), due("40")}},
				{on: "2027-01-16", want: []check{of("150"), due("49.677"), share("39.871")}},
				{on: "2027-02-01", want: []check{due("70.256")}},
			},
		},
		// The end date moved out by two months from 1 February: 60 had come
		// due and 40 is left over four months, 10 a month. With 60 saved on
		// 1 March, February's 10 is exactly one share short.
		{
			name: "an end date moved out", def: with(d, func(d *Definition) { d.DueOn = day("2027-05-31") }), trk: trk,
			revisions: []Revision{{EffectiveOn: day("2027-02-01"), Field: FieldDueOn, OldDate: day("2027-03-31")}},
			moments: []moment{
				{on: "2027-01-31", want: []check{due("40"), daysLeft(59)}},
				{on: "2027-03-01", entries: monthEnds(3), want: []check{due("70"), share("10"), short(1000), health(Push, ReasonNone), running("0", "14"), daysLeft(91)}},
			},
		},
		// A goal paced by each one until February has brought nothing due
		// by the calendar, so all of it is spread from the change.
		{
			name: "paced from february, each one before", def: d, trk: trk,
			revisions: []Revision{{EffectiveOn: day("2027-02-01"), Field: FieldRhythm, OldText: "each"}},
			moments:   at("2027-03-01", nil, due("50"), share("50"), health(Push, ReasonNone)),
		},
		// The cap raised to 400 from Monday 15 June: 140 of the old 300 had
		// come due, and 260 is left over two weeks and two days (W 2,285,714).
		{
			name: "a cap raised mid month", def: monthlyCap(), trk: target("400"),
			revisions: []Revision{{EffectiveOn: day("2026-06-15"), Field: FieldTarget, OldMilli: q("300")}},
			moments: []moment{
				{on: "2026-06-15", entries: []Entry{add("2026-06-03", "150")}, want: []check{due("140"), health(Over, ReasonNone), share("113.75"), running("0", "103.75")}},
				{on: "2026-06-15", entries: []Entry{add("2026-06-03", "140")}, want: []check{due("140"), health(OnTrack, ReasonNone), left("113.75")}},
				{on: "2026-06-22", entries: []Entry{add("2026-06-03", "140")}, want: []check{due("253.75"), health(OnTrack, ReasonNone)}},
			},
		},
		{
			name: "a cap with every day skipped", def: monthlyCap(), trk: target("300"),
			skips:   []Skip{{From: day("2026-06-01"), To: day("2026-06-30")}},
			moments: at("2026-06-05", []Entry{add("2026-06-03", "50")}, due("0"), share("0"), health(OnTrack, ReasonNone), running("50", "0"), left("0")),
		},
		// Entries dated after a goal's end date are not part of it.
		{
			name: "nothing after the end date counts", def: d, trk: trk,
			moments: at("2027-04-10", append(monthEnds(4), add("2027-04-05", "20")), done("80"), health(Behind, ReasonOverdue), lastOn("2027-04-05")),
		},
		// Raised after the end date: the last segment has no time left, so
		// nothing more is spread and there is no running month.
		{
			name: "a target raised after the end date", def: d, trk: target("150"),
			revisions: []Revision{{EffectiveOn: day("2027-05-01"), Field: FieldTarget, OldMilli: q("100")}},
			moments: []moment{
				{on: "2027-04-10", entries: monthEnds(5), want: []check{of("100"), health(OnTrack, ReasonReached)}},
				{on: "2027-05-10", entries: monthEnds(5), want: []check{of("150"), due("150"), health(Behind, ReasonOverdue), noRunning, noAsk}},
			},
		},
		// Eight sessions a month, paced by the week, counted by the day.
		// February 2027 is four whole weeks: the share is 2. Two ticks on
		// one day are one.
		{name: "sessions counted by the day", def: sessions, trk: target("8"), moments: []moment{
			{on: "2027-02-08", entries: ticksOn("2027-02-02", "2027-02-02", "2027-02-03"), want: []check{done("2"), due("2"), share("2"), health(OnTrack, ReasonNone), running("0", "2")}},
			{on: "2027-02-08", entries: ticksOn("2027-02-02", "2027-02-02"), want: []check{done("1"), due("2"), short(500), health(OnTrack, ReasonNone)}},
			{on: "2027-02-15", entries: ticksOn("2027-02-02", "2027-02-02"), want: []check{done("1"), due("4"), short(1500), health(Push, ReasonNone), running("0", "4")}},
		}},
		// Closed before the day it was to begin: its first period is no
		// days long, and its target comes to nothing.
		{
			name: "a repeating goal closed before it began", def: closedEarly, trk: target("12"),
			moments: at("2027-02-01", nil, of("0"), due("0"), health(OnTrack, ReasonDone)),
		},
	}
	runCases(t, cases)
}
