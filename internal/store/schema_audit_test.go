package store_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestDeletingAStandInExcusesTheJob checks that the trip's row stays, with
// no stand-in, which is how a job is excused.
func TestDeletingAStandInExcusesTheJob(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	kid := foundationPerson(t, db, "Fi", "kid", 0)
	standIn := foundationPerson(t, db, "Sam", "parent", 1)
	foundationExec(ctx, t, db, `
		INSERT INTO chore_jobs (person_id, title, cadence, stars, created_at, updated_at)
		VALUES ($1, 'Dishes', 'daily', 1, $2, $2)`, kid.ID, foundationAt)
	foundationExec(ctx, t, db, `
		INSERT INTO chore_trips (person_id, first_day, last_day, created_at, updated_at)
		VALUES ($1, '2026-12-14', '2026-12-16', $2, $2)`, kid.ID, foundationAt)
	foundationExec(ctx, t, db, `
		INSERT INTO chore_trip_jobs (trip_id, job_id, stand_in_id)
		SELECT t.id, j.id, $1 FROM chore_trips t, chore_jobs j`, standIn.ID)
	foundationExec(ctx, t, db, `DELETE FROM people WHERE id = $1`, standIn.ID)

	rows, err := db.RowsForTest(ctx, `SELECT CASE WHEN stand_in_id IS NULL THEN 'excused' ELSE 'held' END FROM chore_trip_jobs`)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0][0] != "excused" {
		t.Fatalf("trip rows after the stand-in went = %v, want one with no stand-in", rows)
	}
}

// TestJSONBColumnsAreChecked feeds the three columns a value of the wrong
// shape or size.
func TestJSONBColumnsAreChecked(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	foundationExec(ctx, t, db, `INSERT INTO boards (key, updated_at) VALUES ('t', $1)`, foundationAt)
	foundationExec(ctx, t, db, `INSERT INTO board_items (board_key, position, item_id, widget, cols, rows) VALUES ('t', 0, 'a', 'x.y', 1, 1)`)
	tests := []struct {
		name, sql string
		args      []any
	}{
		{"boards.schedule not an object", `UPDATE boards SET schedule = '[1]'`, nil},
		{"boards.schedule too big", `UPDATE boards SET schedule = jsonb_build_object('x', repeat('a', 2000))`, nil},
		{"board_items.schedule not an object", `UPDATE board_items SET schedule = '"x"'`, nil},
		{"worker_state.data not an object", `INSERT INTO worker_state (name, last_run_at, data) VALUES ('t', $1, '[]')`, []any{foundationAt}},
		{"worker_state.data too big", `INSERT INTO worker_state (name, last_run_at, data) VALUES ('t', $1, jsonb_build_object('x', repeat('a', 20000)))`, []any{foundationAt}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := store.Exec(ctx, db, tc.name, tc.sql, tc.args...); err == nil {
				t.Fatal("the schema took it")
			}
		})
	}
}
