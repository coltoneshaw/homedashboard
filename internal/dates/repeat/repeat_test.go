package repeat

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

func day(s string) dates.Date { return dates.MustParse(s) }

func days(ss ...string) []dates.Date {
	out := make([]dates.Date, 0, len(ss))
	for _, s := range ss {
		out = append(out, day(s))
	}
	return out
}

func TestValid(t *testing.T) {
	t.Parallel()
	start := day("2027-01-06")
	cases := []struct {
		name string
		rule Rule
		want string
	}{
		{"every day", Rule{Every: Day, Interval: 1}, ""},
		{"every weekday", Rule{Every: Week, Interval: 1, Weekdays: dates.WorkWeek}, ""},
		{"monthly on the last Friday", Rule{Every: Month, Interval: 1, Nth: Last, Weekday: 5}, ""},
		{"monthly on the 31st, 730 times", Rule{Every: Month, Interval: 1, MonthDay: 31, Count: 730}, ""},
		{"every 99 years until its first day", Rule{Every: Year, Interval: 99, EndsOn: start}, ""},
		{"no unit", Rule{Interval: 1}, sayEvery},
		{"an hour", Rule{Every: "hour", Interval: 1}, sayEvery},
		{"interval 0", Rule{Every: Day}, sayInterval},
		{"interval 100", Rule{Every: Day, Interval: 100}, sayInterval},
		{"a weekday past Sunday", Rule{Every: Week, Interval: 1, Weekdays: 128}, sayWeekdays},
		{"weekdays off a week rule", Rule{Every: Month, Interval: 1, Weekdays: 1}, sayWeekdaysOffWeek},
		{"a date off a month rule", Rule{Every: Week, Interval: 1, MonthDay: 3}, sayMonthOnly},
		{"an nth off a month rule", Rule{Every: Year, Interval: 1, Nth: 1, Weekday: 1}, sayMonthOnly},
		{"day 32", Rule{Every: Month, Interval: 1, MonthDay: 32}, sayMonthDay},
		{"a date and an nth", Rule{Every: Month, Interval: 1, MonthDay: 3, Nth: 1, Weekday: 1}, sayDayOrNth},
		{"the fifth Monday", Rule{Every: Month, Interval: 1, Nth: 5, Weekday: 1}, sayNth},
		{"an nth without a weekday", Rule{Every: Month, Interval: 1, Nth: 2}, sayNthWithoutWeekday},
		{"weekday 8", Rule{Every: Month, Interval: 1, Nth: 2, Weekday: 8}, sayWeekday},
		{"a weekday without an nth", Rule{Every: Month, Interval: 1, Weekday: 2}, sayWeekdayWithoutNth},
		{"an end and a count", Rule{Every: Day, Interval: 1, EndsOn: day("2027-02-01"), Count: 3}, sayEndsOrCount},
		{"once", Rule{Every: Day, Interval: 1, Count: 1}, sayCount},
		{"731 times", Rule{Every: Day, Interval: 1, Count: 731}, sayCount},
		{"ends before it starts", Rule{Every: Day, Interval: 1, EndsOn: day("2027-01-05")}, sayEndsBeforeStart},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got := ""
			if err := c.rule.Valid(start); err != nil {
				got = err.Error()
			}
			if got != c.want {
				t.Errorf("Valid() = %q, want %q", got, c.want)
			}
		})
	}
	t.Run("no first day skips the end check", func(t *testing.T) {
		t.Parallel()
		r := Rule{Every: Day, Interval: 1, EndsOn: day("2000-01-01")}
		if err := r.Valid(dates.Date{}); err != nil {
			t.Error(err)
		}
	})
}

