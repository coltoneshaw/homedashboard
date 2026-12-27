package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A habit that counts days sends the cells of its window while it is open
// and an empty list once a parent closes it: nobody can tick it.
func TestAClosedHabitSendsNoCells(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		close bool
	}{{"open", false}, {"closed", true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			g := goals.AHabit(t, w.db, goals.PlacedIn(goals.AContainer(t, w.db)))
			path := fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID)
			if tc.close {
				state, outcome := "closed", "dropped"
				apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{State: &state, Outcome: &outcome}), http.StatusOK)
			}
			got := read[wire.GoalDetail](t, w.parent(t), path)
			if len(got.Tracks) == 0 {
				t.Fatal("no tracks")
			}
			if n := len(got.Tracks[0].Cells); (n > 0) == tc.close {
				t.Errorf("%d cells, closed %v", n, tc.close)
			}
		})
	}
}
