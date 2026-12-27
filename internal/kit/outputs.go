package kit

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// MayRead says whether the viewer behind sight may read output o for what
// was picked and for person (0 when it is not about one person). It is the
// platform's rule for every output, so a module never writes it again:
//
//   - nobody reads an output of a module that is switched off, and nothing
//     of the module is asked then;
//   - a parent may read every other output, and an output that is ParentsOnly
//     is for a parent alone;
//   - the output's Reveals names the chains of things the read is about,
//     and each must be a chain of things its module lists (home.Visibles,
//     and its own plain pages), each id's parent the next; another module's
//     things, its pages too, are not listed, and a module that is off
//     lists none;
//   - each chain is asked of sight with the open default of its first
//     thing (home.Thing.Open), and every one must pass.
//
// A Reveals that names no chain says no: an output is always about
// something. Anything it cannot check says no.
func MayRead(ctx context.Context, d home.Deps, sight Sight, o *home.Output, picked home.GoalPicked, person int64) (bool, error) {
	// Off is asked first, so nothing of a module that is off runs: not its
	// Reveals, not its things.
	on, err := moduleOn(ctx, d, o)
	if err != nil {
		return false, err
	}
	if !on {
		return false, nil
	}
	if sight.Parent() {
		return true, nil
	}
	if o.ParentsOnly || o.Reveals == nil {
		return false, nil
	}
	chains, err := o.Reveals(ctx, picked, person)
	if err != nil {
		return false, fmt.Errorf("kit: %s reveals: %w", o.Key, err)
	}
	if len(chains) == 0 {
		return false, nil
	}
	things, err := ThingsOf(ctx, d, o.Module)
	if err != nil {
		return false, err
	}
	for _, chain := range chains {
		if !Listed(things, chain) {
			return false, nil
		}
	}
	if err := sight.Prepare(chains...); err != nil {
		return false, err
	}
	for _, chain := range chains {
		if !sight.Can(things[chain[0]].Open, chain...) {
			return false, nil
		}
	}
	return true, nil
}

// moduleOn reads the switch of the module of output o, for the three reads
// of the rule (MayRead, MayReadEach, MayReadAll), so their error text is one.
// With no switch to read the module is on.
func moduleOn(ctx context.Context, d home.Deps, o *home.Output) (bool, error) {
	if d.Src == nil || d.Src.ModuleOn == nil {
		return true, nil
	}
	on, err := d.Src.ModuleOn(ctx, o.Module)
	if err != nil {
		return false, fmt.Errorf("kit: %s switch: %w", o.Key, err)
	}
	return on, nil
}

// ThingsOf is every thing module lists, by id: its own things and its
// plain pages (home.Sources.Pages), each with its own open default. A
// module that is off lists none, because its sources are gated.
func ThingsOf(ctx context.Context, d home.Deps, module string) (map[string]home.Thing, error) {
	out := map[string]home.Thing{}
	if d.Src == nil {
		return out, nil
	}
	for _, from := range d.Src.Visibles {
		if from.Module != module {
			continue
		}
		list, err := from.Source.Things(ctx)
		if err != nil {
			return nil, fmt.Errorf("kit: %s things: %w", module, err)
		}
		for _, t := range list {
			out[t.ID] = t
		}
	}
	if d.Src.Pages != nil {
		pages, err := d.Src.Pages(ctx, module)
		if err != nil {
			return nil, fmt.Errorf("kit: %s pages: %w", module, err)
		}
		for _, t := range pages {
			out[t.ID] = t
		}
	}
	return out, nil
}

// Listed says whether chain is a chain of things: not empty, every id
// listed, each one's parent the next and the last one's parent none.
func Listed(things map[string]home.Thing, chain []string) bool {
	if len(chain) == 0 {
		return false
	}
	for i, id := range chain {
		t, ok := things[id]
		if !ok {
			return false
		}
		next := ""
		if i+1 < len(chain) {
			next = chain[i+1]
		}
		if t.Parent != next {
			return false
		}
	}
	return true
}
