package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	// 00041_chores.sql: a job of each of the old cadences (00123 made them
	// rules) and a tick of each, which needs the earn entry
	// foundationSeedShared wrote (so this runs after it, as "41" sorts after
	// the foundation's names).
	registerRoundTrip("41_chores", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := foundationAt
		foundationExec(ctx, t, db, `
			INSERT INTO chore_jobs (title, person_id, stars, created_at, updated_at, starts_on, repeat_every, repeat_interval, repeat_weekdays)
			SELECT r.title, CASE WHEN r.every IS NULL THEN NULL ELSE p.id END, 1, $1, $1,
			       CASE WHEN r.every IS NULL THEN NULL ELSE DATE '2026-12-01' END, r.every,
			       CASE WHEN r.every IS NULL THEN NULL ELSE 1 END, r.weekdays
			FROM people p, (VALUES ('Round trip daily', 'day', NULL::smallint), ('Round trip weekly', 'week', NULL),
			    ('Round trip on Thursday', 'week', 8), ('Round trip monthly', 'month', NULL),
			    ('Round trip once', NULL, NULL)) AS r(title, every, weekdays)
			WHERE p.name = 'Round Trip Kid'`, at)
		// Each tick has its own star entry; the earn row foundation made is the daily one's.
		foundationExec(ctx, t, db, `
			INSERT INTO star_ledger (kind, amount, person_id, source, source_ref, created_at)
			SELECT 'earn', 1, p.id, 'test', 'round-trip:' || j.id, $1
			FROM chore_jobs j, people p WHERE p.name = 'Round Trip Kid' AND j.repeat_every IS DISTINCT FROM 'day'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO chore_ticks (job_id, period_start, occurs_on, person_id, ticked_by_id, ticked_on, star_entry_id, stars, created_at)
			SELECT j.id, CASE WHEN j.repeat_every = 'month' THEN DATE '2026-12-01' ELSE DATE '2026-12-14' END,
			       CASE WHEN j.repeat_weekdays = 8 THEN DATE '2026-12-17' WHEN j.repeat_every = 'week' THEN DATE '2026-12-20'
			            WHEN j.repeat_every = 'month' THEN DATE '2026-12-31' ELSE DATE '2026-12-14' END,
			       p.id, p.id, '2026-12-14', e.id, e.amount, $1
			FROM chore_jobs j, star_ledger e, people p
			WHERE p.name = 'Round Trip Kid' AND e.kind = 'earn'
			  AND CASE WHEN j.repeat_every = 'day' THEN e.source <> 'test' ELSE e.source_ref = 'round-trip:' || j.id END`, at)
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
			SELECT t.id, j.id, j.person_id FROM chore_trips t, chore_jobs j WHERE j.person_id IS NOT NULL`)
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
