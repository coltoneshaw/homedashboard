package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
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
			INSERT INTO chore_ticks (job_id, period_start, person_id, ticked_by_id, ticked_on, star_entry_id, stars, created_at)
			SELECT j.id, '2026-12-14', j.person_id, j.person_id, '2026-12-14', e.id, e.amount, $1
			FROM chore_jobs j, star_ledger e WHERE e.kind = 'earn'`, at)
	})
	// 00045_chore_trips.sql: a trip of the kid's with the job handed over.
	registerRoundTrip("45_chore_trips", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := foundationAt
		foundationExec(ctx, t, db, `
			INSERT INTO chore_trips (person_id, title, first_day, last_day, created_at, updated_at)
			SELECT p.id, 'Round trip', '2026-12-14', '2026-12-16', $1, $1 FROM people p WHERE p.name = 'Round Trip Kid'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO chore_trip_jobs (trip_id, job_id, stand_in_id)
			SELECT t.id, j.id, j.person_id FROM chore_trips t, chore_jobs j`)
	})
}

// A person is not away twice at once, and the family is not either: the
// schema refuses it.
func TestChoreTripsCannotOverlapInTheSchema(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := foundationAt
	if _, err := db.PersonCreate(ctx, store.PersonParams{Name: "Fi", Initial: "F", Color: "#7b5cd6", Role: "kid"}); err != nil {
		t.Fatal(err)
	}
	insert := func(who, first, last string) error {
		return db.ExecForTest(ctx, `
			INSERT INTO chore_trips (person_id, first_day, last_day, created_at, updated_at)
			SELECT `+who+`, $1::date, $2::date, $3, $3`, first, last, at)
	}
	one := `(SELECT id FROM people WHERE name = 'Fi')`
	tests := []struct {
		name, who, first, last string
		conflict               bool
	}{
		{"the first", one, "2026-12-14", "2026-12-16", false},
		{"the day it ends", one, "2026-12-16", "2026-12-17", true},
		{"inside", one, "2026-12-15", "2026-12-15", true},
		{"the day after", one, "2026-12-17", "2026-12-18", false},
		{"the family at the same time", "NULL::bigint", "2026-12-14", "2026-12-16", false},
		{"the family twice", "NULL::bigint", "2026-12-15", "2026-12-20", true},
	}
	for _, tt := range tests {
		err := insert(tt.who, tt.first, tt.last)
		if (err != nil) != tt.conflict {
			t.Fatalf("%s: err = %v, want refused %v", tt.name, err, tt.conflict)
		}
	}
}
