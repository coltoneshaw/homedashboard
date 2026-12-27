package home

import (
	"strconv"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// The facts under a day squares tile: which weekday came to the most, how
// the last seven days compare with the seven before, and the biggest day.
// The platform works them out from the days, once, here; the output's module
// gives the words (Number.DayWords).

// The labels of the facts, in the order they are sent.
const (
	DayFactWeekday = "weekday"
	DayFactWeek    = "week"
	DayFactBiggest = "biggest"
)

// dayFactWeekDays is how many days a window needs before its last week is
// held against the week before: two whole weeks.
const dayFactWeekDays = 14

// DayFacts is what a window's days say, before any words.
type DayFacts struct {
	// Weekday is the ISO weekday (1 Monday, 7 Sunday) whose days add up to
	// the most, the earlier in the week on a tie; 0 when the most is
	// nothing.
	Weekday int
	// Week is the last seven days against the seven before: -1 less, 0 the
	// same, 1 more. HasWeek is false while the window has fewer than
	// fourteen days.
	Week    int
	HasWeek bool
	// Biggest is the first day with the most, when the most is more than
	// nothing; zero otherwise.
	Biggest dates.Date
}

// DayFact is one fact in words: its label (DayFactWeekday, DayFactWeek or
// DayFactBiggest) and the line.
type DayFact struct {
	Label, Words string
}

// DayWords are the words a module gives its output's facts. Each part is
// required when DayWords is set.
type DayWords struct {
	// Weekday is the line for the weekday that came to the most, given it
	// as many: "Sundays".
	Weekday func(weekdays string) string
	// Less, More and Same are the lines for the last week against the one
	// before.
	Less, More, Same string
	// Biggest is the line for the biggest day, given it as "Sun 6".
	Biggest func(day string) string
}

// DefaultDayWords are the words for an output that gives none.
var DefaultDayWords = DayWords{
	Weekday: func(weekdays string) string { return "Most on " + weekdays },
	Less:    "Less than last week",
	More:    "More than last week",
	Same:    "Same as last week",
	Biggest: func(day string) string { return "Top day: " + day },
}

// DayFactsOf works out the facts of a window's days, oldest first, every
// day from the window's first to today.
func DayFactsOf(days []DayValue) DayFacts {
	var out DayFacts
	var totals [7]quantity.Quantity
	var most quantity.Quantity
	for _, d := range days {
		totals[d.On.Weekday()-1] += d.Value
		if d.Value > most {
			most, out.Biggest = d.Value, d.On
		}
	}
	top := totals[0]
	at := 0
	for i, total := range totals {
		if total > top {
			top, at = total, i
		}
	}
	if top != 0 {
		out.Weekday = at + 1
	}
	if n := len(days); n >= dayFactWeekDays {
		now, before := sumDays(days[n-7:]), sumDays(days[n-14:n-7])
		out.HasWeek = true
		switch {
		case now < before:
			out.Week = -1
		case now > before:
			out.Week = 1
		}
	}
	return out
}

func sumDays(days []DayValue) quantity.Quantity {
	var sum quantity.Quantity
	for _, d := range days {
		sum += d.Value
	}
	return sum
}

// Say is the facts in the words given, nil for DefaultDayWords, in the
// order of their labels, a fact with nothing to say left out.
func (f DayFacts) Say(words *DayWords) []DayFact {
	if words == nil {
		words = &DefaultDayWords
	}
	out := make([]DayFact, 0, 3)
	if f.Weekday != 0 {
		out = append(out, DayFact{Label: DayFactWeekday, Words: words.Weekday(time.Weekday(f.Weekday%7).String() + "s")})
	}
	if f.HasWeek {
		line := words.Same
		switch f.Week {
		case -1:
			line = words.Less
		case 1:
			line = words.More
		}
		out = append(out, DayFact{Label: DayFactWeek, Words: line})
	}
	if !f.Biggest.IsZero() {
		day := f.Biggest.WeekdayShort() + " " + strconv.Itoa(f.Biggest.Day)
		out = append(out, DayFact{Label: DayFactBiggest, Words: words.Biggest(day)})
	}
	return out
}
