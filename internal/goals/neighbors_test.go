package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A goal and its repeat stand in one container, so a reader who may see one
// may see the other: both are named when the container is open to the
// reader, and neither is sent, by either id, when it is not.
func TestASeriesIsSeenWholeOrNotAtAll(t *testing.T) {
	t.Parallel()
	readers := []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		parent bool
	}{
		{"a parent", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) }, true},
		{"Fi, a kid", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, false},
		{"Wren, a kid", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.wren.ID) }, false},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.wall(t) }, false},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, false},
	}
	for _, forParents := range []bool{false, true} {
		for _, r := range readers {
			t.Run(fmt.Sprintf("for the parents %v, %s", forParents, r.name), func(t *testing.T) {
				t.Parallel()
				w := newWorld(t, march10)
				jan := dates.New(2027, 1, 1)
				c := goals.AContainer(t, w.db)
				first := goals.AHabit(t, w.db, goals.PlacedIn(c), titled("The first"),
					goals.StartingOn(dates.New(2026, 10, 5)), goals.ClosedOn(jan, "reached"))
				// A repeat made in another container stands in the series'.
				other := goals.AContainer(t, w.db)
				repeat := goals.AHabit(t, w.db, append(again(first, "repeat", jan), goals.PlacedIn(other), titled("The repeat"))...)
				if forParents {
					w.forParents(t, goals.ContainerThing(c.ID))
				}
				client := r.client(w, t)
				seen := r.parent || !forParents

				for _, g := range []goals.MadeGoal{first, repeat} {
					path := fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID)
					if !seen {
						apitest.WantStatus(t, apitest.Do(t, client, http.MethodGet, path, nil), http.StatusNotFound)
						continue
					}
					detail := read[wire.GoalDetail](t, client, path)
					if detail.ContainerID != c.ID {
						t.Errorf("goal %d stands in container %d, want its series' %d", g.Goal.ID, detail.ContainerID, c.ID)
					}
					if g.Goal.ID == first.Goal.ID && (detail.After == nil || detail.After.ID != repeat.Goal.ID) {
						t.Errorf("the first goal's after is %+v, want the repeat", detail.After)
					}
					if g.Goal.ID == repeat.Goal.ID && (detail.Before == nil || detail.Before.ID != first.Goal.ID) {
						t.Errorf("the repeat's before is %+v, want the first goal", detail.Before)
					}
				}
				list := read[wire.GoalList](t, client, "/api/v1/goals").Goals
				got := slices.ContainsFunc(list, func(g wire.Goal) bool { return g.ID == repeat.Goal.ID })
				if got != seen {
					t.Errorf("the repeat is listed: %v, want %v", got, seen)
				}
			})
		}
	}
}
