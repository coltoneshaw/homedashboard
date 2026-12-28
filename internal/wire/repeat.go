package wire

// Repeat is how often something happens again, as an RRULE subset one to
// one. The thing that repeats sends it beside its startsOn, the first time,
// which every "every N" is counted from, and its repeatLabel, the rule in the
// server's words. No repeat means it happens once.
type Repeat struct {
	// Every is the unit it repeats by.
	Every string `json:"every" enum:"day,week,month,year" tstype:"'day' | 'week' | 'month' | 'year'"`
	// Interval is every this many units.
	Interval int `json:"interval" minimum:"1" maximum:"99"`
	// Weekdays is a week rule's days as a bit mask, Monday 1, Tuesday 2,
	// Wednesday 4 ... Sunday 64; left out for any day of the week.
	Weekdays int `json:"weekdays,omitempty" minimum:"1" maximum:"127"`
	// MonthDay is a month rule's date; in a shorter month it falls on the
	// last day. Left out with nth, or for any day of the month.
	MonthDay int `json:"monthDay,omitempty" minimum:"1" maximum:"31"`
	// Nth is a month rule's first to fourth, or -1 for the last, of weekday.
	Nth int `json:"nth,omitempty" enum:"1,2,3,4,-1" tstype:"1 | 2 | 3 | 4 | -1"`
	// Weekday goes with nth: 1 Monday to 7 Sunday.
	Weekday int `json:"weekday,omitempty" minimum:"1" maximum:"7"`
	// EndsOn is the last day it can fall on; left out with count, or for
	// ever.
	EndsOn string `json:"endsOn,omitempty" format:"date"`
	// Count is how many times it happens, counted from startsOn; left out
	// with endsOn, or for ever.
	Count int `json:"count,omitempty" minimum:"2" maximum:"730"`
}
