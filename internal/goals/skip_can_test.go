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

// TestCanSkipIsWhatTheRouteTakes holds a goal's can.canSkip equal to what
// POST /goal-skips does with a skip of the window holding today, over every
// kind of goal: the flag and the route read one rule.
func TestCanSkipIsWhatTheRouteTakes(t *testing.T) {
	t.Parallel()
	paused := "paused"
	for _, tc := range []struct {
		name    string
		asKid   bool
		make    func(g *garden, t *testing.T, in goals.GoalOpt, box int64) int64
		canSkip bool
		status  int
		want    string
	}{
		{name: "an open goal", make: func(g *garden, t *testing.T, in goals.GoalOpt, _ int64) int64 { return aSkippableHabit(g, t, in) }, canSkip: true, status: http.StatusOK},
		{name: "a kid", asKid: true, make: func(g *garden, t *testing.T, in goals.GoalOpt, _ int64) int64 { return aSkippableHabit(g, t, in) }, status: http.StatusForbidden, want: "This needs a parent."},
		{
			name: "a closed goal",
			make: func(g *garden, t *testing.T, in goals.GoalOpt, box int64) int64 {
				return goals.AHabit(t, g.db, in, goals.ClosedOn(march10, "missed")).Goal.ID
			},
			status: http.StatusConflict, want: "This goal is closed.",
		},
		{
			name: "an archived goal",
			make: func(g *garden, t *testing.T, in goals.GoalOpt, box int64) int64 {
				id := aSkippableHabit(g, t, in)
				goals.Archive(t, g.db, id)
				return id
			},
			status: http.StatusConflict, want: "This goal is closed.",
		},
		{
			name: "an ended goal",
			make: func(g *garden, t *testing.T, in goals.GoalOpt, box int64) int64 {
				id := goals.AHabit(t, g.db, in, goals.ForEach(g.wren)).Goal.ID
				g.makeActive(t, g.wren, false)
				return id
			},
			status: http.StatusConflict, want: "This goal has ended.",
		},
		{
			name: "a gone goal",
			make: func(g *garden, t *testing.T, in goals.GoalOpt, box int64) int64 {
				g.plants.set(waterings, reading("a", march1, 1))
				id := g.makeFed(t, aFedGoal(box, waterings)).ID
				g.plants.state = home.GoalSourceState{State: home.GoalSourceMissing, Detail: "That plant is no longer here."}
				g.run(t)
				return id
			},
			status: http.StatusConflict, want: "What this goal counts is no longer there.",
		},
		{
			name: "a paused goal",
			make: func(g *garden, t *testing.T, in goals.GoalOpt, box int64) int64 {
				id := aSkippableHabit(g, t, in)
				resp := send(t, g.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", id), wire.GoalChange{State: &paused})
				apitest.WantStatus(t, resp, http.StatusOK)
				return id
			},
			canSkip: true, status: http.StatusOK,
		},
		{
			name: "a goal with no window",
			make: func(g *garden, t *testing.T, in goals.GoalOpt, box int64) int64 {
				return goals.ACountdown(t, g.db, in).Goal.ID
			},
			status: http.StatusUnprocessableEntity, want: "This goal has no week or month to skip.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			id := tc.make(g, t, goals.PlacedIn(box), box.ID)
			c := g.parent(t)
			if tc.asKid {
				c = g.env.AsPerson(t, g.fi.ID)
			}
			if got := read[wire.GoalDetail](t, g.parent(t), fmt.Sprintf("/api/v1/goals/%d", id)).Can.CanSkip; !tc.asKid && got != tc.canSkip {
				t.Errorf("canSkip = %v, want %v", got, tc.canSkip)
			}
			if tc.asKid {
				if got := read[wire.GoalDetail](t, c, fmt.Sprintf("/api/v1/goals/%d", id)).Can.CanSkip; got != tc.canSkip {
					t.Errorf("canSkip for the kid = %v, want %v", got, tc.canSkip)
				}
			}
			resp := send(t, c, http.MethodPost, "/api/v1/goal-skips", skipBody(id, march10))
			if tc.want == "" {
				apitest.WantStatus(t, resp, tc.status)
			} else if got := apitest.WantProblem(t, resp, tc.status); got != tc.want {
				t.Errorf("refused with %q, want %q", got, tc.want)
			}
			if took := tc.status == http.StatusOK; took != tc.canSkip {
				t.Errorf("the route took it: %v, canSkip: %v", took, tc.canSkip)
			}
		})
	}
}

// aSkippableHabit is a weekly habit for Fi that a parent may skip today.
func aSkippableHabit(g *garden, t *testing.T, in goals.GoalOpt) int64 {
	t.Helper()
	return goals.AHabit(t, g.db, in, goals.ForEach(g.fi)).Goal.ID
}
