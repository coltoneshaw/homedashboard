package store_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// A made board's name is unique across the household, case aside: the store
// says so with ErrNameTaken (also an ErrConflict), a different key with the
// same name is not a key clash, and a board may be renamed to its own name.
func TestMadeBoardNamesAreUnique(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	if _, err := db.MadeBoardCreate(ctx, "kitchen", "Kitchen", 0, "board.kitchen", false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.MadeBoardCreate(ctx, "other", "Other", 0, "board.other", false); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Kitchen", "kitchen", "KITCHEN", "KiTcHeN"} {
		_, err := db.MadeBoardCreate(ctx, "second", name, 0, "board.second", false)
		if !errors.Is(err, store.ErrNameTaken) || !errors.Is(err, store.ErrConflict) {
			t.Errorf("create %q: %v", name, err)
		}
		if _, err := db.MadeBoardRename(ctx, "other", name); !errors.Is(err, store.ErrNameTaken) {
			t.Errorf("rename to %q: %v", name, err)
		}
	}
	// A taken key is a plain conflict, not a taken name.
	if _, err := db.MadeBoardCreate(ctx, "kitchen", "Pantry", 0, "board.kitchen", false); !errors.Is(err, store.ErrConflict) || errors.Is(err, store.ErrNameTaken) {
		t.Errorf("same key: %v", err)
	}
	// Its own name, in another case, and a missing board.
	if b, err := db.MadeBoardRename(ctx, "kitchen", "KITCHEN"); err != nil || b.Name != "KITCHEN" {
		t.Errorf("rename to its own name: %+v, %v", b, err)
	}
	if _, err := db.MadeBoardRename(ctx, "gone", "Free"); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("rename of a missing board: %v", err)
	}
}

// The migration keeps the oldest of boards that share a name and numbers the
// later ones with the next number nobody has, within 40 characters, deleting
// nothing; the index then refuses a clash, and Down lets it through again.
func TestMadeBoardNamesMigrationRenamesClashes(t *testing.T) {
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
		if strings.Contains(m.Name, "made_board_names") {
			this = m.Version
		}
	}
	for _, m := range status {
		if m.Version < this && m.Version > before {
			before = m.Version
		}
	}
	if this == 0 || before == 0 {
		t.Fatalf("the migration was not found in %+v", status)
	}
	if err := db.MigrateDownTo(ctx, nil, before); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("x", 40)
	for i, name := range []string{"Kitchen", "kitchen", "KITCHEN", "Kitchen 2", "Garage", long, strings.ToUpper(long)} {
		if err := db.ExecForTest(ctx, `INSERT INTO made_boards (key, name, made_at) VALUES ($1, $2, now())`, "k"+string(rune('a'+i)), name); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Migrate(ctx, nil); err != nil {
		t.Fatal(err)
	}
	list, err := db.MadeBoardsList(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Kitchen", "kitchen 3", "KITCHEN 4", "Kitchen 2", "Garage", long, strings.ToUpper(long)[:38] + " 2"}
	got := make([]string, 0, len(list))
	for _, b := range list {
		got = append(got, b.Name)
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("names after the migration: %q, want %q", got, want)
	}
	if _, err := db.MadeBoardCreate(ctx, "new", "GARAGE", 0, "board.new", false); !errors.Is(err, store.ErrNameTaken) {
		t.Errorf("a clash after the migration: %v", err)
	}
	if err := db.MigrateDownTo(ctx, nil, before); err != nil {
		t.Fatal(err)
	}
	if err := db.ExecForTest(ctx, `INSERT INTO made_boards (key, name, made_at) VALUES ('dup', 'garage', now())`); err != nil {
		t.Errorf("Down left the index: %v", err)
	}
}
