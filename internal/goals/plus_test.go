package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestGoalsPlus(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	under := goals.With(func(g *goals.GoalRow) { g.IsUnderPlus, g.LogLabel = true, "We went" })
	// Fi and Wren each have a number on one goal; a second is Fi's alone;
	// a third is not under +; a fourth is closed.
	both := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi, w.wren), under)
	fiOnly := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi), under)
	goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi))
	goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi), under,
		goals.ClosedOn(march10, "missed"))

	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		want   map[int64]int64 // goal id to the person it is sent for, or 0
		count  int
	}{
		{"a parent", func() *apitest.Client { return w.parent(t) }, nil, 3},
		{"a kid", func() *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, map[int64]int64{both.Goal.ID: w.fi.ID, fiOnly.Goal.ID: w.fi.ID}, 2},
		{"the other kid", func() *apitest.Client { return w.env.AsPerson(t, w.wren.ID) }, map[int64]int64{both.Goal.ID: w.wren.ID}, 1},
		{"the bare wall", func() *apitest.Client { return w.wall(t) }, nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := w.db.Statements()
			resp := send(t, tc.client(), http.MethodGet, "/api/v1/goals/plus", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			if used := w.db.Statements() - before; used > 40 {
				t.Errorf("sent %d statements", used)
			}
			got := apitest.Decode[wire.GoalPlusList](t, resp)
			if len(got.Items) != tc.count {
				t.Fatalf("items %+v; want %d", got.Items, tc.count)
			}
			for _, it := range got.Items {
				if it.LogLabel != "We went" || it.ValueMilli != 1000 || it.PersonID == nil {
					t.Errorf("item %+v", it)
				}
				if p, ok := tc.want[it.GoalID]; tc.want != nil && (!ok || *it.PersonID != p) {
					t.Errorf("item %+v is not this reader's", it)
				}
			}
		})
	}
}

func TestPlusRefusesWhatTakesMoreThanATap(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	on := true
	list := goals.AChecklist(t, w.db, goals.ForEach(w.fi))
	resp := send(t, w.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", list.Goal.ID), wire.GoalChange{IsUnderPlus: &on})
	apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
}
