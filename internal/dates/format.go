package dates

import (
	"fmt"
	"time"
)

// WeekdayName is the day of the week in full: "Monday".
func (d Date) WeekdayName() string { return d.utc().Weekday().String() }

// WeekdayShort is the day of the week in three letters: "Mon".
func (d Date) WeekdayShort() string { return d.utc().Format("Mon") }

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

// ClockLabel is the time t shows in its own location, on a 12-hour clock with
// no am or pm: "3:00".
func ClockLabel(t time.Time) string { return TimeOf(t).Label() }

// ClockRange is two times as a background event says them: "8:00 to 3:00".
func ClockRange(from, to time.Time) string {
	return ClockLabel(from) + " to " + ClockLabel(to)
}

// WhenWords are an event's times in words, read in the zone start and end
// carry: the whole span ("5:00 to 6:30") and the start alone ("5:00"). An
// all-day event is "All day" for both. The calendar says a stored event's
// time with it, and a feature that puts a timed date on the calendar says
// its own the same way.
func WhenWords(start, end time.Time, allDay bool) (span, from string) {
	if allDay {
		return "All day", "All day"
	}
	return ClockRange(start, end), ClockLabel(start)
}

// Count is n with the right noun: Count(1, "week", "weeks") is "1 week".
func Count(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
