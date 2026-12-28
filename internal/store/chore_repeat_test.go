package store_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// A job's cadence could change while its ticks stayed, so the repeat
// migration meets ticks of an earlier cadence beside the ones of the cadence
// now. Up keeps every tick: one of the cadence now is for its due day, any
// other for its own period_start, and two for one day in different blocks
// both stay. Down keeps every tick too: where a rule came round more than once
// a block, the first keeps the block and each other moves to its own day or
// the nearest free one before.
func TestChoreRepeatMigrationKeepsEveryTick(t *testing.T) {
	t.Parallel()
	type tk struct{ period, occurs string }
	tests := []struct {
		name    string
		cadence string
		due     any
		periods []string
		// up is each tick's period and occurs_on after Up, by period.
		up []tk
		// rule and later are set after Up: a rule that comes round more than
		// once a week and ticks made under it.
		rule  bool
		later []tk
		// down is each tick's period_start after Down, by id.
		down []string
	}{
		{
			name: "daily then monthly, three ticks in one month", cadence: "monthly", due: nil,
			periods: []string{"2026-11-01", "2026-11-02", "2026-11-03"},
			up:      []tk{{"2026-11-01", "2026-11-30"}, {"2026-11-02", "2026-11-02"}, {"2026-11-03", "2026-11-03"}},
			down:    []string{"2026-11-01", "2026-11-02", "2026-11-03"},
		},
		{
			name: "daily then weekly any day, a Monday tick and a Sunday tick", cadence: "weekly", due: nil,
			periods: []string{"2026-12-07", "2026-12-08", "2026-12-13"},
			up:      []tk{{"2026-12-07", "2026-12-13"}, {"2026-12-08", "2026-12-08"}, {"2026-12-13", "2026-12-13"}},
			down:    []string{"2026-12-07", "2026-12-08", "2026-12-13"},
		},
		{
			name: "weekly on Wednesday then weekly any day", cadence: "weekly", due: nil,
			periods: []string{"2026-11-30", "2026-12-07"},
			up:      []tk{{"2026-11-30", "2026-12-06"}, {"2026-12-07", "2026-12-13"}},
			down:    []string{"2026-11-30", "2026-12-07"},
		},
		{
			name: "weekly then monthly, a stale Monday on the month's last day", cadence: "monthly", due: nil,
			periods: []string{"2026-11-01", "2026-11-23", "2026-11-30"},
			up:      []tk{{"2026-11-01", "2026-11-30"}, {"2026-11-23", "2026-11-23"}, {"2026-11-30", "2026-11-30"}},
			down:    []string{"2026-11-01", "2026-11-23", "2026-11-30"},
		},
		{
			name: "Mon, Wed, Fri ticked in one week beside a stale Wednesday", cadence: "daily", due: nil,
			periods: []string{"2026-12-09"},
			up:      []tk{{"2026-12-09", "2026-12-09"}},
			rule:    true,
			later:   []tk{{"2026-12-07", "2026-12-07"}, {"2026-12-07", "2026-12-09"}, {"2026-12-07", "2026-12-11"}},
			// The Wednesday tick finds the stale Wednesday's block taken and takes Tuesday.
			down: []string{"2026-12-09", "2026-12-07", "2026-12-08", "2026-12-11"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			db, before := choreRepeatDB(t)
			ctx := t.Context()
			exec := func(sql string, args ...any) {
				t.Helper()
				if err := db.ExecForTest(ctx, sql, args...); err != nil {
					t.Fatal(err)
				}
			}
			rows := func(sql string) string {
				t.Helper()
				out, err := db.RowsForTest(ctx, sql)
				if err != nil {
					t.Fatal(err)
				}
				return fmt.Sprint(out)
			}
			kid, err := db.PersonCreate(ctx, store.PersonParams{Name: "Fi", Initial: "F", Color: "#7b5cd6", Role: "kid"})
			if err != nil {
				t.Fatal(err)
			}
			exec(`INSERT INTO chore_jobs (title, cadence, due_weekday, person_id, stars, created_at, updated_at)
			      VALUES ('Mop', $1, $2, $3, 2, '2026-11-01', '2026-11-01')`, tt.cadence, tt.due, kid.ID)
			tick := func(period string, occurs ...string) {
				t.Helper()
				exec(`INSERT INTO star_ledger (kind, amount, person_id, source, created_at) VALUES ('earn', 2, $1, 'test', now())`, kid.ID)
				// A tick is made on the day it is for.
				cols, vals, args := "", "", []any{period, kid.ID, period}
				if len(occurs) > 0 {
					cols, vals, args = ", occurs_on", ", $3", []any{period, kid.ID, occurs[0]}
				}
				exec(`INSERT INTO chore_ticks (job_id, period_start, person_id, ticked_on, star_entry_id, stars, created_at`+cols+`)
				      SELECT j.id, $1, $2, $3::date, (SELECT max(id) FROM star_ledger), 2, now()`+vals+` FROM chore_jobs j`, args...)
			}
			for _, p := range tt.periods {
				tick(p)
			}
			stars := `SELECT count(*)::text, sum(stars)::text FROM chore_ticks`
			was := rows(stars)

			if _, err := db.Migrate(ctx, nil); err != nil {
				t.Fatalf("up: %v", err)
			}
			var want []string
			for _, u := range tt.up {
				want = append(want, "["+u.period+" "+u.occurs+"]")
			}
			if got := rows(`SELECT period_start::text, occurs_on::text FROM chore_ticks ORDER BY period_start`); got != "["+strings.Join(want, " ")+"]" {
				t.Errorf("after up = %s, want [%s]", got, strings.Join(want, " "))
			}
			if got := rows(stars); got != was {
				t.Errorf("ticks and stars after up = %s, were %s", got, was)
			}
			if tt.rule {
				exec(`UPDATE chore_jobs SET repeat_every = 'week', repeat_weekdays = 21, starts_on = '2026-11-30'`)
			}
			for _, l := range tt.later {
				tick(l.period, l.occurs)
			}
			was = rows(stars)

			if err := db.MigrateDownTo(ctx, nil, before); err != nil {
				t.Fatalf("down: %v", err)
			}
			if got := rows(`SELECT period_start::text FROM chore_ticks ORDER BY id`); got != "[["+strings.Join(tt.down, "] [")+"]]" {
				t.Errorf("after down = %s, want %v", got, tt.down)
			}
			if got := rows(stars); got != was {
				t.Errorf("ticks and stars after down = %s, were %s", got, was)
			}
		})
	}
}

// choreRepeatDB is a database migrated to just before the repeat migration,
// and that migration's version before it.
func choreRepeatDB(t *testing.T) (*store.DB, int64) {
	t.Helper()
	db := storetest.OpenUnmigrated(t)
	ctx := t.Context()
	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
	}
	status, err := db.MigrationStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var this, before int64
	for _, m := range status {
		if strings.Contains(m.Name, "chore_repeat") {
			this = m.Version
		}
	}
	for _, m := range status {
		if m.Version < this && m.Version > before {
			before = m.Version
		}
	}
	if this == 0 || before == 0 {
		t.Fatalf("the repeat migration was not found in %+v", status)
	}
	if err := db.MigrateDownTo(ctx, nil, before); err != nil {
		t.Fatal(err)
	}
	return db, before
}
