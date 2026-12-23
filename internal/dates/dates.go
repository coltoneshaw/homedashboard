// Package dates holds calendar dates and times of day that belong to no
// instant: "December 14", "18:00". The household lives in one timezone, and
// almost every rule is about a local date (a week runs Monday to Sunday, a
// monthly job belongs to a month), so those rules are written against Date
// and only turn into a time.Time at the edges.
//
// It also holds the words the wall uses for dates and times ("Dec 23",
// "Sunday, December 13", "6:00", "9 am"), so every screen says them the same
// way.
package dates

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"time"
)

// Date is a calendar date with no time and no zone. The zero Date is "no
// date"; see IsZero.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

const isoDate = "2006-01-02"

// New builds a date, normalizing overflow the way time.Date does (month 13 is
// next January, day 0 is the last day of the month before).
func New(year int, month time.Month, day int) Date {
	return Of(time.Date(year, month, day, 0, 0, 0, 0, time.UTC))
}

// Of is the date t falls on in t's own location.
func Of(t time.Time) Date {
	y, m, d := t.Date()
	return Date{Year: y, Month: m, Day: d}
}

// In is the date t falls on in loc.
func In(t time.Time, loc *time.Location) Date { return Of(t.In(loc)) }

// Parse reads YYYY-MM-DD.
func Parse(s string) (Date, error) {
	t, err := time.Parse(isoDate, s)
	if err != nil {
		return Date{}, fmt.Errorf("dates: %q is not a date (want YYYY-MM-DD)", s)
	}
	return Of(t), nil
}

// MustParse is Parse for constants; it panics on a bad date.
func MustParse(s string) Date {
	d, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

// IsZero reports whether d is the zero Date, meaning no date.
func (d Date) IsZero() bool { return d == Date{} }

// String is YYYY-MM-DD.
func (d Date) String() string { return d.utc().Format(isoDate) }

func (d Date) utc() time.Time { return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC) }

// Start is local midnight at the beginning of d in loc.
func (d Date) Start(loc *time.Location) time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, loc)
}

// At is the given local time on d in loc.
func (d Date) At(loc *time.Location, hour, minute int) time.Time {
	return time.Date(d.Year, d.Month, d.Day, hour, minute, 0, 0, loc)
}

// AtTime is tod on d in loc.
func (d Date) AtTime(loc *time.Location, tod TimeOfDay) time.Time {
	return d.At(loc, tod.Hour, tod.Minute)
}

// AddDays is d moved by n days; n may be negative.
func (d Date) AddDays(n int) Date { return New(d.Year, d.Month, d.Day+n) }

// AddMonths is the first of the month n months from d's month. It answers
// the first on purpose: "one month after January 31" has no honest answer.
func (d Date) AddMonths(n int) Date { return New(d.Year, d.Month+time.Month(n), 1) }

// MonthsBetween is how many months later b's month is than a's.
func MonthsBetween(a, b Date) int {
	return (b.Year-a.Year)*12 + int(b.Month) - int(a.Month)
}

