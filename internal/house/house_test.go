package house_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/house"
	"github.com/coltoneshaw/homedashboard/internal/mock/homeassistant"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	housePath = "/api/v1/house"
	fiName    = "Fi"
)

// stand is the stand-in Home Assistant behind a test server, with the calls
// it was sent and ways to make it fail or hold an answer back.
type stand struct {
	*httptest.Server
	mu       sync.Mutex
	services []string
	down     atomic.Bool
	// hold, when set, is closed by the test to let a states answer go; the
	// answer is made before it waits, so it says what the house was then.
	hold    chan struct{}
	reading chan struct{}
	once    sync.Once
	// hidden is an entity the stand-in no longer says.
	hidden atomic.Value
	// empty makes the states answer a house with nothing in it; reads counts
	// the states answers made.
	empty atomic.Bool
	// heatRange, when set, is the min_temp and max_temp the heating says.
	heatRange atomic.Pointer[[2]float64]
	reads     atomic.Int32
	// pictures counts the camera pictures asked for; picture, when set,
	// replaces what the stand-in sends; gate, when set, holds each one.
	pictures atomic.Int32
	picture  atomic.Pointer[pictureAnswer]
	gate     atomic.Pointer[chan struct{}]
	// hiddenRoom is an area the names template no longer says; asked is
	// the areas of each vacuum.clean_area call.
	hiddenRoom atomic.Value
	asked      [][]string
	// states, when set, is the whole states answer, sent as it is.
	states atomic.Pointer[[]byte]
}

type pictureAnswer struct {
	kind string
	body []byte
}

func newStand(t *testing.T, opts ...homeassistant.Option) *stand {
	t.Helper()
	inner := homeassistant.NewWith(func() time.Time { return apitest.Now }, opts...)
	s := &stand{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.down.Load() {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		if b := s.states.Load(); b != nil && r.URL.Path == "/api/states" && r.Header.Get("Authorization") == "Bearer "+homeassistant.Token {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(*b)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/services/") {
			s.mu.Lock()
			s.services = append(s.services, strings.TrimPrefix(r.URL.Path, "/api/services/"))
			s.mu.Unlock()
		}
		if r.URL.Path == "/api/services/vacuum/clean_area" {
			body, _ := io.ReadAll(r.Body)
			var data struct {
				Areas []string `json:"cleaning_area_id"`
			}
			if err := json.Unmarshal(body, &data); err != nil {
				t.Errorf("a clean_area body: %v", err)
			}
			s.mu.Lock()
			s.asked = append(s.asked, data.Areas)
			s.mu.Unlock()
			r.Body = io.NopCloser(bytes.NewReader(body))
		}
		if gone, _ := s.hiddenRoom.Load().(string); gone != "" && r.URL.Path == "/api/template" {
			rec := httptest.NewRecorder()
			inner.ServeHTTP(rec, r)
			var names map[string]map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &names); err != nil {
				t.Errorf("the stand-in's names: %v", err)
			}
			delete(names["rooms"], gone)
			w.Header().Set("Content-Type", "text/plain")
			_ = json.NewEncoder(w).Encode(names)
			return
		}
		if r.URL.Path == "/api/states" && s.hold != nil {
			rec := httptest.NewRecorder()
			inner.ServeHTTP(rec, r)
			s.once.Do(func() { close(s.reading) })
			<-s.hold
			for k, v := range rec.Header() {
				w.Header()[k] = v
			}
			w.WriteHeader(rec.Code)
			_, _ = w.Write(rec.Body.Bytes())
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/camera_proxy/") {
			s.pictures.Add(1)
			if g := s.gate.Load(); g != nil {
				<-*g
			}
			if a := s.picture.Load(); a != nil {
				w.Header().Set("Content-Type", a.kind)
				_, _ = w.Write(a.body)
				return
			}
		}
		if r.URL.Path == "/api/states" && s.heatRange.Load() != nil {
			rec := httptest.NewRecorder()
			inner.ServeHTTP(rec, r)
			var states []map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &states); err != nil {
				t.Errorf("the stand-in's states: %v", err)
			}
			for _, e := range states {
				if e["entity_id"] == "climate.house" {
					attrs, _ := e["attributes"].(map[string]any)
					attrs["min_temp"], attrs["max_temp"] = s.heatRange.Load()[0], s.heatRange.Load()[1]
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(states)
			return
		}
		if r.URL.Path == "/api/states" {
			s.reads.Add(1)
			if s.empty.Load() {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte("[]"))
				return
			}
		}
		if gone, _ := s.hidden.Load().(string); gone != "" && r.URL.Path == "/api/states" {
			rec := httptest.NewRecorder()
			inner.ServeHTTP(rec, r)
			var all []map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &all); err != nil {
				t.Error(err)
			}
			all = slices.DeleteFunc(all, func(e map[string]any) bool { return e["entity_id"] == gone })
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(all)
			return
		}
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

// sent is the services called so far, such as "lock/unlock".
func (s *stand) sent() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.services...)
}

// cleaned is the areas of each vacuum.clean_area call so far.
func (s *stand) cleaned() [][]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.asked)
}

// houseEnv is a server set up for Home Assistant at the stand-in.
func houseEnv(t *testing.T, address string, opts ...apitest.Option) *apitest.Env {
	t.Helper()
	opts = append(opts, apitest.WithSecrets(map[string]map[string]string{house.Key: {"TOKEN": homeassistant.Token}}))
	env := moduletest.New(t, opts...)
	if address != "" {
		setAddress(t, env, address)
	}
	return env
}

// setAddress is a parent typing Home Assistant's address in Admin.
func setAddress(t *testing.T, env *apitest.Env, address string) {
	t.Helper()
	resp := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+house.Key,
		wire.IntegrationInput{Settings: map[string]string{"address": address}})
	apitest.WantStatus(t, resp, http.StatusOK)
}

// syncedWorld is a server whose house has been read once from the stand-in.
func syncedWorld(t *testing.T, opts ...homeassistant.Option) (*apitest.Env, *stand) {
	t.Helper()
	ha := newStand(t, opts...)
	env := houseEnv(t, ha.URL)
	syncHouse(t, env)
	return env, ha
}

func syncHouse(t *testing.T, env *apitest.Env) {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+house.Key+"/sync", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
}

func readHouse(t *testing.T, c *apitest.Client) wire.House {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, housePath, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.House](t, resp)
}

func light(t *testing.T, h wire.House, id string) wire.HouseLight {
	t.Helper()
	for _, l := range h.Lights {
		if l.ID == id {
			return l
		}
	}
	t.Fatalf("no light %s", id)
	return wire.HouseLight{}
}

func speaker(t *testing.T, h wire.House, id string) wire.HouseSpeaker {
	t.Helper()
	for _, s := range h.Speakers {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("no speaker %s", id)
	return wire.HouseSpeaker{}
}

func houseSwitch(t *testing.T, h wire.House, id string) wire.HouseSwitch {
	t.Helper()
	for _, sw := range h.Switches {
		if sw.ID == id {
			return sw
		}
	}
	t.Fatalf("no switch %s", id)
	return wire.HouseSwitch{}
}

func sensor(t *testing.T, h wire.House, id string) wire.HouseSensor {
	t.Helper()
	for _, se := range h.Sensors {
		if se.ID == id {
			return se
		}
	}
	t.Fatalf("no sensor %s", id)
	return wire.HouseSensor{}
}

func door(t *testing.T, h wire.House, id string) wire.HouseDoor {
	t.Helper()
	for _, d := range h.Signals.Doors {
		if d.ID == id {
			return d
		}
	}
	t.Fatalf("no door %s", id)
	return wire.HouseDoor{}
}

func vacuum(t *testing.T, h wire.House, id string) wire.HouseVacuum {
	t.Helper()
	for _, v := range h.Vacuums {
		if v.ID == id {
			return v
		}
	}
	t.Fatalf("no vacuum %s", id)
	return wire.HouseVacuum{}
}

// robot is the sample vacuum that cleans rooms.
const robot = "vacuum.robot_vacuum"

// chooseRooms is a parent choosing the rooms the robot vacuum cleans.
func chooseRooms(t *testing.T, env *apitest.Env, ids ...string) wire.HouseVacuumRooms {
	t.Helper()
	resp := send(t, env.AsParent(t), http.MethodPut, "/vacuums/"+robot+"/rooms", wire.HouseVacuumRoomsInput{RoomIDs: append([]string{}, ids...)})
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.HouseVacuumRooms](t, resp)
}

func send(t *testing.T, c *apitest.Client, method, path string, body any) *http.Response {
	t.Helper()
	return apitest.Do(t, c, method, housePath+path, body)
}

func kid(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, fiName).ID) }

func wantParentNeeded(t *testing.T, resp *http.Response) {
	t.Helper()
	apitest.WantStatus(t, resp, http.StatusForbidden)
	if p := apitest.Decode[map[string]any](t, resp); p["type"] != "parent_needed" {
		t.Errorf("a refusal that is not parent_needed: %v", p)
	}
}

