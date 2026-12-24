package goals

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// A goal's series is the run of goals it belongs to: the first, and each
// that repeats it ("do again") or replaced it. The series id is the first
// goal's id. It is not a column (02 section 15); it is worked out here from
// continues_goal_id on every read. A tile and a goal's thing are keyed by
// it, so a goal done again keeps both.

// The ways one goal continues another, as continues_kind stores them.
const (
	kindRepeat = "repeat"
)

// seriesPlace is where one goal stands in its series.
type seriesPlace struct {
	SeriesID int64 // the first goal's id
	Before   int64 // the goal it continues; 0 for the first
	After    int64 // the newest goal that continues it; 0 for none
}

// seriesOf walks continues_goal_id back to the first goal for every goal,
// and answers each one's series id, the goal before it and the goal after.
// A link to a goal that is not among the links ends the walk there.
func seriesOf(links []goalLink) map[int64]seriesPlace {
	byID := make(map[int64]goalLink, len(links))
	for _, l := range links {
		byID[l.ID] = l
	}
	out := make(map[int64]seriesPlace, len(links))
	for _, l := range links {
		first := l
		// The bound only stops a walk over links a broken write left in a
		// circle; the schema refuses a goal continuing itself.
		for range len(links) {
			if first.ContinuesGoalID == nil {
				break
			}
			prev, ok := byID[*first.ContinuesGoalID]
			if !ok {
				break
			}
			first = prev
		}
		p := seriesPlace{SeriesID: first.ID}
		if l.ContinuesGoalID != nil {
			p.Before = *l.ContinuesGoalID
		}
		out[l.ID] = p
	}
	for _, l := range links {
		if l.ContinuesGoalID == nil {
			continue
		}
		if p, ok := out[*l.ContinuesGoalID]; ok && l.ID > p.After {
			p.After = l.ID
			out[*l.ContinuesGoalID] = p
		}
	}
	return out
}

// newestSeen is the newest goal of a series that the reader may see,
// archived and closed ones included: what get-goal-series answers with.
// False when the id is no series, or the reader may see none of it.
func newestSeen(v *view, seriesID int64) (int64, bool) {
	var members []goalLink
	for _, l := range v.links {
		if v.places[l.ID].SeriesID == seriesID {
			members = append(members, l)
		}
	}
	slices.SortFunc(members, func(a, b goalLink) int { return int(b.ID - a.ID) })
	for _, l := range members {
		if v.seen(seriesID, l.ContainerID) {
			return l.ID, true
		}
	}
	return 0, false
}

// carried is what a repeat is handed of the goal before it: the marks of
// the matching track, oldest first, and the day of its last entry.
type carried struct {
	marks  []score.Mark
	lastOn dates.Date
}

// carriedTo is what the goal g is handed for its track of a person (nil for
// its shared or household one). Only a goal made by "do again" whose streak
// was not started again is handed anything; it is handed what the goal
// before it holds, and what that one was handed in turn.
func carriedTo(g goalRow, personID *int64, before map[int64]*scoredGoal, today dates.Date) carried {
	if g.ContinuesKind != kindRepeat || g.ContinuesGoalID == nil || !g.StreakFromOn.IsZero() {
		return carried{}
	}
	prev, ok := before[*g.ContinuesGoalID]
	if !ok {
		return carried{}
	}
	base := carriedTo(prev.row, personID, before, today)
	t := prev.track(personID)
	if t == nil {
		return base
	}
	out := carried{marks: slices.Clone(base.marks), lastOn: base.lastOn}
	if n := len(t.entries); n > 0 {
		out.lastOn = t.entries[n-1].OnDate
	}
	for _, st := range score.Within(prev.def, t.trk, prev.kSteps, t.kEntries, nil, t.allSkips(),
		prev.row.StartOn, lastDayOf(prev.def, today)) {
		out.marks = append(out.marks, st.Marks...)
	}
	return out
}

// lastDayOf is the last day of a goal's life that has finished by today:
// its end date or the day it stopped being scored, whichever is earlier, and
// never later than yesterday.
func lastDayOf(d score.Definition, today dates.Date) dates.Date {
	last := today.AddDays(-1)
	if end := earliest(d.DueOn, d.ScoreUntil); !end.IsZero() && end.Before(last) {
		last = end
	}
	return last
}

// moveSeries follows a goal that was moved to a container with the rest of
// its series, and answers the ids of those it moved. A series stands in one
// container, so its one thing has one place in the tree (Things) and the
// person log and Admin judge its lines by the same container the reads do.
func moveSeries(ctx context.Context, q store.Querier, goalID, containerID int64, at time.Time) ([]int64, error) {
	links, err := listGoalLinks(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("goals: move series: %w", err)
	}
	places := seriesOf(links)
	var rest []int64
	for _, l := range links {
		if l.ID != goalID && places[l.ID].SeriesID == places[goalID].SeriesID && l.ContainerID != containerID {
			rest = append(rest, l.ID)
		}
	}
	if len(rest) == 0 {
		return nil, nil
	}
	if err := moveGoals(ctx, q, rest, containerID, at); err != nil {
		return nil, fmt.Errorf("goals: move series: %w", err)
	}
	return rest, nil
}
