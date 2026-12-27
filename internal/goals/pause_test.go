package goals_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestAParentPausesAGoalAndItsDaysAreAGapWhenItEnds(t *testing.T) {
	t.Parallel()
	paused, active, closed, dropped := "paused", "active", "closed", "dropped"
	cases := []struct {
		name string
		end  wire.GoalChange // what ends the pause, three days on
	}{
		{name: "resumed", end: wire.GoalChange{State: &active}},
		{name: "closed", end: wire.GoalChange{State: &closed, Outcome: &dropped}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
			before := len(goals.AllEntries(t, g.db, made.ID))

			resp := send(t, g.parent(t), http.MethodPatch, path, wire.GoalChange{State: &paused})
			apitest.WantStatus(t, resp, http.StatusOK)
			got := apitest.Decode[wire.GoalDetail](t, resp)
			if got.PausedOn == nil || *got.PausedOn != "2027-03-10" || got.PausedByID == nil || *got.PausedByID != g.alex.ID {
				t.Fatalf("paused = on %v by %v, want 2027-03-10 by Alex", got.PausedOn, got.PausedByID)
			}
			if got.Source == nil || got.Source.State != "ok" {
				t.Errorf("source = %+v, want ok: a parent's pause is not the module's", got.Source)
			}
			if tr := got.Tracks[0]; tr.HealthLabel != "Paused since Mar 10" || tr.Health != "none" || tr.Tone != "quiet" || got.Can.CanLogByHand {
				t.Errorf("track reads %q, can log %v; want Paused since Mar 10, none, quiet and no logging", got.Tracks[0].HealthLabel, got.Can.CanLogByHand)
			}
			again := apitest.WantProblemOf(t, send(t, g.parent(t), http.MethodPatch, path, wire.GoalChange{State: &paused}), http.StatusConflict)
			if again.Detail != "This goal is paused already." {
				t.Errorf("pause again = %q", again.Detail)
			}

			// Nothing is read while paused, even a new number.
			g.plants.set(liters, reading("a", march1, 2), reading("b", march10, 5))
			g.env.Clock.Set(g.env.Clock.Now().Add(72 * time.Hour)) // 13 March, past a full pass
			g.run(t)
			if n := len(goals.AllEntries(t, g.db, made.ID)); n != before {
				t.Errorf("entries while paused = %d, want %d", n, before)
			}

			resp = send(t, g.parent(t), http.MethodPatch, path, tc.end)
			apitest.WantStatus(t, resp, http.StatusOK)
			back := apitest.Decode[wire.GoalDetail](t, resp)
			if back.PausedOn != nil || back.PausedByID != nil {
				t.Errorf("after = paused on %v by %v, want neither", back.PausedOn, back.PausedByID)
			}
			var gaps []wire.GoalSkip
			for _, s := range back.Skips {
				if s.Kind == "paused" && s.FromOn == "2027-03-10" {
					gaps = append(gaps, s)
				}
			}
			if len(gaps) != 1 || gaps[0].ToOn != "2027-03-12" {
				t.Errorf("paused gaps = %+v, want one from 2027-03-10 to 2027-03-12", back.Skips)
			}
		})
	}
}

func TestPausingRefusals(t *testing.T) {
	t.Parallel()
	paused, active, closed, dropped, title := "paused", "active", "closed", "dropped", "Water more"
	cases := []struct {
		name    string
		closeIt bool // the goal is closed first
		archive bool // the goal is archived first
		body    wire.GoalChange
		who     string // "" a parent, or wall, kid
		status  int
		message string
	}{
		{
			name: "a closed goal", closeIt: true, body: wire.GoalChange{State: &paused},
			status: http.StatusConflict, message: "This goal is closed.",
		},
		{
			name: "an archived goal", archive: true, body: wire.GoalChange{State: &paused},
			status: http.StatusConflict, message: "This goal is archived.",
		},
		{
			name: "with an outcome", body: wire.GoalChange{State: &paused, Outcome: &dropped},
			status: http.StatusUnprocessableEntity, message: "An open goal has no outcome.",
		},
		{
			name: "resume a goal not paused", body: wire.GoalChange{State: &active},
			status: http.StatusConflict, message: "This goal is neither paused nor closed.",
		},
		{name: "the wall", who: "wall", body: wire.GoalChange{State: &paused, Title: &title}, status: http.StatusForbidden},
		{name: "a kid", who: "kid", body: wire.GoalChange{State: &paused, Title: &title}, status: http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
			if tc.closeIt {
				apitest.WantStatus(t, send(t, g.parent(t), http.MethodPatch, path,
					wire.GoalChange{State: &closed, Outcome: &dropped}), http.StatusOK)
			}
			if tc.archive {
				goals.Archive(t, g.db, made.ID)
			}
			c := g.parent(t)
			switch tc.who {
			case "wall":
				c = g.wall(t)
			case "kid":
				c = g.env.AsPerson(t, g.fi.ID)
			}
			got := apitest.WantProblemOf(t, send(t, c, http.MethodPatch, path, tc.body), tc.status)
			if tc.message != "" && got.Detail != tc.message {
				t.Errorf("detail = %q, want %q", got.Detail, tc.message)
			}
			after := read[wire.GoalDetail](t, g.parent(t), path)
			if after.PausedOn != nil || after.Title == title {
				t.Errorf("goal changed: paused on %v, title %q", after.PausedOn, after.Title)
			}
		})
	}
}