func TestTheSyncFillsTheHouse(t *testing.T) {
	t.Parallel()
	ha := newStand(t)
	env := houseEnv(t, ha.URL)
	wall := env.AsDevice(t)

	before := readHouse(t, wall)
	if !before.IsConnected || len(before.Lights)+len(before.Scenes)+len(before.Speakers)+len(before.Cameras)+len(before.Signals.Doors) != 0 ||
		before.Signals.Garage != nil || before.Signals.Thermostat != nil {
		t.Fatalf("before the first sync: %+v", before)
	}
	syncHouse(t, env)
	got := readHouse(t, wall)

	if !got.IsConnected || len(got.Lights) != 16 || len(got.Scenes) != 4 || len(got.Speakers) != 3 || len(got.Cameras) != 5 || len(got.Signals.Doors) != 2 {
		t.Fatalf("counts: connected %v, %d lights, %d scenes, %d speakers, %d cameras, %d doors", got.IsConnected,
			len(got.Lights), len(got.Scenes), len(got.Speakers), len(got.Cameras), len(got.Signals.Doors))
	}
	if l := light(t, got, "light.kitchen_island"); l.Room != "Kitchen" || l.RoomID != "kitchen" || !l.IsOn || l.NeedsPin {
		t.Errorf("a kitchen light: %+v", l)
	}
	if l := light(t, got, "light.boys_night"); l.Room != "Boys' room" || l.RoomID != "boys-room" || l.IsOn {
		t.Errorf("the boys' room: %+v", l)
	}
	if l := light(t, got, "light.porch"); l.Room != "Other" || l.RoomID != "other" {
		t.Errorf("a light in no area: %+v", l)
	}
	if got.Signals.LightsLeftOn != 7 {
		t.Errorf("%d lights left on, want 7", got.Signals.LightsLeftOn)
	}
	for _, sc := range got.Scenes {
		if !sc.NeedsPin {
			t.Errorf("scene %s does not ask for the PIN: Home Assistant's scenes start asking", sc.ID)
		}
	}
	if sp := speaker(t, got, "media_player.kitchen"); sp.Room != "Kitchen" || !sp.IsPlaying || sp.Volume != 40 || sp.Track != "Jingle Bell Rock" || sp.NeedsPin {
		t.Errorf("a speaker: %+v", sp)
	}
	if d := door(t, got, "lock.front_door"); !d.IsLocked || !d.NeedsPin {
		t.Errorf("the front door: %+v", d)
	}
	if d := door(t, got, "lock.back_door"); d.IsLocked {
		t.Errorf("the back door: %+v", d)
	}
	if g := got.Signals.Garage; g == nil || !g.IsOpen || !g.NeedsPin {
		t.Errorf("the garage: %+v", g)
	}
	if th := got.Signals.Thermostat; th == nil || th.Current != 68 || th.Target != 70 || !th.NeedsPin {
		t.Errorf("the thermostat: %+v", th)
	}
	if len(got.Vacuums) != 1 {
		t.Fatalf("vacuums %+v", got.Vacuums)
	}
	if v := vacuum(t, got, robot); v.Name != "Robot vacuum" || v.State != "docked" ||
		v.BatteryPercent == nil || *v.BatteryPercent != 87 || v.NeedsPin || v.Rooms != nil || v.CleaningRooms != nil {
		t.Errorf("the vacuum: %+v", v)
	}
	if got.Laundry == nil || !got.Laundry.IsWasherWaiting || got.Laundry.IsDryerRunning || got.Laundry.MinutesLeft != nil || got.Bins == nil || got.Bins.AreOut {
		t.Errorf("laundry and bins: %+v %+v", got.Laundry, got.Bins)
	}
	// The washer, the dryer and the bins are not sensors as well.
	if len(got.Switches) != 2 || len(got.Sensors) != 5 {
		t.Fatalf("%d switches, %d sensors: %+v %+v", len(got.Switches), len(got.Sensors), got.Switches, got.Sensors)
	}
	if sw := houseSwitch(t, got, "switch.kitchen_coffee"); sw.Name != "Coffee maker" || sw.Room != "Kitchen" || sw.RoomID != "kitchen" || sw.IsOn || !sw.NeedsPin {
		t.Errorf("a switch: %+v", sw)
	}
	if sw := houseSwitch(t, got, "input_boolean.living_heater"); sw.Room != "Living room" || !sw.NeedsPin {
		t.Errorf("a helper switch: %+v", sw)
	}
	if se := sensor(t, got, "sensor.kitchen_temperature"); se.What != "temperature" || se.Value != "68.4" || se.Unit != "°F" || se.IsOn != nil || se.Room != "Kitchen" {
		t.Errorf("a temperature: %+v", se)
	}
	if se := sensor(t, got, "sensor.living_humidity"); se.What != "humidity" || se.Value != "41" || se.Unit != "%" {
		t.Errorf("a humidity: %+v", se)
	}
	for _, tc := range []struct {
		id, what string
		on       bool
	}{
		{"binary_sensor.hall_front_door", "door", false},
		{"binary_sensor.hall_motion", "motion", true},
		{"binary_sensor.kitchen_leak", "leak", false},
	} {
		if se := sensor(t, got, tc.id); se.What != tc.what || se.IsOn == nil || *se.IsOn != tc.on || se.Value != "" || se.Unit != "" {
			t.Errorf("%s: %+v", tc.id, se)
		}
	}

	// Nothing about where Home Assistant or a camera is leaves the server.
	resp := apitest.Do(t, wall, http.MethodGet, housePath, nil)
	var raw strings.Builder
	if _, err := fmt.Fprint(&raw, apitest.Decode[map[string]any](t, resp)); err != nil {
		t.Fatal(err)
	}
	for _, leak := range []string{ha.URL, "http", "stand-in", homeassistant.Token} {
		if strings.Contains(raw.String(), leak) {
			t.Errorf("the answer carries %q", leak)
		}
	}
}

func TestEveryReaderMayReadTheHouse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		as     func(*apitest.Env) *apitest.Client
		status int
	}{
		{"a parent", func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"a kid", func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.StatusOK},
		{"a bare wall", func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusOK},
		{"a read token", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, http.StatusOK},
		{"a write token", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, http.StatusOK},
		{"nobody enrolled", func(e *apitest.Env) *apitest.Client { return e.Anonymous() }, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, _ := syncedWorld(t)
			resp := apitest.Do(t, tc.as(env), http.MethodGet, housePath, nil)
			apitest.WantStatus(t, resp, tc.status)
			if tc.status == http.StatusOK && len(apitest.Decode[wire.House](t, resp).Lights) != 16 {
				t.Error("the house is not all there")
			}
		})
	}
}

// What a writer may change: a thing with no PIN asked is open to a wall,
// a kid, a parent and a token that writes; one that asks takes only a parent
// signed in by PIN or with the PIN on the write.
func TestWhoMayChangeWhat(t *testing.T) {
	t.Parallel()
	type writer struct {
		name string
		as   func(*apitest.Env) *apitest.Client
	}
	writers := []writer{
		{"a parent with the PIN", func(e *apitest.Env) *apitest.Client { return e.AsParentWithPIN(t) }},
		{"a parent signed in", func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }},
		{"a kid", func(e *apitest.Env) *apitest.Client { return kid(t, e) }},
		{"a bare wall", func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }},
		{"a write token", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }},
		{"an admin token", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }},
		{"a read token", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }},
		{"nobody enrolled", func(e *apitest.Env) *apitest.Client { return e.Anonymous() }},
	}
	// outcome is what a writer gets for a thing that does not ask for the PIN
	// (open) and one that does (asked).
	type outcome struct{ open, asked int }
	want := map[string]outcome{
		"a parent with the PIN": {http.StatusOK, http.StatusOK},
		"a parent signed in":    {http.StatusOK, http.StatusOK},
		"a kid":                 {http.StatusOK, http.StatusForbidden},
		"a bare wall":           {http.StatusOK, http.StatusForbidden},
		"a write token":         {http.StatusOK, http.StatusForbidden},
		"an admin token":        {http.StatusOK, http.StatusForbidden},
		"a read token":          {http.StatusForbidden, http.StatusForbidden},
		"nobody enrolled":       {http.StatusUnauthorized, http.StatusUnauthorized},
	}
	for _, w := range writers {
		for _, thing := range []struct {
			name, method, path string
			body               any
			asked              bool
		}{
			{"a light", http.MethodPut, "/lights/light.kitchen_counter", wire.HouseOnOff{IsOn: true}, false},
			{"a room of lights", http.MethodPut, "/rooms/kitchen/lights", wire.HouseOnOff{IsOn: true}, false},
			{"a speaker", http.MethodPut, "/speakers/media_player.kitchen", wire.HouseSpeakerInput{Volume: new(55)}, false},
			{"a door", http.MethodPut, "/doors/lock.back_door", wire.HouseLockInput{IsLocked: true}, true},
			{"the garage", http.MethodPut, "/garage", wire.HouseGarageInput{IsOpen: false}, true},
			{"the thermostat", http.MethodPut, "/thermostat", wire.HouseThermostatInput{Target: 66}, true},
			{"a scene", http.MethodPost, "/scenes/scene.movie_night/run", nil, true},
			{"a vacuum", http.MethodPost, "/vacuums/vacuum.robot_vacuum/run", wire.HouseVacuumRun{Action: "start"}, false},
			{"a switch", http.MethodPut, "/switches/input_boolean.living_heater", wire.HouseOnOff{IsOn: true}, true},
			{"a vacuum's rooms", http.MethodPost, "/vacuums/vacuum.robot_vacuum/clean", wire.HouseVacuumClean{RoomIDs: []string{"kitchen"}}, false},
		} {
			t.Run(w.name+" changes "+thing.name, func(t *testing.T) {
				t.Parallel()
				env, ha := syncedWorld(t)
				chooseRooms(t, env, "kitchen")
				resp := send(t, w.as(env), thing.method, thing.path, thing.body)
				status := want[w.name].open
				if thing.asked {
					status = want[w.name].asked
				}
				apitest.WantStatus(t, resp, status)
				calls := len(ha.sent())
				switch {
				case status == http.StatusOK && calls == 0:
					t.Error("no call reached Home Assistant")
				case status != http.StatusOK && calls != 0:
					t.Errorf("a refused change reached Home Assistant: %v", ha.sent())
				}
				if thing.asked && status == http.StatusForbidden && w.name != "a read token" {
					again := send(t, w.as(env), thing.method, thing.path, thing.body)
					if strings.HasSuffix(w.name, "token") {
						// A token never stands in for a PIN: the plain refusal.
						if got := apitest.WantProblem(t, again, http.StatusForbidden); got != "This needs a parent." {
							t.Errorf("a token was told %q", got)
						}
					} else {
						wantParentNeeded(t, again)
					}
				}
			})
		}
	}
	t.Run("a kid-locked wall changes nothing", func(t *testing.T) {
		t.Parallel()
		env, ha := syncedWorld(t)
		wall := env.AsDevice(t)
		parent := env.Person(t, "Alex")
		token, _, err := env.Auth.OpenPinSession(t.Context(), wall.DeviceID, parent.ID)
		if err != nil {
			t.Fatal(err)
		}
		by := wall.With("X-Signed-In", "yes")
		by.SetCookie(auth.PinCookieName, token)
		apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
		apitest.WantStatus(t, send(t, wall, http.MethodPut, "/lights/light.kitchen_counter", wire.HouseOnOff{IsOn: true}), http.StatusLocked)
		if len(ha.sent()) != 0 {
			t.Errorf("a locked wall reached Home Assistant: %v", ha.sent())
		}
	})
}

