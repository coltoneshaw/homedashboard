package repeat

import (
	"strconv"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// The RRULE words for the units and the weekdays, Monday at 1.
var (
	freqOf   = map[Every]string{Day: "DAILY", Week: "WEEKLY", Month: "MONTHLY", Year: "YEARLY"}
	byDayOf  = [8]string{"", "MO", "TU", "WE", "TH", "FR", "SA", "SU"}
	rrulePre = "RRULE:"
)

// RRULE is the rule as an RFC 5545 recurrence rule, "RRULE:FREQ=WEEKLY;
// INTERVAL=2;BYDAY=MO,WE;UNTIL=20270630". A calendar reads a rule with no
// day as falling on its start's day; FromRRULE reads it back as the same
// rule.
func (r *Rule) RRULE() string {
	parts := []string{"FREQ=" + freqOf[r.Every]}
	if r.Interval > 1 {
		parts = append(parts, "INTERVAL="+strconv.Itoa(r.Interval))
	}
	if r.Weekdays != 0 {
		days := make([]string, 0, 7)
		for _, iso := range r.Weekdays.Days() {
			days = append(days, byDayOf[iso])
		}
		parts = append(parts, "BYDAY="+strings.Join(days, ","))
	}
	if r.Nth != 0 && r.Weekday >= 1 && r.Weekday <= 7 {
		parts = append(parts, "BYDAY="+strconv.Itoa(r.Nth)+byDayOf[r.Weekday])
	}
	if r.MonthDay != 0 {
		parts = append(parts, "BYMONTHDAY="+strconv.Itoa(r.MonthDay))
	}
	if !r.EndsOn.IsZero() {
		parts = append(parts, "UNTIL="+strings.ReplaceAll(r.EndsOn.String(), "-", ""))
	}
	if r.Count != 0 {
		parts = append(parts, "COUNT="+strconv.Itoa(r.Count))
	}
	return rrulePre + strings.Join(parts, ";")
}

// FromRRULE reads a recurrence rule, with or without "RRULE:", that is
// inside the subset a Rule holds: FREQ, INTERVAL, BYDAY (weekdays, or one
// such as 3MO or -1FR on a monthly rule), BYMONTHDAY (one day), UNTIL (a
// date, YYYYMMDD) and COUNT, each at most once. Anything else, or a rule
// Valid refuses, is false.
func FromRRULE(s string) (Rule, bool) {
	var r Rule
	seen := map[string]bool{}
	for part := range strings.SplitSeq(strings.TrimPrefix(s, rrulePre), ";") {
		key, value, ok := strings.Cut(part, "=")
		if !ok || value == "" || seen[key] {
			return Rule{}, false
		}
		seen[key] = true
		if !r.read(key, value) {
			return Rule{}, false
		}
	}
	if r.Interval == 0 {
		r.Interval = 1
	}
	if !seen["FREQ"] || r.Valid(dates.Date{}) != nil {
		return Rule{}, false
	}
	return r, true
}

// read takes one part of a recurrence rule into r.
func (r *Rule) read(key, value string) bool {
	var ok bool
	switch key {
	case "FREQ":
		for every, freq := range freqOf {
			if freq == value {
				r.Every, ok = every, true
			}
		}
	case "INTERVAL":
		r.Interval, ok = number(value, 1, MaxInterval)
	case "BYMONTHDAY":
		r.MonthDay, ok = number(value, 1, 31)
	case "COUNT":
		r.Count, ok = number(value, MinCount, MaxCount)
	case "UNTIL":
		if len(value) == 8 {
			d, err := dates.Parse(value[:4] + "-" + value[4:6] + "-" + value[6:])
			r.EndsOn, ok = d, err == nil
		}
	case "BYDAY":
		ok = r.readByDay(value)
	}
	return ok
}

// readByDay takes BYDAY: a list of plain weekdays, or one weekday with its
// place in the month.
func (r *Rule) readByDay(value string) bool {
	items := strings.Split(value, ",")
	for _, item := range items {
		if len(item) < 2 {
			return false
		}
		iso := isoOf(item[len(item)-2:])
		if iso == 0 {
			return false
		}
		if place := item[:len(item)-2]; place != "" {
			nth, ok := number(place, Last, 4)
			if !ok || nth == 0 || len(items) != 1 {
				return false
			}
			r.Nth, r.Weekday = nth, iso
			continue
		}
		if r.Weekdays.Has(iso) {
			return false
		}
		r.Weekdays |= dates.WeekdaysOf(iso)
	}
	return true
}

// isoOf is the ISO weekday of an RRULE day, or 0.
func isoOf(day string) int {
	for iso := 1; iso <= 7; iso++ {
		if byDayOf[iso] == day {
			return iso
		}
	}
	return 0
}

// number reads a whole number from lo to hi, written plainly ("3", not "03"
// or "+3"), so each rule has one spelling.
func number(s string, lo, hi int) (int, bool) {
	n, err := strconv.Atoi(s)
	if err != nil || strconv.Itoa(n) != s || n < lo || n > hi {
		return 0, false
	}
	return n, true
}
