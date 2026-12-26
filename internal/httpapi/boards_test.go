package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestBoards(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	wall := ts.AsDevice(t)
	events := ts.Published(t)

	// A board nobody has arranged is not an error: the screen shows its own layout.
	got := apitest.Decode[wire.Board](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/today", nil))
	if got.Key != "today" || got.IsArranged || len(got.Items) != 0 {
		t.Fatalf("before arranging: %+v", got)
	}

	in := wire.BoardInput{Items: []wire.BoardItem{
		{ID: "calendar.day", Widget: "calendar.day", Size: "2x3"},
		{ID: "me.person:3", Widget: "me.person", Size: "1x1", Settings: json.RawMessage(`{"personId":3}`)},
	}, Grid: &wire.BoardGrid{Across: 7, Down: 3}}

	// Only a parent arranges.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/boards/today", in), http.StatusForbidden)
	if got := events(); len(got) != 0 {
		t.Fatalf("a refused write published %v", got)
	}

	resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/today", in)
	apitest.WantStatus(t, resp, http.StatusOK)
	saved := apitest.Decode[wire.Board](t, resp)
	if !saved.IsArranged || len(saved.Items) != 2 || saved.Items[0].Size != "2x3" {
		t.Fatalf("saved: %+v", saved)
	}
	if got := events(); !slices.Equal(got, []string{"board.updated: dashboard"}) {
		t.Fatalf("events: %v", got)
	}

	// Every screen reads the same arrangement back, settings included.
	got = apitest.Decode[wire.Board](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/today", nil))
	if !got.IsArranged || len(got.Items) != 2 || got.Items[1].ID != "me.person:3" {
		t.Fatalf("read back: %+v", got)
	}
	if got.Grid == nil || got.Grid.Across != 7 || got.Grid.Down != 3 {
		t.Fatalf("the grid read back: %+v", got.Grid)
	}
	var settings struct {
		PersonID int `json:"personId"`
	}
	if err := json.Unmarshal(got.Items[1].Settings, &settings); err != nil || settings.PersonID != 3 {
		t.Fatalf("settings came back as %s (%v)", got.Items[1].Settings, err)
	}
	if got.Items[0].Settings != nil {
		t.Fatalf("a tile with no settings came back with %s", got.Items[0].Settings)
	}
	// Another board is its own.
	if other := apitest.Decode[wire.Board](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/me.3", nil)); other.IsArranged {
		t.Fatalf("me.3 should not be arranged: %+v", other)
	}

	valid := in.Items[0]
	bad := map[string]wire.BoardItem{
		"no id":                 {Widget: valid.Widget, Size: valid.Size},
		"a widget with no dot":  {ID: "x", Widget: "calendar", Size: valid.Size},
		"five cells wide":       {ID: "x", Widget: valid.Widget, Size: "5x1"},
		"four cells tall":       {ID: "x", Widget: valid.Widget, Size: "2x4"},
		"a size in words":       {ID: "x", Widget: valid.Widget, Size: "wide"},
		"settings far too long": {ID: "x", Widget: valid.Widget, Size: "1x1", Settings: json.RawMessage(`"` + strings.Repeat("a", 3000) + `"`)},
	}
	for name, item := range bad {
		body := wire.BoardInput{Items: []wire.BoardItem{item}}
		if resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/today", body); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422", name, resp.StatusCode)
		}
	}
	for name, grid := range map[string]wire.BoardGrid{
		"nine across": {Across: 9, Down: 3},
		"one down":    {Across: 6, Down: 1},
	} {
		body := wire.BoardInput{Items: []wire.BoardItem{valid}, Grid: &grid}
		if resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/today", body); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422", name, resp.StatusCode)
		}
	}
	twice := wire.BoardInput{Items: []wire.BoardItem{valid, valid}}
	if got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/today", twice), http.StatusUnprocessableEntity); got != "the tile calendar.day is on the board twice" {
		t.Fatalf("detail %q", got)
	}
	if resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/Not%20A%20Key", in); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("a key with spaces: status %d, want 422", resp.StatusCode)
	}
	if got := events(); len(got) != 0 {
		t.Fatalf("refused writes published %v", got)
	}
	if got = apitest.Decode[wire.Board](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/today", nil)); len(got.Items) != 2 {
		t.Fatalf("after only refusals: %+v", got)
	}

	// Forgetting it puts the screen back on its own layout.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/boards/today", nil), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/boards/today", nil), http.StatusNoContent)
	if got = apitest.Decode[wire.Board](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/today", nil)); got.IsArranged {
		t.Fatalf("after forgetting: %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/boards/today", nil), http.StatusNotFound)
}

