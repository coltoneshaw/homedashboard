package store_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// shippedTrip is the built-in trip's rows as they shipped before templates
// had lists.
var shippedTrip = []string{"Book where to stay", "Check the car", "Pack clothes", "Pack chargers", "Pack snacks"}

// The lists migration puts every template's rows on a tasks list of its
// own. The trip gets Packing only when its rows are still the shipped ones,
// and Down puts them back; a trip a household changed is left as it was,
// both ways.
func TestTemplateListsMigration(t *testing.T) {
	t.Parallel()
	changed := append(slices.Clone(shippedTrip), "Pack a hat")
	cases := []struct {
		name  string
		rows  []string
		lists []string // each list's rows after Up, "name: row, row"
	}{
		{"shipped", shippedTrip, []string{
			"tasks: Book where to stay, Check the car",
			"Packing: Clothes, Chargers, Snacks, Toothbrushes",
		}},
		{"changed", changed, []string{"tasks: " + strings.Join(changed, ", ")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			db := storetest.OpenUnmigrated(t)
			ctx := t.Context()
			before := migrateToBefore(t, db, "template_lists")
			for key, rows := range map[string][]string{"trip": c.rows, "hosting": {"Pick a menu"}} {
				if err := db.ExecForTest(ctx, `INSERT INTO project_templates (key, name, day_means) VALUES ($1, $1, 'on')`, key); err != nil {
					t.Fatal(err)
				}
				for i, title := range rows {
					if err := db.ExecForTest(ctx, `INSERT INTO project_template_rows (template_id, title, days_before, sort_order)
						SELECT id, $2, 1, $3 FROM project_templates WHERE key = $1`, key, title, i); err != nil {
						t.Fatal(err)
					}
				}
			}
			if _, err := db.Migrate(ctx, nil); err != nil {
				t.Fatal(err)
			}
			if got := templateLists(t, db, "trip"); !slices.Equal(got, c.lists) {
				t.Errorf("trip after Up %q, want %q", got, c.lists)
			}
			if got := templateLists(t, db, "hosting"); !slices.Equal(got, []string{"tasks: Pick a menu"}) {
				t.Errorf("hosting after Up %q", got)
			}
			if err := db.MigrateDownTo(ctx, nil, before); err != nil {
				t.Fatal(err)
			}
			rows, err := db.RowsForTest(ctx, `SELECT r.title FROM project_template_rows r
				JOIN project_templates t ON t.id = r.template_id WHERE t.key = 'trip' ORDER BY r.sort_order, r.id`)
			if err != nil {
				t.Fatal(err)
			}
			titles := make([]string, 0, len(rows))
			for _, r := range rows {
				titles = append(titles, r[0])
			}
			if !slices.Equal(titles, c.rows) {
				t.Errorf("trip after Down %q, want %q", titles, c.rows)
			}
		})
	}
}

// migrateToBefore migrates db to the version before the migration whose
// name holds part, and returns that version.
func migrateToBefore(t *testing.T, db *store.DB, part string) int64 {
	t.Helper()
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
		if strings.Contains(m.Name, part) {
			this = m.Version
		}
	}
	for _, m := range status {
		if m.Version < this && m.Version > before {
			before = m.Version
		}
	}
	if this == 0 || before == 0 {
		t.Fatalf("the migration %s was not found", part)
	}
	if err := db.MigrateDownTo(ctx, nil, before); err != nil {
		t.Fatal(err)
	}
	return before
}

// templateLists is each list of the template with key, in order, as
// "name: row, row", the tasks list named tasks.
func templateLists(t *testing.T, db *store.DB, key string) []string {
	t.Helper()
	rows, err := db.RowsForTest(t.Context(), `SELECT coalesce(l.name, 'tasks'),
		coalesce((SELECT string_agg(r.title, ', ' ORDER BY r.sort_order, r.id) FROM project_template_rows r WHERE r.list_id = l.id), '')
		FROM project_template_lists l JOIN project_templates t ON t.id = l.template_id
		WHERE t.key = $1 ORDER BY l.sort_order`, key)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r[0]+": "+r[1])
	}
	return out
}
