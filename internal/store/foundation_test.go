package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// foundationAt is the instant the Foundation seeders write. Bound as a
// parameter: the database never supplies the time.
var foundationAt = time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)

func init() {
	registerRoundTrip("00_core", foundationSeedCore)
	registerRoundTrip("01_shared", foundationSeedShared)
}

func foundationExec(ctx context.Context, t *testing.T, db *store.DB, sql string, args ...any) {
	t.Helper()
	if err := db.ExecForTest(ctx, sql, args...); err != nil {
		t.Fatal(err)
	}
}

// foundationSeedCore puts a row in every table of 00001_core.sql.
// household_settings already holds the one the migration inserts.
func foundationSeedCore(ctx context.Context, t *testing.T, db *store.DB) {
	t.Helper()
	at := foundationAt
	foundationExec(ctx, t, db, `
		INSERT INTO people (name, initial, color, role, birthday, sso_subject, pin_hash, sort_order, created_at, updated_at)
		VALUES ('Round Trip Parent', 'P', '#7b5cd6', 'parent', '1990-01-01', 'parent@example.test', 'not-a-real-hash', 1, $1, $1),
		       ('Round Trip Kid', 'K', '#ff6b9d', 'kid', NULL, NULL, NULL, 2, $1, $1)`, at)
	foundationExec(ctx, t, db, `
		INSERT INTO devices (name, kind, token_hash, idle_seconds, last_seen_at, revoked_at, created_at)
		VALUES ('Living room wall', 'wall', 'hash-live', 120, $1, NULL, $1),
		       ('Living room wall', 'wall', 'hash-revoked', NULL, NULL, $1, $1)`, at)
	foundationExec(ctx, t, db, `
		INSERT INTO pin_sessions (token_hash, device_id, person_id, created_at, last_seen_at, expires_at)
		SELECT 'pin-hash', d.id, p.id, $1, $1, $2
		FROM devices d, people p
		WHERE d.token_hash = 'hash-live' AND p.name = 'Round Trip Parent'`, at, at.Add(15*time.Minute))
	foundationExec(ctx, t, db, `
		INSERT INTO pin_throttle (device_id, cleared_through, day_told_at, updated_at)
		SELECT d.id, 1, $2, $1 FROM devices d WHERE d.token_hash = 'hash-live'`, at, at.Add(time.Minute))
	foundationExec(ctx, t, db, `
		INSERT INTO pin_misses (device_id, missed_at)
		SELECT d.id, $1 FROM devices d WHERE d.token_hash = 'hash-live'`, at)
	foundationExec(ctx, t, db, `
		INSERT INTO pin_probe (asker, failures, locked_until, updated_at) VALUES ('device:1', 5, $2, $1)`, at, at.Add(time.Minute))
	foundationExec(ctx, t, db, `
		INSERT INTO api_tokens (name, token_hash, scope, last_used_at, created_at)
		VALUES ('Home Assistant', 'token-hash', 'write', $1, $1)`, at)
	foundationExec(ctx, t, db, `
		INSERT INTO worker_state (name, last_run_at, data)
		VALUES ('day.changed', $1, '{"date": "2026-12-14"}')`, at)
}

// foundationSeedShared puts a ledger entry (and its reversal, so the
// self-reference has a row) in star_ledger and moves the bank with it. The
// pillars, star_rules and star_bank rows come from the migration.
func foundationSeedShared(ctx context.Context, t *testing.T, db *store.DB) {
	t.Helper()
	at := foundationAt
	foundationExec(ctx, t, db, `
		INSERT INTO star_ledger (kind, amount, person_id, source, source_ref, note, created_at)
		SELECT 'earn', 3, p.id, 'chore', '1', 'Round trip', $1
		FROM people p WHERE p.name = 'Round Trip Kid'`, at)
	foundationExec(ctx, t, db, `
		INSERT INTO star_ledger (kind, amount, person_id, source, source_ref, reverses_id, created_at)
		SELECT 'undo', -1, e.person_id, e.source, e.source_ref, e.id, $1
		FROM star_ledger e WHERE e.kind = 'earn'`, at.Add(time.Minute))
	foundationExec(ctx, t, db, `UPDATE star_bank SET balance = 2 WHERE id = 1`)
}

