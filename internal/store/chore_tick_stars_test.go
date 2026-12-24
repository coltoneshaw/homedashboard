package store_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// The stars column on chore_ticks is filled from the earn entry each tick
// points at: every tick, and the sum for each person, match the ledger to the
// star, whatever other kinds of entry sit beside them. Down takes the column
// away and leaves ticks and ledger as they were.
func TestChoreTickStarsBackfillMatchesTheLedger(t *testing.T) {
	t.Parallel()
	db := storetest.OpenUnmigrated(t)
	ctx := t.Context()
	const before = 78 // the migration before 00079_chore_tick_stars
	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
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
	kids := map[string]int64{}
	for _, name := range []string{"Fi", "Wren"} {
		p, err := db.PersonCreate(ctx, store.PersonParams{Name: name, Initial: name[:1], Color: map[string]string{"Fi": "#7b5cd6", "Wren": "#2f9e8f"}[name], Role: "kid"})
		if err != nil {
			t.Fatal(err)
		}
		kids[name] = p.ID
	}
	exec(`INSERT INTO chore_jobs (title, cadence, person_id, stars, created_at, updated_at)
	      VALUES ('A', 'daily', $1, 1, now(), now()), ('B', 'weekly', $2, 3, now(), now()), ('C', 'monthly', $2, 10, now(), now())`,
		kids["Fi"], kids["Wren"])
	// An entry of every kind. Three earn entries have ticks; a fourth was
	// undone (its tick is gone); the rest are the bank's other movements.
	entries := []struct {
		kind   string
		amount int
		who    string
	}{
		{"earn", 1, "Fi"},
		{"earn", 3, "Wren"},
		{"earn", 10, "Wren"},
		{"earn", 2, "Fi"},
		{"undo", -2, "Fi"},
		{"spend", -5, "Wren"},
		{"spin", -20, "Wren"},
		{"refund", 5, "Wren"},
		{"adjust", 7, "Fi"},
		{"adjust", -4, "Fi"},
	}
	for i, e := range entries {
		exec(`INSERT INTO star_ledger (kind, amount, person_id, source, created_at) VALUES ($1, $2, $3, 'test', now())`, e.kind, e.amount, kids[e.who])
		if e.kind == "undo" {
			exec(`UPDATE star_ledger SET reverses_id = (SELECT id FROM star_ledger WHERE kind = 'earn' AND amount = 2) WHERE id = (SELECT max(id) FROM star_ledger)`)
		}
		if i < 3 {
			exec(`INSERT INTO chore_ticks (job_id, period_start, person_id, ticked_on, star_entry_id, created_at)
			      SELECT j.id, '2026-12-14', $2, '2026-12-14', (SELECT max(id) FROM star_ledger), now()
			      FROM chore_jobs j WHERE j.title = $1`, string(rune('A'+i)), kids[e.who])
		}
	}
	perPerson := `SELECT p.name, SUM(%s)::text FROM chore_ticks t JOIN people p ON p.id = t.person_id %s GROUP BY p.name ORDER BY p.name`
	ledgerSums := rows(fmt.Sprintf(perPerson, "l.amount", "JOIN star_ledger l ON l.id = t.star_entry_id"))
	ledgerAll := rows(`SELECT kind, amount::text, COALESCE(person_id::text, '') FROM star_ledger ORDER BY id`)

	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
	}
	tickStars := rows(`SELECT t.id::text, t.stars::text, l.amount::text FROM chore_ticks t JOIN star_ledger l ON l.id = t.star_entry_id ORDER BY t.id`)
	if len(tickStars) != 3 {
		t.Fatalf("ticks = %d, want 3", len(tickStars))
	}
	for _, r := range tickStars {
		if r[1] != r[2] {
			t.Errorf("tick %s has %s stars, its earn entry holds %s", r[0], r[1], r[2])
		}
	}
	got := rows(fmt.Sprintf(perPerson, "t.stars", ""))
	if fmt.Sprint(got) != fmt.Sprint(ledgerSums) {
		t.Errorf("stars per person = %v, the ledger says %v", got, ledgerSums)
	}
	if fmt.Sprint(got) != "[[Fi 1] [Wren 13]]" {
		t.Errorf("stars per person = %v, want [[Fi 1] [Wren 13]]", got)
	}

	if err := db.MigrateDownTo(ctx, nil, before); err != nil {
		t.Fatal(err)
	}
	cols := rows(`SELECT column_name FROM information_schema.columns WHERE table_name = 'chore_ticks'`)
	for _, c := range cols {
		if strings.EqualFold(c[0], "stars") {
			t.Error("Down left the stars column")
		}
	}
	if n := rows(`SELECT count(*)::text FROM chore_ticks`); n[0][0] != "3" {
		t.Errorf("ticks after Down = %v, want 3", n)
	}
	if after := rows(`SELECT kind, amount::text, COALESCE(person_id::text, '') FROM star_ledger ORDER BY id`); fmt.Sprint(after) != fmt.Sprint(ledgerAll) {
		t.Errorf("Down changed the ledger: %v, was %v", after, ledgerAll)
	}
}
