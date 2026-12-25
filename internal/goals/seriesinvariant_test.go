package goals_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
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

// seriesRowsApart lists every goal whose container is not its series row's
// own: the half of a move that a broken one would leave behind.
func seriesRowsApart(t *testing.T, db *store.DB) []int64 {
	t.Helper()
	ids, err := store.QueryAll(t.Context(), db, "goals apart from their series row",
		func(r store.Row) (int64, error) {
			var id int64
			err := r.Scan(&id)
			return id, err
		}, `SELECT g.id FROM goals g JOIN goal_series s ON s.id = g.series_id
		WHERE g.container_id <> s.container_id ORDER BY g.id`)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// wantOneArea fails when a series stands in two containers, or a goal stands
// in a different container from its series row.
func wantOneArea(t *testing.T, db *store.DB, when string) {
	t.Helper()
	if split := seriesInTwoAreas(t, db); len(split) != 0 {
		t.Errorf("%s, series %v stand in two containers", when, split)
	}
	if apart := seriesRowsApart(t, db); len(apart) != 0 {
		t.Errorf("%s, goals %v stand apart from their series row's container", when, apart)
	}
}

// What each Goals write does to a goal's container. A route that sets one
// names the scenario of TestNoRouteLeavesASeriesInTwoAreas that drives it;
// every other says why it leaves it. A write route that is not here fails
// TestEveryGoalsWriteRouteIsClassified: its author classifies it, and a route
// that continues a goal ("do again") has to name a scenario that checks the
// repeat is made in its series' container.
var containerOfWrites = map[string]struct{ drivenBy, leaves string }{
	"create-goal":             {drivenBy: scenarioCreate},
	"change-goal":             {drivenBy: scenarioMove},
	"delete-goal":             {leaves: "removes a goal; its series row goes only when no goal is left"},
	"set-goal-step":           {leaves: "ticks a step"},
	"log-goal-entry":          {leaves: "adds an entry"},
	"void-goal-entry":         {leaves: "voids an entry"},
	"create-goal-skip":        {leaves: "adds a skip"},
	"delete-goal-skip":        {leaves: "takes a skip back"},
	"create-goal-container":   {leaves: "makes a container with no goal in it"},
	"update-goal-container":   {leaves: "changes the container's own words and place"},
	"put-away-goal-container": {leaves: "puts a container away; no goal changes container"},
	"restore-goal-container":  {leaves: "brings a container back; no goal changes container"},
	"check-goal-type":         {leaves: "asks a module about a pick; writes nothing"},
}

const (
	scenarioCreate = "a create into a container beside a move of another series"
	scenarioMove   = "a move of each goal of the series"
)

// goalsWrites is every operation that is not a read, under the paths Goals
// owns, as the server's own document lists them.
func goalsWrites(t *testing.T, c *apitest.Client) []string {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/openapi.json", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	doc := apitest.Decode[struct {
		Paths map[string]map[string]struct {
			OperationID string `json:"operationId"`
		} `json:"paths"`
	}](t, resp)
	var out []string
	for path, ops := range doc.Paths {
		if path != "/goals" && !strings.HasPrefix(path, "/goals/") && !strings.HasPrefix(path, "/goal-") {
			continue
		}
		for method, op := range ops {
			if strings.EqualFold(method, http.MethodGet) {
				continue
			}
			out = append(out, op.OperationID)
		}
	}
	slices.Sort(out)
	return out
}

func TestEveryGoalsWriteRouteIsClassified(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	writes := goalsWrites(t, w.parent(t))
	if len(writes) < 10 {
		t.Fatalf("found only %v: the walk of the routes is broken", writes)
	}
	for _, id := range writes {
		row, ok := containerOfWrites[id]
		switch {
		case !ok:
			t.Errorf("%s is a Goals write with no row in containerOfWrites: say what it does to a goal's container", id)
		case row.drivenBy == "" && row.leaves == "":
			t.Errorf("%s has a row that says nothing", id)
		}
	}
	for id := range containerOfWrites {
		if !slices.Contains(writes, id) {
			t.Errorf("%s is in containerOfWrites but is no route: take the row out", id)
		}
	}
}

// A series ends in one container whichever route sets a goal's container:
// the seed, create, a move of any goal of it, moves at once to different
// containers, and a create beside moves. There is no route that continues a
// goal ("do again") yet; a repeat made through the package's own writer is
// put in its series' container (TestTheSchemaRefusesASplitSeries).
func TestNoRouteLeavesASeriesInTwoAreas(t *testing.T) {
	t.Parallel()
	jan := dates.New(2027, 1, 1)

	// The scenarios that set a container, which containerOfWrites names; each
	// says it ran, and the end of the test holds the table to that.
	var mu sync.Mutex
	drove := map[string]bool{}
	ran := func(name string) { mu.Lock(); drove[name] = true; mu.Unlock() }
	t.Cleanup(func() {
		for id, row := range containerOfWrites {
			if row.drivenBy != "" && !drove[row.drivenBy] {
				t.Errorf("%s names the scenario %q, which did not run", id, row.drivenBy)
			}
		}
	})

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

	t.Run(scenarioMove, func(t *testing.T) {
		t.Parallel()
		defer ran(scenarioMove)
		w, series, areas := build(t)
		for i, g := range series {
			move(t, w.parent(t), g, areas[3-i%2].ID)
			wantOneArea(t, w.db, fmt.Sprintf("after moving goal %d", g.Goal.ID))
		}
	})

	t.Run(scenarioCreate, func(t *testing.T) {
		t.Parallel()
		defer ran(scenarioCreate)
		w, series, areas := build(t)
		other := goals.AHabit(t, w.db, goals.PlacedIn(areas[0]), titled("Other"))
		body := aNewHabit(w, areas[3].ID)
		resp := apitest.Do(t, w.parent(t), http.MethodPost, "/api/v1/goals", body)
		apitest.WantStatus(t, resp, http.StatusOK)
		move(t, w.parent(t), other, areas[3].ID)
		move(t, w.parent(t), series[1], areas[3].ID)
		wantOneArea(t, w.db, "after a create beside moves")
	})

	t.Run("moves of the same series at once", func(t *testing.T) {
		t.Parallel()
		w, series, areas := build(t)
		// The goroutines never touch t: each keeps what it saw, and the test
		// reads it after they are done. One client is made first, and only
		// read from them.
		c := w.parent(t)
		type result struct {
			status int
			err    error
		}
		var wg sync.WaitGroup
		results := make([]result, 9)
		for round := range 3 {
			for i, g := range series {
				to := areas[(i+round)%len(areas)].ID
				wg.Go(func() {
					status, err := patchContainer(t.Context(), w.env.URL, c, g.Goal.ID, to)
					results[round*3+i] = result{status, err}
				})
			}
		}
		wg.Wait()
		for i, r := range results {
			// A move is made, or it is refused cleanly; never a 500.
			if r.err != nil || r.status >= http.StatusInternalServerError {
				t.Errorf("move %d: status %d, err %v", i, r.status, r.err)
			}
		}
		wantOneArea(t, w.db, "after moves at once")
	})
}

// patchContainer moves a goal over HTTP without a *testing.T, so a goroutine
// may call it.
func patchContainer(ctx context.Context, base string, c *apitest.Client, goalID, to int64) (int, error) {
	body, err := json.Marshal(wire.GoalChange{ContainerID: &to})
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, fmt.Sprintf("%s/api/v1/goals/%d", base, goalID), bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.Sign(req)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	return resp.StatusCode, nil
}
