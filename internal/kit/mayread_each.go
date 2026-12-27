package kit

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// MayReadEach is MayRead asked for each of people at once: it answers the
// people the viewer behind sight may read output o for, in the order given.
// It is the same rule, read in a batch: the module's switch once, its
// things once (ThingsOf) and the sight's rules once (Prepare) for every
// person's chains, where MayRead for each would read them again each time.
// Each chain is then asked as MayRead asks it (Listed, then Can with the
// open default of its head). A test holds the two equal.
func MayReadEach(ctx context.Context, d home.Deps, sight Sight, o *home.Output, picked home.GoalPicked, people []int64) ([]int64, error) {
	if len(people) == 0 {
		return nil, nil
	}
	if d.Src != nil && d.Src.ModuleOn != nil {
		on, err := d.Src.ModuleOn(ctx, o.Module)
		if err != nil {
			return nil, fmt.Errorf("kit: %s switch: %w", o.Key, err)
		}
		if !on {
			return nil, nil
		}
	}
	if sight.Parent() {
		return append([]int64(nil), people...), nil
	}
	if o.ParentsOnly || o.Reveals == nil {
		return nil, nil
	}
	each := make([][][]string, len(people))
	var all [][]string
	for i, person := range people {
		chains, err := o.Reveals(ctx, picked, person)
		if err != nil {
			return nil, fmt.Errorf("kit: %s reveals: %w", o.Key, err)
		}
		each[i] = chains
		all = append(all, chains...)
	}
	if len(all) == 0 {
		return nil, nil
	}
	things, err := ThingsOf(ctx, d, o.Module)
	if err != nil {
		return nil, err
	}
	if err := sight.Prepare(all...); err != nil {
		return nil, err
	}
	var out []int64
	for i, chains := range each {
		if mayReadChains(sight, things, chains) {
			out = append(out, people[i])
		}
	}
	return out, nil
}

// mayReadChains is MayRead's last step for one person's chains: none says
// no, and each must be listed and pass the sight with its head's default.
func mayReadChains(sight Sight, things map[string]home.Thing, chains [][]string) bool {
	if len(chains) == 0 {
		return false
	}
	for _, chain := range chains {
		if !Listed(things, chain) || !sight.Can(things[chain[0]].Open, chain...) {
			return false
		}
	}
	return true
}
