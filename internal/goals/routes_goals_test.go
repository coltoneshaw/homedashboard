package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// aNewHabit is a body that makes a habit for Finn and Wren, a number each.
func aNewHabit(w *world, containerID int64) wire.GoalNew {
	target := int64(3000)
	return wire.GoalNew{
		ContainerID: containerID, Title: "Get outside", TypeKey: "habit", Frame: "repeating", Period: "week",
		Rhythm: "week", TargetMilli: &target, StartOn: "2027-03-08", Audience: "people", Tracking: "each",
		OwnerIDs: []int64{w.finn.ID, w.wren.ID},
	}
}

func TestMakeGoalRefusals(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	steps := []wire.GoalStepNew{{Title: "Pack"}}
	none := int64(0)
	// The stored creator of a goal made by each client that may make one: a
	// person's id, or NULL for a token with no person.
	maker := map[string]*int64{
		"a parent": &w.alex.ID,
		"a parent with no person, an admin token": nil,
	}
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		change func(*wire.GoalNew)
		status int
	}{
		{"a parent", func() *apitest.Client { return w.parent(t) }, func(*wire.GoalNew) {}, http.StatusOK},
		{"a parent with no person, an admin token", func() *apitest.Client { return w.env.AsService(t, "admin") }, func(*wire.GoalNew) {}, http.StatusOK},
		{"a write token", func() *apitest.Client { return w.env.AsService(t, "write") }, func(*wire.GoalNew) {}, http.StatusForbidden},
		{"a kid", func() *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, func(*wire.GoalNew) {}, http.StatusForbidden},
		{"the wall with nobody signed in", func() *apitest.Client { return w.wall(t) }, func(*wire.GoalNew) {}, http.StatusForbidden},
		{"a type that is not there", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.TypeKey = "nope" }, http.StatusUnprocessableEntity},
		{"a container that is not there", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.ContainerID = 9999 }, http.StatusUnprocessableEntity},
		{"a frame the type does not offer", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) {
			b.Frame, b.Period, b.DueOn = "by_date", "", "2027-06-01"
		}, http.StatusUnprocessableEntity},
		{"a repeating goal with no period", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.Period = "" }, http.StatusUnprocessableEntity},
		{"a pace longer than the period", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.Rhythm = "month" }, http.StatusUnprocessableEntity},
		{"no target", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.TargetMilli = nil }, http.StatusUnprocessableEntity},
		{"weekdays off a weekly goal", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.Period, b.Rhythm, b.Weekdays = "month", "month", 5 }, http.StatusUnprocessableEntity},
		{"an owner who is not there", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.OwnerIDs = []int64{9999} }, http.StatusUnprocessableEntity},
		{"an owner who is also a supporter", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.SupportIDs = []int64{w.finn.ID} }, http.StatusUnprocessableEntity},
		{"people with no owner", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.OwnerIDs = []int64{} }, http.StatusUnprocessableEntity},
		{"a household goal with an owner", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.Audience, b.Tracking = "household", "shared" }, http.StatusUnprocessableEntity},
		{"steps on a habit", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.Steps = steps }, http.StatusUnprocessableEntity},
		{"a title that is too long", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.Title = string(make([]byte, 81)) }, http.StatusUnprocessableEntity},
		{"a start that is a date no one has", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.StartOn = "2027-02-30" }, http.StatusUnprocessableEntity},
		{"a unit the type fixes", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.UnitLabel = "runs" }, http.StatusUnprocessableEntity},
		{"a start equal to the target", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.StartMilli = b.TargetMilli }, http.StatusUnprocessableEntity},
		{"a year goal due in another year", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) {
			b.TypeKey, b.Frame, b.Period, b.Rhythm, b.StartOn, b.DueOn = "count", "year", "", "month", "2027-01-01", "2029-12-31"
			b.Audience, b.Tracking, b.OwnerIDs = "household", "shared", []int64{}
		}, http.StatusUnprocessableEntity},
		{"a supporter listed twice", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.SupportIDs = []int64{w.wren.ID, w.wren.ID} }, http.StatusUnprocessableEntity},
		{"more owners than a household has", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.OwnerIDs = make([]int64, 21) }, http.StatusUnprocessableEntity},
		{"more supporters than a household has", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.SupportIDs = make([]int64, 21) }, http.StatusUnprocessableEntity},
		{"more steps than a list holds", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.Steps = make([]wire.GoalStepNew, 101) }, http.StatusUnprocessableEntity},
		{"a zero target is a target", func() *apitest.Client { return w.parent(t) }, func(b *wire.GoalNew) { b.TargetMilli = &none }, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := aNewHabit(w, box.ID)
			tc.change(&body)
			resp := send(t, tc.client(), http.MethodPost, "/api/v1/goals", body)
			if want, ok := maker[tc.name]; ok {
				apitest.WantStatus(t, resp, tc.status)
				made := apitest.Decode[wire.GoalDetail](t, resp)
				stored, err := goals.GetGoal(t.Context(), w.db, made.ID)
				if err != nil {
					t.Fatalf("reading the stored goal: %v", err)
				}
				switch {
				case want == nil && stored.CreatedByID != nil:
					t.Errorf("created_by_id = %d, want NULL", *stored.CreatedByID)
				case want != nil && (stored.CreatedByID == nil || *stored.CreatedByID != *want):
					t.Errorf("created_by_id = %v, want %d", stored.CreatedByID, *want)
				}
				return
			}
			apitest.WantStatus(t, resp, tc.status)
		})
	}
}

