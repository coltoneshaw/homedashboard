package money_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	twoBudgets = `{"data":{"plans":[{"id":"family","name":"Family"},{"id":"work","name":"Work"}]}}`
	oneBudget  = `{"data":{"plans":[{"id":"family","name":"Family"}]}}`
)

// A connected account with several budgets and none picked is waiting for a
// parent, not failing: nothing is logged as an error or a warning, no notice
// is raised, no failure is counted, and Admin and the connection test say
// what to choose. A budget picked, the next read is a normal one, and a real
// failure after that is still loud.
func TestSeveralBudgetsAndNonePickedIsAStateNotAFailure(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		plans  string
		choice bool
	}{
		{"several budgets, none picked", twoBudgets, true},
		{"exactly one budget is picked by itself", oneBudget, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeYNAB{status: http.StatusOK, plans: tc.plans, month: `{"data":{"month":{"month":"2026-12-01","categories":[]}}}`}
			server := httptest.NewServer(fake)
			t.Cleanup(server.Close)
			env := moduletest.New(t, apitest.WithOutside("https://api.ynab.com", server.URL),
				apitest.WithOutside("https://app.ynab.com", server.URL),
				apitest.WithSecrets(map[string]map[string]string{ynab.Key: {"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret}}))
			parent := env.AsParent(t)
			apitest.Authorize(t, parent, ynab.Key, "a-code")

			got := ynabIntegration(t, env)
			if !tc.choice {
				if got.State != "connected" || got.Needs != nil {
					t.Fatalf("one budget: %+v", got)
				}
				return
			}
			if got.State != "needs_choice" || got.Needs == nil || got.Needs.Field != "budget" ||
				got.Needs.Message != "Pick which budget to use." || got.Failure != "" || got.Failures != 0 || got.FailureKind != "" {
				t.Fatalf("several budgets, none picked: %+v", got)
			}
			assertQuiet(t, env)
			// The test says the same.
			test := apitest.Decode[wire.IntegrationTest](t, apitest.Do(t, parent, http.MethodPost, "/api/v1/integrations/ynab/test", nil))
			if test.State != "needs_choice" || test.Needs == nil || test.Needs.Field != "budget" {
				t.Fatalf("the test: %+v", test)
			}
			assertQuiet(t, env)
			// The list to pick from is the existing one.
			choices := apitest.Decode[wire.IntegrationChoiceList](t, apitest.Do(t, parent, http.MethodGet,
				"/api/v1/integrations/ynab/fields/budget/choices", nil)).Choices
			if len(choices) != 2 || choices[0].Value != "family" {
				t.Fatalf("the budgets to pick from: %+v", choices)
			}
			// Picked, the next read is a normal one.
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/integrations/ynab",
				wire.IntegrationInput{Settings: map[string]string{"budget": "family"}}), http.StatusOK)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/integrations/ynab/sync", nil), http.StatusOK)
			if got := ynabIntegration(t, env); got.State != "connected" || got.Needs != nil {
				t.Fatalf("after picking: %+v", got)
			}
			// A real failure still fails loudly.
			fake.set(func(f *fakeYNAB) { f.status = http.StatusBadGateway })
			env.Clock.Advance(2 * time.Hour)
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/ynab/sync", nil), http.StatusBadGateway)
			failed := ynabIntegration(t, env)
			if failed.State != "failing" || failed.Failures != 1 || failed.FailureKind != "unreachable" || failed.Needs != nil {
				t.Fatalf("a real failure: %+v", failed)
			}
			failures := 0
			for _, n := range apitest.Decode[wire.NoticeList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/notices", nil)).Notices {
				if n.Type != "money.waiting" {
					failures++
				}
			}
			if failures != 1 {
				t.Fatalf("notices after a real failure: %d", failures)
			}
			if n := len(errorLines(t, env)); n == 0 {
				t.Fatal("a real failure left no error in the log")
			}
		})
	}
}

func ynabIntegration(t *testing.T, env *apitest.Env) wire.Integration {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
		if i.Key == ynab.Key {
			return i
		}
	}
	t.Fatal("the budget is not among the integrations")
	return wire.Integration{}
}

func errorLines(t *testing.T, env *apitest.Env) []wire.LogEntry {
	t.Helper()
	return apitest.Decode[wire.LogList](t, apitest.Do(t, env.AsParent(t), http.MethodGet,
		"/api/v1/logs?module=money&level=warn,error&limit=50", nil)).Entries
}

// assertQuiet is that nothing was logged as a warning or an error and no
// notice is up.
func assertQuiet(t *testing.T, env *apitest.Env) {
	t.Helper()
	if lines := errorLines(t, env); len(lines) != 0 {
		t.Fatalf("a choice to make was logged as a problem: %+v", lines)
	}
	if n := apitest.Decode[wire.NoticeList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/notices", nil)).Notices; len(n) != 0 {
		t.Fatalf("a choice to make raised a notice: %+v", n)
	}
}
