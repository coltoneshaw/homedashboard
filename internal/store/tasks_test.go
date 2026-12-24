package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	// 00058_tasks.sql and 00081_tasks_done_at.sql: a task of the kid's, made by them and ticked.
	registerRoundTrip("58_tasks", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO tasks (title, person_id, created_by_id, done_on, done_by_id, done_at, created_at, updated_at)
			SELECT 'Round trip task', p.id, p.id, '2026-12-14', p.id, $1, $1, $1 FROM people p WHERE p.name = 'Round Trip Kid'`, foundationAt)
	})
}
