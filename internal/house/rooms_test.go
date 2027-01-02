package house_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/house"
	"github.com/coltoneshaw/homedashboard/internal/mock/homeassistant"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A parent chooses among every area of the house, and the vacuum then offers
// only those, by name.
func TestAParentChoosesTheRoomsAVacuumCleans(t *testing.T) {
	t.Parallel()
	env, _ := syncedWorld(t, homeassistant.WithSpareVacuum())
	got := chooseRooms(t, env, "kitchen", "hall", "living_room")
	if !got.CanCleanRooms || len(got.Rooms) != len(house.SampleRooms()) {
		t.Fatalf("the choice: %+v", got)
	}
	var chosen []string
	for _, r := range got.Rooms {
		if r.Name == "" {
			t.Errorf("a room with no name: %+v", r)
		}
		if r.IsCleaned {
			chosen = append(chosen, r.ID)
		}
	}
	if !slices.Equal(chosen, []string{"hall", "kitchen", "living_room"}) {
		t.Errorf("chosen %v", chosen)
	}
	// An area with no lights is an area too.
	if !slices.ContainsFunc(got.Rooms, func(r wire.HouseVacuumRoomChoice) bool { return r.ID == "laundry_room" }) {
		t.Errorf("the laundry room is not offered: %+v", got.Rooms)
	}
	h := readHouse(t, env.AsDevice(t))
	want := []wire.HouseVacuumRoom{{ID: "hall", Name: "Hall"}, {ID: "kitchen", Name: "Kitchen"}, {ID: "living_room", Name: "Living room"}}
	if v := vacuum(t, h, robot); !slices.Equal(v.Rooms, want) {
		t.Errorf("the vacuum's rooms: %+v", v.Rooms)
	}
	if v := vacuum(t, h, "vacuum.spare_vacuum"); v.Rooms != nil || v.BatteryPercent == nil || *v.BatteryPercent != 40 {
		t.Errorf("a vacuum that cannot clean rooms: %+v", v)
	}
	spare := send(t, env.AsParent(t), http.MethodGet, "/vacuums/vacuum.spare_vacuum/rooms", nil)
	apitest.WantStatus(t, spare, http.StatusOK)
	if got := apitest.Decode[wire.HouseVacuumRooms](t, spare); got.CanCleanRooms || len(got.Rooms) != len(house.SampleRooms()) {
		t.Errorf("the spare vacuum's choice: %+v", got)
	}
	// None chosen: the vacuum offers no rooms at all.
	chooseRooms(t, env)
	if v := vacuum(t, readHouse(t, env.AsDevice(t)), robot); v.Rooms != nil {
		t.Errorf("no rooms chosen, and the vacuum offers %+v", v.Rooms)
	}
}

// Only a parent reads or chooses a vacuum's rooms, only for a vacuum, and
// only among the house's areas.
func TestWhoMayChooseAVacuumsRooms(t *testing.T) {
	t.Parallel()
	parent := func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }
	for _, tc := range []struct {
		name   string
		as     func(*apitest.Env) *apitest.Client
		method string
		id     string
		body   any
		status int
		said   string
	}{
		{"a parent reads", parent, http.MethodGet, robot, nil, http.StatusOK, ""},
		{"a kid reads", func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.MethodGet, robot, nil, http.StatusForbidden, ""},
		{"a bare wall reads", func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.MethodGet, robot, nil, http.StatusForbidden, ""},
		{"a kid chooses", func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.MethodPut, robot, wire.HouseVacuumRoomsInput{RoomIDs: []string{"kitchen"}}, http.StatusForbidden, ""},
		{"a bare wall chooses", func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.MethodPut, robot, wire.HouseVacuumRoomsInput{RoomIDs: []string{"kitchen"}}, http.StatusForbidden, ""},
		{"a light's rooms", parent, http.MethodGet, "light.kitchen_counter", nil, http.StatusNotFound, ""},
		{"a vacuum that is not there", parent, http.MethodPut, "vacuum.nowhere", wire.HouseVacuumRoomsInput{RoomIDs: []string{}}, http.StatusNotFound, ""},
		{"an area that is not there", parent, http.MethodPut, robot, wire.HouseVacuumRoomsInput{RoomIDs: []string{"attic"}}, http.StatusConflict, "Choose from the house's areas."},
		{"rooms for a vacuum that cannot clean them", parent, http.MethodPut, "vacuum.spare_vacuum", wire.HouseVacuumRoomsInput{RoomIDs: []string{"kitchen"}}, http.StatusConflict, "This vacuum cannot clean rooms."},
		{"none for a vacuum that cannot clean them", parent, http.MethodPut, "vacuum.spare_vacuum", wire.HouseVacuumRoomsInput{RoomIDs: []string{}}, http.StatusOK, ""},
		{"the same room twice", parent, http.MethodPut, robot, wire.HouseVacuumRoomsInput{RoomIDs: []string{"kitchen", "kitchen"}}, http.StatusUnprocessableEntity, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, _ := syncedWorld(t, homeassistant.WithSpareVacuum())
			resp := send(t, tc.as(env), tc.method, "/vacuums/"+tc.id+"/rooms", tc.body)
			if tc.said != "" {
				if got := apitest.WantProblem(t, resp, tc.status); got != tc.said {
					t.Errorf("said %q", got)
				}
				return
			}
			apitest.WantStatus(t, resp, tc.status)
		})
	}
}

