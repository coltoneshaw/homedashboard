package kit

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/dates/repeat"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// WireRepeat writes a rule for the wire; nil, happening once, stays nil.
func WireRepeat(r *repeat.Rule) *wire.Repeat {
	if r == nil {
		return nil
	}
	w := &wire.Repeat{
		Every: string(r.Every), Interval: r.Interval, Weekdays: int(r.Weekdays),
		MonthDay: r.MonthDay, Nth: r.Nth, Weekday: r.Weekday, Count: r.Count,
	}
	if !r.EndsOn.IsZero() {
		w.EndsOn = r.EndsOn.String()
	}
	return w
}

// RepeatOf reads a rule from the wire, answering 422 with the rule's own
// sentence when it cannot be kept from startsOn. nil, happening once, stays
// nil.
func RepeatOf(w *wire.Repeat, startsOn dates.Date) (*repeat.Rule, error) {
	if w == nil {
		return nil, nil
	}
	// A mask past the seven days keeps a bit Valid refuses, so the answer is
	// the rule's own sentence.
	weekdays := dates.EveryWeekday + 1
	if w.Weekdays >= 0 && w.Weekdays <= int(dates.EveryWeekday) {
		weekdays = dates.Weekdays(w.Weekdays)
	}
	r := &repeat.Rule{
		Every: repeat.Every(w.Every), Interval: w.Interval, Weekdays: weekdays,
		MonthDay: w.MonthDay, Nth: w.Nth, Weekday: w.Weekday, Count: w.Count,
	}
	if w.EndsOn != "" {
		on, err := ParseDate("endsOn", w.EndsOn)
		if err != nil {
			return nil, err
		}
		r.EndsOn = on
	}
	if err := r.Valid(startsOn); err != nil {
		return nil, Invalid(err.Error())
	}
	return r, nil
}
