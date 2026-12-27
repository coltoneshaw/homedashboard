package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A goal that is two things at once is read in the one order of its
// standing (ended, paused, gone, unread, live) by every reader: its chip, its
// cells, canSkip, the skip route, the entry route and the roll-up.
func TestEveryReaderTakesTheOneStandingOrder(t *testing.T) {
	t.Parallel()
	paused := "paused"
	for _, tc := range []struct {
		name      string
		make      func(g *garden, t *testing.T, box int64) (id int64, trackID int64)
		label     string
		cells     bool
		canSkip   bool
		skip      int
		skipWant  string
		entryWant string
		rollup    [3]int // paused, gone, ended-free open tracks counted as paused
	}{
		{
			name: "paused and gone",
			make: func(g *garden, t *testing.T, box int64) (int64, int64) {
				g.plants.set(waterings, reading("a", march1, 1))
				id := g.makeFed(t, aFedGoal(box, waterings)).ID
				g.plants.state = home.GoalSourceState{State: home.GoalSourceMissing, Detail: "That plant is no longer here."}
				g.run(t)
				resp := send(t, g.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", id), wire.GoalChange{State: &paused})
				apitest.WantStatus(t, resp, http.StatusOK)
				return id, 0
			},
			label: "Paused since Mar 10", cells: true, canSkip: true, skip: http.StatusOK,
			entryWant: "This goal is paused.",
			rollup:    [3]int{1, 0, 0},
		},
		{
			name: "ended and paused",
			make: func(g *garden, t *testing.T, box int64) (int64, int64) {
				id := goals.AHabit(t, g.db, goals.PlacedIn(goals.AContainer(t, g.db)), goals.SharedBy(g.wren)).Goal.ID
				resp := send(t, g.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", id), wire.GoalChange{State: &paused})
				apitest.WantStatus(t, resp, http.StatusOK)
				g.makeActive(t, g.wren, false)
				return id, 0
			},
			label: "Ended", cells: false, skip: http.StatusConflict, skipWant: "This goal has ended.",
			entryWant: "This goal has ended.",
			rollup:    [3]int{0, 0, 0},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			id, _ := tc.make(g, t, box.ID)
			c := g.parent(t)
			path := fmt.Sprintf("/api/v1/goals/%d", id)
			d := read[wire.GoalDetail](t, c, path)
			if len(d.Tracks) == 0 {
				t.Fatal("no tracks")
			}
			tr := d.Tracks[0]
			if tr.HealthLabel != tc.label {
				t.Errorf("chip %q, want %q", tr.HealthLabel, tc.label)
			}
			if (len(tr.Cells) > 0) != tc.cells {
				t.Errorf("%d cells, want cells %v", len(tr.Cells), tc.cells)
			}
			if d.Can.CanSkip != tc.canSkip {
				t.Errorf("canSkip %v, want %v", d.Can.CanSkip, tc.canSkip)
			}
			resp := send(t, c, http.MethodPost, "/api/v1/goal-skips", skipBody(id, march10))
			if tc.skipWant == "" {
				apitest.WantStatus(t, resp, tc.skip)
			} else if got := apitest.WantProblem(t, resp, tc.skip); got != tc.skipWant {
				t.Errorf("skip refused with %q, want %q", got, tc.skipWant)
			}
			resp = send(t, c, http.MethodPost, path+"/entries", wire.GoalEntryLog{TrackID: tr.TrackID, ValueMilli: 1000})
			if got := apitest.WantProblem(t, resp, http.StatusConflict); got != tc.entryWant {
				t.Errorf("entry refused with %q, want %q", got, tc.entryWant)
			}
			r := read[wire.GoalList](t, c, "/api/v1/goals").Rollup
			if r.Paused != tc.rollup[0] || r.Gone != tc.rollup[1] {
				t.Errorf("rollup paused %d gone %d, want %d and %d", r.Paused, r.Gone, tc.rollup[0], tc.rollup[1])
			}
		})
	}
}
