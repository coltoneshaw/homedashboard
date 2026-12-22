package store_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// foundationApply writes one ledger entry in a transaction of its own.
func foundationApply(ctx context.Context, db *store.DB, e store.StarEntry) (store.StarEntry, error) {
	var out store.StarEntry
	err := db.InTx(ctx, func(tx store.Tx) error {
		var err error
		out, err = db.StarsApplyTx(ctx, tx, e)
		return err
	})
	return out, err
}

func TestStarLedgerEarnUndoAndTheBank(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(foundationAt)
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()
	fi := foundationPerson(t, db, "Fi", "kid", 1)

	earn, err := foundationApply(ctx, db, store.StarEntry{
		Kind: "earn", Amount: 3, PersonID: &fi.ID, Source: "chore", SourceRef: "7-1-2026-12-14", Note: "Clean my room",
	})
	if err != nil {
		t.Fatal(err)
	}
	if earn.ID == 0 || earn.PersonID == nil || *earn.PersonID != fi.ID || !earn.CreatedAt.Equal(foundationAt) ||
		earn.Source != "chore" || earn.SourceRef != "7-1-2026-12-14" || earn.Note != "Clean my room" {
		t.Fatalf("earn entry: %+v", earn)
	}
	if n, _ := db.StarsBalance(ctx); n != 3 {
		t.Fatalf("balance %d after an earn of 3", n)
	}

	clk.Advance(time.Minute)
	undo, err := foundationApply(ctx, db, store.StarEntry{Kind: "undo", Amount: -3, PersonID: &fi.ID, ReversesID: &earn.ID})
	if err != nil {
		t.Fatal(err)
	}
	if undo.ReversesID == nil || *undo.ReversesID != earn.ID {
		t.Fatalf("undo entry: %+v", undo)
	}
	if n, _ := db.StarsBalance(ctx); n != 0 {
		t.Fatalf("balance %d after the undo", n)
	}
	// One earn can be undone once.
	if _, err := foundationApply(ctx, db, store.StarEntry{Kind: "undo", Amount: -3, ReversesID: &earn.ID}); !errors.Is(err, store.ErrConflict) && !errors.Is(err, store.ErrInsufficientStars) {
		t.Fatalf("a second undo of the same earn should be refused, got %v", err)
	}

	// The ledger reads newest first and keeps both lines.
	entries, err := db.StarsLedgerList(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Kind != "undo" || entries[1].Kind != "earn" {
		t.Fatalf("ledger: %+v", entries)
	}
	if limited, _ := db.StarsLedgerList(ctx, 1); len(limited) != 1 || limited[0].ID != undo.ID {
		t.Fatalf("limit 1: %+v", limited)
	}

	// An undone earn no longer lights a star.
	if earns, _ := db.StarsRecentEarns(ctx, 20); len(earns) != 0 {
		t.Fatalf("an undone earn is still listed: %+v", earns)
	}
}

func TestStarsRecentEarnsAndAddedBetween(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(foundationAt)
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()
	fi := foundationPerson(t, db, "Fi", "kid", 1)
	wren := foundationPerson(t, db, "Wren", "kid", 2)

	monday := time.Date(2026, time.December, 14, 6, 0, 0, 0, time.UTC) // local midnight in Chicago
	apply := func(e store.StarEntry) store.StarEntry {
		t.Helper()
		out, err := foundationApply(ctx, db, e)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	apply(store.StarEntry{Kind: "adjust", Amount: 8, Note: "Carried over", CreatedAt: monday.AddDate(0, 0, -14)})
	apply(store.StarEntry{Kind: "earn", Amount: 1, PersonID: &fi.ID, CreatedAt: monday.Add(-time.Second)}) // last week
	first := apply(store.StarEntry{Kind: "earn", Amount: 1, PersonID: &fi.ID, CreatedAt: monday})
	second := apply(store.StarEntry{Kind: "earn", Amount: 3, PersonID: &wren.ID, CreatedAt: monday.Add(time.Hour)})
	undone := apply(store.StarEntry{Kind: "earn", Amount: 1, PersonID: &fi.ID, CreatedAt: monday.Add(2 * time.Hour)})
	apply(store.StarEntry{Kind: "undo", Amount: -1, ReversesID: &undone.ID, CreatedAt: monday.Add(3 * time.Hour)})
	apply(store.StarEntry{Kind: "spin", Amount: -5, CreatedAt: monday.Add(4 * time.Hour)})
	apply(store.StarEntry{Kind: "refund", Amount: 5, CreatedAt: monday.Add(5 * time.Hour)})

	earns, err := db.StarsRecentEarns(ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(earns) != 3 || earns[0].ID != second.ID || earns[1].ID != first.ID {
		t.Fatalf("recent earns should be the three not undone, newest first: %+v", earns)
	}
	if limited, _ := db.StarsRecentEarns(ctx, 1); len(limited) != 1 || limited[0].ID != second.ID {
		t.Fatalf("limit 1: %+v", limited)
	}

	// This week: 1 + 3 + 1 - 1. The adjustment, the spin and the refund are
	// not jobs; last week's earn is before the range; the end is exclusive.
	added, err := db.StarsAddedBetween(ctx, monday, monday.AddDate(0, 0, 7))
	if err != nil {
		t.Fatal(err)
	}
	if added != 4 {
		t.Fatalf("added this week = %d, want 4", added)
	}
	if n, _ := db.StarsAddedBetween(ctx, monday.AddDate(0, 0, -7), monday); n != 1 {
		t.Fatalf("added last week = %d, want 1", n)
	}
	if n, _ := db.StarsAddedBetween(ctx, monday.AddDate(1, 0, 0), monday.AddDate(1, 0, 7)); n != 0 {
		t.Fatalf("added in an empty week = %d, want 0", n)
	}
	if n, _ := db.StarsBalance(ctx); n != 8+1+1+3 {
		t.Fatalf("balance %d, want 13", n)
	}
}

func TestTheBankNeverGoesNegative(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	if _, err := foundationApply(ctx, db, store.StarEntry{Kind: "adjust", Amount: 10}); err != nil {
		t.Fatal(err)
	}
	_, err := foundationApply(ctx, db, store.StarEntry{Kind: "spend", Amount: -11})
	if !errors.Is(err, store.ErrInsufficientStars) {
		t.Fatalf("spending more than the bank holds should be ErrInsufficientStars, got %v", err)
	}
	// Refused whole: no ledger line, no change to the bank.
	if n, _ := db.StarsBalance(ctx); n != 10 {
		t.Fatalf("balance %d after a refused spend, want 10", n)
	}
	if entries, _ := db.StarsLedgerList(ctx, 10); len(entries) != 1 {
		t.Fatalf("%d ledger entries after a refused spend, want 1", len(entries))
	}
	// Exactly everything is fine.
	if _, err := foundationApply(ctx, db, store.StarEntry{Kind: "spend", Amount: -10}); err != nil {
		t.Fatal(err)
	}
	if n, _ := db.StarsBalance(ctx); n != 0 {
		t.Fatalf("balance %d, want 0", n)
	}
}

// Two screens spending at the same moment must not both succeed on stars
// only one of them can have.
func TestConcurrentSpendsCannotOverdraw(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	if _, err := foundationApply(ctx, db, store.StarEntry{Kind: "adjust", Amount: 30}); err != nil {
		t.Fatal(err)
	}

	const spenders, cost = 8, 20
	var wg sync.WaitGroup
	results := make([]error, spenders)
	start := make(chan struct{})
	for i := range spenders {
		wg.Go(func() {
			<-start
			_, results[i] = foundationApply(ctx, db, store.StarEntry{Kind: "spend", Amount: -cost})
		})
	}
	close(start)
	wg.Wait()

	won := 0
	for _, err := range results {
		switch {
		case err == nil:
			won++
		case !errors.Is(err, store.ErrInsufficientStars):
			t.Errorf("a losing spend failed with %v, want ErrInsufficientStars", err)
		}
	}
	if won != 1 {
		t.Fatalf("%d spends of %d succeeded against a bank of 30, want exactly 1", won, cost)
	}
	balance, err := db.StarsBalance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if balance != 10 {
		t.Fatalf("balance %d, want 10", balance)
	}
	// The bank and the ledger still agree.
	entries, _ := db.StarsLedgerList(ctx, 100)
	sum := 0
	for _, e := range entries {
		sum += e.Amount
	}
	if sum != balance {
		t.Fatalf("ledger sums to %d, bank holds %d", sum, balance)
	}
}

func TestStarRules(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(foundationAt)
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()

	rules, err := db.StarsRules(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if rules.StarsPerWeeklyJob != 1 || rules.StarsPerMonthlyJob != 3 || rules.SpinCost != 20 {
		t.Fatalf("default rules: %+v", rules)
	}
	updated, err := db.StarsRulesUpdate(ctx, store.StarRules{StarsPerWeeklyJob: 2, StarsPerMonthlyJob: 5, SpinCost: 25})
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := db.StarsRules(ctx); got != updated || got.SpinCost != 25 || !got.UpdatedAt.Equal(foundationAt) {
		t.Fatalf("after update: %+v", got)
	}
	if _, err := db.StarsRulesUpdate(ctx, store.StarRules{StarsPerWeeklyJob: 1, StarsPerMonthlyJob: 3, SpinCost: 22}); err == nil {
		t.Fatal("a spin cost that is not a multiple of five should fail its CHECK")
	}
}

func TestStarsSpentBetween(t *testing.T) {
	t.Parallel()
	db := storetest.OpenAt(t, clock.Fixed(foundationAt))
	ctx := t.Context()
	monday := time.Date(2026, time.December, 14, 6, 0, 0, 0, time.UTC)
	apply := func(e store.StarEntry) store.StarEntry {
		t.Helper()
		out, err := foundationApply(ctx, db, e)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	apply(store.StarEntry{Kind: "adjust", Amount: 100, Note: "Funds", CreatedAt: monday.AddDate(0, 0, -14)})
	apply(store.StarEntry{Kind: "spend", Amount: -9, CreatedAt: monday.Add(-time.Hour)}) // last week
	apply(store.StarEntry{Kind: "spend", Amount: -10, CreatedAt: monday})
	apply(store.StarEntry{Kind: "spin", Amount: -20, CreatedAt: monday.Add(time.Hour)})
	apply(store.StarEntry{Kind: "earn", Amount: 4, CreatedAt: monday.Add(2 * time.Hour)})
	week := func(from time.Time) int {
		t.Helper()
		n, err := db.StarsSpentBetween(ctx, from, from.AddDate(0, 0, 7))
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := week(monday); n != 30 {
		t.Fatalf("spent this week = %d, want 30", n)
	}
	apply(store.StarEntry{Kind: "refund", Amount: 10, CreatedAt: monday.Add(3 * time.Hour)})
	if n := week(monday); n != 20 {
		t.Fatalf("spent after a refund = %d, want 20", n)
	}
	if n := week(monday.AddDate(0, 0, -7)); n != 9 {
		t.Fatalf("spent last week = %d, want 9", n)
	}
	if n := week(monday.AddDate(1, 0, 0)); n != 0 {
		t.Fatalf("spent in an empty week = %d, want 0", n)
	}
}
