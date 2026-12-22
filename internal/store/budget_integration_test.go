package store_test

import (
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestTheOldBudgetConnectionIsDeleted checks migration 00031: the YNAB
// connection made under the old `budget` key goes, and `ynab` is untouched.
func TestTheOldBudgetConnectionIsDeleted(t *testing.T) {
	t.Parallel()
	db := storetest.OpenUnmigrated(t)
	ctx := t.Context()

	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
	}
	// Back to just before the cleanup, then seed as an old deploy would be.
	if err := db.MigrateDownTo(ctx, nil, 30); err != nil {
		t.Fatal(err)
	}
	person, err := db.PersonCreate(ctx, store.PersonParams{Name: "Colton", Initial: "C", Color: "#7b5cd6", Role: "parent"})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"budget", "ynab"} {
		foundationExec(ctx, t, db, `
			INSERT INTO integrations (integration_key, settings, failure, updated_at) VALUES ($1, '{}', '', $2)`,
			key, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO integration_accounts
				(integration_key, person_id, refresh_token_sealed, scopes, authorized_at, failure, created_at, updated_at)
			VALUES ($1, $2, 'sealed', 'read-only', $3, '', $3, $3)`, key, person.ID, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO integration_authorizations (integration_key, person_id, state_hash, valid_until, created_at)
			VALUES ($1, $2, $3, $4, $4)`, key, person.ID, "hash-"+key, foundationAt)
	}

	// 00031 and every migration after it, so a later one does not break this.
	if n, err := db.Migrate(ctx, nil); err != nil || n < 1 {
		t.Fatalf("migrate: applied %d, err %v", n, err)
	}

	count := func(table, key string) int {
		t.Helper()
		rows, err := db.RowsForTest(ctx, `SELECT count(*)::text FROM `+table+` WHERE integration_key = $1`, key)
		if err != nil || len(rows) != 1 {
			t.Fatalf("count %s: %v", table, err)
		}
		n, err := strconv.Atoi(rows[0][0])
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	for _, table := range []string{"integrations", "integration_accounts", "integration_authorizations"} {
		if got := count(table, "budget"); got != 0 {
			t.Errorf("%s still has %d budget rows", table, got)
		}
		if got := count(table, "ynab"); got != 1 {
			t.Errorf("%s has %d ynab rows, want 1", table, got)
		}
	}

	// A database that never had `budget` is left alone: running it again is a no-op.
	if err := db.MigrateDownTo(ctx, nil, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got := count("integration_accounts", "ynab"); got != 1 {
		t.Errorf("ynab account after a second run: %d, want 1", got)
	}
}
