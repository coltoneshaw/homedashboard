package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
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
			// The screen names a once-placed tile by its widget, so a long
			// id on one is planted as a board stored before that rule.
			if _, _, err := ts.DB.BoardChange(t.Context(), key, func(*store.Board) (*store.Board, error) {
				return &store.Board{Key: key, Items: []store.BoardItem{{ID: tc.id, Widget: "money.used", Cols: 2, Rows: 1}}}, nil
			}); err != nil {
				t.Fatal(err)
			}
			apitest.WantStatus(t, apitest.Do(t, kid, http.MethodPut, "/api/v1/boards/"+key,
				wire.BoardInput{Items: []wire.BoardItem{tile(tc.id, "basics.note")}}), http.StatusOK)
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
		{"on", false, map[string]bool{"a parent": true, "an admin token": true, "a kid": true, "the wall": true, "a read token": true}},
		{"off", true, map[string]bool{"a parent": true, "an admin token": true, "a kid": false, "the wall": false, "a read token": false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			fi := ts.Person(t, "Fi")
			key := fmt.Sprintf("me.%d", fi.ID)
			parent := ts.AsParent(t)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{
				tile("chores.week", "chores.week"), tile("today.plan", "today.plan"),
			}}), http.StatusOK)
			if tc.off {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/chores", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
			}
			readers := map[string]*apitest.Client{
				"a parent": parent, "an admin token": ts.AsService(t, auth.ScopeAdmin), "a kid": ts.AsPerson(t, fi.ID),
				"the wall": ts.AsDevice(t), "a read token": ts.AsService(t, auth.ScopeRead),
			}
			for name, c := range readers {
				want := []string{"today.plan"}
				if tc.want[name] {
					want = []string{"chores.week", "today.plan"}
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
					wire.BoardInput{Items: []wire.BoardItem{tile("today.plan", "today.plan")}}), http.StatusOK)
				if got := boardIDs(readBoard(t, parent, key)); !slices.Equal(got, []string{"chores.week", "today.plan"}) {
					t.Errorf("the parent reads %v after the kid's save", got)
				}
			}
		})
	}
}

// Money's tiles are tied to its page. With the page open to everyone and the
// module off, a reader who is not a parent is sent none of them and a parent
// is; switched on, everyone is sent them. Today is core and cannot be off:
// its tile is always sent.
func TestAnOffModulesTiedWidgetIsLeftOutEvenWhenItsPageIsOpen(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		off  bool
		want map[string]bool
	}{
		{"on", false, map[string]bool{"a parent": true, "a kid": true, "the wall": true, "a read token": true}},
		{"off", true, map[string]bool{"a parent": true, "a kid": false, "the wall": false, "a read token": false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			fi := ts.Person(t, "Fi")
			key := fmt.Sprintf("me.%d", fi.ID)
			parent := ts.AsParent(t)
			if err := ts.DB.VisibilityPut(t.Context(), store.VisibilityRule{Thing: "money.page", Audience: store.AudienceEveryone}); err != nil {
				t.Fatal(err)
			}
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+key, wire.BoardInput{Items: []wire.BoardItem{
				tile("money.used", "money.used"), tile("today.plan", "today.plan"),
			}}), http.StatusOK)
			if tc.off {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/money", wire.ModuleInput{IsEnabled: false}), http.StatusOK)
			}
			readers := map[string]*apitest.Client{
				"a parent": parent, "a kid": ts.AsPerson(t, fi.ID), "the wall": ts.AsDevice(t), "a read token": ts.AsService(t, auth.ScopeRead),
			}
			for name, c := range readers {
				want := []string{"today.plan"}
				if tc.want[name] {
					want = []string{"money.used", "today.plan"}
				}
				if got := boardIDs(readBoard(t, c, key)); !slices.Equal(got, want) {
					t.Errorf("%s is sent %v, want %v", name, got, want)
				}
				list := apitest.Decode[wire.ModuleList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/modules", nil))
				if got := slices.Contains(list.Widgets, "money.used"); got != tc.want[name] {
					t.Errorf("%s: GET /modules lists money.used %v, want %v", name, got, tc.want[name])
				}
				if !slices.Contains(list.Widgets, "today.plan") {
					t.Errorf("%s: GET /modules leaves out the core module's today.plan", name)
				}
			}
		})
	}
}

