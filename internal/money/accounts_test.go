package money_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The accounts are closed until a parent opens them. A parent is sent the
// balance, in cents; nobody else holds an amount, and a closed account is
// never sent.
func TestAccountsAreSentToWhoMaySeeThem(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	ctx := context.WithoutCancel(t.Context())
	for _, a := range []money.Account{
		{Ref: "a-check", Name: "Checking", Kind: source.AccountChecking, OnBudget: true, BalanceMilli: 1_234_560},
		{Ref: "a-card", Name: "Card", Kind: source.AccountCreditCard, OnBudget: true, BalanceMilli: -200_000},
		{Ref: "a-old", Name: "Old", Kind: source.AccountSavings, Closed: true},
	} {
		if err := money.SaveAccount(ctx, env.DB, &a); err != nil {
			t.Fatal(err)
		}
	}
	parent, wall := env.AsParent(t), env.AsDevice(t)
	kid := env.AsPerson(t, env.Person(t, "Fi").ID)
	read := func(c *apitest.Client) (wire.MoneyAccounts, string) {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/money/accounts", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		var out wire.MoneyAccounts
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatal(err)
		}
		return out, string(raw)
	}

	got, _ := read(parent)
	if len(got.Accounts) != 2 || got.Accounts[0].BalanceCents == nil || *got.Accounts[1].BalanceCents != 123_456 || !got.Accounts[0].IsOwed {
		t.Fatalf("parent is sent %+v", got)
	}
	for who, c := range map[string]*apitest.Client{"wall": wall, "child": kid} {
		got, raw := read(c)
		if len(got.Accounts) != 0 || !got.IsMoreForParents {
			t.Fatalf("%s is sent %+v with no rule", who, got)
		}
		if strings.Contains(raw, "alanceCents") {
			t.Fatalf("%s is sent an amount: %s", who, raw)
		}
	}

	in := wire.VisibilityInput{Audience: "everyone"}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/money.accounts", in), http.StatusOK)
	for who, c := range map[string]*apitest.Client{"wall": wall, "child": kid} {
		got, raw := read(c)
		if len(got.Accounts) != 2 || got.IsMoreForParents || got.Accounts[1].Name != "Checking" {
			t.Fatalf("%s is sent %+v when opened", who, got)
		}
		if strings.Contains(raw, "alanceCents") {
			t.Fatalf("%s is sent an amount once opened: %s", who, raw)
		}
	}
}
