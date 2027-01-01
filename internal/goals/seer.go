package goals

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

var _ home.GoalSeer = (*Service)(nil)

// SeenGoals is the series in seriesIDs the reader may see, in the order
// asked, each once (home.GoalSeer). It asks the reader's sight and makes one
// query, whatever the ids are: a series that is hidden and one that is not
// there are dropped the same way, and cost the same.
func (s *Service) SeenGoals(ctx context.Context, seriesIDs []int64) ([]int64, error) {
	if len(seriesIDs) == 0 {
		return nil, nil
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("goals: seen goals: %w", err)
	}
	chains, err := listSeriesChains(ctx, s.deps.DB, seriesIDs)
	if err != nil {
		return nil, fmt.Errorf("goals: seen goals: %w", err)
	}
	var out []int64
	for _, id := range seriesIDs {
		containers, ok := chains[id]
		if !ok || slices.Contains(out, id) {
			continue
		}
		chain := []string{goalThing(id)}
		for _, c := range containers {
			chain = append(chain, containerThing(c))
		}
		if sight.Can(true, append(chain, everythingThing)...) {
			out = append(out, id)
		}
	}
	return out, nil
}

var _ home.TileSeer = (*Service)(nil)

// NamingWidgets is the goal tiles: each names one goal by its series.
func (s *Service) NamingWidgets() []string {
	return []string{"goals.goal", "goals.record", "goals.history", "goals.pace", "goals.people", "goals.steps", "goals.about"}
}

// HiddenTiles hides a goal tile whose goal the reader may not see or that
// is gone, with the one read SeenGoals makes (home.TileSeer).
func (s *Service) HiddenTiles(ctx context.Context, tiles []home.Tile) ([]bool, error) {
	return home.HiddenByID(ctx, tiles, "seriesId", s.SeenGoals)
}