func TestBlock(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name             string
		every            Every
		interval         int
		start, on        string
		wantFrom, wantTo string
	}{
		{"a day", Day, 1, "2027-12-30", "2028-01-02", "2028-01-02", "2028-01-02"},
		{"2 days across the year end", Day, 2, "2027-12-30", "2028-01-02", "2028-01-01", "2028-01-02"},
		{"5 days across the year end", Day, 5, "2027-12-30", "2028-01-02", "2027-12-30", "2028-01-03"},
		{"5 days over a leap day", Day, 5, "2028-02-25", "2028-03-01", "2028-03-01", "2028-03-05"},
		{"2 days before the first", Day, 2, "2027-12-30", "2027-12-29", "2027-12-28", "2027-12-29"},
		{"a week across the year end", Week, 1, "2027-12-29", "2028-01-01", "2027-12-27", "2028-01-02"},
		{"2 weeks from the first's week", Week, 2, "2027-12-29", "2028-01-05", "2027-12-27", "2028-01-09"},
		{"5 weeks over a leap day", Week, 5, "2027-12-29", "2028-02-01", "2028-01-31", "2028-03-05"},
		{"a week that crosses months", Week, 1, "2027-03-01", "2027-04-01", "2027-03-29", "2027-04-04"},
		{"a week before the first", Week, 1, "2027-03-03", "2027-03-01", "2027-03-01", "2027-03-07"},
		{"a leap February", Month, 1, "2027-11-15", "2028-02-10", "2028-02-01", "2028-02-29"},
		{"2 months across the year end", Month, 2, "2027-11-15", "2028-02-10", "2028-01-01", "2028-02-29"},
		{"5 months across the year end", Month, 5, "2027-11-15", "2028-02-10", "2027-11-01", "2028-03-31"},
		{"a year", Year, 1, "2027-06-01", "2028-03-01", "2028-01-01", "2028-12-31"},
		{"2 years", Year, 2, "2027-06-01", "2028-03-01", "2027-01-01", "2028-12-31"},
		{"5 years", Year, 5, "2027-06-01", "2033-01-01", "2032-01-01", "2036-12-31"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := Rule{Every: c.every, Interval: c.interval}
			from, to := r.Block(day(c.start), day(c.on))
			if from != day(c.wantFrom) || to != day(c.wantTo) {
				t.Errorf("Block = %s to %s, want %s to %s", from, to, c.wantFrom, c.wantTo)
			}
		})
	}
}

