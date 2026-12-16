package score

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// TestCalendar holds the units, the weights and the skipped days every rule
// stands on.
func TestCalendar(t *testing.T) {
	t.Parallel()

	t.Run("the unit that holds a day", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			rhythm         Rhythm
			on, from, to   string
			wantDaysInUnit int
		}{
			// Across a month end: Sunday 31 January 2027 and Monday 1 February.
			{RhythmDay, "2027-01-31", "2027-01-31", "2027-01-31", 1},
			{RhythmWeek, "2027-01-31", "2027-01-25", "2027-01-31", 7},
			{RhythmWeek, "2027-02-01", "2027-02-01", "2027-02-07", 7},
			{RhythmMonth, "2027-01-31", "2027-01-01", "2027-01-31", 31},
			{RhythmMonth, "2027-02-01", "2027-02-01", "2027-02-28", 28},
			{RhythmQuarter, "2027-03-31", "2027-01-01", "2027-03-31", 90},
			{RhythmQuarter, "2027-04-01", "2027-04-01", "2027-06-30", 91},
			// A leap February.
			{RhythmDay, "2028-02-29", "2028-02-29", "2028-02-29", 1},
			{RhythmWeek, "2028-02-29", "2028-02-28", "2028-03-05", 7},
			{RhythmMonth, "2028-02-29", "2028-02-01", "2028-02-29", 29},
			{RhythmQuarter, "2028-02-29", "2028-01-01", "2028-03-31", 91},
			{RhythmYear, "2028-02-29", "2028-01-01", "2028-12-31", 366},
			// 1 January 2027 is a Friday: its week began in the year before.
			{RhythmDay, "2027-01-01", "2027-01-01", "2027-01-01", 1},
			{RhythmWeek, "2027-01-01", "2026-12-28", "2027-01-03", 7},
			{RhythmMonth, "2027-01-01", "2027-01-01", "2027-01-31", 31},
			{RhythmQuarter, "2027-01-01", "2027-01-01", "2027-03-31", 90},
			{RhythmYear, "2027-01-01", "2027-01-01", "2027-12-31", 365},
			{RhythmYear, "2026-12-31", "2026-01-01", "2026-12-31", 365},
			// The last quarter, and the two that begin in July and October.
			{RhythmQuarter, "2027-09-30", "2027-07-01", "2027-09-30", 92},
			{RhythmQuarter, "2027-12-31", "2027-10-01", "2027-12-31", 92},
			// Each and whole have no calendar unit: the day.
			{RhythmEach, "2027-05-05", "2027-05-05", "2027-05-05", 1},
			{RhythmWhole, "2027-05-05", "2027-05-05", "2027-05-05", 1},
			{"hourly", "2027-05-05", "2027-05-05", "2027-05-05", 1},
		}
		for _, c := range cases {
			u := unitOf(c.rhythm, day(c.on))
			if u.From != day(c.from) || u.To != day(c.to) || u.days() != c.wantDaysInUnit {
				t.Errorf("the %s of %s is %s to %s (%d days), want %s to %s (%d)",
					c.rhythm, c.on, u.From, u.To, u.days(), c.from, c.to, c.wantDaysInUnit)
			}
		}
	})

	t.Run("the weight of a slice", func(t *testing.T) {
		t.Parallel()
		// A whole unit weighs a million whatever its length.
		for _, month := range []string{"2027-01-01", "2027-02-01", "2028-02-01", "2027-04-01"} {
			from := day(month)
			sl := slicesOf(RhythmMonth, from, from.MonthEnd(), nil)
			if len(sl) != 1 || sl[0].Weight != 1_000_000 {
				t.Errorf("the month of %s is %+v, want one slice of 1000000", month, sl)
			}
		}
		// A clipped slice weighs its part: a window from Wednesday 6 January
		// to Tuesday 19 January 2027 is five days, a week and two days.
		got := slicesOf(RhythmWeek, day("2027-01-06"), day("2027-01-19"), nil)
		want := []slice{
			{From: day("2027-01-06"), To: day("2027-01-10"), Weight: 714_285},
			{From: day("2027-01-11"), To: day("2027-01-17"), Weight: 1_000_000},
			{From: day("2027-01-18"), To: day("2027-01-19"), Weight: 285_714},
		}
		if len(got) != len(want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("slice %d is %+v, want %+v", i, got[i], want[i])
			}
		}
		if weightOf(got) != 1_999_999 {
			t.Errorf("together they weigh %d", weightOf(got))
		}
		// Whole is one slice, the window. Each has none, and neither has a
		// window that ends before it starts or a word that is no rhythm.
		whole := slicesOf(RhythmWhole, day("2026-11-01"), day("2027-03-31"), nil)
		if len(whole) != 1 || whole[0] != (slice{From: day("2026-11-01"), To: day("2027-03-31"), Weight: 1_000_000}) {
			t.Errorf("whole is %+v", whole)
		}
		if sl := slicesOf(RhythmEach, day("2026-11-01"), day("2027-03-31"), nil); sl != nil {
			t.Errorf("each has slices: %+v", sl)
		}
		if sl := slicesOf(RhythmMonth, day("2027-03-31"), day("2026-11-01"), nil); sl != nil {
			t.Errorf("a window that ends before it starts has slices: %+v", sl)
		}
		if sl := slicesOf("hourly", day("2026-11-01"), day("2027-03-31"), nil); sl != nil {
			t.Errorf("an unknown rhythm has slices: %+v", sl)
		}
		// A quarter and a year by their days: 61 of 92, and 90 of 365.
		quarters := slicesOf(RhythmQuarter, day("2026-11-01"), day("2027-03-31"), nil)
		years := slicesOf(RhythmYear, day("2026-11-01"), day("2027-03-31"), nil)
		if len(quarters) != 2 || quarters[0].Weight != 663_043 || quarters[1].Weight != 1_000_000 {
			t.Errorf("by the quarter: %+v", quarters)
		}
		if len(years) != 2 || years[0].Weight != 167_123 || years[1].Weight != 246_575 {
			t.Errorf("by the year: %+v", years)
		}
		if days := slicesOf(RhythmDay, day("2027-02-27"), day("2027-03-02"), nil); len(days) != 4 || weightOf(days) != 4_000_000 {
			t.Errorf("by the day: %+v", days)
		}
	})

	t.Run("skipped days", func(t *testing.T) {
		t.Parallel()
		// Two skips that overlap on the 13th and 14th cover six days.
		skips := []Skip{
			{From: day("2027-01-11"), To: day("2027-01-14")},
			{From: day("2027-01-13"), To: day("2027-01-16")},
		}
		if got := skippedDays(day("2027-01-01"), day("2027-01-31"), skips); got != 6 {
			t.Errorf("%d days of January are skipped, want 6", got)
		}
		if got := skippedDays(day("2027-01-14"), day("2027-01-20"), skips); got != 3 {
			t.Errorf("%d days from the 14th are skipped, want 3", got)
		}
		if got := skippedDays(day("2027-01-01"), day("2027-01-31"), nil); got != 0 {
			t.Errorf("%d days are skipped with no skip", got)
		}
		// The week of 11 January keeps one day of seven; January keeps 25 of 31.
		week := slicesOf(RhythmWeek, day("2027-01-11"), day("2027-01-17"), skips)
		month := slicesOf(RhythmMonth, day("2027-01-01"), day("2027-01-31"), skips)
		window := slicesOf(RhythmWhole, day("2027-01-01"), day("2027-01-31"), skips)
		if week[0].Weight != 142_857 || month[0].Weight != 806_451 || window[0].Weight != 806_451 {
			t.Errorf("the week weighs %d, the month %d and the window %d", week[0].Weight, month[0].Weight, window[0].Weight)
		}
	})

	t.Run("has come due is one comparison", func(t *testing.T) {
		t.Parallel()
		// A slice whose last day is e has come due on every later day, and
		// not on e itself.
		november := slicesOf(RhythmMonth, day("2026-11-01"), day("2026-11-30"), nil)[0]
		if november.To.Before(day("2026-11-30")) || !november.To.Before(day("2026-12-01")) {
			t.Error("November has come due on its own last day, or has not the day after")
		}
		if earlier(day("2027-01-02"), day("2027-01-01")) != day("2027-01-01") || later(day("2027-01-02"), day("2027-01-01")) != day("2027-01-02") ||
			earlier(day("2027-01-01"), day("2027-01-02")) != day("2027-01-01") || later(day("2027-01-01"), day("2027-01-02")) != day("2027-01-02") {
			t.Error("the earlier or the later of two days is wrong")
		}
		if (dates.Date{}) != (unit{}).From {
			t.Error("the zero unit has a day")
		}
	})
}

