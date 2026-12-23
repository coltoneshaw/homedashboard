package score

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// day is a date written as 2027-01-04.
func day(s string) dates.Date { return dates.MustParse(s) }

// q is a quantity written as a person would say it: "3.2" is 3200.
func q(s string) quantity.Quantity {
	v, err := quantity.Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

// add is an amount or a reading logged on a day.
func add(on, amount string) Entry { return Entry{On: day(on), Value: q(amount)} }

// tick is one tick on a day.
func tick(on string) Entry { return Entry{On: day(on), Value: quantity.Scale} }

// ticks is a tick on each of the days.
func ticksOn(on ...string) []Entry {
	out := make([]Entry, 0, len(on))
	for _, o := range on {
		out = append(out, tick(o))
	}
	return out
}

// stepDone is a step ticked on a day.
func stepDone(on string, id int64) Entry {
	return Entry{On: day(on), Value: quantity.Scale, StepID: id}
}

// target is a track with a target and nothing else.
func target(amount string) Track { return Track{HasTarget: true, Target: q(amount)} }

// A check is one thing a case expects of the facts.
type check func(t *testing.T, f Facts)

func same(t *testing.T, what string, got, want quantity.Quantity) {
	t.Helper()
	if got != want {
		t.Errorf("%s is %s, want %s", what, got.Text(3), want.Text(3))
	}
}

func health(h Health, r Reason) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.Health != h || f.Reason != r {
			t.Errorf("health is %q (%q), want %q (%q)", f.Health, f.Reason, h, r)
		}
	}
}

func family(want Family) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.Family != want {
			t.Errorf("family is %q, want %q", f.Family, want)
		}
	}
}

func due(want string) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if !f.HasDue {
			t.Error("has no due")
		}
		same(t, "due", f.Due, q(want))
	}
}

func done(want string) check {
	return func(t *testing.T, f Facts) { t.Helper(); same(t, "done", f.Done, q(want)) }
}

func of(want string) check {
	return func(t *testing.T, f Facts) { t.Helper(); same(t, "of", f.Of, q(want)) }
}

func share(want string) check {
	return func(t *testing.T, f Facts) { t.Helper(); same(t, "share", f.Share, q(want)) }
}

func current(want string) check {
	return func(t *testing.T, f Facts) { t.Helper(); same(t, "current", f.Current, q(want)) }
}

func short(want int) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.ShortPerMille != want {
			t.Errorf("short is %d per mille, want %d", f.ShortPerMille, want)
		}
	}
}

func duePerMille(want int) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.DuePerMille != want {
			t.Errorf("due is %d per mille, want %d", f.DuePerMille, want)
		}
	}
}

func perMilleIs(want int) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.PerMille != want {
			t.Errorf("done is %d per mille, want %d", f.PerMille, want)
		}
	}
}

// running is "done of of" in the running rhythm.
func running(wantDone, wantOf string) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.Running == nil {
			t.Fatal("no running rhythm")
		}
		same(t, "running done", f.Running.Done, q(wantDone))
		same(t, "running of", f.Running.Of, q(wantOf))
	}
}

func runningIn(from, to string) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.Running == nil {
			t.Fatal("no running rhythm")
		}
		if f.Running.From != day(from) || f.Running.To != day(to) {
			t.Errorf("running is %s to %s, want %s to %s", f.Running.From, f.Running.To, from, to)
		}
	}
}

func met(want bool) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.Running == nil {
			t.Fatal("no running rhythm")
		}
		if f.Running.Met != want {
			t.Errorf("running met is %t, want %t", f.Running.Met, want)
		}
	}
}

func left(want string) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.Running == nil {
			t.Fatal("no running rhythm")
		}
		same(t, "running left", f.Running.Left, q(want))
	}
}

func noRunning(t *testing.T, f Facts) {
	t.Helper()
	if f.Running != nil {
		t.Errorf("running is %+v, want none", *f.Running)
	}
}

func ask(amount, by string) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.Ask == nil {
			t.Fatal("no ask")
		}
		same(t, "ask", f.Ask.Amount, q(amount))
		if f.Ask.By != day(by) {
			t.Errorf("ask is by %s, want %s", f.Ask.By, by)
		}
	}
}

// askStep is an ask that names a step; by is "" for a step with no day.
func askStep(id int64, by string) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.Ask == nil {
			t.Fatal("no ask")
		}
		var want dates.Date
		if by != "" {
			want = day(by)
		}
		if f.Ask.StepID != id || f.Ask.By != want || f.Ask.Amount != quantity.Scale {
			t.Errorf("ask is %+v, want step %d by %q", *f.Ask, id, by)
		}
	}
}

func noAsk(t *testing.T, f Facts) {
	t.Helper()
	if f.Ask != nil {
		t.Errorf("ask is %+v, want none", *f.Ask)
	}
}

func reached(want bool) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.ReachedTarget != want {
			t.Errorf("reached target is %t, want %t", f.ReachedTarget, want)
		}
	}
}

func daysLeft(want int) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if !f.HasEnd || f.DaysLeft != want {
			t.Errorf("days left is %d (has end %t), want %d", f.DaysLeft, f.HasEnd, want)
		}
	}
}

