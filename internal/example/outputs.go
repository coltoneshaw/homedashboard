package example

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

// outputPlants is how many plants the household keeps, an output that is
// not a goal offer.
const outputPlants = ID + ".plants"

// pageThing is the module's page as a thing (modules.Module.PageThings).
// An output may name its own module's page: whoever may open the page may
// read the number, and a parent's rule on the page covers both.
const pageThing = ID + ".page"

// Outputs gives other screens the number of plants kept. It is about the
// page that lists them all, not about any one plant.
func (s *Service) Outputs() []home.Output {
	return []home.Output{{
		Key:     outputPlants,
		Label:   "Plants kept",
		Blurb:   "Counts the plants the family keeps.",
		Kind:    home.OutputNumber,
		For:     []string{home.GoalForHousehold},
		Reveals: revealsPage,
		Goal:    home.OutputGoalNo,
		Number: home.Number{
			Shape:     home.GoalShapeLevel,
			Aggregate: home.GoalLatest,
			Unit:      home.GoalUnit{Kind: "count", Label: "plants", LabelOne: "plant", Step: quantity.Whole(1)},
			Now:       s.nowPlants,
		},
	}}
}

// revealsPage is the module's page, whatever was picked.
func revealsPage(context.Context, home.GoalPicked, int64) ([][]string, error) {
	return [][]string{{pageThing}}, nil
}

// nowPlants is how many plants there are now.
func (s *Service) nowPlants(ctx context.Context, _ home.NowAsk) (home.NowAnswer, error) {
	rows, err := listPlants(ctx, s.deps.DB)
	if err != nil {
		return home.NowAnswer{}, fmt.Errorf("example: plants now: %w", err)
	}
	return home.NowAnswer{
		Name: "Plants kept", Value: quantity.Whole(int64(len(rows))),
		Standing: home.NowOK, AsOf: s.deps.Clock.Now(),
	}, nil
}

var _ home.Outputter = (*Service)(nil)
