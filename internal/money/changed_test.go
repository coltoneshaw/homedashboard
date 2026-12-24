package money_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/apitest/listen"
	"github.com/coltoneshaw/homedashboard/internal/money/ynab"
)

// The module is told when the budget's connection is made and when it is
// taken away, once each; another module is not.
func TestMoneyIsToldWhenTheBudgetConnectsAndDisconnects(t *testing.T) {
	t.Parallel()
	env := connectedBudget(t)
	mine, other := &listen.Listener{}, &listen.Listener{}
	env.Watch("money", mine)
	env.Watch("chores", other)
	alex := env.AsParent(t)

	if to := apitest.Authorize(t, alex, ynab.Key, "a-code"); to != apitest.PublicURL+"/admin/integrations?connect=done&integration=ynab" {
		t.Fatalf("sent on to %q", to)
	}
	if got := mine.Heard(); !slices.Equal(got, []string{ynab.Key}) {
		t.Fatalf("after connecting the module was told %v", got)
	}
	gone := apitest.Do(t, env.AsParent(t), http.MethodDelete, fmt.Sprintf("/api/v1/integrations/ynab/accounts/%d", alex.PersonID), nil)
	apitest.WantStatus(t, gone, http.StatusOK)
	if got := mine.Heard(); !slices.Equal(got, []string{ynab.Key, ynab.Key}) {
		t.Fatalf("after disconnecting the module was told %v", got)
	}
	if got := other.Heard(); len(got) != 0 {
		t.Errorf("a module that does not declare it was told %v", got)
	}
}