func lastOn(want string) check {
	return func(t *testing.T, f Facts) {
		t.Helper()
		if f.LastOn != day(want) {
			t.Errorf("last on is %s, want %s", f.LastOn, want)
		}
	}
}

// noStreak holds that a goal has no streak and no record.
func noStreak(t *testing.T, f Facts) {
	t.Helper()
	if f.Streak != (Streak{}) || len(f.Record) != 0 {
		t.Errorf("streak is %+v and record %v, want none", f.Streak, f.Record)
	}
}

// A moment is one day a goal is asked about, with what was logged by then.
type moment struct {
	on      string
	entries []Entry
	want    []check
}

// A scoreCase is one named case: a goal and the moments it is scored at.
type scoreCase struct {
	name      string
	def       Definition
	trk       Track
	steps     []Step
	revisions []Revision
	skips     []Skip
	moments   []moment
}

// runCases scores every moment of every case as a named subtest.
func runCases(t *testing.T, cases []scoreCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			for _, m := range c.moments {
				f := Score(c.def, c.trk, c.steps, m.entries, c.revisions, c.skips, day(m.on))
				for _, want := range m.want {
					want(t, f)
				}
				if t.Failed() {
					t.Fatalf("on %s", m.on)
				}
			}
		})
	}
}

// at is a case with one moment.
func at(on string, entries []Entry, want ...check) []moment {
	return []moment{{on: on, entries: entries, want: want}}
}

