package store_test

import (
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// The groceries migration runs on the household's live list, so every row
// lands on the Groceries list exactly: every field filled, an open and a
// ticked row of one name and unit, a row with no unit, the longest name,
// unit, store and note grocery_items allowed, and a row whose recipe and
// people are gone. Down brings each back as it was.
func TestGroceriesMigrationMovesEveryRow(t *testing.T) {
	t.Parallel()
	db := migratedTo(t, "meal_groceries_list")
	ctx := t.Context()
	exec := func(sql string, args ...any) {
		t.Helper()
		if err := db.ExecForTest(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	rows := func(sql string) []string {
		t.Helper()
		got, err := db.RowsForTest(ctx, sql)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]string, 0, len(got))
		for _, r := range got {
			out = append(out, r[0])
		}
		return out
	}
	long := func(c string, n int) string { return strings.Repeat(c, n) }

	exec(`INSERT INTO people (name, initial, color, role) VALUES
		('Ann', 'A', '#000001', 'parent'), ('Ben', 'B', '#000002', 'kid'), ('Cal', 'C', '#000003', 'kid')`)
	exec(`INSERT INTO meal_recipes (title, created_at, updated_at) VALUES
		('Bread', '2027-01-01T00:00:00Z', '2027-01-01T00:00:00Z'), ('Gone', '2027-01-01T00:00:00Z', '2027-01-01T00:00:00Z')`)
	exec(`INSERT INTO grocery_items (name, quantity_milli, unit, store, note, recipe_id, for_date, added_by_id, ticked_at, ticked_by_id, created_at)
		SELECT v.name, v.q, v.unit, v.store, v.note, r.id, v.day::date, a.id, v.ticked::timestamptz, b.id, v.made::timestamptz
		FROM (VALUES
			(1, 'Flour', 2500, 'kg', 'Costco', 'bread flour', 'Bread', '2027-01-04', 'Ann', NULL, NULL, '2027-01-02T08:00:00Z'),
			(2, 'Milk', 1000, 'gallon', '', '', NULL, NULL, 'Ben', NULL, NULL, '2027-01-02T08:01:00Z'),
			(3, 'Milk', 2000, 'gallon', '', '', NULL, NULL, NULL, '2027-01-02T09:00:00Z', 'Ann', '2027-01-02T08:02:00Z'),
			(4, 'Eggs', NULL, '', '', '', NULL, NULL, NULL, NULL, NULL, '2027-01-02T08:03:00Z'),
			(5, $1, 1000000000, $2, $3, $4, NULL, NULL, NULL, NULL, NULL, '2027-01-02T08:04:00Z'),
			(6, 'Yeast', 7, 'g', 'Shop', 'dry', 'Gone', '2027-01-05', 'Cal', '2027-01-02T10:00:00Z', 'Cal', '2027-01-02T08:05:00Z')
		) AS v(n, name, q, unit, store, note, recipe, day, adder, ticked, ticker, made)
		LEFT JOIN meal_recipes r ON r.title = v.recipe
		LEFT JOIN people a ON a.name = v.adder
		LEFT JOIN people b ON b.name = v.ticker
		ORDER BY v.n`, long("n", 80), long("u", 20), long("s", 40), long("o", 200))
	exec(`DELETE FROM meal_recipes WHERE title = 'Gone'`)
	exec(`DELETE FROM people WHERE name = 'Cal'`)

	const who = `coalesce((SELECT name FROM people WHERE id = %s), '-')`
	person := func(col string) string { return strings.Replace(who, "%s", col, 1) }
	at := func(col string) string {
		return "coalesce(to_char(" + col + " AT TIME ZONE 'UTC', 'YYYY-MM-DD\"T\"HH24:MI'), '-')"
	}
	grocery := `SELECT concat_ws('|', name, coalesce(quantity_milli::text, '-'), unit, store, note,
		coalesce((SELECT title FROM meal_recipes WHERE id = recipe_id), '-'), coalesce(for_date::text, '-'),
		` + person("added_by_id") + `, ` + at("ticked_at") + `, ` + person("ticked_by_id") + `, ` + at("created_at") + `)
		FROM grocery_items ORDER BY id`
	before := rows(grocery)
	want := []string{
		"Flour|2500|kg|Costco|bread flour|Bread|2027-01-04|Ann|-|-|2027-01-02T08:00",
		"Milk|1000|gallon|||-|-|Ben|-|-|2027-01-02T08:01",
		"Milk|2000|gallon|||-|-|-|2027-01-02T09:00|Ann|2027-01-02T08:02",
		"Eggs|-||||-|-|-|-|-|2027-01-02T08:03",
		long("n", 80) + "|1000000000|" + long("u", 20) + "|" + long("s", 40) + "|" + long("o", 200) + "|-|-|-|-|-|2027-01-02T08:04",
		"Yeast|7|g|Shop|dry|-|2027-01-05|-|2027-01-02T10:00|-|2027-01-02T08:05",
	}
	if strings.Join(before, "\n") != strings.Join(want, "\n") {
		t.Fatalf("grocery_items at the start:\n%s\nwant\n%s", strings.Join(before, "\n"), strings.Join(want, "\n"))
	}

	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
	}
	lists := rows(`SELECT concat_ws('|', name, kind, who_adds, is_single, archived_at IS NULL) FROM lists`)
	if strings.Join(lists, ",") != "Groceries|meals.groceries|anyone|t|t" {
		t.Fatalf("lists after up: %v", lists)
	}
	moved := rows(`SELECT concat_ws('|', i.name, coalesce(i.quantity_milli::text, '-'), i.unit, i.label, i.note,
		coalesce((SELECT title FROM meal_recipes WHERE id::text = i.ref), CASE WHEN i.ref = '' THEN '-' ELSE 'ref ' || i.ref END),
		coalesce(i.day::text, '-'), ` + person("i.added_by_id") + `, ` + at("i.ticked_at") + `, ` + person("i.ticked_by_id") + `, ` + at("i.created_at") + `,
		i.merges, coalesce(i.person_id::text, '-'))
		FROM list_items i JOIN lists l ON l.id = i.list_id AND l.kind = 'meals.groceries' ORDER BY i.id`)
	wantMoved := make([]string, 0, len(want))
	for _, w := range want {
		wantMoved = append(wantMoved, w+"|t|-")
	}
	if strings.Join(moved, "\n") != strings.Join(wantMoved, "\n") {
		t.Fatalf("list_items after up:\n%s\nwant\n%s", strings.Join(moved, "\n"), strings.Join(wantMoved, "\n"))
	}

	if err := db.MigrateDownTo(ctx, nil, versionBefore(t, db, "meal_groceries_list")); err != nil {
		t.Fatal(err)
	}
	if back := rows(grocery); strings.Join(back, "\n") != strings.Join(want, "\n") {
		t.Fatalf("grocery_items after down:\n%s\nwant\n%s", strings.Join(back, "\n"), strings.Join(want, "\n"))
	}
	if left := rows(`SELECT count(*)::text FROM lists WHERE kind = 'meals.groceries'`); left[0] != "0" {
		t.Fatalf("%s grocery lists after down", left[0])
	}
}

// migratedTo is a database migrated to just before the migration whose name
// holds name.
func migratedTo(t *testing.T, name string) *store.DB {
	t.Helper()
	db := storetest.OpenUnmigrated(t)
	if _, err := db.Migrate(t.Context(), nil); err != nil {
		t.Fatal(err)
	}
	if err := db.MigrateDownTo(t.Context(), nil, versionBefore(t, db, name)); err != nil {
		t.Fatal(err)
	}
	return db
}

// versionBefore is the version of the migration just before the one whose
// name holds name.
func versionBefore(t *testing.T, db *store.DB, name string) int64 {
	t.Helper()
	status, err := db.MigrationStatus(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var this, before int64
	for _, m := range status {
		if strings.Contains(m.Name, name) {
			this = m.Version
		}
	}
	for _, m := range status {
		if m.Version < this && m.Version > before {
			before = m.Version
		}
	}
	if this == 0 || before == 0 {
		t.Fatalf("migration %s was not found", name)
	}
	return before
}
