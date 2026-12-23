package store_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// TestIntegrationNoticesBecomeParentsOnly checks migration 00057: an up
// everyone row of admin.integration becomes parents only, or is cleared when
// a parents row for the same subject is already up, and no row a kid can read
// is left.
func TestIntegrationNoticesBecomeParentsOnly(t *testing.T) {
	t.Parallel()
	db := storetest.OpenUnmigrated(t)
	ctx := t.Context()

	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if err := db.MigrateDownTo(ctx, nil, 56); err != nil {
		t.Fatal(err)
	}
	insert := func(typ, subject, audience string) {
		t.Helper()
		foundationExec(ctx, t, db, `
			INSERT INTO notices (type, subject, kind, level, title, created_at, updated_at, audience)
			VALUES ($1, $2, 'standing', 'attention', 'Down', $4, $4, $3)`, typ, subject, audience, foundationAt)
	}
	insert("admin.integration", "alone", "everyone")
	insert("admin.integration", "both", "everyone")
	insert("admin.integration", "both", "parents")
	insert("example.thing", "alone", "everyone")

	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
	}
	rows, err := db.RowsForTest(ctx, `
		SELECT type || '/' || subject || '/' || audience || '/' || (cleared_at IS NOT NULL)::text
		FROM notices ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"admin.integration/alone/parents/false",
		"admin.integration/both/everyone/true",
		"admin.integration/both/parents/false",
		"example.thing/alone/everyone/false",
	}
	if len(rows) != len(want) {
		t.Fatalf("rows %v, want %v", rows, want)
	}
	for i, w := range want {
		if rows[i][0] != w {
			t.Errorf("row %d: %s, want %s", i, rows[i][0], w)
		}
	}
}
