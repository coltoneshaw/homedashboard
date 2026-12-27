package example

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// fieldPlant is the key of the offer's one field: which plant.
const fieldPlant = "plant"

// errOff is the answer to a question about the plants while the module is
// off. It is an error and not "that plant is gone": the module cannot tell,
// and whoever asked must not take a rest for a loss.
var errOff = errors.New("the module is off")

// GoalOffers are the things of the module's that can become goals: here,
// the days a plant was watered. Declaring one is all it takes; the module
// does not know whether any goal uses it, imports nothing of Goals and
// names none of its tables.
//
// It is a total that counts days: watering a plant twice in a day is one
// time. It is the household's, a tick logged by hand may sit beside it, and
// a parent picks which plant when making the goal.
func (s *Service) GoalOffers() []home.GoalOffer {
	return []home.GoalOffer{{
		Output: home.Output{
			Key:   ID + ".waterings",
			Label: "Times a plant was watered",
			Blurb: "Counts the days a plant got its water.",
			Kind:  home.OutputNumber,
			For:   []string{home.GoalForHousehold},
			Fields: []home.GoalField{{
				Key: fieldPlant, Label: "Plant", Kind: home.GoalFieldOne, Required: true,
				Choices: s.plantChoices,
			}},
			Reveals: revealsPlant,
			Goal:    home.OutputGoalYes,
			Check:   s.checkPlant,
			Number: home.Number{
				Shape:    home.GoalShapeTotal,
				Counting: home.GoalCountDays,
				Unit:     home.GoalUnit{Kind: "count", Label: "times", LabelOne: "time", Step: quantity.Whole(1)},
				Read:     s.readWaterings,
			},
		},
		Direction: home.GoalAtLeast,
		Hand:      home.GoalHandBeside,
	}}
}

// plantChoices lists the plants the reader may see, by name, each naming the
// home.Thing it is: what kit.Sees is asked here is the chain revealsPlant
// gives for the same pick.
func (s *Service) plantChoices(ctx context.Context) ([]home.GoalChoice, error) {
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("example: plant choices: %w", err)
	}
	rows, err := listPlants(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("example: plant choices: %w", err)
	}
	out := make([]home.GoalChoice, 0, len(rows))
	for _, r := range rows {
		if !sight.Can(true, plantThing(r.name), plantsThing) {
			continue
		}
		out = append(out, home.GoalChoice{Value: r.name, Label: r.name, Thing: plantThing(r.name)})
	}
	return out, nil
}

// revealsPlant is the plant that was picked, after the group it is in; with
// none picked, the group.
func revealsPlant(_ context.Context, picked home.GoalPicked, _ int64) ([][]string, error) {
	if len(picked[fieldPlant]) == 0 {
		return [][]string{{plantsThing}}, nil
	}
	chains := make([][]string, 0, len(picked[fieldPlant]))
	for _, plant := range picked[fieldPlant] {
		chains = append(chains, []string{plantThing(plant), plantsThing})
	}
	return chains, nil
}

// checkPlant says whether the plant that was picked is still one of the
// plants.
func (s *Service) checkPlant(ctx context.Context, picked home.GoalPicked) (home.GoalSourceState, error) {
	state, _, err := s.picked(ctx, picked)
	if err != nil {
		return home.GoalSourceState{}, fmt.Errorf("example: check plant: %w", err)
	}
	return state, nil
}

// picked is the plant a goal was made for and whether it can be read.
func (s *Service) picked(ctx context.Context, picked home.GoalPicked) (home.GoalSourceState, string, error) {
	if !s.running.Load() {
		return home.GoalSourceState{}, "", errOff
	}
	if len(picked[fieldPlant]) == 0 {
		return home.GoalSourceState{State: home.GoalSourceMissing, Detail: "No plant is picked."}, "", nil
	}
	plant := picked[fieldPlant][0]
	if _, err := getPlant(ctx, s.deps.DB, plant); errors.Is(err, store.ErrNotFound) {
		return home.GoalSourceState{State: home.GoalSourceMissing, Detail: "That plant is no longer here."}, "", nil
	} else if err != nil {
		return home.GoalSourceState{}, "", fmt.Errorf("example: plant %q: %w", plant, err)
	}
	return home.GoalSourceState{State: home.GoalSourceOK}, plant, nil
}

// readWaterings answers one reading for every day the picked plant was
// watered in the range asked for. It holds the read contract
// (docs/goals/architecture/04-plugin-seam.md, section 3.2):
//
//   - every day it has in the range, and nothing added up over a week or a
//     month: Goals owns windows;
//   - the same Ref for the same watering on every read;
//   - the module's own list only, where a real module reads its own tables
//     with the caller's ctx and never calls an outside system;
//   - no viewer: it takes nobody from ctx, and who may see the goal is
//     decided on the goal;
//   - no names beyond the Ref, and a bounded range.
//
// The waterings are the household's, so it answers only when the zero id is
// among the people asked for.
func (s *Service) readWaterings(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
	if ask.To.Sub(ask.From) >= home.GoalAskMaxDays {
		return home.GoalAnswer{}, errors.New("example: read waterings: range too long")
	}
	state, plant, err := s.picked(ctx, ask.Picked)
	if err != nil {
		return home.GoalAnswer{}, fmt.Errorf("example: read waterings: %w", err)
	}
	answer := home.GoalAnswer{State: state}
	if state.State != home.GoalSourceOK || !slices.Contains(ask.People, 0) {
		return answer, nil
	}
	days, err := wateredDays(ctx, s.deps.DB, plant)
	if err != nil {
		return home.GoalAnswer{}, fmt.Errorf("example: read waterings: %w", err)
	}
	for _, on := range days {
		if !on.Between(ask.From, ask.To) {
			continue
		}
		answer.Readings = append(answer.Readings, home.GoalReading{
			Ref: plant + ":" + on.String(), On: on, Value: quantity.Whole(1),
		})
	}
	return answer, nil
}