func TestAChangeGoesToHomeAssistantFirst(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		stop   func(*apitest.Env, *stand)
		status int
		said   string
	}{
		{"it took", func(*apitest.Env, *stand) {}, http.StatusOK, ""},
		{"it is down", func(_ *apitest.Env, ha *stand) { ha.down.Store(true) }, http.StatusConflict, "Home Assistant did not answer."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, ha := syncedWorld(t)
			tc.stop(env, ha)
			parent := env.AsParent(t)
			resp := send(t, parent, http.MethodPut, "/doors/lock.back_door", wire.HouseLockInput{IsLocked: true})
			apitest.WantStatus(t, resp, tc.status)
			locked := door(t, readHouse(t, parent), "lock.back_door").IsLocked
			if tc.status == http.StatusOK {
				if !locked || door(t, apitest.Decode[wire.House](t, resp), "lock.back_door").IsLocked != locked {
					t.Error("the door is not locked, or the answer says otherwise")
				}
				return
			}
			if got := apitest.Decode[apitest.Problem](t, resp).Detail; got != tc.said {
				t.Errorf("said %q, want %q", got, tc.said)
			}
			if locked {
				t.Error("a change Home Assistant did not take was kept")
			}
		})
	}
}

func TestAHouseHomeAssistantTurnsAwayAndOneNotSetUp(t *testing.T) {
	t.Parallel()
	t.Run("a token it does not know", func(t *testing.T) {
		t.Parallel()
		ha := newStand(t)
		env := moduletest.New(t, apitest.WithSecrets(map[string]map[string]string{house.Key: {"TOKEN": "wrong"}}))
		env.Seeded(t)
		setAddress(t, env, ha.URL)
		resp := send(t, env.AsParent(t), http.MethodPut, "/lights/light.kitchen_counter", wire.HouseOnOff{IsOn: true})
		if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Home Assistant turned the token away." {
			t.Errorf("said %q", got)
		}
	})
	t.Run("an address nobody set", func(t *testing.T) {
		t.Parallel()
		env := moduletest.New(t)
		env.Seeded(t)
		resp := send(t, env.AsParent(t), http.MethodPut, "/lights/light.kitchen_counter", wire.HouseOnOff{IsOn: true})
		if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Home Assistant is not set up yet." {
			t.Errorf("said %q", got)
		}
	})
}

func TestASyncDoesNotUndoAChangeMadeWhileItRead(t *testing.T) {
	t.Parallel()
	ha := newStand(t)
	env := houseEnv(t, ha.URL)
	syncHouse(t, env)
	parent := env.AsParent(t)

	// The next read answers with the house as it is now, and waits.
	ha.hold, ha.reading = make(chan struct{}), make(chan struct{})
	done := make(chan *http.Response)
	go func() {
		done <- apitest.Do(t, parent, http.MethodPost, "/api/v1/integrations/"+house.Key+"/sync", nil)
	}()
	<-ha.reading
	resp := send(t, parent, http.MethodPut, "/lights/light.kitchen_counter", wire.HouseOnOff{IsOn: true})
	close(ha.hold)
	apitest.WantStatus(t, resp, http.StatusOK)
	apitest.WantStatus(t, <-done, http.StatusOK)

	if !light(t, readHouse(t, parent), "light.kitchen_counter").IsOn {
		t.Error("the sync put back a change made while it read")
	}
	// The next read, which began after the change, agrees.
	syncHouse(t, env)
	if !light(t, readHouse(t, parent), "light.kitchen_counter").IsOn {
		t.Error("the light is off after a read that began after the change")
	}
}

func TestAnyNumberOfChangesAtOnceAreAllAnswered(t *testing.T) {
	t.Parallel()
	env, _ := syncedWorld(t)
	parent := env.AsParent(t)
	var wg sync.WaitGroup
	statuses := make([]int, 12)
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := apitest.Do(t, parent, http.MethodPut, housePath+"/speakers/media_player.kitchen", wire.HouseSpeakerInput{Volume: new(10 + i)})
			statuses[i] = resp.StatusCode
			_ = resp.Body.Close()
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := apitest.Do(t, parent, http.MethodPut, housePath+"/doors/lock.back_door", wire.HouseLockInput{IsLocked: i%2 == 0})
			_ = resp.Body.Close()
		}()
	}
	wg.Wait()
	for i, s := range statuses {
		if s != http.StatusOK {
			t.Errorf("change %d answered %d", i, s)
		}
	}
	if v := speaker(t, readHouse(t, parent), "media_player.kitchen").Volume; v < 10 || v > 21 {
		t.Errorf("the volume is %d", v)
	}
}

func TestChangesToLightsRoomsSpeakersAndHeat(t *testing.T) {
	t.Parallel()
	env, _ := syncedWorld(t)
	wall := env.AsDevice(t)
	parent := env.AsParent(t)

	apitest.WantStatus(t, send(t, wall, http.MethodPut, "/rooms/kitchen/lights", wire.HouseOnOff{IsOn: false}), http.StatusOK)
	for _, l := range readHouse(t, wall).Lights {
		if l.RoomID == "kitchen" && l.IsOn {
			t.Errorf("%s is on after the room went off", l.ID)
		}
	}
	if got := readHouse(t, wall).Signals.LightsLeftOn; got != 5 {
		t.Errorf("%d lights left on, want 5", got)
	}
	resp := send(t, wall, http.MethodPut, "/rooms/attic/lights", wire.HouseOnOff{IsOn: true})
	apitest.WantStatus(t, resp, http.StatusNotFound)
	resp = send(t, wall, http.MethodPut, "/lights/media_player.kitchen", wire.HouseOnOff{IsOn: true})
	apitest.WantStatus(t, resp, http.StatusNotFound)

	apitest.WantStatus(t, send(t, wall, http.MethodPut, "/speakers/media_player.living_room",
		wire.HouseSpeakerInput{IsPlaying: new(true), Volume: new(55)}), http.StatusOK)
	if sp := speaker(t, readHouse(t, wall), "media_player.living_room"); !sp.IsPlaying || sp.Volume != 55 {
		t.Errorf("a speaker after play and volume: %+v", sp)
	}
	if got := apitest.WantProblem(t, send(t, wall, http.MethodPut, "/speakers/media_player.living_room", wire.HouseSpeakerInput{}),
		http.StatusUnprocessableEntity); got != "Say what to change." {
		t.Errorf("said %q", got)
	}
	apitest.WantStatus(t, send(t, wall, http.MethodPut, "/speakers/media_player.living_room", wire.HouseSpeakerInput{Volume: new(101)}),
		http.StatusUnprocessableEntity)

	apitest.WantStatus(t, send(t, parent, http.MethodPut, "/thermostat", wire.HouseThermostatInput{Target: 66}), http.StatusOK)
	if th := readHouse(t, wall).Signals.Thermostat; th.Target != 66 || th.Min != 50 || th.Max != 90 {
		t.Errorf("the thermostat: %+v", th)
	}
	for _, target := range []int{49, 91} {
		resp := send(t, parent, http.MethodPut, "/thermostat", wire.HouseThermostatInput{Target: target})
		if got := apitest.WantProblem(t, resp, http.StatusUnprocessableEntity); got != "Choose a temperature from 50 to 90." {
			t.Errorf("said %q", got)
		}
	}
	apitest.WantStatus(t, send(t, parent, http.MethodPut, "/garage", wire.HouseGarageInput{IsOpen: false}), http.StatusOK)
	if g := readHouse(t, wall).Signals.Garage; g.IsOpen {
		t.Errorf("the garage is open")
	}
}

func TestARunSceneIsReadBackFromHomeAssistant(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	parent := env.AsParent(t)
	apitest.WantStatus(t, send(t, parent, http.MethodPost, "/scenes/scene.bedtime/run", nil), http.StatusOK)
	got := readHouse(t, parent)
	if got.Signals.LightsLeftOn != 3 || !door(t, got, "lock.back_door").IsLocked || got.Signals.Garage.IsOpen || speaker(t, got, "media_player.kitchen").IsPlaying {
		t.Errorf("after Bedtime: %d lights on, back door %+v, garage %+v, kitchen speaker %+v",
			got.Signals.LightsLeftOn, door(t, got, "lock.back_door"), got.Signals.Garage, speaker(t, got, "media_player.kitchen"))
	}
	if sent := ha.sent(); len(sent) != 1 || sent[0] != "scene/turn_on" {
		t.Errorf("sent %v", sent)
	}
	resp := send(t, parent, http.MethodPost, "/scenes/light.kitchen_counter/run", nil)
	apitest.WantStatus(t, resp, http.StatusNotFound)
}

