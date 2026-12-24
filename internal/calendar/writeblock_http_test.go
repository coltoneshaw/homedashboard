package calendar_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What the wall says about writing to a calendar, and what the write route
// does, come from one rule: the feed's canWrite and writeBlock, the event's
// isEditable, the add answer and the list of parents who are not connected
// all agree for each way a parent can have connected.
func TestWhatCanBeWrittenAgrees(t *testing.T) {
	t.Parallel()
	const listOnly = "https://www.googleapis.com/auth/calendar.calendarlist.readonly"
	tests := []struct {
		name      string
		scope     string // what Google granted; everything when empty
		role      string // Google's role on the family calendar
		shows     string
		isHealth  bool
		forget    bool // the parent disconnects afterwards
		block     string
		refusal   string
		notReason string // what the not-connected list says about Alex
	}{
		{name: "a writer who allowed everything", role: "writer", shows: "everything"},
		{name: "an owner", role: "owner", shows: "everything"},
		{
			name: "a reader", role: "reader", shows: "everything", block: "readOnlyCalendar",
			refusal: "That calendar can only be read.",
		},
		{
			name: "a grant without events", scope: listOnly, role: "writer", shows: "everything", block: "readOnlyGrant",
			refusal:   "Google Calendar was connected to read only. Connect it again under Admin, Integrations, and allow changes to events.",
			notReason: "readOnly",
		},
		{name: "the broader calendar scope", scope: "https://www.googleapis.com/auth/calendar", role: "writer", shows: "everything"},
		{
			name: "calendar readonly", scope: "https://www.googleapis.com/auth/calendar.readonly", role: "writer", shows: "everything",
			block:     "readOnlyGrant",
			refusal:   "Google Calendar was connected to read only. Connect it again under Admin, Integrations, and allow changes to events.",
			notReason: "readOnly",
		},
		{
			name: "events readonly", scope: "https://www.googleapis.com/auth/calendar.events.readonly", role: "writer", shows: "everything",
			block:     "readOnlyGrant",
			refusal:   "Google Calendar was connected to read only. Connect it again under Admin, Integrations, and allow changes to events.",
			notReason: "readOnly",
		},
		{
			name: "a calendar that shows its times", role: "writer", shows: "busy", block: "notShown",
			refusal: "That calendar is not shown on the wall, so nothing is written to it.",
		},
		{
			name: "a private calendar", role: "writer", shows: "everything", isHealth: true, block: "private",
			refusal: "That calendar is kept private on the wall, so nothing is written to it.",
		},
		{
			name: "nobody connected", role: "writer", shows: "everything", forget: true, block: "notConnected",
			refusal: "Nobody is connected to that calendar. Connect it under Admin, Integrations.", notReason: "never",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeGoogle{
				status: http.StatusOK, revoked: map[string]bool{}, access: map[string]string{}, scope: tt.scope,
				calendars: map[string]string{
					"alex": `{"items":[{"id":"family@group.example.test","summary":"Family","accessRole":"` + tt.role + `"}]}`,
				},
				events:  map[string]string{"family@group.example.test": soccer},
				changes: map[string]string{},
			}
			google := httptest.NewServer(fake)
			t.Cleanup(google.Close)
			env := moduletest.New(t,
				apitest.WithOutside("https://www.googleapis.com", google.URL),
				apitest.WithOutside("https://oauth2.googleapis.com", google.URL),
				apitest.WithSecrets(map[string]map[string]string{
					calendar.Google: {"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret},
				}))
			alex := env.Person(t, "Alex").ID
			apitest.Authorize(t, env.AsParent(t), calendar.Google, "code-alex")
			feedsNow := func() wire.CalendarFeed {
				t.Helper()
				list := apitest.Decode[wire.CalendarFeedList](t,
					apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/calendar/feeds", nil))
				if len(list.Feeds) != 1 {
					t.Fatalf("feeds: %+v", list.Feeds)
				}
				return list.Feeds[0]
			}
			id := feedsNow().ID
			health := tt.isHealth
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", id),
				wire.CalendarFeedInput{Shows: tt.shows, IsHealth: &health}), http.StatusOK)
			week := func() wire.CalendarEventList {
				t.Helper()
				return apitest.Decode[wire.CalendarEventList](t, apitest.Do(t, env.AsParent(t), http.MethodGet,
					"/api/v1/calendar/events?from=2026-12-14&to=2026-12-27", nil))
			}
			// The event is read before anyone disconnects.
			editable := false
			for _, e := range week().Events {
				if e.Title == "Soccer practice" {
					editable = e.IsEditable
				}
			}
			if tt.forget {
				apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete,
					fmt.Sprintf("/api/v1/integrations/google_calendar/accounts/%d", alex), nil), http.StatusOK)
			}
			feed := feedsNow()
			want := tt.block == ""
			if feed.CanWrite != want || feed.WriteBlock != tt.block {
				t.Fatalf("the feed says canWrite %v, writeBlock %q; want %v, %q", feed.CanWrite, feed.WriteBlock, want, tt.block)
			}
			if tt.shows == "everything" && !tt.isHealth && !tt.forget && editable != want {
				t.Fatalf("the event's isEditable is %v, want %v", editable, want)
			}
			if tt.shows != "everything" || tt.isHealth {
				if editable {
					t.Fatal("an event of a calendar that is not shown in full is editable")
				}
			}
			resp := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/calendar/events", wire.CalendarEventInput{
				FeedID: id, Title: "Picnic", Start: apitest.Now, End: apitest.Now.Add(3600e9),
			})
			if want {
				apitest.WantStatus(t, resp, http.StatusOK)
			} else if got := apitest.WantProblem(t, resp, http.StatusConflict); got != tt.refusal {
				t.Fatalf("add refused with %q, want %q", got, tt.refusal)
			}
			if !want && fake.wrote {
				t.Fatalf("a refused add reached Google: %v", fake.writes)
			}
			var reason string
			for _, n := range week().NotConnected {
				if n.PersonID == alex {
					reason = n.Reason
				}
			}
			if reason != tt.notReason {
				t.Fatalf("the not-connected list says %q about Alex, want %q", reason, tt.notReason)
			}
			// Only a parent is told readOnly. A kid by PIN, a kid by face and the
			// bare wall are sent what they were before: that parent is not listed.
			var kid int64
			for _, p := range env.People(t) {
				if p.Role == auth.RoleKid {
					kid = p.ID
					break
				}
			}
			face := env.AsDevice(t)
			apitest.WantStatus(t, apitest.Do(t, face, http.MethodPost, "/api/v1/session/face",
				wire.StartFaceSession{PersonID: kid}), http.StatusOK)
			readers := map[string]*apitest.Client{"kid by PIN": env.AsPerson(t, kid), "kid by face": face, "bare wall": env.AsDevice(t)}
			for who, c := range readers {
				list := apitest.Decode[wire.CalendarEventList](t, apitest.Do(t, c, http.MethodGet,
					"/api/v1/calendar/events?from=2026-12-14&to=2026-12-27", nil))
				for _, n := range list.NotConnected {
					if n.PersonID == alex && (n.Reason == "readOnly" || tt.notReason == "readOnly") {
						t.Fatalf("%s is told %q about Alex", who, n.Reason)
					}
				}
			}
		})
	}
}
