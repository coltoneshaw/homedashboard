package httpapi

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A hidden tile that moves aside gets an id cut to fit, and the cut never
// falls inside a character: the id stays valid text, so the write saves.
func TestAHiddenIdMovesAsideOnACharacterBoundary(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		id   string
	}{
		{"plain and long", strings.Repeat("a", 120)},
		{"a two-byte letter at the cut", strings.Repeat("a", 117) + "é" + "x"},
		{"a three-byte character at the cut", strings.Repeat("a", 116) + "€" + "x"},
		{"a four-byte character at the cut", strings.Repeat("a", 115) + "😀" + "x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			fi := ts.Person(t, "Fi")
			key := fmt.Sprintf("me.%d", fi.ID)
			parent, kid := ts.AsParent(t), ts.AsPerson(t, fi.ID)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key,
				wire.BoardInput{Items: []wire.BoardItem{tile(tc.id, "money.used")}}), http.StatusOK)
			apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPut, "/api/v1/boards/"+key,
				wire.BoardInput{Items: []wire.BoardItem{tile(tc.id, "chores.mine")}}), http.StatusOK)
			got := boardIDs(readBoard(t, parent, key))
			// The hidden tile keeps its place and moves to a fresh id; the
			// kid's tile has the id they sent.
			if len(got) != 2 || got[1] != tc.id {
				t.Fatalf("the parent reads %q", got)
			}
			if !utf8.ValidString(got[0]) || len(got[0]) > 120 || !strings.HasSuffix(got[0], "-2") {
				t.Errorf("the hidden tile moved to %q", got[0])
			}
		})
	}
}

// A module that is off is not sent to anyone but a parent as a tile or in
// GET /modules widgets, so the list matches the pages. A parent is sent them
// as before, to arrange a module before it is switched on.
func TestAnOffModulesWidgetsAreLeftOutForWhoIsNotAParent(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		off  bool
		// want is, by reader, whether chores.week is sent.
		want map[string]bool
	}{
		{"on", false, map[string]bool{"a parent": true, "a kid": true, "the wall": true}},
		{"off", true, map[string]bool{"a parent": true, "a kid": false, "the wall": false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			fi := ts.Person(t, "Fi")
			key := fmt.Sprintf("me.%d", fi.ID)
			parent := ts.AsParent(t)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{
				tile("c", "chores.week"), tile("t", "today.plan"),
			}}), http.StatusOK)
			if tc.off {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/chores", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
			}
			readers := map[string]*apitest.Client{"a parent": parent, "a kid": ts.AsPerson(t, fi.ID), "the wall": ts.AsDevice(t)}
			for name, c := range readers {
				want := []string{"t"}
				if tc.want[name] {
					want = []string{"c", "t"}
				}
				if got := boardIDs(readBoard(t, c, key)); !slices.Equal(got, want) {
					t.Errorf("%s is sent %v, want %v", name, got, want)
				}
				list := apitest.Decode[wire.ModuleList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/modules", nil))
				if got := slices.Contains(list.Widgets, "chores.week"); got != tc.want[name] {
					t.Errorf("%s: GET /modules lists chores.week %v, want %v", name, got, tc.want[name])
				}
				if !slices.Contains(list.Widgets, "today.plan") {
					t.Errorf("%s: GET /modules leaves out today.plan", name)
				}
			}
			// A kid's save keeps the parent's tile of the module that is off.
			if tc.off {
				kid := readers["a kid"]
				apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPut, "/api/v1/boards/"+key,
					wire.BoardInput{Items: []wire.BoardItem{tile("t", "today.plan")}}), http.StatusOK)
				if got := boardIDs(readBoard(t, parent, key)); !slices.Equal(got, []string{"c", "t"}) {
					t.Errorf("the parent reads %v after the kid's save", got)
				}
			}
		})
	}
}