// The 2.2 rows of group I: edits, starts, ends and the calendar.
func TestEditsStartsEndsAndTheCalendar(t *testing.T) {
	t.Parallel()

	t.Run("a_rhythm_changed_mid_window", func(t *testing.T) {
		t.Parallel()
		before := hundredByMarch()
		after := before
		after.Rhythm = RhythmWeek
		change := []Revision{{EffectiveOn: day("2027-02-01"), Field: FieldRhythm, OldText: "month"}}
		saved := []Entry{add("2026-11-30", "20"), add("2026-12-31", "20"), add("2027-01-10", "20")}

		was := Score(before, target("100"), nil, saved, nil, nil, day("2027-01-15"))
		is := Score(after, target("100"), nil, saved, change, nil, day("2027-01-15"))
		if !reflect.DeepEqual(was, is) {
			t.Errorf("15 January reads %+v after the change, and read %+v before it", is, was)
		}

		// 60 had come due; 40 is left over 8 weeks and 3 days.
		f := Score(after, target("100"), nil, saved, change, nil, day("2027-02-08"))
		for _, want := range []check{due("64.745"), short(1000), health(Push, ReasonNone), share("4.745"), running("0", "6")} {
			want(t, f)
		}
		if w := weightOf(slicesOf(RhythmWeek, day("2027-02-01"), day("2027-03-31"), nil)); w != 8_428_571 {
			t.Errorf("the rest of the window weighs %d, want 8428571", w)
		}
	})

	t.Run("a_target_raised_mid_window", func(t *testing.T) {
		t.Parallel()
		// 40 had come due by the end of December; 110 is left over three months.
		raise := []Revision{{EffectiveOn: day("2027-01-01"), Field: FieldTarget, OldMilli: q("100")}}
		forty := []Entry{add("2026-11-30", "20"), add("2026-12-31", "20")}
		f := Score(hundredByMarch(), target("150"), nil, forty, raise, nil, day("2027-02-01"))
		for _, want := range []check{due("76.666"), of("150"), health(Push, ReasonNone), short(1000), share("36.666")} {
			want(t, f)
		}
		sixty := append(slices.Clone(forty), add("2027-01-20", "20"))
		f = Score(hundredByMarch(), target("150"), nil, sixty, raise, nil, day("2027-02-01"))
		for _, want := range []check{due("76.666"), health(OnTrack, ReasonNone)} {
			want(t, f)
		}
	})

	t.Run("a_frame_changed_starts_a_new_stretch", func(t *testing.T) {
		t.Parallel()
		// By a date until the end of May, then ten a week from 1 June, which
		// is a Tuesday. Only what is logged from June on is read in July.
		weekly := Definition{
			Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
			Frame: FrameRepeating, Period: PeriodWeek, Rhythm: RhythmWeek,
			StartOn: day("2027-01-01"),
		}
		change := []Revision{
			{EffectiveOn: day("2027-06-01"), Field: FieldFrame, OldText: "by_date"},
			{EffectiveOn: day("2027-06-01"), Field: FieldPeriod, OldText: ""},
			{EffectiveOn: day("2027-06-01"), Field: FieldRhythm, OldText: "month"},
			{EffectiveOn: day("2027-06-01"), Field: FieldDueOn, OldDate: day("2027-12-31")},
		}
		old := []Entry{add("2027-03-10", "30"), add("2027-05-30", "5")}

		f := Score(weekly, target("10"), nil, old, change, nil, day("2027-05-31"))
		for _, want := range []check{family(FamilyAddsUp), done("35"), of("10")} {
			want(t, f)
		}
		f = Score(weekly, target("10"), nil, append(slices.Clone(old), add("2027-07-06", "4")), change, nil, day("2027-07-07"))
		for _, want := range []check{family(FamilyStandsAlone), done("4"), lastOn("2027-07-06")} {
			want(t, f)
		}

		// The same change to a week paced by the day adds up, so it has a
		// status to read: nothing in the new stretch is "not started",
		// whatever the old one holds.
		daily := weekly
		daily.Rhythm = RhythmDay
		f = Score(daily, target("7"), nil, old, change, nil, day("2027-07-07"))
		for _, want := range []check{family(FamilyAddsUp), done("0"), due("2"), health(Behind, ReasonNone)} {
			want(t, f)
		}
		f = Score(daily, target("7"), nil, old, change, nil, day("2027-07-05"))
		for _, want := range []check{health(NoHealth, ReasonNotStarted), due("0")} {
			want(t, f)
		}
		june := append(slices.Clone(old), add("2027-06-02", "1"))
		f = Score(daily, target("7"), nil, june, change, nil, day("2027-07-05"))
		for _, want := range []check{health(OnTrack, ReasonNone), done("0"), due("0")} {
			want(t, f)
		}
		f = Score(daily, target("7"), nil, june, change, nil, day("2027-07-06"))
		for _, want := range []check{health(Push, ReasonNone), done("0"), due("1")} {
			want(t, f)
		}
		// The week the change fell in is clipped to begin on the Tuesday,
		// and still asks for its own 7 over the six days left.
		f = Score(daily, target("7"), nil, old, change, nil, day("2027-06-03"))
		for _, want := range []check{runningIn("2027-06-03", "2027-06-03"), of("7"), due("2.333")} {
			want(t, f)
		}

		// Looking back at 2027 finds the two stretches: by a date until the
		// end of May, then ten a week, whose first week is cut short.
		withJuly := append(slices.Clone(old), add("2027-07-06", "4"))
		got := Within(weekly, target("10"), nil, withJuly, change, nil, day("2027-01-01"), day("2027-12-31"))
		if len(got) != 2 {
			t.Fatalf("2027 is %d stretches: %+v", len(got), got)
		}
		byDate, weeks := got[0], got[1]
		if byDate.From != day("2027-01-01") || byDate.To != day("2027-05-31") || byDate.Family != FamilyAddsUp ||
			byDate.Marks != nil || byDate.StartsBefore || byDate.RunsOn || byDate.Added != q("35") {
			t.Errorf("the stretch by a date is %+v", byDate)
		}
		if weeks.From != day("2027-06-01") || weeks.To != day("2027-12-31") || weeks.Family != FamilyStandsAlone ||
			weeks.StartsBefore || !weeks.RunsOn || weeks.Added != q("4") {
			t.Errorf("the weekly stretch is %+v", weeks)
		}
		if len(weeks.Marks) != 30 || weeks.Marks[0] != (Mark{From: day("2027-06-01"), To: day("2027-06-06"), Outcome: LeftOut}) {
			t.Errorf("the weekly stretch holds %d marks from %+v", len(weeks.Marks), weeks.Marks[0])
		}
	})

	t.Run("a_closed_goal_keeps_one_answer", func(t *testing.T) {
		t.Parallel()
		closed := twelveAYear()
		closed.ScoreUntil = day("2027-05-10")
		logged := []Entry{add("2027-01-20", "1"), add("2027-03-02", "1"), add("2027-06-15", "3")}
		then := Score(closed, target("12"), nil, logged, nil, nil, day("2027-05-10"))
		later := Score(closed, target("12"), nil, logged, nil, nil, day("2027-09-01"))
		if !reflect.DeepEqual(then, later) {
			t.Errorf("a closed goal reads %+v in September, and read %+v on the day it closed", later, then)
		}
		// The year is cut to the day it closed and still asks for its own 12,
		// over four months and ten days of May (W 4,322,580). Four months
		// had come due: 12 x 4,000,000 / 4,322,580 = 11.104. The chip is
		// judged no harder than the share of the year it had (130 days of
		// 365: 4), which is push. The service words a closed goal by its
		// outcome, never by this health.
		for _, want := range []check{done("2"), of("12"), due("11.104"), health(Push, ReasonNone), lastOn("2027-03-02")} {
			want(t, later)
		}
		open := Score(twelveAYear(), target("12"), nil, logged, nil, nil, day("2027-09-01"))
		done("5")(t, open)
	})

	t.Run("a_year_goal_set_up_in_december_is_not_behind_on_new_years_day", func(t *testing.T) {
		t.Parallel()
		d := hundredByMarch()
		d.StartOn, d.DueOn = day("2026-12-15"), day("2027-12-31")
		sl := slicesOf(RhythmMonth, d.StartOn, d.DueOn, nil)
		if sl[0].Weight != 548_387 || weightOf(sl) != 12_548_387 {
			t.Errorf("December weighs %d of %d, want 548387 of 12548387", sl[0].Weight, weightOf(sl))
		}
		f := Score(d, target("12"), nil, nil, nil, nil, day("2027-01-01"))
		for _, want := range []check{due("0.524"), share("0.956"), health(NoHealth, ReasonNotStarted)} {
			want(t, f)
		}
	})

	t.Run("months_of_different_lengths_weigh_the_same", func(t *testing.T) {
		t.Parallel()
		d := hundredByMarch()
		d.StartOn, d.DueOn = day("2027-01-01"), day("2027-03-31")
		due("30")(t, Score(d, target("90"), nil, nil, nil, nil, day("2027-02-01")))
		due("60")(t, Score(d, target("90"), nil, nil, nil, nil, day("2027-03-01")))
		if w := slicesOf(RhythmMonth, day("2028-02-15"), day("2028-12-31"), nil)[0].Weight; w != 517_241 {
			t.Errorf("15 of a leap February's 29 days weigh %d, want 517241", w)
		}
	})

	t.Run("the_day_changes_at_the_households_midnight", func(t *testing.T) {
		t.Parallel()
		// The kernel is handed local dates; this is the one place a test of
		// it names a zone, to hold where the day it is asked about comes from.
		chicago, err := time.LoadLocation("America/Chicago")
		if err != nil {
			t.Fatal(err)
		}
		before := dates.In(time.Date(2027, time.March, 14, 5, 59, 0, 0, time.UTC), chicago)
		after := dates.In(time.Date(2027, time.March, 14, 6, 0, 0, 0, time.UTC), chicago)
		if before != day("2027-03-13") || after != day("2027-03-14") {
			t.Fatalf("05:59Z is %s and 06:00Z is %s in Chicago", before, after)
		}
		// One a day through March. 14 March is the day the clocks change
		// there, and it is one day like any other.
		d := hundredByMarch()
		d.StartOn, d.DueOn, d.Rhythm = day("2027-03-01"), day("2027-03-31"), RhythmDay
		due("12")(t, Score(d, target("31"), nil, nil, nil, nil, before))
		due("13")(t, Score(d, target("31"), nil, nil, nil, nil, after))
		due("14")(t, Score(d, target("31"), nil, nil, nil, nil, day("2027-03-15")))
	})
}

