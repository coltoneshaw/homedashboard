package score

import "github.com/coltoneshaw/homedashboard/internal/dates"

// activity fills the streak a goal with no status shows in place of one: an
// open-ended total or level, a total with no target, a level with no end. With
// nothing to hit, a window counts when something was logged in it. It fills
// Streak and Record; MissedLast stays false, the health stays none and
// catch-up never applies. Steps and date goals have none.
func activity(in inputs, f *Facts) {
	spans := in.activitySpans(dates.Date{})
	if spans == nil {
		return
	}
	finished, run := split(spans)
	in.record(f, finished, run, false)
}

// activitySpans is the windows of the activity streak, oldest first: the
// goal's period when it repeats, and the week otherwise. A finished window is
// a hit with an entry and a miss without; one wholly skipped is skipped; a
// clipped one is a hit with an entry and left out without. The running window
// counts as met once it holds an entry. When end is set no window runs past
// it.
func (in inputs) activitySpans(end dates.Date) []span {
	if in.def.Shape != ShapeTotal && in.def.Shape != ShapeLevel {
		return nil
	}
	r := RhythmWeek
	if in.def.Frame == FrameRepeating {
		r = Rhythm(in.def.Period)
	}
	out := in.spansOf(r, end)
	for i := range out {
		s := &out[i]
		hasEntry := len(in.entriesIn(s.From, s.To)) > 0
		switch {
		case s.isRunning:
			s.isMet = hasEntry
		case skippedDays(s.From, s.To, in.skips) == s.To.Sub(s.From)+1:
			s.outcome = Skipped
		case hasEntry:
			s.outcome = Hit
		case s.isCut:
			s.outcome = LeftOut
		default:
			s.outcome = Missed
		}
	}
	return out
}
