package calendar

import (
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/dates/repeat"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// ruleAsked is the rule a write asks for, from its start: nil when it asks
// for none. A ClearRepeat beside a Repeat is refused.
func ruleAsked(in *wire.CalendarEventInput, loc *time.Location) (*repeat.Rule, error) {
	if in.Repeat == nil {
		return nil, nil
	}
	if in.ClearRepeat {
		return nil, kit.Invalid("Clear the repeat or set one, not both.")
	}
	return kit.RepeatOf(in.Repeat, dates.In(in.Start, loc))
}

// rruleOf is the rule as Google is given it. A timed event's last day is
// written as the end of that day where the household lives, in UTC, as
// RFC 5545 asks of an event that starts at a time.
func rruleOf(r *repeat.Rule, allDay bool, loc *time.Location) string {
	rule := r.RRULE()
	if allDay || r.EndsOn.IsZero() {
		return rule
	}
	day := strings.ReplaceAll(r.EndsOn.String(), "-", "")
	last := r.EndsOn.AddDays(1).Start(loc).Add(-time.Second).UTC().Format("20060102T150405Z")
	return strings.Replace(rule, "UNTIL="+day, "UNTIL="+last, 1)
}

// ruleRead reads how an event repeats from the rules Google has for it:
// one rule inside what a Rule holds. A last day written as a time is read
// as its day where the household lives. Anything else is nil: the event is
// shown as repeating, read only.
func ruleRead(recurrence []string, loc *time.Location) *repeat.Rule {
	if len(recurrence) != 1 || !strings.HasPrefix(recurrence[0], "RRULE:") {
		return nil
	}
	parts := strings.Split(recurrence[0], ";")
	for i, part := range parts {
		value, ok := strings.CutPrefix(part, "UNTIL=")
		if !ok {
			continue
		}
		if at, err := time.Parse("20060102T150405Z", value); err == nil {
			parts[i] = "UNTIL=" + strings.ReplaceAll(dates.In(at, loc).String(), "-", "")
		}
	}
	r, ok := repeat.FromRRULE(strings.Join(parts, ";"))
	if !ok {
		return nil
	}
	return &r
}

// labelOf is how a calendar event repeats, in words. A week or month rule
// that names no day falls on its first day's weekday or date (RFC 5545),
// not on any day as a chore's does, so the label reads it that way: "Every
// week on Thu", "Monthly on the 14th". A rule on the 29th to the 31st says
// only that date, as Google skips a month without it. The rule itself, and
// so Repeat and the old words, stay as Google has them.
func labelOf(r *repeat.Rule, first dates.Date) string {
	onFirst := *r
	switch {
	case onFirst.Every == repeat.Week && onFirst.Weekdays == 0:
		onFirst.Weekdays = dates.Weekdays(1) << (first.Weekday() - 1)
	case onFirst.Every == repeat.Month && onFirst.MonthDay == 0 && onFirst.Nth == 0:
		onFirst.MonthDay = first.Day
	}
	return onFirst.Label(first)
}
