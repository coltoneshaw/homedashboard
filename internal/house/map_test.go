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

// mapCamera is the stand-in's camera that shows the vacuum's map.
const mapCamera = house.SampleMapCamera

// pickMap is a parent picking the robot vacuum's map.
func pickMap(t *testing.T, env *apitest.Env, camera string) wire.HouseVacuumRooms {
	t.Helper()
	resp := send(t, env.AsParent(t), http.MethodPut, "/vacuums/"+robot+"/map", wire.HouseVacuumMapInput{CameraID: camera})
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.HouseVacuumRooms](t, resp)
}

// mapWorld is a synced house whose parents may also come by the household
// sign-in.
func mapWorld(t *testing.T, opts ...homeassistant.Option) (*apitest.Env, *stand) {
	t.Helper()
	ha := newStand(t, opts...)
	env := houseEnv(t, ha.URL, withHouseholdSignIn())
	syncHouse(t, env)
	return env, ha
}

func vacuumMap(t *testing.T, c *apitest.Client, id string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodGet, housePath+"/vacuums/"+id+"/map", nil)
}

func hasCamera(h wire.House, id string) bool {
	return slices.ContainsFunc(h.Cameras, func(c wire.HouseCamera) bool { return c.ID == id })
}

// A parent picks the map from the house's cameras by name; the camera then
// leaves the cameras for everyone and the vacuum has a map.
func TestAParentPicksAVacuumsMap(t *testing.T) {
	t.Parallel()
	env, _ := mapWorld(t)
	before := readHouse(t, env.AsDevice(t))
	if !hasCamera(before, mapCamera) || vacuum(t, before, robot).HasMap {
		t.Fatalf("a sync picked a map: %+v", vacuum(t, before, robot))
	}
	got := pickMap(t, env, mapCamera)
	if len(got.Cameras) != len(before.Cameras) {
		t.Errorf("offered %d cameras, the house has %d", len(got.Cameras), len(before.Cameras))
	}
	for _, c := range got.Cameras {
		if c.Name == "" || c.IsMap != (c.ID == mapCamera) {
			t.Errorf("a camera offered as %+v", c)
		}
	}
	for _, c := range []*apitest.Client{env.AsParent(t), householdParent(env), kid(t, env), env.AsDevice(t), keptLocked(t, env), env.AsService(t, "read")} {
		h := readHouse(t, c)
		if hasCamera(h, mapCamera) || len(h.Cameras) != len(before.Cameras)-1 {
			t.Errorf("the map is still a camera: %+v", h.Cameras)
		}
		if !vacuum(t, h, robot).HasMap {
			t.Error("the vacuum has no map")
		}
	}
	// A sync leaves the pick alone.
	syncHouse(t, env)
	if h := readHouse(t, env.AsDevice(t)); hasCamera(h, mapCamera) || !vacuum(t, h, robot).HasMap {
		t.Error("a sync changed the pick")
	}
	// Cleared, it is a camera again.
	resp := send(t, env.AsParent(t), http.MethodDelete, "/vacuums/"+robot+"/map", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.HouseVacuumRooms](t, resp); slices.ContainsFunc(got.Cameras, func(c wire.HouseVacuumMapChoice) bool { return c.IsMap }) {
		t.Errorf("a cleared map is still picked: %+v", got.Cameras)
	}
	if h := readHouse(t, env.AsDevice(t)); !hasCamera(h, mapCamera) || vacuum(t, h, robot).HasMap {
		t.Error("a cleared map is not a camera again")
	}
	apitest.WantStatus(t, vacuumMap(t, env.AsParent(t), robot), http.StatusNotFound)
}

// A camera Home Assistant drops leaves the vacuum with no map, and the pick
// is kept for when it comes back.
func TestAMapCameraThatIsGoneKeepsThePick(t *testing.T) {
	t.Parallel()
	env, ha := mapWorld(t)
	pickMap(t, env, mapCamera)
	ha.hidden.Store(mapCamera)
	syncHouse(t, env)
	h := readHouse(t, env.AsDevice(t))
	if vacuum(t, h, robot).HasMap || hasCamera(h, mapCamera) {
		t.Errorf("a map that is gone: %+v", vacuum(t, h, robot))
	}
	apitest.WantStatus(t, vacuumMap(t, env.AsParent(t), robot), http.StatusNotFound)
	ha.hidden.Store("")
	syncHouse(t, env)
	h = readHouse(t, env.AsDevice(t))
	if !vacuum(t, h, robot).HasMap || hasCamera(h, mapCamera) {
		t.Error("the pick was lost while the camera was gone")
	}
	apitest.WantStatus(t, vacuumMap(t, env.AsParent(t), robot), http.StatusOK)
}

