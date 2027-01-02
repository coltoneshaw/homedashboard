package contacts

import (
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// leap says whether a year has February 29.
func leap(year int) bool { return year%4 == 0 && (year%100 != 0 || year%400 == 0) }

// daysIn is the most days a month can have, February 29 counting.
func daysIn(month int) int {
	switch month {
	case 2:
		return 29
	case 4, 6, 9, 11:
		return 30
	default:
		return 31
	}
}

// in is the day a date falls on in a year: February 29 falls on February 28
// in a year that has none.
func (d *dateRow) in(year int) dates.Date {
	if d.month == 2 && d.day == 29 && !leap(year) {
		return dates.New(year, time.February, 28)
	}
	return dates.New(year, time.Month(d.month), d.day)
}

// next is the date's next day from today, today counting.
func (d *dateRow) next(today dates.Date) dates.Date {
	day := d.in(today.Year)
	if day.Before(today) {
		day = d.in(today.Year + 1)
	}
	return day
}

// yearsOn is how many years it has been on day, the age turned or the years
// married, and false when the year is not known.
func (d *dateRow) yearsOn(day dates.Date) (int, bool) {
	if d.year == nil {
		return 0, false
	}
	return day.Year - *d.year, true
}

// soonest is the contact's date that comes next from today, the first by
// the list's order among those on one day, and false when it has none.
func (c *contactRow) soonest(today dates.Date) (*dateRow, dates.Date, bool) {
	var best *dateRow
	var bestDay dates.Date
	for i := range c.dates {
		day := c.dates[i].next(today)
		if best == nil || day.Before(bestDay) {
			best, bestDay = &c.dates[i], day
		}
	}
	return best, bestDay, best != nil
}

// between is each day the date falls on from from to to, both counting,
// none before the year it first happened.
func (d *dateRow) between(from, to dates.Date) []dates.Date {
	var out []dates.Date
	for y := from.Year; y <= to.Year; y++ {
		if d.year != nil && y < *d.year {
			continue
		}
		if day := d.in(y); day.Between(from, to) {
			out = append(out, day)
		}
	}
	return out
}