func TestDaysIn(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		rule     Rule
		start    string
		from, to string
		want     []dates.Date
	}{
		{
			"every 3 days across the year end",
			Rule{Every: Day, Interval: 3},
			"2027-12-30", "2027-12-01", "2028-01-08",
			days("2027-12-30", "2028-01-02", "2028-01-05", "2028-01-08"),
		},
		{
			"the 31st in Feb and Apr",
			Rule{Every: Month, Interval: 1, MonthDay: 31},
			"2027-01-31", "2027-01-01", "2027-05-31",
			days("2027-01-31", "2027-02-28", "2027-03-31", "2027-04-30", "2027-05-31"),
		},
		{
			"the 30th in a leap February",
			Rule{Every: Month, Interval: 1, MonthDay: 30},
			"2028-01-30", "2028-01-01", "2028-03-31",
			days("2028-01-30", "2028-02-29", "2028-03-30"),
		},
		{
			"the 15th, starting after it",
			Rule{Every: Month, Interval: 1, MonthDay: 15},
			"2027-01-20", "2027-01-01", "2027-03-31",
			days("2027-02-15", "2027-03-15"),
		},
		{
			"every 2 months on the 1st",
			Rule{Every: Month, Interval: 2, MonthDay: 1},
			"2027-11-01", "2027-11-01", "2028-05-31",
			days("2027-11-01", "2028-01-01", "2028-03-01", "2028-05-01"),
		},
		{
			"the third Monday",
			Rule{Every: Month, Interval: 1, Nth: 3, Weekday: 1},
			"2027-01-01", "2027-01-01", "2027-03-31",
			days("2027-01-18", "2027-02-15", "2027-03-15"),
		},
		{
			"the fourth Monday of a month with five",
			Rule{Every: Month, Interval: 1, Nth: 4, Weekday: 1},
			"2027-03-01", "2027-03-01", "2027-03-31",
			days("2027-03-22"),
		},
		{
			"the last Monday, four then five",
			Rule{Every: Month, Interval: 1, Nth: Last, Weekday: 1},
			"2027-02-01", "2027-02-01", "2027-03-31",
			days("2027-02-22", "2027-03-29"),
		},
		{
			"the first Friday",
			Rule{Every: Month, Interval: 1, Nth: 1, Weekday: 5},
			"2027-02-01", "2027-02-01", "2027-03-31",
			days("2027-02-05", "2027-03-05"),
		},
		{
			"a yearly Feb 29",
			Rule{Every: Year, Interval: 1},
			"2028-02-29", "2028-01-01", "2032-12-31",
			days("2028-02-29", "2029-02-28", "2030-02-28", "2031-02-28", "2032-02-29"),
		},
		{
			"every 2 years on Mar 10",
			Rule{Every: Year, Interval: 2},
			"2027-03-10", "2027-01-01", "2031-12-31",
			days("2027-03-10", "2029-03-10", "2031-03-10"),
		},
		{
			"every 2 weeks on Mon, Wed from a Wednesday",
			Rule{Every: Week, Interval: 2, Weekdays: dates.WeekdaysOf(1, 3)},
			"2027-01-06", "2027-01-01", "2027-01-31",
			days("2027-01-06", "2027-01-18", "2027-01-20"),
		},
		{
			"a week any day falls on Sundays",
			Rule{Every: Week, Interval: 1},
			"2027-01-06", "2027-01-01", "2027-01-20",
			days("2027-01-10", "2027-01-17"),
		},
		{
			"a month any day falls on its last",
			Rule{Every: Month, Interval: 1},
			"2027-01-06", "2027-01-01", "2027-03-30",
			days("2027-01-31", "2027-02-28"),
		},
		{
			"ends on a day",
			Rule{Every: Day, Interval: 1, EndsOn: day("2027-01-03")},
			"2027-01-01", "2026-12-01", "2027-01-10",
			days("2027-01-01", "2027-01-02", "2027-01-03"),
		},
		{
			"3 times across a short month, none skipped",
			Rule{Every: Month, Interval: 1, MonthDay: 31, Count: 3},
			"2027-01-31", "2027-01-01", "2027-12-31",
			days("2027-01-31", "2027-02-28", "2027-03-31"),
		},
		{
			"4 times on Mon, Wed, Fri",
			Rule{Every: Week, Interval: 1, Weekdays: dates.WeekdaysOf(1, 3, 5), Count: 4},
			"2027-01-06", "2027-01-01", "2027-02-28",
			days("2027-01-06", "2027-01-08", "2027-01-11", "2027-01-13"),
		},
		{
			"twice, the first month empty",
			Rule{Every: Month, Interval: 1, MonthDay: 15, Count: 2},
			"2027-01-20", "2027-01-01", "2027-12-31",
			days("2027-02-15", "2027-03-15"),
		},
		{"a range after the end", Rule{Every: Day, Interval: 1, Count: 2}, "2027-01-01", "2027-02-01", "2027-02-28", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if err := c.rule.Valid(day(c.start)); err != nil {
				t.Fatal(err)
			}
			got := c.rule.DaysIn(day(c.start), day(c.from), day(c.to))
			if !slices.Equal(got, c.want) {
				t.Errorf("DaysIn = %v, want %v", got, c.want)
			}
		})
	}
	t.Run("every weekday set", func(t *testing.T) {
		t.Parallel()
		monday := day("2027-01-04")
		for set := dates.Weekdays(1); set <= dates.EveryWeekday; set++ {
			r := Rule{Every: Week, Interval: 1, Weekdays: set}
			var want []dates.Date
			for week := range 2 {
				for _, iso := range set.Days() {
					want = append(want, monday.AddDays(7*week+iso-1))
				}
			}
			if got := r.DaysIn(monday, monday, monday.AddDays(13)); !slices.Equal(got, want) {
				t.Errorf("weekdays %d: DaysIn = %v, want %v", set, got, want)
			}
		}
	})
}

func TestNext(t *testing.T) {
	t.Parallel()
	thursdays := Rule{Every: Week, Interval: 1, Weekdays: dates.WeekdaysOf(4)}
	until := thursdays
	until.EndsOn = day("2027-01-14")
	twice := thursdays
	twice.Count = 2
	cases := []struct {
		name  string
		rule  Rule
		start string
		after string
		want  string // "" is none
	}{
		{"before the first", thursdays, "2027-01-07", "2026-12-01", "2027-01-07"},
		{"on a due day", thursdays, "2027-01-07", "2027-01-07", "2027-01-14"},
		{"the day after", thursdays, "2027-01-07", "2027-01-08", "2027-01-14"},
		{"the day before the end", until, "2027-01-07", "2027-01-13", "2027-01-14"},
		{"on the end", until, "2027-01-07", "2027-01-14", ""},
		{"after the end", until, "2027-01-07", "2027-02-01", ""},
		{"after the last time", twice, "2027-01-07", "2027-01-14", ""},
		{"a week any day", Rule{Every: Week, Interval: 1}, "2027-01-06", "2027-01-06", "2027-01-10"},
		{"a week any day on its Sunday", Rule{Every: Week, Interval: 1}, "2027-01-06", "2027-01-10", "2027-01-17"},
		{"the last Friday", Rule{Every: Month, Interval: 1, Nth: Last, Weekday: 5}, "2027-01-01", "2027-01-29", "2027-02-26"},
		{"every 2 weeks on Mon", Rule{Every: Week, Interval: 2, Weekdays: dates.WeekdaysOf(1)}, "2027-01-04", "2027-01-04", "2027-01-18"},
		{"every 2 weeks on Mon from a Wednesday", Rule{Every: Week, Interval: 2, Weekdays: dates.WeekdaysOf(1)}, "2027-01-06", "2026-12-31", "2027-01-18"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, ok := c.rule.Next(day(c.start), day(c.after))
			if c.want == "" {
				if ok {
					t.Errorf("Next = %s, want none", got)
				}
				return
			}
			if !ok || got != day(c.want) {
				t.Errorf("Next = %s %v, want %s", got, ok, c.want)
			}
		})
	}
}

