package goals_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A fresh seed fills every one of Goals' tables, and each of its lists
// answers a parent with rows, so no tile or page starts empty.
func TestTheSeedFillsEveryGoalsTable(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	for _, table := range []string{"goal_containers", "goal_series", "goals", "goal_people", "goal_tracks", "goal_steps", "goal_entries", "goal_revisions", "goal_skips", "goal_sources"} {
		if n := count(t, env, "SELECT count(*)::int FROM "+table); n == 0 {
			t.Errorf("%s is empty after a seed", table)
		}
	}
	skipped := count(t, env, "SELECT min(goal_id)::int FROM goal_skips")
	series := count(t, env, "SELECT min(series_id)::int FROM goal_sources JOIN goals ON goals.id = goal_id")
	parent := env.AsParent(t)
	for _, tc := range []struct{ path, list string }{
		{"/api/v1/goal-types", "types"},
		{"/api/v1/goals", "goals"},
		{"/api/v1/goal-entries", "entries"},
		{"/api/v1/goal-series?ids=" + strconv.Itoa(series), "goals"},
		{"/api/v1/goal-containers", "containers"},
		{"/api/v1/goal-skips?goalId=" + strconv.Itoa(skipped), "skips"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodGet, tc.path, nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			var rows []json.RawMessage
			if err := json.Unmarshal(apitest.Decode[map[string]json.RawMessage](t, resp)[tc.list], &rows); err != nil || len(rows) == 0 {
				t.Fatalf("%s answers no %s (%v)", tc.path, tc.list, err)
			}
		})
	}
}

// count reads one number from the test's database.
func count(t *testing.T, env *apitest.Env, query string) int {
	t.Helper()
	n, err := store.QueryOne(t.Context(), env.DB, "count rows", store.Value[int], query)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Over the seed, every roll-up's byGoal groups add up to its goalsOpen.
func TestTheSeedRollupGroupsAddUpToGoalsOpen(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	list := read[wire.GoalContainerList](t, env.AsParent(t), "/api/v1/goal-containers?state=all")
	if len(list.Containers) == 0 {
		t.Fatal("the seed has no containers")
	}
	for _, gc := range list.Containers {
		b := gc.Rollup.ByGoal
		if sum := b.Paused + b.Done + b.Over + b.Behind + b.Push + b.OnTrack + b.None; sum != gc.Rollup.GoalsOpen {
			t.Errorf("%s: groups %+v add up to %d, goalsOpen %d", gc.Name, b, sum, gc.Rollup.GoalsOpen)
		}
	}
}
