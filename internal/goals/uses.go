package goals

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// GoalUses answers which goals use a module or a thing, for the warning
// before a parent switches a module off or hides a thing (home.GoalUser).
// A goal is counted once, by its live source, whether or not the module is
// on: the warning is about a module going off. Each goal is asked of the
// reader's sight as the list is: those it may see are named, the rest are
// counted.
func (s *Service) GoalUses(ctx context.Context, q home.GoalUseQuery) (home.GoalUseAnswer, error) {
	var out home.GoalUseAnswer
	v, err := s.open(ctx)
	if err != nil {
		return out, fmt.Errorf("goals: uses: %w", err)
	}
	if err := s.askSight(ctx, v); err != nil {
		return out, fmt.Errorf("goals: uses: %w", err)
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return out, fmt.Errorf("goals: uses: %w", err)
	}
	all, err := s.allGoals(ctx)
	if err != nil {
		return out, fmt.Errorf("goals: uses: %w", err)
	}
	sources, err := listReadableSources(ctx, s.deps.DB, q.Module)
	if err != nil {
		return out, fmt.Errorf("goals: uses: %w", err)
	}
	offers := s.offersInCode()
	for i := range sources {
		src := &sources[i]
		if q.Thing != "" {
			uses, err := sourceReaches(ctx, offers, src, q.Thing)
			if err != nil {
				return out, err
			}
			if !uses {
				continue
			}
		}
		g, ok := all[src.GoalID]
		if !ok {
			continue
		}
		if !v.seen(places[g.ID].SeriesID, g.ContainerID) {
			out.Hidden++
			continue
		}
		out.Goals = append(out.Goals, home.GoalUse{ID: g.ID, Title: g.Title})
	}
	slices.SortFunc(out.Goals, func(a, b home.GoalUse) int { return int(a.ID - b.ID) })
	return out, nil
}

// sourceReaches says whether reading a live source is about the thing: one
// of the chains its output reveals for the stored pick holds it, the thing
// itself or one it is in. A source whose offer is gone reaches nothing.
func sourceReaches(ctx context.Context, offers []home.GoalOffer, src *sourceRow, thing string) (bool, error) {
	i := slices.IndexFunc(offers, func(o home.GoalOffer) bool { return o.Key == src.OfferKey })
	if i < 0 || offers[i].Reveals == nil {
		return false, nil
	}
	chains, err := offers[i].Reveals(ctx, pickedOf(src.Picked), 0)
	if err != nil {
		return false, fmt.Errorf("goals: uses: %s reveals: %w", src.OfferKey, err)
	}
	return slices.ContainsFunc(chains, func(c []string) bool { return slices.Contains(c, thing) }), nil
}
