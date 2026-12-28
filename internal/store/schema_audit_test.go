package store_test

import (
	"strings"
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
		INSERT INTO chore_jobs (person_id, title, stars, created_at, updated_at, starts_on, repeat_every, repeat_interval)
		VALUES ($1, 'Dishes', 1, $2, $2, '2026-12-14', 'day', 1)`, kid.ID, foundationAt)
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
		{"board_items.show_when not an object", `UPDATE board_items SET show_when = '[1]'`, nil},
		{"board_items.show_when too big", `UPDATE board_items SET show_when = jsonb_build_object('x', repeat(md5('a'), 100))`, nil},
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

// enrollObjectNames lists the name of every constraint, index and sequence
// that belongs to the sign-in code table, whichever spelling the table has.
const enrollObjectNames = `
	SELECT c.conname FROM pg_constraint c
	WHERE c.conrelid = COALESCE(to_regclass('device_enroll_codes'), to_regclass('device_enrol_codes'))
	UNION ALL
	SELECT indexname FROM pg_indexes WHERE tablename IN ('device_enroll_codes', 'device_enrol_codes')
	UNION ALL
	SELECT relname FROM pg_class WHERE relkind = 'S' AND relname LIKE 'device_enr%'`

// TestEnrollCodeNamesFollowTheTable checks that migration 00053 renames
// everything named after the table, NOT NULL constraints included, and that
// its Down puts the old names back.
func TestEnrollCodeNamesFollowTheTable(t *testing.T) {
	t.Parallel()
	db := storetest.OpenUnmigrated(t)
	ctx := t.Context()
	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name         string
		down         bool
		want, unwant string
	}{
		{"up", false, "enroll_", "enrol_"},
		{"down", true, "enrol_", "enroll_"},
	}
	for _, tc := range tests {
		if tc.down {
			if err := db.MigrateDownTo(ctx, nil, 52); err != nil {
				t.Fatal(err)
			}
		}
		rows, err := db.RowsForTest(ctx, enrollObjectNames)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) < 10 {
			t.Fatalf("%s: only %d named objects found, want the key, index, sequence and five NOT NULLs", tc.name, len(rows))
		}
		for _, r := range rows {
			name := r[0]
			if !strings.Contains(name, tc.want) || strings.Contains(name, tc.unwant) {
				t.Errorf("%s: %q should contain %q and not %q", tc.name, name, tc.want, tc.unwant)
			}
		}
	}
}
