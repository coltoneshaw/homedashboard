package calendar_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A calendar's events are kept whole; what a screen is given depends on what
// the parent said of the calendar.
func TestPlacesAndHealthEntriesFollowTheServersRule(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	at := time.Date(2026, 12, 15, 17, 0, 0, 0, time.UTC)
	feedIDs := map[string]int64{}
	eventIDs := map[string]int64{}
	err := env.DB.InTx(t.Context(), func(tx store.Tx) error {
		for _, name := range []string{"Family", "Colton", "Health"} {
			shows := "everything"
			if name == "Colton" {
				shows = "busy"
			}
			f, err := store.QueryOne(t.Context(), tx, "feed", func(r store.Row) (int64, error) {
				var id int64
				return id, r.Scan(&id)
			}, `INSERT INTO calendar_feeds (outside_ref, name, shows, can_write, created_at, updated_at)
				VALUES ($1, $1, $2, FALSE, $3, $3) RETURNING id`, "ref-"+name, shows, at)
			if err != nil {
				return err
			}
			feedIDs[name] = f
			title, place := "Soccer practice", "Rec centre"
			switch name {
			case "Colton":
				title = "Dentist"
			case "Health":
				title, place = "Haley's check-up", "Children's clinic"
			}
			id, err := store.QueryOne(t.Context(), tx, "event", func(r store.Row) (int64, error) {
				var id int64
				return id, r.Scan(&id)
			}, `INSERT INTO calendar_events (feed_id, outside_ref, etag, title, starts_at, ends_at, all_day, created_at, updated_at,
					location, notes, link, guests)
				VALUES ($1, 'e', 'e', $2, $3::timestamptz, $3::timestamptz + interval '1 hour', FALSE, $3::timestamptz, $3::timestamptz, $4, 'Bring the forms', 'https://cal.example/e',
					'[{"name":"Haley","response":"yes"}]') RETURNING id`, f, title, at, place)
			eventIDs[name] = id
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	setHealth := func(name string, on bool, wantStatus int) wire.CalendarFeed {
		resp := apitest.Do(t, env.AsParent(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", feedIDs[name]),
			wire.CalendarFeedInput{Shows: "everything", IsHealth: &on})
		apitest.WantStatus(t, resp, wantStatus)
		return apitest.Decode[wire.CalendarFeed](t, resp)
	}
	// The calendar that is busy stays so; set the others as they start.
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", feedIDs["Colton"]),
		wire.CalendarFeedInput{Shows: "busy"}), http.StatusOK)
	list := func() map[string]wire.CalendarEvent {
		resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/calendar/events?from=2026-12-15&to=2026-12-15", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		out := map[string]wire.CalendarEvent{}
		for _, e := range apitest.Decode[wire.CalendarEventList](t, resp).Events {
			out[e.Title] = e
		}
		return out
	}
	detail := func(id int64) wire.CalendarEventDetail {
		resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, fmt.Sprintf("/api/v1/calendar/events/%d", id), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.CalendarEventDetail](t, resp)
	}

	// Not health yet: the place comes with the list; busy has none.
	got := list()
	if got["Soccer practice"].Location != "Rec centre" || got["Haley's check-up"].Location != "Children's clinic" ||
		got["Busy"].Location != "" || !got["Busy"].IsMasked || got["Haley's check-up"].IsHealth {
		t.Fatalf("before the mark: %+v", got)
	}

	// The Admin setting round-trips, and leaving it out leaves it alone.
	if f := setHealth("Health", true, http.StatusOK); !f.IsHealth {
		t.Fatalf("the feed after marking: %+v", f)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", feedIDs["Health"]),
		wire.CalendarFeedInput{Shows: "everything"}), http.StatusOK)
	for _, f := range apitest.Decode[wire.CalendarFeedList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/calendar/feeds", nil)).Feeds {
		if f.IsHealth != (f.ID == feedIDs["Health"]) {
			t.Fatalf("a feed's health mark: %+v", f)
		}
	}

	// The list: "Appointment", no place, and the flag.
	got = list()
	appt, ok := got["Appointment"]
	if _, leaked := got["Haley's check-up"]; leaked || !ok || !appt.IsHealth || appt.Location != "" || appt.IsEditable {
		t.Fatalf("the list with the mark: %+v", got)
	}
	if got["Soccer practice"].Location != "Rec centre" || got["Soccer practice"].IsHealth {
		t.Fatalf("an ordinary entry: %+v", got["Soccer practice"])
	}

	// The detail: nothing but the title and the flag.
	d := detail(eventIDs["Health"])
	if d.Event.Title != "Appointment" || !d.Event.IsHealth || d.Event.Location != "" || d.Location != "" || d.Notes != "" ||
		d.Link != "" || len(d.Guests) != 0 || d.Event.Sources[0].FeedName == "Health" {
		t.Fatalf("a health event's detail: %+v", d)
	}
	if d := detail(eventIDs["Family"]); d.Event.Location != "Rec centre" || d.Location != "Rec centre" || d.Notes == "" || len(d.Guests) != 1 {
		t.Fatalf("an ordinary event's detail: %+v", d)
	}
	if d := detail(eventIDs["Colton"]); d.Event.Location != "" || d.Location != "" || d.Notes != "" || !d.Event.IsMasked {
		t.Fatalf("a busy event's detail: %+v", d)
	}

	// Taking the mark off gives the words back.
	setHealth("Health", false, http.StatusOK)
	if got := list(); got["Haley's check-up"].Location != "Children's clinic" || got["Haley's check-up"].IsHealth {
		t.Fatalf("after clearing the mark: %+v", got)
	}
}