// TestEveryGoalFollowsOneRule builds every valid combination of shape, frame,
// period, rhythm, weekdays and target, and checks that Score took the branch
// FamilyOf named and no other.
func TestEveryGoalFollowsOneRule(t *testing.T) {
	t.Parallel()
	shapes := []Shape{ShapeTotal, ShapeLevel, ShapeSteps, ShapeDate}
	frames := []Frame{FrameByDate, FrameYear, FrameRepeating, FrameOpen}
	periods := []Period{PeriodNone, PeriodDay, PeriodWeek, PeriodMonth, PeriodYear}
	rhythms := []Rhythm{RhythmEach, RhythmDay, RhythmWeek, RhythmMonth, RhythmQuarter, RhythmYear, RhythmWhole}
	dated := []Step{{ID: 1, Order: 1, DueOn: day("2027-02-01")}, {ID: 2, Order: 2}, {ID: 3, Order: 3, IsGate: true}}
	undated := []Step{{ID: 1, Order: 1}, {ID: 2, Order: 2}}
	logged := []Entry{{On: day("2027-01-05"), Value: q("1"), StepID: 1}, add("2027-02-10", "2")}

	seen := map[Family]int{}
	for _, shape := range shapes {
		for _, frame := range frames {
			for _, period := range periods {
				for _, rhythm := range rhythms {
					for _, weekdays := range []Weekdays{0, 1 | 4} {
						for variant := range 8 {
							hasTarget, hasEnd, isBound := variant&1 != 0, variant&2 != 0, variant&4 != 0
							d := Definition{
								Shape: shape, Frame: frame, Period: period, Rhythm: rhythm, Weekdays: weekdays,
								StartOn: day("2027-01-04"), Step: q("1"), WeekBound: isBound,
							}
							switch shape {
							case ShapeTotal:
								d.Direction, d.Counting = AtLeast, CountSum
								if isBound {
									d.Direction, d.WeekBound = AtMost, false
								}
							case ShapeLevel:
								d.Aggregate = Latest
							case ShapeSteps, ShapeDate:
							}
							if hasEnd || frame == FrameByDate || frame == FrameYear {
								d.DueOn = day("2027-12-31")
							}
							trk := Track{HasTarget: hasTarget, Target: q("12")}
							steps := undated
							if hasTarget {
								steps = dated
							}
							if Validate(d, trk) != nil {
								continue
							}
							want := FamilyOf(d, trk, steps)
							if want != FamilyNone && want != FamilyAddsUp && want != FamilyStandsAlone {
								t.Fatalf("%+v follows %q, which is no rule", d, want)
							}
							seen[want]++
							for _, on := range []string{"2026-12-01", "2027-01-04", "2027-03-03", "2028-02-01"} {
								if got := Score(d, trk, steps, logged, nil, nil, day(on)).Family; got != want {
									t.Errorf("%+v on %s scored as %q, and FamilyOf says %q", d, on, got, want)
								}
							}
						}
					}
				}
			}
		}
	}
	for _, f := range []Family{FamilyNone, FamilyAddsUp, FamilyStandsAlone} {
		if seen[f] == 0 {
			t.Errorf("no combination follows %q", f)
		}
	}
	// The seven rows of the table, each by a goal that lands on it.
	rows := []struct {
		name  string
		def   Definition
		trk   Track
		steps []Step
		want  Family
	}{
		{"a date", Definition{Shape: ShapeDate, Frame: FrameByDate}, Track{}, nil, FamilyNone},
		{"steps bound to weeks", Definition{Shape: ShapeSteps, WeekBound: true}, Track{}, undated, FamilyStandsAlone},
		{"steps with a due day", Definition{Shape: ShapeSteps, Frame: FrameOpen}, Track{}, dated, FamilyAddsUp},
		{"steps with an end date", Definition{Shape: ShapeSteps, DueOn: day("2027-03-31")}, Track{}, undated, FamilyAddsUp},
		{"steps with no day", Definition{Shape: ShapeSteps, Frame: FrameOpen}, Track{}, undated, FamilyNone},
		{"steps where only a gate has a day", Definition{Shape: ShapeSteps}, Track{}, []Step{{ID: 1, IsGate: true, DueOn: day("2027-02-01")}}, FamilyNone},
		{"a level by a date", Definition{Shape: ShapeLevel, DueOn: day("2027-12-31")}, target("5"), nil, FamilyAddsUp},
		{"a level with no end", Definition{Shape: ShapeLevel}, target("5"), nil, FamilyNone},
		{"a level with no target", Definition{Shape: ShapeLevel, DueOn: day("2027-12-31")}, Track{}, nil, FamilyNone},
		{"a total with no target", Definition{Shape: ShapeTotal, Frame: FrameRepeating, Period: PeriodWeek, Rhythm: RhythmWeek}, Track{}, nil, FamilyNone},
		{"an open total", Definition{Shape: ShapeTotal, Frame: FrameOpen, Rhythm: RhythmWhole}, target("100"), nil, FamilyNone},
		{"a week by the week", Definition{Shape: ShapeTotal, Frame: FrameRepeating, Period: PeriodWeek, Rhythm: RhythmWeek}, target("10"), nil, FamilyStandsAlone},
		{"a year by the month", Definition{Shape: ShapeTotal, Frame: FrameRepeating, Period: PeriodYear, Rhythm: RhythmMonth}, target("12"), nil, FamilyAddsUp},
		{"a total by a date", Definition{Shape: ShapeTotal, Frame: FrameByDate, Rhythm: RhythmWhole}, target("100"), nil, FamilyAddsUp},
		{"a habit on fixed days", Definition{Shape: ShapeTotal, Frame: FrameRepeating, Period: PeriodWeek, Rhythm: RhythmEach, Weekdays: 5}, Track{}, nil, FamilyAddsUp},
		{"an unknown shape", Definition{Shape: "wish"}, target("1"), nil, FamilyNone},
	}
	for _, row := range rows {
		if got := FamilyOf(row.def, row.trk, row.steps); got != row.want {
			t.Errorf("%s follows %q, want %q", row.name, got, row.want)
		}
	}
}

