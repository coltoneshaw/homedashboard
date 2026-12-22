package score

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// askAhead is how many days ahead a step's due day makes it the next ask.
const askAhead = 7

// stepList is a list of steps as it stood on the day asked about.
type stepList struct {
	items     []Step         // the steps that count, gates left out, by Order
	ticked    map[int64]bool // every step with an entry, gates among them
	done      int            // the items ticked
	gates     int
	gatesDone int
}

// stepsOf reads the steps and their ticks. A step is done when it has an
// entry on or before the day, whenever it was ticked.
func stepsOf(in inputs) stepList {
	list := stepList{ticked: map[int64]bool{}}
	for _, e := range in.entries {
		if e.StepID != 0 {
			list.ticked[e.StepID] = true
		}
	}
	for _, s := range in.steps {
		switch {
		case s.IsGate:
			list.gates++
			if list.ticked[s.ID] {
				list.gatesDone++
			}
		default:
			list.items = append(list.items, s)
			if list.ticked[s.ID] {
				list.done++
			}
		}
	}
	return list
}

// reached reports whether the whole list is done, every gate ticked as well.
// An empty list is not.
func (l stepList) reached() bool {
	return len(l.items)+l.gates > 0 && l.done == len(l.items) && l.gatesDone == l.gates
}

// hasDays reports whether any step that counts has a day of its own.
func (l stepList) hasDays() bool {
	for _, s := range l.items {
		if !s.DueOn.IsZero() {
			return true
		}
	}
	return false
}

// ask names the next step: the open step due soonest within a week of the
// day, otherwise the first open step in the list's order. It is nil when no
// step is open. By is the step's own day, zero when it has none.
func (l stepList) ask(asOf dates.Date) *Ask {
	var next *Step
	horizon := asOf.AddDays(askAhead)
	for i, s := range l.items {
		if l.ticked[s.ID] {
			continue
		}
		soon := !s.DueOn.IsZero() && !s.DueOn.After(horizon)
		switch {
		case next == nil:
			next = &l.items[i]
		case soon && (next.DueOn.IsZero() || next.DueOn.After(horizon) || s.DueOn.Before(next.DueOn)):
			next = &l.items[i]
		}
	}
	if next == nil {
		return nil
	}
	return &Ask{Amount: ticks(1), By: next.DueOn, StepID: next.ID}
}