func TestEnded(t *testing.T) {
	t.Parallel()
	start := day("2027-01-01")
	cases := []struct {
		name string
		rule Rule
		on   string
		want bool
	}{
		{"for ever", Rule{Every: Day, Interval: 1}, "2099-01-01", false},
		{"the last of 3 times", Rule{Every: Day, Interval: 1, Count: 3}, "2027-01-03", false},
		{"after 3 times", Rule{Every: Day, Interval: 1, Count: 3}, "2027-01-04", true},
		{"on its end", Rule{Every: Day, Interval: 1, EndsOn: day("2027-03-01")}, "2027-03-01", false},
		{"after its end", Rule{Every: Day, Interval: 1, EndsOn: day("2027-03-01")}, "2027-03-02", true},
		{"twice a week any day", Rule{Every: Week, Interval: 1, Count: 2}, "2027-01-10", false},
		{"after twice a week any day", Rule{Every: Week, Interval: 1, Count: 2}, "2027-01-11", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := c.rule.Ended(start, day(c.on)); got != c.want {
				t.Errorf("Ended = %v, want %v", got, c.want)
			}
		})
	}
}

func TestStretch(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		rule  Rule
		want  string
		alone string // StretchName
	}{
		{"daily", Rule{Every: Day, Interval: 1}, "", ""},
		{"every 3 days", Rule{Every: Day, Interval: 3}, "", ""},
		{"weekly on a day", Rule{Every: Week, Interval: 1, Weekdays: dates.WeekdaysOf(4)}, "This week", "This week"},
		{"weekly any day", Rule{Every: Week, Interval: 1}, "This week", "This week"},
		{"Mon, Wed, Fri", Rule{Every: Week, Interval: 1, Weekdays: dates.WeekdaysOf(1, 3, 5)}, "This week", "This week"},
		{"every 2 weeks", Rule{Every: Week, Interval: 2}, "These 2 weeks", "These 2 weeks"},
		{"monthly", Rule{Every: Month, Interval: 1}, "This month, any day", "This month"},
		{"monthly on the 15th", Rule{Every: Month, Interval: 1, MonthDay: 15}, "This month", "This month"},
		{"every 3 months", Rule{Every: Month, Interval: 3}, "These 3 months, any day", "These 3 months"},
		{"yearly", Rule{Every: Year, Interval: 1}, "This year", "This year"},
		{"every 2 years", Rule{Every: Year, Interval: 2}, "These 2 years", "These 2 years"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			got, name := c.rule.Stretch(), c.rule.StretchName()
			if got != c.want || name != c.alone {
				t.Errorf("Stretch = %q, StretchName = %q; want %q, %q", got, name, c.want, c.alone)
			}
			// The label is the name, or the name and ", any day".
			if got != name && got != name+", any day" {
				t.Errorf("Stretch %q is not built from StretchName %q", got, name)
			}
		})
	}
}

