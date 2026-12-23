package google_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/mock/google"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A parent connects Google Calendar through the stand-in's own sign-in
// address, the calendars are found and one is shown, the calendar module
// reads its events, writes one and deletes it, and when the access token
// runs out a new one is bought with the refresh token, which stays the same.
// Nothing here reaches the internet, and the id and secret are made up.
func TestConnectSyncWriteAndRefreshAgainstTheStandIn(t *testing.T) {
	t.Parallel()
	var tokens atomic.Int32
	// The stand-in tells the time by the test's clock once there is one.
	var running atomic.Pointer[apitest.Env]
	mock := google.New(func() time.Time {
		if env := running.Load(); env != nil {
			return env.Clock.Now()
		}
		return apitest.Now
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			tokens.Add(1)
		}
		mock.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	// The three addresses the app reroutes when MOCK_GOOGLE_URL is set.
	env := moduletest.New(t,
		apitest.WithOutside("https://accounts.google.com", server.URL),
		apitest.WithOutside("https://oauth2.googleapis.com", server.URL),
		apitest.WithOutside("https://www.googleapis.com/calendar", server.URL+"/calendar"),
		apitest.WithSecrets(map[string]map[string]string{calendar.Google: {"CLIENT_ID": google.ClientID, "CLIENT_SECRET": google.ClientSecret}}))
	running.Store(env)
	parent := env.AsParent(t)

	// Sent to the stand-in. With no word of who is signing in it asks; told,
	// it sends the browser straight back with a code and the state it was
	// given.
	begun := apitest.Do(t, parent, http.MethodPost, "/api/v1/integrations/google_calendar/authorize", struct{}{})
	apitest.WantStatus(t, begun, http.StatusOK)
	sent := apitest.Decode[struct {
		URL string `json:"url"`
	}](t, begun).URL
	if !strings.HasPrefix(sent, server.URL+"/o/oauth2/v2/auth?") {
		t.Fatalf("the parent is sent to %q", sent)
	}
	var cookie string
	for _, set := range begun.Cookies() {
		if set.Name == "hd_oauth" {
			cookie = set.Value
		}
	}
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	visit := func(address string) *http.Response {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := noFollow.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = resp.Body.Close() })
		return resp
	}
	if asked := visit(sent); asked.StatusCode != http.StatusOK || !strings.Contains(asked.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("the sign-in page without an account answered %d", asked.StatusCode)
	}
	resp := visit(sent + "&account=alex")
	back, err := url.Parse(resp.Header.Get("Location"))
	if resp.StatusCode != http.StatusFound || err != nil || back.Query().Get("code") != google.CodeFor("alex") || back.Query().Get("state") == "" {
		t.Fatalf("the sign-in page answered %d, %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if to := apitest.CallbackFrom(t, env, calendar.Google, back.Query().Get("state"), cookie, back.Query().Get("code")); to != apitest.PublicURL+"/admin/integrations?connect=done&integration=google_calendar" {
		t.Fatalf("sent on to %q", to)
	}

	// Alex's calendars are found, and hidden until a parent shows them.
	feeds := func() map[string]wire.CalendarFeed {
		t.Helper()
		out := map[string]wire.CalendarFeed{}
		for _, f := range apitest.Decode[wire.CalendarFeedList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/calendar/feeds", nil)).Feeds {
			out[f.Name] = f
		}
		return out
	}
	found := feeds()
	if len(found) != 4 || found["Alex"].Shows != "hidden" || found["Family"].WriteBlock != "notShown" {
		t.Fatalf("calendars after connecting: %+v", found)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", found["Family"].ID),
		wire.CalendarFeedInput{Shows: "everything"}), http.StatusOK)

	if !feeds()["Family"].CanWrite {
		t.Fatal("a family calendar a writer may change, shown in full, cannot be written to")
	}
	// Showing it read it: today has something on it, dated from the clock.
	wall := func() map[string]wire.CalendarEvent {
		t.Helper()
		resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/calendar/events?from=2026-12-14&to=2026-12-27", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		out := map[string]wire.CalendarEvent{}
		for _, e := range apitest.Decode[wire.CalendarEventList](t, resp).Events {
			out[e.Title] = e
		}
		return out
	}
	week := wall()
	for _, title := range []string{"Grocery pickup", "Movie night", "Family dinner", "Grandma visits", "Dentist, Wren"} {
		if _, ok := week[title]; !ok {
			t.Fatalf("%q is not on the wall: %v", title, week)
		}
	}
	if !week["Grandma visits"].IsAllDay || week["Grocery pickup"].Start.Format("2006-01-02") != apitest.Today {
		t.Fatalf("what the stand-in dated: %+v, %+v", week["Grandma visits"], week["Grocery pickup"])
	}
	if tokens.Load() != 1 {
		t.Fatalf("token calls after connecting: %d", tokens.Load())
	}

	// Written: the stand-in keeps it and a sync reads it back.
	tomorrow, park := apitest.Now.AddDate(0, 0, 1), "The park"
	resp2 := apitest.Do(t, parent, http.MethodPost, "/api/v1/calendar/events", wire.CalendarEventInput{
		FeedID: found["Family"].ID, Title: "Picnic", Start: tomorrow, End: tomorrow.Add(2 * time.Hour), Location: &park,
	})
	apitest.WantStatus(t, resp2, http.StatusOK)
	made := apitest.Decode[wire.CalendarEvent](t, resp2)
	if made.Title != "Picnic" || made.EntryID == 0 || made.Location != "The park" {
		t.Fatalf("the event that was added: %+v", made)
	}
	sync := func() {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/integrations/google_calendar/sync", nil), http.StatusOK)
	}
	env.Clock.Advance(time.Minute)
	sync()
	if got := wall()["Picnic"]; got.Location != "The park" || got.EntryID != made.EntryID {
		t.Fatalf("after a sync the written event is %+v", got)
	}

	// The access token runs out: a new one is bought with the refresh token,
	// the same one as before, and the read goes on. Changed, then deleted.
	env.Clock.Advance(3 * time.Hour)
	parent = env.AsParent(t)
	sync()
	if tokens.Load() != 2 {
		t.Fatalf("token calls after a refresh: %d", tokens.Load())
	}
	for range 2 {
		resp, err := server.Client().PostForm(server.URL+"/token", url.Values{
			"grant_type": {"refresh_token"}, "refresh_token": {google.RefreshFor("alex")},
			"client_id": {google.ClientID}, "client_secret": {google.ClientSecret},
		})
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("a refresh token used again answered %d", resp.StatusCode)
		}
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/calendar/events/%d", made.EntryID), wire.CalendarEventInput{
		Title: "Picnic in the rain", Start: tomorrow, End: tomorrow.Add(2 * time.Hour),
	}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, fmt.Sprintf("/api/v1/calendar/events/%d", made.EntryID), nil), http.StatusNoContent)
	env.Clock.Advance(time.Minute)
	sync()
	if got := wall(); got["Picnic"].EntryID != 0 || got["Picnic in the rain"].EntryID != 0 {
		t.Fatalf("a deleted event is still on the wall: %v", got)
	}
	if _, ok := wall()["Grocery pickup"]; !ok {
		t.Fatal("the rest of the calendar was lost")
	}
}

