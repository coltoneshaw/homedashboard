package calendar_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func googleState(t *testing.T, env *apitest.Env) wire.ConnectionState {
	t.Helper()
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/integrations/states", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, s := range apitest.Decode[wire.ConnectionStateList](t, resp).States {
		if s.Key == calendar.Google {
			return s
		}
	}
	t.Fatal("google calendar is not among the connection states")
	return wire.ConnectionState{}
}

func feedNames(t *testing.T, env *apitest.Env) []string {
	t.Helper()
	resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/calendar/feeds", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	feeds := apitest.Decode[wire.CalendarFeedList](t, resp).Feeds
	out := make([]string, 0, len(feeds))
	for _, f := range feeds {
		out = append(out, f.Name)
	}
	return out
}

func weekEvents(t *testing.T, env *apitest.Env) int {
	t.Helper()
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/calendar/events?from=2026-12-14&to=2026-12-20", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	// Only the calendar's own events: a module's contributions, such as a
	// seeded trip, are real data and stay whichever calendar is connected.
	n := 0
	for _, e := range apitest.Decode[wire.CalendarEventList](t, resp).Events {
		if e.Kind == "event" {
			n++
		}
	}
	return n
}

func TestASeededCalendarIsMarkedSampleUntilARealOneIsConnected(t *testing.T) {
	t.Parallel()
	fake := &fakeGoogle{
		status: http.StatusOK, revoked: map[string]bool{}, access: map[string]string{},
		calendars: map[string]string{"alex": `{"items":[{"id":"alex@example.test","summary":"Alex Real","accessRole":"owner","primary":true}]}`},
		events:    map[string]string{"alex@example.test": dentist},
		changes:   map[string]string{},
	}
	google := httptest.NewServer(fake)
	t.Cleanup(google.Close)
	env := moduletest.New(t,
		apitest.WithOutside("https://www.googleapis.com", google.URL),
		apitest.WithOutside("https://oauth2.googleapis.com", google.URL),
		apitest.WithSecrets(map[string]map[string]string{calendar.Google: {"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret}}))
	env.Seeded(t)

	// Seeded, nobody connected: the sample calendars and their events are
	// served, and the connection says they are sample.
	if s := googleState(t, env); !s.Sample || s.State != "needs_connecting" {
		t.Fatalf("seeded, not connected: %+v", s)
	}
	if got := feedNames(t, env); len(got) < 3 {
		t.Fatalf("sample calendars: %v", got)
	} else {
		for _, n := range got {
			if n == "Alex Real" {
				t.Fatalf("a real calendar among the sample ones: %v", got)
			}
		}
	}
	if weekEvents(t, env) == 0 {
		t.Fatal("the sample events are not served")
	}

	// A real account connects and is read: the sample goes, only real shows.
	apitest.Authorize(t, env.AsParent(t), calendar.Google, "code-alex")
	apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+calendar.Google+"/sync", nil)
	if s := googleState(t, env); s.Sample {
		t.Fatalf("connected, still sample: %+v", s)
	}
	if got := feedNames(t, env); len(got) != 1 || got[0] != "Alex Real" {
		t.Fatalf("after connecting: %v", got)
	}
	if got := weekEvents(t, env); got != 0 {
		t.Fatalf("sample events are still served: %d", got)
	}
}

func TestACalendarThatWasNeverSeededIsNotSample(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	if s := googleState(t, env); s.Sample {
		t.Fatalf("never seeded: %+v", s)
	}
}