// Weekday is the ISO weekday: 1 is Monday, 7 is Sunday.
func (d Date) Weekday() int {
	wd := int(d.utc().Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

// Monday is the Monday of the week containing d. Weeks run Monday to Sunday.
func (d Date) Monday() Date { return d.AddDays(1 - d.Weekday()) }

// MonthStart is the first of d's month.
func (d Date) MonthStart() Date { return Date{Year: d.Year, Month: d.Month, Day: 1} }

// MonthEnd is the last day of d's month.
func (d Date) MonthEnd() Date { return New(d.Year, d.Month+1, 0) }

// DaysInMonth is how many days d's month has.
func (d Date) DaysInMonth() int { return d.MonthEnd().Day }

// Compare is -1 when d is before o, 0 when they are the same day and 1 when
// d is after o.
func (d Date) Compare(o Date) int {
	switch {
	case d.Year != o.Year:
		return cmpInt(d.Year, o.Year)
	case d.Month != o.Month:
		return cmpInt(int(d.Month), int(o.Month))
	default:
		return cmpInt(d.Day, o.Day)
	}
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// Before reports whether d is an earlier day than o.
func (d Date) Before(o Date) bool { return d.Compare(o) < 0 }

// After reports whether d is a later day than o.
func (d Date) After(o Date) bool { return d.Compare(o) > 0 }

// Sub is the number of days from o to d: positive when d is later.
func (d Date) Sub(o Date) int {
	return int(d.utc().Sub(o.utc()).Hours() / 24)
}

// Between reports whether d is on or after from and on or before to.
func (d Date) Between(from, to Date) bool { return !d.Before(from) && !d.After(to) }

// MarshalText writes YYYY-MM-DD, so a Date in a JSON payload is a string.
func (d Date) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText reads YYYY-MM-DD.
func (d *Date) UnmarshalText(b []byte) error {
	parsed, err := Parse(string(b))
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// Scan lets a DATE column be read straight into a Date, through the
// database/sql Scanner interface. A NULL scans as the zero Date; scan into a
// *Date to tell the two apart.
func (d *Date) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*d = Date{}
	case time.Time:
		*d = Of(v)
	default:
		return fmt.Errorf("dates: cannot scan %T into a Date", src)
	}
	return nil
}

// Value lets a Date be bound to a DATE parameter. The zero Date binds as
// NULL.
func (d Date) Value() (driver.Value, error) {
	if d.IsZero() {
		return nil, nil
	}
	return d.utc(), nil
}

// TimeOfDay is a wall-clock time to the minute, with no date and no zone.
type TimeOfDay struct {
	Hour   int
	Minute int
}

// ValidZone reports whether name is an IANA zone a household can live in. The
// zone database must know it; "Local" loads but means the host's zone, so it
// is refused.
func ValidZone(name string) bool {
	if name == "Local" {
		return false
	}
	_, err := time.LoadLocation(name)
	return err == nil
}

// ZoneSentence is what a refused zone name is answered with.
const ZoneSentence = "timezone must be an IANA zone name, such as America/Chicago"

// ParseTimeOfDay reads HH:MM on a 24-hour clock.
func ParseTimeOfDay(s string) (TimeOfDay, error) {
	bad := fmt.Errorf("dates: %q is not a time of day (want HH:MM)", s)
	if len(s) != 5 || s[2] != ':' {
		return TimeOfDay{}, bad
	}
	h, err := strconv.Atoi(s[:2])
	if err != nil || h < 0 || h > 23 {
		return TimeOfDay{}, bad
	}
	m, err := strconv.Atoi(s[3:])
	if err != nil || m < 0 || m > 59 {
		return TimeOfDay{}, bad
	}
	return TimeOfDay{Hour: h, Minute: m}, nil
}

// TimeOf is the time of day t shows in its own location.
func TimeOf(t time.Time) TimeOfDay { return TimeOfDay{Hour: t.Hour(), Minute: t.Minute()} }

// String is HH:MM on a 24-hour clock, the form the API uses.
func (t TimeOfDay) String() string { return fmt.Sprintf("%02d:%02d", t.Hour, t.Minute) }

// Minutes is the number of minutes since midnight.
func (t TimeOfDay) Minutes() int { return t.Hour*60 + t.Minute }

// Label is the 12-hour time with no am or pm, as timelines show it: "6:00",
// "12:30".
func (t TimeOfDay) Label() string {
	return fmt.Sprintf("%d:%02d", hour12(t.Hour), t.Minute)
}

// Spoken is the time as an instruction says it: "9 am", "5:30 pm".
func (t TimeOfDay) Spoken() string {
	half := "am"
	if t.Hour >= 12 {
		half = "pm"
	}
	if t.Minute == 0 {
		return fmt.Sprintf("%d %s", hour12(t.Hour), half)
	}
	return fmt.Sprintf("%d:%02d %s", hour12(t.Hour), t.Minute, half)
}

func hour12(h int) int {
	h %= 12
	if h == 0 {
		return 12
	}
	return h
}

// Scan lets a TIME column be read straight into a TimeOfDay, through the
// database/sql Scanner interface. A NULL scans as midnight; scan into a
// *TimeOfDay to tell the two apart.
func (t *TimeOfDay) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*t = TimeOfDay{}
		return nil
	case string:
		// Postgres sends HH:MM:SS, with fractions only for stored seconds.
		p, err := ParseTimeOfDay(v[:min(5, len(v))])
		if err != nil {
			return fmt.Errorf("dates: cannot scan %q into a TimeOfDay", v)
		}
		*t = p
		return nil
	default:
		return fmt.Errorf("dates: cannot scan %T into a TimeOfDay", src)
	}
}

// Value lets a TimeOfDay be bound to a TIME parameter.
func (t TimeOfDay) Value() (driver.Value, error) {
	return fmt.Sprintf("%02d:%02d:00", t.Hour, t.Minute), nil
}