// A calendar marked health is private on the wall, so it is private in the
// log too, and nothing is written to it.
func TestHealthCalendarIsNotNamedInTheLogOrWrittenTo(t *testing.T) {
	t.Parallel()
	fake := &fakeGoogle{
		status: http.StatusOK, revoked: map[string]bool{}, access: map[string]string{},
		calendars: map[string]string{
			"colton": `{"items":[{"id":"family@group.example.test","summary":"Family","accessRole":"writer"}]}`,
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
	apitest.Authorize(t, env.AsParent(t), calendar.Google, "code-colton")
	var family wire.CalendarFeed
	for _, f := range apitest.Decode[wire.CalendarFeedList](t,
		apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/calendar/feeds", nil)).Feeds {
		family = f
	}
	on := true
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", family.ID),
		wire.CalendarFeedInput{Shows: "everything", IsHealth: &on}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost,
		"/api/v1/integrations/google_calendar/sync", nil), http.StatusOK)

	said := []string{}
	for _, entry := range apitest.Decode[wire.LogList](t, apitest.Do(t, env.AsParent(t), http.MethodGet,
		"/api/v1/logs?module=calendar&kind=sync&level=info,debug&limit=500", nil)).Entries {
		for _, c := range entry.Changes {
			said = append(said, c.Did+" "+c.What+" "+c.Name+" in "+c.In)
		}
	}
	if !slices.Contains(said, "added event Appointment in Family") || slices.Contains(said, "added event Soccer practice in Family") {
		t.Fatalf("what the sync of a health calendar said: %v", said)
	}

	// Add, change and remove are all refused, and nothing reaches Google.
	central := time.FixedZone("CST", -6*60*60)
	in := wire.CalendarEventInput{
		FeedID: family.ID, Title: "Picnic",
		Start: time.Date(2026, 12, 19, 12, 0, 0, 0, central), End: time.Date(2026, 12, 19, 14, 0, 0, 0, central),
	}
	refused := func(resp *http.Response) {
		t.Helper()
		if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "That calendar is kept private on the wall, so nothing is written to it." {
			t.Fatalf("refused with %q", got)
		}
	}
	refused(apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/calendar/events", in))
	events := apitest.Decode[wire.CalendarEventList](t, apitest.Do(t, env.AsDevice(t), http.MethodGet,
		"/api/v1/calendar/events?from=2026-12-15&to=2026-12-15", nil)).Events
	if len(events) != 1 || events[0].Title != "Appointment" {
		t.Fatalf("the wall: %+v", events)
	}
	one := fmt.Sprintf("/api/v1/calendar/events/%d", events[0].EntryID)
	refused(apitest.Do(t, env.AsParent(t), http.MethodPut, one, in))
	refused(apitest.Do(t, env.AsParent(t), http.MethodDelete, one, nil))
	if fake.wrote {
		t.Fatalf("a refused write reached Google: %v", fake.writes)
	}
}