func TestAParentChoosesWhatAsksForThePIN(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, id string
		needs    bool
		as       func(*apitest.Env) *apitest.Client
		status   int
	}{
		{"marking a light", "light.kitchen_counter", true, func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"clearing a scene", "scene.movie_night", false, func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"marking a door from a session", "lock.back_door", true, func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"clearing a door from a session", "lock.front_door", false, func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusForbidden},
		{"clearing the garage from a session", "cover.garage_door", false, func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusForbidden},
		{"clearing the heat from a session", "climate.house", false, func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusForbidden},
		{"clearing a door with the PIN", "lock.front_door", false, func(e *apitest.Env) *apitest.Client { return e.AsParentWithPIN(t) }, http.StatusOK},
		{"clearing a door with an admin token", "lock.front_door", false, func(e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, http.StatusForbidden},
		{"clearing a door as a kid", "lock.front_door", false, func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.StatusForbidden},
		{"clearing a scene as a kid", "scene.movie_night", false, func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.StatusForbidden},
		{"clearing a scene from a bare wall", "scene.movie_night", false, func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusForbidden},
		{"clearing a scene with a write token", "scene.movie_night", false, func(e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, http.StatusForbidden},
		{"marking a vacuum", "vacuum.robot_vacuum", true, func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"marking a vacuum as a kid", "vacuum.robot_vacuum", true, func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.StatusForbidden},
		{"clearing a switch from a session", "switch.kitchen_coffee", false, func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusForbidden},
		{"clearing a switch with the PIN", "switch.kitchen_coffee", false, func(e *apitest.Env) *apitest.Client { return e.AsParentWithPIN(t) }, http.StatusOK},
		{"clearing a switch as a kid", "switch.kitchen_coffee", false, func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.StatusForbidden},
		{"a reading", "sensor.kitchen_temperature", true, func(e *apitest.Env) *apitest.Client { return e.AsParentWithPIN(t) }, http.StatusNotFound},
		{"a door contact", "binary_sensor.hall_front_door", false, func(e *apitest.Env) *apitest.Client { return e.AsParentWithPIN(t) }, http.StatusNotFound},
		{"a camera", "camera.driveway", true, func(e *apitest.Env) *apitest.Client { return e.AsParentWithPIN(t) }, http.StatusNotFound},
		{"a sensor", "binary_sensor.bins_out", true, func(e *apitest.Env) *apitest.Client { return e.AsParentWithPIN(t) }, http.StatusNotFound},
		{"nothing", "light.nowhere", true, func(e *apitest.Env) *apitest.Client { return e.AsParentWithPIN(t) }, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, _ := syncedWorld(t)
			resp := send(t, tc.as(env), http.MethodPut, "/things/"+tc.id, wire.HouseThingInput{NeedsPin: tc.needs})
			apitest.WantStatus(t, resp, tc.status)
			if tc.status != http.StatusOK {
				return
			}
			if got := apitest.Decode[wire.House](t, resp); got.IsConnected == false {
				t.Error("the answer is not the house")
			}
		})
	}
	t.Run("the choice outlives a sync and decides who may run a scene", func(t *testing.T) {
		t.Parallel()
		env, _ := syncedWorld(t)
		fi := kid(t, env)
		wantParentNeeded(t, send(t, fi, http.MethodPost, "/scenes/scene.movie_night/run", nil))
		apitest.WantStatus(t, send(t, env.AsParent(t), http.MethodPut, "/things/scene.movie_night", wire.HouseThingInput{NeedsPin: false}), http.StatusOK)
		syncHouse(t, env)
		apitest.WantStatus(t, send(t, fi, http.MethodPost, "/scenes/scene.movie_night/run", nil), http.StatusOK)
		wantParentNeeded(t, send(t, fi, http.MethodPost, "/scenes/scene.bedtime/run", nil))
	})
	t.Run("a switch asks a kid for the PIN until a parent clears it", func(t *testing.T) {
		t.Parallel()
		env, ha := syncedWorld(t)
		fi := kid(t, env)
		on := wire.HouseOnOff{IsOn: true}
		wantParentNeeded(t, send(t, fi, http.MethodPut, "/switches/switch.kitchen_coffee", on))
		apitest.WantStatus(t, send(t, env.AsParentWithPIN(t), http.MethodPut, "/things/switch.kitchen_coffee", wire.HouseThingInput{NeedsPin: false}), http.StatusOK)
		resp := send(t, fi, http.MethodPut, "/switches/switch.kitchen_coffee", on)
		apitest.WantStatus(t, resp, http.StatusOK)
		if sw := houseSwitch(t, apitest.Decode[wire.House](t, resp), "switch.kitchen_coffee"); !sw.IsOn || sw.NeedsPin {
			t.Errorf("the switch: %+v", sw)
		}
		apitest.WantStatus(t, send(t, env.AsParentWithPIN(t), http.MethodPut, "/switches/input_boolean.living_heater", on), http.StatusOK)
		if sent := ha.sent(); !slices.Equal(sent, []string{"switch/turn_on", "input_boolean/turn_on"}) {
			t.Errorf("sent %v", sent)
		}
		apitest.WantStatus(t, send(t, env.AsParentWithPIN(t), http.MethodPut, "/switches/sensor.kitchen_temperature", on), http.StatusNotFound)
		apitest.WantStatus(t, send(t, env.AsParentWithPIN(t), http.MethodPut, "/switches/light.kitchen_counter", on), http.StatusNotFound)
	})
	t.Run("a vacuum marked asks a kid for the PIN, and clearing it takes no PIN", func(t *testing.T) {
		t.Parallel()
		env, _ := syncedWorld(t)
		fi := kid(t, env)
		run := wire.HouseVacuumRun{Action: "start"}
		apitest.WantStatus(t, send(t, env.AsParent(t), http.MethodPut, "/things/vacuum.robot_vacuum", wire.HouseThingInput{NeedsPin: true}), http.StatusOK)
		wantParentNeeded(t, send(t, fi, http.MethodPost, "/vacuums/vacuum.robot_vacuum/run", run))
		if v := vacuum(t, readHouse(t, fi), robot); !v.NeedsPin {
			t.Errorf("the vacuum: %+v", v)
		}
		apitest.WantStatus(t, send(t, env.AsParent(t), http.MethodPut, "/things/vacuum.robot_vacuum", wire.HouseThingInput{NeedsPin: false}), http.StatusOK)
		apitest.WantStatus(t, send(t, fi, http.MethodPost, "/vacuums/vacuum.robot_vacuum/run", run), http.StatusOK)
	})
}

func TestASeededHouseActsLikeARealOneAndTheFirstSyncReplacesIt(t *testing.T) {
	t.Parallel()
	ha := newStand(t)
	env := houseEnv(t, "")
	env.Seeded(t)
	setAddress(t, env, ha.URL)
	wall := env.AsDevice(t)
	seeded := readHouse(t, wall)
	if !seeded.IsConnected || len(seeded.Lights) != 16 {
		t.Fatalf("the seeded house: %+v", seeded)
	}
	byID := map[string]bool{}
	for _, sc := range seeded.Scenes {
		byID[sc.ID] = sc.NeedsPin
	}
	if byID["scene.movie_night"] || !byID["scene.bedtime"] || byID["scene.good_morning"] || byID["scene.everything_off"] {
		t.Errorf("the seeded scenes that ask for the PIN: %v", byID)
	}
	// A kid runs a scene that only sets lights and sound.
	apitest.WantStatus(t, send(t, kid(t, env), http.MethodPost, "/scenes/scene.movie_night/run", nil), http.StatusOK)

	// The first real read takes the seeded rows away and writes its own: the
	// scenes ask again, as the ones Home Assistant has never been asked about do.
	syncHouse(t, env)
	for _, sc := range readHouse(t, wall).Scenes {
		if !sc.NeedsPin {
			t.Errorf("%s was not replaced by a real row", sc.ID)
		}
	}
}

func TestAChangeAtTheDoorIsInTheLogOfWhoMadeIt(t *testing.T) {
	t.Parallel()
	env, _ := syncedWorld(t)
	alex := env.Person(t, "Alex")
	fi := env.Person(t, fiName)
	parent := env.AsParent(t)
	apitest.WantStatus(t, send(t, parent, http.MethodPut, "/doors/lock.back_door", wire.HouseLockInput{IsLocked: true}), http.StatusOK)
	apitest.WantStatus(t, send(t, parent, http.MethodPut, "/doors/lock.back_door", wire.HouseLockInput{IsLocked: false}), http.StatusOK)

	resp := apitest.Do(t, parent, http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", alex.ID), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var titles []string
	for _, e := range apitest.Decode[wire.PersonLog](t, resp).Entries {
		if e.Module == house.ID {
			titles = append(titles, e.Title)
		}
	}
	if len(titles) != 2 || titles[0] != "Unlocked Back door" || titles[1] != "Locked Back door" {
		t.Errorf("the log: %v", titles)
	}
	// A line is the doer's own: nobody else's log has it.
	resp = apitest.Do(t, kid(t, env), http.MethodGet, fmt.Sprintf("/api/v1/log?personId=%d", fi.ID), nil)
	for _, e := range apitest.Decode[wire.PersonLog](t, resp).Entries {
		if e.Module == house.ID {
			t.Errorf("a line in another person's log: %v", e.Title)
		}
	}
	// Changing a light says nothing in anyone's log.
	apitest.WantStatus(t, send(t, parent, http.MethodPut, "/lights/light.kitchen_counter", wire.HouseOnOff{IsOn: true}), http.StatusOK)
}

func TestAChangeTellsTheScreens(t *testing.T) {
	t.Parallel()
	env, _ := syncedWorld(t)
	published := env.Published(t)
	apitest.WantStatus(t, send(t, env.AsDevice(t), http.MethodPut, "/lights/light.kitchen_counter", wire.HouseOnOff{IsOn: true}), http.StatusOK)
	if got := published(); !slices.Contains(got, "house.changed: house") {
		t.Errorf("published %v", got)
	}
}

func TestAThingHomeAssistantDropsIsHiddenAndComesBackAsAParentLeftIt(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	wall := env.AsDevice(t)
	parent := env.AsParent(t)
	// A parent marks a light and clears a scene.
	apitest.WantStatus(t, send(t, parent, http.MethodPut, "/things/light.kitchen_counter", wire.HouseThingInput{NeedsPin: true}), http.StatusOK)
	apitest.WantStatus(t, send(t, parent, http.MethodPut, "/things/scene.movie_night", wire.HouseThingInput{NeedsPin: false}), http.StatusOK)

	ha.hidden.Store("light.kitchen_counter")
	syncHouse(t, env)
	for _, l := range readHouse(t, wall).Lights {
		if l.ID == "light.kitchen_counter" {
			t.Error("a light Home Assistant dropped is still shown")
		}
	}
	apitest.WantStatus(t, send(t, wall, http.MethodPut, "/lights/light.kitchen_counter", wire.HouseOnOff{IsOn: true}), http.StatusNotFound)
	apitest.WantStatus(t, send(t, parent, http.MethodPut, "/things/light.kitchen_counter", wire.HouseThingInput{NeedsPin: false}), http.StatusNotFound)

	// It comes back as the parent left it, and the scene never left.
	ha.hidden.Store("")
	syncHouse(t, env)
	got := readHouse(t, wall)
	if l := light(t, got, "light.kitchen_counter"); !l.NeedsPin {
		t.Errorf("a light that came back lost its mark: %+v", l)
	}
	for _, sc := range got.Scenes {
		if sc.ID == "scene.movie_night" && sc.NeedsPin {
			t.Error("a scene a parent cleared asks again")
		}
	}
}

func TestAnEmptyAnswerFromHomeAssistantKeepsTheLastHouse(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	wall := env.AsDevice(t)
	apitest.WantStatus(t, send(t, env.AsParent(t), http.MethodPut, "/things/light.kitchen_counter", wire.HouseThingInput{NeedsPin: true}), http.StatusOK)
	before := readHouse(t, wall)

	ha.empty.Store(true)
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+house.Key+"/sync", nil)
	if resp.StatusCode == http.StatusOK {
		t.Fatal("a read that found nothing in a house that had things went through")
	}
	after := readHouse(t, wall)
	if len(after.Lights) != len(before.Lights) || len(after.Signals.Doors) != 2 || !light(t, after, "light.kitchen_counter").NeedsPin {
		t.Errorf("the house after an empty answer: %d lights, %d doors", len(after.Lights), len(after.Signals.Doors))
	}
	// And the next read that says something is taken as usual.
	ha.empty.Store(false)
	syncHouse(t, env)
	if got := readHouse(t, wall); len(got.Lights) != 16 {
		t.Errorf("%d lights", len(got.Lights))
	}
}

