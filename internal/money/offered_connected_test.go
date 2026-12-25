package money_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Money's two goal types are offered to a parent only while the budget is
// connected, and to nobody else at all.
func TestMoneyGoalTypesAreOfferedOnlyWhileTheBudgetIsConnected(t *testing.T) {
	t.Parallel()
	keysFor := func(t *testing.T, c *apitest.Client) []string {
		t.Helper()
		var keys []string
		for _, typ := range apitest.Decode[wire.GoalTypeList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/goal-types", nil)).Types {
			if typ.Module == "money" {
				keys = append(keys, typ.Key)
			}
		}
		return keys
	}
	for _, tc := range []struct {
		name      string
		connected bool
		want      []string
	}{
		{name: "not connected", connected: false},
		{name: "connected", connected: true, want: []string{"money.balance", "money.spending"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeYNAB{status: http.StatusOK, plans: oneBudget, month: `{"data":{"month":{"month":"2026-12-01","categories":[]}}}`}
			server := httptest.NewServer(fake)
			t.Cleanup(server.Close)
			env := moduletest.New(t, apitest.WithOutside("https://api.ynab.com", server.URL),
				apitest.WithOutside("https://app.ynab.com", server.URL),
				apitest.WithSecrets(map[string]map[string]string{ynab.Key: {"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret}}))
			parent := env.AsParent(t)
			if tc.connected {
				apitest.Authorize(t, parent, ynab.Key, "a-code")
				if got := ynabIntegration(t, env); got.State != "connected" {
					t.Fatalf("the budget is %q, want connected", got.State)
				}
			}
			if got := keysFor(t, parent); !slices.Equal(got, tc.want) {
				t.Errorf("a parent is offered %v, want %v", got, tc.want)
			}
			if got := keysFor(t, env.AsPerson(t, env.Person(t, "Fi").ID)); got != nil {
				t.Errorf("a kid is offered %v, want none", got)
			}
			if got := keysFor(t, env.AsDevice(t)); got != nil {
				t.Errorf("the wall is offered %v, want none", got)
			}
		})
	}
}
