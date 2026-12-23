package dates

import (
	"fmt"
	"time"
)

// WeekdayName is the day of the week in full: "Monday".
func (d Date) WeekdayName() string { return d.utc().Weekday().String() }

// WeekdayShort is the day of the week in three letters: "Mon".
func (d Date) WeekdayShort() string { return d.utc().Format("Mon") }

// MonthName is the month in full: "December".
func (d Date) MonthName() string { return d.Month.String() }

// MonthShort is the month in three letters: "Dec".
func (d Date) MonthShort() string { return d.utc().Format("Jan") }

// Long is the date as a heading says it: "Sunday, December 13".
func (d Date) Long() string { return d.utc().Format("Monday, January 2") }

// Short is the date as a chip says it: "Dec 23".
func (d Date) Short() string { return d.utc().Format("Jan 2") }

// WithWeekday is the date as a sentence names a day this year: "Wed, Dec 23".
func (d Date) WithWeekday() string { return d.utc().Format("Mon, Jan 2") }

// Full is the date with its year: "Dec 23, 2027".
func (d Date) Full() string { return d.utc().Format("Jan 2, 2006") }

// Sentence is the date as a sentence names it, as seen on day today: "Wed,
// Dec 23" in today's year, "Dec 23, 2027" in any other.
func (d Date) Sentence(today Date) string {
	if d.Year == today.Year {
		return d.WithWeekday()
	}
	return d.Full()
}

// ClockTime is the time t shows in its own location, as a sentence says it:
// "3:30 PM".
func ClockTime(t time.Time) string { return t.Format("3:04 PM") }

// RangeLabel is a span of days as a chip says it: "Apr 24" for one day,
// "Jul 8 to 12" inside a month, "Aug 28 to Sep 6" across two.
func RangeLabel(from, to Date) string {
	switch {
	case to.IsZero() || from == to:
		return from.Short()
	case from.Year == to.Year && from.Month == to.Month:
		return fmt.Sprintf("%s to %d", from.Short(), to.Day)
	default:
		return from.Short() + " to " + to.Short()
	}
}

// WeekdayRange is a span of days by name: "Wednesday to Thursday", or one
// name when the span is a single day.
func WeekdayRange(from, to Date) string {
	if from == to {
		return from.WeekdayName()
	}
	return from.WeekdayName() + " to " + to.WeekdayName()
}

// ISOWeekdayName is the name of an ISO weekday number: 1 is "Monday", 7 is
// "Sunday". Anything else is empty.
func ISOWeekdayName(weekday int) string {
	if weekday < 1 || weekday > 7 {
		return ""
	}
	return time.Weekday(weekday % 7).String()
}

// ClockLabel is the time t shows in its own location, on a 12-hour clock with
// no am or pm: "3:00".
func ClockLabel(t time.Time) string { return TimeOf(t).Label() }

// ClockRange is two times as a background event says them: "8:00 to 3:00".
func ClockRange(from, to time.Time) string {
	return ClockLabel(from) + " to " + ClockLabel(to)
}

// Sleeps counts nights the way the wall does: "3 sleeps", "1 sleep".
func Sleeps(n int) string { return Count(n, "sleep", "sleeps") }

// Count is n with the right noun: Count(1, "week", "weeks") is "1 week".
func Count(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
