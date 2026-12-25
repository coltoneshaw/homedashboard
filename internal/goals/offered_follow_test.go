package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestAParentPicksAgain(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	made := g.makeFed(t, aFedGoal(box.ID, waterings))
	g.plants.set(waterings, reading("cactus:9", march2, 2))
	published := g.env.Published(t)

	pick := wire.GoalPicked{"plant": {"cactus"}}
	resp := send(t, g.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", made.ID), wire.GoalChange{Picked: pick})
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.GoalDetail](t, resp)
	if got.Source == nil || !slices.Equal(got.Source.Picked["plant"], []string{"cactus"}) || got.Source.State != "ok" || got.Source.LastReadAt == nil {
		t.Errorf("source after picking again = %+v", got.Source)
	}
	if got := published(); !slices.Equal(got, []string{"goals.goal.changed: goals,todos,people"}) {
		t.Errorf("events = %v", got)
	}
}

func TestPickingAgainRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		client   func(g *garden) *apitest.Client
		pick     wire.GoalPicked
		off      bool
		status   int
		sentence string
	}{
		{"its module is off", (*garden).asParent, wire.GoalPicked{"plant": {"cactus"}}, true, http.StatusConflict, "Switch that module on to change this goal."},
		{"a field it does not have", (*garden).asParent, wire.GoalPicked{"pot": {"big"}}, false, http.StatusUnprocessableEntity, "That goal type has no such field."},
		{"a value that is not a choice", (*garden).asParent, wire.GoalPicked{"plant": {"rose"}}, false, http.StatusUnprocessableEntity, "That is not one of the choices for Plant."},
		{"a pick the module cannot read", (*garden).asParent, wire.GoalPicked{"plant": {"gone"}}, false, http.StatusUnprocessableEntity, "That plant is no longer here."},
		{"a kid", func(g *garden) *apitest.Client { return g.env.AsPerson(g.t, g.fi.ID) }, wire.GoalPicked{"plant": {"cactus"}}, false, http.StatusForbidden, ""},
		{"a write token", func(g *garden) *apitest.Client { return g.env.AsService(g.t, "write") }, wire.GoalPicked{"plant": {"cactus"}}, false, http.StatusForbidden, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			made := g.makeFed(t, aFedGoal(box.ID, waterings))
			if tc.off {
				if err := g.db.ModuleSwitch(t.Context(), plantsID, false); err != nil {
					t.Fatal(err)
				}
			}
			got := apitest.WantProblem(t, send(t, tc.client(g), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", made.ID), wire.GoalChange{Picked: tc.pick}), tc.status)
			if tc.sentence != "" && got != tc.sentence {
				t.Errorf("refused with %q, want %q", got, tc.sentence)
			}
			again := read[wire.GoalDetail](t, g.parent(t), fmt.Sprintf("/api/v1/goals/%d", made.ID))
			if !slices.Equal(again.Source.Picked["plant"], []string{"fern"}) {
				t.Errorf("the pick is now %v, want the fern kept", again.Source.Picked["plant"])
			}
		})
	}
}

func TestAGoalWithNoSourceTakesNeitherWrite(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db)
	for _, tc := range []struct {
		name     string
		body     wire.GoalChange
		sentence string
	}{
		{"a pick", wire.GoalChange{Picked: wire.GoalPicked{"plant": {"fern"}}}, "Only a goal that follows another screen can change its pick."},
		{"hand", wire.GoalChange{Hand: new("beside")}, "Only a goal that follows another screen can take entries by hand."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := apitest.WantProblem(t, send(t, w.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID), tc.body), http.StatusUnprocessableEntity)
			if got != tc.sentence {
				t.Errorf("refused with %q, want %q", got, tc.sentence)
			}
		})
	}
}

func TestAParentKeepsLoggingByHand(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	body := aFedGoal(box.ID, rain)
	body.Picked = nil
	made := g.makeFed(t, body)
	path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
	entry := wire.GoalEntryLog{TrackID: made.Tracks[0].TrackID, ValueMilli: 1000}

	apitest.WantProblem(t, send(t, g.env.AsPerson(t, g.fi.ID), http.MethodPatch, path, wire.GoalChange{Hand: new("beside")}), http.StatusForbidden)
	apitest.WantStatus(t, send(t, g.parent(t), http.MethodPost, path+"/entries", entry), http.StatusConflict)

	resp := send(t, g.parent(t), http.MethodPatch, path, wire.GoalChange{Hand: new("beside")})
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.GoalDetail](t, resp)
	if got.Source.Hand != "beside" || !got.Can.CanLogByHand {
		t.Fatalf("after beside: hand %q, canLogByHand %v", got.Source.Hand, got.Can.CanLogByHand)
	}
	apitest.WantStatus(t, send(t, g.parent(t), http.MethodPost, path+"/entries", entry), http.StatusOK)
	// Said twice, it stays.
	apitest.WantStatus(t, send(t, g.parent(t), http.MethodPatch, path, wire.GoalChange{Hand: new("beside")}), http.StatusOK)
}

func TestAParentPicksAgainOnAGoalOnlyParentsSee(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	made := g.makeFed(t, spendBody(box.ID))
	path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
	change := wire.GoalChange{Picked: wire.GoalPicked{"plant": {"fern"}}}

	apitest.WantProblem(t, send(t, g.env.AsPerson(t, g.fi.ID), http.MethodPatch, path, change), http.StatusNotFound)
	resp := send(t, g.parent(t), http.MethodPatch, path, change)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.GoalDetail](t, resp)
	if got.Source == nil || !slices.Equal(got.Source.Picked["plant"], []string{"fern"}) {
		t.Errorf("source after picking again = %+v", got.Source)
	}
	for _, c := range []*apitest.Client{g.env.AsPerson(t, g.fi.ID), g.env.AsPerson(t, g.wren.ID)} {
		if slices.ContainsFunc(read[wire.GoalList](t, c, "/api/v1/goals").Goals, func(x wire.Goal) bool { return x.ID == made.ID }) {
			t.Error("a kid sees the goal only parents may see, after it was picked again")
		}
	}
}