// Only a parent picks or clears a map, only for a vacuum, and only from the
// house's cameras; one camera is one vacuum's map.
func TestWhoMayPickAVacuumsMap(t *testing.T) {
	t.Parallel()
	parent := func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }
	pick := wire.HouseVacuumMapInput{CameraID: mapCamera}
	for _, tc := range []struct {
		name   string
		as     func(*apitest.Env) *apitest.Client
		method string
		id     string
		body   any
		status int
		said   string
	}{
		{"a parent picks", parent, http.MethodPut, robot, pick, http.StatusOK, ""},
		{"a parent by the household sign-in", householdParent, http.MethodPut, robot, pick, http.StatusOK, ""},
		{"a parent clears", parent, http.MethodDelete, robot, nil, http.StatusOK, ""},
		{"a kid picks", func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.MethodPut, robot, pick, http.StatusForbidden, ""},
		{"a bare wall picks", func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.MethodPut, robot, pick, http.StatusForbidden, ""},
		{"a kid locked wall picks", func(e *apitest.Env) *apitest.Client { return keptLocked(t, e) }, http.MethodPut, robot, pick, http.StatusForbidden, ""},
		{"a kid clears", func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.MethodDelete, robot, nil, http.StatusForbidden, ""},
		{"a write token picks", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, http.MethodPut, robot, pick, http.StatusForbidden, ""},
		{"a read token clears", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, http.MethodDelete, robot, nil, http.StatusForbidden, ""},
		// An admin token is a parent's, as everywhere else.
		{"an admin token clears", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, http.MethodDelete, robot, nil, http.StatusOK, ""},
		{"a light's map", parent, http.MethodPut, "light.kitchen_counter", pick, http.StatusNotFound, ""},
		{"a vacuum that is not there", parent, http.MethodDelete, "vacuum.nowhere", nil, http.StatusNotFound, ""},
		{"a light as the map", parent, http.MethodPut, robot, wire.HouseVacuumMapInput{CameraID: "light.kitchen_counter"}, http.StatusConflict, "Choose from the house's cameras."},
		{"a camera that is not there", parent, http.MethodPut, robot, wire.HouseVacuumMapInput{CameraID: "camera.nowhere"}, http.StatusConflict, "Choose from the house's cameras."},
		{"another vacuum's map", parent, http.MethodPut, "vacuum.spare_vacuum", pick, http.StatusConflict, "That camera is another vacuum's map."},
		{"no camera", parent, http.MethodPut, robot, wire.HouseVacuumMapInput{}, http.StatusUnprocessableEntity, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, _ := mapWorld(t, homeassistant.WithSpareVacuum())
			if tc.said == "That camera is another vacuum's map." {
				pickMap(t, env, mapCamera)
			}
			resp := send(t, tc.as(env), tc.method, "/vacuums/"+tc.id+"/map", tc.body)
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

// Another vacuum's map is not offered to a vacuum, and the map a vacuum
// picked is offered to it as picked.
func TestAnotherVacuumsMapIsNotOffered(t *testing.T) {
	t.Parallel()
	env, _ := mapWorld(t, homeassistant.WithSpareVacuum())
	pickMap(t, env, mapCamera)
	resp := send(t, env.AsParent(t), http.MethodGet, "/vacuums/vacuum.spare_vacuum/rooms", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.HouseVacuumRooms](t, resp)
	if slices.ContainsFunc(got.Cameras, func(c wire.HouseVacuumMapChoice) bool { return c.ID == mapCamera || c.IsMap }) || len(got.Cameras) == 0 {
		t.Errorf("the spare vacuum is offered %+v", got.Cameras)
	}
}

// The map has one door, decided by house.vacuum; the camera's own door is
// shut for everyone. Every reader, with each part hidden or open, on both
// routes.
func TestAMapIsServedOnlyByItsVacuum(t *testing.T) {
	t.Parallel()
	type reader struct {
		name     string
		isParent bool
		as       func(*apitest.Env) *apitest.Client
	}
	readers := []reader{
		{"a parent", true, func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }},
		{"a parent by the household sign-in", true, householdParent},
		{"a kid", false, func(e *apitest.Env) *apitest.Client { return kid(t, e) }},
		{"a bare wall", false, func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }},
		{"a kid locked wall", false, func(e *apitest.Env) *apitest.Client { return keptLocked(t, e) }},
		{"a read token", false, func(e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }},
		{"a write token", false, func(e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }},
		{"an admin token", false, func(e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }},
	}
	isToken := func(name string) bool {
		return slices.Contains([]string{"a read token", "a write token", "an admin token"}, name)
	}
	for _, tc := range []struct {
		name         string
		hidden       []string
		vacuumHidden bool
	}{
		{"nothing hidden", nil, false},
		{"the vacuum hidden", []string{"house.vacuum"}, true},
		{"the cameras hidden", []string{"house.cameras"}, false},
		{"the vacuum and the cameras hidden", []string{"house.vacuum", "house.cameras"}, true},
		{"the whole house hidden", []string{"house.all"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, ha := mapWorld(t)
			parent := env.AsParent(t)
			pickMap(t, env, mapCamera)
			// Kept for a parent first: nobody else is served from it
			// without the check.
			apitest.WantStatus(t, vacuumMap(t, parent, robot), http.StatusOK)
			for _, thing := range tc.hidden {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+thing,
					wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
			}
			for _, r := range readers {
				c := r.as(env)
				mapWant, snapWant := http.StatusOK, http.StatusNotFound
				switch {
				case isToken(r.name):
					mapWant, snapWant = http.StatusForbidden, http.StatusForbidden
				case tc.vacuumHidden && !r.isParent:
					mapWant = http.StatusNotFound
				}
				resp := vacuumMap(t, c, robot)
				if resp.StatusCode != mapWant {
					t.Errorf("%s: the map answered %d, want %d", r.name, resp.StatusCode, mapWant)
				} else if mapWant == http.StatusOK && (resp.Header.Get("Content-Type") != "image/png" || resp.Header.Get("Cache-Control") != "no-store") {
					t.Errorf("%s: the map answered %q, %q", r.name, resp.Header.Get("Content-Type"), resp.Header.Get("Cache-Control"))
				}
				_ = resp.Body.Close()
				resp = snapshot(t, c, mapCamera)
				if resp.StatusCode != snapWant {
					t.Errorf("%s: the map camera's snapshot answered %d, want %d", r.name, resp.StatusCode, snapWant)
				}
				_ = resp.Body.Close()
			}
			if got := ha.pictures.Load(); got != 1 {
				t.Errorf("%d pictures fetched; the one kept served whoever was let in", got)
			}
		})
	}
}