func TestBoardSchedule(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	wall := ts.AsDevice(t)

	week := func(masks ...int) []int {
		h := make([]int, 7)
		copy(h, masks)
		return h
	}
	tile := func(id string, s *wire.Schedule) wire.BoardItem {
		return wire.BoardItem{ID: id, Widget: "basics.note", Size: "1x1", Schedule: s}
	}
	put := func(board *wire.Schedule, items ...wire.BoardItem) *http.Response {
		return apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/today", wire.BoardInput{Items: items, Schedule: board})
	}

	board := &wire.Schedule{Hours: week(0, 0, 0, 0, 0, 1<<24-1, 1<<24-1)}
	off := &wire.Schedule{Hours: week(0xFF, 0, 0, 0, 0, 0, 1<<23), WhileOff: "closeUp"}
	swap := &wire.Schedule{Hours: week(1), WhileOff: "replace", ReplaceWith: "a"}
	apitest.WantStatus(t, put(board, tile("a", nil), tile("b", off), tile("c", swap)), http.StatusOK)

	got := apitest.Decode[wire.Board](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/today", nil))
	if !reflect.DeepEqual(got.Schedule, board) || got.Items[0].Schedule != nil ||
		!reflect.DeepEqual(got.Items[1].Schedule, off) || !reflect.DeepEqual(got.Items[2].Schedule, swap) {
		t.Fatalf("read back: board %+v, tiles %+v", got.Schedule, got.Items)
	}

	// Saving without schedules clears them: today's behavior.
	apitest.WantStatus(t, put(nil, tile("a", nil)), http.StatusOK)
	got = apitest.Decode[wire.Board](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/today", nil))
	if got.Schedule != nil || got.Items[0].Schedule != nil {
		t.Fatalf("schedules were kept: %+v", got)
	}

	refusals := map[string]struct {
		board *wire.Schedule
		items []wire.BoardItem
		say   string
	}{
		"a mask past 24 bits": {nil, []wire.BoardItem{tile("a", &wire.Schedule{Hours: week(1 << 24), WhileOff: "closeUp"})}, "24 bits"},
		"no hours":            {nil, []wire.BoardItem{tile("a", &wire.Schedule{Hours: week(), WhileOff: "closeUp"})}, "no hours"},
		"no hours on a board": {&wire.Schedule{Hours: week()}, nil, "no hours"},
		"whileOff on a board": {&wire.Schedule{Hours: week(1), WhileOff: "closeUp"}, nil, "only hours"},
		"replace no one":      {nil, []wire.BoardItem{tile("a", &wire.Schedule{Hours: week(1), WhileOff: "replace"})}, "does not say which"},
		"replace itself":      {nil, []wire.BoardItem{tile("a", &wire.Schedule{Hours: week(1), WhileOff: "replace", ReplaceWith: "a"})}, "itself"},
		"replace a stranger":  {nil, []wire.BoardItem{tile("a", &wire.Schedule{Hours: week(1), WhileOff: "replace", ReplaceWith: "zz"})}, "not on this board"},
		"replace each other": {nil, []wire.BoardItem{
			tile("a", &wire.Schedule{Hours: week(1), WhileOff: "replace", ReplaceWith: "b"}),
			tile("b", &wire.Schedule{Hours: week(1), WhileOff: "replace", ReplaceWith: "a"}),
		}, "each other"},
		"closeUp naming a tile": {nil, []wire.BoardItem{tile("a", &wire.Schedule{Hours: week(1), WhileOff: "closeUp", ReplaceWith: "b"}), tile("b", nil)}, "closes up"},
	}
	// What the schema refuses before the store sees it.
	for name, s := range map[string]*wire.Schedule{
		"six days":               {Hours: []int{1, 1, 1, 1, 1, 1}, WhileOff: "closeUp"},
		"eight days":             {Hours: []int{1, 1, 1, 1, 1, 1, 1, 1}, WhileOff: "closeUp"},
		"a whileOff of no kind":  {Hours: week(1), WhileOff: "hide"},
		"a replaceWith too long": {Hours: week(1), WhileOff: "replace", ReplaceWith: strings.Repeat("a", 121)},
	} {
		apitest.WantStatus(t, put(nil, tile("a", s)), http.StatusUnprocessableEntity)
		t.Log(name)
	}
	for name, c := range refusals {
		if detail := apitest.WantProblem(t, put(c.board, c.items...), http.StatusBadRequest); !strings.Contains(detail, c.say) {
			t.Errorf("%s: %q, want it to say %q", name, detail, c.say)
		}
	}
}

func TestBoardSavedAt(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	in := wire.BoardInput{Items: []wire.BoardItem{{ID: "calendar.day", Widget: "calendar.day", Size: "2x3"}}}
	garden := apitest.Decode[wire.MadeBoard](t, apitest.Do(t, parent, http.MethodPost, madeBoards, wire.MadeBoardInput{Name: "Garden"}))
	for _, key := range []string{"today", fmt.Sprintf("me.%d", ts.Person(t, "Fi").ID), garden.Key} {
		path := "/api/v1/boards/" + key
		raw := func() map[string]any {
			var m map[string]any
			if err := json.NewDecoder(apitest.Do(t, parent, http.MethodGet, path, nil).Body).Decode(&m); err != nil {
				t.Fatal(err)
			}
			return m
		}
		if _, there := raw()["savedAt"]; there {
			t.Fatalf("%s: a board nobody arranged has a savedAt", key)
		}
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, path, in), http.StatusOK)
		first := apitest.Decode[wire.Board](t, apitest.Do(t, parent, http.MethodGet, path, nil)).SavedAt
		at, err := time.Parse(time.RFC3339, first)
		if err != nil || !strings.HasSuffix(first, "Z") || !at.Equal(ts.Clock.Now().Truncate(time.Second)) {
			t.Fatalf("%s: savedAt %q after a PUT at %s (%v)", key, first, ts.Clock.Now(), err)
		}
		ts.Clock.Advance(time.Minute)
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, path, in), http.StatusOK)
		later := apitest.Decode[wire.Board](t, apitest.Do(t, parent, http.MethodGet, path, nil)).SavedAt
		if later == first {
			t.Fatalf("%s: a later PUT left savedAt at %q", key, first)
		}
	}
}

