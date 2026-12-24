package store_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// The goal_series migration gives every series a row that holds its container,
// and joins a series that stands in two containers into the container of its
// newest goal (the highest goal id, archived and closed included). A series
// keeps the id of its first goal, a series that was never split is not
// touched, and Down takes the table away and leaves the goals where they are.
func TestGoalSeriesMigrationJoinsSplitSeries(t *testing.T) {
	t.Parallel()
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
		if strings.Contains(m.Name, "goal_series") {
			this = m.Version
		}
	}
	for _, m := range status {
		if m.Version < this && m.Version > before {
			before = m.Version
		}
	}
	if this == 0 || before == 0 {
		t.Fatalf("the goal series migration was not found in %+v", status)
	}
	if err := db.MigrateDownTo(ctx, nil, before); err != nil {
		t.Fatal(err)
	}

	exec := func(sql string, args ...any) {
		t.Helper()
		if err := db.ExecForTest(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	rows := func(sql string) [][]string {
		t.Helper()
		out, err := db.RowsForTest(ctx, sql)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	exec(`INSERT INTO goal_containers (depth, name, created_at, updated_at)
	      VALUES (1, 'A', now(), now()), (1, 'B', now(), now()), (1, 'C', now(), now())`)
	container := func(name string) string {
		return rows(fmt.Sprintf(`SELECT id::text FROM goal_containers WHERE name = '%s'`, name))[0][0]
	}
	goal := func(title, in, continues string, archived bool) {
		t.Helper()
		kind, cont, arch := "NULL", "NULL", "NULL"
		closed, outcome := "NULL", "NULL"
		if continues != "" {
			kind = "'repeat'"
			cont = fmt.Sprintf(`(SELECT id FROM goals WHERE title = '%s')`, continues)
		}
		if archived {
			arch = "now()"
		}
		if continues == "" && title != "Alone" {
			closed, outcome = "'2026-12-31'", "'reached'" // a first goal that was done again
		}
		exec(fmt.Sprintf(`
			INSERT INTO goals (container_id, title, type_key, shape, unit_kind, frame, start_on, due_on, rhythm,
				audience, tracking, continues_goal_id, continues_kind, archived_at, closed_on, outcome, created_at, updated_at)
			VALUES (%s, '%s', 'checklist', 'steps', 'none', 'by_date', '2026-01-01', '2026-12-31', 'each',
				'household', 'shared', %s, %s, %s, %s, %s, now(), now())`,
			in, title, cont, kind, arch, closed, outcome))
	}
	a, b, c := container("A"), container("B"), container("C")
	// Split across three containers: the newest goal is the highest id, here
	// the archived one in B, so the whole series joins B.
	goal("Split first", a, "", false)
	goal("Split second", c, "Split first", false)
	goal("Split newest", b, "Split second", true)
	// Whole already: two goals in A.
	goal("Whole first", a, "", false)
	goal("Whole second", a, "Whole first", false)
	// One goal on its own in C.
	goal("Alone", c, "", false)
	// A goal made last and deleted: its id was issued, so a rule, tile or log
	// line saved against it still names it, and no new series may take it.
	goal("Doomed", c, "", false)
	doomed := rows(`SELECT id::text FROM goals WHERE title = 'Doomed'`)[0][0]
	exec(`DELETE FROM goals WHERE title = 'Doomed'`)

	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
	}
	where := map[string]string{"A": a, "B": b, "C": c}
	want := map[string]string{
		"Split first": "B", "Split second": "B", "Split newest": "B", // joined where the newest is
		"Whole first": "A", "Whole second": "A", "Alone": "C", // untouched
	}
	for title, area := range want {
		got := rows(fmt.Sprintf(`SELECT container_id::text FROM goals WHERE title = '%s'`, title))[0][0]
		if got != where[area] {
			t.Errorf("%s is in container %s, want %s (%s)", title, got, where[area], area)
		}
	}
	// A series keeps the id of its first goal, and holds the container.
	got := rows(`SELECT g.title, (s.id = first.id)::text AS keeps, (s.container_id = g.container_id)::text AS holds
		FROM goals g JOIN goal_series s ON s.id = g.series_id
		JOIN goals first ON first.title = CASE WHEN g.title LIKE 'Split%' THEN 'Split first'
			WHEN g.title LIKE 'Whole%' THEN 'Whole first' ELSE 'Alone' END
		ORDER BY g.id`)
	if len(got) != 6 {
		t.Fatalf("%d goals have a series, want 6: %v", len(got), got)
	}
	for _, r := range got {
		if r[1] != "true" || r[2] != "true" {
			t.Errorf("%s: series keeps the first goal's id %s, holds its container %s", r[0], r[1], r[2])
		}
	}
	// Three series, and a series made next gets an id past every goal's.
	if n := rows(`SELECT count(*)::text FROM goal_series`)[0][0]; n != "3" {
		t.Errorf("%s series, want 3", n)
	}
	exec(`INSERT INTO goal_series (container_id) VALUES (` + a + `)`)
	if fresh := rows(`SELECT (max(id) > ` + doomed + `)::text FROM goal_series`)[0][0]; fresh != "true" {
		t.Errorf("a new series' id does not carry on past the highest goal id ever issued (%s)", doomed)
	}
	// The key refuses a split.
	if err := db.ExecForTest(ctx, `UPDATE goals SET container_id = `+a+` WHERE title = 'Split newest'`); err == nil {
		t.Error("the schema took a goal into another container than its series'")
	}

	// Down: the table and column go, the goals stay where Up left them.
	if err := db.MigrateDownTo(ctx, nil, before); err != nil {
		t.Fatal(err)
	}
	if n := rows(`SELECT count(*)::text FROM information_schema.columns WHERE table_name = 'goals' AND column_name = 'series_id'`)[0][0]; n != "0" {
		t.Error("goals.series_id is still there after Down")
	}
	if n := rows(`SELECT count(*)::text FROM information_schema.tables WHERE table_name = 'goal_series'`)[0][0]; n != "0" {
		t.Error("goal_series is still there after Down")
	}
	for title, area := range want {
		got := rows(fmt.Sprintf(`SELECT container_id::text FROM goals WHERE title = '%s'`, title))[0][0]
		if got != where[area] {
			t.Errorf("after Down %s is in container %s, want %s", title, got, where[area])
		}
	}
}