// With a module off, its tile on a kid's board is a hidden tile: the kid's
// answers are the same as on a board that never had it (the probing rule),
// the stored tile survives their save and their put back byte for byte, and
// it is sent again, unchanged, when the module is switched back on.
func TestAnOffModulesTileIsHiddenFromAKidsWritesLikeAnyOther(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	fi, wren := ts.Person(t, "Fi"), ts.Person(t, "Wren")
	parent := ts.AsParent(t)
	week := []int{1, 1, 1, 1, 1, 1, 1}
	settings := json.RawMessage(`{"rows":3}`)
	off := tile("chores.week", "chores.week")
	off.Settings = settings
	off.Schedule = &wire.Schedule{Hours: week, WhileOff: "replace", ReplaceWith: "today.plan"}
	keyOf := func(id int64) string { return fmt.Sprintf("me.%d", id) }
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+keyOf(fi.ID),
		wire.BoardInput{Items: []wire.BoardItem{tile("today.plan", "today.plan"), off, tile("today.leave", "today.leave")}}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/"+keyOf(wren.ID),
		wire.BoardInput{Items: []wire.BoardItem{tile("today.plan", "today.plan"), tile("today.leave", "today.leave")}}), http.StatusOK)
	stored := func() store.Board {
		t.Helper()
		b, err := ts.DB.BoardGet(t.Context(), keyOf(fi.ID))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	before := stored()
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/chores", wire.ModuleInput{IsEnabled: false}), http.StatusOK)

	type kid struct {
		key string
		c   *apitest.Client
	}
	kids := []kid{{keyOf(fi.ID), ts.AsPerson(t, fi.ID)}, {keyOf(wren.ID), ts.AsPerson(t, wren.ID)}}
	answer := func(k kid, method string, body any) string {
		t.Helper()
		resp := apitest.Do(t, k.c, method, "/api/v1/boards/"+k.key, body)
		defer func() { _ = resp.Body.Close() }()
		var got map[string]any
		if resp.StatusCode != http.StatusNoContent {
			if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
		}
		delete(got, "savedAt")
		if got["key"] == k.key {
			delete(got, "key")
		}
		return fmt.Sprintf("%d %s", resp.StatusCode, mustJSON(t, got))
	}
	for _, step := range []struct {
		name   string
		method string
		body   any
	}{
		{"read", http.MethodGet, nil},
		{"send it back", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{tile("today.plan", "today.plan"), tile("today.leave", "today.leave")}}},
		{"read again", http.MethodGet, nil},
		{"the off module's widget", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{tile("chores.week", "chores.week")}}},
		{"a widget nobody has", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{tile("u", "gone.widget")}}},
		{"take the hidden tile's id", http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{tile("chores.week", "basics.note"), tile("today.leave", "today.leave")}}},
		{"read after the id", http.MethodGet, nil},
		{"put back", http.MethodDelete, nil},
		{"read after putting back", http.MethodGet, nil},
		{"put back again", http.MethodDelete, nil},
	} {
		with, without := answer(kids[0], step.method, step.body), answer(kids[1], step.method, step.body)
		if with != without {
			t.Errorf("%s: with the off module's tile %s, without %s", step.name, with, without)
		}
	}
	// The off module's widget is refused with the sentence of an unknown one.
	offTry := answer(kids[0], http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{tile("chores.week", "chores.week")}})
	missingTry := answer(kids[0], http.MethodPut, wire.BoardInput{Items: []wire.BoardItem{tile("u", "gone.widget")}})
	if offTry != missingTry {
		t.Errorf("an off module's widget is answered %s, an unknown one %s", offTry, missingTry)
	}

	// After all that the stored tile is the one the parent saved.
	var kept *store.BoardItem
	for _, it := range stored().Items {
		if it.Widget == "chores.week" {
			kept = &it
		}
	}
	var was store.BoardItem
	for _, it := range before.Items {
		if it.Widget == "chores.week" {
			was = it
		}
	}
	if kept == nil || kept.Cols != was.Cols || kept.Rows != was.Rows || !reflect.DeepEqual(kept.Settings, was.Settings) || kept.Schedule == nil {
		t.Fatalf("the stored tile is %+v, was %+v", kept, was)
	}

	// Switched back on, the kid is sent it again, unchanged.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/chores", wire.ModuleInput{IsEnabled: true}), http.StatusOK)
	got := readBoard(t, kids[0].c, keyOf(fi.ID))
	if len(got.Items) != 1 || got.Items[0].Widget != "chores.week" || got.Items[0].Size != "2x1" || !bytesEqualJSON(got.Items[0].Settings, settings) {
		t.Errorf("the kid is sent %+v after the module is back on", got.Items)
	}
}

func bytesEqualJSON(a, b json.RawMessage) bool { return string(a) == string(b) }
