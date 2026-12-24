package money_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// states is what the wall reads about each connection, by key.
func states(t *testing.T, env *apitest.Env) map[string]wire.ConnectionState {
	t.Helper()
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/integrations/states", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	out := map[string]wire.ConnectionState{}
	for _, s := range apitest.Decode[wire.ConnectionStateList](t, resp).States {
		out[s.Key] = s
	}
	return out
}

func budgetMonths(t *testing.T, env *apitest.Env) int {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/money/budget", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return len(apitest.Decode[wire.MoneyBudget](t, resp).Categories)
}

func TestASeededBudgetIsMarkedSampleUntilARealOneIsConnected(t *testing.T) {
	t.Parallel()
	fake := &fakeYNAB{status: http.StatusOK, month: recordedMonth}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	env := moduletest.New(t,
		apitest.WithOutside("https://api.ynab.com", srv.URL), apitest.WithOutside("https://app.ynab.com", srv.URL),
		apitest.WithSecrets(map[string]map[string]string{ynab.Key: {"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret}}))
	env.Seeded(t)

	// Seeded and nothing connected: the sample rows are there and marked.
	if s := states(t, env)[ynab.Key]; s.State != "needs_connecting" || !s.Sample {
		t.Fatalf("seeded, not connected: %+v", s)
	}
	if budgetMonths(t, env) == 0 {
		t.Fatal("the seeded budget is not served")
	}

	// A real account is connected and read: the sample is gone, and so is its mark.
	apitest.Authorize(t, env.AsParent(t), ynab.Key, "a-code")
	env.Clock.Advance(2 * time.Hour)
	apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+ynab.Key+"/sync", nil)
	if s := states(t, env)[ynab.Key]; s.Sample {
		t.Fatalf("connected: still marked sample: %+v", s)
	}
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/money/budget", nil)
	for _, c := range apitest.Decode[wire.MoneyBudget](t, resp).Categories {
		if c.Name == "Fuel" || c.Name == "Fun" || c.Name == "Pocket money" || c.Name == "Emergency fund" {
			t.Fatalf("a sample category is still there next to the real ones: %s", c.Name)
		}
	}
	// What the seed said came in goes with it: the real budget has no
	// month five months back.
	back := dates.Of(apitest.Now).MonthStart().AddMonths(-5)
	if in, ok, err := money.IncomeOf(context.WithoutCancel(t.Context()), env.DB, back); err != nil || ok {
		t.Fatalf("seeded income is still there: %d, %v, %v", in, ok, err)
	}
}

func TestABudgetThatWasNeverSeededIsNotSample(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	if s := states(t, env)[ynab.Key]; s.Sample {
		t.Fatalf("never seeded: %+v", s)
	}
}