// TestScoreIsAPureFunction scores the same arguments twice, checks that
// nothing handed in was changed, and that the order of entries is not an
// input.
func TestScoreIsAPureFunction(t *testing.T) {
	t.Parallel()
	goals := []struct {
		name      string
		def       Definition
		trk       Track
		steps     []Step
		entries   []Entry
		revisions []Revision
		skips     []Skip
		on        string
	}{
		{
			name: "a hundred by march, edited and skipped", def: hundredByMarch(), trk: target("150"),
			entries: []Entry{add("2027-01-20", "20"), add("2026-11-30", "20"), add("2026-12-31", "20")},
			revisions: []Revision{
				{EffectiveOn: day("2027-02-01"), Field: FieldDueOn, OldDate: day("2027-02-28")},
				{EffectiveOn: day("2027-01-01"), Field: FieldTarget, OldMilli: q("100")},
			},
			skips: []Skip{{From: day("2026-12-24"), To: day("2026-12-26")}},
			on:    "2027-02-08",
		},
		{
			name: "a class on fixed days", def: mondayAndWednesday(), trk: target("3"),
			entries: ticksOn("2027-01-14", "2027-01-13", "2027-01-06", "2027-01-04"),
			on:      "2027-01-14",
		},
		{
			name: "a checklist", def: checklist("2027-01-01", "2027-03-31"),
			steps:   []Step{{ID: 3, Order: 3}, {ID: 1, Order: 1}, {ID: 2, Order: 2, IsGate: true}},
			entries: []Entry{stepDone("2027-02-02", 3), stepDone("2027-01-10", 1)},
			on:      "2027-02-20",
		},
		{
			name: "a fund", def: fund(), trk: Track{HasTarget: true, Target: q("2200"), Start: q("1000")},
			entries: []Entry{add("2027-03-20", "1250"), add("2027-02-20", "1200")},
			on:      "2027-04-01",
		},
	}
	for _, g := range goals {
		t.Run(g.name, func(t *testing.T) {
			t.Parallel()
			steps, entries := slices.Clone(g.steps), slices.Clone(g.entries)
			revisions, skips := slices.Clone(g.revisions), slices.Clone(g.skips)

			first := Score(g.def, g.trk, steps, entries, revisions, skips, day(g.on))
			second := Score(g.def, g.trk, steps, entries, revisions, skips, day(g.on))
			if !reflect.DeepEqual(first, second) {
				t.Errorf("scored twice: %+v, then %+v", first, second)
			}
			if first.Family == FamilyNone || first.Health == NoHealth {
				t.Errorf("the goal has no status to compare: %+v", first)
			}
			if !reflect.DeepEqual(steps, g.steps) || !reflect.DeepEqual(entries, g.entries) ||
				!reflect.DeepEqual(revisions, g.revisions) || !reflect.DeepEqual(skips, g.skips) {
				t.Error("Score changed what it was handed")
			}

			slices.Reverse(entries)
			slices.Reverse(steps)
			if turned := Score(g.def, g.trk, steps, entries, revisions, skips, day(g.on)); !reflect.DeepEqual(first, turned) {
				t.Errorf("entries reversed: %+v, and in order %+v", turned, first)
			}
		})
	}
}

