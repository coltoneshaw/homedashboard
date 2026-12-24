package home

import (
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// maxLights is how many slots the star bank draws.
const maxLights = 20

// StarBank is the family's stars as every screen shows them.
type StarBank struct {
	Balance  int
	SpinCost int
	// StarsToSpin is how many more the family needs for a spin; zero when
	// there are enough.
	StarsToSpin int
	// AddedThisWeek is what jobs have added since Monday, local time.
	AddedThisWeek int
	// SpentThisWeek is what left the bank since Monday through spend and
	// spin, less what was given back, never below zero.
	SpentThisWeek int
	// Lights are the lit slots, oldest first: the id of whoever earned each
	// star, or zero for a star nobody in particular earned. There are always
	// min(Balance, 20) of them.
	Lights []int64
}

// Bank reads the star bank.
func Bank(ctx context.Context, d Deps) (StarBank, error) {
	local, err := LocalNow(ctx, d)
	if err != nil {
		return StarBank{}, err
	}
	balance, err := d.DB.StarsBalance(ctx)
	if err != nil {
		return StarBank{}, fmt.Errorf("home: star bank: %w", err)
	}
	rules, err := d.DB.StarsRules(ctx)
	if err != nil {
		return StarBank{}, fmt.Errorf("home: star bank: %w", err)
	}
	// Every earn is at least one star, so the newest twenty are enough.
	earns, err := d.DB.StarsRecentEarns(ctx, maxLights)
	if err != nil {
		return StarBank{}, fmt.Errorf("home: star bank: %w", err)
	}
	monday := local.Monday().Start(local.Loc)
	added, err := d.DB.StarsAddedBetween(ctx, monday, monday.AddDate(0, 0, 7))
	if err != nil {
		return StarBank{}, fmt.Errorf("home: star bank: %w", err)
	}
	spent, err := d.DB.StarsSpentBetween(ctx, monday, monday.AddDate(0, 0, 7))
	if err != nil {
		return StarBank{}, fmt.Errorf("home: star bank: %w", err)
	}
	people, err := d.DB.PeopleList(ctx, true)
	if err != nil {
		return StarBank{}, fmt.Errorf("home: star bank: %w", err)
	}
	lights := Lights(balance, earns)
	// A light never names someone who has been switched off: it stays lit,
	// as a star nobody in particular earned.
	for i, id := range lights {
		if id != 0 && !slices.ContainsFunc(people, func(p store.Person) bool { return p.ID == id }) {
			lights[i] = 0
		}
	}
	return StarBank{
		Balance:       balance,
		SpentThisWeek: spent,
		SpinCost:      rules.SpinCost,
		StarsToSpin:   max(0, rules.SpinCost-balance),
		AddedThisWeek: added,
		Lights:        lights,
	}, nil
}

// Lights works out who lit each slot. earns are the earn entries that have
// not been undone, newest first.
//
// With n = min(balance, 20): expand each earn by its amount and keep the
// first n. When that gives fewer than n (stars that came from an adjustment
// or a refund) pad at the old end with lights nobody earned. Then reverse, so
// the oldest is first. There are always exactly n, so the lights add up to
// the balance.
func Lights(balance int, earns []store.StarEntry) []int64 {
	n := min(max(balance, 0), maxLights)
	lights := make([]int64, 0, n)
	for _, e := range earns {
		var person int64
		if e.PersonID != nil {
			person = *e.PersonID
		}
		for range e.Amount {
			if len(lights) == n {
				break
			}
			lights = append(lights, person)
		}
	}
	for len(lights) < n {
		lights = append(lights, 0)
	}
	for i, j := 0, len(lights)-1; i < j; i, j = i+1, j-1 {
		lights[i], lights[j] = lights[j], lights[i]
	}
	return lights
}
