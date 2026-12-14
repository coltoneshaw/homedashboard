package store_test

import (
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func TestNotesRoundTrip(t *testing.T) {
	db := storetest.Open(t)
	ctx := t.Context()

	first, err := db.CreateNote(ctx, "first")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateNote(ctx, "second"); err != nil {
		t.Fatal(err)
	}

	notes, err := db.ListNotes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 2 || notes[0].Body != "second" {
		t.Fatalf("want newest first, got %+v", notes)
	}

	if err := db.DeleteNote(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.DeleteNote(ctx, first.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("second delete: want ErrNotFound, got %v", err)
	}
}

func TestCreateNoteRefusesAnEmptyBody(t *testing.T) {
	db := storetest.Open(t)
	if _, err := db.CreateNote(t.Context(), ""); err == nil {
		t.Fatal("the CHECK constraint should refuse an empty body")
	}
}

// TestMigrationsRollAllTheWayDown applies every migration, puts rows in the
// tables, unwinds to zero and comes back up. Rolling back only the newest
// migration against an empty database proves the DDL parses and nothing else;
// a Down that re-adds a constraint existing rows violate only fails with rows
// present.
func TestMigrationsRollAllTheWayDown(t *testing.T) {
	db := storetest.OpenUnmigrated(t)
	ctx := t.Context()

	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatalf("up: %v", err)
	}
	if _, err := db.CreateNote(ctx, "survives nothing"); err != nil {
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
