package house_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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
}

func newStand(t *testing.T) *stand {
	t.Helper()
	inner := homeassistant.New(func() time.Time { return apitest.Now })
	s := &stand{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.down.Load() {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/services/") {
			s.mu.Lock()
			s.services = append(s.services, strings.TrimPrefix(r.URL.Path, "/api/services/"))
			s.mu.Unlock()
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
func syncedWorld(t *testing.T) (*apitest.Env, *stand) {
	t.Helper()
	ha := newStand(t)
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
	if before.IsConnected || len(before.Lights)+len(before.Scenes)+len(before.Speakers)+len(before.Cameras)+len(before.Signals.Doors) != 0 ||
		before.Signals.Garage != nil || before.Signals.Thermostat != nil {
		t.Fatalf("before the first sync: %+v", before)
	}
	syncHouse(t, env)
	got := readHouse(t, wall)

	if !got.IsConnected || len(got.Lights) != 16 || len(got.Scenes) != 4 || len(got.Speakers) != 3 || len(got.Cameras) != 4 || len(got.Signals.Doors) != 2 {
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
	if !got.Laundry.IsWasherWaiting || got.Laundry.IsDryerRunning || got.Laundry.MinutesLeft != nil || got.Bins.AreOut {
		t.Errorf("laundry and bins: %+v %+v", got.Laundry, got.Bins)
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
			{"a light", http.MethodPut, "/lights/light.kitchen_counter", wire.HouseSwitch{IsOn: true}, false},
			{"a room of lights", http.MethodPut, "/rooms/kitchen/lights", wire.HouseSwitch{IsOn: true}, false},
			{"a speaker", http.MethodPut, "/speakers/media_player.kitchen", wire.HouseSpeakerInput{Volume: new(55)}, false},
			{"a door", http.MethodPut, "/doors/lock.back_door", wire.HouseLockInput{IsLocked: true}, true},
			{"the garage", http.MethodPut, "/garage", wire.HouseGarageInput{IsOpen: false}, true},
			{"the thermostat", http.MethodPut, "/thermostat", wire.HouseThermostatInput{Target: 66}, true},
			{"a scene", http.MethodPost, "/scenes/scene.movie_night/run", nil, true},
		} {
			t.Run(w.name+" changes "+thing.name, func(t *testing.T) {
				t.Parallel()
				env, ha := syncedWorld(t)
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
		apitest.WantStatus(t, send(t, wall, http.MethodPut, "/lights/light.kitchen_counter", wire.HouseSwitch{IsOn: true}), http.StatusLocked)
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
		resp := send(t, env.AsParent(t), http.MethodPut, "/lights/light.kitchen_counter", wire.HouseSwitch{IsOn: true})
		if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "Home Assistant turned the token away." {
			t.Errorf("said %q", got)
		}
	})
	t.Run("an address nobody set", func(t *testing.T) {
		t.Parallel()
		env := moduletest.New(t)
		env.Seeded(t)
		resp := send(t, env.AsParent(t), http.MethodPut, "/lights/light.kitchen_counter", wire.HouseSwitch{IsOn: true})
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
	resp := send(t, parent, http.MethodPut, "/lights/light.kitchen_counter", wire.HouseSwitch{IsOn: true})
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

	apitest.WantStatus(t, send(t, wall, http.MethodPut, "/rooms/kitchen/lights", wire.HouseSwitch{IsOn: false}), http.StatusOK)
	for _, l := range readHouse(t, wall).Lights {
		if l.RoomID == "kitchen" && l.IsOn {
			t.Errorf("%s is on after the room went off", l.ID)
		}
	}
	if got := readHouse(t, wall).Signals.LightsLeftOn; got != 5 {
		t.Errorf("%d lights left on, want 5", got)
	}
	resp := send(t, wall, http.MethodPut, "/rooms/attic/lights", wire.HouseSwitch{IsOn: true})
	apitest.WantStatus(t, resp, http.StatusNotFound)
	resp = send(t, wall, http.MethodPut, "/lights/media_player.kitchen", wire.HouseSwitch{IsOn: true})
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
	if th := readHouse(t, wall).Signals.Thermostat; th.Target != 66 {
		t.Errorf("the thermostat: %+v", th)
	}
	for _, target := range []int{49, 91} {
		apitest.WantStatus(t, send(t, parent, http.MethodPut, "/thermostat", wire.HouseThermostatInput{Target: target}), http.StatusUnprocessableEntity)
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
		{"clearing a door as a kid", "lock.front_door", false, func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.StatusForbidden},
		{"clearing a scene as a kid", "scene.movie_night", false, func(e *apitest.Env) *apitest.Client { return kid(t, e) }, http.StatusForbidden},
		{"clearing a scene from a bare wall", "scene.movie_night", false, func(e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusForbidden},
		{"clearing a scene with a write token", "scene.movie_night", false, func(e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, http.StatusForbidden},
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
	apitest.WantStatus(t, send(t, parent, http.MethodPut, "/lights/light.kitchen_counter", wire.HouseSwitch{IsOn: true}), http.StatusOK)
}

func TestAChangeTellsTheScreens(t *testing.T) {
	t.Parallel()
	env, _ := syncedWorld(t)
	published := env.Published(t)
	apitest.WantStatus(t, send(t, env.AsDevice(t), http.MethodPut, "/lights/light.kitchen_counter", wire.HouseSwitch{IsOn: true}), http.StatusOK)
	got := published()
	if len(got) != 1 || got[0] != "house.changed: house" {
		t.Errorf("published %v", got)
	}
}

func TestAThingHomeAssistantDropsIsDroppedAndOneAddedIsKept(t *testing.T) {
	t.Parallel()
	env, ha := syncedWorld(t)
	wall := env.AsDevice(t)
	apitest.WantStatus(t, send(t, env.AsParent(t), http.MethodPut, "/things/light.kitchen_counter", wire.HouseThingInput{NeedsPin: true}), http.StatusOK)

	ha.hidden.Store("light.kitchen_counter")
	syncHouse(t, env)
	for _, l := range readHouse(t, wall).Lights {
		if l.ID == "light.kitchen_counter" {
			t.Error("a light Home Assistant dropped is still here")
		}
	}
	apitest.WantStatus(t, send(t, wall, http.MethodPut, "/lights/light.kitchen_counter", wire.HouseSwitch{IsOn: true}), http.StatusNotFound)

	// It comes back as a new light: a parent's old choice went with it.
	ha.hidden.Store("")
	syncHouse(t, env)
	if l := light(t, readHouse(t, wall), "light.kitchen_counter"); l.NeedsPin {
		t.Errorf("a light that came back: %+v", l)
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
	if len(after.Lights) != len(before.Lights) || !after.IsConnected {
		t.Errorf("the house after a failed read: %+v", after.Signals)
	}
}
