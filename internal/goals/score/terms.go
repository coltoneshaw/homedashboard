package score

import (
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// term is the definition and the track's numbers in force from one revision's
// day until the next.
type term struct {
	From dates.Date
	Def  Definition
	Trk  Track
}

// unwind returns the terms of a goal's life, oldest first. It starts from
// today's values and undoes each revision, newest first. Revisions that take
// effect on the same day make one term. The oldest term is from the start
// day the goal had then.
func unwind(d Definition, t Track, revisions []Revision) []term {
	// Newest first, and of two on one day the one handed in last first.
	revs := slices.Clone(revisions)
	slices.Reverse(revs)
	slices.SortStableFunc(revs, func(a, b Revision) int { return b.EffectiveOn.Compare(a.EffectiveOn) })

	var terms []term
	for i := 0; i < len(revs); {
		on := revs[i].EffectiveOn
		terms = append(terms, term{From: on, Def: d, Trk: t})
		for ; i < len(revs) && revs[i].EffectiveOn == on; i++ {
			d, t = undo(d, t, revs[i])
		}
	}
	terms = append(terms, term{From: d.StartOn, Def: d, Trk: t})
	slices.Reverse(terms)
	return terms
}

// undo is the definition and the track as they were before one revision.
func undo(d Definition, t Track, r Revision) (Definition, Track) {
	switch r.Field {
	case FieldTarget:
		t.Target, t.HasTarget = r.OldMilli, !r.OldIsEmpty
	case FieldStart:
		t.Start = r.OldMilli
	case FieldFloor:
		t.Floor, t.HasFloor = r.OldMilli, !r.OldIsEmpty
	case FieldDueOn:
		d.DueOn = r.OldDate
	case FieldStartOn:
		d.StartOn = r.OldDate
	case FieldFrame:
		d.Frame = Frame(r.OldText)
	case FieldPeriod:
		d.Period = Period(r.OldText)
	case FieldWeekdays:
		d.Weekdays = r.OldWeekdays
	case FieldRhythm:
		d.Rhythm = Rhythm(r.OldText)
	case FieldCatchUp:
		d.CatchUp = r.OldBool
	default: // a field scoring does not read changes nothing here
	}
	return d, t
}

// stretch is a run of a goal's life with one frame and one period, as far as
// the day asked about. The goal is scored as if it had started on Start.
// Record, run of misses and streak never read across it.
type stretch struct {
	Start dates.Date
	Terms []term // oldest first; the last is the term in force on the day
}

// stretchAt is the stretch that holds the day. A term that begins after the
// day is a later term and is never looked at.
func stretchAt(terms []term, day dates.Date) stretch {
	last := 0
	for i := 1; i < len(terms) && !terms[i].From.After(day); i++ {
		last = i
	}
	first := last
	for first > 0 && sameStretch(terms[first-1], terms[last]) {
		first--
	}
	// The first stretch begins on the goal's start day as the day asked
	// about knows it; a later one on the day its frame or period changed.
	start := terms[last].Def.StartOn
	if first > 0 {
		start = terms[first].From
	}
	return stretch{Start: start, Terms: terms[first : last+1]}
}

// sameStretch reports whether two terms have one frame and one period.
func sameStretch(a, b term) bool {
	return a.Def.Frame == b.Def.Frame && a.Def.Period == b.Def.Period
}

// segment is a run of terms inside one rule 1 window with the same target,
// start value, rhythm and end date. What has not yet come due is spread again
// from a segment's first day.
type segment struct {
	From dates.Date
	To   dates.Date // the day before the next segment; zero for the last
	Term term       // the newest term of the run
}

// segmentsOf cuts the terms of a stretch into the segments of a window that
// begins on from, oldest first. A term that ended before the window is no
// part of it.
func segmentsOf(terms []term, from dates.Date) []segment {
	var out []segment
	for i := range terms {
		tm := &terms[i]
		if i+1 < len(terms) && !terms[i+1].From.After(from) {
			continue
		}
		if n := len(out); n > 0 && samePace(out[n-1].Term, *tm) {
			out[n-1].Term = *tm
			continue
		}
		start := from
		if len(out) > 0 {
			start = tm.From
		}
		out = append(out, segment{From: start, Term: *tm})
	}
	for i := range len(out) - 1 {
		out[i].To = out[i+1].From.AddDays(-1)
	}
	return out
}

// samePace reports whether two terms spread the same amount the same way.
func samePace(a, b term) bool {
	return a.Trk.Target == b.Trk.Target && a.Trk.HasTarget == b.Trk.HasTarget &&
		a.Trk.Start == b.Trk.Start && a.Def.Rhythm == b.Def.Rhythm && a.Def.DueOn == b.Def.DueOn
}
