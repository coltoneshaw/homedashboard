package store_test

import (
	"context"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("86_fitness", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_plan_days (person_id, weekday, kind)
			VALUES ((SELECT id FROM people ORDER BY id LIMIT 1), 2, 'run')`)
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_workouts (id, person_id, day, kind, title, hundredth_miles, seconds, created_at)
			OVERRIDING SYSTEM VALUE
			VALUES (9001, (SELECT id FROM people ORDER BY id LIMIT 1), '2026-12-15', 'run', 'Round trip run', 300, 2700, $1),
			       (9002, (SELECT id FROM people ORDER BY id LIMIT 1), '2026-12-16', 'lift', 'Round trip lift', NULL, NULL, $1)`, foundationAt)
		foundationExec(ctx, t, db, `INSERT INTO fitness_splits (workout_id, mile, seconds) VALUES (9001, 1, 900)`)
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_sets (workout_id, lift_order, lift, set_no, reps, tenths)
			VALUES (9002, 1, 'Squat', 1, 5, 1350)`)
	})
}

func init() {
	registerRoundTrip("90_fitness_strava", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_workouts (id, person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id, seeded)
			OVERRIDING SYSTEM VALUE
			VALUES (9003, (SELECT id FROM people ORDER BY id LIMIT 1), '2026-12-17', 'run', 'Strava run', 310, 2790, $1, 'strava', '777', FALSE),
			       (9004, (SELECT id FROM people ORDER BY id LIMIT 1), '2026-12-18', 'lift', 'Seeded lift', NULL, NULL, $1, 'hand', NULL, TRUE)`, foundationAt)
	})
}

func init() {
	registerRoundTrip("113_fitness_source_id", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		// Its own health row, so Down has one to turn into a row typed by hand.
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_workouts (id, person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id)
			OVERRIDING SYSTEM VALUE
			VALUES (9009, (SELECT id FROM people ORDER BY id LIMIT 1), '2026-12-20', 'run', 'Phone run', 200, 1200, $1, 'health', 'ABC-1')`, foundationAt)
	})
}

func init() {
	registerRoundTrip("92_fitness_edit", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_workouts (id, person_id, day, kind, title, hundredth_miles, seconds, created_at, note)
			OVERRIDING SYSTEM VALUE
			VALUES (9005, (SELECT id FROM people ORDER BY id LIMIT 1), '2026-12-19', 'lift', 'Core', NULL, NULL, $1, 'Felt strong')`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_sets (workout_id, lift_order, lift, set_no, reps, seconds, tenths)
			VALUES (9005, 1, 'Pull-up', 1, 8, NULL, 0), (9005, 2, 'Plank', 1, NULL, 60, 0)`)
	})
}

func init() {
	registerRoundTrip("109_fitness_sessions", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		person := `(SELECT id FROM people ORDER BY id LIMIT 1)`
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_sessions (id, person_id, regular_id, title, started_at, touched_at)
			OVERRIDING SYSTEM VALUE
			VALUES (9201, `+person+`, NULL, 'Workout A', $1, $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_session_sets (session_id, set_no, lift_order, lift, reps, seconds, tenths, done)
			VALUES (9201, 1, 1, 'Squat', 5, NULL, 2250, TRUE), (9201, 2, 2, 'Plank', NULL, 60, 0, FALSE)`)
	})
	registerRoundTrip("99_fitness_warmup_sets", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `INSERT INTO fitness_sets (workout_id, lift_order, lift, set_no, reps, tenths, is_warmup) VALUES (9002, 1, 'Squat', 2, 5, 450, TRUE)`)
		foundationExec(ctx, t, db, `INSERT INTO fitness_session_sets (session_id, set_no, lift_order, lift, reps, tenths, is_warmup) VALUES (9201, 3, 1, 'Squat', 5, 450, TRUE)`)
	})
	registerRoundTrip("94_fitness_regulars", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		person := `(SELECT id FROM people ORDER BY id LIMIT 1)`
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_regulars (id, person_id, name, kind, planned_hundredth_miles, created_at)
			OVERRIDING SYSTEM VALUE
			VALUES (9101, `+person+`, 'Long run', 'run', 600, $1), (9102, `+person+`, 'Workout A', 'lift', NULL, $1)`, foundationAt)
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_regular_lifts (regular_id, position, exercise, sets, reps, seconds, tenths, step_tenths)
			VALUES (9102, 1, 'Squat', 5, 5, NULL, 2250, 50), (9102, 2, 'Plank', 3, NULL, 60, 0, 0)`)
		foundationExec(ctx, t, db, `INSERT INTO fitness_plan_days (person_id, weekday, kind, regular_id) VALUES (`+person+`, 5, 'run', 9101)`)
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_workouts (id, person_id, day, kind, title, hundredth_miles, seconds, created_at, regular_id)
			OVERRIDING SYSTEM VALUE
			VALUES (9006, `+person+`, '2026-12-20', 'run', 'Long run', 600, 5400, $1, 9101)`, foundationAt)
	})
}

func init() {
	registerRoundTrip("97_fitness_other", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO fitness_workouts (id, person_id, day, kind, title, hundredth_miles, seconds, created_at, counts_toward_plan)
			OVERRIDING SYSTEM VALUE
			VALUES (9007, (SELECT id FROM people ORDER BY id LIMIT 1), '2026-12-21', 'other', 'Yoga', NULL, 2700, $1, TRUE),
			       (9008, (SELECT id FROM people ORDER BY id LIMIT 1), '2026-12-22', 'other', 'Swim', NULL, 1800, $1, FALSE)`, foundationAt)
	})
}

func TestFitnessSchemaRefusesBadRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	foundationSeedCore(ctx, t, db)
	person := `(SELECT id FROM people ORDER BY id LIMIT 1)`
	foundationExec(ctx, t, db, `
		INSERT INTO fitness_workouts (id, person_id, day, kind, title, hundredth_miles, seconds, created_at)
		OVERRIDING SYSTEM VALUE VALUES (1, `+person+`, '2026-12-15', 'run', '', 100, 600, $1)`, foundationAt)
	foundationExec(ctx, t, db, `
		INSERT INTO fitness_workouts (id, person_id, day, kind, title, hundredth_miles, seconds, created_at, source_id)
		OVERRIDING SYSTEM VALUE VALUES (2, `+person+`, '2026-12-15', 'run', '', 100, 600, $1, '4242')`, foundationAt)
	foundationExec(ctx, t, db, `
		INSERT INTO fitness_workouts (id, person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id)
		OVERRIDING SYSTEM VALUE VALUES (3, `+person+`, '2026-12-15', 'run', '', 100, 600, $1, 'health', 'ABC-1')`, foundationAt)

	// The rows above named their ids, so the ones below start clear of them.
	foundationExec(ctx, t, db, `ALTER TABLE fitness_workouts ALTER COLUMN id RESTART WITH 1000`)

	// A health id is one person's: another may hold the same one, and a
	// Strava number on a health row is not Strava's.
	for _, sql := range []string{
		`INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id) VALUES ((SELECT id FROM people ORDER BY id DESC LIMIT 1), '2026-12-15', 'run', '', 100, 600, now(), 'health', 'ABC-1')`,
		`INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id) VALUES (` + person + `, '2026-12-15', 'run', '', 100, 600, now(), 'health', '4242')`,
	} {
		if err := db.ExecForTest(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	// Two regulars, of the first person: a run (10) and a lift (11).
	foundationExec(ctx, t, db, `
		INSERT INTO fitness_regulars (id, person_id, name, kind, created_at) OVERRIDING SYSTEM VALUE
		VALUES (10, `+person+`, 'Easy run', 'run', $1), (11, `+person+`, 'Workout A', 'lift', $1)`, foundationAt)

	cases := []struct{ name, sql string }{
		{"a plan day of weekday 8", `INSERT INTO fitness_plan_days (person_id, weekday, kind) VALUES (` + person + `, 8, 'run')`},
		{"a plan day of weekday 0", `INSERT INTO fitness_plan_days (person_id, weekday, kind) VALUES (` + person + `, 0, 'run')`},
		{"a plan day of another kind", `INSERT INTO fitness_plan_days (person_id, weekday, kind) VALUES (` + person + `, 1, 'swim')`},
		{"a run with no distance", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at) VALUES (` + person + `, '2026-12-15', 'run', '', NULL, 600, now())`},
		{"a run with no time", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at) VALUES (` + person + `, '2026-12-15', 'run', '', 100, NULL, now())`},
		{"a lift with a distance", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at) VALUES (` + person + `, '2026-12-15', 'lift', '', 100, 600, now())`},
		{"a run of no distance", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at) VALUES (` + person + `, '2026-12-15', 'run', '', 0, 600, now())`},
		{"a title over 60 characters", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at) VALUES (` + person + `, '2026-12-15', 'lift', repeat('x', 61), NULL, NULL, now())`},
		{"a strava workout with no strava id", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source) VALUES (` + person + `, '2026-12-15', 'run', '', 100, 600, now(), 'strava')`},
		{"a workout from somewhere else", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source) VALUES (` + person + `, '2026-12-15', 'run', '', 100, 600, now(), 'garmin')`},
		{"a seeded workout with a strava id", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source_id, seeded) VALUES (` + person + `, '2026-12-15', 'run', '', 100, 600, now(), '5', TRUE)`},
		{"a seeded strava workout", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id, seeded) VALUES (` + person + `, '2026-12-15', 'run', '', 100, 600, now(), 'strava', '5', TRUE)`},
		{"a health workout with no source id", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source) VALUES (` + person + `, '2026-12-15', 'run', '', 100, 600, now(), 'health')`},
		{"an empty source id", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id) VALUES (` + person + `, '2026-12-15', 'run', '', 100, 600, now(), 'health', '')`},
		{"a source id over 100 characters", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id) VALUES (` + person + `, '2026-12-15', 'run', '', 100, 600, now(), 'health', repeat('x', 101))`},
		{"a health id twice for one person", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id) VALUES (` + person + `, '2026-12-16', 'run', '', 100, 600, now(), 'health', 'ABC-1')`},
		{"a second workout with one strava id", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source_id) VALUES (` + person + `, '2026-12-16', 'run', '', 100, 600, now(), '4242')`},
		{"one strava id for a second person", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, source, source_id) VALUES ((SELECT id FROM people ORDER BY id DESC LIMIT 1), '2026-12-16', 'run', '', 100, 600, now(), 'strava', '4242')`},
		{"a note over 500 characters", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, note) VALUES (` + person + `, '2026-12-15', 'lift', '', NULL, NULL, now(), repeat('x', 501))`},
		{"a set with reps and seconds", `INSERT INTO fitness_sets (workout_id, lift_order, lift, set_no, reps, seconds, tenths) VALUES (1, 1, 'Plank', 1, 5, 30, 0)`},
		{"a set with neither", `INSERT INTO fitness_sets (workout_id, lift_order, lift, set_no, reps, seconds, tenths) VALUES (1, 1, 'Plank', 1, NULL, NULL, 0)`},
		{"a timed set of 0 seconds", `INSERT INTO fitness_sets (workout_id, lift_order, lift, set_no, reps, seconds, tenths) VALUES (1, 1, 'Plank', 1, NULL, 0, 0)`},
		{"a regular with no name", `INSERT INTO fitness_regulars (person_id, name, kind, created_at) VALUES (` + person + `, '', 'run', now())`},
		{"a regular of another kind", `INSERT INTO fitness_regulars (person_id, name, kind, created_at) VALUES (` + person + `, 'Swim', 'swim', now())`},
		{"a regular lift with a distance", `INSERT INTO fitness_regulars (person_id, name, kind, planned_hundredth_miles, created_at) VALUES (` + person + `, 'Lifts', 'lift', 300, now())`},
		{"two regulars named alike", `INSERT INTO fitness_regulars (person_id, name, kind, created_at) VALUES (` + person + `, 'EASY RUN', 'run', now())`},
		{"a regular exercise with reps and seconds", `INSERT INTO fitness_regular_lifts (regular_id, position, exercise, sets, reps, seconds, tenths, step_tenths) VALUES (11, 1, 'Plank', 3, 5, 60, 0, 0)`},
		{"a regular exercise with neither", `INSERT INTO fitness_regular_lifts (regular_id, position, exercise, sets, reps, seconds, tenths, step_tenths) VALUES (11, 1, 'Plank', 3, NULL, NULL, 0, 0)`},
		{"a regular exercise of 21 sets", `INSERT INTO fitness_regular_lifts (regular_id, position, exercise, sets, reps, seconds, tenths, step_tenths) VALUES (11, 1, 'Squat', 21, 5, NULL, 100, 50)`},
		{"a plan day naming another person's regular", `INSERT INTO fitness_plan_days (person_id, weekday, kind, regular_id) VALUES ((SELECT id FROM people ORDER BY id DESC LIMIT 1), 3, 'run', 10)`},
		{"a workout naming another person's regular", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, regular_id) VALUES ((SELECT id FROM people ORDER BY id DESC LIMIT 1), '2026-12-15', 'run', '', 100, 600, now(), 10)`},
		{"an other with no minutes", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at) VALUES (` + person + `, '2026-12-15', 'other', 'Yoga', NULL, NULL, now())`},
		{"an other with miles", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at) VALUES (` + person + `, '2026-12-15', 'other', 'Yoga', 100, 600, now())`},
		{"an other with no name", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at) VALUES (` + person + `, '2026-12-15', 'other', '', NULL, 600, now())`},
		{"an other naming a regular", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, regular_id) VALUES (` + person + `, '2026-12-15', 'other', 'Yoga', NULL, 600, now(), 10)`},
		{"a run that counts toward the plan", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, counts_toward_plan) VALUES (` + person + `, '2026-12-15', 'run', '', 100, 600, now(), TRUE)`},
		{"a lift that counts toward the plan", `INSERT INTO fitness_workouts (person_id, day, kind, title, hundredth_miles, seconds, created_at, counts_toward_plan) VALUES (` + person + `, '2026-12-15', 'lift', '', NULL, NULL, now(), TRUE)`},
		{"a split of mile 0", `INSERT INTO fitness_splits (workout_id, mile, seconds) VALUES (1, 0, 600)`},
		{"a set of no reps", `INSERT INTO fitness_sets (workout_id, lift_order, lift, set_no, reps, tenths) VALUES (1, 1, 'Squat', 1, 0, 100)`},
		{"a set of a negative weight", `INSERT INTO fitness_sets (workout_id, lift_order, lift, set_no, reps, tenths) VALUES (1, 1, 'Squat', 1, 5, -1)`},
		{"a set with no lift name", `INSERT INTO fitness_sets (workout_id, lift_order, lift, set_no, reps, tenths) VALUES (1, 1, '', 1, 5, 100)`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if err := db.ExecForTest(ctx, c.sql); err == nil {
				t.Fatal("the schema kept it")
			}
		})
	}
}