func TestAClosedGoalTakesNeitherWrite(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		body wire.GoalChange
	}{
		{"a pick", wire.GoalChange{Picked: wire.GoalPicked{"plant": {"cactus"}}}},
		{"hand", wire.GoalChange{Hand: new("beside")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			made := g.makeFed(t, aFedGoal(box.ID, waterings))
			path := fmt.Sprintf("/api/v1/goals/%d", made.ID)
			closed := wire.GoalChange{State: new("closed"), Outcome: new("dropped")}
			apitest.WantStatus(t, send(t, g.parent(t), http.MethodPatch, path, closed), http.StatusOK)
			got := apitest.WantProblem(t, send(t, g.parent(t), http.MethodPatch, path, tc.body), http.StatusConflict)
			if got != "This goal is closed." {
				t.Errorf("refused with %q", got)
			}
		})
	}
}

func TestAnAgainPickCountsFromTheDayItIsMade(t *testing.T) {
	t.Parallel()
	g := newGarden(t, march10)
	box := goals.AContainer(t, g.db)
	g.plants.set(waterings, reading("fern:1", march1, 1), reading("fern:2", march2, 3), reading("fern:3", march10, 2))
	made := g.makeFed(t, aFedGoal(box.ID, waterings))
	before := entriesOf(t, g.parent(t), made.ID)
	if len(before) != 3 {
		t.Fatalf("entries before = %d, want the three of the fern", len(before))
	}

	// The cactus has a reading for the day of the switch, and the module
	// would also answer for the fern's earlier days: neither may touch them.
	g.plants.set(waterings, reading("cactus:9", march10, 5))
	resp := send(t, g.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", made.ID), wire.GoalChange{Picked: wire.GoalPicked{"plant": {"cactus"}}})
	apitest.WantStatus(t, resp, http.StatusOK)

	live := map[string]int64{}
	for _, e := range entriesOf(t, g.parent(t), made.ID) {
		if !e.IsVoided && !e.IsSuperseded {
			live[e.On] += e.ValueMilli
		}
	}
	voided := 0
	for _, e := range entriesOf(t, g.parent(t), made.ID) {
		if e.IsVoided {
			voided++
		}
	}
	if voided != 1 {
		t.Errorf("%d entries voided, want only the old pick's entry of the switch day", voided)
	}
	if refs := liveRefsOn(t, g.db, made.ID, march10); !slices.Equal(refs, []string{"cactus:9"}) {
		t.Errorf("live refs on the switch day = %v, want the new pick's own", refs)
	}
	want := map[string]int64{march1.String(): 1000, march2.String(): 1000, march10.String(): 1000}
	for day, v := range want {
		if live[day] != v {
			t.Errorf("live on %s = %d, want %d: %v", day, live[day], v, live)
		}
	}
	if len(live) != len(want) {
		t.Errorf("live days = %v, want %v", live, want)
	}
}

// liveRefsOn is the module's names for the live fed entries of a goal on a day.
func liveRefsOn(t *testing.T, db *store.DB, goalID int64, day dates.Date) []string {
	t.Helper()
	refs, err := store.QueryAll(t.Context(), db, "live fed refs on a day", func(r store.Row) (string, error) {
		var ref string
		err := r.Scan(&ref)
		return ref, err
	}, `SELECT source_ref FROM goal_entries
		WHERE goal_id = $1 AND on_date = $2 AND origin = 'source' AND voided_at IS NULL ORDER BY source_ref`, goalID, day)
	if err != nil {
		t.Fatal(err)
	}
	return refs
}

// The day a re-pick counts from is the household's day, so a re-pick a minute
// before its midnight is the old day's and a minute after it is the next.
func TestAnAgainPickAtMidnightCountsFromTheHouseholdsDay(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		hour, mins  int
		dayAfter    int // days after march10
		wantMarch10 []string
	}{
		{"a minute before midnight", 23, 59, 0, []string{"cactus:9"}},
		{"a minute after midnight", 0, 1, 1, []string{"fern:3"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			g := newGarden(t, march10)
			box := goals.AContainer(t, g.db)
			g.plants.set(waterings, reading("fern:3", march10, 2))
			made := g.makeFed(t, aFedGoal(box.ID, waterings))

			settings, err := g.db.SettingsGet(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			day := march10.AddDays(tc.dayAfter)
			g.env.Clock.Set(time.Date(day.Year, day.Month, day.Day, tc.hour, tc.mins, 0, 0, settings.Location()))
			g.plants.set(waterings, reading("cactus:9", march10, 5), reading("cactus:10", march10.AddDays(1), 5))
			resp := send(t, g.parent(t), http.MethodPatch, fmt.Sprintf("/api/v1/goals/%d", made.ID), wire.GoalChange{Picked: wire.GoalPicked{"plant": {"cactus"}}})
			apitest.WantStatus(t, resp, http.StatusOK)

			if got := liveRefsOn(t, g.db, made.ID, march10); !slices.Equal(got, tc.wantMarch10) {
				t.Errorf("live refs on the 10th = %v, want %v", got, tc.wantMarch10)
			}
		})
	}
}