// A clean goes to Home Assistant as one call with the rooms asked, and
// anything but the vacuum's own rooms is refused before it is sent.
func TestAVacuumCleansOnlyItsOwnRooms(t *testing.T) {
	t.Parallel()
	t.Run("the rooms asked", func(t *testing.T) {
		t.Parallel()
		env, ha := syncedWorld(t)
		chooseRooms(t, env, "kitchen", "hall", "living_room")
		resp := send(t, env.AsDevice(t), http.MethodPost, "/vacuums/"+robot+"/clean", wire.HouseVacuumClean{RoomIDs: []string{"kitchen", "hall"}})
		apitest.WantStatus(t, resp, http.StatusOK)
		if v := vacuum(t, apitest.Decode[wire.House](t, resp), robot); v.State != "cleaning" || !slices.Equal(v.CleaningRooms, []string{"Kitchen", "Hall"}) {
			t.Errorf("the answer's vacuum: %+v", v)
		}
		if got := ha.sent(); !slices.Equal(got, []string{"vacuum/clean_area"}) {
			t.Errorf("Home Assistant was sent %v", got)
		}
		if got := ha.cleaned(); len(got) != 1 || !slices.Equal(got[0], []string{"kitchen", "hall"}) {
			t.Errorf("the areas asked: %v", got)
		}
	})
	for _, tc := range []struct {
		name   string
		id     string
		rooms  []string
		status int
		said   string
	}{
		{"no room", robot, []string{}, http.StatusUnprocessableEntity, ""},
		{"a room twice", robot, []string{"kitchen", "kitchen"}, http.StatusUnprocessableEntity, ""},
		{"a room not chosen", robot, []string{"kitchen", "dining_room"}, http.StatusConflict, "Choose from the vacuum's rooms."},
		{"an area that is not there", robot, []string{"attic"}, http.StatusConflict, "Choose from the vacuum's rooms."},
		{"a vacuum that cannot clean rooms", "vacuum.spare_vacuum", []string{"kitchen"}, http.StatusConflict, "This vacuum cannot clean rooms."},
		{"a vacuum that is not there", "vacuum.nowhere", []string{"kitchen"}, http.StatusNotFound, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, ha := syncedWorld(t, homeassistant.WithSpareVacuum())
			chooseRooms(t, env, "kitchen", "hall")
			resp := send(t, env.AsDevice(t), http.MethodPost, "/vacuums/"+tc.id+"/clean", wire.HouseVacuumClean{RoomIDs: tc.rooms})
			if tc.said != "" {
				if got := apitest.WantProblem(t, resp, tc.status); got != tc.said {
					t.Errorf("said %q", got)
				}
			} else {
				apitest.WantStatus(t, resp, tc.status)
			}
			if len(ha.sent()) != 0 {
				t.Errorf("a refused clean reached Home Assistant: %v", ha.sent())
			}
		})
	}
	t.Run("a room Home Assistant cannot match", func(t *testing.T) {
		t.Parallel()
		env, ha := syncedWorld(t)
		// The stand-in's vacuum has no room on its map for this area.
		chooseRooms(t, env, "kitchen", "main_bedroom")
		resp := send(t, env.AsDevice(t), http.MethodPost, "/vacuums/"+robot+"/clean", wire.HouseVacuumClean{RoomIDs: []string{"main_bedroom"}})
		if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Match the vacuum's rooms to areas in Home Assistant first." {
			t.Errorf("said %q", got)
		}
		if got := ha.sent(); !slices.Equal(got, []string{"vacuum/clean_area"}) {
			t.Errorf("Home Assistant was sent %v", got)
		}
		if v := vacuum(t, readHouse(t, env.AsDevice(t)), robot); v.State != "docked" || v.CleaningRooms != nil {
			t.Errorf("a refused clean changed the vacuum: %+v", v)
		}
		refused := slices.ContainsFunc(houseLog(t, env), func(e wire.LogEntry) bool {
			return e.Message == "Sent Robot vacuum to clean Main bedroom" && e.Level == "warn" && e.Detail == "Match the vacuum's rooms to areas in Home Assistant first."
		})
		if !refused {
			t.Error("the refused clean is not in the log")
		}
	})
	t.Run("a vacuum that asks for the PIN asks a kid", func(t *testing.T) {
		t.Parallel()
		env, ha := syncedWorld(t)
		chooseRooms(t, env, "kitchen")
		apitest.WantStatus(t, send(t, env.AsParent(t), http.MethodPut, "/things/"+robot, wire.HouseThingInput{NeedsPin: true}), http.StatusOK)
		wantParentNeeded(t, send(t, kid(t, env), http.MethodPost, "/vacuums/"+robot+"/clean", wire.HouseVacuumClean{RoomIDs: []string{"kitchen"}}))
		if len(ha.sent()) != 0 {
			t.Errorf("sent %v", ha.sent())
		}
	})
}

