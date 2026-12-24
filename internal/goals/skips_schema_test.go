package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func TestGoalSkipSchemaRefusesBadRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	at := db.Now()
	fam := aFamily(t, db)
	g := aHabit(t, db)
	if _, err := insertSkip(ctx, db, skipRow{GoalID: g.Goal.ID, FromOn: fixtureDay, ToOn: fixtureDay.AddDays(6)}, at); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, want, sql string
		args            []any
	}{
		{"the same window for everyone twice", "goal_skips_window_key", `
			INSERT INTO goal_skips (goal_id, from_on, to_on, created_at) VALUES ($2, '2027-01-04', '2027-01-10', $1)`, []any{g.Goal.ID}},
		{"a last day before the first", "goal_skips_days_check", `
			INSERT INTO goal_skips (goal_id, from_on, to_on, created_at) VALUES ($2, '2027-01-10', '2027-01-04', $1)`, []any{g.Goal.ID}},
		{"a kind it does not know", "goal_skips_kind_check", `
			INSERT INTO goal_skips (goal_id, from_on, to_on, kind, created_at) VALUES ($2, '2027-01-11', '2027-01-17', 'away', $1)`, []any{g.Goal.ID}},
		{"a reason over 80 characters", "goal_skips_reason_check", `
			INSERT INTO goal_skips (goal_id, from_on, to_on, reason, created_at) VALUES ($2, '2027-01-11', '2027-01-17', repeat('r', 81), $1)`, []any{g.Goal.ID}},
		{"a paused gap someone made", "goal_skips_paused_check", `
			INSERT INTO goal_skips (goal_id, from_on, to_on, kind, created_by_id, created_at) VALUES ($2, '2027-01-11', '2027-01-17', 'paused', $3, $1)`, []any{g.Goal.ID, fam.alex.ID}},
		{"a paused gap for one person", "goal_skips_paused_check", `
			INSERT INTO goal_skips (goal_id, person_id, from_on, to_on, kind, created_at) VALUES ($2, $3, '2027-01-11', '2027-01-17', 'paused', $1)`, []any{g.Goal.ID, fam.fi.ID}},
		{"a goal that is not there", "goal_skips_goal_id_fkey", `
			INSERT INTO goal_skips (goal_id, from_on, to_on, created_at) VALUES (999999, '2027-01-11', '2027-01-17', $1)`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			refusedFor(t, store.Exec(ctx, db, "bad row", tc.sql, append([]any{at}, tc.args...)...), tc.want)
		})
	}
}
