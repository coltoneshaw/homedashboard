package score

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// addsUp is rule 1: what is done is judged against what had come due at the
// end of the last finished rhythm. What is short carries and can be made up.
//
// A repeating period cut short by the goal's start or stop is paced at the
// goal's ordinary rate: what a whole period asks for the days it has, so the
// pace, the ask and the chip are what they would be in a full period. Every
// number shown is still the goal's own target. A short period can only help:
// meeting its ordinary share is on track, only the own target is done, it is
// never behind, and it gives no push on the day the goal is made or when its
// ordinary share is less than one whole unit.
func addsUp(in inputs) Facts {
	f := judge(in)
	if !in.isPaced() || !in.isCutShort() {
		return f
	}
	if in.def.Weekdays == 0 { // a habit on fixed days counts its own items
		own := in.trk.Target
		f.Of = own
		f.PerMille, f.DuePerMille = perMille(f.Done, own), perMille(f.Due, own)
		switch {
		case f.Reason == ReasonDone && f.Done < own:
			f.Health, f.Reason = OnTrack, ReasonNone
		case f.Reason == ReasonCapPassed && f.Done <= own:
			f.Health, f.Reason = OnTrack, ReasonNone
		case f.Health == Behind:
			f.Health = Push
		}
	}
	// No nudge on the day the goal is made, nor for a short period whose
	// ordinary share is less than one whole unit.
	switch {
	case f.Health != Push:
	case in.ordinaryShare() < quantity.Scale:
		f.Health, f.Reason = OnTrack, ReasonNone
	case in.asOf == in.start && !in.hasEntry():
		f.Health, f.Reason = NoHealth, ReasonNotStarted
	case in.asOf == in.start:
		f.Health, f.Reason = OnTrack, ReasonNone
	}
	return f
}

// ordinaryShare is what the running period, cut short, asks at the goal's
// ordinary rate, rounded down to the goal's own step: for a habit on fixed
// days, its scheduled days inside the cut week that are not skipped.
func (in inputs) ordinaryShare() quantity.Quantity {
	u, from, to := in.period()
	if in.def.Weekdays == 0 {
		return atOrdinaryRate(in.trk.Target, u, from, to, in.def.Step)
	}
	var n int64
	for day := from; !day.After(to); day = day.AddDays(1) {
		if in.def.Weekdays.Has(day.Weekday()) && !isSkipped(day, in.skips) {
			n++
		}
	}
	return quantity.Whole(n)
}

// isCutShort reports whether the running period of a repeating goal is
// clipped shorter than its calendar unit by the goal's start or stop, and
// still has days.
func (in inputs) isCutShort() bool {
	u, from, to := in.period()
	days := to.Sub(from) + 1
	return days > 0 && days < u.days()
}

// judge is rule 1 as the inputs have it.
func judge(in inputs) Facts {
	f := in.facts(FamilyAddsUp)
	f.HasDue = true
	switch {
	case in.def.Shape == ShapeSteps:
		stepItems(in, &f)
	case in.def.Weekdays != 0:
		fixedDays(in, &f)
	case in.def.Rhythm == RhythmEach:
		amountItems(in, &f)
	default:
		weighted(in, &f)
	}
	return f
}

// window is the days an amount is to be covered in.
type window struct {
	from, to dates.Date
	amount   quantity.Quantity
}

// windowOf is rule 1's window as one term has it. By a date or for a year it
// runs from the stretch's first day to the end date, and the amount is the
// target, or for a level the distance. For a repeating total it is the
// running period clipped to the stretch and the goal's life, and the amount
// is what the goal's own target asks for those days at its ordinary rate:
// the share of the unit's days left, rounded down to the unit's step.
func (in inputs) windowOf(tm term) window {
	if !in.isPaced() {
		amount := tm.Trk.Target
		if in.def.Shape == ShapeLevel {
			amount = levelOn(tm.Trk, tm.Def.Aggregate, nil, in.asOf).distance
		}
		return window{from: in.start, to: tm.Def.DueOn, amount: amount}
	}
	u, from, _ := in.period()
	to := lifeEnd(tm.Def, u.To)
	return window{from: from, to: to, amount: atOrdinaryRate(tm.Trk.Target, u, from, to, tm.Def.Step)}
}

// held is what the track holds in a window on the day asked about: a total
// counts nothing dated after the window, and a level is where it stands.
func (in inputs) held(win window) quantity.Quantity {
	if in.def.Shape == ShapeLevel {
		return in.done(win.from, in.asOf)
	}
	return in.done(win.from, earlier(in.asOf, win.to))
}

