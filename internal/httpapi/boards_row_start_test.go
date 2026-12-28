package httpapi

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A row start is kept on a page board and on a made board, the first
// tile's is saved as false, and a layout without one has no isRowStart key.
func TestBoardsKeepRowStart(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	resp := apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Rows"})
	apitest.WantStatus(t, resp, http.StatusCreated)
	made := apitest.Decode[wire.MadeBoard](t, resp)

	for _, key := range []string{"today", made.Key} {
		t.Run(key, func(t *testing.T) {
			rowStart := func(id string, starts bool) wire.BoardItem {
				it := tile(id, "basics.note")
				it.IsRowStart = starts
				return it
			}
			for _, c := range []struct {
				name string
				in   []bool
				want []bool
			}{
				{"set and not", []bool{false, true, false}, []bool{false, true, false}},
				{"first is false", []bool{true, true}, []bool{false, true}},
			} {
				items := make([]wire.BoardItem, 0, len(c.in))
				for i, s := range c.in {
					items = append(items, rowStart(string(rune('a'+i)), s))
				}
				code, body := put(t, parent, key, items...)
				if code != http.StatusOK {
					t.Fatalf("%s: save %d: %s", c.name, code, body)
				}
				got := readBoard(t, parent, key)
				for i, it := range got.Items {
					if it.IsRowStart != c.want[i] {
						t.Errorf("%s: tile %d is %v, want %v", c.name, i, it.IsRowStart, c.want[i])
					}
				}
			}

			// A layout with no row start reads as it always did.
			if code, body := put(t, parent, key, tile("a", "basics.note"), tile("b", "basics.note")); code != http.StatusOK {
				t.Fatalf("save %d: %s", code, body)
			}
			if b := getBytes(t, parent, key); bytes.Contains(b, []byte("isRowStart")) {
				t.Errorf("an old layout sends isRowStart: %s", b)
			}
		})
	}
}
