package httpapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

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
