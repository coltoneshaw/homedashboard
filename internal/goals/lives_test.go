package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// lifeWant is what every reader shows of one goal in one state, on March 10
// (a Wednesday). A countdown has no track, so its track fields are unused.
type lifeWant struct {
	state, outcome string // the goal's State and Outcome
	chip, health   string // the track's chip and Health
	standing       string
	pace, running  bool // whether each line is sent
	ask            bool
	reached        bool  // HasReachedTarget
	current        int64 // Amounts.CurrentMilli; with target, both zero for a list
	target         int64 // Amounts.TargetMilli
	todos          int   // the goal's to-dos for the day
	inBox          bool  // the goal is among its container's goals
	counts         wire.GoalHealthCounts
	open           int // GoalsOpen, in both roll-ups
}

// TestEveryKindInEveryLife makes a goal of each kind and puts it in each
// state it can have, then reads it through every reader there is: the one
// goal (the sheet), the list for the day (tiles, Our year, the Sunday reset,
// the me page), its container (the container page and its roll-up), the
// list's roll-up and the to-do list. Each row says what it should read. A
// goal that is not open reads its state, never the kernel's score: no pace,
// no running line, no ask, no to-do. A closed goal counts its outcome in a
// roll-up; a goal put away counts nowhere.
func TestEveryKindInEveryLife(t *testing.T) {
	t.Parallel()
	mon, tue := dates.New(2027, 3, 8), dates.New(2027, 3, 9)
	kinds := map[string]func(t *testing.T, w *world, box goals.ContainerRow) goals.MadeGoal{
		"count": func(t *testing.T, w *world, box goals.ContainerRow) goals.MadeGoal {
			g := goals.ACount(t, w.db, goals.PlacedIn(box), goals.ForEach(w.finn), goals.Target(*goals.Whole(10)),
				goals.With(func(g *goals.GoalRow) {
					g.Title, g.Frame, g.Period, g.Rhythm, g.UnitLabel = "Run 10 miles a week", "repeating", "week", "week", "miles"
					g.StartOn, g.DueOn = mon, dates.Date{}
				}))
			goals.Logged(t, w.db, g.Tracks[0], mon, 2500)
			goals.Logged(t, w.db, g.Tracks[0], tue, 2500)
			return g
		},
		"habit": func(t *testing.T, w *world, box goals.ContainerRow) goals.MadeGoal {
			g := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.finn), goals.With(func(g *goals.GoalRow) { g.StartOn = mon }))
			goals.Logged(t, w.db, g.Tracks[0], mon, 1000)
			goals.Logged(t, w.db, g.Tracks[0], tue, 1000)
			return g
		},
		"measure": func(t *testing.T, w *world, box goals.ContainerRow) goals.MadeGoal {
			g := goals.AMeasure(t, w.db, goals.PlacedIn(box), goals.ForEach(w.finn))
			goals.Logged(t, w.db, g.Tracks[0], dates.New(2027, 3, 1), 78000)
			return g
		},
		"checklist": func(t *testing.T, w *world, box goals.ContainerRow) goals.MadeGoal {
			return goals.AChecklist(t, w.db, goals.PlacedIn(box), goals.ForEach(w.finn))
		},
		"countdown": func(t *testing.T, w *world, box goals.ContainerRow) goals.MadeGoal {
			return goals.ACountdown(t, w.db, goals.PlacedIn(box))
		},
	}
	none := wire.GoalHealthCounts{}
	onTrack := wire.GoalHealthCounts{OnTrack: 1}
	noStatus := wire.GoalHealthCounts{None: 1}

	// What each kind reads while open: the kernel's, and the same again
	// once it is closed and opened again.
	countOpen := lifeWant{
		state: "active", chip: "On track", health: "on_track", standing: "5 of 10 miles",
		running: true, ask: true, current: 5000, target: 10000, inBox: true, counts: onTrack, open: 1,
	}
	habitOpen := lifeWant{
		state: "active", chip: "On track", health: "on_track", standing: "2 of 3 times", running: true, ask: true,
		current: 2000, target: 3000, todos: 1, inBox: true, counts: onTrack, open: 1,
	}
	measureOpen := lifeWant{
		state: "active", chip: "On track", health: "on_track", standing: "78.0 min, heading to 75.0",
		pace: true, running: true, current: 78000, target: 75000, inBox: true, counts: onTrack, open: 1,
	}
	listOpen := lifeWant{
		state: "active", chip: "Not started", health: "none", standing: "0 of 1 step",
		pace: true, ask: true, todos: 1, inBox: true, counts: noStatus, open: 1,
	}
	countdownOpen := lifeWant{state: "active", inBox: true, counts: none, open: 1}

	type row struct {
		kind, life string
		want       lifeWant
	}
	rows := []row{
		{"count", "open", countOpen},
		{"count", "reached", lifeWant{
			state: "closed", outcome: "reached", chip: "Reached", health: "on_track",
			standing: "5 of 10 miles", current: 5000, target: 10000, counts: onTrack,
		}},
		{"count", "missed", lifeWant{
			state: "closed", outcome: "missed", chip: "Not reached", health: "none",
			standing: "5 of 10 miles", current: 5000, target: 10000, counts: noStatus,
		}},
		{"count", "dropped", lifeWant{
			state: "closed", outcome: "dropped", health: "none",
			standing: "5 of 10 miles", current: 5000, target: 10000, counts: noStatus,
		}},
		{"count", "put away", lifeWant{
			state: "active", chip: "Put away", health: "none",
			standing: "5 of 10 miles", current: 5000, target: 10000, inBox: true, counts: none,
		}},
		{"count", "reopened", countOpen},

		{"habit", "open", habitOpen},
		{"habit", "reached", lifeWant{
			state: "closed", outcome: "reached", chip: "Reached", health: "on_track",
			standing: "2 of 3 times", current: 2000, target: 3000, counts: onTrack,
		}},
		{"habit", "missed", lifeWant{
			state: "closed", outcome: "missed", chip: "Not reached", health: "none",
			standing: "2 of 3 times", current: 2000, target: 3000, counts: noStatus,
		}},
		{"habit", "dropped", lifeWant{
			state: "closed", outcome: "dropped", health: "none",
			standing: "2 of 3 times", current: 2000, target: 3000, counts: noStatus,
		}},
		{"habit", "put away", lifeWant{
			state: "active", chip: "Put away", health: "none",
			standing: "2 of 3 times", current: 2000, target: 3000, inBox: true, counts: none,
		}},
		{"habit", "reopened", habitOpen},

		{"measure", "open", measureOpen},
		{"measure", "reached", lifeWant{
			state: "closed", outcome: "reached", chip: "Reached", health: "on_track",
			standing: "78.0 min, heading to 75.0", current: 78000, target: 75000, counts: onTrack,
		}},
		{"measure", "missed", lifeWant{
			state: "closed", outcome: "missed", chip: "Not reached", health: "none",
			standing: "78.0 min, heading to 75.0", current: 78000, target: 75000, counts: noStatus,
		}},
		{"measure", "dropped", lifeWant{
			state: "closed", outcome: "dropped", health: "none",
			standing: "78.0 min, heading to 75.0", current: 78000, target: 75000, counts: noStatus,
		}},
		{"measure", "put away", lifeWant{
			state: "active", chip: "Put away", health: "none",
			standing: "78.0 min, heading to 75.0", current: 78000, target: 75000, inBox: true, counts: none,
		}},
		{"measure", "reopened", measureOpen},

		{"checklist", "open", listOpen},
		{"checklist", "reached", lifeWant{
			state: "closed", outcome: "reached", chip: "Reached", health: "on_track",
			standing: "0 of 1 step", counts: onTrack,
		}},
		{"checklist", "missed", lifeWant{
			state: "closed", outcome: "missed", chip: "Not reached", health: "none",
			standing: "0 of 1 step", counts: noStatus,
		}},
		{"checklist", "dropped", lifeWant{
			state: "closed", outcome: "dropped", health: "none",
			standing: "0 of 1 step", counts: noStatus,
		}},
		{"checklist", "put away", lifeWant{
			state: "active", chip: "Put away", health: "none",
			standing: "0 of 1 step", inBox: true, counts: none,
		}},
		{"checklist", "reopened", listOpen},

		{"countdown", "open", countdownOpen},
		{"countdown", "reached", lifeWant{state: "closed", outcome: "reached", counts: none}},
		{"countdown", "missed", lifeWant{state: "closed", outcome: "missed", counts: none}},
		{"countdown", "dropped", lifeWant{state: "closed", outcome: "dropped", counts: none}},
		{"countdown", "put away", lifeWant{state: "active", inBox: true, counts: none}},
		{"countdown", "reopened", countdownOpen},
	}
	for _, tc := range rows {
		t.Run(tc.kind+", "+tc.life, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			parent := w.parent(t)
			// A container cannot be put away while a goal in it is open
			// (put-away-goal-container refuses), so a goal put away with no
			// outcome is one whose container was stamped with it inside.
			box := goals.AContainer(t, w.db, goals.Named("Box"))
			if tc.life == "put away" {
				box = goals.AContainer(t, w.db, goals.Named("Box"), goals.PutAwayOn(march10))
			}
			g := kinds[tc.kind](t, w, box)
			path := fmt.Sprintf("/api/v1/goals/%d", g.Goal.ID)
			closeAs := func(outcome string) {
				state := "closed"
				apitest.WantStatus(t, send(t, parent, http.MethodPatch, path, wire.GoalChange{State: &state, Outcome: &outcome}), http.StatusOK)
			}
			switch tc.life {
			case "reached", "missed", "dropped":
				closeAs(tc.life)
			case "reopened":
				closeAs("reached")
				state := "active"
				apitest.WantStatus(t, send(t, parent, http.MethodPatch, path, wire.GoalChange{State: &state}), http.StatusOK)
			}
			want := tc.want

			// The one goal: the sheet.
			detail := read[wire.GoalDetail](t, parent, path)
			wantGoal(t, "the sheet", detail.Goal, want)
			if tc.kind == "countdown" && (detail.DaysLeft == nil || *detail.DaysLeft != 124) {
				t.Errorf("the sheet: days left %v, want 124", detail.DaysLeft)
			}

			// The list for the day: tiles, Our year, the reset, the me page.
			list := read[wire.GoalList](t, parent, fmt.Sprintf("/api/v1/goals?from=2027-03-10&to=2027-03-10&containerId=%d", box.ID))
			if len(list.Goals) != 1 || list.Goals[0].ID != g.Goal.ID {
				t.Fatalf("the list holds %d goals, want this one", len(list.Goals))
			}
			wantGoal(t, "the list", list.Goals[0], want)
			wantRollup(t, "the list's roll-up", list.Rollup, want.counts, want.open)

			// Its container, and the container's roll-up. A container still
			// in use holds only its open goals.
			c := read[wire.GoalContainerDetail](t, parent, fmt.Sprintf("/api/v1/goal-containers/%d", box.ID))
			if got := len(c.Goals) == 1; got != want.inBox {
				t.Errorf("the container holds %d goals, want it there %v", len(c.Goals), want.inBox)
			} else if got {
				wantGoal(t, "the container", c.Goals[0], want)
			}
			boxCounts, boxOpen := want.counts, want.open
			if tc.life != "put away" && want.state == "closed" {
				boxCounts, boxOpen = none, 0
			}
			wantRollup(t, "the container's roll-up", c.Rollup, boxCounts, boxOpen)

			// The to-do list.
			if got := len(goalTodos(t, parent, "2027-03-10")); got != want.todos {
				t.Errorf("the to-do list holds %d, want %d", got, want.todos)
			}
		})
	}
}

