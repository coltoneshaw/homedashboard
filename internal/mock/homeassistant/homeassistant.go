// Package homeassistant is a stand-in for a Home Assistant server
// (https://www.home-assistant.io) that anyone can run: the calls
// internal/house makes, over the sample house. It holds no real token and
// reaches nothing. Run it with `make mock` and point the server at it with
// MOCK_HOME_ASSISTANT_URL.
//
// Shapes follow Home Assistant's REST API (developers.home-assistant.io/docs/api/rest):
// GET /api/config, GET /api/states, POST /api/template and
// POST /api/services/{domain}/{service} and GET /api/camera_proxy/{entity}, a drawn scene. A call without the made-up token
// is a 401, as Home Assistant answers a missing or wrong one. The house is
// kept in memory, so a service call shows in the next read until the
// stand-in restarts. A scene sets the lights, the speakers and the locks the
// way its name says. The vacuum starts, pauses and goes home, and its battery
// is a sensor of its device that stays where it is. The robot vacuum cleans
// areas (vacuum.clean_area) and keeps the last ones asked; an area that has
// no room on its own map is refused with a 400, as Home Assistant answers a
// service it cannot carry out, and so is a vacuum that does not clean areas.
package homeassistant

import (
	"bytes"
	"encoding/json"
	"hash/fnv"
	"image"
	"image/png"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/house"
	"github.com/coltoneshaw/homedashboard/internal/idle"
)

// Token is the only token the stand-in accepts. The app uses it in place of
// the environment's whenever it is rerouted here, so a real token is never
// sent to a stand-in.
const Token = house.StandInToken

type server struct {
	mux *http.ServeMux
	now func() time.Time

	mu        sync.Mutex
	entities  []house.Entity
	areas     map[string]string
	batteries map[string]string
	rooms     map[string]string
	// cleaned is the areas each vacuum was last asked to clean.
	cleaned map[string][]string
}

// Option changes the stand-in's house for a test.
type Option func(*server)

// WithSpareVacuum adds a second vacuum, "Spare vacuum", that cleans only the
// whole house and keeps its battery as an attribute, as an older one does.
// The default house has one vacuum.
func WithSpareVacuum() Option {
	return func(s *server) {
		e := house.Entity{ID: "vacuum.spare_vacuum", State: "docked"}
		battery := 40.0
		e.Attrs.Name, e.Attrs.Features, e.Attrs.Battery = "Spare vacuum", house.WholeCleanFeatures, &battery
		s.entities = append(s.entities, e)
	}
}

// New is the stand-in. Every call is answered from one house kept in memory.
func New(now func() time.Time) http.Handler { return NewWith(now) }

