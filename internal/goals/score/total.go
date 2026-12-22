package score

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// sumIn is what a total holds from..to, both ends included: the entries'
// values added up, or 1000 for each distinct day that has an entry. The
// entries are in date order.
func sumIn(entries []Entry, counting Counting, from, to dates.Date) quantity.Quantity {
	var sum quantity.Quantity
	var last dates.Date
	for _, e := range entries {
		if !e.On.Between(from, to) {
			continue
		}
		if counting == CountDays {
			if e.On != last {
				sum += quantity.Scale
			}
			last = e.On
			continue
		}
		sum += e.Value
	}
	return sum
}

// period is the running period of a repeating goal: the calendar unit that
// holds the day asked about, and that unit clipped to the stretch and the
// goal's life. A day past the goal's end date reads its last period.
func (in inputs) period() (u unit, from, to dates.Date) {
	day := in.asOf
	if !in.def.DueOn.IsZero() {
		day = earlier(day, in.def.DueOn)
	}
	day = later(day, in.start)
	u = unitOf(Rhythm(in.def.Period), day)
	return u, later(u.From, in.start), lifeEnd(in.def, u.To)
}

// lifeEnd is the day clipped to the goal's life: a window never runs past
// the end date or the day the goal stopped being scored.
func lifeEnd(d Definition, day dates.Date) dates.Date {
	if !d.DueOn.IsZero() {
		day = earlier(day, d.DueOn)
	}
	if !d.ScoreUntil.IsZero() {
		day = earlier(day, d.ScoreUntil)
	}
	return day
}

// cutDown is a period's target when the period is clipped to from..to: the
// share of its days that are left, rounded down to the unit's step.
func cutDown(target quantity.Quantity, u unit, from, to dates.Date, step quantity.Quantity) quantity.Quantity {
	days := to.Sub(from) + 1
	switch {
	case days >= u.days():
		return target
	case days <= 0:
		return 0
	}
	return quantity.MulDiv(target, int64(days), int64(u.days())).FloorTo(step)
}

// totalFigures fills what a total with no status still shows: the sum since
// its start against its target when it has one, or for a repeating total
// with no target this period's count.
func totalFigures(in inputs, f *Facts) {
	if in.def.Frame != FrameRepeating {
		f.Done = in.done(in.start, in.asOf)
		if in.trk.HasTarget {
			f.Of = in.trk.Target
			f.ReachedTarget = in.def.Direction == AtLeast && f.Done >= f.Of
		}
		return
	}
	_, from, to := in.period()
	f.Done = in.done(from, to)
	if !in.asOf.After(to) {
		f.Running = &Running{From: from, To: to, Done: f.Done}
	}
}
