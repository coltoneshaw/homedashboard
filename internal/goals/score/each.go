package score

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// Rhythm each is rule 1 with items in place of weighted slices. One item is
// the share: one item short reads push, and two or more read behind.

// spread is n items spread evenly over the days of a window that are not
// skipped. Item k is due at the end of the k*open/n-th such day, rounded
// down, and the last on the window's last day.
type spread struct {
	from, to dates.Date
	n        int64
	open     int64 // the days of the window that are not skipped
	skips    []Skip
}

// spreadOver spreads n items over a window.
func (in inputs) spreadOver(win window, n int64) spread {
	days := int64(win.to.Sub(win.from) + 1 - skippedDays(win.from, win.to, in.skips))
	return spread{from: win.from, to: win.to, n: n, open: max(days, 0), skips: in.skips}
}

// due is how many items had come due before the day.
func (s spread) due(asOf dates.Date) int64 {
	if asOf.After(s.to) {
		return s.n
	}
	last := asOf.AddDays(-1)
	finished := int64(last.Sub(s.from) + 1 - skippedDays(s.from, last, s.skips))
	if finished <= 0 || s.n == 0 {
		return 0
	}
	// Item k has come due when k*open/n, rounded down, is one of the
	// finished days: when k is under (finished+1)*n/open. The last item
	// waits for the window's last day whatever is skipped.
	return min(((finished+1)*s.n+s.open-1)/s.open-1, s.n-1)
}

// day is the day item k (from 1) is due on.
func (s spread) day(k int64) dates.Date {
	nth := max(k*s.open/s.n, 1)
	if k >= s.n {
		return s.to
	}
	for day := s.from; day.Before(s.to); day = day.AddDays(1) {
		if isSkipped(day, s.skips) {
			continue
		}
		nth--
		if nth == 0 {
			return day
		}
	}
	return s.to
}

// notBeforeToday is day, or the day asked about when day is already past: an
// item that is late is asked for now, never "by" a day gone.
func (in inputs) notBeforeToday(day dates.Date) dates.Date {
	if day.Before(in.asOf) {
		return in.asOf
	}
	return day
}

// amountItems is a total or a level paced by each one: the amount is so many
// steps of the unit, spread evenly over the window.
func amountItems(in inputs, f *Facts) {
	win := in.windowOf(in.terms[len(in.terms)-1])
	step := max(in.def.Step, 1)
	sp := in.spreadOver(win, int64(win.amount.CeilTo(step)/step))
	done := in.held(win)
	doneItems := int64(done / step)
	due := sp.due(in.asOf)

	f.Done, f.Of = done, win.amount
	f.Due = min(step*quantity.Quantity(due), win.amount)
	f.Share = step
	itemFacts(f, due-doneItems)
	in.settle(f, reach{
		isMet:      done >= win.amount,
		isLate:     in.asOf.After(win.to),
		nothingDue: sp.open == 0,
		isBehind:   due-doneItems >= 2,
		isPush:     due-doneItems >= 1,
	})
	if doneItems < sp.n {
		f.Ask = &Ask{Amount: step, By: in.notBeforeToday(sp.day(doneItems + 1))}
	}
}

// stepItems is a list of steps: each step that is not a gate is an item. In
// a list that has due days a step is due at the end of its own day and a
// step with no day never comes due; a list with no days is spread evenly up
// to the goal's end date. A ticked step counts as done either way.
func stepItems(in inputs, f *Facts) {
	list := stepsOf(in)
	n := int64(len(list.items))
	f.Ask = list.ask(in.asOf)
	var due int64
	if list.hasDays() {
		for _, s := range list.items {
			if !s.DueOn.IsZero() && s.DueOn.Before(in.asOf) {
				due++
			}
		}
	} else {
		sp := in.spreadOver(window{from: in.start, to: in.def.DueOn}, n)
		due = sp.due(in.asOf)
		if f.Ask != nil {
			f.Ask.By = in.notBeforeToday(sp.day(int64(list.done) + 1))
		}
	}
	short := due - int64(list.done)

	f.Done, f.Of = ticks(list.done), ticks(len(list.items))
	f.Due = quantity.Whole(due)
	f.Share = ticks(1)
	itemFacts(f, short)
	in.settle(f, reach{
		isMet:    list.reached(),
		isLate:   f.HasEnd && in.asOf.After(in.def.DueOn),
		isBehind: short >= 2,
		isPush:   short >= 1,
	})
}

// itemFacts fills the fractions of a goal counted by items, once Done, Of
// and Due are set. Short is in thousandths of one item.
func itemFacts(f *Facts, short int64) {
	f.PerMille = perMille(f.Done, f.Of)
	f.DuePerMille = perMille(f.Due, f.Of)
	f.ShortPerMille = int(max(short, 0)) * 1000
}

// fixedDays is a habit on fixed weekdays inside its week. The items are the
// scheduled days of the whole week that are not skipped, in a week cut short
// by the goal's start or stop too; only the days of the clipped week can come
// due or be done. An item is
// done only by a tick dated on its own day: there is no make-up day. A tick
// on a day that is not scheduled is in no fact. The target is the number of
// items, whatever the track holds.
func fixedDays(in inputs, f *Facts) {
	u, from, to := in.period()
	ticked := map[dates.Date]bool{}
	isStarted := false
	f.LastOn = in.trk.BeforeLastOn
	for _, e := range in.entries {
		if in.def.Weekdays.Has(e.On.Weekday()) {
			ticked[e.On] = true
			f.LastOn = e.On
			isStarted = isStarted || !e.On.Before(in.start)
		}
	}

	var items, done, due, short int
	var next dates.Date
	for day := u.From; !day.After(u.To); day = day.AddDays(1) {
		if !in.def.Weekdays.Has(day.Weekday()) || isSkipped(day, in.skips) {
			continue
		}
		if to.Before(from) { // stopped before it began: no items at all
			break
		}
		items++
		if !day.Between(from, to) {
			continue
		}
		isDue := day.Before(in.asOf)
		if isDue {
			due++
		}
		switch {
		case ticked[day]:
			done++
		case isDue:
			// A later tick does not offset this: the day is missed for good.
			short++
		case next.IsZero():
			next = day
		}
	}

	f.HasTarget = true
	f.Done, f.Of = ticks(done), ticks(items)
	f.Due = ticks(due)
	f.Share = ticks(1)
	itemFacts(f, int64(short))
	isCut := from != u.From || to != u.To
	switch {
	case short >= 2 && !isCut:
		f.Health = Behind
	case short >= 1:
		// A week cut short by the start or a stop is never behind.
		f.Health = Push
	case items > 0 && done == items:
		f.Health, f.Reason = OnTrack, ReasonDone
	case !isStarted:
		f.Health, f.Reason = NoHealth, ReasonNotStarted
	default:
		f.Health = OnTrack
	}
	if in.asOf.After(to) {
		return
	}
	f.Running = &Running{From: from, To: to, Done: f.Done, Of: f.Of, Met: f.Done >= f.Of}
	if !next.IsZero() {
		f.Ask = &Ask{Amount: ticks(1), By: next}
	}
}