func TestMakeGoalOfEachType(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	published := w.env.Published(t)
	target, start := int64(12000), int64(80000)
	for _, tc := range []struct {
		name  string
		body  wire.GoalNew
		check func(*testing.T, wire.GoalDetail)
	}{
		{
			"a count for the household, in a unit of its own",
			wire.GoalNew{
				ContainerID: box.ID, Title: "Read twelve books", TypeKey: "count", Frame: "year", Rhythm: "month",
				TargetMilli: &target, UnitLabel: "books", StartOn: "2027-01-01", Audience: "household", Tracking: "shared",
				OwnerIDs: []int64{}, Why: "Because.",
			},
			func(t *testing.T, g wire.GoalDetail) {
				if g.DueOn == nil || *g.DueOn != "2027-12-31" || g.Unit.Label != "books" || g.Why != "Because." ||
					len(g.Tracks) != 1 || g.Tracks[0].PersonID != nil {
					t.Errorf("made %+v", g)
				}
			},
		},
		{
			"a measure for one person",
			wire.GoalNew{
				ContainerID: box.ID, Title: "Ride faster", TypeKey: "measure", Frame: "by_date", Rhythm: "month",
				StartMilli: &start, TargetMilli: &target, UnitKind: "duration", UnitLabel: "min", StartOn: "2027-01-04",
				DueOn: "2027-06-30", Audience: "people", Tracking: "shared", OwnerIDs: []int64{w.finn.ID},
				SupportIDs: []int64{w.jo.ID},
			},
			func(t *testing.T, g wire.GoalDetail) {
				if g.Unit.Kind != "duration" || g.Shape != "level" || !slices.Equal(g.OwnerIDs, []int64{w.finn.ID}) ||
					!slices.Equal(g.SupportIDs, []int64{w.jo.ID}) {
					t.Errorf("made %+v", g)
				}
			},
		},
		{
			"a list with a gate",
			wire.GoalNew{
				ContainerID: box.ID, Title: "Get ready", TypeKey: "checklist", Frame: "by_date", Rhythm: "each",
				StartOn: "2027-03-10", DueOn: "2027-03-31", Audience: "household", Tracking: "shared", OwnerIDs: []int64{},
				Steps: []wire.GoalStepNew{{Title: "Pack"}, {Title: "Check the car", IsGate: true, WeekOf: "2027-03-15"}},
			},
			func(t *testing.T, g wire.GoalDetail) {
				if len(g.Steps) != 2 || g.Steps[0].Title != "Pack" || !g.Steps[1].IsGate || g.Steps[1].SortOrder != 2 {
					t.Errorf("steps %+v", g.Steps)
				}
			},
		},
		{
			"a countdown has no number",
			wire.GoalNew{
				ContainerID: box.ID, Title: "Lake trip", TypeKey: "countdown", Frame: "by_date", StartOn: "2027-03-10",
				DueOn: "2027-07-12", Audience: "household", Tracking: "shared", OwnerIDs: []int64{},
			},
			func(t *testing.T, g wire.GoalDetail) {
				if len(g.Tracks) != 0 || g.Rhythm != "" {
					t.Errorf("made %+v", g)
				}
			},
		},
		{
			"a habit for each of two",
			aNewHabit(w, box.ID),
			func(t *testing.T, g wire.GoalDetail) {
				if len(g.Tracks) != 2 || g.Period != "week" {
					t.Errorf("made %+v", g)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := send(t, w.parent(t), http.MethodPost, "/api/v1/goals", tc.body)
			apitest.WantStatus(t, resp, http.StatusOK)
			made := apitest.Decode[wire.GoalDetail](t, resp)
			if made.Title != tc.body.Title || made.State != "active" {
				t.Errorf("made %q in state %q", made.Title, made.State)
			}
			tc.check(t, made)
			got := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", made.ID))
			if got.ID != made.ID {
				t.Errorf("the goal is not on its own route: %+v", got)
			}
		})
	}
	if got := published(); len(got) != 5 || got[0] != "goals.goal.created: goals,todos" {
		t.Errorf("published %q", got)
	}
}

func TestChangeGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	s := func(v string) *string { return &v }
	n := func(v int64) *int64 { return &v }
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		change wire.GoalChange
		status int
		check  func(*testing.T, wire.GoalDetail)
	}{
		{
			"words and a target", func() *apitest.Client { return w.parent(t) },
			wire.GoalChange{Title: s("Out each day"), Why: s("Air."), TargetMilli: n(5000)},
			http.StatusOK,
			func(t *testing.T, g wire.GoalDetail) {
				if g.Title != "Out each day" || g.Why != "Air." || len(g.Tracks) != 2 || g.Tracks[0].Amounts == nil || g.Tracks[0].Amounts.TargetMilli == nil || *g.Tracks[0].Amounts.TargetMilli != 5000 {
					t.Errorf("changed %+v", g)
				}
			},
		},
		{"a kid", func() *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, wire.GoalChange{Title: s("Mine")}, http.StatusForbidden, nil},
		{"the wall", func() *apitest.Client { return w.wall(t) }, wire.GoalChange{Title: s("Mine")}, http.StatusForbidden, nil},
		{"a container that is not there", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{ContainerID: n(9999)}, http.StatusUnprocessableEntity, nil},
		{"a pace longer than the period", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{Rhythm: s("year")}, http.StatusUnprocessableEntity, nil},
		{"an end day on a goal with none", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{DueOn: s("2027-12-31")}, http.StatusUnprocessableEntity, nil},
		{"an outcome without a state", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{Outcome: s("missed")}, http.StatusUnprocessableEntity, nil},
		{"more owners than a household has", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{OwnerIDs: make([]int64, 21)}, http.StatusUnprocessableEntity, nil},
		{"more supporters than a household has", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{SupportIDs: make([]int64, 21)}, http.StatusUnprocessableEntity, nil},
		{"closing with no outcome", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{State: s("closed")}, http.StatusUnprocessableEntity, nil},
		{"opening one that is open", func() *apitest.Client { return w.parent(t) }, wire.GoalChange{State: s("active")}, http.StatusConflict, nil},
		{
			"closing it", func() *apitest.Client { return w.parent(t) },
			wire.GoalChange{State: s("closed"), Outcome: s("dropped")},
			http.StatusOK,
			func(t *testing.T, g wire.GoalDetail) {
				if g.State != "closed" || g.Outcome != "dropped" || g.Can.CanLogByHand {
					t.Errorf("closed %+v", g)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			habit := goals.AHabit(t, w.db, goals.ForEach(w.finn, w.wren))
			resp := send(t, tc.client(), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID), tc.change)
			apitest.WantStatus(t, resp, tc.status)
			if tc.check != nil {
				tc.check(t, apitest.Decode[wire.GoalDetail](t, resp))
			}
		})
	}

	t.Run("a closed goal is held, and opens again", func(t *testing.T) {
		habit := goals.AHabit(t, w.db, goals.ForEach(w.finn), goals.ClosedOn(march10, "missed"))
		path := fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID)
		apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{Title: s("Again")}), http.StatusConflict)
		resp := send(t, w.parent(t), http.MethodPatch, path, wire.GoalChange{State: s("active")})
		apitest.WantStatus(t, resp, http.StatusOK)
		if g := apitest.Decode[wire.GoalDetail](t, resp); g.State != "active" || g.Outcome != "" {
			t.Errorf("opened %+v", g)
		}
	})
	t.Run("a closed goal", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			change wire.GoalChange
			status int
		}{
			{"closed again", wire.GoalChange{State: s("closed"), Outcome: s("dropped")}, http.StatusConflict},
			{"opened with an outcome", wire.GoalChange{State: s("active"), Outcome: s("reached")}, http.StatusUnprocessableEntity},
		} {
			t.Run(tc.name, func(t *testing.T) {
				habit := goals.AHabit(t, w.db, goals.ForEach(w.finn), goals.ClosedOn(march10, "missed"))
				path := fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID)
				apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, path, tc.change), tc.status)
				if got := read[wire.GoalDetail](t, w.parent(t), path); got.State != "closed" || got.Outcome != "missed" {
					t.Errorf("after the refusal the goal reads %q, %q; it must stay as it was", got.State, got.Outcome)
				}
			})
		}
	})
	t.Run("a goal that is not there", func(t *testing.T) {
		apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, "/api/v1/goals/99999", wire.GoalChange{Title: s("x")}), http.StatusNotFound)
	})
}