// TestValidate holds each refusal by its sentence, and that Score gives a
// refused definition no rule and does not panic.
func TestValidate(t *testing.T) {
	t.Parallel()
	valid := hundredByMarch()
	if err := Validate(valid, target("100")); err != nil {
		t.Fatalf("a valid goal is refused: %v", err)
	}
	weekly := Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountDays,
		Frame: FrameRepeating, Period: PeriodWeek, Rhythm: RhythmWeek, StartOn: day("2027-01-04"),
	}
	cases := []struct {
		name   string
		change func(d *Definition, t *Track)
		want   string
	}{
		{"shape", func(d *Definition, _ *Track) { d.Shape = "wish" }, `score: unknown shape "wish"`},
		{"direction", func(d *Definition, _ *Track) { d.Direction = "" }, `score: unknown direction ""`},
		{"direction on a level", func(d *Definition, _ *Track) {
			d.Shape, d.Aggregate, d.Counting, d.Direction = ShapeLevel, Latest, "", "up"
		}, `score: unknown direction "up"`},
		{"aggregate", func(d *Definition, _ *Track) { d.Shape, d.Direction, d.Counting = ShapeLevel, "", "" }, `score: unknown aggregate ""`},
		{"aggregate on a total", func(d *Definition, _ *Track) { d.Aggregate = "mean" }, `score: unknown aggregate "mean"`},
		{"counting", func(d *Definition, _ *Track) { d.Counting = "weeks" }, `score: unknown counting "weeks"`},
		{"frame", func(d *Definition, _ *Track) { d.Frame = "forever" }, `score: unknown frame "forever"`},
		{"period", func(d *Definition, _ *Track) { d.Period = "fortnight" }, `score: unknown period "fortnight"`},
		{"rhythm", func(d *Definition, _ *Track) { d.Rhythm = "hourly" }, `score: unknown rhythm "hourly"`},
		{"weekday", func(d *Definition, _ *Track) { d.Weekdays = 128 }, "score: weekdays holds a day that is not one of the seven"},
		{"repeating with no period", func(d *Definition, _ *Track) { d.Frame = FrameRepeating }, "score: a repeating goal needs a period"},
		{"a period on another frame", func(d *Definition, _ *Track) { d.Period = PeriodWeek }, "score: only a repeating goal has a period"},
		{"whole with a period", func(d *Definition, _ *Track) { *d = weekly; d.Rhythm = RhythmWhole }, `score: rhythm "whole" cannot pace a period`},
		{"a rhythm longer than the period", func(d *Definition, _ *Track) { *d = weekly; d.Period, d.Rhythm = PeriodMonth, RhythmYear }, `score: rhythm "year" is longer than period "month"`},
		{"a quarter in a month", func(d *Definition, _ *Track) { *d = weekly; d.Period, d.Rhythm = PeriodMonth, RhythmQuarter }, `score: rhythm "quarter" is longer than period "month"`},
		{"a week in a day", func(d *Definition, _ *Track) { *d = weekly; d.Period = PeriodDay }, `score: rhythm "week" is longer than period "day"`},
		{"weekdays by a date", func(d *Definition, _ *Track) { d.Weekdays = 5 }, "score: fixed weekdays need a repeating total by the week, paced by each one"},
		{"weekdays paced by the week", func(d *Definition, _ *Track) { *d = weekly; d.Weekdays = 5 }, "score: fixed weekdays need a repeating total by the week, paced by each one"},
		{"weekdays in a month", func(d *Definition, _ *Track) {
			*d = weekly
			d.Period, d.Rhythm, d.Weekdays = PeriodMonth, RhythmEach, 5
		}, "score: fixed weekdays need a repeating total by the week, paced by each one"},
		{"weekdays on steps", func(d *Definition, _ *Track) {
			*d = weekly
			d.Shape, d.Direction, d.Counting, d.Rhythm, d.Weekdays = ShapeSteps, "", "", RhythmEach, 5
		}, "score: fixed weekdays need a repeating total by the week, paced by each one"},
		{"a date with a target", func(d *Definition, _ *Track) { d.Shape, d.Direction, d.Counting = ShapeDate, "", "" }, "score: a date goal has no target"},
		{"by a date with no date", func(d *Definition, _ *Track) { d.DueOn = dates.Date{} }, "score: a goal by a date or for a year needs its end date"},
		{"a year with no date", func(d *Definition, _ *Track) { d.Frame, d.DueOn = FrameYear, dates.Date{} }, "score: a goal by a date or for a year needs its end date"},
		{"an end before the start", func(d *Definition, _ *Track) { d.DueOn = day("2026-10-31") }, "score: the end date is before the start"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			d, trk := valid, target("100")
			c.change(&d, &trk)
			err := Validate(d, trk)
			if err == nil || err.Error() != c.want {
				t.Fatalf("refused with %v, want %q", err, c.want)
			}
			got := Score(d, trk, nil, []Entry{add("2026-11-30", "20")}, nil, nil, day("2027-01-15"))
			if !reflect.DeepEqual(got, Facts{Family: FamilyNone, Health: NoHealth}) {
				t.Errorf("a refused definition scored as %+v", got)
			}
		})
	}

	t.Run("what it lets through", func(t *testing.T) {
		t.Parallel()
		for name, d := range map[string]Definition{
			"the slide's defaults":            valid,
			"a slide in order":                with(valid, func(d *Definition) { d.Slide = Slide{PushAfter: 1, BehindAfter: 12} }),
			"a slide half set":                with(valid, func(d *Definition) { d.Slide = Slide{PushAfter: 2} }),
			"a slide out of order":            with(valid, func(d *Definition) { d.Slide = Slide{PushAfter: 3, BehindAfter: 3} }),
			"a slide too long":                with(valid, func(d *Definition) { d.Slide = Slide{PushAfter: 2, BehindAfter: 13} }),
			"catch-up on a goal that adds up": with(valid, func(d *Definition) { d.CatchUp = true }),
			"a habit on fixed days":           mondayAndWednesday(),
			"a repeating goal with an end":    with(weekly, func(d *Definition) { d.DueOn = day("2027-03-10") }),
			"each one in a year":              with(weekly, func(d *Definition) { d.Period, d.Rhythm = PeriodYear, RhythmEach }),
		} {
			if err := Validate(d, target("100")); err != nil {
				t.Errorf("%s is refused: %v", name, err)
			}
		}
		if err := Validate(Definition{Shape: ShapeDate, Frame: FrameByDate, Rhythm: RhythmWhole, StartOn: day("2027-12-01"), DueOn: day("2027-12-25")}, Track{}); err != nil {
			t.Errorf("a countdown is refused: %v", err)
		}
	})

	t.Run("a term that was not valid has no rule either", func(t *testing.T) {
		t.Parallel()
		was := []Revision{{EffectiveOn: day("2027-01-01"), Field: FieldRhythm, OldText: "hourly"}}
		got := Score(valid, target("100"), nil, nil, was, nil, day("2026-12-15"))
		if !reflect.DeepEqual(got, Facts{Family: FamilyNone, Health: NoHealth}) {
			t.Errorf("a day in a refused term scored as %+v", got)
		}
		if got := Score(valid, target("100"), nil, nil, was, nil, day("2027-01-15")); got.Family != FamilyAddsUp {
			t.Errorf("a day after it scored as %+v", got)
		}
	})

	t.Run("every word is one the schema stores", func(t *testing.T) {
		t.Parallel()
		words := map[string]bool{
			"total": ShapeTotal.Valid(), "level": ShapeLevel.Valid(), "steps": ShapeSteps.Valid(), "date": ShapeDate.Valid(),
			"at_least": AtLeast.Valid(), "at_most": AtMost.Valid(), "latest": Latest.Valid(), "best": Best.Valid(),
			"by_date": FrameByDate.Valid(), "year": FrameYear.Valid(), "repeating": FrameRepeating.Valid(), "open": FrameOpen.Valid(),
			"sum": CountSum.Valid(), "days": CountDays.Valid(), "": PeriodNone.Valid(),
			"target_milli": FieldTarget.Valid(), "start_milli": FieldStart.Valid(), "floor_milli": FieldFloor.Valid(),
			"due_on": FieldDueOn.Valid(), "start_on": FieldStartOn.Valid(), "frame": FieldFrame.Valid(), "period": FieldPeriod.Valid(),
			"weekdays": FieldWeekdays.Valid(), "rhythm": FieldRhythm.Valid(), "is_catch_up": FieldCatchUp.Valid(),
		}
		for word, ok := range words {
			if !ok {
				t.Errorf("%q is not valid", word)
			}
		}
		if Field("type_key").Valid() || Shape("").Valid() || Direction("").Valid() || Aggregate("").Valid() ||
			Frame("").Valid() || Counting("").Valid() || Rhythm("").Valid() || Period("decade").Valid() {
			t.Error("a word the schema does not store is valid")
		}
		for word, got := range map[string]string{
			"total": string(ShapeTotal), "level": string(ShapeLevel), "steps": string(ShapeSteps), "date": string(ShapeDate),
			"at_least": string(AtLeast), "at_most": string(AtMost), "latest": string(Latest), "best": string(Best),
			"by_date": string(FrameByDate), "year": string(FrameYear), "repeating": string(FrameRepeating), "open": string(FrameOpen),
			"day": string(PeriodDay), "week": string(PeriodWeek), "month": string(PeriodMonth),
			"each": string(RhythmEach), "quarter": string(RhythmQuarter), "whole": string(RhythmWhole),
			"sum": string(CountSum), "days": string(CountDays),
			"on_track": string(OnTrack), "push": string(Push), "behind": string(Behind), "over": string(Over), "none": string(NoHealth),
			"hit": string(Hit), "missed": string(Missed), "caught_up": string(CaughtUp), "left_out": string(LeftOut), "skipped": string(Skipped),
			"adds_up": string(FamilyAddsUp), "stands_alone": string(FamilyStandsAlone),
			"not_started": string(ReasonNotStarted), "done": string(ReasonDone), "reached": string(ReasonReached),
			"overdue": string(ReasonOverdue), "below_floor": string(ReasonBelowFloor), "wrong_way": string(ReasonWrongWay),
			"cap_passed": string(ReasonCapPassed), "missed_run": string(ReasonMissedRun),
		} {
			if got != word {
				t.Errorf("%q is spelled %q", word, got)
			}
		}
		if string(PeriodYear) != "year" || string(RhythmYear) != "year" || string(RhythmDay) != "day" ||
			string(RhythmWeek) != "week" || string(RhythmMonth) != "month" || string(FamilyNone) != "none" || ReasonNone != "" {
			t.Error("a word that two types share is spelled differently")
		}
	})

	t.Run("weekdays", func(t *testing.T) {
		t.Parallel()
		class := Weekdays(1 | 4)
		if !class.Has(1) || class.Has(2) || !class.Has(3) || class.Has(7) || class.Has(0) || class.Has(8) {
			t.Error("Monday and Wednesday holds the wrong days")
		}
		if class.Count() != 2 || Weekdays(0).Count() != 0 || Weekdays(127).Count() != 7 || !Weekdays(64).Has(7) {
			t.Error("the weekdays are counted wrong")
		}
	})
}