func TestAnUnreachableHomeAssistantLeavesTheHouseAsItWas(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	wall := env.AsDevice(t)
	before := readHouse(t, wall)
	ha.down.Store(true)
	resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+house.Key+"/sync", nil)
	if resp.StatusCode == http.StatusOK {
		t.Fatal("a sync of a house that is down went through")
	}
	after := readHouse(t, wall)
	if len(after.Lights) != len(before.Lights) || after.IsConnected {
		t.Errorf("the house after a failed read: %+v", after.Signals)
	}
}

const proxySecret = "0123456789abcdef0123456789abcdef"

// withHouseholdSignIn turns on the sign-in a trusted proxy vouches for.
func withHouseholdSignIn() apitest.Option {
	return apitest.WithAuth(func(cfg *auth.Config) {
		cfg.SSOEnabled = true
		cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		cfg.SSOProxySecret = proxySecret
		cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
		cfg.SSOUserHeader = "X-authentik-username"
		cfg.SSOGroupsHeader = "X-authentik-groups"
		cfg.SSOParentGroup = "dashboard-parents"
	})
}

// householdParent is Jo, a parent, as the proxy names them.
func householdParent(env *apitest.Env) *apitest.Client {
	return env.Anonymous().With("X-HD-Proxy-Secret", proxySecret).With("X-authentik-username", "jo").
		With("X-authentik-groups", "family|dashboard-parents")
}

// keptLocked is a wall a parent has kid locked and then left.
func keptLocked(t *testing.T, env *apitest.Env) *apitest.Client {
	t.Helper()
	wall := env.AsDevice(t)
	token, _, err := env.Auth.OpenPinSession(t.Context(), wall.DeviceID, env.Person(t, "Alex").ID)
	if err != nil {
		t.Fatal(err)
	}
	parent := wall.With("X-Signed-In", "yes")
	parent.SetCookie(auth.PinCookieName, token)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	return wall
}

// A household sign-in names a parent with no screen to type a PIN into, so it
// stands in for one (kit.PINSuffices): it may loosen a door's rule.
func TestAParentTheHouseholdSignInNamesMayClearADoorsPIN(t *testing.T) {
	t.Parallel()
	ha := newStand(t)
	env := houseEnv(t, ha.URL, withHouseholdSignIn())
	syncHouse(t, env)
	proxy := householdParent(env)
	apitest.WantStatus(t, send(t, proxy, http.MethodPut, "/things/lock.front_door", wire.HouseThingInput{NeedsPin: false}), http.StatusOK)
	if door(t, readHouse(t, env.AsDevice(t)), "lock.front_door").NeedsPin {
		t.Error("the door still asks")
	}
}

func houseLog(t *testing.T, env *apitest.Env) []wire.LogEntry {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?module="+house.ID+"&limit=100", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.LogList](t, resp).Entries
}

// Everything done to the house is in Admin's Logs, whoever did it, and
// nothing in it says where Home Assistant is.
func TestEveryChangeIsInTheLogByName(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	for _, step := range []struct {
		as           func() *apitest.Client
		method, path string
		body         any
		title        string
	}{
		{func() *apitest.Client { return env.AsDevice(t) }, http.MethodPut, "/lights/light.kitchen_counter", wire.HouseOnOff{IsOn: true}, "Turned on Counter in Kitchen"},
		{func() *apitest.Client { return env.AsDevice(t) }, http.MethodPut, "/rooms/kitchen/lights", wire.HouseOnOff{IsOn: false}, "Turned off the Kitchen lights"},
		{func() *apitest.Client { return env.AsDevice(t) }, http.MethodPut, "/speakers/media_player.kitchen", wire.HouseSpeakerInput{Volume: new(30)}, "Changed Kitchen speaker"},
		{func() *apitest.Client { return env.AsParent(t) }, http.MethodPost, "/scenes/scene.movie_night/run", nil, "Ran the scene Movie night"},
		{func() *apitest.Client { return env.AsParent(t) }, http.MethodPut, "/doors/lock.back_door", wire.HouseLockInput{IsLocked: true}, "Locked Back door"},
		{func() *apitest.Client { return env.AsParent(t) }, http.MethodPut, "/garage", wire.HouseGarageInput{IsOpen: false}, "Closed the garage"},
		{func() *apitest.Client { return env.AsParent(t) }, http.MethodPut, "/thermostat", wire.HouseThermostatInput{Target: 68}, "Set the heat to 68"},
		{func() *apitest.Client { return env.AsDevice(t) }, http.MethodPost, "/vacuums/vacuum.robot_vacuum/run", wire.HouseVacuumRun{Action: "start"}, "Started Robot vacuum"},
		{func() *apitest.Client { return env.AsDevice(t) }, http.MethodPost, "/vacuums/vacuum.robot_vacuum/run", wire.HouseVacuumRun{Action: "pause"}, "Paused Robot vacuum"},
		{func() *apitest.Client { return env.AsDevice(t) }, http.MethodPost, "/vacuums/vacuum.robot_vacuum/run", wire.HouseVacuumRun{Action: "home"}, "Sent Robot vacuum home"},
		{func() *apitest.Client { return env.AsParent(t) }, http.MethodPut, "/vacuums/vacuum.robot_vacuum/rooms", wire.HouseVacuumRoomsInput{RoomIDs: []string{"kitchen", "hall", "living_room"}}, "Chose the rooms Robot vacuum cleans"},
		{func() *apitest.Client { return env.AsDevice(t) }, http.MethodPost, "/vacuums/vacuum.robot_vacuum/clean", wire.HouseVacuumClean{RoomIDs: []string{"kitchen", "hall", "living_room"}}, "Sent Robot vacuum to clean Kitchen, Hall and Living room"},
		{func() *apitest.Client { return env.AsParentWithPIN(t) }, http.MethodPut, "/switches/input_boolean.living_heater", wire.HouseOnOff{IsOn: true}, "Turned on Space heater in Living room"},
		{func() *apitest.Client { return env.AsParentWithPIN(t) }, http.MethodPut, "/things/lock.front_door", wire.HouseThingInput{NeedsPin: false}, "Cleared the PIN on Front door"},
		{func() *apitest.Client { return env.AsParent(t) }, http.MethodPut, "/things/light.kitchen_counter", wire.HouseThingInput{NeedsPin: true}, "Set Counter to ask for the PIN"},
	} {
		apitest.WantStatus(t, send(t, step.as(), step.method, step.path, step.body), http.StatusOK)
		found := false
		for _, e := range houseLog(t, env) {
			if e.Message == step.title {
				found = true
				if e.Actor.Kind == "" || e.Level != "info" {
					t.Errorf("%s: %+v", step.title, e)
				}
			}
		}
		if !found {
			t.Errorf("%q is not in the log", step.title)
		}
	}
	// A change at the bare wall says it was the wall; a parent's says who.
	byWho := map[string]string{}
	for _, e := range houseLog(t, env) {
		byWho[e.Message] = e.Actor.Kind
	}
	if byWho["Turned on Counter in Kitchen"] == byWho["Locked Back door"] {
		t.Errorf("the wall and a parent are logged alike: %v", byWho)
	}
	// A change Home Assistant did not take is there too, as refused.
	ha.down.Store(true)
	apitest.WantStatus(t, send(t, env.AsDevice(t), http.MethodPut, "/lights/light.kitchen_ceiling", wire.HouseOnOff{IsOn: false}), http.StatusConflict)
	var refused bool
	for _, e := range houseLog(t, env) {
		if e.Message == "Turned off Ceiling in Kitchen" && e.Level == "warn" && e.Detail == "Home Assistant did not answer." {
			refused = true
		}
		for _, text := range []string{e.Message, e.Detail, e.Error, e.Subject} {
			for _, leak := range []string{ha.URL, "127.0.0.1", "http"} {
				if strings.Contains(text, leak) {
					t.Errorf("a log line carries %q: %+v", leak, e)
				}
			}
		}
	}
	if !refused {
		t.Error("the change Home Assistant did not take is not in the log")
	}
}

