package chores_test

import (
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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

// tripSeenIn says where a reader finds the trip: the calendar and each of
// Today's reads.
func tripSeenIn(t *testing.T, w *world, c *apitest.Client) map[string]bool {
	t.Helper()
	read := func(path string) *http.Response {
		resp := apitest.Do(t, c, http.MethodGet, path, nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return resp
	}
	out := map[string]bool{"calendar": false, "day": false, "tomorrow": false}
	for _, e := range apitest.Decode[wire.CalendarEventList](t, read("/api/v1/calendar/events?from=2026-12-14&to=2026-12-20")).Events {
		if e.Kind == "travel" {
			out["calendar"] = true
		}
	}
	for _, it := range apitest.Decode[wire.PersonDay](t, read("/api/v1/today/day?personId="+strconv.FormatInt(w.fiID, 10))).Items {
		if it.Title == "Lake house" {
			out["day"] = true
		}
	}
	for _, it := range apitest.Decode[wire.TomorrowPlan](t, read("/api/v1/today/tomorrow")).Items {
		if it.Title == "Lake house" {
			out["tomorrow"] = true
		}
	}
	// A trip is all day, so it never makes anyone leave early.
	if n := len(apitest.Decode[wire.LeaveTimes](t, read("/api/v1/today/leave-times")).LeaveTimes); n != 0 {
		t.Fatalf("a trip made %d leave times", n)
	}
	return out
}

// The calendar follows the rule for chores.trips, and Today draws what the
// calendar gives the reader: its day and tomorrow's plan show the trip to
// exactly those the calendar shows it to. A reader the rule keeps out sees it
// nowhere. A trip is all day, so it never makes a leave time.
func TestTripsInTodayFollowTheSameRule(t *testing.T) {
	t.Parallel()
	rules := []struct {
		name string
		rule *wire.VisibilityInput
		// who sees trips under it: parent, Fi, Wren, the wall, a token.
		parent, fi, wren, wall, token bool
	}{
		{"no rule", nil, true, true, true, true, false},
		{"hidden from all but the parents", &wire.VisibilityInput{Audience: "parents"}, true, false, false, false, false},
		{"named to Fi only", &wire.VisibilityInput{Audience: "people"}, true, true, false, false, false},
	}
	for _, r := range rules {
		readers := []struct {
			name   string
			client func(w *world, t *testing.T) *apitest.Client
			sees   bool
		}{
			{"a parent", func(w *world, _ *testing.T) *apitest.Client { return w.parent }, r.parent},
			{"Fi", func(w *world, _ *testing.T) *apitest.Client { return w.fi }, r.fi},
			{"Wren", func(w *world, _ *testing.T) *apitest.Client { return w.wren }, r.wren},
			{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }, r.wall},
			{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, r.token},
			{"a write token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") }, r.token},
			{"an admin token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "admin") }, r.token},
		}
		for _, rd := range readers {
			t.Run(r.name+", read by "+rd.name, func(t *testing.T) {
				t.Parallel()
				w := newWorld(t)
				w.trip(t, wire.ChoreTripInput{FirstDay: "2026-12-14", LastDay: "2026-12-15", Title: "Lake house"}, http.StatusCreated)
				if r.rule != nil {
					in := *r.rule
					if in.Audience == "people" {
						in.PersonIDs = []int64{w.fiID}
					}
					apitest.WantStatus(t, apitest.Do(t, w.parent, http.MethodPut, "/api/v1/visibility/chores.trips", in), http.StatusOK)
				}
				for where, seen := range tripSeenIn(t, w, rd.client(w, t)) {
					want := rd.sees
					if seen != want {
						t.Errorf("%s: sees the trip = %v, want %v", where, seen, want)
					}
				}
			})
		}
	}
}

// A trip is not an event that can be fetched by id: its id is not a number,
// so no reader is served one, whatever they may see.
func TestATripCannotBeFetchedByItsId(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	trip := w.trip(t, wire.ChoreTripInput{FirstDay: "2026-12-14", LastDay: "2026-12-15", Title: "Lake house"}, http.StatusCreated)
	path := "/api/v1/calendar/events/trip-" + strconv.FormatInt(trip.ID, 10)
	readers := map[string]*apitest.Client{
		"a parent": w.parent, "Fi": w.fi, "the bare wall": w.env.AsDevice(t),
		"a read token": w.env.AsService(t, "read"), "a write token": w.env.AsService(t, "write"), "an admin token": w.env.AsService(t, "admin"),
	}
	for name, c := range readers {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resp := apitest.Do(t, c, http.MethodGet, path, nil)
			apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
			if body, _ := io.ReadAll(resp.Body); strings.Contains(string(body), "Lake house") {
				t.Fatalf("the answer names the trip: %s", body)
			}
		})
	}
}

// A trip opens the trips page, for a reader who may open it: a parent by
// default, the family and the wall once a parent shows them the page.
func TestATripOpensTheTripsPageForWhoMayOpenIt(t *testing.T) {
	t.Parallel()
	readers := []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		// byDefault, and once a parent shows the page to everyone.
		byDefault, shown string
	}{
		{"a parent", func(w *world, _ *testing.T) *apitest.Client { return w.parent }, "/chores/travel", "/chores/travel"},
		{"a kid", func(w *world, _ *testing.T) *apitest.Client { return w.fi }, "", "/chores/travel"},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }, "", "/chores/travel"},
	}
	page := func(t *testing.T, c *apitest.Client) string {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/calendar/events?from=2026-12-20&to=2026-12-31", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, e := range apitest.Decode[wire.CalendarEventList](t, resp).Events {
			if e.Kind == "travel" {
				return e.Page
			}
		}
		t.Fatal("no trip")
		return ""
	}
	for _, r := range readers {
		for _, shown := range []bool{false, true} {
			t.Run(r.name+" shown "+strconv.FormatBool(shown), func(t *testing.T) {
				t.Parallel()
				w := newWorld(t)
				w.trip(t, wire.ChoreTripInput{FirstDay: "2026-12-26", LastDay: "2026-12-26", Title: "Lake house"}, http.StatusCreated)
				want := r.byDefault
				if shown {
					rule := apitest.Do(t, w.parent, http.MethodPut, "/api/v1/visibility/chores.page.travel", wire.VisibilityInput{Audience: "everyone"})
					apitest.WantStatus(t, rule, http.StatusOK)
					want = r.shown
				}
				if got := page(t, r.client(w, t)); got != want {
					t.Fatalf("page %q, want %q", got, want)
				}
			})
		}
	}
}