// pace is rule 1's window as the segment that holds the day asked about has
// it, with what the segments before it had already brought due.
type pace struct {
	window
	rhythm  Rhythm
	first   dates.Date        // the segment's first day
	before  quantity.Quantity // what had come due when the segment began
	rest    quantity.Quantity // the amount less that: what this segment spreads
	sl      []slice           // the segment's rhythm over first..to
	w       int64             // their weights together
	wd      int64             // the weights of those that had finished before the day
	through dates.Date        // the last day anything came due on
}

// pace walks the window's segments, oldest first. Each spreads what had not
// yet come due over the rest of the window in its own rhythm, and brings due
// the slices that begin before the next segment does.
func (in inputs) pace() pace {
	var p pace
	var due quantity.Quantity
	from := in.windowOf(in.terms[len(in.terms)-1]).from
	segs := segmentsOf(in.terms, from)
	for i := range segs {
		sg := &segs[i]
		win := in.windowOf(sg.Term)
		p = pace{
			window: win, rhythm: sg.Term.Def.Rhythm, first: sg.From,
			before: due, rest: max(win.amount-due, 0),
			sl: slicesOf(sg.Term.Def.Rhythm, sg.From, win.to, in.skips),
		}
		p.w = weightOf(p.sl)
		if !sg.To.IsZero() && p.w > 0 {
			due += quantity.MulDiv(p.rest, cameDue(p.sl, sg.To), p.w)
		}
	}
	p.through = p.first.AddDays(-1)
	for _, s := range p.sl {
		if s.To.Before(in.asOf) {
			p.wd += s.Weight
			p.through = s.To
		}
	}
	return p
}

// cameDue is the weight of the slices that belong to a segment whose last
// day is to: the ones that begin on or before it. The last of them is
// clipped to end on that day and its weight scaled by its days.
func cameDue(sl []slice, to dates.Date) int64 {
	var w int64
	for _, s := range sl {
		if s.From.After(to) {
			break
		}
		if s.To.After(to) {
			s.Weight = s.Weight * int64(to.Sub(s.From)+1) / int64(s.To.Sub(s.From)+1)
		}
		w += s.Weight
	}
	return w
}

// weighted is rule 1 for a goal paced by a calendar rhythm or not paced at
// all: every slice of the window brings its weight's share due at its end.
func weighted(in inputs, f *Facts) {
	p := in.pace()
	done := in.held(p.window)
	isAfter := in.asOf.After(p.to)

	f.Done, f.Of = done, p.amount
	f.PerMille = perMille(done, p.amount)
	f.Share = shareOf(p.rhythm, p.rest, p.w)
	f.Due = p.before
	if p.w > 0 {
		f.Due += quantity.MulDiv(p.rest, p.wd, p.w)
	}
	if isAfter {
		f.Due = p.amount
	}
	f.DuePerMille = perMille(f.Due, p.amount)

	if in.def.Direction == AtMost {
		in.capHealth(f, p)
	} else {
		// Short is counted from where the segment began: what it holds
		// against what it has brought due, with no division in the tests.
		seg := done - p.before
		f.ShortPerMille = shortPerMille(seg, p)
		in.settle(f, reach{
			isMet:      done >= p.amount,
			isLate:     isAfter,
			nothingDue: p.w == 0,
			isBehind:   isShort(seg, p, 2),
			isPush:     isShort(seg, p, 1),
		})
	}
	if !isAfter || !in.isPaced() {
		in.running(f, p, done)
	}
}

// isShort reports whether what the segment holds is no more than what had
// come due n whole rhythms ago: n rhythms' worth short, or more.
func isShort(seg quantity.Quantity, p pace, n int64) bool {
	return p.wd >= n*wholeUnit &&
		quantity.CmpProducts(int64(seg), p.w, int64(p.rest), p.wd-n*wholeUnit) <= 0
}

// shortPerMille is how far short the segment is, in thousandths of one
// share, rounded down: (rest*wd - seg*w) * 1000 / (rest * 1_000_000). It is
// worked as wd less seg*w/rest rounded up, so no product leaves an int64.
func shortPerMille(seg quantity.Quantity, p pace) int {
	if p.rest <= 0 || p.w == 0 {
		return 0
	}
	covered := quantity.MulDiv(seg, p.w, int64(p.rest))
	if seg > 0 && quantity.CmpProducts(int64(covered), int64(p.rest), int64(seg), p.w) < 0 {
		covered++
	}
	return int(max((p.wd-int64(covered))/1000, 0))
}

