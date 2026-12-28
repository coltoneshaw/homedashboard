package store_test

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// A row start is saved and read back as sent, except on the first tile,
// where it means nothing and is saved as false.
func TestBoardRowStart(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	tile := func(id string, starts bool) store.BoardItem {
		return store.BoardItem{ID: id, Widget: "basics.note", Cols: 2, Rows: 1, StartsRow: starts}
	}
	for _, c := range []struct {
		name string
		in   []bool
		want []bool
	}{
		{"none", []bool{false, false, false}, []bool{false, false, false}},
		{"middle", []bool{false, true, false}, []bool{false, true, false}},
		{"several", []bool{false, true, true}, []bool{false, true, true}},
		{"first is quietly false", []bool{true, true, false}, []bool{false, true, false}},
		{"only the first", []bool{true}, []bool{false}},
	} {
		t.Run(c.name, func(t *testing.T) {
			items := make([]store.BoardItem, 0, len(c.in))
			for i, s := range c.in {
				items = append(items, tile(string(rune('a'+i)), s))
			}
			put, err := db.BoardPut(ctx, "rows", items, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := db.BoardGet(ctx, "rows")
			if err != nil {
				t.Fatal(err)
			}
			for name, b := range map[string]store.Board{"put": put, "get": got} {
				flags := make([]bool, 0, len(b.Items))
				for _, it := range b.Items {
					flags = append(flags, it.StartsRow)
				}
				if !slices.Equal(flags, c.want) {
					t.Errorf("%s: %v, want %v", name, flags, c.want)
				}
			}
			if c.in[0] && !items[0].StartsRow {
				t.Error("the caller's slice was changed")
			}
		})
	}
}
