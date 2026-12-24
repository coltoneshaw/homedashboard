package calendar_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What a parent may not do to a calendar or an event that is not there, and
// what a request that is not whole is told, none of it reaching Google.
func TestCalendarWritesRefuse(t *testing.T) {
	t.Parallel()
	start := apitest.Now
	cases := []struct {
		name     string
		method   string
		path     string
		body     any
		status   int
		sentence string
	}{
		{
			"an event with no calendar named", http.MethodPost, "/api/v1/calendar/events",
			wire.CalendarEventInput{Title: "Picnic", Start: start, End: start.Add(3600e9)},
			http.StatusUnprocessableEntity, "Say which calendar to add it to.",
		},
		{
			"an event on a calendar that is not there", http.MethodPost, "/api/v1/calendar/events",
			wire.CalendarEventInput{FeedID: 99999, Title: "Picnic", Start: start, End: start.Add(3600e9)},
			http.StatusConflict, "There is no such calendar.",
		},
		{
			"an event with no title", http.MethodPost, "/api/v1/calendar/events",
			wire.CalendarEventInput{FeedID: 1, Start: start, End: start.Add(3600e9)},
			http.StatusUnprocessableEntity, "validation failed",
		},
		{
			"changing an event that is not there", http.MethodPut, "/api/v1/calendar/events/99999",
			wire.CalendarEventInput{FeedID: 1, Title: "Picnic", Start: start, End: start.Add(3600e9)},
			http.StatusNotFound, "Not found",
		},
		{"removing an event that is not there", http.MethodDelete, "/api/v1/calendar/events/99999", nil, http.StatusNotFound, "Not found"},
		{
			"a calendar that is not there", http.MethodPut, "/api/v1/calendar/feeds/99999",
			wire.CalendarFeedInput{Shows: "busy"},
			http.StatusNotFound, "Not found",
		},
		{
			"a calendar shown in a way there is not", http.MethodPut, "/api/v1/calendar/feeds/99999",
			wire.CalendarFeedInput{Shows: "loud"},
			http.StatusUnprocessableEntity, "validation failed",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			resp := apitest.Do(t, env.AsParent(t), tc.method, tc.path, tc.body)
			if got := apitest.WantProblem(t, resp, tc.status); got != tc.sentence {
				t.Errorf("said %q, want %q", got, tc.sentence)
			}
		})
	}
}

// A child signed in as themselves may not add, change or remove an event:
// each is a parent's write, refused before the event is looked for.
func TestCalendarWritesNeedAParent(t *testing.T) {
	t.Parallel()
	start := apitest.Now
	event := wire.CalendarEventInput{FeedID: 1, Title: "Picnic", Start: start, End: start.Add(3600e9)}
	for _, tc := range []struct {
		name, method, path string
		body               any
	}{
		{"adding an event", http.MethodPost, "/api/v1/calendar/events", event},
		{"changing an event", http.MethodPut, "/api/v1/calendar/events/1", event},
		{"removing an event", http.MethodDelete, "/api/v1/calendar/events/1", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := moduletest.New(t)
			resp := apitest.Do(t, env.AsPerson(t, env.Person(t, "Fi").ID), tc.method, tc.path, tc.body)
			if got := apitest.WantProblem(t, resp, http.StatusForbidden); got != "This needs a parent." {
				t.Errorf("said %q, want %q", got, "This needs a parent.")
			}
		})
	}
}
