package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("11_integration_accounts", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO integration_accounts
				(integration_key, person_id, refresh_token_sealed, scopes, authorized_at, failure, created_at, updated_at)
			SELECT 'google_calendar', p.id, 'sealed', 'calendar.readonly', $1, '', $1, $1
			FROM people p WHERE p.name = 'Round Trip Parent'`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO integration_authorizations (integration_key, person_id, state_hash, valid_until, created_at)
			SELECT 'google_calendar', p.id, 'hash', $1, $1 FROM people p WHERE p.name = 'Round Trip Parent'`, foundationAt)
	})
	registerRoundTrip("12_integration_runs", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO integration_runs (integration_key, account_id, cause, started_at, finished_at, failure, fetched, changed)
			SELECT 'google_calendar', a.id, 'timer', $1, $1, '', 3, 1 FROM integration_accounts a`, foundationAt)
	})
}

func TestIntegrationAccountsAndTheFetchLog(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(time.Date(2026, 12, 14, 16, 5, 0, 0, time.UTC))
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()
	parent, err := db.PersonCreate(ctx, store.PersonParams{Name: "Colton", Initial: "C", Color: "#7b5cd6", Role: "parent"})
	if err != nil {
		t.Fatal(err)
	}

	// A question is answered once, for the system it was asked about, and
	// not after it lapses.
	if err := db.IntegrationAuthorizationBegin(ctx, "google_calendar", parent.ID, "h1", clk.Now().Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.IntegrationAuthorizationTake(ctx, "strava", "h1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("taken for another system: %v", err)
	}
	if who, err := db.IntegrationAuthorizationTake(ctx, "google_calendar", "h1"); err != nil || who != parent.ID {
		t.Fatalf("take: %d, %v", who, err)
	}
	if _, err := db.IntegrationAuthorizationTake(ctx, "google_calendar", "h1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("taken twice: %v", err)
	}
	if err := db.IntegrationAuthorizationBegin(ctx, "google_calendar", parent.ID, "h2", clk.Now().Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	clk.Advance(11 * time.Minute)
	if _, err := db.IntegrationAuthorizationTake(ctx, "google_calendar", "h2"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("taken after it lapsed: %v", err)
	}

	// Connecting again replaces the permission and forgets how it was going.
	first, err := db.IntegrationAccountSave(ctx, "google_calendar", parent.ID, "sealed-1", "read")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.IntegrationAccountChecked(ctx, first.ID, "It did not answer."); err != nil {
		t.Fatal(err)
	}
	if err := db.IntegrationAccountChecked(ctx, first.ID, "It did not answer."); err != nil {
		t.Fatal(err)
	}
	got, err := db.IntegrationAccounts(ctx, "google_calendar")
	if err != nil || len(got) != 1 || got[0].Failures != 2 || got[0].OKAt != nil {
		t.Fatalf("after two failures: %+v, %v", got, err)
	}
	again, err := db.IntegrationAccountSave(ctx, "google_calendar", parent.ID, "sealed-2", "read write")
	if err != nil || again.ID != first.ID || again.Sealed != "sealed-2" || again.Failures != 0 || again.CheckedAt != nil {
		t.Fatalf("connected again: %+v, %v", again, err)
	}
	if err := db.IntegrationAccountRotate(ctx, first.ID, "sealed-3"); err != nil {
		t.Fatal(err)
	}

	// The log is newest first, counts failures in a row on the integration,
	// and outlives the connection it was made with.
	for _, failure := range []string{"", "It did not answer.", "It did not answer."} {
		clk.Advance(time.Minute)
		if err := db.IntegrationRunAdd(ctx, store.IntegrationRun{
			Key: "google_calendar", AccountID: &first.ID, Cause: "timer", StartedAt: clk.Now(), Failure: failure, Fetched: 4, Changed: 1,
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := db.IntegrationChecked(ctx, "google_calendar", failure); err != nil {
			t.Fatal(err)
		}
	}
	kept, err := db.Integration(ctx, "google_calendar")
	if err != nil || kept.Failures != 2 {
		t.Fatalf("failures in a row: %+v, %v", kept, err)
	}
	if gone, err := db.IntegrationAccountDelete(ctx, "google_calendar", parent.ID); err != nil || gone.ID != first.ID {
		t.Fatalf("delete: %+v, %v", gone, err)
	}
	if _, err := db.IntegrationAccountDelete(ctx, "google_calendar", parent.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("deleted twice: %v", err)
	}
	runs, err := db.IntegrationRuns(ctx, store.IntegrationRunFilter{Key: "google_calendar", Limit: 2})
	if err != nil || len(runs) != 2 || runs[0].Failure == "" || runs[0].AccountID != nil || !runs[0].StartedAt.After(runs[1].StartedAt) {
		t.Fatalf("runs: %+v, %v", runs, err)
	}

	// Old runs are pruned as new ones are written.
	clk.Advance(15 * 24 * time.Hour)
	if err := db.IntegrationRunAdd(ctx, store.IntegrationRun{Key: "google_calendar", Cause: "manual", StartedAt: clk.Now()}); err != nil {
		t.Fatal(err)
	}
	if runs, err = db.IntegrationRuns(ctx, store.IntegrationRunFilter{Key: "google_calendar", Limit: 50}); err != nil || len(runs) != 1 || runs[0].Cause != "manual" {
		t.Fatalf("after pruning: %+v, %v", runs, err)
	}
}

func init() {
	registerRoundTrip("13_money_categories", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO money_categories
				(outside_ref, month, group_name, name, hidden, budgeted_milli, spent_milli, created_at, updated_at)
			VALUES ('c-1', '2026-12-01', 'Everyday', 'Groceries', FALSE, 800000, 412340, $1, $1)`, foundationAt)
	})
}

func init() {
	registerRoundTrip("14_calendar_feeds", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO calendar_feeds (outside_ref, account_id, name, person_id, shows, can_write, created_at, updated_at)
			SELECT 'family@group.calendar.example', a.id, 'Family', a.person_id, 'everything', TRUE, $1, $1
			FROM integration_accounts a`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO calendar_events (feed_id, outside_ref, etag, title, starts_at, ends_at, all_day, created_at, updated_at)
			SELECT f.id, 'e-1', '"1"', 'Soccer', $1, $1, FALSE, $1, $1 FROM calendar_feeds f`, foundationAt)
	})
}