// wantGoal checks one goal as a reader sent it against what it should read.
func wantGoal(t *testing.T, reader string, g wire.Goal, want lifeWant) {
	t.Helper()
	if g.State != want.state || g.Outcome != want.outcome {
		t.Errorf("%s: state %q outcome %q, want %q and %q", reader, g.State, g.Outcome, want.state, want.outcome)
	}
	if want.standing == "" {
		if len(g.Tracks) != 0 {
			t.Errorf("%s: %d tracks, want none", reader, len(g.Tracks))
		}
		return
	}
	if len(g.Tracks) != 1 {
		t.Fatalf("%s: %d tracks, want one", reader, len(g.Tracks))
	}
	tr := g.Tracks[0]
	if tr.HealthLabel != want.chip || tr.Health != want.health {
		t.Errorf("%s: chip %q health %q, want %q and %q", reader, tr.HealthLabel, tr.Health, want.chip, want.health)
	}
	if tr.Standing != want.standing {
		t.Errorf("%s: reads %q, want %q", reader, tr.Standing, want.standing)
	}
	if (tr.Pace != nil) != want.pace || (tr.Running != nil) != want.running || (tr.Ask != nil) != want.ask {
		t.Errorf("%s: pace %v running %v ask %v, want %v, %v and %v",
			reader, tr.Pace != nil, tr.Running != nil, tr.Ask != nil, want.pace, want.running, want.ask)
	}
	if tr.HasReachedTarget != want.reached {
		t.Errorf("%s: reached %v, want %v", reader, tr.HasReachedTarget, want.reached)
	}
	var current, target int64
	if a := tr.Amounts; a != nil {
		current = a.CurrentMilli
		if a.TargetMilli != nil {
			target = *a.TargetMilli
		}
	}
	if current != want.current || target != want.target {
		t.Errorf("%s: %d of %d, want %d of %d", reader, current, target, want.current, want.target)
	}
}

// wantRollup checks a roll-up's counts and how many goals it holds open.
func wantRollup(t *testing.T, reader string, r wire.GoalRollup, counts wire.GoalHealthCounts, open int) {
	t.Helper()
	if r.Counts != counts || r.GoalsOpen != open || r.GoalsDone != 0 {
		t.Errorf("%s: %+v, open %d, done %d; want %+v, open %d, done 0", reader, r.Counts, r.GoalsOpen, r.GoalsDone, counts, open)
	}
}
