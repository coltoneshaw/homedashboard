package money_test

import (
	_ "embed"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// recordedMonth is a month as YNAB answered it, kept in testdata so the sync
// is tested against a recording and never needs a key.
//
//go:embed testdata/month.json
var recordedMonth string

// budgetState connects a parent to the recorded YNAB, lets it change, runs
// one sync and returns what Admin then says.
func budgetState(t *testing.T, secrets bool, change func(*fakeYNAB)) (wire.Integration, *fakeYNAB) {
	t.Helper()
	fake := &fakeYNAB{status: http.StatusOK, month: recordedMonth}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	opts := []apitest.Option{apitest.WithOutside("https://api.ynab.com", srv.URL), apitest.WithOutside("https://app.ynab.com", srv.URL)}
	if secrets {
		opts = append(opts, apitest.WithSecrets(map[string]map[string]string{
			money.Budget: {"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret},
		}))
	}
	env := moduletest.New(t, opts...)
	parent := env.AsParent(t)
	if secrets {
		apitest.Authorize(t, parent, money.Budget, "a-code")
		fake.set(change)
		env.Clock.Advance(2 * time.Hour)
		apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/budget/sync", nil)
	}
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
		if i.Key == money.Budget {
			return i, fake
		}
	}
	t.Fatal("the budget is not among the integrations")
	return wire.Integration{}, nil
}

func TestTheBudgetSaysNotConnectedYetWithoutItsKey(t *testing.T) {
	t.Parallel()
	got, fake := budgetState(t, false, nil)
	if got.State != "needs_setup" || len(got.MissingEnv) != 2 || fake.apiCalls != 0 {
		t.Fatalf("with no key: %+v, %d calls", got, fake.apiCalls)
	}
}

func TestTheBudgetSaysWhenYNABRefusesIt(t *testing.T) {
	t.Parallel()
	got, _ := budgetState(t, true, func(f *fakeYNAB) { f.status = http.StatusUnauthorized })
	if got.State != "failing" || got.Failure != "It answered and would not allow it. Check its token, and that it is switched on for this account." {
		t.Fatalf("after a 401: %+v", got)
	}
}

func TestTheBudgetSaysWhenThePermissionIsRevoked(t *testing.T) {
	t.Parallel()
	got, _ := budgetState(t, true, func(f *fakeYNAB) { f.revoked = true })
	if got.State != "failing" || got.Failure != "It needs connecting again." {
		t.Fatalf("after revoking: %+v", got)
	}
}

func TestTheBudgetSaysWhenYNABIsUnreachable(t *testing.T) {
	t.Parallel()
	got, _ := budgetState(t, true, func(f *fakeYNAB) { f.status = http.StatusServiceUnavailable })
	if got.State != "failing" || got.Failure != "It did not answer." || got.Failures != 1 {
		t.Fatalf("after a 503: %+v", got)
	}
}
