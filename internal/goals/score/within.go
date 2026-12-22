package score

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// Overlap is the part of a goal's life that falls inside a range. end is zero
// for a goal still running. ok is false when the two do not meet.
func Overlap(start, end, from, to dates.Date) (first, last dates.Date, ok bool) {
	first, last = later(start, from), to
	if !end.IsZero() {
		last = earlier(end, to)
	}
	if last.Before(first) {
		return dates.Date{}, dates.Date{}, false
	}
	return first, last, true
}

// Stretch is what happened to one track in one stretch of its life (one
// frame and one period) between two days. It is what looking back reads.
type Stretch struct {
	From, To     dates.Date        // the stretch clipped to the range and the goal's life
	Family       Family            // the rule the stretch follows
	Added        quantity.Quantity // total: the sum inside; level: distance covered inside; steps: done inside
	Marks        []Mark            // every window that ended inside From..To, oldest first
	Hits, Misses int               // CaughtUp counts as a hit
	StartsBefore bool              // the stretch began before the range
	RunsOn       bool              // the stretch goes on after the range
}

// Within says what happened to one track between from and to, both included,
// once for each stretch of its life that touches them, oldest first. A
// window belongs to the range its last day falls in, so a week that
// straddles two years is told once. The marks are the ones Score's record
// holds: the past looks the same everywhere.
func Within(d Definition, t Track, steps []Step, entries []Entry,
	revisions []Revision, skips []Skip, from, to dates.Date,
) []Stretch {
	if to.Before(from) || Validate(d, t) != nil {
		return nil
	}
	ordered := byOrder(steps)
	groups := stretchesOf(unwind(d, t, revisions))
	var out []Stretch
	for i, group := range groups {
		known := termsUpTo(group, to)
		start := group[0].From
		if i == 0 {
			start = known[len(known)-1].Def.StartOn
		}
		life := lifeOf(known[len(known)-1].Def)
		end := life
		if i+1 < len(groups) {
			end = groups[i+1][0].From.AddDays(-1)
			if !life.IsZero() {
				end = earlier(life, end)
			}
		}
		first, last, ok := Overlap(start, end, from, to)
		if !ok {
			continue
		}
		out = append(out, lookBack(group, start, end, first, last, ordered, entries, skips, from, to))
	}
	return out
}

// lookBack is one stretch, read as it stood the day after the last day asked
// about, so every window that ended inside the range is finished.
func lookBack(group []term, start, end, first, last dates.Date,
	steps []Step, entries []Entry, skips []Skip, from, to dates.Date,
) Stretch {
	asOf := last.AddDays(1)
	if until := group[0].Def.ScoreUntil; !until.IsZero() && until.Before(asOf) {
		asOf = until
	}
	terms := termsUpTo(group, asOf)
	now := terms[len(terms)-1]
	in := inputs{
		def: now.Def, trk: now.Trk, steps: steps, entries: upTo(entries, asOf),
		terms: terms, skips: skips, asOf: asOf, start: start,
	}
	st := Stretch{
		From: first, To: last, Family: FamilyNone,
		StartsBefore: start.Before(from),
		RunsOn:       end.IsZero() || end.After(to),
		Added:        in.added(first, last),
	}
	if Validate(in.def, in.trk) != nil {
		return st
	}
	st.Family = FamilyOf(in.def, in.trk, in.steps)
	finished, _ := split(in.spansFor(st.Family, end))
	for i := range finished {
		s := &finished[i]
		if !s.To.Between(first, last) {
			continue
		}
		st.Marks = append(st.Marks, s.mark())
		switch s.outcome {
		case Hit, CaughtUp:
			st.Hits++
		case Missed:
			st.Misses++
		case LeftOut, Skipped:
		}
	}
	return st
}

// spansFor is the windows a family judges, the way Score judges them: rule
// 2's windows with catch-up applied, a paced goal's periods, or the activity
// of a goal with no status. A goal that adds up over one window has none.
func (in inputs) spansFor(family Family, end dates.Date) []span {
	switch family {
	case FamilyStandsAlone:
		spans := in.ruleTwo(end)
		catchUp(spans, in.def.Step)
		return spans
	case FamilyAddsUp:
		if in.isPaced() {
			return in.periods(end)
		}
		return nil
	case FamilyNone:
		return in.activitySpans(end)
	default: // FamilyOf answers one of the three
		return nil
	}
}

// added is what the track gained from..to: the sum or the days counted for a
// total, the distance a level moved toward its target (less than nothing
// when it moved away), and the steps first ticked inside for a list.
func (in inputs) added(from, to dates.Date) quantity.Quantity {
	switch in.def.Shape {
	case ShapeTotal:
		return sumIn(in.entries, in.def.Counting, from, to)
	case ShapeLevel:
		return levelOn(in.trk, in.def.Aggregate, in.entries, to).done -
			levelOn(in.trk, in.def.Aggregate, in.entries, from.AddDays(-1)).done
	case ShapeSteps:
		firstTick := map[int64]dates.Date{}
		for _, e := range in.entries {
			if _, seen := firstTick[e.StepID]; e.StepID != 0 && !seen {
				firstTick[e.StepID] = e.On
			}
		}
		var n int
		for _, s := range in.steps {
			if on, ok := firstTick[s.ID]; ok && !s.IsGate && on.Between(from, to) {
				n++
			}
		}
		return ticks(n)
	case ShapeDate:
		return 0
	default: // an unknown shape adds nothing
		return 0
	}
}

// stretchesOf cuts a goal's terms into its stretches, oldest first: maximal
// runs with one frame and one period.
func stretchesOf(terms []term) [][]term {
	var out [][]term
	for i := range terms {
		if i > 0 && sameStretch(terms[i-1], terms[i]) {
			out[len(out)-1] = append(out[len(out)-1], terms[i])
			continue
		}
		out = append(out, []term{terms[i]})
	}
	return out
}

// termsUpTo is the terms that began on or before the day, and at least the
// first.
func termsUpTo(terms []term, day dates.Date) []term {
	n := 1
	for n < len(terms) && !terms[n].From.After(day) {
		n++
	}
	return terms[:n]
}

// lifeOf is the last day of a goal's life: its end date or the day it
// stopped being scored, whichever is earlier, and zero while it runs on.
func lifeOf(d Definition) dates.Date {
	switch {
	case d.DueOn.IsZero():
		return d.ScoreUntil
	case d.ScoreUntil.IsZero():
		return d.DueOn
	default:
		return earlier(d.DueOn, d.ScoreUntil)
	}
}
