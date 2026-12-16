package score

// The three hooks the second kernel step fills. That step deletes this file
// and defines them in its own: rule 2, the record of finished periods, and
// the streak of a goal with no status.

// standsAlone is rule 2. Until it is written a goal that stands alone has no
// status: only what its running window holds and its last entry.
func standsAlone(in inputs) Facts {
	f := in.facts(FamilyStandsAlone)
	if in.def.Shape == ShapeSteps {
		f.Done = ticks(stepsOf(in).done)
		return f
	}
	_, from, to := in.period()
	f.Done = in.done(from, to)
	return f
}

// periodMarks fills Record, Streak and MissedLast from the finished periods
// of a paced repeating goal or a habit on fixed days. It never sets Health.
func periodMarks(inputs, *Facts) {}

// activity fills the streak a goal with no status shows in place of one.
func activity(inputs, *Facts) {}
