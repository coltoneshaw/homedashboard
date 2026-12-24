package today_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A calendar given to one kid is that kid's and the parents': Today's day,
// leave times and tomorrow's plan, and the event fetched by its id, are the
// same for every reader. A sibling, the bare wall and a token are sent none
// of it.
func TestACalendarGivenToOneKidIsReadByThemAndTheParentsOnly(t *testing.T) {
	t.Parallel()
	readers := []struct {
		name   string
		client func(w *dayWorld, fi, wren int64, t *testing.T) *apitest.Client
		sees   bool
	}{
		{"a parent", func(w *dayWorld, _, _ int64, t *testing.T) *apitest.Client { return w.env.AsParent(t) }, true},
		{"the kid it is given to", func(w *dayWorld, fi, _ int64, t *testing.T) *apitest.Client { return w.env.AsPerson(t, fi) }, true},
		{"a sibling", func(w *dayWorld, _, wren int64, t *testing.T) *apitest.Client { return w.env.AsPerson(t, wren) }, false},
		{"the bare wall", func(w *dayWorld, _, _ int64, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }, false},
		{"a read token", func(w *dayWorld, _, _ int64, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, false},
		{"a write token", func(w *dayWorld, _, _ int64, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") }, false},
	}
	for _, rd := range readers {
		t.Run(rd.name, func(t *testing.T) {
			t.Parallel()
			w := newDayWorld(t, "America/Chicago", 2026, time.June, 10, 7)
			var fi, wren int64
			for _, p := range w.people {
				switch {
				case p.Role == "kid" && fi == 0:
					fi = p.ID
				case p.Role == "kid":
					wren = p.ID
				}
			}
			w.event(t, "Fi's calendar", "everything", &fi, "Violin", w.today.At(w.loc, 8, 0), w.today.At(w.loc, 9, 0), false)
			w.event(t, "Fi's other calendar", "everything", &fi, "Recital", w.today.AddDays(1).At(w.loc, 8, 0), w.today.AddDays(1).At(w.loc, 9, 0), false)
			for _, name := range []string{"Fi's calendar", "Fi's other calendar"} {
				id, err := store.QueryOne(t.Context(), w.env.DB, "feed", store.Value[int64], `SELECT id FROM calendar_feeds WHERE name = $1`, name)
				if err != nil {
					t.Fatal(err)
				}
				apitest.WantStatus(t, apitest.Do(t, w.env.AsParent(t), http.MethodPut, "/api/v1/visibility/calendar.feed."+strconv.FormatInt(id, 10),
					wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fi}}), http.StatusOK)
			}
			// The entry's id, as a parent lists it.
			resp := apitest.Do(t, w.env.AsParent(t), http.MethodGet, "/api/v1/calendar/events?from=2026-06-10&to=2026-06-11", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			var entry int64
			for _, e := range apitest.Decode[wire.CalendarEventList](t, resp).Events {
				if e.Title == "Violin" {
					entry = e.EntryID
				}
			}
			if entry == 0 {
				t.Fatal("a parent does not list the event")
			}

			c := rd.client(w, fi, wren, t)
			get := func(path string) *http.Response {
				r := apitest.Do(t, c, http.MethodGet, path, nil)
				t.Cleanup(func() { _ = r.Body.Close() })
				return r
			}
			day := apitest.Decode[wire.PersonDay](t, okResp(t, get("/api/v1/today/day?personId="+strconv.FormatInt(fi, 10))))
			if got := len(day.Items) > 0; got != rd.sees {
				t.Errorf("day: sent %v = %v, want %v", titles(day.Items), got, rd.sees)
			}
			leave := apitest.Decode[wire.LeaveTimes](t, okResp(t, get("/api/v1/today/leave-times")))
			if got := len(leave.LeaveTimes) > 0 && leave.LeaveTimes[0].PersonID == fi; got != rd.sees {
				t.Errorf("leave times: %+v, want seen %v", leave.LeaveTimes, rd.sees)
			}
			plan := apitest.Decode[wire.TomorrowPlan](t, okResp(t, get("/api/v1/today/tomorrow")))
			if got := len(plan.Items) > 0; got != rd.sees {
				t.Errorf("tomorrow: %+v, want seen %v", plan.Items, rd.sees)
			}
			byID := get("/api/v1/calendar/events/" + strconv.FormatInt(entry, 10))
			if rd.sees && byID.StatusCode != http.StatusOK || !rd.sees && byID.StatusCode != http.StatusNotFound {
				t.Errorf("the event by its id answered %d, want seen %v", byID.StatusCode, rd.sees)
			}
		})
	}
}

func okResp(t *testing.T, r *http.Response) *http.Response {
	t.Helper()
	apitest.WantStatus(t, r, http.StatusOK)
	return r
}
