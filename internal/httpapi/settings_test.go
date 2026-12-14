package httpapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func TestSettings(t *testing.T) {
	ts := newTestServer(t)
	parent := ts.asParent(t)
	wall := ts.asDevice(t)
	events := ts.published(t)

	// The wall reads them.
	got := decode[wire.Settings](t, do(t, wall, http.MethodGet, "/api/v1/settings", nil))
	if got != (wire.Settings{Timezone: "America/Chicago", ResetWeekday: 7, DinnerTime: "18:00", IdleSeconds: 90}) {
		t.Fatalf("defaults: %+v", got)
	}

	// A parent changes them.
	in := wire.SettingsInput{Timezone: "Europe/London", ResetWeekday: 6, DinnerTime: "17:30", IdleSeconds: 120}
	resp := do(t, parent, http.MethodPut, "/api/v1/settings", in)
	wantStatus(t, resp, http.StatusOK)
	want := wire.Settings{Timezone: "Europe/London", ResetWeekday: 6, DinnerTime: "17:30", IdleSeconds: 120}
	if got := decode[wire.Settings](t, resp); got != want {
		t.Fatalf("updated: %+v", got)
	}
	if got := decode[wire.Settings](t, do(t, wall, http.MethodGet, "/api/v1/settings", nil)); got != want {
		t.Fatalf("read back: %+v", got)
	}
	// The session carries the zone and the idle time, so it is refetched too.
	if got := events(); !slices.Equal(got, []string{"settings.updated: settings,session"}) {
		t.Fatalf("events: %v", got)
	}
	if s := getSession(t, wall); s.Timezone != "Europe/London" || s.IdleSeconds != 120 {
		t.Fatalf("session after the change: %+v", s)
	}

	// "Today" follows the zone at once: 16:05 UTC on Monday is still Monday
	// in London, and already Tuesday in Auckland.
	in.Timezone = "Pacific/Auckland"
	wantStatus(t, do(t, parent, http.MethodPut, "/api/v1/settings", in), http.StatusOK)
	if list := decode[wire.TodoList](t, do(t, wall, http.MethodGet, "/api/v1/todos", nil)); list.Date != "2026-12-15" {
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
		if resp := do(t, parent, http.MethodPut, "/api/v1/settings", in); resp.StatusCode != http.StatusUnprocessableEntity {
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
