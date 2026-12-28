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
	registerRoundTrip("15_log_entries", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO log_entries
				(level, code, source, actor, actor_person_id, module, kind, subject, title, detail, person_id, started_at, took_ms,
				 facts, steps)
			SELECT 'warn', 'forbidden', 'api', 'person', p.id, 'calendar', 'sync', 'google_calendar', 'Read Google Calendar', '', p.id,
				$1, 40, '[]', '[]'
			FROM people p WHERE p.name = 'Round Trip Parent'`, foundationAt)
	})
}

func TestIntegrationAccountsAndTheFetchLog(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(time.Date(2026, 12, 14, 16, 5, 0, 0, time.UTC))
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()
	parent, err := db.PersonCreate(ctx, store.PersonParams{Name: "Alex", Initial: "A", Color: "#7b5cd6", Role: "parent"})
	if err != nil {
		t.Fatal(err)
	}

	// A question is answered once, for the system it was asked about, and
	// not after it lapses.
	if err := db.IntegrationAuthorizationBegin(ctx, "google_calendar", parent.ID, "h1", "b1", clk.Now().Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.IntegrationAuthorizationTake(ctx, "strava", "h1", "b1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("taken for another system: %v", err)
	}
	if who, err := db.IntegrationAuthorizationTake(ctx, "google_calendar", "h1", "b1"); err != nil || who != parent.ID {
		t.Fatalf("take: %d, %v", who, err)
	}
	if _, err := db.IntegrationAuthorizationTake(ctx, "google_calendar", "h1", "b1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("taken twice: %v", err)
	}
	if err := db.IntegrationAuthorizationBegin(ctx, "google_calendar", parent.ID, "h2", "b2", clk.Now().Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	clk.Advance(11 * time.Minute)
	if _, err := db.IntegrationAuthorizationTake(ctx, "google_calendar", "h2", "b2"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("taken after it lapsed: %v", err)
	}

	// Connecting again replaces the permission and forgets how it was going.
	first, err := db.IntegrationAccountSave(ctx, "google_calendar", parent.ID, "sealed-1", "read", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.IntegrationAccountChecked(ctx, first.ID, "It did not answer.", ""); err != nil {
		t.Fatal(err)
	}
	if err := db.IntegrationAccountChecked(ctx, first.ID, "It did not answer.", ""); err != nil {
		t.Fatal(err)
	}
	got, err := db.IntegrationAccounts(ctx, "google_calendar")
	if err != nil || len(got) != 1 || got[0].Failures != 2 || got[0].OKAt != nil {
		t.Fatalf("after two failures: %+v, %v", got, err)
	}
	again, err := db.IntegrationAccountSave(ctx, "google_calendar", parent.ID, "sealed-2", "read write", false)
	if err != nil || again.ID != first.ID || again.Sealed != "sealed-2" || again.Failures != 0 || again.CheckedAt != nil {
		t.Fatalf("connected again: %+v, %v", again, err)
	}
	if again.StandIn {
		t.Fatalf("a real connection is marked as a stand-in's: %+v", again)
	}
	marked, err := db.IntegrationAccountSave(ctx, "google_calendar", parent.ID, "sealed-2", "read write", true)
	if err != nil || !marked.StandIn {
		t.Fatalf("connected against a stand-in: %+v, %v", marked, err)
	}
	if unmarked, err := db.IntegrationAccountSave(ctx, "google_calendar", parent.ID, "sealed-2", "read write", false); err != nil || unmarked.StandIn {
		t.Fatalf("connected for real after: %+v, %v", unmarked, err)
	}
	if landed, err := db.IntegrationAccountRotate(ctx, first.ID, "sealed-2", "sealed-3"); err != nil || !landed {
		t.Fatalf("rotate from what is stored: %v, %v", landed, err)
	}
	// A rotate made from a token that is no longer the stored one does not land.
	if landed, err := db.IntegrationAccountRotate(ctx, first.ID, "sealed-2", "sealed-4"); err != nil || landed {
		t.Fatalf("rotate from a stale token: %v, %v", landed, err)
	}
	if got, err = db.IntegrationAccounts(ctx, "google_calendar"); err != nil || got[0].Sealed != "sealed-3" {
		t.Fatalf("after a stale rotate: %+v, %v", got, err)
	}

	// A run that says whose account it is names it, and one that does not
	// leaves the name alone.
	if err := db.IntegrationAccountChecked(ctx, first.ID, "", "alex@example.test"); err != nil {
		t.Fatal(err)
	}
	if err := db.IntegrationAccountChecked(ctx, first.ID, "", ""); err != nil {
		t.Fatal(err)
	}
	if got, err = db.IntegrationAccounts(ctx, "google_calendar"); err != nil || got[0].Label != "alex@example.test" || got[0].Failures != 0 {
		t.Fatalf("after it was named: %+v, %v", got, err)
	}

	// Failures in a row are counted on the integration.
	for _, failure := range []string{"", "It did not answer.", "It did not answer."} {
		if _, err := db.IntegrationChecked(ctx, "google_calendar", failure, "", ""); err != nil {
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
}

func TestTheLog(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(time.Date(2026, 12, 14, 16, 5, 0, 0, time.UTC))
	db := storetest.OpenAt(t, clk)
	ctx := t.Context()
	parent, err := db.PersonCreate(ctx, store.PersonParams{Name: "Alex", Initial: "A", Color: "#7b5cd6", Role: "parent"})
	if err != nil {
		t.Fatal(err)
	}
	device, err := db.DeviceCreate(ctx, store.DeviceParams{Name: "Kitchen", Kind: "wall", LayoutMode: "auto", ColorScheme: "auto", TokenHash: "hash-kitchen"})
	if err != nil {
		t.Fatal(err)
	}
	add := func(e store.LogEntry) {
		t.Helper()
		clk.Advance(time.Minute)
		e.StartedAt = clk.Now()
		if e.Level == "" {
			e.Level = store.LogInfo
		}
		if e.Source == "" {
			e.Source, e.Actor = "sync", "system"
		}
		if err := db.LogAdd(ctx, &e); err != nil {
			t.Fatal(err)
		}
	}
	add(store.LogEntry{
		Module: "calendar", Kind: "sync", Subject: "google_calendar", Title: "Read Google Calendar", PersonID: &parent.ID,
		Facts: []store.LogFact{{Label: "fetched", Value: "4"}},
		Steps: []store.LogStep{{Label: "GET www.googleapis.com/calendar/v3/users/me/calendarList", Result: "200", IsOK: true, TookMs: 80}},
	})
	add(store.LogEntry{Level: store.LogDebug, Module: "calendar", Kind: "sync", Subject: "google_calendar", Title: "Read Google Calendar"})
	add(store.LogEntry{
		Level: store.LogError, Code: "upstream_unreachable", Module: "money", Kind: "sync", Subject: "budget", Title: "Read Budget",
		Detail: "It did not answer.", Error: "outside: GET api.ynab.com answered 502, 100% of the time",
	})
	add(store.LogEntry{
		Level: store.LogWarn, Code: "forbidden", Source: "api", Module: "platform", Kind: "update-settings", Title: "Change the settings",
		Actor: "person", ActorPersonID: &parent.ID, ActorDeviceID: &device.ID, IP: "192.168.1.20", RequestID: "abc123def456",
		Facts: []store.LogFact{{Label: "status", Value: "403"}},
	})

	everyLevel := []string{store.LogDebug, store.LogInfo, store.LogWarn, store.LogError}
	list := func(f store.LogFilter) []store.LogEntry {
		t.Helper()
		f.Limit = 50
		got, err := db.LogEntries(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	// Newest first, and the routine one stays out until debug is asked for.
	notable := list(store.LogFilter{})
	if len(notable) != 3 || notable[0].Kind != "update-settings" || notable[1].Level != store.LogError ||
		notable[1].Code != "upstream_unreachable" || notable[1].IsOK() || notable[1].Facts == nil || notable[1].Steps == nil {
		t.Fatalf("what is worth reading: %+v", notable)
	}
	if req := notable[0]; req.Actor != "person" || req.ActorPersonID == nil || *req.ActorPersonID != parent.ID ||
		req.ActorDeviceID == nil || *req.ActorDeviceID != device.ID || req.IP != "192.168.1.20" || req.RequestID != "abc123def456" {
		t.Fatalf("who did it and from where: %+v", req)
	}
	if first := notable[2]; len(first.Facts) != 1 || first.Facts[0].Value != "4" || len(first.Steps) != 1 ||
		first.Steps[0].Result != "200" || first.PersonID == nil || *first.PersonID != parent.ID || !first.IsOK() ||
		first.Actor != "system" || first.ActorPersonID != nil {
		t.Fatalf("an entry with its parts: %+v", first)
	}
	if all := list(store.LogFilter{Levels: everyLevel}); len(all) != 4 || all[2].Level != store.LogDebug {
		t.Fatalf("with the routine ones: %+v", all)
	}
	if got := list(store.LogFilter{Levels: []string{store.LogWarn, store.LogError}}); len(got) != 2 {
		t.Fatalf("warnings and up: %+v", got)
	}
	if got := list(store.LogFilter{Levels: []string{store.LogError}}); len(got) != 1 || got[0].Subject != "budget" {
		t.Fatalf("what failed: %+v", got)
	}
	if got := list(store.LogFilter{Code: "forbidden"}); len(got) != 1 || got[0].Source != "api" {
		t.Fatalf("by code: %+v", got)
	}
	if got := list(store.LogFilter{Code: "locked"}); len(got) != 0 {
		t.Fatalf("a code nothing has: %+v", got)
	}
	if got := list(store.LogFilter{Source: "sync", Levels: everyLevel}); len(got) != 3 {
		t.Fatalf("by source: %+v", got)
	}
	if got := list(store.LogFilter{Module: "calendar", Kind: "sync", Subject: "google_calendar", Levels: everyLevel}); len(got) != 2 {
		t.Fatalf("narrowed every way: %+v", got)
	}
	// Words are found wherever an entry says them, a request by its id,
	// and a % finds itself.
	if got := list(store.LogFilter{Search: "google"}); len(got) != 1 || got[0].Module != "calendar" {
		t.Fatalf("found by words: %+v", got)
	}
	if got := list(store.LogFilter{Search: "answered 502"}); len(got) != 1 || got[0].Module != "money" {
		t.Fatalf("found by its error: %+v", got)
	}
	if got := list(store.LogFilter{Search: "abc123def456"}); len(got) != 1 || got[0].Module != "platform" {
		t.Fatalf("found by request id: %+v", got)
	}
	if got := list(store.LogFilter{Search: "100%"}); len(got) != 1 || got[0].Module != "money" {
		t.Fatalf("found by words with a percent sign: %+v", got)
	}
	if got := list(store.LogFilter{Search: "0%"}); len(got) != 1 {
		t.Fatalf("a percent sign was read as anything: %+v", got)
	}
	// A code goes with not working, and only with it.
	if err := db.LogAdd(ctx, &store.LogEntry{
		Level: store.LogInfo, Code: "internal", Source: "sync", Actor: "system", Module: "money", Kind: "sync", Title: "x",
		StartedAt: clk.Now(),
	}); err == nil {
		t.Fatal("an entry that worked was given a code")
	}
	// It outlives the person it was for.
	if err := db.PersonDelete(ctx, parent.ID, false); err != nil {
		t.Fatal(err)
	}
	if got := list(store.LogFilter{Module: "calendar"}); len(got) != 1 || got[0].PersonID != nil {
		t.Fatalf("after the person is gone: %+v", got)
	}
	if got := list(store.LogFilter{Module: "platform"}); len(got) != 1 || got[0].ActorPersonID != nil || got[0].Actor != "person" {
		t.Fatalf("what the person did, after they are gone: %+v", got)
	}
	// Old entries are pruned as new ones are written.
	clk.Advance(15 * 24 * time.Hour)
	add(store.LogEntry{Module: "money", Kind: "sync", Subject: "budget", Title: "Read Budget"})
	if got := list(store.LogFilter{Levels: everyLevel}); len(got) != 1 || !got[0].IsOK() {
		t.Fatalf("after pruning: %+v", got)
	}
}

func init() {
	registerRoundTrip("29_money_normalized", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO money_categories
				(outside_ref, month, group_ref, group_name, name, hidden, budgeted_milli, spent_milli, balance_milli,
				 target_kind, target_milli, target_percent, created_at, updated_at)
			VALUES ('c-1', '2026-12-01', 'g-1', 'Everyday', 'Groceries', FALSE, 800000, 412340, 387660, 'spend', 800000, 100,
				$1, $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO money_accounts
				(outside_ref, name, kind, on_budget, closed, balance_milli, cleared_balance_milli, uncleared_balance_milli,
				 created_at, updated_at)
			VALUES ('a-1', 'Checking', 'checking', TRUE, FALSE, 1000, 1000, 0, $1, $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO money_payees (outside_ref, name, transfer_account_ref, created_at, updated_at)
			VALUES ('p-1', 'The market', '', $1, $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO money_transactions
				(outside_ref, parent_ref, account_ref, happened_on, amount_milli, payee_ref, payee_name, category_ref,
				 category_name, memo, cleared, approved, transfer_account_ref, created_at, updated_at)
			VALUES ('t-1', '', 'a-1', '2026-12-10', -41230, 'p-1', 'The market', 'c-1', 'Groceries', '', 'cleared', TRUE, '',
				$1, $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO money_scheduled
				(outside_ref, parent_ref, account_ref, first_on, next_on, frequency, amount_milli, payee_ref, payee_name,
				 category_ref, category_name, memo, created_at, updated_at)
			VALUES ('s-1', '', 'a-1', '2026-01-01', '2027-01-01', 'monthly', -15000, '', 'Music', '', 'Subscriptions', '',
				$1, $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO money_reads (kind, app, budget, cursor, created_at, updated_at)
			VALUES ('transactions', 'ynab', 'family', '42', $1, $1)`, foundationAt)
	})
	registerRoundTrip("30_money_sinking_funds", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO money_category_kinds (outside_ref, kind, created_at, updated_at)
			VALUES ('c-1', 'building', now(), now())`)
	})
	registerRoundTrip("85_money_income", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO money_income (month, income_milli, created_at, updated_at)
			VALUES ('2026-12-01', 7200000, $1, $1)`, foundationAt)
	})
}

func init() {
	registerRoundTrip("14_calendar_feeds", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO calendar_feeds (outside_ref, account_id, name, person_id, shows, can_write, is_health, created_at, updated_at)
			SELECT 'family@group.calendar.example', a.id, 'Family', a.person_id, 'everything', TRUE, TRUE, $1, $1
			FROM integration_accounts a`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO calendar_events (feed_id, outside_ref, etag, title, starts_at, ends_at, all_day, created_at, updated_at)
			SELECT f.id, 'e-1', '"1"', 'Soccer', $1, $1, FALSE, $1, $1 FROM calendar_feeds f`, foundationAt)
	})
}

func init() {
	registerRoundTrip("108_money_checkin", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO money_checkins (month, started_at, finished_at) VALUES ('2026-11', $1, $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO money_checkin_notes (checkin_id, step, body, updated_at)
			SELECT id, 'goals', 'On track', $1 FROM money_checkins WHERE month = '2026-11'`, foundationAt)
	})
}
