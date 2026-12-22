package score

import "github.com/coltoneshaw/homedashboard/internal/quantity"

// catchUp is section 9.2 of the rule book: one pass over the outcomes of a
// goal that stands alone, after they are worked out. It changes a miss to
// caught up and nothing else, and it returns what would make up the newest
// window while that one is still missed and the running window can do it.
//
// A missed window w is caught up by the window straight after it, n, when n
// holds its own target and the whole shortfall of w on top. Only one window
// back: n must be judged (finished and neither left out nor skipped, or the
// one running), and its term must have the switch on for a goal that can be
// caught up. What n holds fills its own target first, so a window catches up
// at most one other and nothing is banked.
func catchUp(spans []span, step quantity.Quantity) *CatchUp {
	var out *CatchUp
	for i := 0; i+1 < len(spans); i++ {
		w, n := &spans[i], &spans[i+1]
		if w.isRunning || w.outcome != Missed || !n.canMakeUp() {
			continue
		}
		short := w.target - w.done
		if n.done >= n.target+short {
			w.outcome = CaughtUp
			continue
		}
		if n.isRunning {
			out = &CatchUp{Short: short, Need: (n.target + short - n.done).CeilTo(step), By: n.To}
		}
	}
	return out
}

// canMakeUp reports whether a window may make up the one before it: its term
// allows it, it is whole and has a target, and it is running or was judged.
func (s span) canMakeUp() bool {
	if !s.canCatchUp || s.isCut || s.target <= 0 {
		return false
	}
	return s.isRunning || s.outcome == Hit || s.outcome == Missed
}