// with is a definition with one thing changed.
func with(d Definition, change func(*Definition)) Definition {
	change(&d)
	return d
}

// TestShareOf holds the one function the type registry needs: the share a
// form offers is the share Score reports on the window's first day.
func TestShareOf(t *testing.T) {
	t.Parallel()
	from, to := day("2026-11-01"), day("2027-03-31")
	cases := []struct {
		rhythm Rhythm
		want   string
	}{
		{RhythmMonth, "20"},
		{RhythmWeek, "4.635"},    // 21 weeks and 4 days: 100 / 21.571428
		{RhythmDay, "0.662"},     // 151 days
		{RhythmQuarter, "60.13"}, // 61 of 92 days, and a whole quarter
		{RhythmYear, "241.722"},  // 61 and 90 days of 365
		{RhythmWhole, "100"},
		{RhythmEach, "0"},
	}
	for _, c := range cases {
		got := ShareOf(c.rhythm, from, to, q("100"))
		same(t, "the share by the "+string(c.rhythm), got, q(c.want))
		if c.rhythm == RhythmEach {
			continue
		}
		d := hundredByMarch()
		d.Rhythm = c.rhythm
		if f := Score(d, target("100"), nil, nil, nil, nil, from); f.Share != got {
			t.Errorf("by the %s Score reports a share of %s, and ShareOf %s", c.rhythm, f.Share.Text(3), got.Text(3))
		}
	}
	same(t, "the share of a window that ends before it starts", ShareOf(RhythmMonth, to, from, q("100")), 0)
	same(t, "twelve a year by the month", ShareOf(RhythmMonth, day("2027-01-01"), day("2027-12-31"), q("12")), q("1"))
}

// TestDaysLeft is all a date goal has.
func TestDaysLeft(t *testing.T) {
	t.Parallel()
	if got := DaysLeft(day("2027-12-25"), day("2027-12-15")); got != 10 {
		t.Errorf("ten days before is %d", got)
	}
	if got := DaysLeft(day("2027-12-25"), day("2027-12-26")); got != -1 {
		t.Errorf("the day after is %d", got)
	}
	countdown := Definition{Shape: ShapeDate, Frame: FrameByDate, Rhythm: RhythmWhole, StartOn: day("2027-12-01"), DueOn: day("2027-12-25")}
	f := Score(countdown, Track{}, nil, nil, nil, nil, day("2027-12-15"))
	for _, want := range []check{family(FamilyNone), health(NoHealth, ReasonNone), daysLeft(10), noAsk, noRunning} {
		want(t, f)
	}
}
