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

// A kid at the wall is themselves once their face is tapped: a calendar a
// parent gave to that kid alone is not on the bare wall, and is there for
// the kid after the tap. The calendar comes from the same Google this
// package's other tests run.
func TestAKidSignedInByFaceSeesWhatNamesThem(t *testing.T) {
	t.Parallel()
	fake := &fakeGoogle{
		status: http.StatusOK, revoked: map[string]bool{}, access: map[string]string{},
		calendars: map[string]string{
			"parent": `{"items":[{"id":"family@group.example.test","summary":"Family","accessRole":"writer"}]}`,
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
		}),
	)
	var kid int64
	for _, p := range env.People(t) {
		if p.Role == auth.RoleKid {
			kid = p.ID
			break
		}
	}
	parent := env.AsParent(t)

	// A parent connects, shows the family calendar, and gives it to one kid.
	apitest.Authorize(t, parent, calendar.Google, "code-parent")
	feeds := apitest.Decode[wire.CalendarFeedList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/calendar/feeds", nil)).Feeds
	if len(feeds) != 1 {
		t.Fatalf("feeds: %+v", feeds)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", feeds[0].ID),
		wire.CalendarFeedInput{Shows: "everything"}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/visibility/calendar.feed.%d", feeds[0].ID),
		wire.VisibilityInput{Audience: "people", PersonIDs: []int64{kid}}), http.StatusOK)

	week := func(c *apitest.Client) []wire.CalendarEvent {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/calendar/events?from=2026-12-14&to=2026-12-20", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.CalendarEventList](t, resp).Events
	}
	if got := week(parent); len(got) != 1 || got[0].Title != "Soccer practice" {
		t.Fatalf("a parent's week: %+v", got)
	}

	// The bare wall is everyone, and this calendar is not everyone's.
	wall := env.AsDevice(t)
	if got := week(wall); len(got) != 0 {
		t.Fatalf("the wall with nobody here: %+v", got)
	}
	// The kid taps their face, and the same screen is sent what is theirs.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/session/face",
		wire.StartFaceSession{PersonID: kid}), http.StatusOK)
	if got := week(wall); len(got) != 1 || got[0].Title != "Soccer practice" {
		t.Fatalf("the wall with the kid here by face: %+v", got)
	}
	// And when they are done, it is everyone's screen again.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)
	if got := week(wall); len(got) != 0 {
		t.Fatalf("the wall after the kid signed out: %+v", got)
	}
}
