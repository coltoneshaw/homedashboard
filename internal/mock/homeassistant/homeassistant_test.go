package homeassistant_test

import (
	"bytes"
	"encoding/json"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/house"
	"github.com/coltoneshaw/homedashboard/internal/mock/homeassistant"
)

func call(t *testing.T, h http.Handler, token, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func state(t *testing.T, h http.Handler, id string) string {
	t.Helper()
	var all []house.Entity
	if err := json.Unmarshal(call(t, h, homeassistant.Token, http.MethodGet, "/api/states", "").Body.Bytes(), &all); err != nil {
		t.Fatal(err)
	}
	for _, e := range all {
		if e.ID == id {
			return e.State
		}
	}
	t.Fatalf("no entity %s", id)
	return ""
}

func TestTheTokenIsRequired(t *testing.T) {
	t.Parallel()
	h := homeassistant.New(time.Now)
	for _, tc := range []struct{ name, token string }{{"none", ""}, {"a wrong one", "sesame"}} {
		for _, path := range []string{"/api/config", "/api/states"} {
			if got := call(t, h, tc.token, http.MethodGet, path, "").Code; got != http.StatusUnauthorized {
				t.Errorf("%s on %s: %d", tc.name, path, got)
			}
		}
	}
	if got := call(t, h, homeassistant.Token, http.MethodGet, "/api/config", "").Code; got != http.StatusOK {
		t.Errorf("config with the token: %d", got)
	}
}

func TestServicesChangeTheHouse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, path, body, id, want string
	}{
		{"a light on", "light/turn_on", `{"entity_id":"light.kitchen_counter"}`, "light.kitchen_counter", "on"},
		{"a light off", "light/turn_off", `{"entity_id":"light.kitchen_ceiling"}`, "light.kitchen_ceiling", "off"},
		{"a list of lights", "light/turn_off", `{"entity_id":["light.kitchen_ceiling","light.kitchen_island"]}`, "light.kitchen_island", "off"},
		{"a door unlocked", "lock/unlock", `{"entity_id":"lock.front_door"}`, "lock.front_door", "unlocked"},
		{"a door locked", "lock/lock", `{"entity_id":"lock.back_door"}`, "lock.back_door", "locked"},
		{"the garage closed", "cover/close_cover", `{"entity_id":"cover.garage_door"}`, "cover.garage_door", "closed"},
		{"a speaker paused", "media_player/media_pause", `{"entity_id":"media_player.kitchen"}`, "media_player.kitchen", "paused"},
		{"the vacuum starts", "vacuum/start", `{"entity_id":"vacuum.robot_vacuum"}`, "vacuum.robot_vacuum", "cleaning"},
		{"the vacuum pauses", "vacuum/pause", `{"entity_id":"vacuum.robot_vacuum"}`, "vacuum.robot_vacuum", "paused"},
		{"the vacuum goes home", "vacuum/return_to_base", `{"entity_id":"vacuum.robot_vacuum"}`, "vacuum.robot_vacuum", "returning"},
		{"bedtime locks up", "scene/turn_on", `{"entity_id":"scene.bedtime"}`, "lock.back_door", "locked"},
		{"bedtime closes the garage", "scene/turn_on", `{"entity_id":"scene.bedtime"}`, "cover.garage_door", "closed"},
		{"movie night turns the lights off", "scene/turn_on", `{"entity_id":"scene.movie_night"}`, "light.kitchen_ceiling", "off"},
		{"movie night leaves the tree", "scene/turn_on", `{"entity_id":"scene.movie_night"}`, "light.living_tree", "on"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := homeassistant.New(time.Now)
			if got := call(t, h, homeassistant.Token, http.MethodPost, "/api/services/"+tc.path, tc.body).Code; got != http.StatusOK {
				t.Fatalf("answered %d", got)
			}
			if got := state(t, h, tc.id); got != tc.want {
				t.Errorf("%s is %q, want %q", tc.id, got, tc.want)
			}
		})
	}
	t.Run("a service nobody has", func(t *testing.T) {
		t.Parallel()
		h := homeassistant.New(time.Now)
		if got := call(t, h, homeassistant.Token, http.MethodPost, "/api/services/light/explode", `{"entity_id":"light.kitchen_ceiling"}`).Code; got != http.StatusNotFound {
			t.Errorf("answered %d", got)
		}
	})
}