func TestLabel(t *testing.T) {
	t.Parallel()
	start := day("2027-03-10")
	cases := []struct {
		rule Rule
		want string
	}{
		{Rule{Every: Day, Interval: 1}, "Every day"},
		{Rule{Every: Day, Interval: 3}, "Every 3 days"},
		{Rule{Every: Week, Interval: 1, Weekdays: dates.WorkWeek}, "Every weekday"},
		{Rule{Every: Week, Interval: 1}, "Every week, any day"},
		{Rule{Every: Week, Interval: 2}, "Every 2 weeks, any day"},
		{Rule{Every: Week, Interval: 1, Weekdays: dates.WeekdaysOf(4)}, "Every week on Thu"},
		{Rule{Every: Week, Interval: 2, Weekdays: dates.WeekdaysOf(1, 3)}, "Every 2 weeks on Mon, Wed"},
		{Rule{Every: Week, Interval: 2, Weekdays: dates.WorkWeek}, "Every 2 weeks on Mon, Tue, Wed, Thu, Fri"},
		{Rule{Every: Month, Interval: 1}, "Every month, any day"},
		{Rule{Every: Month, Interval: 1, MonthDay: 15}, "Monthly on the 15th"},
		{Rule{Every: Month, Interval: 1, MonthDay: 1}, "Monthly on the 1st"},
		{Rule{Every: Month, Interval: 1, MonthDay: 22}, "Monthly on the 22nd"},
		{Rule{Every: Month, Interval: 1, MonthDay: 13}, "Monthly on the 13th"},
		{Rule{Every: Month, Interval: 3, MonthDay: 3}, "Every 3 months on the 3rd"},
		{Rule{Every: Month, Interval: 1, Nth: 3, Weekday: 1}, "Monthly on the third Monday"},
		{Rule{Every: Month, Interval: 1, Nth: Last, Weekday: 5}, "Monthly on the last Friday"},
		{Rule{Every: Year, Interval: 1}, "Every year on Mar 10"},
		{Rule{Every: Year, Interval: 2}, "Every 2 years on Mar 10"},
		{Rule{Every: Week, Interval: 1, EndsOn: day("2027-06-30")}, "Every week, any day, until Jun 30"},
		{Rule{Every: Day, Interval: 1, EndsOn: day("2028-06-30")}, "Every day, until Jun 30, 2028"},
		{Rule{Every: Month, Interval: 1, MonthDay: 15, Count: 10}, "Monthly on the 15th, 10 times"},
	}
	for _, c := range cases {
		t.Run(c.want, func(t *testing.T) {
			t.Parallel()
			if got := c.rule.Label(start); got != c.want {
				t.Errorf("Label = %q", got)
			}
		})
	}
}

func TestRRULE(t *testing.T) {
	t.Parallel()
	cases := []struct {
		rule Rule
		want string
	}{
		{Rule{Every: Day, Interval: 1}, "RRULE:FREQ=DAILY"},
		{Rule{Every: Day, Interval: 3, Count: 10}, "RRULE:FREQ=DAILY;INTERVAL=3;COUNT=10"},
		{Rule{Every: Week, Interval: 1}, "RRULE:FREQ=WEEKLY"},
		{Rule{Every: Week, Interval: 1, Weekdays: dates.WorkWeek}, "RRULE:FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR"},
		{Rule{Every: Week, Interval: 2, Weekdays: dates.WeekdaysOf(1, 3, 7), EndsOn: day("2027-06-30")}, "RRULE:FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,WE,SU;UNTIL=20270630"},
		{Rule{Every: Month, Interval: 1}, "RRULE:FREQ=MONTHLY"},
		{Rule{Every: Month, Interval: 1, MonthDay: 31}, "RRULE:FREQ=MONTHLY;BYMONTHDAY=31"},
		{Rule{Every: Month, Interval: 1, Nth: 3, Weekday: 1}, "RRULE:FREQ=MONTHLY;BYDAY=3MO"},
		{Rule{Every: Month, Interval: 6, Nth: Last, Weekday: 5, Count: 730}, "RRULE:FREQ=MONTHLY;INTERVAL=6;BYDAY=-1FR;COUNT=730"},
		{Rule{Every: Year, Interval: 99}, "RRULE:FREQ=YEARLY;INTERVAL=99"},
	}
	for _, c := range cases {
		t.Run(c.want, func(t *testing.T) {
			t.Parallel()
			if got := c.rule.RRULE(); got != c.want {
				t.Errorf("RRULE = %q", got)
			}
			back, ok := FromRRULE(c.want)
			if !ok || back != c.rule {
				t.Errorf("FromRRULE = %+v %v, want %+v", back, ok, c.rule)
			}
		})
	}
	t.Run("without the prefix, in another order", func(t *testing.T) {
		t.Parallel()
		got, ok := FromRRULE("BYDAY=WE,MO;INTERVAL=2;FREQ=WEEKLY")
		if want := (Rule{Every: Week, Interval: 2, Weekdays: dates.WeekdaysOf(1, 3)}); !ok || got != want {
			t.Errorf("FromRRULE = %+v %v", got, ok)
		}
	})
	refused := []string{
		"", "RRULE:", "FREQ=HOURLY", "INTERVAL=2", "FREQ=DAILY;FREQ=DAILY", "FREQ=DAILY;INTERVAL=0",
		"FREQ=DAILY;INTERVAL=100", "FREQ=DAILY;INTERVAL=02", "FREQ=DAILY;INTERVAL=+2", "FREQ=DAILY;COUNT=1",
		"FREQ=DAILY;COUNT=731", "FREQ=DAILY;WKST=SU", "FREQ=MONTHLY;BYSETPOS=-1", "FREQ=YEARLY;BYMONTH=3",
		"FREQ=WEEKLY;BYDAY=MO,MO", "FREQ=WEEKLY;BYDAY=XX", "FREQ=WEEKLY;BYDAY=1MO", "FREQ=MONTHLY;BYDAY=MO",
		"FREQ=MONTHLY;BYDAY=5MO", "FREQ=MONTHLY;BYDAY=0MO", "FREQ=MONTHLY;BYDAY=-2FR", "FREQ=MONTHLY;BYDAY=1MO,3MO",
		"FREQ=MONTHLY;BYMONTHDAY=-1", "FREQ=MONTHLY;BYMONTHDAY=1,15", "FREQ=MONTHLY;BYMONTHDAY=3;BYDAY=1MO",
		"FREQ=DAILY;UNTIL=20270630T000000Z", "FREQ=DAILY;UNTIL=20270230", "FREQ=DAILY;UNTIL=20270630;COUNT=3",
		"FREQ=DAILY;", "FREQ=DAILY;COUNT=", "FREQ=DAILY;COUNT",
	}
	for _, s := range refused {
		t.Run("refuses "+s, func(t *testing.T) {
			t.Parallel()
			if r, ok := FromRRULE(s); ok {
				t.Errorf("FromRRULE took it as %+v", r)
			}
		})
	}
}

