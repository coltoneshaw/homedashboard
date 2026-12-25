package money_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/money"
	"github.com/coltoneshaw/homedashboard/internal/money/source"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A bill that waits for approval says it went up or down only when the payee
// repeats about a month apart and this one comes about a month after the last.
// The old amount goes to a parent alone, even to a reader given the ledger.
func TestABillThatChangedSaysSo(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// ago are the days before today of the payee's earlier payments, the
		// newest first, each -65.00; now is this one's amount in milli.
		ago    []int
		now    int64
		want   string
		wasOld int64
		// bare says this one has no category yet.
		bare bool
	}{
		{name: "no category wins over a changed bill, and no old amount is sent yet", ago: []int{30, 61}, now: -72_000, want: "uncategorized", bare: true},
		{name: "a monthly bill went up", ago: []int{30, 61}, now: -72_000, want: "amountChanged", wasOld: 6_500},
		{name: "a monthly bill went down", ago: []int{31, 60}, now: -50_000, want: "amountChanged", wasOld: 6_500},
		{name: "the same amount is only unapproved", ago: []int{30, 61}, now: -65_000, want: "unapproved"},
		{name: "one earlier payment is not a bill", ago: []int{30}, now: -72_000, want: "unapproved"},
		{name: "a shop every few days is not a bill", ago: []int{3, 7}, now: -72_000, want: "unapproved"},
		{name: "a gap too long is not a bill", ago: []int{30, 120}, now: -72_000, want: "unapproved"},
		{name: "none earlier", ago: nil, now: -72_000, want: "unapproved"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			ctx := context.WithoutCancel(t.Context())
			today := dates.Of(apitest.Now)
			if err := money.SaveAccount(ctx, env.DB, &money.Account{Ref: "a-check", Name: "Checking", Kind: source.AccountChecking, OnBudget: true}); err != nil {
				t.Fatal(err)
			}
			category := "c-home"
			save := func(ref string, on dates.Date, milli int64, approved bool) {
				tr := money.Transaction{
					Ref: ref, AccountRef: "a-check", On: on, AmountMilli: milli, PayeeRef: "p-power", PayeeName: "Power",
					CategoryRef: category, Cleared: source.IsCleared, Approved: approved,
				}
				if err := money.SaveTransaction(ctx, env.DB, &tr); err != nil {
					t.Fatal(err)
				}
			}
			for i, ago := range tc.ago {
				save("t-before-"+string(rune('a'+i)), today.AddDays(-ago), -65_000, true)
			}
			if tc.bare {
				category = ""
			}
			save("t-now", today, tc.now, false)
			if err := money.SaveRead(ctx, env.DB, "transactions", "ynab", "family"); err != nil {
				t.Fatal(err)
			}
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/money.ledger", wire.VisibilityInput{Audience: "everyone"}), http.StatusOK)
			for _, reader := range []string{"a parent", "Fi", "the wall"} {
				raw, review := decodeRaw[wire.MoneyReview](t, apitest.Do(t, readerOf(t, env, reader), http.MethodGet, "/api/v1/money/review", nil))
				if review.Items == nil || len(*review.Items) != 1 || (*review.Items)[0].Reason != tc.want {
					t.Fatalf("%s: %s", reader, raw)
				}
				item := (*review.Items)[0]
				if reader != "a parent" {
					if strings.Contains(raw, "previousAmountCents") || strings.Contains(raw, "amountCents") {
						t.Fatalf("%s is sent an amount: %s", reader, raw)
					}
					continue
				}
				if tc.wasOld == 0 && item.PreviousAmountCents != nil {
					t.Fatalf("a previous amount where none changed: %s", raw)
				}
				if tc.wasOld != 0 && (item.PreviousAmountCents == nil || *item.PreviousAmountCents != tc.wasOld) {
					t.Fatalf("the previous amount: %s", raw)
				}
			}
		})
	}
}