// The schema holds the invariants, whatever a handler forgets to validate.
func TestFoundationSchemaRefusesBadRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	foundationSeedCore(ctx, t, db)
	at := foundationAt

	cases := []struct {
		name string
		sql  string
		args []any
	}{
		{
			"an account with no stand-in mark",
			`INSERT INTO integration_accounts (integration_key, person_id, refresh_token_sealed, scopes, authorized_at, failure, stand_in, created_at, updated_at)
			SELECT 'ynab', id, 'sealed', '', now(), '', NULL, now(), now() FROM people LIMIT 1`, nil,
		},
		{"a second settings row", `INSERT INTO household_settings (id) VALUES (2)`, nil},
		{"an idle time under 15 seconds", `UPDATE household_settings SET idle_seconds = 5`, nil},
		{"who turned away on, while home", `UPDATE household_settings SET away_by_id = (SELECT min(id) FROM people)`, nil},
		{"a reset weekday of 8", `UPDATE household_settings SET reset_weekday = 8`, nil},
		{
			"a person with no name",
			`INSERT INTO people (name, initial, color, role) VALUES ('', 'X', '#112233', 'kid')`, nil,
		},
		{
			"a duplicate person name",
			`INSERT INTO people (name, initial, color, role) VALUES ('Round Trip Kid', 'K', '#112233', 'kid')`, nil,
		},
		{
			"an upper-case color",
			`INSERT INTO people (name, initial, color, role) VALUES ('Shouty', 'S', '#AABBCC', 'kid')`, nil,
		},
		{
			"an unknown role",
			`INSERT INTO people (name, initial, color, role) VALUES ('Lodger', 'L', '#112233', 'guest')`, nil,
		},
		{
			"an empty SSO subject",
			`INSERT INTO people (name, initial, color, role, sso_subject) VALUES ('Blank', 'B', '#112233', 'parent', '')`, nil,
		},
		{
			"two live devices with one name",
			`INSERT INTO devices (name, kind, token_hash) VALUES ('Living room wall', 'wall', 'hash-other')`, nil,
		},
		{
			"an unknown device kind",
			`INSERT INTO devices (name, kind, token_hash) VALUES ('Fridge', 'fridge', 'hash-fridge')`, nil,
		},
		{
			"a PIN session that expires before it starts",
			`INSERT INTO pin_sessions (token_hash, device_id, person_id, created_at, last_seen_at, expires_at)
			 SELECT 'pin-backwards', d.id, p.id, $1, $1, $2
			 FROM devices d, people p WHERE d.token_hash = 'hash-live' AND p.name = 'Round Trip Parent'`,
			[]any{at, at.Add(-time.Second)},
		},
		{
			"a second throttle row for one device",
			`INSERT INTO pin_throttle (device_id) SELECT device_id FROM pin_throttle`, nil,
		},
		{"a PIN clear through no miss", `UPDATE pin_throttle SET cleared_through = 0`, nil},
		{"a PIN miss with no time", `INSERT INTO pin_misses (device_id) SELECT device_id FROM pin_throttle`, nil},
		{"a PIN miss on no device", `INSERT INTO pin_misses (device_id, missed_at) VALUES (999999, now())`, nil},
		{
			"an unknown token scope",
			`INSERT INTO api_tokens (name, token_hash, scope) VALUES ('Root', 'token-root', 'root')`, nil,
		},
		{"a negative star bank", `UPDATE star_bank SET balance = -1 WHERE id = 1`, nil},
		{"a spin cost that is not a multiple of five", `UPDATE star_rules SET spin_cost = 22`, nil},
		{"an earn that takes stars away", `INSERT INTO star_ledger (kind, amount) VALUES ('earn', -1)`, nil},
		{"a spend that adds stars", `INSERT INTO star_ledger (kind, amount) VALUES ('spend', 5)`, nil},
		{"an adjustment of nothing", `INSERT INTO star_ledger (kind, amount) VALUES ('adjust', 0)`, nil},
		{
			"a pillar key with a space",
			`INSERT INTO pillars (key, name, long_name) VALUES ('two words', 'Two', 'Two words')`, nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := db.ExecForTest(ctx, tc.sql, tc.args...); err == nil {
				t.Fatal("the schema should have refused this")
			}
		})
	}

	// And the things it must allow: a new device may take a revoked one's
	// name once that one is the only other holder, and an adjustment may go
	// either way.
	foundationExec(ctx, t, db, `UPDATE devices SET revoked_at = $1 WHERE token_hash = 'hash-live'`, at)
	foundationExec(ctx, t, db,
		`INSERT INTO devices (name, kind, token_hash, created_at) VALUES ('Living room wall', 'wall', 'hash-new', $1)`, at)
	foundationExec(ctx, t, db,
		`INSERT INTO star_ledger (kind, amount, created_at) VALUES ('adjust', -2, $1), ('adjust', 4, $1)`, at)
}

// The rows a migration inserts are product, not sample data.
func TestFoundationMigrationsInsertTheirRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	// Each statement divides by zero unless the expected rows are there.
	checks := map[string]string{
		"one settings row with the defaults": `
			SELECT 1 / count(*) FROM household_settings
			WHERE id = 1 AND timezone = 'America/Chicago' AND reset_weekday = 7
			  AND dinner_time = '18:00' AND idle_seconds = 90`,
		"three pillars in order": `
			SELECT 1 / (count(*) / 3) FROM pillars
			WHERE (key, name, long_name, sort_order) IN (
				('financial', 'Financial', 'Financial health', 1),
				('physical', 'Physical', 'Physical health', 2),
				('relational', 'Relational', 'Relational health', 3))
			  AND description <> ''`,
		"the star rules": `
			SELECT 1 / count(*) FROM star_rules
			WHERE id = 1 AND stars_per_weekly_job = 1 AND stars_per_monthly_job = 3 AND spin_cost = 20`,
		"an empty star bank": `SELECT 1 / count(*) FROM star_bank WHERE id = 1 AND balance = 0`,
	}
	for name, sql := range checks {
		t.Run(name, func(t *testing.T) {
			if err := db.ExecForTest(ctx, sql); err != nil {
				t.Fatal(err)
			}
		})
	}
}
