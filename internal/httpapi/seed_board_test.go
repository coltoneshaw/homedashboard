package httpapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The seed leaves two made boards. The first, Kitchen, with a saved arrangement: five
// tiles on a grid of 6 by 3 that fill its one page. A parent is sent
// all five; a kid only the tiles they may see (the budget is the parents').
func TestTheSeedLeavesAMadeBoardWithAnArrangement(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	ts.Seeded(t)
	parent := ts.AsParent(t)
	key := seed.KitchenBoardKey

	list := apitest.Decode[wire.MadeBoardList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/made-boards", nil))
	names := map[string]string{}
	for _, b := range list.Boards {
		names[b.Key] = b.Name
	}
	// The third is the sample project's board, which the projects module holds.
	if len(names) != 3 || names[key] != "Kitchen" || names[seed.HallBoardKey] != "Hall" || names["project-game-night"] != "Game night" {
		t.Fatalf("made boards: %+v", list.Boards)
	}

	all := []string{"calendar.week", "today.plan", "meals.tonight", "money.budget", "chores.grabs"}
	got := readBoard(t, parent, key)
	if !got.IsArranged || !slices.Equal(boardIDs(got), all) {
		t.Fatalf("a parent is sent %v (arranged %v), want %v", boardIDs(got), got.IsArranged, all)
	}
	if got.Grid == nil || got.Grid.Across != 6 || got.Grid.Down != 3 {
		t.Errorf("the grid is %+v, want 6 by 3", got.Grid)
	}
	area := 0
	for _, it := range got.Items {
		if it.ID != it.Widget {
			t.Errorf("tile %q is of widget %q: a widget placed once is named by its id, or the screen leaves it off", it.ID, it.Widget)
		}
		area += int(it.Size[0]-'0') * int(it.Size[2]-'0')
	}
	if area != 18 {
		t.Errorf("the tiles fill %d squares, want the 18 of one page", area)
	}

	for name, c := range map[string]*apitest.Client{"a kid": ts.AsPerson(t, ts.Person(t, "Fi").ID), "the wall": ts.AsDevice(t)} {
		want := []string{"calendar.week", "today.plan", "meals.tonight", "chores.grabs"}
		if g := readBoard(t, c, key); !g.IsArranged || !slices.Equal(boardIDs(g), want) {
			t.Errorf("%s is sent %v, want %v", name, boardIDs(g), want)
		}
	}
}

// The second made board, Hall, is one page of the week, every tile a widget
// the server lists and named by its id, and nothing on it is the parents'.
func TestTheSeedLeavesAHallBoard(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	ts.Seeded(t)
	want := []string{"fitness.week", "chores.race", "chores.week", "goals.year", "meals.week"}
	for name, c := range map[string]*apitest.Client{"a parent": ts.AsParent(t), "a kid": ts.AsPerson(t, ts.Person(t, "Fi").ID)} {
		got := readBoard(t, c, seed.HallBoardKey)
		if !got.IsArranged || !slices.Equal(boardIDs(got), want) {
			t.Fatalf("%s is sent %v (arranged %v), want %v", name, boardIDs(got), got.IsArranged, want)
		}
		for _, it := range got.Items {
			if it.ID != it.Widget {
				t.Errorf("tile %q is of widget %q: a widget placed once is named by its id", it.ID, it.Widget)
			}
		}
	}
}
