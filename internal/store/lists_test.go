package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

func init() {
	registerRoundTrip("126_lists", seedLists)
}

// seedLists puts a list with an open and a ticked row in the tables.
func seedLists(ctx context.Context, t *testing.T, db *store.DB) {
	t.Helper()
	l := newList(ctx, t, db, true)
	at := db.Now()
	open, err := store.ListItemInsert(ctx, db, &store.ListItem{ListID: l.ID, Name: "Milk", Unit: "l", Milli: ptr(int64(1000)), Merges: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	done, err := store.ListItemInsert(ctx, db, &store.ListItem{ListID: l.ID, Name: "Eggs", Merges: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ListItemTick(ctx, db, l.ID, done.ID, at, 0); err != nil {
		t.Fatal(err)
	}
	if open.ID == 0 {
		t.Fatal("no row")
	}
}

func ptr[T any](v T) *T { return &v }

func newList(ctx context.Context, t *testing.T, db *store.DB, amount bool) store.List {
	t.Helper()
	var l store.List
	err := db.InTx(ctx, func(tx store.Tx) error {
		var err error
		l, err = store.ListCreateTx(ctx, tx, &store.List{
			Name: "Shopping", Kind: "lists.shopping", WhoAdds: store.ListAddAnyone,
			UsesAmount: amount, UsesNote: true, Ticks: true,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// The schema refuses a row the kit would never write.
func TestTheListTablesRefuseWhatCannotBe(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	l := newList(ctx, t, db, true)
	cases := []struct {
		name string
		sql  string
		args []any
	}{
		{"a name too long", `INSERT INTO lists (name, kind, who_adds, uses_note, uses_amount, uses_label, uses_day, uses_person, ticks, created_at) VALUES (repeat('a', 61), 'lists.plain', 'anyone', false, false, false, false, false, true, now())`, nil},
		{"an empty name", `INSERT INTO lists (name, kind, who_adds, uses_note, uses_amount, uses_label, uses_day, uses_person, ticks, created_at) VALUES ('', 'lists.plain', 'anyone', false, false, false, false, false, true, now())`, nil},
		{"a kind that is no key", `INSERT INTO lists (name, kind, who_adds, uses_note, uses_amount, uses_label, uses_day, uses_person, ticks, created_at) VALUES ('A', 'Lists plain', 'anyone', false, false, false, false, false, true, now())`, nil},
		{"an unknown adder", `INSERT INTO lists (name, kind, who_adds, uses_note, uses_amount, uses_label, uses_day, uses_person, ticks, created_at) VALUES ('A', 'lists.plain', 'kids', false, false, false, false, false, true, now())`, nil},
		{"a row name too long", `INSERT INTO list_items (list_id, name, merges, created_at) VALUES ($1, repeat('a', 121), false, now())`, []any{l.ID}},
		{"a note too long", `INSERT INTO list_items (list_id, name, note, merges, created_at) VALUES ($1, 'A', repeat('a', 201), false, now())`, []any{l.ID}},
		{"no amount", `INSERT INTO list_items (list_id, name, quantity_milli, merges, created_at) VALUES ($1, 'A', 0, false, now())`, []any{l.ID}},
		{"a unit too long", `INSERT INTO list_items (list_id, name, unit, merges, created_at) VALUES ($1, 'A', repeat('a', 21), false, now())`, []any{l.ID}},
		{"a label too long", `INSERT INTO list_items (list_id, name, label, merges, created_at) VALUES ($1, 'A', repeat('a', 41), false, now())`, []any{l.ID}},
		{"a ref too long", `INSERT INTO list_items (list_id, name, ref, merges, created_at) VALUES ($1, 'A', repeat('a', 81), false, now())`, []any{l.ID}},
		{"a ticker without a tick", `INSERT INTO list_items (list_id, name, merges, ticked_by_id, created_at) VALUES ($1, 'A', false, NULL, now()), ($1, 'B', false, (SELECT min(id) FROM people), now())`, []any{l.ID}},
		{"a second open row of a merging name", `INSERT INTO list_items (list_id, name, unit, merges, created_at) VALUES ($1, 'Milk', 'L', true, now()), ($1, ' milk ', 'l', true, now())`, []any{l.ID}},
	}
	if _, err := db.PersonCreate(ctx, store.PersonParams{Name: "Ticker", Initial: "T", Color: "#a1b2c4", Role: "kid", Active: true}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := db.ExecForTest(t.Context(), tc.sql, tc.args...); err == nil {
				t.Fatal("the schema took it")
			}
		})
	}
}

// Open rows of a merging list merge by name and unit; a ticked row or a row
// of a list that does not merge stands apart.
func TestListItemsMergeOnlyOpenMergingRows(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	l := newList(ctx, t, db, true)
	at := db.Now()
	first, err := store.ListItemInsert(ctx, db, &store.ListItem{ListID: l.ID, Name: "Milk", Unit: "l", Milli: ptr(int64(1000)), Merges: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	merged, err := store.ListItemMerge(ctx, db, l.ID, " MILK", "L ", ptr(int64(2000)))
	if err != nil {
		t.Fatal(err)
	}
	if merged.ID != first.ID || merged.Milli == nil || *merged.Milli != 3000 {
		t.Fatalf("merged = %+v, want row %d at 3000", merged, first.ID)
	}
	if _, err := store.ListItemMerge(ctx, db, l.ID, "Milk", "", nil); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("another unit merged: %v", err)
	}
	if err := store.ListItemTick(ctx, db, l.ID, first.ID, at, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ListItemMerge(ctx, db, l.ID, "Milk", "l", nil); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a ticked row merged: %v", err)
	}
	again, err := store.ListItemInsert(ctx, db, &store.ListItem{ListID: l.ID, Name: "Milk", Unit: "l", Merges: true}, at)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ListItemUntick(ctx, db, l.ID, first.ID); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("untick beside an open twin = %v, want a conflict", err)
	}
	if _, err := store.ListItemInsert(ctx, db, &store.ListItem{ListID: l.ID, Name: "Milk", Unit: "l", Merges: false}, at); err != nil {
		t.Fatalf("a row that does not merge was refused: %v", err)
	}
	if err := store.ListTidy(ctx, db, l.ID, at.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	left, err := store.ListItems(ctx, db, l.ID, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 2 || left[0].ID != again.ID {
		t.Fatalf("after tidy = %+v, want the two open rows", left)
	}
}
