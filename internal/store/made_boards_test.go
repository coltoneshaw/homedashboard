package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("32_made_boards", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		if _, err := db.MadeBoardCreate(ctx, "round-trip", "Round trip", 0, "board.round-trip", true); err != nil {
			t.Errorf("create made board: %v", err)
		}
	})
}

func TestMadeBoards(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	a, err := db.MadeBoardCreate(ctx, "a", "A", 0, "board.a", true)
	if err != nil || a.MadeBy != 0 {
		t.Fatalf("create: %+v, %v", a, err)
	}
	if _, err := db.MadeBoardCreate(ctx, "b", "B", 0, "board.b", false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.MadeBoardCreate(ctx, "a", "Again", 0, "board.a", false); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("same key: %v", err)
	}
	list, err := db.MadeBoardsList(ctx)
	if err != nil || len(list) != 2 || list[0].Key != "a" || list[1].Key != "b" {
		t.Fatalf("list: %+v, %v", list, err)
	}
	rules, _ := db.VisibilityList(ctx)
	if len(rules) != 1 || rules[0].Thing != "board.a" || rules[0].Audience != store.AudienceEveryone {
		t.Fatalf("rules: %+v", rules)
	}
	if _, err := db.MadeBoardRename(ctx, "nope", "X"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("rename none: %v", err)
	}
	if err := db.MadeBoardDelete(ctx, "a", "board.a"); err != nil {
		t.Fatal(err)
	}
	if rules, _ := db.VisibilityList(ctx); len(rules) != 0 {
		t.Fatalf("rule kept: %+v", rules)
	}
	if err := db.MadeBoardDelete(ctx, "a", "board.a"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("delete twice: %v", err)
	}
}
