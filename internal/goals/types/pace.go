package types

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// Stated is what the new-goal form knows before it asks how to keep pace.
type Stated struct {
	Frame    score.Frame
	Period   score.Period
	Weekdays score.Weekdays
	StartOn  dates.Date
	DueOn    dates.Date
	Target   quantity.Quantity
	HasSteps bool
}

// PaceOption is one answer the form may offer to "Keep pace by...".
type PaceOption struct {
	Rhythm    score.Rhythm
	Share     quantity.Quantity // what comes due at the end of each whole rhythm; zero for "don't pace it" and each one
	IsUnpaced bool
}

// PaceOffer is what the form offers for keeping pace, and what it starts on.
type PaceOffer struct {
	Asks      bool // the goal is stated over more than a month, so the form puts the question
	Options   []PaceOption
	Suggested score.Rhythm
}

// The lengths, in days, at which a goal stated by a date is paced more
// coarsely, and over which the form asks at all.
const (
	byTheDayUpTo   = 14
	byTheWeekUpTo  = 42
	byTheMonthUpTo = 1096 // three years and a day
	quarterOver    = 183  // half a year
	asksOver       = 31
)

// Pace is what the form offers for keeping pace with a goal of t stated as
// s. The first rule that fits wins: a date has no rhythm; steps, a repeating
// goal on set days, and an open goal have one each, without asking; a goal
// repeating by the day, week or month is paced by its period; a goal
// repeating by the year, or stated by a date more than a month off, asks.
// Every share is the kernel's own (score.ShareOf), so what the form says and
// what the tile shows cannot differ.
func Pace(t Type, s Stated) PaceOffer {
	switch {
	case t.Shape == score.ShapeDate:
		return PaceOffer{}
	case s.HasSteps || t.Shape == score.ShapeSteps:
		return single(score.RhythmEach, 0)
	case s.Frame == score.FrameOpen:
		return single(score.RhythmWhole, 0)
	case s.Frame == score.FrameRepeating:
		return paceRepeating(t, s)
	default:
		return paceByDate(t, s)
	}
}

// single is an offer that does not ask: one option, already chosen.
func single(r score.Rhythm, share quantity.Quantity) PaceOffer {
	return PaceOffer{Options: []PaceOption{{Rhythm: r, Share: share}}, Suggested: r}
}

// paceRepeating is a repeating goal: set days are item by item, a day, week
// or month is paced by itself (or the type's shorter hint), and a year asks.
func paceRepeating(t Type, s Stated) PaceOffer {
	from, to := periodHolding(s)
	if s.Weekdays != 0 {
		return single(score.RhythmEach, 0)
	}
	if s.Period != score.PeriodYear {
		r := score.Rhythm(s.Period)
		if t.SuggestRhythm != "" && span(t.SuggestRhythm) <= span(r) {
			r = t.SuggestRhythm
		}
		return single(r, share(r, from, to, s.Target))
	}
	step := stepOf(t)
	suggested := score.RhythmEach
	switch {
	case quantity.CmpProducts(int64(s.Target), 1, int64(step), 12) >= 0:
		suggested = score.RhythmMonth
	case quantity.CmpProducts(int64(s.Target), 1, int64(step), 4) >= 0:
		suggested = score.RhythmQuarter
	}
	offer := PaceOffer{Asks: true, Suggested: suggested}
	for _, r := range []score.Rhythm{score.RhythmWeek, score.RhythmMonth, score.RhythmQuarter} {
		offer.Options = append(offer.Options, PaceOption{Rhythm: r, Share: share(r, from, to, s.Target)})
	}
	offer.Options = append(offer.Options, PaceOption{Rhythm: score.RhythmYear, IsUnpaced: true})
	if suggested == score.RhythmEach {
		offer.Options = append(offer.Options, PaceOption{Rhythm: score.RhythmEach})
	}
	return offer
}

// paceByDate is a goal by a date or for a year: paced by its length, made
// coarser while a share would be less than one step, and asked when it is
// more than a month off.
func paceByDate(t Type, s Stated) PaceOffer {
	if s.DueOn.IsZero() || s.DueOn.Before(s.StartOn) {
		return single(score.RhythmWhole, 0)
	}
	days := s.DueOn.Sub(s.StartOn) + 1
	suggested := score.RhythmYear
	switch {
	case days <= byTheDayUpTo:
		suggested = score.RhythmDay
	case days <= byTheWeekUpTo:
		suggested = score.RhythmWeek
	case days <= byTheMonthUpTo:
		suggested = score.RhythmMonth
	}
	step := stepOf(t)
	for suggested != score.RhythmEach && share(suggested, s.StartOn, s.DueOn, s.Target) < step {
		suggested = coarser(suggested, days)
	}
	if days <= asksOver {
		return single(suggested, share(suggested, s.StartOn, s.DueOn, s.Target))
	}
	offer := PaceOffer{Asks: true, Suggested: suggested}
	rhythms := []score.Rhythm{score.RhythmWeek, score.RhythmMonth}
	if days > quarterOver {
		rhythms = append(rhythms, score.RhythmQuarter)
	}
	if days > byTheMonthUpTo {
		rhythms = append(rhythms, score.RhythmYear)
	}
	for _, r := range rhythms {
		offer.Options = append(offer.Options, PaceOption{Rhythm: r, Share: share(r, s.StartOn, s.DueOn, s.Target)})
	}
	if suggested == score.RhythmEach {
		offer.Options = append(offer.Options, PaceOption{Rhythm: score.RhythmEach})
	}
	offer.Options = append(offer.Options, PaceOption{Rhythm: score.RhythmWhole, IsUnpaced: true})
	return offer
}

// coarser is the next rhythm to try when r's share is under a step: a day
// becomes a week and a week a month; a month becomes a quarter only for a
// goal over half a year off; anything else is item by item.
func coarser(r score.Rhythm, days int) score.Rhythm {
	switch r {
	case score.RhythmDay:
		return score.RhythmWeek
	case score.RhythmWeek:
		return score.RhythmMonth
	case score.RhythmMonth:
		if days > quarterOver {
			return score.RhythmQuarter
		}
		return score.RhythmEach
	case score.RhythmQuarter, score.RhythmYear, score.RhythmEach, score.RhythmWhole:
		return score.RhythmEach
	default: // not a rhythm: item by item is always possible
		return score.RhythmEach
	}
}

// share is one whole rhythm's worth of target over from..to, as the kernel
// works it out. Each one and "don't pace it" have none.
func share(r score.Rhythm, from, to dates.Date, target quantity.Quantity) quantity.Quantity {
	if r == score.RhythmEach || r == score.RhythmWhole {
		return 0
	}
	return score.ShareOf(r, from, to, target)
}

// periodHolding is the whole calendar period of a repeating goal that holds
// its first day.
func periodHolding(s Stated) (from, to dates.Date) {
	d := score.Definition{Frame: score.FrameRepeating, Period: s.Period, Rhythm: score.Rhythm(s.Period)}
	from, to, _ = score.WindowOf(d, s.StartOn)
	return from, to
}

// stepOf is the type's step, never less than one thousandth.
func stepOf(t Type) quantity.Quantity { return max(t.Unit.Step, 1) }
