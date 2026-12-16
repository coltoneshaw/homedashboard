package score

import "github.com/coltoneshaw/homedashboard/internal/dates"

// wholeUnit is the weight of a whole rhythm with no skipped day.
const wholeUnit = 1_000_000

// unit is one calendar unit of a rhythm, both ends included.
type unit struct{ From, To dates.Date }

// unitOf is the calendar unit of r that holds d: Monday to Sunday, the
// calendar month, the quarter from January, April, July or October, or the
// calendar year.
func unitOf(r Rhythm, d dates.Date) unit {
	switch r {
	case RhythmWeek:
		monday := d.Monday()
		return unit{From: monday, To: monday.AddDays(6)}
	case RhythmMonth:
		return unit{From: d.MonthStart(), To: d.MonthEnd()}
	case RhythmQuarter:
		first := dates.New(d.Year, (d.Month-1)/3*3+1, 1)
		return unit{From: first, To: first.AddMonths(2).MonthEnd()}
	case RhythmYear:
		return unit{From: dates.New(d.Year, 1, 1), To: dates.New(d.Year, 12, 31)}
	case RhythmDay, RhythmEach, RhythmWhole:
		return unit{From: d, To: d}
	default: // the day; each and whole have no calendar unit of their own
		return unit{From: d, To: d}
	}
}

// days is how long the unit is, both ends included.
func (u unit) days() int { return u.To.Sub(u.From) + 1 }

// slice is the part of one rhythm that falls in a window.
type slice struct {
	From, To dates.Date
	Weight   int64 // 1_000_000 for a whole unit with no skipped day
}

// slicesOf lays the rhythm r over from..to, oldest first. A slice weighs its
// days that are not skipped over the days of its whole unit, in millionths,
// rounded down; whole is one slice, the window. Each has no slices: it is
// counted item by item.
func slicesOf(r Rhythm, from, to dates.Date, skips []Skip) []slice {
	if to.Before(from) {
		return nil
	}
	switch r {
	case RhythmWhole:
		days := to.Sub(from) + 1
		return []slice{{From: from, To: to, Weight: weigh(days-skippedDays(from, to, skips), days)}}
	case RhythmDay, RhythmWeek, RhythmMonth, RhythmQuarter, RhythmYear:
	case RhythmEach:
		return nil
	default: // an unknown word paces nothing
		return nil
	}
	var out []slice
	for day := from; !day.After(to); {
		u := unitOf(r, day)
		end := u.To
		if end.After(to) {
			end = to
		}
		days := end.Sub(day) + 1
		out = append(out, slice{From: day, To: end, Weight: weigh(days-skippedDays(day, end, skips), u.days())})
		day = end.AddDays(1)
	}
	return out
}

// weigh is days over the days of a whole unit, in millionths, rounded down.
func weigh(days, of int) int64 { return int64(days) * wholeUnit / int64(of) }

// weightOf is the weights of a run of slices together.
func weightOf(sl []slice) int64 {
	var w int64
	for _, s := range sl {
		w += s.Weight
	}
	return w
}

// skippedDays is how many days of from..to are skipped: each day once,
// however many skips cover it.
func skippedDays(from, to dates.Date, skips []Skip) int {
	if len(skips) == 0 {
		return 0
	}
	n := 0
	for day := from; !day.After(to); day = day.AddDays(1) {
		if isSkipped(day, skips) {
			n++
		}
	}
	return n
}

// isSkipped reports whether an skip covers the day.
func isSkipped(day dates.Date, skips []Skip) bool {
	for _, x := range skips {
		if day.Between(x.From, x.To) {
			return true
		}
	}
	return false
}

// WindowOf is the window of d that holds day: what "Skip this week" covers.
// For a repeating goal it is the calendar unit of its period; for a
// week-bound list of steps, the week; for any other goal, the calendar unit
// of its rhythm. It is not clipped to the goal's life. ok is false for a goal
// with no window to skip: a date, or a rhythm of each or whole on a goal that
// does not repeat.
func WindowOf(d Definition, day dates.Date) (from, to dates.Date, ok bool) {
	var u unit
	switch {
	case d.Shape == ShapeDate:
		return from, to, false
	case d.Frame == FrameRepeating:
		u = unitOf(Rhythm(d.Period), day)
	case d.WeekBound:
		u = unitOf(RhythmWeek, day)
	case d.Rhythm == RhythmEach, d.Rhythm == RhythmWhole, !d.Rhythm.Valid():
		return from, to, false
	default:
		u = unitOf(d.Rhythm, day)
	}
	return u.From, u.To, true
}

// Away is what a run of days somebody is away means for d. Where d is paced
// or judged by the day or the week, the run is widened to the whole of every
// week it touches (Monday of the first to Sunday of the last), so a week
// somebody was partly away for is skipped whole. Where the unit is a month or
// longer, or there is none, the days themselves are returned and the kernel's
// part-window rule applies: no share is spread over them and a target to
// reach is cut down.
func Away(d Definition, from, to dates.Date) Skip {
	if !byTheWeek(d) {
		return Skip{From: from, To: to}
	}
	return Skip{From: from.Monday(), To: to.Monday().AddDays(6)}
}

// byTheWeek reports whether d is paced or judged by the day or the week: a
// period of a day or a week, a week-bound list of steps, a rhythm of a day or
// a week. A habit on fixed days repeats by the week, so it is among them.
func byTheWeek(d Definition) bool {
	return d.Period == PeriodDay || d.Period == PeriodWeek || d.WeekBound ||
		d.Rhythm == RhythmDay || d.Rhythm == RhythmWeek
}

// earlier is the earlier of two days.
func earlier(a, b dates.Date) dates.Date {
	if b.Before(a) {
		return b
	}
	return a
}

// later is the later of two days.
func later(a, b dates.Date) dates.Date {
	if b.After(a) {
		return b
	}
	return a
}
