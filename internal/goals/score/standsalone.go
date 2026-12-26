package score

import (
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// recordLength is how many marks the record holds: the newest twelve.
const recordLength = 12

// The thresholds of rule 2 when the household has set none, or set them out
// of order.
const (
	defaultPushAfter   = 2
	defaultBehindAfter = 3
)

// span is one window as the kernel judges it: a calendar unit clipped to the
// stretch and the goal's life, what it is to hold, and what it holds. A
// finished span has an outcome; the running one is met or not.
type span struct {
	From, To     dates.Date
	unit         unit              // the whole calendar unit
	target       quantity.Quantity // what it is to hold: the own target, less skipped days
	ownOf        quantity.Quantity // the own target, shown in place of a target of nothing when every day is skipped
	isAllSkipped bool
	ordinary     quantity.Quantity // what it asks at the goal's ordinary rate: the target, or a cut window's share
	done         quantity.Quantity // what it holds on the day asked about
	isCut        bool              // clipped shorter than its unit
	isRunning    bool              // it holds the day asked about
	isMet        bool              // running only: met already
	canCatchUp   bool              // its term has the switch on, on a goal catch-up applies to
	outcome      Outcome           // finished only
}

// mark is a finished span as the record has it.
func (s *span) mark() Mark { return Mark{From: s.From, To: s.To, Outcome: s.outcome} }

// settle gives a finished span its outcome: skipped when every day of it is
// skipped, left out when it was cut down or its target came to nothing, and
// otherwise hit or missed. A running span has none.
func (s *span) settle(isHit, isSkipped bool) {
	switch {
	case s.isRunning:
	case isSkipped:
		s.outcome = Skipped
	case s.isCut || s.target <= 0:
		s.outcome = LeftOut
	case isHit:
		s.outcome = Hit
	default:
		s.outcome = Missed
	}
}

// standsAlone is rule 2: each window is judged when it ends, hit or missed,
// all or nothing, and the status comes from the run of misses. The running
// window is shown and never held against anyone.
func standsAlone(in inputs) Facts {
	f := in.facts(FamilyStandsAlone)
	spans := in.ruleTwo(dates.Date{})
	f.CatchUp = catchUp(spans, in.def.Step)
	finished, run := split(spans)
	isCap := in.def.Shape == ShapeTotal && in.def.Direction == AtMost

	shown := run
	if shown == nil && len(finished) > 0 {
		shown = &finished[len(finished)-1]
	}
	if shown != nil {
		f.Done, f.Of = shown.done, shown.shownOf()
		f.PerMille = perMille(f.Done, f.Of)
	}
	if run != nil {
		f.Running = &Running{From: run.From, To: run.To, Done: run.done, Of: run.shownOf(), Met: run.isMet}
		f.Share = run.target
		switch {
		case isCap:
			f.Running.Left = max(run.target-run.done, 0)
		case in.def.Shape == ShapeSteps:
			f.Ask = in.planAsk(*run)
		default:
			// A window cut short asks at the goal's ordinary rate.
			f.Ask = &Ask{Amount: max(run.ordinary-run.done, 0), By: run.To}
		}
	}
	if in.def.Shape == ShapeSteps {
		f.ReachedTarget = stepsOf(in).reached()
	}

	push, behind := thresholds(in.def.Slide)
	misses := missesInARow(finished)
	switch {
	case isCap && run != nil && run.done > run.target:
		f.Health, f.Reason = Over, ReasonCapPassed
	case run != nil && run.isMet:
		f.Health, f.Reason = OnTrack, ReasonDone
	case misses >= behind:
		f.Health, f.Reason = Behind, ReasonMissedRun
	case misses >= push:
		f.Health, f.Reason = Push, ReasonMissedRun
	case !isCap && !in.hasEntry():
		f.Health, f.Reason = NoHealth, ReasonNotStarted
	default:
		f.Health = OnTrack
	}
	in.record(&f, finished, run, true)
	return f
}

// ruleTwo is the windows of a goal that stands alone, oldest first, each
// judged: the calendar units of its period, or for a plan bound to weeks the
// weeks that hold steps. A window is judged by the term in force on its last
// day, and the running one by the term in force on the day asked about. When
// end is set no window runs past it.
func (in inputs) ruleTwo(end dates.Date) []span {
	if in.def.Shape == ShapeSteps {
		return in.planWeeks()
	}
	isCap := in.def.Direction == AtMost
	out := in.spansOf(Rhythm(in.def.Period), end)
	for i := range out {
		s := &out[i]
		tm := in.termOn(earlier(s.To, in.asOf))
		days := s.To.Sub(s.From) + 1
		skipped := skippedDays(s.From, s.To, in.skips)
		s.target = ruleTwoTarget(tm, *s, skipped, isCap)
		if skipped == days {
			s.isAllSkipped, s.ownOf = true, tm.Trk.Target
		}
		s.ordinary = s.target
		if !isCap {
			s.ordinary = min(s.target, atOrdinaryRate(tm.Trk.Target, s.unit, s.From, s.To, tm.Def.Step))
		}
		s.done = sumIn(in.entriesIn(s.From, s.To), in.def.Counting, s.From, s.To)
		s.canCatchUp = tm.Def.CatchUp && canCatchUp(in.def)
		isHit := s.done >= s.target
		if isCap {
			isHit = s.done <= s.target
		}
		s.isMet = s.isRunning && !isCap && isHit && s.target > 0
		s.settle(isHit, skipped == days)
	}
	return out
}

// ruleTwoTarget is a window's target from its term: the goal's own target,
// in a window cut short by the goal's start or stop too, less for a target
// to reach the share of its unit that was skipped, rounded down to the
// unit's step. Skips do not change a cap.
func ruleTwoTarget(tm term, s span, skipped int, isCap bool) quantity.Quantity {
	if isCap || skipped == 0 {
		return tm.Trk.Target
	}
	days := s.unit.days() - skipped
	return quantity.MulDiv(tm.Trk.Target, int64(max(days, 0)), int64(s.unit.days())).FloorTo(tm.Def.Step)
}

// canCatchUp reports whether d is a goal catch-up can apply to at all: an
// amount to reach, counted as a sum, on no fixed days. The kernel checks it
// whatever the switch says.
func canCatchUp(d Definition) bool {
	return d.Shape == ShapeTotal && d.Direction == AtLeast && d.Counting == CountSum && d.Weekdays == 0
}

// planWeeks is the weeks of a plan bound to weeks, from the first step's
// week to the last, as far as the week that holds the day asked about. A week
// is a hit when every step of it, gates left out, has been ticked, whenever
// that was; a week with no step is left out.
func (in inputs) planWeeks() []span {
	var first, last dates.Date
	for _, st := range in.steps {
		if st.IsGate || st.WeekOf.IsZero() {
			continue
		}
		wk := st.WeekOf.Monday()
		if first.IsZero() || wk.Before(first) {
			first = wk
		}
		last = later(last, wk)
	}
	if first.IsZero() {
		return nil
	}
	ticked := stepsOf(in).ticked
	var out []span
	for wk := first; !wk.After(last) && !wk.After(in.asOf); wk = wk.AddDays(7) {
		u := unitOf(RhythmWeek, wk)
		s := span{From: u.From, To: u.To, unit: u, isRunning: !u.To.Before(in.asOf)}
		for _, st := range in.steps {
			if st.IsGate || st.WeekOf.IsZero() || st.WeekOf.Monday() != wk {
				continue
			}
			s.target += quantity.Scale
			if ticked[st.ID] {
				s.done += quantity.Scale
			}
		}
		isHit := s.done >= s.target
		s.isMet = s.isRunning && isHit && s.target > 0
		s.settle(isHit, skippedDays(u.From, u.To, in.skips) == u.days())
		out = append(out, s)
	}
	return out
}

// planAsk names the first open step of the running week by its place in the
// list, due by the week's last day. It is nil when the week has none open.
func (in inputs) planAsk(run span) *Ask {
	ticked := stepsOf(in).ticked
	for _, st := range in.steps {
		if st.IsGate || st.WeekOf.IsZero() || st.WeekOf.Monday() != run.From || ticked[st.ID] {
			continue
		}
		return &Ask{Amount: ticks(1), By: run.To, StepID: st.ID}
	}
	return nil
}

// periodMarks fills Record, Streak and MissedLast from the finished periods
// of a paced repeating goal or a habit on fixed days. Each period is a window
// for the record and the streak only, hit or missed as a whole against its
// own target. It never sets Health: rule 1 has already said it.
func periodMarks(in inputs, f *Facts) {
	finished, run := split(in.periods(dates.Date{}))
	in.record(f, finished, run, true)
}

// periods is the periods of a paced repeating goal, oldest first, each
// judged. A period cut down by the goal's start, its end or a change is left
// out. When end is set no period runs past it.
func (in inputs) periods(end dates.Date) []span {
	isCap := in.def.Direction == AtMost
	out := in.spansOf(Rhythm(in.def.Period), end)
	for i := range out {
		s := &out[i]
		if in.def.Weekdays != 0 {
			in.fixedWeek(s)
			continue
		}
		tm := in.termOn(earlier(s.To, in.asOf))
		s.target = tm.Trk.Target
		s.done = sumIn(in.entriesIn(s.From, s.To), in.def.Counting, s.From, s.To)
		isHit := s.done >= s.target
		if isCap {
			isHit = s.done <= s.target
		}
		s.isMet = s.isRunning && !isCap && isHit && s.target > 0
		s.settle(isHit, skippedDays(s.From, s.To, in.skips) == s.To.Sub(s.From)+1)
	}
	return out
}

// fixedWeek judges one week of a habit on fixed days: a hit when every
// scheduled day of the whole week that is not skipped was ticked on that
// day, so a week cut short is never a hit. A week whose
// scheduled days were all taken by skips is skipped.
func (in inputs) fixedWeek(s *span) {
	ticked := map[dates.Date]bool{}
	for _, e := range in.entriesIn(s.From, s.To) {
		ticked[e.On] = true
	}
	var scheduled, items, done int
	for day := s.From; !day.After(s.To); day = day.AddDays(1) {
		if !in.def.Weekdays.Has(day.Weekday()) {
			continue
		}
		scheduled++
		if isSkipped(day, in.skips) {
			continue
		}
		items++
		if ticked[day] {
			done++
		}
	}
	whole := in.fixedItems(s.unit)
	s.target, s.done = ticks(whole), ticks(done)
	isHit := whole > 0 && done == whole
	s.isMet = s.isRunning && isHit
	isSkippedWhole := skippedDays(s.From, s.To, in.skips) == s.To.Sub(s.From)+1
	s.settle(isHit, isSkippedWhole || (scheduled > 0 && items == 0))
}

// fixedItems is how many scheduled days of a whole week are not skipped:
// a habit on fixed days's own target for that week.
func (in inputs) fixedItems(u unit) int {
	n := 0
	for day := u.From; !day.After(u.To); day = day.AddDays(1) {
		if in.def.Weekdays.Has(day.Weekday()) && !isSkipped(day, in.skips) {
			n++
		}
	}
	return n
}

// spansOf lays the calendar units of r over the stretch, oldest first, from
// its first day to the unit that holds the day asked about. Each is clipped
// to the stretch and the goal's life, and to end when end is set. Past the
// goal's end there is no running span; before its start the first is the
// running one.
func (in inputs) spansOf(r Rhythm, end dates.Date) []span {
	var out []span
	for day := in.start; len(out) == 0 || !day.After(in.asOf); {
		u := unitOf(r, day)
		to := lifeEnd(in.def, u.To)
		if !end.IsZero() {
			to = earlier(to, end)
		}
		if to.Before(day) {
			break
		}
		out = append(out, span{
			From: day, To: to, unit: u,
			isCut:     to.Sub(day)+1 < u.days(),
			isRunning: !to.Before(in.asOf),
		})
		if to != u.To {
			break
		}
		day = to.AddDays(1)
	}
	return out
}

// split is the finished spans and the running one, nil when none runs.
func split(spans []span) (finished []span, run *span) {
	n := len(spans)
	if n > 0 && spans[n-1].isRunning {
		return spans[:n-1], &spans[n-1]
	}
	return spans, nil
}

// termOn is the term in force on a day: the newest that began on or before
// it, or the stretch's first.
func (in inputs) termOn(day dates.Date) term {
	n := 0
	for n+1 < len(in.terms) && !in.terms[n+1].From.After(day) {
		n++
	}
	return in.terms[n]
}

// entriesIn is the entries dated from..to, both ends included. The entries
// are in date order, so the run is found by halving rather than read whole.
func (in inputs) entriesIn(from, to dates.Date) []Entry {
	byDay := func(e Entry, d dates.Date) int { return e.On.Compare(d) }
	lo, _ := slices.BinarySearchFunc(in.entries, from, byDay)
	hi, _ := slices.BinarySearchFunc(in.entries, to.AddDays(1), byDay)
	return in.entries[lo:max(lo, hi)]
}

// thresholds is rule 2's two thresholds: the household's, or 2 and 3 when it
// set none or set them out of order.
func thresholds(s Slide) (push, behind int) {
	if !s.valid() {
		return defaultPushAfter, defaultBehindAfter
	}
	return s.PushAfter, s.BehindAfter
}

// missesInARow is M: the finished windows missed in a row, newest back,
// stepping over the ones left out or skipped, as far as the first one hit or
// caught up.
func missesInARow(finished []span) int {
	m := 0
	for i := len(finished) - 1; i >= 0; i-- {
		switch finished[i].outcome {
		case Missed:
			m++
		case Hit, CaughtUp:
			return m
		case LeftOut, Skipped:
		}
	}
	return m
}

// record fills the record, the streak and, when asked, MissedLast from the
// finished windows and the running one.
func (in inputs) record(f *Facts, finished []span, run *span, withMissedLast bool) {
	marks := marksOf(finished)
	if n := len(marks); n > recordLength {
		f.Record = marks[n-recordLength:]
	} else if n > 0 {
		f.Record = marks
	}
	f.Streak = in.streak(marks, run != nil && run.isMet)
	if withMissedLast {
		f.MissedLast = in.missedLast(finished, run)
	}
}

// marksOf is the finished spans as the record has them.
func marksOf(finished []span) []Mark {
	out := make([]Mark, 0, len(finished))
	for i := range finished {
		out = append(out, finished[i].mark())
	}
	return out
}

// streak is windows hit in a row, newest back: hit and caught up count, left
// out and skipped are stepped over, and a miss ends it, as does a window that
// ended before the day the streak was started again. On the goal's own first
// stretch, with the streak never started again, it carries on into the marks
// of the goal it repeats. The running window adds one once it is met. Best is
// the longest such run.
func (in inputs) streak(marks []Mark, isMet bool) Streak {
	from := in.def.StreakFrom
	var seq []Mark
	if from.IsZero() && !in.start.After(in.def.StartOn) {
		seq = append(seq, in.trk.Before...)
	}
	for _, m := range marks {
		if from.IsZero() || !m.To.Before(from) {
			seq = append(seq, m)
		}
	}
	var st Streak
	for _, m := range seq {
		switch m.Outcome {
		case Hit, CaughtUp:
			st.Count++
			st.Best = max(st.Best, st.Count)
		case Missed:
			st.Count = 0
		case LeftOut, Skipped:
		}
	}
	if isMet {
		st.Count++
	}
	st.Best = max(st.Best, st.Count)
	return st
}

// missedLast reports whether the tile may say the last window was missed:
// the newest finished window is missed, the running one is not met, and the
// day asked about is early in it (the day itself for a daily goal, Monday to
// Thursday for a week, the first seven days of a month or a year).
func (in inputs) missedLast(finished []span, run *span) bool {
	n := len(finished)
	if n == 0 || run == nil || finished[n-1].outcome != Missed || run.isMet {
		return false
	}
	nth := in.asOf.Sub(run.unit.From) + 1
	return nth <= min(7, (run.unit.days()+1)/2)
}

// shownOf is what a reader is shown the span is to hold: its target, or the
// own target when every day of it is skipped, so a skipped week never reads
// "5 of 0".
func (s span) shownOf() quantity.Quantity {
	if s.isAllSkipped {
		return s.ownOf
	}
	return s.target
}
