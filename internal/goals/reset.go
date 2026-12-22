package goals

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What internal/year reaches Goals through for the weekly reset. It runs no
// query of its own: both methods are built from the reads a request for the
// goal list makes, and neither is read by scoring or by anything else here.

// ResetGoal is one open goal as the weekly reset shows it.
type ResetGoal struct {
	// Goal is the goal as the viewer is sent it.
	Goal wire.Goal
	// Tracks is each of its tracks as it stood, in the goal's order.
	Tracks []ResetTrack
}

// ResetTrack is one track of a goal at the reset.
type ResetTrack struct {
	TrackID int64
	// Health is the track's health: on_track, push, behind, over or none.
	Health string
	// HealthLabel is the chip's words for it; empty with no chip.
	HealthLabel string
	// PerMille is how far the track is to its target, 0 to 1000; nil with no
	// target.
	PerMille *int
	// Week is how the week stood, in words.
	Week string
	// NextAsk is what the goal asks for next, in words; empty with no ask.
	NextAsk string
}

// GoalsForReset answers, for the week that starts on monday, every open goal
// the viewer may see with each track as it stood at that week's end (or
// today, if earlier) and its ask for the week after.
func (s *Service) GoalsForReset(ctx context.Context, viewer auth.Principal, monday dates.Date) ([]ResetGoal, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, fmt.Errorf("goals: for reset: %w", err)
	}
	// The view was built for the request's caller; the reset is read for the
	// viewer it is handed.
	if v.sight, err = kit.SeesAs(ctx, s.deps.DB, viewer); err != nil {
		return nil, fmt.Errorf("goals: for reset: %w", err)
	}
	v.who = viewer
	found, err := s.goals(ctx, v, goalFilter{from: monday, to: monday.AddDays(6), hasRange: true})
	if err != nil {
		return nil, fmt.Errorf("goals: for reset: %w", err)
	}
	found = slices.DeleteFunc(found, func(g *scoredGoal) bool {
		if g.row.ArchivedAt != nil || stateOf(g) == stateClosed {
			return true
		}
		_, away := v.tree.PutAwayOn(g.row.ContainerID)
		return away
	})
	out := make([]ResetGoal, 0, len(found))
	for _, g := range found {
		w := presentGoal(v, g, presentOpts{marks: marksOnAList})
		rg := ResetGoal{Goal: w, Tracks: make([]ResetTrack, 0, len(w.Tracks))}
		for i, t := range g.tracks {
			wt := w.Tracks[i]
			rt := ResetTrack{TrackID: wt.TrackID, Health: wt.Health, HealthLabel: wt.HealthLabel, Week: wt.StandingInWords}
			if t.facts.HasTarget {
				rt.PerMille = new(min(max(t.facts.PerMille, 0), 1000))
			}
			if wt.Ask != nil {
				rt.NextAsk = wt.Ask.TextInWords
			}
			rg.Tracks = append(rg.Tracks, rt)
		}
		out = append(out, rg)
	}
	return out, nil
}

// CurrentContainer names the first top container that is not put away and
// whose dates contain today.
func (s *Service) CurrentContainer(ctx context.Context, today dates.Date) (name string, ok bool, err error) {
	rows, err := listContainers(ctx, s.deps.DB)
	if err != nil {
		return "", false, fmt.Errorf("goals: current container: %w", err)
	}
	tree := newContainerTree(rows)
	top := tree.Ordered()
	for i := range top {
		c := &top[i]
		if c.ParentContainerID != nil || c.StartOn.IsZero() || c.EndOn.IsZero() {
			continue
		}
		if _, away := tree.PutAwayOn(c.ID); away || !today.Between(c.StartOn, c.EndOn) {
			continue
		}
		return c.Name, true, nil
	}
	return "", false, nil
}