// cleaningRooms is what was asked, kept while the vacuum cleans or is paused
// and forgotten once it does anything else.
func TestTheRoomsAskedLastOnlyWhileCleaning(t *testing.T) {
	t.Parallel()
	env, _ := syncedWorld(t)
	chooseRooms(t, env, "kitchen", "hall", "living_room")
	wall := env.AsDevice(t)
	asked := []string{"Living room", "Kitchen"}
	for _, step := range []struct {
		name   string
		path   string
		body   any
		state  string
		asking []string
	}{
		{"a clean", "/clean", wire.HouseVacuumClean{RoomIDs: []string{"living_room", "kitchen"}}, "cleaning", asked},
		{"a sync while it cleans", "", nil, "cleaning", asked},
		{"a pause", "/run", wire.HouseVacuumRun{Action: "pause"}, "paused", asked},
		{"a sync while paused", "", nil, "paused", asked},
		{"a whole clean", "/run", wire.HouseVacuumRun{Action: "start"}, "cleaning", nil},
		{"the rooms again", "/clean", wire.HouseVacuumClean{RoomIDs: []string{"hall"}}, "cleaning", []string{"Hall"}},
		{"sent home", "/run", wire.HouseVacuumRun{Action: "home"}, "returning", nil},
	} {
		if step.path == "" {
			syncHouse(t, env)
		} else {
			apitest.WantStatus(t, send(t, wall, http.MethodPost, "/vacuums/"+robot+step.path, step.body), http.StatusOK)
		}
		if v := vacuum(t, readHouse(t, wall), robot); v.State != step.state || !slices.Equal(v.CleaningRooms, step.asking) {
			t.Errorf("after %s: %+v", step.name, v)
		}
	}
}

// What Home Assistant says at one moment never changes a parent's choice: an
// area it leaves out drops from the offer and comes back chosen.
func TestAnAreaHomeAssistantDropsComesBackChosen(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	chooseRooms(t, env, "kitchen", "hall")
	ha.hiddenRoom.Store("hall")
	syncHouse(t, env)
	wall := env.AsDevice(t)
	if v := vacuum(t, readHouse(t, wall), robot); !slices.Equal(v.Rooms, []wire.HouseVacuumRoom{{ID: "kitchen", Name: "Kitchen"}}) {
		t.Errorf("with the hall gone: %+v", v.Rooms)
	}
	apitest.WantStatus(t, send(t, wall, http.MethodPost, "/vacuums/"+robot+"/clean", wire.HouseVacuumClean{RoomIDs: []string{"hall"}}), http.StatusConflict)
	resp := send(t, env.AsParent(t), http.MethodGet, "/vacuums/"+robot+"/rooms", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.HouseVacuumRooms](t, resp); slices.ContainsFunc(got.Rooms, func(r wire.HouseVacuumRoomChoice) bool { return r.ID == "hall" }) {
		t.Errorf("a gone area is offered: %+v", got.Rooms)
	}
	// A choice made while it is gone leaves it chosen.
	chooseRooms(t, env, "kitchen", "living_room")
	ha.hiddenRoom.Store("")
	syncHouse(t, env)
	want := []wire.HouseVacuumRoom{{ID: "hall", Name: "Hall"}, {ID: "kitchen", Name: "Kitchen"}, {ID: "living_room", Name: "Living room"}}
	if v := vacuum(t, readHouse(t, wall), robot); !slices.Equal(v.Rooms, want) {
		t.Errorf("with the hall back: %+v", v.Rooms)
	}
}

// The seeded vacuum cleans three rooms, and the seeded house offers them.
func TestTheSeededVacuumHasItsRooms(t *testing.T) {
	t.Parallel()
	env := houseEnv(t, "")
	env.Seeded(t)
	want := []wire.HouseVacuumRoom{{ID: "hall", Name: "Hall"}, {ID: "kitchen", Name: "Kitchen"}, {ID: "living_room", Name: "Living room"}}
	if v := vacuum(t, readHouse(t, env.AsDevice(t)), robot); !slices.Equal(v.Rooms, want) {
		t.Errorf("the seeded vacuum's rooms: %+v", v.Rooms)
	}
}