// tenMilesAWeek is group B's goal: ten miles a week from Monday 4 January
// 2027, step 0.1.
func tenMilesAWeek() Definition {
	return Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("0.1"),
		Frame: FrameRepeating, Period: PeriodWeek, Rhythm: RhythmWeek,
		StartOn: day("2027-01-04"),
	}
}

// TestWindowOf holds what "Skip this week" covers for each kind of goal,
// and which goals have no window to skip.
func TestWindowOf(t *testing.T) {
	t.Parallel()
	capNotPaced := with(monthlyCap(), func(d *Definition) { d.Rhythm = RhythmMonth })
	plan := Definition{
		Shape: ShapeSteps, Frame: FrameByDate, Rhythm: RhythmEach, WeekBound: true,
		StartOn: day("2027-01-04"), DueOn: day("2027-01-24"),
	}
	countdown := Definition{
		Shape: ShapeDate, Frame: FrameByDate, Rhythm: RhythmWhole,
		StartOn: day("2027-12-01"), DueOn: day("2027-12-25"),
	}
	cases := []struct {
		name     string
		def      Definition
		on       string
		from, to string // empty when there is no window
	}{
		{"a weekly count on a wednesday", tenMilesAWeek(), "2027-01-06", "2027-01-04", "2027-01-10"},
		{"a monthly cap paced by the week", monthlyCap(), "2026-06-18", "2026-06-01", "2026-06-30"},
		{"a monthly cap not paced", capNotPaced, "2026-06-18", "2026-06-01", "2026-06-30"},
		{"a hundred by march, twenty a month", hundredByMarch(), "2027-01-15", "2027-01-01", "2027-01-31"},
		{"twelve a year by the month is its year", twelveAYear(), "2027-08-15", "2027-01-01", "2027-12-31"},
		{"a week-bound list", plan, "2027-01-13", "2027-01-11", "2027-01-17"},
		{"a habit on fixed days", mondayAndWednesday(), "2027-01-14", "2027-01-11", "2027-01-17"},
		{
			"by the quarter, not clipped to the goal's life", with(hundredByMarch(), func(d *Definition) { d.Rhythm = RhythmQuarter }),
			"2026-11-20", "2026-10-01", "2026-12-31",
		},
		{"a date", countdown, "2027-12-10", "", ""},
		{"four trips this year, not paced", with(yearOfTrips(), func(d *Definition) { d.Rhythm = RhythmWhole }), "2027-05-05", "", ""},
		{"four trips this year, each one", yearOfTrips(), "2027-05-05", "", ""},
		{"an unknown rhythm", with(hundredByMarch(), func(d *Definition) { d.Rhythm = "hourly" }), "2027-01-15", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			from, to, ok := WindowOf(c.def, day(c.on))
			if c.from == "" {
				if ok || !from.IsZero() || !to.IsZero() {
					t.Errorf("the window is %s to %s (ok %t), want none", from, to, ok)
				}
				return
			}
			if !ok || from != day(c.from) || to != day(c.to) {
				t.Errorf("the window is %s to %s (ok %t), want %s to %s", from, to, ok, c.from, c.to)
			}
		})
	}
}

