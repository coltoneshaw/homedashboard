package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	// 00029_goals.sql: a row in each of its six tables, so the round trip
	// runs its Down over rows. A list of steps is the one shape that puts a
	// row in all six: a container, a goal in it, the kid on the goal, the
	// kid's track, a step, and an entry that ticks the step.
	registerRoundTrip("29_goals", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := foundationAt
		foundationExec(ctx, t, db, `
			INSERT INTO goal_containers (depth, name, created_at, updated_at)
			VALUES (1, 'Round trip', $1, $1)`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goals (container_id, title, type_key, shape, unit_kind, frame, start_on, due_on, rhythm,
				audience, tracking, created_at, updated_at)
			SELECT c.id, 'Round trip list', 'checklist', 'steps', 'none', 'by_date', '2026-12-01', '2026-12-31', 'each',
				'people', 'each', $1, $1
			FROM goal_containers c WHERE c.name = 'Round trip'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_people (goal_id, person_id, role, created_at, updated_at)
			SELECT g.id, p.id, 'owner', $1, $1
			FROM goals g, people p WHERE g.title = 'Round trip list' AND p.name = 'Round Trip Kid'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_tracks (goal_id, person_id, created_at, updated_at)
			SELECT gp.goal_id, gp.person_id, $1, $1 FROM goal_people gp`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_steps (goal_id, title, created_at, updated_at)
			SELECT g.id, 'Pack the bag', $1, $1 FROM goals g WHERE g.title = 'Round trip list'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_entries (goal_id, track_id, step_id, on_date, value_milli, person_id, recorded_by_id,
				created_at, updated_at)
			SELECT s.goal_id, tr.id, s.id, '2026-12-14', 1000, tr.person_id, tr.person_id, $1, $1
			FROM goal_steps s JOIN goal_tracks tr ON tr.goal_id = s.goal_id`, at)
	})
}

func init() {
	// 00030_goal_changes.sql: a row in each of its three tables, on the rows
	// the 00029 seeder made: a revision of a target, a skipped week of the
	// goal for the kid, and an edit that holds all eight old and new columns.
	// The goal's container also gets a child, so the depth key rolls back
	// over a row that uses it.
	registerRoundTrip("30_goal_changes", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := foundationAt
		foundationExec(ctx, t, db, `
			INSERT INTO goal_containers (parent_container_id, depth, name, created_at, updated_at)
			SELECT c.id, 2, 'Round trip inner', $1, $1 FROM goal_containers c WHERE c.name = 'Round trip'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_revisions (goal_id, track_id, field, old_milli, new_milli, effective_on, reason, created_at)
			SELECT tr.goal_id, tr.id, 'target_milli', 5000, 8000, '2026-12-15', 'Aim higher', $1
			FROM goal_tracks tr`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_skips (goal_id, person_id, from_on, to_on, kind, reason, created_at)
			SELECT tr.goal_id, tr.person_id, '2026-12-14', '2026-12-20', 'skip', 'Away at camp', $1
			FROM goal_tracks tr`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_skips (person_id, from_on, to_on, kind, created_at)
			SELECT tr.person_id, '2026-12-21', '2026-12-27', 'away', $1 FROM goal_tracks tr`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_entry_edits (entry_id, action, old_on_date, new_on_date, old_value_milli, new_value_milli,
				old_note, new_note, old_detail, new_detail, changed_by_id, created_at)
			SELECT e.id, 'edit', '2026-12-14', '2026-12-13', 1000, 1000, '', 'a day earlier', '{}', '{}',
				e.person_id, $1
			FROM goal_entries e`, at)
	})
}

func init() {
	// 00031_goal_resets.sql: a row in each of its three tables, on the goal
	// and track the 00029 seeder made: a finished reset, a check-in on the
	// goal, and what its track showed.
	registerRoundTrip("31_goal_resets", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := foundationAt
		foundationExec(ctx, t, db, `
			INSERT INTO goal_resets (week_monday, finished_at, created_at, updated_at)
			VALUES ('2026-12-14', $1, $1, $1)`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_checkins (reset_id, goal_id, note, created_at, updated_at)
			SELECT r.id, g.id, 'A good week', $1, $1
			FROM goal_resets r, goals g WHERE g.title = 'Round trip list'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_checkin_tracks (checkin_id, track_id, health_seen, percent_seen, created_at)
			SELECT c.id, tr.id, 'on_track', 50, $1
			FROM goal_checkins c JOIN goal_tracks tr ON tr.goal_id = c.goal_id`, at)
	})
}
