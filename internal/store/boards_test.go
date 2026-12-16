package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("03_boards", func(ctx context.Context, t *testing.T, db *store.DB) {
		t.Helper()
		_, err := db.BoardPut(ctx, "today", []store.BoardItem{
			{ID: "calendar.day", Widget: "calendar.day", Cols: 2, Rows: 3},
		}, &store.BoardGrid{Across: 7, Down: 3})
		if err != nil {
			t.Errorf("put board: %v", err)
		}
	})
}

func TestBoards(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()

	if _, err := db.BoardGet(ctx, "today"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a board nobody arranged: %v, want ErrNotFound", err)
	}

	first := []store.BoardItem{
		{ID: "calendar.day", Widget: "calendar.day", Cols: 2, Rows: 3},
		{ID: "goals.goal:g-camp", Widget: "goals.goal", Cols: 2, Rows: 1, Settings: []byte(`{"goalId": "g-camp"}`)},
	}
	if _, err := db.BoardPut(ctx, "today", first, &store.BoardGrid{Across: 7, Down: 3}); err != nil {
		t.Fatal(err)
	}
	got, err := db.BoardGet(ctx, "today")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 || got.Items[0].ID != "calendar.day" || got.Items[1].Cols != 2 ||
		string(got.Items[1].Settings) != `{"goalId": "g-camp"}` || got.Items[0].Settings != nil {
		t.Fatalf("read back: %+v", got.Items)
	}
	if got.Grid == nil || *got.Grid != (store.BoardGrid{Across: 7, Down: 3}) {
		t.Fatalf("the grid read back: %+v", got.Grid)
	}

	// Putting again replaces the whole arrangement, order included.
	second := []store.BoardItem{first[1], {ID: "meals.week", Widget: "meals.week", Cols: 1, Rows: 1}, first[0]}
	if _, err := db.BoardPut(ctx, "today", second, nil); err != nil {
		t.Fatal(err)
	}
	got, err = db.BoardGet(ctx, "today")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 3 || got.Items[0].ID != "goals.goal:g-camp" || got.Items[2].ID != "calendar.day" {
		t.Fatalf("after replacing: %+v", got.Items)
	}
	if got.Grid != nil {
		t.Fatalf("a put with no grid kept one: %+v", got.Grid)
	}

	// One tile cannot be on a board twice, and a refused put changes nothing.
	twice := []store.BoardItem{first[0], first[0]}
	if _, err := db.BoardPut(ctx, "today", twice, nil); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("the same tile twice: %v, want ErrConflict", err)
	}
	if got, err = db.BoardGet(ctx, "today"); err != nil || len(got.Items) != 3 {
		t.Fatalf("after a refused put: %+v, %v", got.Items, err)
	}

	// A shape the wall has no cell for is refused by the schema.
	if _, err := db.BoardPut(ctx, "today", []store.BoardItem{{ID: "x.y", Widget: "x.y", Cols: 5, Rows: 1}}, nil); err == nil {
		t.Fatal("five columns wide should be refused")
	}

	// A grid wider than a tile can be read at is refused by the schema.
	if _, err := db.BoardPut(ctx, "today", second, &store.BoardGrid{Across: 9, Down: 3}); err == nil {
		t.Fatal("nine across should be refused")
	}

	// An empty board is still an arranged one.
	if _, err := db.BoardPut(ctx, "goals", nil, nil); err != nil {
		t.Fatal(err)
	}
	if got, err = db.BoardGet(ctx, "goals"); err != nil || len(got.Items) != 0 {
		t.Fatalf("an emptied board: %+v, %v", got.Items, err)
	}

	if err := db.BoardDelete(ctx, "today"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.BoardGet(ctx, "today"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("after forgetting: %v, want ErrNotFound", err)
	}
	if err := db.BoardDelete(ctx, "today"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("forgetting twice: %v, want ErrNotFound", err)
	}
}
