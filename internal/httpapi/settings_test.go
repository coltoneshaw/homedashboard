package httpapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestSettings(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	wall := ts.AsDevice(t)
	events := ts.Published(t)

	// The wall reads them.
	got := apitest.Decode[wire.Settings](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/settings", nil))
	if got != (wire.Settings{Timezone: "America/Chicago", ResetWeekday: 7, DinnerTime: "18:00", IdleSeconds: 90}) {
		t.Fatalf("defaults: %+v", got)
	}

	// A parent changes them.
	in := wire.SettingsInput{Timezone: "Europe/London", ResetWeekday: 6, DinnerTime: "17:30", IdleSeconds: 120}
	resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", in)
	apitest.WantStatus(t, resp, http.StatusOK)
	want := wire.Settings{Timezone: "Europe/London", ResetWeekday: 6, DinnerTime: "17:30", IdleSeconds: 120}
	if got := apitest.Decode[wire.Settings](t, resp); got != want {
		t.Fatalf("updated: %+v", got)
	}
	if got := apitest.Decode[wire.Settings](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/settings", nil)); got != want {
		t.Fatalf("read back: %+v", got)
	}
	// The session carries the zone and the idle time, so it is refetched too.
	if got := events(); !slices.Equal(got, []string{"settings.updated: settings,session,basics,today,calendar,chores,stars,meals,goals,todos,me,themes"}) {
		t.Fatalf("events: %v", got)
	}
	if s := getSession(t, wall); s.Timezone != "Europe/London" || s.IdleSeconds != 120 {
		t.Fatalf("session after the change: %+v", s)
	}

	// "Today" follows the zone at once: 16:05 UTC on Monday is still Monday
	// in London, and already Tuesday in Auckland.
	in.Timezone = "Pacific/Auckland"
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", in), http.StatusOK)
	if list := apitest.Decode[wire.TodoList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/todos", nil)); list.Date != "2026-12-15" {
		t.Fatalf("today in Auckland is %s, want 2026-12-15", list.Date)
	}
	events()

	valid := wire.SettingsInput{Timezone: "America/Chicago", ResetWeekday: 7, DinnerTime: "18:00", IdleSeconds: 90}
	bad := map[string]func(*wire.SettingsInput){
		"a zone that does not exist": func(s *wire.SettingsInput) { s.Timezone = "Mars/Olympus" },
		"the host's own zone":        func(s *wire.SettingsInput) { s.Timezone = "Local" },
		"no zone":                    func(s *wire.SettingsInput) { s.Timezone = "" },
		"a path as a zone":           func(s *wire.SettingsInput) { s.Timezone = "../../etc/passwd" },
		"weekday 0":                  func(s *wire.SettingsInput) { s.ResetWeekday = 0 },
		"weekday 8":                  func(s *wire.SettingsInput) { s.ResetWeekday = 8 },
		"dinner at 25:00":            func(s *wire.SettingsInput) { s.DinnerTime = "25:00" },
		"dinner at 6pm":              func(s *wire.SettingsInput) { s.DinnerTime = "6pm" },
		"dinner with seconds":        func(s *wire.SettingsInput) { s.DinnerTime = "18:00:00" },
		"an idle too short":          func(s *wire.SettingsInput) { s.IdleSeconds = 14 },
		"an idle too long":           func(s *wire.SettingsInput) { s.IdleSeconds = 3601 },
	}
	for name, mutate := range bad {
		in := valid
		mutate(&in)
		if resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", in); resp.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, want 422", name, resp.StatusCode)
		}
	}
	if got := events(); len(got) != 0 {
		t.Fatalf("refused writes published %v", got)
	}
	if st, _ := ts.DB.SettingsGet(t.Context()); st.Timezone != "Pacific/Auckland" || !st.UpdatedAt.Equal(testNow) {
		t.Fatalf("stored settings after the refusals: %+v", st)
	}
}

func TestSettingsPlace(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	wall := ts.AsDevice(t)

	lat, lon := 40.0, -90.0
	in := wire.SettingsInput{
		Timezone: "America/Chicago", ResetWeekday: 7, DinnerTime: "18:00", IdleSeconds: 90,
		Latitude: &lat, Longitude: &lon,
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", in), http.StatusOK)

	// A parent reads the place back; a wall is only told one is set.
	got := apitest.Decode[wire.Settings](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/settings", nil))
	if !got.PlaceSet || got.Latitude == nil || *got.Latitude != 40 || *got.Longitude != -90 {
		t.Fatalf("parent read: %+v", got)
	}
	got = apitest.Decode[wire.Settings](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/settings", nil))
	if !got.PlaceSet || got.Latitude != nil || got.Longitude != nil {
		t.Fatalf("wall read must not carry the coordinates: %+v", got)
	}

	// A save that leaves the place out keeps it.
	in.Latitude, in.Longitude = nil, nil
	in.IdleSeconds = 120
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", in), http.StatusOK)
	got = apitest.Decode[wire.Settings](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/settings", nil))
	if !got.PlaceSet || got.IdleSeconds != 120 || *got.Latitude != 40 {
		t.Fatalf("place lost by a save that left it out: %+v", got)
	}

	// Clearing is asked for, and cannot come with a place.
	in.ClearPlace, in.Latitude, in.Longitude = true, &lat, &lon
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", in), http.StatusUnprocessableEntity)
	in.Latitude, in.Longitude = nil, nil
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", in), http.StatusOK)
	got = apitest.Decode[wire.Settings](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/settings", nil))
	if got.PlaceSet || got.Latitude != nil {
		t.Fatalf("place not cleared: %+v", got)
	}
}