// A widget that goes on a board once is kept only under its own id, or the
// screen would draw nothing for it. A tile stored before the rule stays.
func TestATileIsNamedSoTheScreenCanDrawIt(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	old := store.BoardItem{ID: "old", Widget: "calendar.week", Cols: 1, Rows: 1}
	tile := func(id, widget string) wire.BoardItem { return wire.BoardItem{ID: id, Widget: widget, Size: "1x1"} }
	for _, tc := range []struct {
		name  string
		items []wire.BoardItem
		says  string
	}{
		{"once, under another id", []wire.BoardItem{tile("x", "calendar.day")}, "the tile x must be named calendar.day"},
		{"a stored id on another widget", []wire.BoardItem{tile("old", "calendar.month")}, "the tile old must be named calendar.month"},
		{"one bad among good", []wire.BoardItem{tile("calendar.day", "calendar.day"), tile("y", "calendar.week")}, "the tile y must be named calendar.week"},
		{"once, under its own id", []wire.BoardItem{tile("calendar.day", "calendar.day")}, ""},
		{"repeatable", []wire.BoardItem{tile("note-1", "basics.note"), tile("note-2", "basics.note")}, ""},
		{"named by what it shows", []wire.BoardItem{tile("goals.goal:3", "goals.goal")}, ""},
		{"a widget no module has", []wire.BoardItem{tile("z", "gone.widget")}, ""},
		{"stored before the rule", []wire.BoardItem{tile(old.ID, old.Widget)}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Each case starts from a board holding one tile stored before
			// the rule.
			if _, _, err := ts.DB.BoardChange(context.Background(), "today", func(*store.Board) (*store.Board, error) {
				return &store.Board{Items: []store.BoardItem{old}}, nil
			}); err != nil {
				t.Fatal(err)
			}
			resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/boards/today", wire.BoardInput{Items: tc.items})
			if tc.says != "" {
				if got := apitest.WantProblem(t, resp, http.StatusUnprocessableEntity); got != tc.says {
					t.Errorf("detail %q, want %q", got, tc.says)
				}
				return
			}
			apitest.WantStatus(t, resp, http.StatusOK)
		})
	}
}
