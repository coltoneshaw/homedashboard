package score

// Family is which rule a track follows.
type Family string

// The families.
const (
	FamilyNone        Family = "none"         // no status
	FamilyAddsUp      Family = "adds_up"      // rule 1
	FamilyStandsAlone Family = "stands_alone" // rule 2
)

// FamilyOf says which rule a goal follows. It reads the shape, the frame, the
// period and the rhythm, and the first row that fits wins.
func FamilyOf(d Definition, t Track, steps []Step) Family {
	switch d.Shape {
	case ShapeDate:
		return FamilyNone
	case ShapeSteps:
		return stepsFamily(d, steps)
	case ShapeLevel:
		if !d.DueOn.IsZero() && t.HasTarget {
			return FamilyAddsUp
		}
		return FamilyNone
	case ShapeTotal:
		return totalFamily(d, t)
	default: // an unknown shape has no rule
		return FamilyNone
	}
}

// stepsFamily is a list of steps: a plan bound to weeks stands alone; a list
// with a day to be due on adds up; a list with no day at all has no status.
func stepsFamily(d Definition, steps []Step) Family {
	if d.WeekBound {
		return FamilyStandsAlone
	}
	if !d.DueOn.IsZero() {
		return FamilyAddsUp
	}
	for _, s := range steps {
		if !s.IsGate && !s.DueOn.IsZero() {
			return FamilyAddsUp
		}
	}
	return FamilyNone
}

// totalFamily is a total. A habit on fixed days has its target in its
// weekdays, whatever the track holds, and adds up inside its week.
func totalFamily(d Definition, t Track) Family {
	switch {
	case d.Frame == FrameOpen, !t.HasTarget && d.Weekdays == 0:
		return FamilyNone
	case d.Frame == FrameRepeating && string(d.Rhythm) == string(d.Period):
		return FamilyStandsAlone
	default:
		return FamilyAddsUp
	}
}