func TestTheAreasAreTheOnesTheSeedHolds(t *testing.T) {
	t.Parallel()
	h := homeassistant.New(time.Now)
	rec := call(t, h, homeassistant.Token, http.MethodPost, "/api/template", `{"template":"{{ area_name('x') }} {{ device_entities('y') }} states.switch states.binary_sensor"}`)
	var said struct {
		Areas     map[string]string `json:"areas"`
		Batteries map[string]string `json:"batteries"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &said); err != nil {
		t.Fatal(err)
	}
	if said.Batteries["vacuum.robot_vacuum"] != "87" {
		t.Errorf("batteries %v", said.Batteries)
	}
	got := said.Areas
	want := house.SampleAreas()
	if len(got) != len(want) || got["light.kitchen_ceiling"] != "Kitchen" || got["media_player.kitchen"] != "Kitchen" ||
		got["switch.kitchen_coffee"] != "Kitchen" || got["binary_sensor.hall_motion"] != "Hall" {
		t.Errorf("areas %v", got)
	}
	if _, has := got["light.porch"]; has {
		t.Error("a light in no area has one")
	}
	if got := call(t, h, homeassistant.Token, http.MethodPost, "/api/template", `{"template":"{{ 1 }}"}`).Code; got != http.StatusBadRequest {
		t.Errorf("another template: %d", got)
	}
}

func TestEachCameraShowsItsOwnDrawnScene(t *testing.T) {
	t.Parallel()
	h := homeassistant.New(time.Now)
	cameras := []string{"camera.front_door", "camera.driveway", "camera.back_yard", "camera.playroom"}
	seen := map[string]string{}
	for _, id := range cameras {
		rec := call(t, h, homeassistant.Token, http.MethodGet, "/api/camera_proxy/"+id, "")
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/jpeg" {
			t.Fatalf("%s: %d %q", id, rec.Code, rec.Header().Get("Content-Type"))
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(rec.Body.Bytes()))
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if cfg.Width < 640 || cfg.Height < 360 || cfg.Width <= cfg.Height {
			t.Errorf("%s: picture is %dx%d, want a normal wide picture", id, cfg.Width, cfg.Height)
		}
		if again := call(t, h, homeassistant.Token, http.MethodGet, "/api/camera_proxy/"+id, ""); !bytes.Equal(again.Body.Bytes(), rec.Body.Bytes()) {
			t.Errorf("%s: two asks gave two pictures", id)
		}
		if other, dup := seen[rec.Body.String()]; dup {
			t.Errorf("%s shows the same scene as %s", id, other)
		}
		seen[rec.Body.String()] = id
	}
}

// The vacuum's map camera is a plain gray square, never a real map.
func TestTheMapCameraIsAGraySquare(t *testing.T) {
	t.Parallel()
	h := homeassistant.New(time.Now)
	rec := call(t, h, homeassistant.Token, http.MethodGet, "/api/camera_proxy/"+house.SampleMapCamera, "")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("%d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	img, err := png.Decode(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() != b.Dy() || img.At(0, 0) != img.At(b.Dx()-1, b.Dy()-1) {
		t.Errorf("a %dx%d picture that is not one gray", b.Dx(), b.Dy())
	}
}

func TestOnlyKnownCamerasHavePictures(t *testing.T) {
	t.Parallel()
	h := homeassistant.New(time.Now)
	for _, tc := range []struct {
		name string
		path string
		want int
	}{
		{"unknown camera", "/api/camera_proxy/camera.nowhere", http.StatusNotFound},
		{"known light is not a camera", "/api/camera_proxy/light.kitchen_ceiling", http.StatusNotFound},
		{"known camera", "/api/camera_proxy/camera.driveway", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := call(t, h, homeassistant.Token, http.MethodGet, tc.path, "").Code; got != tc.want {
				t.Errorf("%s: %d, want %d", tc.path, got, tc.want)
			}
		})
	}
}
