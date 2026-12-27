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

// ReadAsk is one read MayReadAll is asked about: an output, what was
// picked and for whom (0 when it is not about one person).
type ReadAsk struct {
	Output *home.Output
	Picked home.GoalPicked
	Person int64
}

// MayReadAll is MayRead asked for each of asks at once, of any outputs: it
// answers, in the order given, whether the viewer behind sight may read
// each. It is the same rule, read in a batch: each module's switch once,
// each module's things once (ThingsOf) and the sight's rules once
// (Prepare) for every ask's chains. A test holds it equal to MayRead.
func MayReadAll(ctx context.Context, d home.Deps, sight Sight, asks []ReadAsk) ([]bool, error) {
	out := make([]bool, len(asks))
	on := map[string]bool{}
	for _, a := range asks {
		m := a.Output.Module
		if _, asked := on[m]; asked {
			continue
		}
		on[m] = true
		if d.Src != nil && d.Src.ModuleOn != nil {
			yes, err := d.Src.ModuleOn(ctx, m)
			if err != nil {
				return nil, fmt.Errorf("kit: %s switch: %w", a.Output.Key, err)
			}
			on[m] = yes
		}
	}
	if sight.Parent() {
		for i, a := range asks {
			out[i] = on[a.Output.Module]
		}
		return out, nil
	}
	each := make([][][]string, len(asks))
	things := map[string]map[string]home.Thing{}
	var all [][]string
	for i, a := range asks {
		o := a.Output
		if !on[o.Module] || o.ParentsOnly || o.Reveals == nil {
			continue
		}
		chains, err := o.Reveals(ctx, a.Picked, a.Person)
		if err != nil {
			return nil, fmt.Errorf("kit: %s reveals: %w", o.Key, err)
		}
		each[i] = chains
		all = append(all, chains...)
		if _, read := things[o.Module]; !read && len(chains) > 0 {
			if things[o.Module], err = ThingsOf(ctx, d, o.Module); err != nil {
				return nil, err
			}
		}
	}
	if len(all) == 0 {
		return out, nil
	}
	if err := sight.Prepare(all...); err != nil {
		return nil, err
	}
	for i, chains := range each {
		out[i] = len(chains) > 0 && mayReadChains(sight, things[asks[i].Output.Module], chains)
	}
	return out, nil
}
