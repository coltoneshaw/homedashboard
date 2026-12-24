package goals_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A goal and its repeat in two containers, one of them the parents': the
// goal a reader may see names the other, by id or title, to a parent only.
func TestANeighborTheReaderCannotSeeIsNotNamed(t *testing.T) {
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
	for _, hidden := range []string{"before", "after"} {
		for _, r := range readers {
			t.Run(hidden+" hidden, "+r.name, func(t *testing.T) {
				t.Parallel()
				w := newWorld(t, march10)
				jan := dates.New(2027, 1, 1)
				shown, kept := goals.AContainer(t, w.db), goals.AContainer(t, w.db)
				firstIn, repeatIn := kept, shown
				if hidden == "after" {
					firstIn, repeatIn = shown, kept
				}
				first := goals.AHabit(t, w.db, goals.PlacedIn(firstIn), titled("The secret first"),
					goals.StartingOn(dates.New(2026, 10, 5)), goals.ClosedOn(jan, "reached"))
				repeat := goals.AHabit(t, w.db, append(again(first, "repeat", jan), goals.PlacedIn(repeatIn), titled("The secret repeat"))...)
				w.forParents(t, goals.ContainerThing(kept.ID))
				seen := repeat
				if hidden == "after" {
					seen = first
				}
				c := r.client(w, t)

				detail := read[wire.GoalDetail](t, c, fmt.Sprintf("/api/v1/goals/%d", seen.Goal.ID))
				named := detail.Before != nil || detail.After != nil || detail.ContinuesGoalID != nil || detail.ContinuedByGoalID != nil
				if named != r.parent {
					t.Errorf("the detail names its neighbor: %v, want %v (before %+v, after %+v, continues %v, continued by %v)",
						named, r.parent, detail.Before, detail.After, detail.ContinuesGoalID, detail.ContinuedByGoalID)
				}
				query := "/api/v1/goals"
				if hidden == "after" {
					query += "?state=closed" // the first goal is the closed one
				}
				list := read[wire.GoalList](t, c, query).Goals
				i := slices.IndexFunc(list, func(g wire.Goal) bool { return g.ID == seen.Goal.ID })
				if i < 0 {
					t.Fatal("the goal the reader may see is not listed")
				}
				if named := list[i].ContinuesGoalID != nil || list[i].ContinuedByGoalID != nil; named != r.parent {
					t.Errorf("the list names its neighbor: %v, want %v", named, r.parent)
				}
			})
		}
	}
}
