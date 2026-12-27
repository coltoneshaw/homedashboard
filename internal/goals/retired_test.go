package goals_test

import (
	"cmp"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// retiredWords is what a parent reads of a goal whose number is gone.
const retiredWords = "The number this goal followed is no longer offered, so nothing is read. Log by hand, or end it."

func TestAGoalWhoseOfferIsGoneFromTheCodeIsRetired(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		module   string // "" leaves the module and its offer as they are
		offerKey string
		isOff    bool // the plants module is switched off
		state    string
		detail   string
	}{
		{name: "its offer is gone", module: plantsID, offerKey: "plants.pruned", state: "retired", detail: retiredWords},
		{name: "its module is gone from the list", module: "orchard", offerKey: "orchard.apples", state: "retired", detail: retiredWords},
		{
			name: "its module is switched off", isOff: true, state: "paused",
			detail: "Its module is switched off. Nothing is read until it is on.",
		},
		{name: "its module is on and offers it", state: "ok"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			made := g.makeFed(t, aFedGoal(box.ID, liters))
			if tc.module != "" {
				goals.Retire(t, g.db, made.ID, tc.module, tc.offerKey)
			}
			if tc.isOff {
				if err := g.db.ModuleSwitch(t.Context(), plantsID, false); err != nil {
					t.Fatal(err)
				}
			}
			got := read[wire.GoalDetail](t, g.parent(t), fmt.Sprintf("/api/v1/goals/%d", made.ID))
			if got.Source == nil || got.Source.State != tc.state || got.Source.Detail != tc.detail {
				t.Fatalf("source = %+v, want %s, %q", got.Source, tc.state, tc.detail)
			}
			isRetired := tc.state == "retired"
			if got.Can.CanSwitchToHand != isRetired {
				t.Errorf("canSwitchToHand = %v, want %v", got.Can.CanSwitchToHand, isRetired)
			}
			if paused := got.Tracks[0].HealthLabel == "Paused"; paused != (tc.state != "ok") {
				t.Errorf("track reads %q", got.Tracks[0].HealthLabel)
			}
		})
	}
}

func TestARetiredGoalIsLoggedByHandFromNowOn(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	g.plants.set(liters, reading("a", march1, 2), reading("b", march2, 3))
	made := g.makeFed(t, aFedGoal(box.ID, liters))
	before := len(goals.AllEntries(t, g.db, made.ID))
	goals.Retire(t, g.db, made.ID, plantsID, "plants.pruned")
	path := fmt.Sprintf("/api/v1/goals/%d", made.ID)

	resp := send(t, g.parent(t), http.MethodPatch, path, wire.GoalChange{ToHand: true})
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.GoalDetail](t, resp)
	if got.Source != nil || got.TypeKey != "count" || !got.Can.CanLogByHand || got.Can.CanSwitchToHand {
		t.Fatalf("after = source %+v, type %q, can %+v; want no source, count, log by hand", got.Source, got.TypeKey, got.Can)
	}
	if after := len(goals.AllEntries(t, g.db, made.ID)); after != before || before == 0 {
		t.Errorf("entries = %d, want the %d read before", after, before)
	}
	logged := send(t, g.parent(t), http.MethodPost, path+"/entries", logBody(got.Tracks[0].TrackID))
	apitest.WantStatus(t, logged, http.StatusOK)

	lines, err := g.db.LogEntries(t.Context(), store.LogFilter{Module: "goals", Kind: "hand", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || !strings.Contains(lines[0].Title, "plants.pruned") || lines[0].ActorPersonID == nil ||
		*lines[0].ActorPersonID != g.alex.ID {
		t.Errorf("log = %+v, want one line by Alex naming plants.pruned", lines)
	}
}

func TestLoggingByHandRefusals(t *testing.T) {
	t.Parallel()
	title := "Water more"
	cases := []struct {
		name    string
		key     string // the offer; "" is liters
		retire  bool
		body    wire.GoalChange
		asWall  bool
		status  int
		message string
	}{
		{
			name: "with another field", retire: true, body: wire.GoalChange{ToHand: true, Title: &title},
			status: http.StatusUnprocessableEntity, message: "Log by hand is a change of its own. Send nothing else with it.",
		},
		{
			name: "its offer is still there", body: wire.GoalChange{ToHand: true},
			status: http.StatusConflict, message: "Only a goal whose number is no longer offered is logged by hand this way.",
		},
		{name: "not a parent", retire: true, asWall: true, body: wire.GoalChange{ToHand: true}, status: http.StatusForbidden},
		{
			name: "its plain type is logged another way", key: waterings, retire: true, body: wire.GoalChange{ToHand: true},
			status: http.StatusConflict, message: "That kind of goal is logged a different way.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(liters, reading("a", march1, 2))
			key := cmp.Or(tc.key, liters)
			made := g.makeFed(t, aFedGoal(box.ID, key))
			if tc.retire {
				goals.Retire(t, g.db, made.ID, plantsID, "plants.pruned")
			}
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
			if before := read[wire.GoalDetail](t, g.parent(t), path); before.Can.CanSwitchToHand != (tc.retire && tc.key == "") {
				t.Errorf("canSwitchToHand = %v before", before.Can.CanSwitchToHand)
			}
			c := g.parent(t)
			if tc.asWall {
				c = g.wall(t)
			}
			got := apitest.WantProblemOf(t, send(t, c, http.MethodPatch, path, tc.body), tc.status)
			if tc.message != "" && got.Detail != tc.message {
				t.Errorf("detail = %q, want %q", got.Detail, tc.message)
			}
			after := read[wire.GoalDetail](t, g.parent(t), path)
			if after.Source == nil || after.TypeKey != key || after.Title == title {
				t.Errorf("goal changed: source %+v, type %q, title %q", after.Source, after.TypeKey, after.Title)
			}
		})
	}
}