func TestTickAStep(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	list := goals.AChecklist(t, w.db)
	published := w.env.Published(t)
	step := func(i int) string { return fmt.Sprintf("/api/v1/goals/%d/steps/%d", list.Goal.ID, list.Steps[i].ID) }
	done := func(g wire.GoalDetail, i int) bool { return g.Steps[i].IsDone }
	for _, tc := range []struct {
		name   string
		client func() *apitest.Client
		path   string
		isDone bool
		status int
		want   bool
	}{
		{"a parent ticks", func() *apitest.Client { return w.parent(t) }, step(0), true, http.StatusOK, true},
		{"ticking again changes nothing", func() *apitest.Client { return w.parent(t) }, step(0), true, http.StatusOK, true},
		{"a parent puts it back", func() *apitest.Client { return w.parent(t) }, step(0), false, http.StatusOK, false},
		{"putting back one not ticked", func() *apitest.Client { return w.parent(t) }, step(0), false, http.StatusOK, false},
		{"a kid ticks", func() *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, step(0), true, http.StatusOK, true},
		{"a kid ticks a gate", func() *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }, step(1), true, http.StatusForbidden, false},
		{"a parent ticks a gate", func() *apitest.Client { return w.parent(t) }, step(1), true, http.StatusOK, true},
		{"the wall ticks nothing", func() *apitest.Client { return w.wall(t) }, step(0), true, http.StatusForbidden, false},
		{"a step that is not there", func() *apitest.Client { return w.parent(t) }, fmt.Sprintf("/api/v1/goals/%d/steps/99999", list.Goal.ID), true, http.StatusNotFound, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := send(t, tc.client(), http.MethodPut, tc.path, wire.GoalStepSet{IsDone: tc.isDone})
			apitest.WantStatus(t, resp, tc.status)
			if tc.status != http.StatusOK {
				return
			}
			i := 0
			if tc.path == step(1) {
				i = 1
			}
			if got := done(apitest.Decode[wire.GoalDetail](t, resp), i); got != tc.want {
				t.Errorf("step %d done is %v, want %v", i, got, tc.want)
			}
		})
	}
	if got := published(); len(got) == 0 || got[0] != "goals.step.set: goals,todos" {
		t.Errorf("published %q", got)
	}
}

