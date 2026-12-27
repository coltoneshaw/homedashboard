package fitness

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

const (
	offerMiles    = ID + ".miles"
	offerWorkouts = ID + ".workouts"
)

// GoalOffers are the numbers of the module's that can become goals: the miles
// a person ran and the days they worked out. Each is one number per person.
//
// Training is health-like and a person's own, so a goal made from either is
// locked to the parents: the platform refuses to make one that anyone else
// sees, and a person a parent has not shown to the family can never be
// reached through a goal tile. A live read reveals the person's training,
// as the module's own screens ask about it.
func (s *Service) GoalOffers() []home.GoalOffer {
	return []home.GoalOffer{{
		Output: home.Output{
			Key:     offerMiles,
			Label:   "Miles run",
			Blurb:   "Adds up the miles of every run a person logs.",
			Kind:    home.OutputNumber,
			For:     []string{home.GoalForPeople},
			Reveals: revealsPerson,
			Goal:    home.OutputGoalLocked,
			Number: home.Number{
				Shape:    home.GoalShapeTotal,
				Counting: home.GoalCountSum,
				Unit:     home.GoalUnit{Kind: "distance", Label: "miles", LabelOne: "mile", Decimals: 2, Step: quantity.Quantity(10)},
				Read:     s.readMiles,
			},
		},
		Direction: home.GoalAtLeast,
		Hand:      home.GoalHandBeside,
		// A run typed by hand and the same run from Strava are one run: within
		// a tenth of a mile, as the sync takes them.
		Match: home.GoalMatch{Within: quantity.Quantity(100)},
	}, {
		Output: home.Output{
			Key:     offerWorkouts,
			Label:   "Days worked out",
			Blurb:   "Counts the days a person logs a run, a lift or another session.",
			Kind:    home.OutputNumber,
			For:     []string{home.GoalForPeople},
			Reveals: revealsPerson,
			Goal:    home.OutputGoalLocked,
			Number: home.Number{
				Shape:    home.GoalShapeTotal,
				Counting: home.GoalCountDays,
				Unit:     home.GoalUnit{Kind: "count", Label: "workouts", LabelOne: "workout", Step: quantity.Whole(1)},
				Read:     s.readWorkouts,
			},
		},
		Direction: home.GoalAtLeast,
		Hand:      home.GoalHandBeside,
	}}
}

// revealsPerson is the person's training, then everyone's. Nobody's (the
// household's, a zero id) is not one of the module's things.
func revealsPerson(_ context.Context, _ home.GoalPicked, person int64) ([][]string, error) {
	return [][]string{{personThing(person), peopleThing}}, nil
}

// readMiles answers one reading for each run of the people asked for in the
// range, valued in miles and named by the run's own id, which stays the same
// on every read.
func (s *Service) readMiles(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
	return s.read(ctx, ask, kindRun, func(r reading) quantity.Quantity {
		// A hundredth of a mile is ten thousandths of a unit.
		return quantity.Quantity(*r.HundredthMiles) * 10
	})
}

// readWorkouts answers one reading for each workout of the people asked for
// in the range; Goals counts the days.
func (s *Service) readWorkouts(ctx context.Context, ask home.GoalAsk) (home.GoalAnswer, error) {
	return s.read(ctx, ask, "", func(reading) quantity.Quantity { return quantity.Whole(1) })
}

func (s *Service) read(ctx context.Context, ask home.GoalAsk, kind string, value func(reading) quantity.Quantity) (home.GoalAnswer, error) {
	if ask.To.Sub(ask.From) >= home.GoalAskMaxDays {
		return home.GoalAnswer{}, errors.New("fitness: read: range too long")
	}
	rows, err := listReadings(ctx, s.deps.DB, ask.People, kind, ask.From, ask.To)
	if err != nil {
		return home.GoalAnswer{}, fmt.Errorf("fitness: read: %w", err)
	}
	answer := home.GoalAnswer{State: home.GoalSourceState{State: home.GoalSourceOK}, AsOfFrom: "Strava"}
	if answer.AsOf, err = s.goalAsOf(ctx, ask.People); err != nil {
		return home.GoalAnswer{}, fmt.Errorf("fitness: read: %w", err)
	}
	for _, r := range rows {
		answer.Readings = append(answer.Readings, home.GoalReading{
			Ref: fmt.Sprintf("workout:%d", r.ID), On: r.Day, Value: value(r), PersonID: r.PersonID,
		})
	}
	return answer, nil
}

// goalAsOf is when a goal's numbers were last current. Fitness keeps no
// stale number on a tile, since a workout logged by hand is current
// whatever Strava does; so the moment comes from Strava itself: while the
// Strava of anyone asked about is failing, the earliest last time it
// answered. Zero while each answers, or for someone who has not connected
// it, whose workouts are all logged by hand.
func (s *Service) goalAsOf(ctx context.Context, people []int64) (time.Time, error) {
	accounts, err := s.deps.DB.IntegrationAccounts(ctx, Strava)
	if err != nil {
		return time.Time{}, err
	}
	var asOf time.Time
	for i := range accounts {
		a := accounts[i]
		if a.Failure == "" || a.OKAt == nil || !slices.Contains(people, a.PersonID) {
			continue
		}
		if asOf.IsZero() || a.OKAt.Before(asOf) {
			asOf = *a.OKAt
		}
	}
	return asOf, nil
}
