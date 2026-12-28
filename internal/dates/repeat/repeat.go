// Package repeat is the one rule for anything that happens again: a chore, a
// to-do, a calendar event. A Rule says how often ("every 2 weeks on Mon,
// Wed", "monthly on the last Friday", "every week, any day") and when it
// stops; the thing that repeats keeps the day it starts on beside it, and
// every "every N" is counted from that day.
//
// Everything here is a pure function of a rule, its first day and a day: no
// clock, no zone, no I/O. The caller passes the household's today.
//
// A rule is an RRULE subset, one to one (RRULE and FromRRULE), and has its
// words in one place (Label), so no screen words a rule itself.
package repeat

import (
	"errors"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// Every is the unit a rule repeats by.
type Every string

// The units, as the wire and the schema spell them.
const (
	Day   Every = "day"
	Week  Every = "week"
	Month Every = "month"
	Year  Every = "year"
)

// Last is the Nth that means the month's last such weekday.
const Last = -1

// The limits of a rule, as the wire and the schema hold them.
const (
	MaxInterval = 99
	MinCount    = 2
	MaxCount    = 730
)

// Rule is how often something happens again and when it stops. The zero
// parts are "not said": no Weekdays, MonthDay or Nth is any day in the
// block; no EndsOn and no Count is for ever.
type Rule struct {
	Every    Every
	Interval int            // every this many units, 1 to 99
	Weekdays dates.Weekdays // a week rule only: the days of the week it falls on
	MonthDay int            // a month rule only: the date it falls on, 1 to 31
	Nth      int            // a month rule only, with Weekday: 1 to 4, or Last
	Weekday  int            // with Nth: the ISO weekday, 1 Monday to 7 Sunday
	EndsOn   dates.Date     // the last day it can fall on
	Count    int            // or: how many times it happens, 2 to 730
}

// Valid says why a rule cannot be kept, in one plain sentence a person can
// read (kit.Invalid takes it as it is), or nil. startsOn is the first day;
// the zero Date skips the check that the rule ends after it.
func (r *Rule) Valid(startsOn dates.Date) error {
	var sentence string
	switch {
	case r.Every != Day && r.Every != Week && r.Every != Month && r.Every != Year:
		sentence = sayEvery
	case r.Interval < 1 || r.Interval > MaxInterval:
		sentence = sayInterval
	case !r.Weekdays.Valid():
		sentence = sayWeekdays
	case r.Weekdays != 0 && r.Every != Week:
		sentence = sayWeekdaysOffWeek
	case (r.MonthDay != 0 || r.Nth != 0 || r.Weekday != 0) && r.Every != Month:
		sentence = sayMonthOnly
	case r.MonthDay < 0 || r.MonthDay > 31:
		sentence = sayMonthDay
	case r.MonthDay != 0 && (r.Nth != 0 || r.Weekday != 0):
		sentence = sayDayOrNth
	case r.Nth != 0 && (r.Nth < 1 || r.Nth > 4) && r.Nth != Last:
		sentence = sayNth
	case r.Nth != 0 && r.Weekday == 0:
		sentence = sayNthWithoutWeekday
	case r.Weekday != 0 && (r.Weekday < 1 || r.Weekday > 7):
		sentence = sayWeekday
	case r.Weekday != 0 && r.Nth == 0:
		sentence = sayWeekdayWithoutNth
	case !r.EndsOn.IsZero() && r.Count != 0:
		sentence = sayEndsOrCount
	case r.Count != 0 && (r.Count < MinCount || r.Count > MaxCount):
		sentence = sayCount
	case !r.EndsOn.IsZero() && !startsOn.IsZero() && r.EndsOn.Before(startsOn):
		sentence = sayEndsBeforeStart
	default:
		return nil
	}
	return errors.New(sentence)
}

// AnyDay reports whether the rule names no day: a week rule with no
// weekdays or a month rule with neither a date nor an Nth weekday. Such a
// rule happens once in each block, on no particular day; where a day is
// needed (DaysIn, Next, Count) it is the block's last day.
func (r *Rule) AnyDay() bool {
	return r.Every == Week && r.Weekdays == 0 ||
		r.Every == Month && r.MonthDay == 0 && r.Nth == 0
}

// Block is the rule's stretch of time that holds day: interval days counted
// from startsOn; interval weeks, Monday to Sunday, counted from startsOn's
// week; interval calendar months counted from startsOn's month; interval
// calendar years counted from startsOn's year. A day before startsOn is in a
// block before the first.
func (r *Rule) Block(startsOn, day dates.Date) (from, to dates.Date) {
	return r.blockAt(startsOn, r.index(startsOn, day))
}

// DaysIn is the days the rule falls on from from to to, both included, in
// order: never before startsOn and never after the rule ends. For an
// any-day rule it is the last day of each block. The work is bounded by the
// days in the range.
func (r *Rule) DaysIn(startsOn, from, to dates.Date) []dates.Date {
	if from.Before(startsOn) {
		from = startsOn
	}
	if last, ok := r.LastDay(startsOn); ok && last.Before(to) {
		to = last
	}
	var out []dates.Date
	for k := r.index(startsOn, from); ; k++ {
		if blockFrom, _ := r.blockAt(startsOn, k); blockFrom.After(to) {
			return out
		}
		for _, d := range r.daysOf(startsOn, k) {
			if d.Between(from, to) {
				out = append(out, d)
			}
		}
	}
}

// Next is the first day the rule falls on after after (for an any-day rule,
// the first block's last day after it), and false when the rule has ended
// by then. A day before startsOn answers the first time.
func (r *Rule) Next(startsOn, after dates.Date) (dates.Date, bool) {
	from := after.AddDays(1)
	if from.Before(startsOn) {
		from = startsOn
	}
	last, ends := r.LastDay(startsOn)
	// Every block from the first on has a day, so the one holding from, or
	// the next, or (for a first block that starts before startsOn) the one
	// after holds it.
	first := r.index(startsOn, from)
	for k := first; k < first+3; k++ {
		for _, d := range r.daysOf(startsOn, k) {
			if d.Before(from) {
				continue
			}
			if ends && d.After(last) {
				return dates.Date{}, false
			}
			return d, true
		}
	}
	return dates.Date{}, false
}

// LastDay is the last day the rule can fall on: EndsOn, or the Count-th
// time counted from startsOn, done or not. False is for ever. Counting reads
// at most Count+1 blocks, since every block but the first has a day.
func (r *Rule) LastDay(startsOn dates.Date) (dates.Date, bool) {
	if !r.EndsOn.IsZero() {
		return r.EndsOn, true
	}
	if r.Count <= 0 {
		return dates.Date{}, false
	}
	seen := 0
	for k := 0; k <= r.Count; k++ {
		days := r.daysOf(startsOn, k)
		if seen+len(days) >= r.Count {
			return days[r.Count-seen-1], true
		}
		seen += len(days)
	}
	return dates.Date{}, false
}

// Ended reports whether the rule falls on nothing from day on.
func (r *Rule) Ended(startsOn, day dates.Date) bool {
	last, ok := r.LastDay(startsOn)
	return ok && day.After(last)
}

// interval is the rule's interval, at least 1, so an unchecked rule cannot
// divide by zero.
func (r *Rule) interval() int { return max(r.Interval, 1) }

// index is the number of the block that holds day: 0 for startsOn's,
// negative before it.
func (r *Rule) index(startsOn, day dates.Date) int {
	n := r.interval()
	switch r.Every {
	case Week:
		return floorDiv(day.Monday().Sub(startsOn.Monday())/7, n)
	case Month:
		return floorDiv(dates.MonthsBetween(startsOn, day), n)
	case Year:
		return floorDiv(day.Year-startsOn.Year, n)
	default:
		return floorDiv(day.Sub(startsOn), n)
	}
}

// blockAt is block k's first and last day.
func (r *Rule) blockAt(startsOn dates.Date, k int) (from, to dates.Date) {
	n := r.interval()
	switch r.Every {
	case Week:
		from = startsOn.Monday().AddDays(7 * k * n)
		return from, from.AddDays(7*n - 1)
	case Month:
		from = startsOn.AddMonths(k * n)
		return from, from.AddMonths(n).AddDays(-1)
	case Year:
		year := startsOn.Year + k*n
		return dates.New(year, time.January, 1), dates.New(year+n, time.January, 0)
	default:
		from = startsOn.AddDays(k * n)
		return from, from.AddDays(n - 1)
	}
}

// daysOf is the days the rule falls on in block k, in order, none before
// startsOn and with no end applied. A fixed day falls in the block's first
// unit; an any-day rule's day is the block's last.
func (r *Rule) daysOf(startsOn dates.Date, k int) []dates.Date {
	days := r.daysOfBlock(startsOn, k)
	out := days[:0]
	for _, d := range days {
		if !d.Before(startsOn) {
			out = append(out, d)
		}
	}
	return out
}

// daysOfBlock is daysOf before it drops the days before startsOn.
func (r *Rule) daysOfBlock(startsOn dates.Date, k int) []dates.Date {
	from, to := r.blockAt(startsOn, k)
	switch {
	case r.AnyDay():
		return []dates.Date{to}
	case r.Every == Week:
		isos := r.Weekdays.Days()
		days := make([]dates.Date, 0, len(isos))
		for _, iso := range isos {
			days = append(days, from.AddDays(iso-1))
		}
		return days
	case r.Every == Month && r.Nth != 0:
		return []dates.Date{nthWeekday(from, r.Nth, r.Weekday)}
	case r.Every == Month:
		return []dates.Date{dates.New(from.Year, from.Month, min(r.MonthDay, from.DaysInMonth()))}
	case r.Every == Year:
		first := dates.New(from.Year, startsOn.Month, 1)
		return []dates.Date{dates.New(first.Year, first.Month, min(startsOn.Day, first.DaysInMonth()))}
	default:
		return []dates.Date{from}
	}
}

// nthWeekday is the nth ISO weekday of month's month (nth 1 to 4), or its
// last (nth Last).
func nthWeekday(month dates.Date, nth, weekday int) dates.Date {
	if nth == Last {
		end := month.MonthEnd()
		return end.AddDays(-((end.Weekday() - weekday + 7) % 7))
	}
	first := month.MonthStart()
	return first.AddDays((weekday-first.Weekday()+7)%7 + 7*(nth-1))
}

// floorDiv is a/b rounded down, for a block before the first.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}