// NewWith is the stand-in with its house changed for a test.
func NewWith(now func() time.Time, opts ...Option) http.Handler {
	if now == nil {
		now = time.Now
	}
	s := &server{
		mux: http.NewServeMux(), now: now, entities: house.SampleStates(),
		areas: house.SampleAreas(), batteries: house.SampleBatteries(),
		rooms: house.SampleRooms(), cleaned: map[string][]string{},
	}
	for _, o := range opts {
		o(s)
	}
	s.mux.HandleFunc("GET /api/config", s.config)
	s.mux.HandleFunc("GET /api/states", s.states)
	s.mux.HandleFunc("POST /api/template", s.template)
	s.mux.HandleFunc("POST /api/services/{domain}/{service}", s.service)
	s.mux.HandleFunc("GET /api/camera_proxy/{entity}", s.picture)
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer "+Token {
		http.Error(w, "401: Unauthorized", http.StatusUnauthorized)
		return
	}
	s.mux.ServeHTTP(w, r)
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// picture is a camera's picture: a drawn sample scene, a different one for
// each camera, never a real camera's.
func (s *server) picture(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("entity")
	s.mu.Lock()
	known := slices.ContainsFunc(s.entities, func(e house.Entity) bool { return e.ID == id })
	s.mu.Unlock()
	if !known || !strings.HasPrefix(id, "camera.") {
		http.NotFound(w, r)
		return
	}
	if id == house.SampleMapCamera {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(graySquare())
		return
	}
	b, err := idle.SampleImage(sceneFor(id), idle.Medium)
	if err != nil {
		http.Error(w, "no picture", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(b)
}

// graySquare is the vacuum map camera's picture: a plain gray square, never
// a real map.
func graySquare() []byte {
	img := image.NewGray(image.Rect(0, 0, 240, 240))
	for i := range img.Pix {
		img.Pix[i] = 0x99
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

// sceneFor picks a camera's sample scene from its id: the same camera always
// shows the same wide scene, and different cameras mostly show different ones.
func sceneFor(id string) int {
	var wide []int
	for n := range idle.SampleCount {
		if p := idle.Sample(n); p.Width > p.Height {
			wide = append(wide, n)
		}
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	return wide[int(h.Sum32())%len(wide)]
}

func (s *server) config(w http.ResponseWriter, _ *http.Request) {
	reply(w, map[string]string{"location_name": "Home", "version": "2026.12.0"})
}

func (s *server) states(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	reply(w, s.entities)
}

// template answers the one template internal/house sends: the area of each
// light, speaker, switch and sensor and the battery of each vacuum, as the JSON text Home
// Assistant renders.
func (s *server) template(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Template string `json:"template"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil || !strings.Contains(in.Template, "area_name") ||
		!strings.Contains(in.Template, "device_entities") || !strings.Contains(in.Template, "states.switch") ||
		!strings.Contains(in.Template, "states.binary_sensor") {
		http.Error(w, "unsupported template", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "text/plain")
	_ = json.NewEncoder(w).Encode(map[string]map[string]string{"areas": s.areas, "batteries": s.batteries, "rooms": s.rooms})
}

// service runs one service on the entity or entities named, and answers the
// entities it changed. A scene sets the whole house.
func (s *server) service(w http.ResponseWriter, r *http.Request) {
	var data struct {
		EntityID    json.RawMessage `json:"entity_id"`
		Temperature *float64        `json:"temperature"`
		Volume      *float64        `json:"volume_level"`
		Areas       []string        `json:"cleaning_area_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	ids := entityIDs(data.EntityID)
	domain, service := r.PathValue("domain"), r.PathValue("service")
	s.mu.Lock()
	defer s.mu.Unlock()
	if domain+"."+service == "vacuum.clean_area" {
		if msg := s.unmatched(ids, data.Areas); msg != "" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": msg})
			return
		}
	}
	changed := []house.Entity{}
	for i := range s.entities {
		e := &s.entities[i]
		if !slices.Contains(ids, e.ID) || !strings.HasPrefix(e.ID, domain+".") {
			continue
		}
		switch domain + "." + service {
		case "light.turn_on", "switch.turn_on", "input_boolean.turn_on":
			e.State = "on"
		case "light.turn_off", "switch.turn_off", "input_boolean.turn_off":
			e.State = "off"
		case "lock.lock":
			e.State = "locked"
		case "lock.unlock":
			e.State = "unlocked"
		case "cover.open_cover":
			e.State = "open"
		case "cover.close_cover":
			e.State = "closed"
		case "media_player.media_play":
			e.State = "playing"
		case "media_player.media_pause":
			e.State = "paused"
		case "media_player.volume_set":
			e.Attrs.Volume = data.Volume
		case "climate.set_temperature":
			e.Attrs.Target = data.Temperature
		case "vacuum.start":
			e.State = "cleaning"
		case "vacuum.pause":
			e.State = "paused"
		case "vacuum.return_to_base":
			e.State = "returning"
		case "vacuum.clean_area":
			e.State = "cleaning"
			s.cleaned[e.ID] = slices.Clone(data.Areas)
		case "scene.turn_on":
			s.run(e.ID)
			e.State = s.now().UTC().Format(time.RFC3339)
		default:
			http.Error(w, "no such service", http.StatusNotFound)
			return
		}
		changed = append(changed, *e)
	}
	reply(w, changed)
}

// unmatched is why a vacuum cannot clean the areas asked, as Home
// Assistant's message says it, or "" when every vacuum named can.
func (s *server) unmatched(ids, areas []string) string {
	if len(areas) == 0 {
		return "No areas given."
	}
	matched := house.SampleMatchedRooms()
	for i := range s.entities {
		e := &s.entities[i]
		if !slices.Contains(ids, e.ID) || !strings.HasPrefix(e.ID, "vacuum.") {
			continue
		}
		if e.Attrs.Features&house.CleanAreaFeature == 0 {
			return "Entity " + e.ID + " does not support cleaning areas."
		}
		var missing []string
		for _, a := range areas {
			if !slices.Contains(matched, a) {
				missing = append(missing, a)
			}
		}
		if len(missing) > 0 {
			return "The following areas are not mapped to any segments of targeted vacuums: " + strings.Join(missing, ", ")
		}
	}
	return ""
}

// entityIDs is the entity_id of a service call: a name or a list of them.
func entityIDs(raw json.RawMessage) []string {
	var one string
	if json.Unmarshal(raw, &one) == nil {
		return []string{one}
	}
	var many []string
	_ = json.Unmarshal(raw, &many)
	return many
}

// scenes: the lights each leaves on, and whether it quiets the speakers and
// locks up. Held call with s.mu.
var scenes = map[string]struct {
	lights []string
	quiet  bool
	lockUp bool
}{
	"scene.movie_night":    {[]string{"light.living_tree", "light.hall_stairs"}, true, false},
	"scene.bedtime":        {[]string{"light.boys_night", "light.hall_stairs", "light.main_lamps"}, true, true},
	"scene.good_morning":   {[]string{"light.kitchen_ceiling", "light.kitchen_island", "light.kitchen_counter", "light.dining_table", "light.hall_ceiling", "light.hall_stairs", "light.boys_ceiling", "light.living_tree"}, false, false},
	"scene.everything_off": {nil, true, false},
}

func (s *server) run(scene string) {
	set := scenes[scene]
	for i := range s.entities {
		e := &s.entities[i]
		switch {
		case strings.HasPrefix(e.ID, "light."):
			e.State = "off"
			if slices.Contains(set.lights, e.ID) {
				e.State = "on"
			}
		case strings.HasPrefix(e.ID, "media_player.") && set.quiet:
			e.State = "paused"
		case set.lockUp && strings.HasPrefix(e.ID, "lock."):
			e.State = "locked"
		case set.lockUp && e.ID == "cover.garage_door":
			e.State = "closed"
		}
	}
}
