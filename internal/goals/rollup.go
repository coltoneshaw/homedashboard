package goals

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A container's roll-up is how the tracks of the goals inside it stand, at
// any depth, in counts only (03 sections 14 and 15.4). Nothing is averaged
// and no amount is added: the kernel counts statuses (score.Count) and
// knows nothing of containers.

// held is every goal a container roll-up may count, read once for a
// request and scored, with what each container holds at any depth.
type held struct {
	goals []*scoredGoal
	// under is, by container id, the goals that container counts: in it or
	// in one below it, that the reader may see.
	under map[int64][]*scoredGoal
}

// holdings reads, once, every goal a container may count, and sorts them
// into the containers that count them.
//
// A container that is not put away counts the open goals (started, not
// closed) of the containers under it that are not put away either. A
// put-away container holds every goal in it that is not archived, and
// rollupOf counts each by its reading: a closed goal by its outcome, a goal
// put away with no outcome not at all (reading.go). What is "in it" is
// what its goals' container says today; what was in it on the day arrives
// with revisions in phase 5 and the look-back in phase 6.
func (s *Service) holdings(ctx context.Context, v *view) (*held, error) {
	rows, err := listGoalsOverlapping(ctx, s.deps.DB, dates.New(1, 1, 1), v.today)
	if err != nil {
		return nil, fmt.Errorf("goals: roll-up: %w", err)
	}
	loaded, err := s.load(ctx, v, rows, v.today)
	if err != nil {
		return nil, err
	}
	h := &held{under: map[int64][]*scoredGoal{}}
	for _, g := range loaded {
		_, inPutAway := v.tree.PutAwayOn(g.row.ContainerID)
		if !inPutAway && g.row.Outcome != "" {
			continue // closed, and its container is still live: it is in no count
		}
		if !v.seen(g.place.SeriesID, g.row.ContainerID) {
			continue
		}
		h.goals = append(h.goals, g)
		path := v.tree.Path(g.row.ContainerID)
		for i := range path {
			id := path[i].ID
			if _, away := v.tree.PutAwayOn(id); away || !inPutAway {
				h.under[id] = append(h.under[id], g)
			}
		}
	}
	return h, nil
}

// rollup is one container's roll-up for this reader. A container that holds
// nothing the reader may see reads as an empty one: every count zero, worst
// none.
func (h *held) rollup(containerID int64) wire.GoalRollup {
	return rollupOf(h.under[containerID])
}

// rollupOf is the roll-up of some goals: their tracks' statuses counted and
// worded, and how many are open and done. Each track is counted by its
// reading, so a closed goal counts its outcome and never the kernel's
// judgment. A goal put away with no outcome is in no count at all: not
// open, not done, no status. A countdown is an open goal with no track: it
// adds to goalsOpen and to no status.
func rollupOf(goals []*scoredGoal) wire.GoalRollup {
	open, done := 0, 0
	var by wire.GoalByGoal
	var tracks []reading
	for _, g := range goals {
		reads := readTracks(g, false)
		if !g.ownerless {
			tracks = append(tracks, reads...)
		}
		if lifeOf(g) == lifePutAway {
			continue
		}
		state := stateOf(g, reads)
		switch state {
		case stateDone:
			open++
			done++
		case stateActive:
			open++
		default:
			continue
		}
		countByGoal(&by, g, reads, state == stateDone)
	}
	out := presentRollup(tracks, open, done)
	out.ByGoal = by
	return out
}

// countByGoal puts one open goal in exactly one group: none first for a goal
// with no owner left, then paused, even at target, then gone, then unread
// (none: it cannot be judged meanwhile), then done, then the gravest status
// among its tracks, none when it has no status.
func countByGoal(by *wire.GoalByGoal, g *scoredGoal, reads []reading, done bool) {
	switch g.standing() {
	case standingEnded, standingUnread:
		by.None++
		return
	case standingPaused:
		by.Paused++
		return
	case standingGone:
		by.Gone++
		return
	case standingLive:
	}
	if done {
		by.Done++
		return
	}
	var seen [4]bool // over, behind, push, on track
	for i := range reads {
		if !reads[i].counted {
			continue
		}
		switch reads[i].health {
		case score.Over:
			seen[0] = true
		case score.Behind:
			seen[1] = true
		case score.Push:
			seen[2] = true
		case score.OnTrack:
			seen[3] = true
		case score.NoHealth:
		}
	}
	switch {
	case seen[0]:
		by.Over++
	case seen[1]:
		by.Behind++
	case seen[2]:
		by.Push++
	case seen[3]:
		by.OnTrack++
	default:
		by.None++
	}
}
