package money_test

import (
	"io"
	"net/http"
	"reflect"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// budgetRow is one category of one month as a sync would have kept it.
type budgetRow struct {
	ref, name, month, targetKind string
	hidden                       bool
	spent, balance, target       int64
}

func keepRows(t *testing.T, env *apitest.Env, rows ...budgetRow) {
	t.Helper()
	for i, r := range rows {
		err := store.Exec(t.Context(), env.DB, "keep a budget row", `
			INSERT INTO money_categories (outside_ref, month, group_ref, group_name, name, hidden, budgeted_milli,
			  spent_milli, balance_milli, target_kind, target_milli, target_percent, sort_order, created_at, updated_at)
			VALUES ($1, $2, 'g1', 'Home', $3, $4, 0, $5, $6, $7, $8, 0, $9, $10, $10)`,
			r.ref, r.month, r.name, r.hidden, r.spent, r.balance, r.targetKind, r.target, i, apitest.Now)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func readCategory(t *testing.T, c *apitest.Client, ref string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodGet, "/api/v1/money/categories/"+ref, nil)
}

// A parent reads one category's money: what is left, carried over money
// included, and what its share is worked out from; a pot what it holds and
// aims for. One the budget hides or does not have is not found.
func TestAParentReadsOneCategory(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	keepRows(t, env,
		// Spent 150.00 this month with 80.00 still in it, some carried over.
		budgetRow{ref: "kitchen", name: "Kitchen", month: "2026-12-01", spent: 150000, balance: 80000},
		budgetRow{ref: "over", name: "Over", month: "2026-12-01", spent: 50000, balance: -20000},
		budgetRow{ref: "trip", name: "Trip fund", month: "2026-12-01", targetKind: "balance", balance: 120000, target: 600000},
		budgetRow{ref: "tucked", name: "Tucked", month: "2026-12-01", hidden: true, balance: 1000},
		budgetRow{ref: "old", name: "Old", month: "2026-11-01", balance: 1000},
	)
	parent := env.AsPerson(t, env.Person(t, "Alex").ID)
	ptr := func(v int64) *int64 { return &v }
	for _, tc := range []struct {
		ref  string
		want wire.MoneyCategoryMoney
	}{
		{"kitchen", wire.MoneyCategoryMoney{
			ID: "money.category.kitchen", Name: "Kitchen", Kind: "limit", LeftCents: 8000,
			MoneyAmounts: wire.MoneyAmounts{SpentCents: ptr(15000), LimitCents: ptr(23000)},
		}},
		{"over", wire.MoneyCategoryMoney{
			ID: "money.category.over", Name: "Over", Kind: "limit", LeftCents: -2000,
			MoneyAmounts: wire.MoneyAmounts{SpentCents: ptr(5000), LimitCents: ptr(3000)},
		}},
		{"trip", wire.MoneyCategoryMoney{
			ID: "money.category.trip", Name: "Trip fund", Kind: "pot", LeftCents: 12000,
			MoneyAmounts: wire.MoneyAmounts{SavedCents: ptr(12000), TargetCents: ptr(60000)},
		}},
	} {
		t.Run(tc.ref, func(t *testing.T) {
			t.Parallel()
			resp := readCategory(t, parent, tc.ref)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := apitest.Decode[wire.MoneyCategoryMoney](t, resp); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
	for _, ref := range []string{"tucked", "old", "never"} {
		apitest.WantProblem(t, readCategory(t, parent, ref), http.StatusNotFound)
	}
}

// The first hours of a month, before a sync has kept it, read the month
// before: a category is not gone because the new month is not read yet.
func TestANewMonthNotYetReadIsTheMonthBefore(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	keepRows(t, env, budgetRow{ref: "kitchen", name: "Kitchen", month: "2026-11-01", spent: 1000, balance: 2000},
		budgetRow{ref: "ahead", name: "Ahead", month: "2027-01-01", balance: 2000})
	parent := env.AsService(t, auth.ScopeAdmin)
	resp := readCategory(t, parent, "kitchen")
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.MoneyCategoryMoney](t, resp); got.LeftCents != 200 {
		t.Fatalf("November's kitchen: %+v", got)
	}
	apitest.WantProblem(t, readCategory(t, parent, "ahead"), http.StatusNotFound)
}

// Anyone who is not a parent is refused before a category is looked for,
// in the same words for one that is there and one that never was: no
// amount, no name, and nothing that says which is real.
func TestOneCategoryIsRefusedToAnyoneButAParent(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	keepRows(t, env, budgetRow{ref: "kitchen", name: "Kitchen", month: "2026-12-01", spent: 150000, balance: 80000})
	// Make Kitchen for everyone, so the rule refusing it is amounts alone.
	apitest.WantStatus(t, apitest.Do(t, env.AsPerson(t, env.Person(t, "Alex").ID), http.MethodPut,
		"/api/v1/visibility/money.category.kitchen", wire.VisibilityInput{Audience: "everyone"}), http.StatusOK)
	for _, tc := range []struct {
		name string
		as   *apitest.Client
	}{
		{"kid", env.AsPerson(t, env.Person(t, "Fi").ID)},
		{"other kid", env.AsPerson(t, env.Person(t, "Wren").ID)},
		{"bare wall", env.AsDevice(t)},
		{"read token", env.AsService(t, auth.ScopeRead)},
		{"write token", env.AsService(t, auth.ScopeWrite)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			body := func(ref string) string {
				resp := readCategory(t, tc.as, ref)
				defer resp.Body.Close()
				if resp.StatusCode != http.StatusForbidden {
					t.Fatalf("%s: status %d", ref, resp.StatusCode)
				}
				raw, err := io.ReadAll(resp.Body)
				if err != nil {
					t.Fatal(err)
				}
				return string(raw)
			}
			known, made := body("kitchen"), body("nothere")
			if known != made {
				t.Fatalf("a real and a made-up category are told apart:\n%s\n%s", known, made)
			}
			for _, leak := range []string{"Kitchen", "15000", "8000", "23000"} {
				if apitest.HoldsValue(known, leak) {
					t.Fatalf("%q in %s", leak, known)
				}
			}
		})
	}
}
