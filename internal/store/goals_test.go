package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

func init() {
	// 00034_goals.sql: a row in each of its six tables, so the round trip
	// runs its Down over rows. A list of steps is the one shape that puts a
	// row in all six: a container, a goal in it, the kid on the goal, the
	// kid's track, a step, and an entry that ticks the step.
	registerRoundTrip("34_goals", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := foundationAt
		foundationExec(ctx, t, db, `
			INSERT INTO goal_containers (depth, name, created_at, updated_at)
			VALUES (1, 'Round trip', $1, $1)`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_series (container_id)
			SELECT c.id FROM goal_containers c WHERE c.name = 'Round trip'`)
		foundationExec(ctx, t, db, `
			INSERT INTO goals (container_id, series_id, title, type_key, shape, unit_kind, frame, start_on, due_on, rhythm,
				audience, tracking, created_at, updated_at)
			SELECT s.container_id, s.id, 'Round trip list', 'checklist', 'steps', 'none', 'by_date', '2026-12-01',
				'2026-12-31', 'each', 'people', 'each', $1, $1
			FROM goal_series s JOIN goal_containers c ON c.id = s.container_id WHERE c.name = 'Round trip'`, at)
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
	// 00117_goals_weekdays_each.sql: a habit on fixed days, so the Down runs
	// with a row the tighter check covers. Named 117 to run after 34_goals.
	registerRoundTrip("117_goals_weekdays_each", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			WITH s AS (INSERT INTO goal_series (container_id)
				SELECT c.id FROM goal_containers c WHERE c.name = 'Round trip' RETURNING id, container_id)
			INSERT INTO goals (container_id, series_id, title, type_key, shape, direction, counting, unit_kind, frame,
				start_on, period, weekdays, rhythm, audience, tracking, created_at, updated_at)
			SELECT s.container_id, s.id, 'Round trip fixed days', 'count', 'total', 'at_least', 'days', 'count',
				'repeating', '2026-12-01', 'week', 5, 'each', 'people', 'each', $1, $1
			FROM s`, foundationAt)
	})
	// 00088_goal_sources.sql: a count fed by an offer, with a live source,
	// one fed entry, and a hand entry the fed entry took the place of, so
	// the Down runs with every new column in use.
	registerRoundTrip("88_goal_sources", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := foundationAt
		foundationExec(ctx, t, db, `
			WITH s AS (INSERT INTO goal_series (container_id)
				SELECT c.id FROM goal_containers c WHERE c.name = 'Round trip' RETURNING id, container_id)
			INSERT INTO goals (container_id, series_id, title, type_key, shape, direction, counting, unit_kind, frame,
				start_on, rhythm, audience, tracking, created_at, updated_at)
			SELECT s.container_id, s.id, 'Round trip fed', 'plants.waterings', 'total', 'at_least', 'days', 'count',
				'open', '2026-12-01', 'week', 'household', 'shared', $1, $1
			FROM s`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_tracks (goal_id, created_at, updated_at)
			SELECT g.id, $1, $1 FROM goals g WHERE g.title = 'Round trip fed'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_sources (goal_id, offer_key, module, picked, reads_from, created_at, updated_at)
			SELECT g.id, 'plants.waterings', 'plants', '{"plant":["Fern"]}', '2026-12-01', $1, $1
			FROM goals g WHERE g.title = 'Round trip fed'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, origin, source_id, source_ref,
				created_at, updated_at)
			SELECT s.goal_id, tr.id, '2026-12-14', 1000, 'source', s.id, 'Fern:2026-12-14', $1, $1
			FROM goal_sources s JOIN goal_tracks tr ON tr.goal_id = s.goal_id`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_entries (goal_id, track_id, on_date, value_milli, voided_at, superseded_by_id,
				created_at, updated_at)
			SELECT e.goal_id, e.track_id, e.on_date, 1000, $1, e.id, $1, $1
			FROM goal_entries e WHERE e.origin = 'source'`, at)
	})
	// 00105_goal_revisions.sql: a target, a floor and a rhythm that were
	// replaced, so the Down runs with every field. Named 99 so that it runs
	// after 34_goals, whose rows it needs: seeders run in order of name.
	registerRoundTrip("99_goal_revisions", func(ctx context.Context, t *testing.T, db *store.DB) {
		at := foundationAt
		foundationExec(ctx, t, db, `
			INSERT INTO goal_revisions (goal_id, track_id, effective_on, field, old_milli, old_is_empty, created_at)
			SELECT tr.goal_id, tr.id, '2026-12-21', 'target_milli', 5000, false, $1 FROM goal_tracks tr LIMIT 1`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_revisions (goal_id, track_id, effective_on, field, old_milli, old_is_empty, created_at)
			SELECT tr.goal_id, tr.id, '2026-12-21', 'floor_milli', NULL, true, $1 FROM goal_tracks tr LIMIT 1`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_revisions (goal_id, effective_on, field, old_text, created_at)
			SELECT g.id, '2026-12-28', 'rhythm', 'week', $1 FROM goals g LIMIT 1`, at)
	})
	// 00091_goal_skips.sql: a parent's skip of one week for one person, one
	// for everyone, and a paused gap, so the Down runs with every kind.
	registerRoundTrip("91_goal_skips", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		at := foundationAt
		foundationExec(ctx, t, db, `
			INSERT INTO goal_skips (goal_id, person_id, from_on, to_on, kind, reason, created_by_id, created_at)
			SELECT g.id, p.id, '2026-12-14', '2026-12-20', 'skip', 'Sick', p.id, $1
			FROM goals g, people p WHERE g.title = 'Round trip fed' ORDER BY p.id LIMIT 1`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_skips (goal_id, from_on, to_on, created_at)
			SELECT g.id, '2026-12-21', '2026-12-27', $1 FROM goals g WHERE g.title = 'Round trip fed'`, at)
		foundationExec(ctx, t, db, `
			INSERT INTO goal_skips (goal_id, from_on, to_on, kind, created_at)
			SELECT g.id, '2026-12-28', '2026-12-30', 'paused', $1 FROM goals g WHERE g.title = 'Round trip fed'`, at)
	})
}
