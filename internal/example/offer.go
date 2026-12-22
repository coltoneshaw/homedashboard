package example

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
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
		Key:       ID + ".waterings",
		Label:     "Times a plant was watered",
		Blurb:     "Counts the days a plant got its water.",
		Shape:     home.GoalShapeTotal,
		Direction: home.GoalAtLeast,
		Counting:  home.GoalCountDays,
		Unit:      home.GoalUnit{Kind: "count", Label: "times", Step: quantity.Whole(1)},
		For:       []string{home.GoalForHousehold},
		Fields: []home.GoalField{{
			Key: fieldPlant, Label: "Plant", Kind: home.GoalFieldOne, Required: true,
			Choices: s.plantChoices,
		}},
		Hand:  home.GoalHandBeside,
		Check: s.checkPlant,
		Read:  s.readWaterings,
	}}
}

// plantChoices lists the plants that can be picked, by name. A real module
// asks kit.Sees here and leaves out what the reader may not see, and sets
// Thing where a choice is one of its home.Things; the example lists no
// thing a parent can hide, so everyone is offered every plant.
func (s *Service) plantChoices(context.Context) ([]home.GoalChoice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	names := s.names()
	out := make([]home.GoalChoice, 0, len(names))
	for _, name := range names {
		out = append(out, home.GoalChoice{Value: name, Label: name})
	}
	return out, nil
}

// checkPlant says whether the plant that was picked is still one of the
// plants.
func (s *Service) checkPlant(_ context.Context, picked home.GoalPicked) (home.GoalSourceState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, _, err := s.picked(picked)
	if err != nil {
		return home.GoalSourceState{}, fmt.Errorf("example: check plant: %w", err)
	}
	return state, nil
}

// picked is the plant a goal was made for and whether it can be read. The
// caller holds mu.
func (s *Service) picked(picked home.GoalPicked) (home.GoalSourceState, string, error) {
	if s.watered == nil {
		return home.GoalSourceState{}, "", errOff
	}
	if len(picked[fieldPlant]) == 0 {
		return home.GoalSourceState{State: home.GoalSourceMissing, Detail: "No plant is picked."}, "", nil
	}
	plant := picked[fieldPlant][0]
	if _, ok := s.watered[plant]; !ok {
		return home.GoalSourceState{State: home.GoalSourceMissing, Detail: "That plant is no longer here."}, "", nil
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
func (s *Service) readWaterings(_ context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
	if ask.To.Sub(ask.From) >= home.GoalAskMaxDays {
		return home.GoalAnswer{}, errors.New("example: read waterings: range too long")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	state, plant, err := s.picked(ask.Picked)
	if err != nil {
		return home.GoalAnswer{}, fmt.Errorf("example: read waterings: %w", err)
	}
	answer := home.GoalAnswer{State: state}
	if state.State != home.GoalSourceOK || !slices.Contains(ask.People, 0) {
		return answer, nil
	}
	for _, on := range s.days[plant] {
		if !on.Between(ask.From, ask.To) {
			continue
		}
		answer.Readings = append(answer.Readings, home.GoalReading{
			Ref: plant + ":" + on.String(), On: on, Value: quantity.Whole(1),
		})
	}
	return answer, nil
}

// Unwater is for tests of the seam: it takes one watering back out, as a
// module would when a row is deleted. It reports whether there was one.
func (s *Service) Unwater(plant string, on dates.Date) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	i, found := slices.BinarySearchFunc(s.days[plant], on, dates.Date.Compare)
	if !found {
		return false
	}
	s.days[plant] = slices.Delete(s.days[plant], i, i+1)
	return true
}
