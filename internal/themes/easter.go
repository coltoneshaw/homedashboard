package themes

import (
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// easterSunday is Easter in a year of the Gregorian calendar, by the
// anonymous Gregorian computus.
func easterSunday(year int) dates.Date {
	a := year % 19
	b, c := year/100, year%100
	d, e := b/4, b%4
	g := (b - (b+8)/25 + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	l := (32 + 2*e + 2*(c/4) - h - c%4) % 7
	m := (a + 11*h + 22*l) / 451
	n := h + l - 7*m + 114
	return dates.New(year, time.Month(n/31), n%31+1)
}