// A camera's picture kept before it was picked is not served by its old door
// after, and the map door is only a vacuum's.
func TestAPickedCameraIsNotServedFromWhatWasKept(t *testing.T) {
	t.Parallel()
	env, ha := mapWorld(t)
	parent := env.AsParent(t)
	apitest.WantStatus(t, snapshot(t, parent, mapCamera), http.StatusOK)
	pickMap(t, env, mapCamera)
	apitest.WantStatus(t, snapshot(t, parent, mapCamera), http.StatusNotFound)
	apitest.WantStatus(t, vacuumMap(t, parent, robot), http.StatusOK)
	if got := ha.pictures.Load(); got != 1 {
		t.Errorf("%d pictures fetched", got)
	}
	for _, id := range []string{mapCamera, "light.kitchen_counter", "vacuum.nowhere"} {
		apitest.WantStatus(t, vacuumMap(t, parent, id), http.StatusNotFound)
	}
	apitest.WantStatus(t, vacuumMap(t, env.Anonymous(), robot), http.StatusUnauthorized)
	// Other cameras keep their own door.
	apitest.WantStatus(t, snapshot(t, kid(t, env), "camera.front_door"), http.StatusOK)
}

// Picking and clearing a map are in Admin's Logs by name.
func TestAMapPickIsInTheLog(t *testing.T) {
	t.Parallel()
	env, _ := mapWorld(t)
	pickMap(t, env, mapCamera)
	apitest.WantStatus(t, send(t, env.AsParent(t), http.MethodDelete, "/vacuums/"+robot+"/map", nil), http.StatusOK)
	entries := houseLog(t, env)
	for _, want := range []string{"Picked Vacuum map as the map of Robot vacuum", "Took away the map of Robot vacuum"} {
		if !slices.ContainsFunc(entries, func(e wire.LogEntry) bool { return e.Message == want }) {
			t.Errorf("no %q in the log", want)
		}
	}
}

// The seed gives the robot vacuum its map.
func TestTheSeededVacuumHasItsMap(t *testing.T) {
	t.Parallel()
	env := houseEnv(t, "")
	env.Seeded(t)
	h := readHouse(t, env.AsDevice(t))
	if !vacuum(t, h, robot).HasMap || hasCamera(h, mapCamera) {
		t.Errorf("the seeded vacuum: %+v", vacuum(t, h, robot))
	}
}
