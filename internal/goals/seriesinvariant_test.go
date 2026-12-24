package goals_test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// seriesInTwoAreas lists every series whose goals stand in more than one
// container, read straight from the tables.
func seriesInTwoAreas(t *testing.T, db *store.DB) []int64 {
	t.Helper()
	ids, err := store.QueryAll(t.Context(), db, "series in two containers",
		func(r store.Row) (int64, error) {
			var id int64
			err := r.Scan(&id)
			return id, err
		}, `SELECT series_id FROM goals GROUP BY series_id HAVING count(DISTINCT container_id) > 1 ORDER BY series_id`)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// A series ends in one container whichever route sets a goal's container:
// the seed, create, a move of any goal of it, moves at once to different
// containers, and a create beside moves. There is no route that continues a
// goal ("do again") yet; a repeat made through the package's own writer is
// put in its series' container (TestTheSchemaRefusesASplitSeries).
func TestNoRouteLeavesASeriesInTwoAreas(t *testing.T) {
	t.Parallel()
	jan := dates.New(2027, 1, 1)

	t.Run("the seed", func(t *testing.T) {
		t.Parallel()
		w := seededWorld(t)
		if split := seriesInTwoAreas(t, w.db); len(split) != 0 {
			t.Errorf("the seed leaves series %v in two containers", split)
		}
	})

	// A series of three goals, in the first of four containers.
	build := func(t *testing.T) (*world, []goals.MadeGoal, []goals.ContainerRow) {
		t.Helper()
		w := newWorld(t, march10)
		areas := make([]goals.ContainerRow, 0, 4)
		for i := range 4 {
			areas = append(areas, goals.AContainer(t, w.db, goals.SortedAt(i+1)))
		}
		first := goals.AHabit(t, w.db, goals.PlacedIn(areas[0]), titled("One"))
		second := goals.AHabit(t, w.db, append(again(first, "repeat", jan), goals.PlacedIn(areas[1]), titled("Two"))...)
		third := goals.AHabit(t, w.db, append(again(second, "repeat", dates.New(2027, 2, 1)), goals.PlacedIn(areas[2]), titled("Three"))...)
		return w, []goals.MadeGoal{first, second, third}, areas
	}
	move := func(t *testing.T, c *apitest.Client, g goals.MadeGoal, to int64) {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID), wire.GoalChange{ContainerID: &to})
		apitest.WantStatus(t, resp, http.StatusOK)
	}

	t.Run("a move of each goal of the series", func(t *testing.T) {
		t.Parallel()
		w, series, areas := build(t)
		for i, g := range series {
			move(t, w.parent(t), g, areas[3-i%2].ID)
			if split := seriesInTwoAreas(t, w.db); len(split) != 0 {
				t.Fatalf("after moving goal %d, series %v stand in two containers", g.Goal.ID, split)
			}
		}
	})

	t.Run("a create into a container beside a move of another series", func(t *testing.T) {
		t.Parallel()
		w, series, areas := build(t)
		other := goals.AHabit(t, w.db, goals.PlacedIn(areas[0]), titled("Other"))
		body := aNewHabit(w, areas[3].ID)
		resp := apitest.Do(t, w.parent(t), http.MethodPost, "/api/v1/goals", body)
		apitest.WantStatus(t, resp, http.StatusOK)
		move(t, w.parent(t), other, areas[3].ID)
		move(t, w.parent(t), series[1], areas[3].ID)
		if split := seriesInTwoAreas(t, w.db); len(split) != 0 {
			t.Errorf("series %v stand in two containers", split)
		}
	})

	t.Run("moves of the same series at once", func(t *testing.T) {
		t.Parallel()
		w, series, areas := build(t)
		var wg sync.WaitGroup
		for round := range 3 {
			for i, g := range series {
				wg.Add(1)
				to := areas[(i+round)%len(areas)].ID
				go func() {
					defer wg.Done()
					resp := apitest.Do(t, w.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID),
						wire.GoalChange{ContainerID: &to})
					_ = resp.Body.Close()
				}()
			}
		}
		wg.Wait()
		if split := seriesInTwoAreas(t, w.db); len(split) != 0 {
			t.Errorf("after moves at once, series %v stand in two containers", split)
		}
	})
}
