package goals

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// Things lists everything in Goals a parent can show or hide (home.Visibles):
// all of Goals, then each container in tree order followed by the series of
// goals in it, then what is under it. Put-away containers and archived goals
// are listed too, so their rules are kept for when they come back. It takes
// no viewer: it is the parents' list for Admin, Visibility.
//
// Every thing is open: nothing in Goals is the parents' alone until the
// person who makes it says so with a rule. There is no rule by type, module
// or unit.
func (s *Service) Things(ctx context.Context) ([]home.Thing, error) {
	rows, err := listContainers(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("goals: things: %w", err)
	}
	links, err := listGoalLinks(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("goals: things: %w", err)
	}
	tree := newContainerTree(rows)
	places := seriesOf(links)

	// Each series once, named by its newest goal and placed in its container.
	// links come in id order, so a later goal of a series replaces an earlier
	// one. Every goal of a series stands in the series' container (the schema
	// holds it), so the newest goal's is the series' own.
	newest := map[int64]goalLink{}
	var order []int64
	for _, l := range links {
		id := places[l.ID].SeriesID
		if _, ok := newest[id]; !ok {
			order = append(order, id)
		}
		newest[id] = l
	}
	inContainer := map[int64][]int64{}
	for _, id := range order {
		c := newest[id].ContainerID
		inContainer[c] = append(inContainer[c], id)
	}

	out := []home.Thing{{ID: everythingThing, Name: "Goals", Open: true}}
	ordered := tree.Ordered()
	for i := range ordered {
		c := &ordered[i]
		parent := everythingThing
		if p := tree.parentOf(*c); p != 0 {
			parent = containerThing(p)
		}
		out = append(out, home.Thing{ID: containerThing(c.ID), Name: c.Name, Parent: parent, Open: true})
		for _, id := range inContainer[c.ID] {
			out = append(out, home.Thing{ID: goalThing(id), Name: newest[id].Title, Parent: containerThing(c.ID), Open: true})
		}
	}
	return out, nil
}
