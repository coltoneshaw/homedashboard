package httpapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/kit"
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
	in := wire.SettingsInput{Timezone: kit.Ptr("Europe/London"), ResetWeekday: kit.Ptr(6), DinnerTime: kit.Ptr("17:30"), IdleSeconds: kit.Ptr(120)}
	resp := apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", in)
	apitest.WantStatus(t, resp, http.StatusOK)
	want := wire.Settings{Timezone: "Europe/London", ResetWeekday: 6, DinnerTime: "17:30", IdleSeconds: 120}
	updated := apitest.Decode[wire.Settings](t, resp)
	if q := updated.PhoneQuietHours; q == nil || *q != (wire.PhoneQuietHours{Enabled: true, Start: "22:00", End: "06:00"}) {
		t.Fatalf("a parent reads the quiet hours: %+v", q)
	}
	updated.PhoneQuietHours = nil
	if updated != want {
		t.Fatalf("updated: %+v", updated)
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
	in.Timezone = kit.Ptr("Pacific/Auckland")
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", in), http.StatusOK)
	if list := apitest.Decode[wire.TodoList](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/todos", nil)); list.Date != "2026-12-15" {
		t.Fatalf("today in Auckland is %s, want 2026-12-15", list.Date)
	}
	events()

	valid := wire.SettingsInput{Timezone: kit.Ptr("America/Chicago"), ResetWeekday: kit.Ptr(7), DinnerTime: kit.Ptr("18:00"), IdleSeconds: kit.Ptr(90)}
	bad := map[string]func(*wire.SettingsInput){
		"a zone that does not exist": func(s *wire.SettingsInput) { s.Timezone = kit.Ptr("Mars/Olympus") },
		"the host's own zone":        func(s *wire.SettingsInput) { s.Timezone = kit.Ptr("Local") },
		"no zone":                    func(s *wire.SettingsInput) { s.Timezone = kit.Ptr("") },
		"a path as a zone":           func(s *wire.SettingsInput) { s.Timezone = kit.Ptr("../../etc/passwd") },
		"weekday 0":                  func(s *wire.SettingsInput) { s.ResetWeekday = kit.Ptr(0) },
		"weekday 8":                  func(s *wire.SettingsInput) { s.ResetWeekday = kit.Ptr(8) },
		"dinner at 25:00":            func(s *wire.SettingsInput) { s.DinnerTime = kit.Ptr("25:00") },
		"dinner at 6pm":              func(s *wire.SettingsInput) { s.DinnerTime = kit.Ptr("6pm") },
		"dinner with seconds":        func(s *wire.SettingsInput) { s.DinnerTime = kit.Ptr("18:00:00") },
		"an idle too short":          func(s *wire.SettingsInput) { s.IdleSeconds = kit.Ptr(14) },
		"an idle too long":           func(s *wire.SettingsInput) { s.IdleSeconds = kit.Ptr(3601) },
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
		Timezone: kit.Ptr("America/Chicago"), ResetWeekday: kit.Ptr(7), DinnerTime: kit.Ptr("18:00"), IdleSeconds: kit.Ptr(90),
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
	in.IdleSeconds = kit.Ptr(120)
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

// TestSettingsFieldsOptional sends each field alone: it changes, and the
// rest stay as they were. An empty body changes nothing.
func TestSettingsFieldsOptional(t *testing.T) {
	t.Parallel()
	start := wire.Settings{Timezone: "America/Chicago", ResetWeekday: 7, DinnerTime: "18:00", IdleSeconds: 90}
	tests := []struct {
		name string
		body string
		want wire.Settings
		code int
	}{
		{"empty body", `{}`, start, http.StatusOK},
		{"timezone alone", `{"timezone":"Europe/London"}`, wire.Settings{Timezone: "Europe/London", ResetWeekday: 7, DinnerTime: "18:00", IdleSeconds: 90}, http.StatusOK},
		{"weekday alone", `{"resetWeekday":6}`, wire.Settings{Timezone: "America/Chicago", ResetWeekday: 6, DinnerTime: "18:00", IdleSeconds: 90}, http.StatusOK},
		{"dinner alone", `{"dinnerTime":"17:30"}`, wire.Settings{Timezone: "America/Chicago", ResetWeekday: 7, DinnerTime: "17:30", IdleSeconds: 90}, http.StatusOK},
		{"idle alone", `{"idleSeconds":120}`, wire.Settings{Timezone: "America/Chicago", ResetWeekday: 7, DinnerTime: "18:00", IdleSeconds: 120}, http.StatusOK},
		{"a bad zone alone", `{"timezone":"Mars/Olympus"}`, start, http.StatusUnprocessableEntity},
		{"an empty zone alone", `{"timezone":""}`, start, http.StatusUnprocessableEntity},
		{"a bad weekday alone", `{"resetWeekday":0}`, start, http.StatusUnprocessableEntity},
		{"a bad dinner alone", `{"dinnerTime":"25:00"}`, start, http.StatusUnprocessableEntity},
		{"a bad idle alone", `{"idleSeconds":14}`, start, http.StatusUnprocessableEntity},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			parent := ts.AsParent(t)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", json.RawMessage(tc.body)), tc.code)
			got := apitest.Decode[wire.Settings](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/settings", nil))
			if q := got.PhoneQuietHours; q == nil || *q != (wire.PhoneQuietHours{Enabled: true, Start: "22:00", End: "06:00"}) {
				t.Fatalf("phone quiet hours: %+v, want the usual night", q)
			}
			got.PhoneQuietHours = nil
			if got != tc.want {
				t.Fatalf("settings: %+v, want %+v", got, tc.want)
			}
		})
	}
}

// Two partial saves of different fields at once both stay: a save never puts
// back the old value of a field it did not send.
func TestSettingsPartialSavesDoNotUndoEachOther(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	for round := range 40 {
		idle, weekday := 100+round, round%7+1
		var wg sync.WaitGroup
		for _, in := range []wire.SettingsInput{{IdleSeconds: kit.Ptr(idle)}, {ResetWeekday: kit.Ptr(weekday)}} {
			wg.Go(func() {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/settings", in), http.StatusOK)
			})
		}
		wg.Wait()
		got := apitest.Decode[wire.Settings](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/settings", nil))
		if got.IdleSeconds != idle || got.ResetWeekday != weekday {
			t.Fatalf("round %d: want idle %d and weekday %d, got %+v", round, idle, weekday, got)
		}
	}
}