func TestEntriesOnAGoalThatTakesNone(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	closed := goals.AHabit(t, w.db, goals.ForEach(w.finn), goals.ClosedOn(march10, "missed"))
	finn := func() *apitest.Client { return w.env.AsPerson(t, w.finn.ID) }

	// Logging is refused on a closed goal, for a parent too.
	for _, tc := range []struct {
		name string
		path string
		body wire.GoalEntryLog
	}{
		{"a closed goal", fmt.Sprintf("/api/v1/goals/%d/entries", closed.Goal.ID), logBody(closed.Tracks[0].ID)},
	} {
		t.Run("log on "+tc.name, func(t *testing.T) {
			resp := send(t, w.parent(t), http.MethodPost, tc.path, tc.body)
			if detail := apitest.WantProblem(t, resp, http.StatusConflict); detail != "This goal takes no entries by hand now." {
				t.Errorf("refused with %q", detail)
			}
		})
	}

	// Voiding on a closed goal: the kid whose entry it is is refused, a parent may.
	t.Run("a kid voids on a closed goal", func(t *testing.T) {
		e := goals.Logged(t, w.db, closed.Tracks[0], march10, *goals.Whole(1))
		apitest.WantStatus(t, send(t, finn(), http.MethodDelete, fmt.Sprintf("/api/v1/goal-entries/%d", e.ID), nil), http.StatusConflict)
	})
	t.Run("a parent voids on a closed goal", func(t *testing.T) {
		e := goals.Logged(t, w.db, closed.Tracks[0], march10, *goals.Whole(1))
		apitest.WantStatus(t, send(t, w.parent(t), http.MethodDelete, fmt.Sprintf("/api/v1/goal-entries/%d", e.ID), nil), http.StatusOK)
	})
}

