package score

import (
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// inputs is what every rule is handed: one track on one day, with the
// revisions already unwound and the stretch already found.
type inputs struct {
	def     Definition // the definition in force on asOf
	trk     Track      // the track's numbers in force on asOf
	steps   []Step     // by Order
	entries []Entry    // by On, none after asOf; a level reads the ones before start too
	terms   []term     // the stretch's terms, oldest first; the last is the one in force
	skips   []Skip
	asOf    dates.Date // the day asked about, or the day the goal stopped being scored
	start   dates.Date // the stretch's first day
	// soft is that a repeating period cut short is judged by the share of
	// its days left, to soften the chip; never for a number shown.
	soft bool
}

// Score scores one track as it stood on asOf. It never fails: a definition
// Validate would refuse scores as FamilyNone. It changes none of its
// arguments, and the order entries are handed in never matters.
func Score(d Definition, t Track, steps []Step, entries []Entry,
	revisions []Revision, skips []Skip, asOf dates.Date,
) Facts {
	refused := Facts{Family: FamilyNone, Health: NoHealth}
	if Validate(d, t) != nil {
		return refused
	}
	day := asOf
	if !d.ScoreUntil.IsZero() && d.ScoreUntil.Before(asOf) {
		day = d.ScoreUntil
	}
	st := stretchAt(unwind(d, t, revisions), day)
	now := st.Terms[len(st.Terms)-1]
	if Validate(now.Def, now.Trk) != nil {
		return refused
	}
	in := inputs{
		def: now.Def, trk: now.Trk,
		steps: byOrder(steps), entries: upTo(entries, day),
		terms: st.Terms, skips: skips,
		asOf: day, start: st.Start,
	}
	switch FamilyOf(in.def, in.trk, in.steps) {
	case FamilyAddsUp:
		f := addsUp(in)
		if in.isPaced() {
			periodMarks(in, &f)
		}
		return f
	case FamilyStandsAlone:
		return standsAlone(in)
	case FamilyNone:
		return noStatus(in)
	default: // FamilyOf answers one of the three
		return refused
	}
}

// ShareOf is one whole rhythm's worth of target spread over from..to in r:
// the Share Score would report on the window's first day with no skips.
// Whole is the target itself. Each has no share of its own to give: its
// share is one item, the unit's step, which is not handed in here.
func ShareOf(r Rhythm, from, to dates.Date, target quantity.Quantity) quantity.Quantity {
	return shareOf(r, target, weightOf(slicesOf(r, from, to, nil)))
}

// shareOf is one whole rhythm's worth of an amount spread over slices that
// weigh w together.
func shareOf(r Rhythm, amount quantity.Quantity, w int64) quantity.Quantity {
	switch {
	case w == 0:
		return 0
	case r == RhythmWhole:
		return amount
	}
	return quantity.MulDiv(amount, wholeUnit, w)
}

// upTo is a copy of the entries dated on or before the day, oldest first. Of
// two on one day the one handed in last stays last.
func upTo(entries []Entry, day dates.Date) []Entry {
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if !e.On.After(day) {
			out = append(out, e)
		}
	}
	slices.SortStableFunc(out, func(a, b Entry) int { return a.On.Compare(b.On) })
	return out
}

// byOrder is a copy of the steps in the order the list shows them.
func byOrder(steps []Step) []Step {
	out := slices.Clone(steps)
	slices.SortStableFunc(out, func(a, b Step) int {
		if a.Order != b.Order {
			return a.Order - b.Order
		}
		return int(a.ID - b.ID)
	})
	return out
}

// facts is what every family says alike: the family, no status yet, the
// last entry and the end date.
func (in inputs) facts(family Family) Facts {
	f := Facts{
		Family:    family,
		Health:    NoHealth,
		HasTarget: in.trk.HasTarget,
		LastOn:    in.trk.BeforeLastOn,
	}
	if n := len(in.entries); n > 0 {
		f.LastOn = in.entries[n-1].On
	}
	if !in.def.DueOn.IsZero() {
		f.HasEnd = true
		f.DaysLeft = DaysLeft(in.def.DueOn, in.asOf)
	}
	return f
}

// isPaced reports whether the goal is a repeating total: under rule 1 that
// is a period paced by a smaller rhythm, a habit on fixed days among them.
func (in inputs) isPaced() bool {
	return in.def.Shape == ShapeTotal && in.def.Frame == FrameRepeating
}

// hasEntry reports whether anything at all is logged in the stretch.
func (in inputs) hasEntry() bool {
	n := len(in.entries)
	return n > 0 && !in.entries[n-1].On.Before(in.start)
}

// done is what the track holds from..to: the sum or the days counted for a
// total, and for a level the distance covered as it stood on to.
func (in inputs) done(from, to dates.Date) quantity.Quantity {
	if in.def.Shape == ShapeLevel {
		return levelOn(in.trk, in.def.Aggregate, in.entries, to).done
	}
	return sumIn(in.entries, in.def.Counting, from, to)
}

// noStatus is a goal that follows neither rule: its figures, no status and
// no reason. An open-ended goal shows its streak instead.
func noStatus(in inputs) Facts {
	f := in.facts(FamilyNone)
	switch in.def.Shape {
	case ShapeTotal:
		totalFigures(in, &f)
	case ShapeLevel:
		lv := levelOn(in.trk, in.def.Aggregate, in.entries, in.asOf)
		f.Current, f.Done, f.Of = lv.current, lv.done, lv.distance
		f.ReachedTarget = in.trk.HasTarget && lv.done >= lv.distance
	case ShapeSteps:
		list := stepsOf(in)
		f.Done, f.Of = ticks(list.done), ticks(len(list.items))
		f.ReachedTarget = list.reached()
		f.Ask = list.ask(in.asOf)
	case ShapeDate:
		// A date goal is its days left and nothing else.
	}
	f.PerMille = perMille(f.Done, f.Of)
	activity(in, &f)
	return f
}

// perMille is done over of in whole parts per thousand, from 0 to 1000.
func perMille(done, of quantity.Quantity) int {
	if of <= 0 || done <= 0 {
		return 0
	}
	return int(min(quantity.MulDiv(done, 1000, int64(of)), 1000))
}

// ticks is n ticks as a quantity: one tick is 1000.
func ticks(n int) quantity.Quantity { return quantity.Whole(int64(n)) }