// reach is what the health of a target to reach is read from.
type reach struct {
	isMet      bool // the whole amount is covered
	isLate     bool // the day is past the window
	nothingDue bool // every day left is skipped
	isBehind   bool // two shares short or more
	isPush     bool // one share short or more
}

// settle picks the health of a target to reach. The first row that fits
// wins: a level on the wrong side of its floor or its start, the amount
// covered, past the end date, two shares short, one share short, nothing
// logged, and otherwise on track. A goal with nothing logged reads "not
// started" until it is a whole share short. It fills Current for a level.
func (in inputs) settle(f *Facts, r reach) {
	var lv level
	isLevel := in.def.Shape == ShapeLevel
	if isLevel {
		lv = levelOn(in.trk, in.def.Aggregate, in.entries, in.asOf)
		f.Current = lv.current
	}
	switch {
	case isLevel && lv.isBelowFloor(in.trk):
		f.Health, f.Reason = Behind, ReasonBelowFloor
	case isLevel && lv.isWrongWay(in.trk):
		f.Health, f.Reason = Behind, ReasonWrongWay
	case r.isMet && in.isPaced():
		// A repeating goal never finishes by itself.
		f.Health, f.Reason = OnTrack, ReasonDone
	case r.isMet:
		f.Health, f.Reason, f.ReachedTarget = OnTrack, ReasonReached, true
	case r.isLate && !in.isPaced():
		f.Health, f.Reason = Behind, ReasonOverdue
	case r.isBehind:
		f.Health = Behind
	case r.isPush:
		f.Health = Push
	case !in.hasEntry():
		f.Health, f.Reason = NoHealth, ReasonNotStarted
	case r.nothingDue:
		f.Health = NoHealth
	default:
		f.Health = OnTrack
	}
}

// capHealth picks the health of a paced cap: over when the whole cap is
// gone, or when what was spent through the last finished slice is more than
// had come due; otherwise on track. It is never push, behind or none.
func (in inputs) capHealth(f *Facts, p pace) {
	switch {
	case f.Done > p.amount:
		f.Health, f.Reason = Over, ReasonCapPassed
	case f.Due > 0 && in.done(p.from, p.through) > f.Due:
		f.Health = Over
	default:
		f.Health = OnTrack
	}
}

// running fills the rhythm that holds the day asked about, or the window's
// last when the day is past it. A target to reach is asked for what this
// rhythm has to hold to arrive on time from here; a cap is told what this
// rhythm may still take, and has no ask.
func (in inputs) running(f *Facts, p pace, done quantity.Quantity) {
	i := sliceAt(p.sl, later(earlier(in.asOf, p.to), p.first))
	if i < 0 {
		return
	}
	r := p.sl[i]
	before := in.done(p.from, r.From.AddDays(-1))
	run := Running{From: r.From, To: r.To, Done: max(done-before, 0)}
	if in.def.Direction == AtMost {
		if p.w > 0 {
			run.Of = p.before + quantity.MulDiv(p.rest, weightOf(p.sl[:i+1]), p.w)
		}
		run.Of = max(run.Of-before, 0)
		run.Left = max(run.Of-run.Done, 0)
		f.Running = &run
		return
	}
	left := max(p.amount-before, 0)
	if rest := weightOf(p.sl[i:]); rest > 0 {
		run.Of = quantity.MulDiv(left, r.Weight, rest).CeilTo(in.def.Step)
	}
	run.Of = min(run.Of, left.CeilTo(in.def.Step))
	run.Met = run.Done >= run.Of
	f.Running = &run
	f.Ask = &Ask{Amount: max(run.Of-run.Done, 0), By: r.To}
}

// sliceAt is the index of the slice that holds the day, or -1.
func sliceAt(sl []slice, day dates.Date) int {
	for i, s := range sl {
		if day.Between(s.From, s.To) {
			return i
		}
	}
	return -1
}

// atOrdinaryRate is what a period's target asks of the days from..to at the
// goal's ordinary rate: all of it for the whole unit, otherwise the share of
// the unit's days, rounded down to the unit's step. It paces a period cut
// short; it is never a target shown.
func atOrdinaryRate(target quantity.Quantity, u unit, from, to dates.Date, step quantity.Quantity) quantity.Quantity {
	days := to.Sub(from) + 1
	switch {
	case days >= u.days():
		return target
	case days <= 0:
		return 0
	}
	return quantity.MulDiv(target, int64(days), int64(u.days())).FloorTo(step)
}
