package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	// 00041_chores.sql: a job and a tick of it, which needs the earn entry
	// foundationSeedShared wrote (so this runs after it, as "41" sorts after
	// the foundation's names).
	registerRoundTrip("41_chores", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := foundationAt
		foundationExec(ctx, t, db, `
			INSERT INTO chore_jobs (title, cadence, person_id, stars, created_at, updated_at)
			SELECT 'Round trip job', 'daily', p.id, 1, $1, $1 FROM people p WHERE p.name = 'Round Trip Kid'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO chore_ticks (job_id, period_start, person_id, ticked_by_id, ticked_on, star_entry_id, created_at)
			SELECT j.id, '2026-12-14', j.person_id, j.person_id, '2026-12-14', e.id, $1
			FROM chore_jobs j, star_ledger e WHERE e.kind = 'earn'`, at)
	})
}