// A parent who unticks the events box on the consent screen (events=no on
// the stand-in's sign-in address) is connected to read only: the wall says
// so, and Google refuses a write that is tried anyway.
func TestAGrantWithoutEventsIsReadOnly(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(google.New(func() time.Time { return apitest.Now }))
	t.Cleanup(server.Close)
	env := moduletest.New(t,
		apitest.WithOutside("https://accounts.google.com", server.URL),
		apitest.WithOutside("https://oauth2.googleapis.com", server.URL),
		apitest.WithOutside("https://www.googleapis.com/calendar", server.URL+"/calendar"),
		apitest.WithSecrets(map[string]map[string]string{calendar.Google: {"CLIENT_ID": google.ClientID, "CLIENT_SECRET": google.ClientSecret}}))
	parent := env.AsParent(t)
	begun := apitest.Do(t, parent, http.MethodPost, "/api/v1/integrations/google_calendar/authorize", struct{}{})
	apitest.WantStatus(t, begun, http.StatusOK)
	sent := apitest.Decode[struct {
		URL string `json:"url"`
	}](t, begun).URL
	var cookie string
	for _, set := range begun.Cookies() {
		if set.Name == "hd_oauth" {
			cookie = set.Value
		}
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, sent+"&account=alex&events=no", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := (&http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	back, err := url.Parse(resp.Header.Get("Location"))
	if err != nil || !strings.HasSuffix(back.Query().Get("code"), google.ReadOnlySuffix) {
		t.Fatalf("the sign-in page answered %d, %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	apitest.CallbackFrom(t, env, calendar.Google, back.Query().Get("state"), cookie, back.Query().Get("code"))

	var family wire.CalendarFeed
	for _, f := range apitest.Decode[wire.CalendarFeedList](t,
		apitest.Do(t, parent, http.MethodGet, "/api/v1/calendar/feeds", nil)).Feeds {
		if f.Name == "Family" {
			family = f
		}
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", family.ID),
		wire.CalendarFeedInput{Shows: "everything"}), http.StatusOK)
	for _, f := range apitest.Decode[wire.CalendarFeedList](t,
		apitest.Do(t, parent, http.MethodGet, "/api/v1/calendar/feeds", nil)).Feeds {
		if f.Name == "Family" && (f.CanWrite || f.WriteBlock != "readOnlyGrant") {
			t.Fatalf("a read-only grant: %+v", f)
		}
	}
	list := apitest.Decode[wire.CalendarEventList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/calendar/events", nil))
	alex := env.Person(t, "Alex").ID
	found := false
	for _, n := range list.NotConnected {
		found = found || (n.PersonID == alex && n.Reason == "readOnly")
	}
	if !found {
		t.Fatalf("the not-connected list: %+v", list.NotConnected)
	}
}
