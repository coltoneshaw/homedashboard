package chores_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A trip for the family is one entry for the household, and a trip for a
// person is one for them.
func TestTravelSaysAFamilyTripAsTheHousehold(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.trip(t, away(w.fiID, "2026-12-16", "2026-12-18"), http.StatusCreated)
	w.trip(t, wire.ChoreTripInput{FirstDay: "2026-12-26", LastDay: "2026-12-27"}, http.StatusCreated)
	got, err := w.env.Src.Chores.Travel(t.Context(), dates.MustParse("2026-12-14"), dates.MustParse("2026-12-31"))
	if err != nil {
		t.Fatal(err)
	}
	want := []home.Travel{
		{PersonID: w.fiID, From: dates.MustParse("2026-12-16"), To: dates.MustParse("2026-12-18")},
		{PersonID: 0, From: dates.MustParse("2026-12-26"), To: dates.MustParse("2026-12-27")},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("travel = %+v, want %+v", got, want)
	}
	tests := []struct {
		name   string
		travel home.Travel
		person int64
		day    string
		want   bool
	}{
		{"the person on a day of their trip", got[0], w.fiID, "2026-12-17", true},
		{"the person the day after", got[0], w.fiID, "2026-12-19", false},
		{"somebody else on a day of it", got[0], w.wrenID, "2026-12-17", false},
		{"anyone on a day of the household's trip", got[1], w.wrenID, "2026-12-27", true},
		{"anyone the day after it", got[1], w.fiID, "2026-12-28", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.travel.Includes(tc.person, dates.MustParse(tc.day)); got != tc.want {
				t.Fatalf("Includes = %v, want %v", got, tc.want)
			}
		})
	}
}

// Trips on the calendar say when the house is empty: a service token is never
// told of them, and a parent can keep them from the family and the wall.
func TestTripsOnTheCalendarFollowWhoMaySeeThem(t *testing.T) {
	t.Parallel()
	hide := func(w *world, thing string) {
		rule := apitest.Do(t, w.parent, http.MethodPut, "/api/v1/visibility/"+url.PathEscape(thing), wire.VisibilityInput{Audience: "parents"})
		apitest.WantStatus(t, rule, http.StatusOK)
	}
	readers := []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		// byDefault, and once a parent hides the trips.
		byDefault, hidden bool
	}{
		{"a parent", func(w *world, _ *testing.T) *apitest.Client { return w.parent }, true, true},
		{"a kid", func(w *world, _ *testing.T) *apitest.Client { return w.fi }, true, false},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }, true, false},
		{"a kid-locked wall", func(w *world, t *testing.T) *apitest.Client { return w.lockedWith(t, 0) }, true, false},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, false, false},
		{"a write token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") }, false, false},
		{"an admin token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "admin") }, false, false},
	}
	hides := []struct{ name, thing string }{
		{"the trips", "chores.trips"},
		{"the Chores page they sit under", "chores.page"},
	}
	for _, r := range readers {
		t.Run(r.name+" by default", func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			w.trip(t, wire.ChoreTripInput{FirstDay: "2026-12-26", LastDay: "2026-12-26", Title: "Lake house"}, http.StatusCreated)
			if got := tripsSeen(t, r.client(w, t)); got != r.byDefault {
				t.Fatalf("sees the trip = %v, want %v", got, r.byDefault)
			}
		})
		for _, h := range hides {
			t.Run(r.name+" once a parent hides "+h.name, func(t *testing.T) {
				t.Parallel()
				w := newWorld(t)
				w.trip(t, wire.ChoreTripInput{FirstDay: "2026-12-26", LastDay: "2026-12-26", Title: "Lake house"}, http.StatusCreated)
				hide(w, h.thing)
				if got := tripsSeen(t, r.client(w, t)); got != r.hidden {
					t.Fatalf("sees the trip = %v, want %v", got, r.hidden)
				}
			})
		}
	}
}

func tripsSeen(t *testing.T, c *apitest.Client) bool {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/calendar/events?from=2026-12-20&to=2026-12-31", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, e := range apitest.Decode[wire.CalendarEventList](t, resp).Events {
		if e.Kind == "travel" {
			return true
		}
	}
	return false
}