// What a parent has not shown to a reader is not in the answer, and a change
// to it is refused as a thing that is not there.
func TestAPartOfTheHouseAParentHidesIsNotSent(t *testing.T) {
	t.Parallel()
	type reader struct {
		name string
		as   func(*apitest.Env) *apitest.Client
	}
	readers := []reader{
		{"a parent", func(e *apitest.Env) *apitest.Client { return e.AsParent(t) }},
		{"a parent by the household sign-in", householdParent},
		{"a kid", func(e *apitest.Env) *apitest.Client { return kid(t, e) }},
		{"a bare wall", func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }},
		{"a kid locked wall", func(e *apitest.Env) *apitest.Client { return keptLocked(t, e) }},
		{"a read token", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }},
		{"a write token", func(e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }},
	}
	// what each reader is sent when nothing is hidden, when the cameras are,
	// and when the whole house is.
	type sent struct{ lights, cameras, doors, vacuums, switches, sensors int }
	all := func(v sent) map[string]sent {
		return map[string]sent{"a kid": v, "a bare wall": v, "a kid locked wall": v, "a read token": v, "a write token": v}
	}
	everyone := sent{16, 5, 2, 1, 2, 5}
	notParents := map[string]bool{"a kid": true, "a bare wall": true, "a kid locked wall": true, "a read token": true, "a write token": true}
	for _, tc := range []struct {
		name  string
		rules map[string]string
		want  map[string]sent
		more  map[string]bool
	}{
		{"nothing hidden", nil, all(everyone), nil},
		{"the cameras hidden", map[string]string{"house.cameras": "parents"}, all(sent{16, 0, 2, 1, 2, 5}), notParents},
		{"the signals hidden", map[string]string{"house.signals": "parents"}, all(sent{16, 5, 0, 1, 2, 5}), notParents},
		{"the vacuum hidden", map[string]string{"house.vacuum": "parents"}, all(sent{16, 5, 2, 0, 2, 5}), notParents},
		{"the switches hidden", map[string]string{"house.switches": "parents"}, all(sent{16, 5, 2, 1, 0, 5}), notParents},
		{"the sensors hidden", map[string]string{"house.sensors": "parents"}, all(sent{16, 5, 2, 1, 2, 0}), notParents},
		{"the whole house hidden", map[string]string{"house.all": "parents"}, all(sent{0, 0, 0, 0, 0, 0}), notParents},
	} {
		tc.want["a parent"], tc.want["a parent by the household sign-in"] = everyone, everyone
		for _, r := range readers {
			t.Run(tc.name+": "+r.name, func(t *testing.T) {
				t.Parallel()
				ha := newStand(t)
				env := houseEnv(t, ha.URL, withHouseholdSignIn())
				syncHouse(t, env)
				chooseRooms(t, env, "kitchen")
				for thing, audience := range tc.rules {
					apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+thing,
						wire.VisibilityInput{Audience: audience}), http.StatusOK)
				}
				got := readHouse(t, r.as(env))
				want := tc.want[r.name]
				if len(got.Lights) != want.lights || len(got.Cameras) != want.cameras || len(got.Signals.Doors) != want.doors || len(got.Vacuums) != want.vacuums ||
					len(got.Switches) != want.switches || len(got.Sensors) != want.sensors {
					t.Errorf("sent %d lights, %d cameras, %d doors, %d vacuums, %d switches, %d sensors; want %+v", len(got.Lights), len(got.Cameras),
						len(got.Signals.Doors), len(got.Vacuums), len(got.Switches), len(got.Sensors), want)
				}
				if got.IsMoreForParents != tc.more[r.name] {
					t.Errorf("isMoreForParents is %v", got.IsMoreForParents)
				}
				if want.doors == 0 && (got.Signals.Garage != nil || got.Signals.Thermostat != nil || got.Laundry != nil || got.Bins != nil) {
					t.Errorf("signals were sent: %+v", got.Signals)
				}
				if want.lights == 0 && got.Signals.LightsLeftOn != 0 {
					t.Errorf("%d lights left on, sent to a reader who may not see lights", got.Signals.LightsLeftOn)
				}
				// A change to what the reader may not see is a thing that is not there.
				if strings.HasPrefix(r.name, "a parent") || r.name == "a read token" {
					return
				}

				for _, ch := range []struct {
					method, path string
					body         any
					part         string
				}{
					{http.MethodPut, "/doors/lock.back_door", wire.HouseLockInput{IsLocked: true}, "signals"},
					{http.MethodPut, "/garage", wire.HouseGarageInput{IsOpen: false}, "signals"},
					{http.MethodPut, "/lights/light.kitchen_counter", wire.HouseOnOff{IsOn: true}, "lights"},
					{http.MethodPut, "/rooms/kitchen/lights", wire.HouseOnOff{IsOn: true}, "lights"},
					{http.MethodPost, "/vacuums/vacuum.robot_vacuum/run", wire.HouseVacuumRun{Action: "start"}, "vacuum"},
					{http.MethodPost, "/vacuums/vacuum.robot_vacuum/clean", wire.HouseVacuumClean{RoomIDs: []string{"kitchen"}}, "vacuum"},
					{http.MethodPut, "/switches/switch.kitchen_coffee", wire.HouseOnOff{IsOn: true}, "switches"},
				} {
					status := http.StatusOK
					switch {
					case r.name == "a kid locked wall":
						// The lock answers before the rule on what is seen or the PIN.
						status = http.StatusLocked
					case tc.name == "the whole house hidden" || (tc.name == "the signals hidden" && ch.part == "signals") ||
						(tc.name == "the vacuum hidden" && ch.part == "vacuum") || (tc.name == "the switches hidden" && ch.part == "switches"):
						status = http.StatusNotFound
					case ch.part == "signals" || ch.part == "switches":
						// Seen, so it asks for the PIN these readers do not have.
						status = http.StatusForbidden
					}
					apitest.WantStatus(t, send(t, r.as(env), ch.method, ch.path, ch.body), status)
				}
				if (tc.name == "the whole house hidden" || r.name == "a kid locked wall") && !strings.HasPrefix(r.name, "a parent") && len(ha.sent()) != 0 {
					t.Errorf("a change to a house the reader may not see reached Home Assistant: %v", ha.sent())
				}
			})
		}
	}
}

// A scene forces a read of the house, but a screen that runs scenes in a loop
// does not make the server read Home Assistant in a loop.
func TestScenesInALoopReadTheHouseOnce(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	parent := env.AsParent(t)
	start := ha.reads.Load()
	for _, scene := range []string{"scene.bedtime", "scene.movie_night", "scene.good_morning", "scene.bedtime"} {
		apitest.WantStatus(t, send(t, parent, http.MethodPost, "/scenes/"+scene+"/run", nil), http.StatusOK)
	}
	if got := ha.reads.Load() - start; got != 1 {
		t.Errorf("%d reads of Home Assistant for four scenes, want 1", got)
	}
	if got := len(ha.sent()); got != 4 {
		t.Errorf("%d scenes reached Home Assistant, want 4", got)
	}
}

// A vacuum's action goes to Home Assistant, and its state is what the
// screens read straight after.
func TestAVacuumStartsPausesAndGoesHome(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		action, service, state string
	}{
		{"start", "vacuum/start", "cleaning"},
		{"pause", "vacuum/pause", "paused"},
		{"home", "vacuum/return_to_base", "returning"},
	} {
		t.Run(tc.action, func(t *testing.T) {
			t.Parallel()
			env, ha := syncedWorld(t)
			resp := send(t, env.AsDevice(t), http.MethodPost, "/vacuums/vacuum.robot_vacuum/run", wire.HouseVacuumRun{Action: tc.action})
			apitest.WantStatus(t, resp, http.StatusOK)
			if v := vacuum(t, apitest.Decode[wire.House](t, resp), robot); v.State != tc.state || v.BatteryPercent == nil {
				t.Errorf("the answer's vacuum: %+v", v)
			}
			if got := ha.sent(); !slices.Equal(got, []string{tc.service}) {
				t.Errorf("Home Assistant was sent %v", got)
			}
			// A later sync reads what Home Assistant now says: the same.
			syncHouse(t, env)
			if v := vacuum(t, readHouse(t, env.AsDevice(t)), robot); v.State != tc.state {
				t.Errorf("after a sync: %+v", v)
			}
		})
	}
	t.Run("an action nobody has is refused", func(t *testing.T) {
		t.Parallel()
		env, ha := syncedWorld(t)
		resp := send(t, env.AsDevice(t), http.MethodPost, "/vacuums/vacuum.robot_vacuum/run", map[string]string{"action": "mop"})
		apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
		if len(ha.sent()) != 0 {
			t.Errorf("sent %v", ha.sent())
		}
	})
	t.Run("a vacuum that is not there is not found", func(t *testing.T) {
		t.Parallel()
		env, _ := syncedWorld(t)
		for _, id := range []string{"vacuum.nowhere", "light.kitchen_counter"} {
			apitest.WantStatus(t, send(t, env.AsDevice(t), http.MethodPost, "/vacuums/"+id+"/run", wire.HouseVacuumRun{Action: "start"}), http.StatusNotFound)
		}
	})
	t.Run("a refusal changes nothing", func(t *testing.T) {
		t.Parallel()
		env, ha := syncedWorld(t)
		ha.down.Store(true)
		apitest.WantStatus(t, send(t, env.AsDevice(t), http.MethodPost, "/vacuums/vacuum.robot_vacuum/run", wire.HouseVacuumRun{Action: "start"}), http.StatusConflict)
		if v := vacuum(t, readHouse(t, env.AsDevice(t)), robot); v.State != "docked" {
			t.Errorf("the vacuum: %+v", v)
		}
	})
}

// The heat is set within the range Home Assistant gives the climate, not the
// default one, and what is outside it is refused with the sentence and never
// passed on.
func TestTheHeatIsSetWithinHomeAssistantsOwnRange(t *testing.T) {
	t.Parallel()
	ha := newStand(t)
	ha.heatRange.Store(&[2]float64{7, 35})
	env := houseEnv(t, ha.URL)
	syncHouse(t, env)
	parent := env.AsParent(t)
	if th := readHouse(t, parent).Signals.Thermostat; th == nil || th.Min != 7 || th.Max != 35 {
		t.Fatalf("the thermostat says %+v, want 7 to 35", th)
	}
	for _, tc := range []struct {
		name   string
		target int
		status int
	}{
		{"inside", 20, http.StatusOK},
		{"at the low end", 7, http.StatusOK},
		{"at the high end", 35, http.StatusOK},
		{"under the low end", 6, http.StatusUnprocessableEntity},
		{"over the high end", 36, http.StatusUnprocessableEntity},
		{"inside the default range but outside its own", 70, http.StatusUnprocessableEntity},
	} {
		before := len(ha.sent())
		resp := send(t, parent, http.MethodPut, "/thermostat", wire.HouseThermostatInput{Target: tc.target})
		if tc.status == http.StatusOK {
			apitest.WantStatus(t, resp, tc.status)
			if got := readHouse(t, parent).Signals.Thermostat.Target; got != tc.target {
				t.Errorf("%s: the target is %d", tc.name, got)
			}
			continue
		}
		if got := apitest.WantProblem(t, resp, tc.status); got != "Choose a temperature from 7 to 35." {
			t.Errorf("%s: said %q", tc.name, got)
		}
		if len(ha.sent()) != before {
			t.Errorf("%s: a target outside the range reached Home Assistant", tc.name)
		}
	}
}

// A parent sending their PIN is not a reader: the platform takes the PIN on a
// change only. With nothing hidden it is a parent's change, and a hidden part
// is still the parent's to change.
func TestAParentsPINGoesWithAChangeOnAHiddenPart(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	parent := env.AsParentWithPIN(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, housePath, nil), http.StatusBadRequest)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/house.all",
		wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
	apitest.WantStatus(t, send(t, parent, http.MethodPut, "/doors/lock.back_door", wire.HouseLockInput{IsLocked: true}), http.StatusOK)
	if len(ha.sent()) != 1 {
		t.Errorf("%d calls reached Home Assistant, want 1", len(ha.sent()))
	}
}

func (s *stand) say(kind string, body []byte) {
	s.picture.Store(&pictureAnswer{kind: kind, body: body})
}

func snapshot(t *testing.T, c *apitest.Client, id string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodGet, housePath+"/cameras/"+id+"/snapshot", nil)
}

func TestACameraPictureIsFetchedKeptTenSecondsAndNeverStored(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	wall := env.AsDevice(t)
	resp := snapshot(t, wall, "camera.front_door")
	apitest.WantStatus(t, resp, http.StatusOK)
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if got := resp.Header.Get("Content-Type"); got != "image/jpeg" || resp.Header.Get("Cache-Control") != "no-store" ||
		resp.Header.Get("X-Content-Type-Options") != "nosniff" || len(body) == 0 {
		t.Errorf("answered %q, %q, %d bytes", got, resp.Header.Get("Cache-Control"), len(body))
	}
	// Within 10 seconds another reader is served the same bytes.
	apitest.WantStatus(t, snapshot(t, kid(t, env), "camera.front_door"), http.StatusOK)
	env.Clock.Advance(9 * time.Second)
	apitest.WantStatus(t, snapshot(t, env.AsParent(t), "camera.front_door"), http.StatusOK)
	if got := ha.pictures.Load(); got != 1 {
		t.Errorf("%d pictures fetched in 9 seconds, want 1", got)
	}
	env.Clock.Advance(2 * time.Second)
	apitest.WantStatus(t, snapshot(t, wall, "camera.front_door"), http.StatusOK)
	if got := ha.pictures.Load(); got != 2 {
		t.Errorf("%d pictures fetched after 11 seconds, want 2", got)
	}
	// Another camera is its own picture.
	apitest.WantStatus(t, snapshot(t, wall, "camera.driveway"), http.StatusOK)
	if got := ha.pictures.Load(); got != 3 {
		t.Errorf("%d pictures fetched", got)
	}
}

