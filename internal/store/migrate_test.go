package store_test

import (
	"context"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// roundTripSeeders is the round-trip registry: one seeder per area, keyed by a
// name whose prefix puts it in dependency order ("00_core" before
// "10_chores"). Filled from init() in each area's test file.
var roundTripSeeders = map[string]func(ctx context.Context, t *testing.T, db *store.DB){}

// registerRoundTrip adds an area's seeder to TestMigrationsRollAllTheWayDown.
// The seeder inserts at least one row into every table the area owns, through
// store methods or db.ExecForTest. Seeders run in order of name, so a name
// starts with the number of the migration that creates its tables.
func registerRoundTrip(name string, fn func(ctx context.Context, t *testing.T, db *store.DB)) {
	if _, dup := roundTripSeeders[name]; dup {
		panic("store_test: round-trip seeder registered twice: " + name)
	}
	roundTripSeeders[name] = fn
}

// refuseEmptyTables raises, naming them, when any table in the schema has no
// rows. A table added by a migration without a seeder would otherwise ride
// through the round trip empty, which proves its Down parses and nothing more.
const refuseEmptyTables = `
DO $$
DECLARE
    tbl   record;
    n     bigint;
    empty text := '';
BEGIN
    FOR tbl IN
        SELECT tablename FROM pg_tables
        WHERE schemaname = 'public' AND tablename <> 'goose_db_version'
        ORDER BY tablename
    LOOP
        EXECUTE format('SELECT count(*) FROM %I', tbl.tablename) INTO n;
        IF n = 0 THEN
            empty := empty || ' ' || tbl.tablename;
        END IF;
    END LOOP;
    IF empty <> '' THEN
        RAISE EXCEPTION 'tables with no rows (register a round-trip seeder):%', empty;
    END IF;
END $$`

// TestMigrationsRollAllTheWayDown applies every migration, puts rows in every
// table, unwinds to zero and comes back up. Rolling back only the newest
// migration against an empty database proves the DDL parses and nothing else;
// a Down that re-adds a constraint existing rows violate only fails with rows
// present.
func TestMigrationsRollAllTheWayDown(t *testing.T) {
	t.Parallel()
	db := storetest.OpenUnmigrated(t)
	ctx := t.Context()

	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatalf("up: %v", err)
	}

	names := make([]string, 0, len(roundTripSeeders))
	for name := range roundTripSeeders {
		names = append(names, name)
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("no round-trip seeders registered")
	}
	for _, name := range names {
		roundTripSeeders[name](ctx, t, db)
		if t.Failed() {
			t.Fatalf("seeder %s failed", name)
		}
	}
	if err := db.ExecForTest(ctx, refuseEmptyTables); err != nil {
		t.Fatal(err)
	}

	if err := db.MigrateDownTo(ctx, nil, 0); err != nil {
		t.Fatalf("down to 0: %v", err)
	}
	pending, err := db.HasPending(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !pending {
		t.Fatal("after unwinding, every migration should be pending")
	}
	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatalf("up again: %v", err)
	}
	status, err := db.MigrationStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range status {
		if !m.Applied {
			t.Errorf("migration %d (%s) not applied after the round trip", m.Version, m.Name)
		}
	}
}

// An older schema is pending, not ahead: the guard leaves it to HasPending.
func TestCheckSchemaNotAhead(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db := storetest.OpenUnmigrated(t)
	if err := db.CheckSchemaNotAhead(ctx); err != nil {
		t.Fatalf("unmigrated: %v", err)
	}
	if pending, err := db.HasPending(ctx); err != nil || !pending {
		t.Fatalf("unmigrated is still pending: %v %v", pending, err)
	}
}

// Only the build's own version is at build: not an empty schema, not one
// migration short (seed --reset part way up) and not a newer one.
func TestSchemaAtBuild(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		set  func(t *testing.T, db *store.DB, address string)
		want bool
	}{
		{"at build", func(*testing.T, *store.DB, string) {}, true},
		{"empty", func(t *testing.T, db *store.DB, _ string) {
			if err := db.MigrateDownTo(t.Context(), nil, 0); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"one short", func(t *testing.T, db *store.DB, _ string) {
			states, err := db.MigrationStatus(t.Context())
			if err != nil || len(states) < 2 {
				t.Fatalf("status: %v %d", err, len(states))
			}
			if err := db.MigrateDownTo(t.Context(), nil, states[len(states)-2].Version); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"newer", func(t *testing.T, _ *store.DB, address string) {
			storetest.PretendNewerSchema(t, address, 99999)
		}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			db, address := storetest.OpenWithURL(t)
			c.set(t, db, address)
			got, err := db.SchemaAtBuild(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("SchemaAtBuild = %v, want %v", got, c.want)
			}
		})
	}
}
