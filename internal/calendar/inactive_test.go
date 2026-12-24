package calendar_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A person who has left the family is named by no read: their calendar's
// events go out with nobody's id, to every reader.
func TestAnInactivePersonIsNotNamedOnTheCalendar(t *testing.T) {
	t.Parallel()
	for _, reader := range []string{"parent", "admin token", "Wren", "bare wall", "locked wall", "read token", "write token"} {
		t.Run(reader, func(t *testing.T) {
			t.Parallel()
			w := newLeaveWorld(t, leaveNow)
			fi := w.env.Person(t, "Fi").ID
			f := w.feed(t, "Fi's", "everything", fi, false)
			id := w.event(t, f, "swim", "Swim class", "Pool", leaveNow.Add(2*time.Hour), false)
			w.exec(t, `UPDATE people SET active = FALSE WHERE id = $1`, fi)
			c := w.as(t, reader)
			named := func(e wire.CalendarEvent) bool {
				for _, s := range e.Sources {
					if s.PersonID != 0 {
						return true
					}
				}
				return len(e.PersonIDs) > 0 || e.IsFamily
			}
			resp := apitest.Do(t, c, http.MethodGet, "/api/v1/calendar/events?from=2026-12-15&to=2026-12-15", nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			list := apitest.Decode[wire.CalendarEventList](t, resp).Events
			if len(list) != 1 || named(list[0]) {
				t.Fatalf("the list: %+v", list)
			}
			resp = apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/calendar/events/%d", id), nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := apitest.Decode[wire.CalendarEventDetail](t, resp); named(got.Event) {
				t.Fatalf("the details: %+v", got.Event)
			}
		})
	}
}

// A calendar is given only to someone in the family.
func TestACalendarIsGivenOnlyToSomeoneActive(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		person func(t *testing.T, w *leaveWorld) int64
	}{
		{"a person who has left", func(t *testing.T, w *leaveWorld) int64 { return w.env.Person(t, "Fi").ID }},
		{"a person who is not there", func(*testing.T, *leaveWorld) int64 { return 99999 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newLeaveWorld(t, leaveNow)
			f := w.feed(t, "Family", "everything", 0, false)
			w.exec(t, `UPDATE people SET active = FALSE WHERE id = $1`, w.env.Person(t, "Fi").ID)
			who := tc.person(t, w)
			resp := apitest.Do(t, w.env.AsParent(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", f),
				wire.CalendarFeedInput{Shows: "everything", PersonID: &who})
			if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "There is no such person." {
				t.Fatalf("refused with %q", got)
			}
		})
	}
}
