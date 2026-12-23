package calendar_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func addFeed(t *testing.T, env *apitest.Env, ref, name, shows string) int64 {
	t.Helper()
	id, err := store.QueryOne(t.Context(), env.DB, "test feed", store.Value[int64], `
		INSERT INTO calendar_feeds (outside_ref, name, shows, can_write, created_at, updated_at)
		VALUES ($1, $2, $3, false, now(), now()) RETURNING id`, ref, name, shows)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestSoundsSettings(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	family := addFeed(t, env, "family", "Family", "everything")
	school := addFeed(t, env, "school", "School", "busy")
	hidden := addFeed(t, env, "hidden", "Hidden", "hidden")
	events := env.Published(t)
	const path = "/api/v1/calendar/sounds"

	// Nothing set: not muted, no quiet hours, no calendar chimes.
	got := apitest.Decode[wire.Sounds](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, path, nil))
	if got.Muted || got.QuietHours.Enabled || got.QuietNow || len(got.Calendars) != 2 {
		t.Fatalf("defaults: %+v", got)
	}
	for _, c := range got.Calendars {
		if c.Chime || c.MinutesBefore != 5 {
			t.Errorf("default for %s: %+v", c.Name, c)
		}
	}

	in := wire.SoundsInput{
		QuietHours: wire.SoundsQuietHours{Enabled: true, Start: "21:00", End: "07:00"},
		Calendars: []wire.SoundsFeedInput{
			{FeedID: family, Chime: true, MinutesBefore: 10},
			{FeedID: school, Chime: false, MinutesBefore: 5},
			{FeedID: 9999, Chime: true, MinutesBefore: 5},
		},
	}
	// Who may not write: the wall, a child, nobody.
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodPut, path, in), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, env.AsPerson(t, env.Person(t, "Wren").ID), http.MethodPut, path, in), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodPut, path, in), http.StatusUnauthorized)
	if got = apitest.Decode[wire.Sounds](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, path, nil)); got.QuietHours.Enabled {
		t.Fatal("a refused write changed the settings")
	}

	// A parent writes; the unknown feed is dropped, the hidden one is not listed.
	put := apitest.Decode[wire.Sounds](t, apitest.Do(t, env.AsParent(t), http.MethodPut, path, in))
	got = apitest.Decode[wire.Sounds](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, path, nil))
	for _, s := range []wire.Sounds{put, got} {
		if len(s.Calendars) != 2 || s.Calendars[0].FeedID != family || !s.Calendars[0].Chime || s.Calendars[0].MinutesBefore != 10 ||
			s.Calendars[1].FeedID != school || s.Calendars[1].Chime {
			t.Fatalf("after the write: %+v", s)
		}
		for _, c := range s.Calendars {
			if c.FeedID == hidden {
				t.Fatal("a hidden calendar is listed")
			}
		}
	}
	if !contains(events(), "calendar.sounds_changed: calendar") {
		t.Errorf("published: %v", events())
	}

	// Quiet hours by the household's clock.
	settings, err := env.DB.SettingsGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	local := env.Clock.Now().In(settings.Location())
	midnight := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, settings.Location())
	for _, tc := range []struct {
		at   time.Duration
		want bool
	}{{12 * time.Hour, false}, {22 * time.Hour, true}, {24*time.Hour + 3*time.Hour, true}, {24*time.Hour + 8*time.Hour, false}} {
		env.Clock.Advance(midnight.Add(tc.at).Sub(env.Clock.Now()))
		if q := apitest.Decode[wire.Sounds](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, path, nil)).QuietNow; q != tc.want {
			t.Errorf("quietNow at %v after midnight: %v, want %v", tc.at, q, tc.want)
		}
	}

	// Bad input.
	bad := in
	bad.QuietHours.Start = "9pm"
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, path, bad), http.StatusUnprocessableEntity)
	for _, minutes := range []int{4, 6, 7, 9, 11} {
		bad = in
		bad.Calendars = []wire.SoundsFeedInput{{FeedID: family, Chime: true, MinutesBefore: minutes}}
		apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, path, bad), http.StatusUnprocessableEntity)
	}
	bad = in
	bad.Calendars = make([]wire.SoundsFeedInput, 51)
	for i := range bad.Calendars {
		bad.Calendars[i] = wire.SoundsFeedInput{FeedID: family, MinutesBefore: 5}
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, path, bad), http.StatusUnprocessableEntity)
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
