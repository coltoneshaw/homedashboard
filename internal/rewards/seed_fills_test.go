package rewards_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// A fresh seed fills every one of Rewards' tables, and each of its lists
// answers a parent with rows, so no tile or page starts empty.
func TestTheSeedFillsEveryRewardsTable(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	for _, table := range []string{"rewards", "reward_redemptions", "star_rules", "star_bank", "star_ledger"} {
		if n := count(t, env, "SELECT count(*)::int FROM "+table); n == 0 {
			t.Errorf("%s is empty after a seed", table)
		}
	}
	parent := env.AsParent(t)
	for _, tc := range []struct{ path, list string }{
		{"/api/v1/rewards", "rewards"},
		{"/api/v1/rewards/redemptions", "redemptions"},
		{"/api/v1/stars/ledger", "entries"},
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
