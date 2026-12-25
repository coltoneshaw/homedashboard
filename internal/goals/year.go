package goals

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The year grid of a track: one mark per window of the goal, from the window
// that holds the day 52 weeks before this week's Monday to the last window
// that starts this week. Today's window and every later one read not_yet for
// every reader, so a grid never says what is still to come, a trip included.

// The marks of the year grid.
const (
	markDone        = "done"
	markMissed      = "missed"
	markStreakEnded = "streak_ended"
	markSkipped     = "skipped"
	markAway        = "away"
	markNotYet      = "not_yet"
	markBeforeStart = "before_start"
)

// streakMin is how many windows hit in a row make a streak whose end the
// grid marks.
const streakMin = 2

// yearOf is a track's year grid, or nil for a goal with no window.
func yearOf(g *scoredGoal, t *scoredTrack, today dates.Date) *wire.GoalYear {
	monday := today.Monday()
	if _, _, ok := score.WindowOf(g.def, monday); !ok {
		return nil
	}
	outcomes := map[dates.Date]score.Outcome{}
	if from, last := later(monday.AddDays(-364), g.row.StartOn), today.AddDays(-1); !last.Before(from) {
		for _, st := range score.Within(g.def, t.trk, g.kSteps, t.kEntries, t.kRevs, t.allSkips(), from, last) {
			for _, m := range st.Marks {
				outcomes[m.From] = m.Outcome
			}
		}
	}

	out := &wire.GoalYear{Marks: []wire.GoalYearMark{}}
	lastStart := monday.AddDays(6)
	for day := monday.AddDays(-364); ; {
		from, to, _ := score.WindowOf(g.def, day)
		if from.After(lastStart) {
			break
		}
		m := wire.GoalYearMark{From: kit.Date(from), To: kit.Date(to), IsToday: today.Between(from, to)}
		m.Mark = markOf(g, t, from, to, today, outcomes)
		out.Marks = append(out.Marks, m)
		day = to.AddDays(1)
	}
	streaks(g, out)
	for _, m := range out.Marks {
		switch m.Mark {
		case markDone:
			out.DoneCount++
		case markMissed, markStreakEnded:
			out.MissedCount++
		case markSkipped:
			out.SkippedCount++
		case markAway:
			out.AwayCount++
		}
	}
	return out
}

// markOf is how one window went, before streaks are marked.
func markOf(g *scoredGoal, t *scoredTrack, from, to, today dates.Date, outcomes map[dates.Date]score.Outcome) string {
	if to.Before(g.row.StartOn) {
		return markBeforeStart
	}
	if !to.Before(today) {
		return markNotYet
	}
	switch outcomes[from] {
	case score.Hit, score.CaughtUp:
		return markDone
	case score.Missed:
		return markMissed
	case score.Skipped:
		if covered(t.kAway, from, to) && !covered(t.kSkips, from, to) {
			return markAway
		}
		return markSkipped
	case score.LeftOut:
		// Cut short at the goal's start, or when it stopped: no mark of its own.
	}
	if from.Before(g.row.StartOn) {
		return markBeforeStart
	}
	return markNotYet
}

// covered reports whether skips cover every day of a window.
func covered(skips []score.Skip, from, to dates.Date) bool {
	for day := from; !day.After(to); day = day.AddDays(1) {
		hit := false
		for _, s := range skips {
			if day.Between(s.From, s.To) {
				hit = true
				break
			}
		}
		if !hit {
			return false
		}
	}
	return true
}

// streaks marks the done windows of the streak running now, the misses that
// ended a streak, and the newest streak a miss ended. A skipped or away
// window neither breaks a streak nor adds to it.
func streaks(g *scoredGoal, y *wire.GoalYear) {
	run := []int{} // the done windows of the run so far
	for i := range y.Marks {
		switch y.Marks[i].Mark {
		case markDone:
			run = append(run, i)
		case markMissed:
			if len(run) >= streakMin {
				y.Marks[i].Mark = markStreakEnded
				y.LostStreak = &wire.GoalLostStreak{Count: len(run), Label: "A " + streakLabel(len(run), g.def) + " ended"}
			}
			run = run[:0]
		}
	}
	for _, i := range run {
		y.Marks[i].InStreak = true
	}
}