// TestTodaysChores holds the four cadences chores have today (periods.go)
// to the rules they become: the same period and the same due days.
func TestTodaysChores(t *testing.T) {
	t.Parallel()
	start := day("2026-12-01")
	cases := []struct {
		name    string
		rule    Rule
		anyDay  bool
		period  func(d dates.Date) (from, to dates.Date) // periodStart, and the period's end
		fallsOn func(d dates.Date) bool                  // fallsOn, the Travel week's due days
	}{
		{
			"daily",
			Rule{Every: Day, Interval: 1},
			false,
			func(d dates.Date) (dates.Date, dates.Date) { return d, d },
			func(dates.Date) bool { return true },
		},
		{
			"weekly on a Thursday",
			Rule{Every: Week, Interval: 1, Weekdays: dates.WeekdaysOf(4)},
			false,
			func(d dates.Date) (dates.Date, dates.Date) { return d.Monday(), d.Monday().AddDays(6) },
			func(d dates.Date) bool { return d.Weekday() == 4 },
		},
		{
			"weekly any day",
			Rule{Every: Week, Interval: 1},
			true,
			func(d dates.Date) (dates.Date, dates.Date) { return d.Monday(), d.Monday().AddDays(6) },
			func(d dates.Date) bool { return d.Weekday() == 7 },
		},
		{
			"monthly",
			Rule{Every: Month, Interval: 1},
			true,
			func(d dates.Date) (dates.Date, dates.Date) { return d.MonthStart(), d.MonthEnd() },
			func(d dates.Date) bool { return d == d.MonthEnd() },
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if c.rule.AnyDay() != c.anyDay {
				t.Errorf("AnyDay = %v", !c.anyDay)
			}
			for d := day("2027-01-01"); d.Before(day("2029-01-01")); d = d.AddDays(1) {
				from, to := c.rule.Block(start, d)
				wantFrom, wantTo := c.period(d)
				if from != wantFrom || to != wantTo {
					t.Fatalf("%s: Block = %s to %s, want %s to %s", d, from, to, wantFrom, wantTo)
				}
				if got := len(c.rule.DaysIn(start, d, d)) == 1; got != c.fallsOn(d) {
					t.Fatalf("%s: falls on it %v, want %v", d, got, c.fallsOn(d))
				}
				if n := len(c.rule.DaysIn(start, from, to)); n != 1 {
					t.Fatalf("%s: %d days in its block, want 1", d, n)
				}
			}
		})
	}
}