// TestAway holds what time away means for a goal: whole weeks where the goal
// is paced or judged by the day or the week, the days themselves otherwise.
func TestAway(t *testing.T) {
	t.Parallel()
	// Away from Wednesday 14 July 2027 to Tuesday 20 July.
	from, to := day("2027-07-14"), day("2027-07-20")
	weeks := Skip{From: day("2027-07-12"), To: day("2027-07-25")}
	days := Skip{From: from, To: to}
	daily := Definition{
		Shape: ShapeTotal, Direction: AtLeast, Counting: CountSum, Step: q("1"),
		Frame: FrameRepeating, Period: PeriodDay, Rhythm: RhythmDay, StartOn: day("2027-01-04"),
	}
	plan := Definition{
		Shape: ShapeSteps, Frame: FrameByDate, Rhythm: RhythmEach, WeekBound: true,
		StartOn: day("2027-07-05"), DueOn: day("2027-08-29"),
	}
	byTheWeek := with(hundredByMarch(), func(d *Definition) {
		d.StartOn, d.DueOn, d.Rhythm = day("2027-06-01"), day("2027-09-30"), RhythmWeek
	})
	cases := []struct {
		name string
		def  Definition
		want Skip
	}{
		{"ten miles a week", tenMilesAWeek(), weeks},
		{"a habit on fixed days", mondayAndWednesday(), weeks},
		{"a total by a date paced by the week", byTheWeek, weeks},
		{"twenty minutes a day", daily, weeks},
		{"a week-bound list", plan, weeks},
		{"a monthly cap", with(monthlyCap(), func(d *Definition) { d.Rhythm = RhythmMonth }), days},
		{"twelve a year paced by the month", twelveAYear(), days},
		{"a rhythm of whole", with(byTheWeek, func(d *Definition) { d.Rhythm = RhythmWhole }), days},
		{"each one", yearOfTrips(), days},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := Away(c.def, from, to); got != c.want {
				t.Errorf("away is %s to %s, want %s to %s", got.From, got.To, c.want.From, c.want.To)
			}
		})
	}
	t.Run("a run inside one week is that week", func(t *testing.T) {
		t.Parallel()
		want := Skip{From: day("2027-07-12"), To: day("2027-07-18")}
		if got := Away(tenMilesAWeek(), day("2027-07-13"), day("2027-07-15")); got != want {
			t.Errorf("away is %s to %s, want %s to %s", got.From, got.To, want.From, want.To)
		}
		if got := Away(tenMilesAWeek(), day("2027-07-18"), day("2027-07-18")); got != want {
			t.Errorf("a Sunday away is %s to %s, want %s to %s", got.From, got.To, want.From, want.To)
		}
	})
}