// TestAClosedGoalShowsItsOwnTarget closes a weekly goal part way through the
// week: it keeps the target it asked for, what was really done, and says so.
func TestAClosedGoalShowsItsOwnTarget(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, rhythm, outcome string
		standing, chip        string
		fraction              float64
	}{
		{"a weekly count paced by the week, reached", "week", "reached", "5 of 10 miles", "Reached", 0.5},
		{"a weekly count paced by the day, reached", "day", "reached", "5 of 10 miles", "Reached", 0.5},
		{"a weekly count, dropped", "week", "dropped", "5 of 10 miles", "", 0.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			box := goals.AContainer(t, w.db)
			ten := int64(10000)
			made := apitest.Decode[wire.GoalDetail](t, send(t, w.parent(t), http.MethodPost, "/api/v1/goals", wire.GoalNew{
				ContainerID: box.ID, Title: "Run 10 miles a week", TypeKey: "count", Frame: "repeating", Period: "week",
				Rhythm: tc.rhythm, TargetMilli: &ten, UnitLabel: "miles", StartOn: "2027-03-08", Audience: "household",
				Tracking: "shared", OwnerIDs: []int64{},
			}))
			for _, on := range []string{"2027-03-08", "2027-03-09"} {
				apitest.WantStatus(t, send(t, w.parent(t), http.MethodPost, fmt.Sprintf("/api/v1/goals/%d/entries", made.ID),
					wire.GoalEntryLog{TrackID: made.Tracks[0].TrackID, ValueMilli: 2500, On: on}), http.StatusOK)
			}
			state, outcome := "closed", tc.outcome
			apitest.WantStatus(t, send(t, w.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", made.ID),
				wire.GoalChange{State: &state, Outcome: &outcome}), http.StatusOK)
			got := read[wire.GoalDetail](t, w.parent(t), fmt.Sprintf("/api/v1/goals/%d", made.ID)).Tracks[0]
			if got.Standing != tc.standing || (tc.chip != "" && got.HealthLabel != tc.chip) || got.Fraction == nil || *got.Fraction != tc.fraction {
				t.Errorf("standing %q chip %q fraction %v", got.Standing, got.HealthLabel, got.Fraction)
			}
			if a := got.Amounts; a == nil || a.CurrentMilli != 5000 || a.TargetMilli == nil || *a.TargetMilli != ten {
				t.Errorf("amounts %+v", a)
			}
			if r := got.Running; r != nil && (r.OfMilli == nil || *r.OfMilli != ten) {
				t.Errorf("running %+v", r)
			}
			if got.Pace != nil {
				t.Errorf("a closed goal keeps no pace: %+v", got.Pace)

// TestSmallestValidBodyPerKind posts the least a body may say for each goal
// type the server ships, and the one omission each type's refusal guards. The
// comment on issue 251 is this table.
func TestSmallestValidBodyPerKind(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	box := goals.AContainer(t, w.db)
	ten := int64(10000)
	base := func(typeKey, frame string) wire.GoalNew {
		return wire.GoalNew{
			ContainerID: box.ID, Title: "Smallest", TypeKey: typeKey, Frame: frame, StartOn: "2027-03-10",
			Audience: "household", Tracking: "shared", OwnerIDs: []int64{},
		}
	}
	count := base("count", "open")
	count.Rhythm, count.TargetMilli = "whole", &ten
	habit := base("habit", "repeating")
	habit.Period, habit.Rhythm, habit.TargetMilli = "week", "week", &ten
	measure := base("measure", "open")
	measure.Rhythm, measure.TargetMilli = "whole", &ten
	list := base("checklist", "open")
	list.Steps = []wire.GoalStepNew{{Title: "One"}}
	countdown := base("countdown", "by_date")
	countdown.DueOn = "2027-07-12"
	for _, tc := range []struct {
		name string
		body wire.GoalNew
	}{
		{"count", count}, {"habit", habit}, {"measure", measure}, {"checklist", list}, {"countdown", countdown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := send(t, w.parent(t), http.MethodPost, "/api/v1/goals", tc.body)
			apitest.WantStatus(t, resp, http.StatusOK)
		})
	}
	for _, tc := range []struct {
		name     string
		body     wire.GoalNew
		change   func(*wire.GoalNew)
		sentence string
	}{
		{"a count with no pace", count, func(b *wire.GoalNew) { b.Rhythm = "" }, "Choose how often it counts."},
		{"a measure with no pace", measure, func(b *wire.GoalNew) { b.Rhythm = "" }, "Choose how often it counts."},
		{"a habit with no period", habit, func(b *wire.GoalNew) { b.Period = "" }, "A repeating goal needs a period."},
		{"a count that is not repeating, with a period", count, func(b *wire.GoalNew) { b.Period = "week" }, "Only a repeating goal has a period."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := tc.body
			tc.change(&body)
			resp := send(t, w.parent(t), http.MethodPost, "/api/v1/goals", body)
			if got := apitest.WantProblem(t, resp, http.StatusUnprocessableEntity); got != tc.sentence {
				t.Errorf("the refusal says %q, want %q", got, tc.sentence)
			}
		})
	}
}
