package goals

import (
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The year grid (COL-287). The screen draws one cell for each window of a
// goal's last 52 weeks and works nothing out: every mark, the streak and the
// misses are the server's, from the same windows Score judges (rule 6 of
// 02-model.md). A skipped or away window is neither a miss nor a hit; it
// neither breaks a streak nor extends it (02 section 10; 03 section 13).

// The marks of one window on the grid.
const (
	markDone        = "done"
	markMissed      = "missed"
	markStreakEnded = "streakEnded"
	markSkipped     = "skipped"
	markAway        = "away"
	markNotYet      = "notYet"
)

// gridWeeks is how many weeks the grid holds.
const gridWeeks = 52

// yearOf is a track's last 52 weeks as day or week marks, or nil for a goal
// that has no day or week to judge (a date, a month, a goal that is not
// repeated).
func yearOf(g *scoredGoal, t *scoredTrack) *wire.GoalYear {
	today := g.asOf
	first, last, ok := score.WindowOf(g.def, today)
	if !ok {
		return nil
	}
	unit := "day"
	switch last.Sub(first) + 1 {
	case 1:
	case 7:
		unit = "week"
	default:
		return nil
	}
	f := t.facts

	// Every window the goal has finished, from its start, so a streak that
	// began before the grid is told whole.
	var marks []score.Mark
	if yesterday := today.AddDays(-1); !yesterday.Before(g.row.StartOn) {
		for _, st := range score.Within(g.def, t.trk, g.kSteps, t.kEntries, t.revs, t.skips, g.row.StartOn, yesterday) {
			marks = append(marks, st.Marks...)
		}
	}
	// own is the goal's own skips; skipsFor puts time away after them.
	own := t.skips[:len(t.skips)-len(t.away)]
	startOf := func(day dates.Date) dates.Date {
		if unit == "week" {
			return day.Monday()
		}
		return day
	}
	todayMet := f.Running != nil && f.Running.Met && !f.Running.From.After(today) && !f.Running.To.Before(today)

	// The walk: each window's kind, the streak, and the last one lost.
	kinds := make(map[dates.Date]string, len(marks)+1)
	var (
		count          int
		streakFrom, to dates.Date
		lost           *wire.GoalLostStreak
	)
	hit := func(from, end dates.Date) {
		if count == 0 {
			streakFrom = from
		}
		count++
		to = end
	}
	for _, m := range marks {
		switch m.Outcome {
		case score.Hit, score.CaughtUp:
			kinds[startOf(m.To)] = markDone
			hit(m.From, m.To)
		case score.Missed:
			if count > 0 {
				kinds[startOf(m.To)] = markStreakEnded
				lost = &wire.GoalLostStreak{Length: count, Unit: unit, EndedOn: kit.Date(m.From)}
			} else {
				kinds[startOf(m.To)] = markMissed
			}
			count = 0
		case score.Skipped:
			kinds[startOf(m.To)] = skipKind(m.From, m.To, own)
		case score.LeftOut:
		}
	}
	if todayMet {
		kinds[startOf(today)] = markDone
		hit(first, last)
	}
	if count > 0 {
		lost = nil
	}

	out := &wire.GoalYear{
		Unit: unit, Windows: make([]wire.GoalYearWindow, 0, gridWeeks*7),
		StreakNow: f.Streak.Count, Best: max(f.Streak.Best, count), LastLost: lost,
	}
	span := 1
	if unit == "week" {
		span = 7
	}
	gridFrom := today.Monday().AddDays(-7 * (gridWeeks - 1))
	gridTo := today.Monday().AddDays(6)
	for from := gridFrom; !from.After(gridTo); from = from.AddDays(span) {
		w := wire.GoalYearWindow{
			From: kit.Date(from), To: kit.Date(from.AddDays(span - 1)),
			IsToday: today.Between(from, from.AddDays(span-1)),
		}
		end := from.AddDays(span - 1)
		// A window with no mark is before the start, after today, today's
		// while it is not done, or a day the goal did not ask for. Today's
		// can still be wholly skipped or away.
		kind, found := kinds[from]
		switch {
		case found:
		case w.IsToday && (covered(from, end, own) || covered(from, end, t.away)):
			kind = skipKind(from, end, own)
		default:
			kind = markNotYet
		}
		w.Mark = kind
		w.InStreak = count > 0 && !from.AddDays(span-1).Before(streakFrom) && !from.After(to)
		if kind == markMissed || kind == markStreakEnded {
			out.MissedCount++
		}
		out.Windows = append(out.Windows, w)
	}
	return out
}

// skipKind says why a window that is not time is not: skipped when the
// goal's own skips cover all of it, away otherwise.
func skipKind(from, to dates.Date, own []score.Skip) string {
	if covered(from, to, own) {
		return markSkipped
	}
	return markAway
}

// covered reports whether every day of from..to is in one of the runs.
func covered(from, to dates.Date, runs []score.Skip) bool {
	for day := from; !day.After(to); day = day.AddDays(1) {
		in := false
		for _, r := range runs {
			if day.Between(r.From, r.To) {
				in = true
				break
			}
		}
		if !in {
			return false
		}
	}
	return len(runs) > 0
}