// A picture is never answered to a token, whatever its scope.
func TestACameraPictureIsNeverForAToken(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	// Kept for someone else first: a token must not be served from it.
	apitest.WantStatus(t, snapshot(t, env.AsDevice(t), "camera.front_door"), http.StatusOK)
	for _, scope := range []string{"read", "write", "admin"} {
		resp := snapshot(t, env.AsService(t, scope), "camera.front_door")
		if got := apitest.WantProblem(t, resp, http.StatusForbidden); got != "This is not for a token." {
			t.Errorf("%s token: %q", scope, got)
		}
	}
	apitest.WantStatus(t, snapshot(t, env.Anonymous(), "camera.front_door"), http.StatusUnauthorized)
	if got := ha.pictures.Load(); got != 1 {
		t.Errorf("%d pictures fetched", got)
	}
}

// What the camera is hidden from is checked on every request, before the
// picture another reader's request kept is looked at.
func TestAHiddenCameraIsNotServedFromWhatSomeoneElseKept(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	parent := env.AsParent(t)
	apitest.WantStatus(t, snapshot(t, parent, "camera.front_door"), http.StatusOK)
	for _, thing := range []string{"house.cameras", "house.all"} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/visibility/"+thing,
			wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
		for _, c := range []*apitest.Client{kid(t, env), env.AsDevice(t), keptLocked(t, env)} {
			apitest.WantStatus(t, snapshot(t, c, "camera.front_door"), http.StatusNotFound)
		}
		apitest.WantStatus(t, snapshot(t, parent, "camera.front_door"), http.StatusOK)
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/visibility/"+thing, nil), http.StatusNoContent)
	}
	if got := ha.pictures.Load(); got != 1 {
		t.Errorf("%d pictures fetched; the one kept served the parent", got)
	}
	// And what is not a camera, or not there, is a camera that is not there.
	for _, id := range []string{"light.kitchen_counter", "camera.nowhere", "lock.front_door"} {
		apitest.WantStatus(t, snapshot(t, parent, id), http.StatusNotFound)
	}
}

func TestACameraPictureThatIsNotAPictureIsRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		kind string
		body []byte
	}{
		{"html", "image/jpeg", []byte("<html><script>alert(1)</script></html>")},
		{"nothing", "image/jpeg", nil},
		{"an svg", "image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)},
		{"a gif", "image/gif", []byte("GIF89a\x01\x00\x01\x00")},
		{"too big", "image/jpeg", append([]byte{0xff, 0xd8, 0xff, 0xe0}, make([]byte, 2<<20)...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, ha := syncedWorld(t)
			ha.say(tc.kind, tc.body)
			resp := snapshot(t, env.AsDevice(t), "camera.front_door")
			if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Home Assistant sent no picture." {
				t.Errorf("said %q", got)
			}
			// Not kept: the next ask goes to Home Assistant again.
			_ = snapshot(t, env.AsDevice(t), "camera.front_door").Body.Close()
			if got := ha.pictures.Load(); got != 2 {
				t.Errorf("%d fetches", got)
			}
		})
	}
	t.Run("a png is passed on as a png", func(t *testing.T) {
		t.Parallel()
		env, ha := syncedWorld(t)
		var buf bytes.Buffer
		if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 4, 4))); err != nil {
			t.Fatal(err)
		}
		ha.say("application/octet-stream", buf.Bytes())
		resp := snapshot(t, env.AsDevice(t), "camera.front_door")
		apitest.WantStatus(t, resp, http.StatusOK)
		if got := resp.Header.Get("Content-Type"); got != "image/png" {
			t.Errorf("type %q", got)
		}
	})
}

func TestACameraPictureWhenHomeAssistantCannotBeAsked(t *testing.T) {
	t.Parallel()
	t.Run("it is down", func(t *testing.T) {
		t.Parallel()
		env, ha := syncedWorld(t)
		ha.down.Store(true)
		resp := snapshot(t, env.AsDevice(t), "camera.front_door")
		if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Home Assistant did not answer." {
			t.Errorf("said %q", got)
		}
	})
	t.Run("it was never read", func(t *testing.T) {
		t.Parallel()
		env := houseEnv(t, "")
		apitest.WantStatus(t, snapshot(t, env.AsDevice(t), "camera.front_door"), http.StatusNotFound)
	})
}

// Walls asking at once make one call to Home Assistant, and all are served.
func TestWallsAskingTogetherMakeOneCallToHomeAssistant(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	gate := make(chan struct{})
	ha.gate.Store(&gate)
	readers := []*apitest.Client{env.AsDevice(t), kid(t, env), env.AsParent(t), env.AsDevice(t), kid(t, env)}
	statuses := make(chan int, len(readers))
	for _, c := range readers {
		go func() {
			resp := snapshot(t, c, "camera.front_door")
			_ = resp.Body.Close()
			statuses <- resp.StatusCode
		}()
	}
	// Let every request reach the server and wait on the one fetch.
	deadline := time.Now().Add(5 * time.Second)
	for ha.pictures.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(300 * time.Millisecond)
	close(gate)
	for range readers {
		if got := <-statuses; got != http.StatusOK {
			t.Errorf("a reader was answered %d", got)
		}
	}
	if got := ha.pictures.Load(); got != 1 {
		t.Errorf("%d calls to Home Assistant for five walls, want 1", got)
	}
}

func TestParentsSeeEveryThingThatCanAskForThePIN(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	list := func(c *apitest.Client) wire.HouseThingList {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, housePath+"/things", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.HouseThingList](t, resp)
	}
	got := list(env.AsParent(t))
	kinds := map[string]int{}
	for _, th := range got.Things {
		kinds[th.Kind]++
		if th.IsGone {
			t.Errorf("%s is gone", th.ID)
		}
	}
	if want := map[string]int{"light": 16, "scene": 4, "speaker": 3, "lock": 2, "garage": 1, "climate": 1, "vacuum": 1, "switch": 2}; !maps.Equal(kinds, want) {
		t.Errorf("kinds %v, want %v", kinds, want)
	}
	if bedtime := slices.IndexFunc(got.Things, func(th wire.HouseThing) bool { return th.ID == "scene.bedtime" }); bedtime < 0 || !got.Things[bedtime].NeedsPin {
		t.Errorf("scene.bedtime is %+v", got.Things)
	}
	// A thing Home Assistant drops stays in the list, as gone, with its choice.
	apitest.WantStatus(t, send(t, env.AsParent(t), http.MethodPut, "/things/light.kitchen_counter", wire.HouseThingInput{NeedsPin: true}), http.StatusOK)
	ha.hidden.Store("light.kitchen_counter")
	syncHouse(t, env)
	got = list(env.AsParent(t))
	i := slices.IndexFunc(got.Things, func(th wire.HouseThing) bool { return th.ID == "light.kitchen_counter" })
	if i < 0 || !got.Things[i].IsGone || !got.Things[i].NeedsPin {
		t.Errorf("a dropped light is %+v", got.Things)
	}
	// Nobody but a parent reads it.
	for name, c := range map[string]*apitest.Client{
		"a kid": kid(t, env), "the wall": env.AsDevice(t), "a read token": env.AsService(t, "read"), "a write token": env.AsService(t, "write"),
	} {
		resp := apitest.Do(t, c, http.MethodGet, housePath+"/things", nil)
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s read the list: %d", name, resp.StatusCode)
		}
		_ = resp.Body.Close()
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsService(t, "admin"), http.MethodGet, housePath+"/things", nil), http.StatusOK)
}

// A kept picture does not outlive the connection: once the address is taken
// away the next ask is "not set up" even inside the 10 seconds, and the
// picture is gone when the house is set up again.
func TestAKeptPictureDoesNotOutliveTheConnection(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	wall := env.AsDevice(t)
	apitest.WantStatus(t, snapshot(t, wall, "camera.front_door"), http.StatusOK)

	resp := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+house.Key,
		wire.IntegrationInput{Settings: map[string]string{"address": ""}})
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.WantProblem(t, snapshot(t, wall, "camera.front_door"), http.StatusConflict)
	if got != "Home Assistant is not set up yet." {
		t.Fatalf("a kept picture was served after the address was taken away, or said %q", got)
	}

	setAddress(t, env, ha.URL)
	apitest.WantStatus(t, snapshot(t, wall, "camera.front_door"), http.StatusOK)
	if got := ha.pictures.Load(); got != 2 {
		t.Errorf("%d pictures fetched; the one kept before the disconnect was served again", got)
	}
}

// Switching House off drops what is kept of the house: when it is switched
// on again, inside the 10 seconds, the picture is fetched anew.
func TestSwitchingHouseOffDropsTheKeptPictures(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	wall, parent := env.AsDevice(t), env.AsParentWithPIN(t)
	// The server starts the modules that are on at boot.
	if err := env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, snapshot(t, wall, "camera.front_door"), http.StatusOK)
	for _, on := range []bool{false, true} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/"+house.ID, map[string]bool{"isEnabled": on}), http.StatusOK)
	}
	apitest.WantStatus(t, snapshot(t, wall, "camera.front_door"), http.StatusOK)
	if got := ha.pictures.Load(); got != 2 {
		t.Errorf("%d pictures fetched; the one kept before House was switched off was served again", got)
	}
}

// A parent changing Home Assistant drops what is kept of it, and the very
// next read fetches again: a token typed anew with the address unchanged, and
// the address taken away and set again.
func TestChangingHomeAssistantDropsTheKeptPictures(t *testing.T) {
	t.Parallel()
	typeToken := func(t *testing.T, env *apitest.Env) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+house.Key+"/secrets/TOKEN",
			wire.IntegrationSecretInput{Value: homeassistant.Token}), http.StatusOK)
	}
	for _, tc := range []struct {
		name   string
		change func(*testing.T, *apitest.Env, *stand)
	}{
		{"a token typed again, the address the same", func(t *testing.T, env *apitest.Env, _ *stand) { typeToken(t, env) }},
		{"the token cleared and typed", func(t *testing.T, env *apitest.Env, _ *stand) {
			apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodDelete, "/api/v1/integrations/"+house.Key+"/secrets/TOKEN", nil), http.StatusOK)
			typeToken(t, env)
		}},
		{"the address saved again", func(t *testing.T, env *apitest.Env, ha *stand) { setAddress(t, env, ha.URL) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// The token is typed in Admin here, not in the environment.
			ha := newStand(t)
			env := moduletest.New(t)
			setAddress(t, env, ha.URL)
			typeToken(t, env)
			syncHouse(t, env)
			wall := env.AsDevice(t)
			apitest.WantStatus(t, snapshot(t, wall, "camera.front_door"), http.StatusOK)
			apitest.WantStatus(t, snapshot(t, wall, "camera.front_door"), http.StatusOK)
			if got := ha.pictures.Load(); got != 1 {
				t.Fatalf("%d pictures fetched for two reads inside 10 seconds, want 1", got)
			}
			tc.change(t, env, ha)
			apitest.WantStatus(t, snapshot(t, wall, "camera.front_door"), http.StatusOK)
			if got := ha.pictures.Load(); got != 2 {
				t.Errorf("%d pictures fetched, want 2: the kept one was served after the change", got)
			}
		})
	}
}

func TestIsConnectedIsTheConnectionNotTheRows(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		build func(t *testing.T) *apitest.Env
		want  bool
		rows  bool
	}{
		{"seeded rows and no connection", func(t *testing.T) *apitest.Env {
			env := houseEnv(t, "")
			env.Seeded(t)
			return env
		}, false, true},
		{"connected to the stand-in with its devices", func(t *testing.T) *apitest.Env {
			env, _ := syncedWorld(t)
			return env
		}, true, true},
		{"connected with no devices yet", func(t *testing.T) *apitest.Env {
			env := houseEnv(t, newStand(t).URL)
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+house.Key+"/check", nil), http.StatusOK)
			return env
		}, true, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := tc.build(t)
			got := readHouse(t, env.AsDevice(t))
			if got.IsConnected != tc.want || (len(got.Lights) > 0) != tc.rows {
				t.Errorf("connected %v with %d lights, want connected %v, rows %v", got.IsConnected, len(got.Lights), tc.want, tc.rows)
			}
		})
	}
}

// bigHouse is a states answer of n lights in Kitchen, Hall and Living room,
// each carrying pad bytes of an attribute the module does not read, with
// extra entities after them as they are.
func bigHouse(t *testing.T, n, pad int, extra ...string) []byte {
	t.Helper()
	rooms := []string{"Kitchen", "Hall", "Living room"}
	parts := make([]string, 0, n+len(extra))
	for i := range n {
		e := map[string]any{
			"entity_id": fmt.Sprintf("light.lamp_%d", i), "state": "on",
			"attributes": map[string]any{"friendly_name": fmt.Sprintf("%s lamp %d", rooms[i%3], i), "notes": strings.Repeat("x", pad)},
		}
		b, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, string(b))
	}
	return []byte("[" + strings.Join(append(parts, extra...), ",") + "]")
}

func TestALargeOrOddAnswerFromHomeAssistantIsRead(t *testing.T) {
	t.Parallel()
	odd := []string{
		// A word where a number goes and a number where a word goes: kept.
		`{"entity_id":"media_player.kitchen","state":"playing","attributes":{"friendly_name":"Kitchen","volume_level":"loud","media_title":7,"supported_features":"many"}}`,
		`{"entity_id":"vacuum.robot_vacuum","state":"docked","attributes":{"friendly_name":"Robot vacuum","battery_level":"87","supported_features":"x"}}`,
		`{"entity_id":"climate.hall","state":"heat","attributes":{"friendly_name":"Hall","temperature":"70","current_temperature":68,"min_temp":"cold","max_temp":[90]}}`,
		`{"entity_id":"lock.front_door","state":"locked","attributes":{"friendly_name":42,"device_class":{"a":1}}}`,
		// What cannot be read at all: skipped.
		`{"entity_id":12,"state":"on","attributes":{}}`,
		`{"entity_id":"light.broken","state":"on","attributes":["not","an","object"]}`,
		`{"entity_id":"light.odd_state","state":{"on":true},"attributes":{}}`,
		`"a word"`,
	}
	for _, tc := range []struct {
		name   string
		body   []byte
		lights int
		check  func(t *testing.T, h wire.House)
	}{
		{"500 entities", bigHouse(t, 500, 0), 500, nil},
		{"an answer over 4 MB", bigHouse(t, 500, 9000), 500, nil},
		{"odd attributes and what cannot be read", bigHouse(t, 3, 0, odd...), 3, func(t *testing.T, h wire.House) {
			t.Helper()
			sp := speaker(t, h, "media_player.kitchen")
			if sp.Volume != 0 || sp.Track != "" || !sp.IsPlaying {
				t.Errorf("the speaker with odd attributes: %+v", sp)
			}
			if v := vacuum(t, h, robot); v.BatteryPercent == nil || *v.BatteryPercent != 87 || v.State != "docked" {
				t.Errorf("the vacuum with a battery in words: %+v", v)
			}
			if th := h.Signals.Thermostat; th == nil || th.Target != 70 || th.Current != 68 || th.Min != 50 || th.Max != 90 {
				t.Errorf("the heat with odd numbers: %+v", th)
			}
			if d := door(t, h, "lock.front_door"); d.Name != "lock.front_door" || !d.IsLocked {
				t.Errorf("the door named by a number: %+v", d)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ha := newStand(t)
			ha.states.Store(&tc.body)
			env := houseEnv(t, ha.URL)
			syncHouse(t, env)
			h := readHouse(t, env.AsDevice(t))
			if len(h.Lights) != tc.lights {
				t.Errorf("%d lights, want %d", len(h.Lights), tc.lights)
			}
			if tc.check != nil {
				tc.check(t, h)
			}
		})
	}
	if n := len(bigHouse(t, 500, 9000)); n <= 4<<20 {
		t.Fatalf("the large answer is %d bytes, not over 4 MB", n)
	}
}

func TestAThingHomeAssistantCannotReachIsUnreachable(t *testing.T) {
	t.Parallel()
	body := []byte(`[
{"entity_id":"light.kitchen","state":"unavailable","attributes":{"friendly_name":"Kitchen"}},
{"entity_id":"light.hall","state":"on","attributes":{"friendly_name":"Hall"}},
{"entity_id":"media_player.living_room","state":"unknown","attributes":{"friendly_name":"Living room"}},
{"entity_id":"lock.front_door","state":"unavailable","attributes":{"friendly_name":"Front door"}},
{"entity_id":"cover.garage_door","state":"unavailable","attributes":{"friendly_name":"Garage","device_class":"garage"}},
{"entity_id":"climate.house","state":"unavailable","attributes":{"friendly_name":"Heat"}},
{"entity_id":"vacuum.robot_vacuum","state":"unavailable","attributes":{"friendly_name":"Robot vacuum"}},
{"entity_id":"switch.heater","state":"unavailable","attributes":{"friendly_name":"Heater"}},
{"entity_id":"input_boolean.guest","state":"on","attributes":{"friendly_name":"Guest"}},
{"entity_id":"sensor.temp","state":"unavailable","attributes":{"friendly_name":"Temp","device_class":"temperature","unit_of_measurement":"°F"}},
{"entity_id":"binary_sensor.door","state":"unknown","attributes":{"friendly_name":"Door","device_class":"door"}}
]`)
	ha := newStand(t)
	ha.states.Store(&body)
	env := houseEnv(t, ha.URL)
	syncHouse(t, env)
	h := readHouse(t, env.AsDevice(t))
	for _, tc := range []struct {
		name string
		got  bool
		want bool
	}{
		{"an unavailable light", light(t, h, "light.kitchen").IsUnreachable, true},
		{"a light that is on", light(t, h, "light.hall").IsUnreachable, false},
		{"an unknown speaker", speaker(t, h, "media_player.living_room").IsUnreachable, true},
		{"an unavailable door", door(t, h, "lock.front_door").IsUnreachable, true},
		{"an unavailable garage", h.Signals.Garage != nil && h.Signals.Garage.IsUnreachable, true},
		{"an unavailable heat with no numbers", h.Signals.Thermostat != nil && h.Signals.Thermostat.IsUnreachable, true},
		{"an unavailable switch", houseSwitch(t, h, "switch.heater").IsUnreachable, true},
		{"a switch that is on", houseSwitch(t, h, "input_boolean.guest").IsUnreachable, false},
		{"an unavailable reading", sensor(t, h, "sensor.temp").IsUnreachable, true},
		{"an unknown door contact", sensor(t, h, "binary_sensor.door").IsUnreachable, true},
		{"an unreachable switch counted as on", houseSwitch(t, h, "switch.heater").IsOn, false},
		{"an unreachable reading with a value", sensor(t, h, "sensor.temp").Value != "" || sensor(t, h, "binary_sensor.door").IsOn != nil, false},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: unreachable %v, want %v", tc.name, tc.got, tc.want)
		}
	}
	if light(t, h, "light.kitchen").IsOn || door(t, h, "lock.front_door").IsLocked || h.Signals.LightsLeftOn != 1 {
		t.Errorf("an unreachable thing counted as on or locked: %+v", h.Signals)
	}
	if v := vacuum(t, h, robot); v.State != "unreachable" {
		t.Errorf("the vacuum: %s", v.State)
	}
	// The heat set on an unreachable thermostat with no numbers is kept, and
	// it stays unreachable until Home Assistant gives its reading.
	apitest.WantStatus(t, send(t, env.AsParent(t), http.MethodPut, "/thermostat", wire.HouseThermostatInput{Target: 66}), http.StatusOK)
	if th := readHouse(t, env.AsDevice(t)).Signals.Thermostat; th == nil || th.Target != 66 || !th.IsUnreachable {
		t.Errorf("the heat set while unreachable: %+v", th)
	}
	// Reached again, it is not unreachable.
	healed := bytes.ReplaceAll(body, []byte(`"unavailable"`), []byte(`"off"`))
	ha.states.Store(&healed)
	syncHouse(t, env)
	if h := readHouse(t, env.AsDevice(t)); light(t, h, "light.kitchen").IsUnreachable || door(t, h, "lock.front_door").IsUnreachable {
		t.Error("a thing reached again is still unreachable")
	}
}
