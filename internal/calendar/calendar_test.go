package calendar_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	clientID     = "google-client-id"
	clientSecret = "google-client-secret"
)

// fakeGoogle is a Google this test runs: the token endpoint and the
// calendar API. Each person's code buys a refresh token that lasts until it
// is revoked, and access tokens that the API takes only while they are the
// latest it gave that person.
type fakeGoogle struct {
	mu sync.Mutex
	// status, when not 200, is what the API answers whatever is asked.
	status  int
	revoked map[string]bool
	// access is each person's current access token.
	access map[string]string
	issued int
	// refreshes counts the access tokens bought with a refresh token.
	refreshes int
	// calendars is each person's calendar list, and events and changes each
	// calendar's events: whole, and since the last read.
	calendars map[string]string
	events    map[string]string
	changes   map[string]string
	// asked are the API calls, as "GET /path?updatedMin" when it read
	// changes only.
	asked []string
	// wrote is set by any call to the API that is not a read, and writes
	// are those calls: "POST /path {body}".
	wrote  bool
	writes []string
	// scope is what a token is granted; everything asked for when empty.
	scope string
	// series are the repeating events that were added, whole, by id.
	series map[string]string
	// made is every event that was written, as it stands.
	made map[string]map[string]any
}

const everyScope = "https://www.googleapis.com/auth/calendar.calendarlist.readonly https://www.googleapis.com/auth/calendar.events"

// write answers a call that changes a calendar's events, the way Google
// does: the event as it now is, or nothing for one that was removed.
func (f *fakeGoogle) write(w http.ResponseWriter, r *http.Request, who string) {
	raw, _ := io.ReadAll(r.Body)
	f.writes = append(f.writes, r.Method+" "+r.URL.Path+" "+string(raw))
	rest := strings.TrimPrefix(r.URL.Path, "/calendar/v3/calendars/")
	calendarID, eventID, _ := strings.Cut(rest, "/events")
	eventID = strings.TrimPrefix(eventID, "/")
	if !strings.Contains(f.calendars[who], `"id":"`+calendarID+`"`) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if r.Method == http.MethodDelete {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if moved, isMove := strings.CutSuffix(eventID, "/move"); isMove {
		_, _ = fmt.Fprintf(w, `{"id":%q}`, moved)
		return
	}
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if eventID == "" {
		eventID = fmt.Sprintf("made-%d", len(f.writes))
	}
	// A change is merged into what Google has, as Google does.
	if f.made == nil {
		f.made = map[string]map[string]any{}
	}
	for key, value := range f.made[eventID] {
		if _, sent := body[key]; !sent {
			body[key] = value
		}
	}
	f.made[eventID] = body
	body["id"], body["status"], body["etag"] = eventID, "confirmed", fmt.Sprintf(`"w%d"`, len(f.writes))
	if rule, sent := body["recurrence"]; sent && rule == nil {
		// Stopped repeating: the occurrences are gone and the event is the
		// one that is left, with no rule.
		delete(body, "recurrence")
		delete(f.series, eventID)
		f.events[calendarID] = f.without(f.events[calendarID], eventID)
		whole, _ := json.Marshal(body)
		f.events[calendarID] = strings.TrimPrefix(f.events[calendarID]+","+string(whole), ",")
		f.changes[calendarID] = string(whole)
	} else if sent {
		// Google writes a repeating event out as its occurrences: two here,
		// a week apart, each naming the event it is one of.
		start, _ := body["start"].(map[string]any)
		end, _ := body["end"].(map[string]any)
		from, _ := time.Parse(time.RFC3339, fmt.Sprint(start["dateTime"]))
		to, _ := time.Parse(time.RFC3339, fmt.Sprint(end["dateTime"]))
		items := ""
		for n := range 2 {
			shift := time.Duration(n) * 7 * 24 * time.Hour
			items += fmt.Sprintf(`,{"id":"%s_%d","status":"confirmed","etag":"\"i\"","summary":%q,"recurringEventId":%q,`+
				`"start":{"dateTime":%q},"end":{"dateTime":%q}}`, eventID, n+1, fmt.Sprint(body["summary"]), eventID,
				from.Add(shift).Format(time.RFC3339), to.Add(shift).Format(time.RFC3339))
		}
		if f.series == nil {
			f.series = map[string]string{}
		}
		whole, _ := json.Marshal(body)
		f.series[eventID] = string(whole)
		f.events[calendarID] = strings.TrimPrefix(f.without(f.events[calendarID], eventID)+items, ",")
		f.changes[calendarID] = strings.TrimPrefix(items, ",")
	}
	_ = json.NewEncoder(w).Encode(body)
}

// without is a calendar's events with the occurrences of a repeating event,
// and the event itself, left out.
func (f *fakeGoogle) without(events, id string) string {
	var items []json.RawMessage
	_ = json.Unmarshal([]byte("["+events+"]"), &items)
	var kept []string
	for _, item := range items {
		var one struct{ ID, RecurringEventID string }
		_ = json.Unmarshal(item, &one)
		if one.RecurringEventID != id && one.ID != id {
			kept = append(kept, string(item))
		}
	}
	return strings.Join(kept, ",")
}

func (f *fakeGoogle) set(change func(*fakeGoogle)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(f)
}

func (f *fakeGoogle) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.asked)
}

func (f *fakeGoogle) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.URL.Path == "/token" {
		_ = r.ParseForm()
		if r.PostForm.Get("client_id") != clientID || r.PostForm.Get("client_secret") != clientSecret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var who string
		switch r.PostForm.Get("grant_type") {
		case "authorization_code":
			who = strings.TrimPrefix(r.PostForm.Get("code"), "code-")
			if r.PostForm.Get("redirect_uri") != apitest.PublicURL+"/api/v1/integrations/google_calendar/authorize/callback" {
				who = ""
			}
		case "refresh_token":
			who = strings.TrimPrefix(r.PostForm.Get("refresh_token"), "refresh-")
			if f.revoked[who] {
				who = ""
			}
			f.refreshes++
		}
		if _, known := f.calendars[who]; !known {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
			return
		}
		f.issued++
		f.access[who] = fmt.Sprintf("access-%s-%d", who, f.issued)
		refresh := ""
		if r.PostForm.Get("grant_type") == "authorization_code" {
			// Google gives the refresh token once, and keeps it after.
			refresh = `"refresh_token":"refresh-` + who + `",`
		}
		scope := f.scope
		if scope == "" {
			scope = everyScope
		}
		_, _ = fmt.Fprintf(w, `{"access_token":%q,%s"expires_in":3600,"scope":%q}`, f.access[who], refresh, scope)
		return
	}

	if r.Method != http.MethodGet {
		f.wrote = true
	}
	said := r.Method + " " + r.URL.Path
	if r.URL.Query().Get("updatedMin") != "" {
		said += "?updatedMin"
	}
	f.asked = append(f.asked, said)
	who := ""
	for person, token := range f.access {
		if r.Header.Get("Authorization") == "Bearer "+token {
			who = person
		}
	}
	switch {
	case f.status != http.StatusOK:
		w.WriteHeader(f.status)
	case who == "":
		w.WriteHeader(http.StatusUnauthorized)
	case r.Method != http.MethodGet:
		f.write(w, r, who)
	case r.URL.Path == "/calendar/v3/users/me/calendarList":
		_, _ = io.WriteString(w, f.calendars[who])
	case strings.HasPrefix(r.URL.Path, "/calendar/v3/calendars/") && strings.HasSuffix(r.URL.Path, "/events"):
		q := r.URL.Query()
		if q.Get("singleEvents") != "true" || q.Get("timeMin") == "" || q.Get("timeMax") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/calendar/v3/calendars/"), "/events")
		items := f.events[id]
		if q.Get("updatedMin") != "" {
			items = f.changes[id]
		}
		_, _ = io.WriteString(w, `{"items":[`+items+`]}`)
	case strings.Contains(r.URL.Path, "/events/") && f.series[r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]] != "":
		_, _ = io.WriteString(w, f.series[r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]])
	case strings.Contains(r.URL.Path, "/events/"):
		// One event, as the list of its calendar has it.
		at := strings.Index(r.URL.Path, "/events/")
		var items []map[string]any
		_ = json.Unmarshal([]byte("["+f.events[strings.TrimPrefix(r.URL.Path[:at], "/calendar/v3/calendars/")]+"]"), &items)
		for _, item := range items {
			if item["id"] == r.URL.Path[at+len("/events/"):] {
				_ = json.NewEncoder(w).Encode(item)
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

const (
	soccer  = `{"id":"e-soccer","status":"confirmed","etag":"\"1\"","summary":"Soccer practice","start":{"dateTime":"2026-12-15T17:00:00-06:00"},"end":{"dateTime":"2026-12-15T18:00:00-06:00"}}`
	grandma = `{"id":"e-grandma","status":"confirmed","etag":"\"1\"","summary":"Grandma visits","start":{"date":"2026-12-18"},"end":{"date":"2026-12-20"}}`
	january = `{"id":"e-january","status":"confirmed","etag":"\"1\"","summary":"Next month","start":{"date":"2027-01-09"},"end":{"date":"2027-01-10"}}`
	dentist = `{"id":"e-dentist","status":"confirmed","etag":"\"1\"","summary":"Dentist, about the crown","start":{"dateTime":"2026-12-16T15:30:00Z"},"end":{"dateTime":"2026-12-16T16:15:00Z"}}`
	recital = `{"id":"e-recital","status":"confirmed","etag":"\"1\"","summary":"Recital","start":{"dateTime":"2026-12-17T19:00:00-06:00"},"end":{"dateTime":"2026-12-17T20:00:00-06:00"}}`
)

// Google Calendar, start to finish, against a Google this test runs: not
// set up, set up, each parent connecting for themselves, picking what shows,
// events on the wall, reading only what changed, an access token that runs
// out and one that is refused early, failing, recovered, a permission taken
// back, and a shared calendar changing hands. Nothing here reaches the
// internet, and reading never writes to Google.
func TestTheCalendarIsReadFromGoogle(t *testing.T) {
	t.Parallel()
	fake := &fakeGoogle{
		status: http.StatusOK, revoked: map[string]bool{}, access: map[string]string{},
		calendars: map[string]string{
			"alex": `{"items":[
				{"id":"alex@example.test","summary":"alex@example.test","summaryOverride":"Alex","accessRole":"owner","primary":true},
				{"id":"family@group.example.test","summary":"Family","accessRole":"writer"}]}`,
			"jo": `{"items":[
				{"id":"jo@example.test","summary":"Jo","accessRole":"owner","primary":true},
				{"id":"family@group.example.test","summary":"Family","accessRole":"reader"}]}`,
		},
		events: map[string]string{
			"family@group.example.test": soccer + "," + grandma + "," + january,
			"alex@example.test":         dentist,
			"jo@example.test":           "",
		},
		changes: map[string]string{},
	}
	google := httptest.NewServer(fake)
	t.Cleanup(google.Close)
	secrets := apitest.WithSecrets(map[string]map[string]string{
		calendar.Google: {"CLIENT_ID": clientID, "CLIENT_SECRET": clientSecret},
	})
	options := []apitest.Option{
		apitest.WithOutside("https://www.googleapis.com", google.URL),
		apitest.WithOutside("https://oauth2.googleapis.com", google.URL),
	}

	find := func(t *testing.T, env *apitest.Env) wire.Integration {
		t.Helper()
		resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
			if i.Key == calendar.Google {
				return i
			}
		}
		t.Fatal("google calendar is not among the integrations")
		return wire.Integration{}
	}
	tick := func(t *testing.T, env *apitest.Env) error {
		t.Helper()
		for _, job := range env.Modules.Jobs() {
			if job.Name == "google_calendar.sync" {
				return job.Run(t.Context())
			}
		}
		t.Fatal("the calendar's job is not among the registry's")
		return nil
	}

	// Not set up: it names the variables and nobody can be sent to connect.
	bare := moduletest.New(t, options...)
	if got := find(t, bare); got.State != "needs_setup" || got.Module != "calendar" || !slices.Equal(got.MissingEnv,
		[]string{"INTEGRATION_GOOGLE_CALENDAR_CLIENT_ID", "INTEGRATION_GOOGLE_CALENDAR_CLIENT_SECRET"}) {
		t.Fatalf("with no client: %+v", got)
	}
	if err := tick(t, bare); err != nil || fake.calls() != 0 {
		t.Fatalf("a sync that is not set up: %v", err)
	}

	env := moduletest.New(t, options[0], options[1], secrets)
	alexID, joID := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	feeds := func(t *testing.T) map[string]wire.CalendarFeed {
		t.Helper()
		resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/calendar/feeds", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		// A calendar's own id is often someone's address. It stays here.
		if strings.Contains(string(raw), "example.test") {
			t.Fatalf("the feeds name a calendar's address: %s", raw)
		}
		out := map[string]wire.CalendarFeed{}
		for _, f := range apitest.Decode[wire.CalendarFeedList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/calendar/feeds", nil)).Feeds {
			out[f.Name] = f
		}
		return out
	}
	week := func(t *testing.T) []wire.CalendarEvent {
		t.Helper()
		resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/calendar/events?from=2026-12-14&to=2026-12-20", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.CalendarEventList](t, resp).Events
	}
	titles := func(events []wire.CalendarEvent) []string {
		out := make([]string, 0, len(events))
		for _, e := range events {
			out = append(out, e.Title)
		}
		return out
	}

	// Set up, waiting for a parent. The job asks Google nothing.
	if got := find(t, env); got.State != "needs_connecting" || !got.IsPerPerson {
		t.Fatalf("set up, nobody connected: %+v", got)
	}
	if err := tick(t, env); err != nil || fake.calls() != 0 {
		t.Fatalf("a sync with nobody connected: %v", err)
	}

	// Alex connects. His calendars are found and start hidden: nothing
	// reaches the wall, and no event is read, until a parent says so.
	if to := apitest.Authorize(t, env.AsParent(t), calendar.Google, "code-alex"); !strings.HasSuffix(to, "?connect=done&integration=google_calendar") {
		t.Fatalf("sent on to %q", to)
	}
	found := feeds(t)
	if len(found) != 2 || found["Alex"].Shows != "hidden" || found["Family"].Shows != "hidden" ||
		found["Alex"].PersonID == nil || *found["Alex"].PersonID != alexID || found["Family"].PersonID != nil ||
		*found["Family"].ReadAsPersonID != alexID {
		t.Fatalf("feeds after Alex connected: %+v", found)
	}
	if got := week(t); len(got) != 0 {
		t.Fatalf("events while every calendar is hidden: %+v", got)
	}
	if slices.ContainsFunc(fake.asked, func(call string) bool { return strings.HasSuffix(call, "/events") }) {
		t.Fatalf("a hidden calendar's events were read: %v", fake.asked)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/calendar/feeds", nil), http.StatusForbidden)

	// A parent shows the family calendar to everyone and Alex's as busy
	// time only. Showing one reads it at once and tells the screens.
	published := env.Published(t)
	set := func(t *testing.T, id int64, in wire.CalendarFeedInput) *http.Response {
		t.Helper()
		return apitest.Do(t, env.AsParent(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", id), in)
	}
	apitest.WantStatus(t, set(t, found["Family"].ID, wire.CalendarFeedInput{Shows: "everything"}), http.StatusOK)
	if got := published(); !slices.Contains(got, "calendar.feed_changed: calendar,today") || !slices.Contains(got, "integration.synced: calendar") {
		t.Fatalf("published after showing a calendar: %v", got)
	}
	shownAs := set(t, found["Alex"].ID, wire.CalendarFeedInput{Shows: "busy", PersonID: &alexID})
	apitest.WantStatus(t, shownAs, http.StatusOK)
	if got := apitest.Decode[wire.CalendarFeed](t, shownAs); got.Shows != "busy" || got.SyncedAt == nil {
		t.Fatalf("after showing Alex's as busy: %+v", got)
	}
	apitest.WantStatus(t, set(t, found["Family"].ID, wire.CalendarFeedInput{Shows: "loud"}), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, set(t, 999999, wire.CalendarFeedInput{Shows: "busy"}), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", found["Family"].ID),
		wire.CalendarFeedInput{Shows: "hidden"}), http.StatusForbidden)

	// The week on the wall, in the household's zone: a timed event, a busy
	// one without its words, and an all-day one from midnight to midnight.
	// Next month's is kept and is not in this week.
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	events := week(t)
	if !slices.Equal(titles(events), []string{"Soccer practice", "Busy", "Grandma visits"}) {
		t.Fatalf("the week: %+v", events)
	}
	practice, busy, visit := events[0], events[1], events[2]
	if !practice.Start.Equal(time.Date(2026, 12, 15, 17, 0, 0, 0, chicago)) || practice.IsAllDay || !practice.IsFamily ||
		practice.IsMasked || len(practice.PersonIDs) != 0 || practice.Kind != "event" || practice.TimeLabel == "" ||
		practice.StartLabel != strings.SplitN(practice.TimeLabel, " to ", 2)[0] {
		t.Fatalf("the practice: %+v", practice)
	}
	if !busy.IsMasked || busy.IsFamily || !slices.Equal(busy.PersonIDs, []int64{alexID}) ||
		!busy.Start.Equal(time.Date(2026, 12, 16, 15, 30, 0, 0, time.UTC)) {
		t.Fatalf("the busy time: %+v", busy)
	}
	if !visit.IsAllDay || visit.TimeLabel != "All day" || visit.StartLabel != "All day" || !visit.Start.Equal(time.Date(2026, 12, 18, 0, 0, 0, 0, chicago)) ||
		!visit.End.Equal(time.Date(2026, 12, 20, 0, 0, 0, 0, chicago)) {
		t.Fatalf("the visit: %+v", visit)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/calendar/events?from=2026-12-20&to=2026-12-14", nil),
		http.StatusUnprocessableEntity)

	// Who sees a calendar is the parents' to say. The calendars are listed
	// for them, each under all of them, and the whole family's to begin with.
	family := fmt.Sprintf("calendar.feed.%d", feeds(t)["Family"].ID)
	listed := apitest.Decode[wire.Visibility](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/visibility", nil))
	if !slices.ContainsFunc(listed.Things, func(thing wire.VisibleThing) bool {
		return thing.ID == family && thing.Parent == "calendar.feeds" && thing.Module == "calendar" && thing.IsOpen
	}) {
		t.Fatalf("the family calendar is not listed: %+v", listed.Things)
	}
	weekAs := func(c *apitest.Client) []wire.CalendarEvent {
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/calendar/events?from=2026-12-14&to=2026-12-20", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.CalendarEventList](t, resp).Events
	}
	fiID := env.Person(t, "Fi").ID
	// Given to one child, it leaves the wall and every other child: its
	// events are not sent, and one asked for by id is not there.
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+family,
		wire.VisibilityInput{Audience: "people", PersonIDs: []int64{fiID}}), http.StatusOK)
	atWall := weekAs(env.AsDevice(t))
	if len(atWall) >= len(events) {
		t.Fatalf("the wall still has a calendar that is one child's: %v", titles(atWall))
	}
	for _, e := range events {
		if slices.Contains(titles(atWall), e.Title) {
			continue
		}
		path := fmt.Sprintf("/api/v1/calendar/events/%d", e.EntryID)
		apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodGet, path, nil), http.StatusNotFound)
		apitest.WantStatus(t, apitest.Do(t, env.AsPerson(t, fiID), http.MethodGet, path, nil), http.StatusOK)
	}
	if got := weekAs(env.AsPerson(t, fiID)); len(got) != len(events) {
		t.Fatalf("the child it was given to: %v", titles(got))
	}
	if got := weekAs(env.AsPerson(t, env.Person(t, "Wren").ID)); len(got) != len(atWall) {
		t.Fatalf("another child: %v", titles(got))
	}
	if got := weekAs(env.AsParent(t)); len(got) != len(events) {
		t.Fatalf("a parent sees everything: %v", titles(got))
	}
	// A rule on all the calendars covers one with none of its own, and the
	// nearer rule wins: this one stays the child's.
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/calendar.feeds",
		wire.VisibilityInput{Audience: "parents"}), http.StatusOK)
	if got := weekAs(env.AsDevice(t)); len(got) != 0 {
		t.Fatalf("the wall, with every calendar the parents': %v", titles(got))
	}
	if got := weekAs(env.AsPerson(t, fiID)); len(got) != len(events)-len(atWall) {
		t.Fatalf("the child, with only the one calendar: %v", titles(got))
	}
	for _, thing := range []string{family, "calendar.feeds"} {
		apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete, "/api/v1/visibility/"+thing, nil), http.StatusNoContent)
	}
	if got := weekAs(env.AsDevice(t)); len(got) != len(events) {
		t.Fatalf("the wall, with the rules gone: %v", titles(got))
	}
	apitest.WantStatus(t, apitest.Do(t, env.Anonymous(), http.MethodGet, "/api/v1/calendar/events", nil), http.StatusUnauthorized)

	// Jo connects her own account. Her calendar is added; the family
	// calendar they share is still one feed, read through Alex's.
	apitest.Authorize(t, env.AsPerson(t, joID), calendar.Google, "code-jo")
	found = feeds(t)
	if len(found) != 3 || *found["Jo"].PersonID != joID || *found["Jo"].ReadAsPersonID != joID ||
		*found["Family"].ReadAsPersonID != alexID || found["Family"].Shows != "everything" {
		t.Fatalf("feeds after Jo connected: %+v", found)
	}
	if got := find(t, env); got.State != "connected" || len(got.Accounts) != 2 {
		t.Fatalf("with both connected: %+v", got)
	}

	// While a screen is asking, it is read every minute, and only what
	// changed: a practice is canceled and a recital appears.
	fake.set(func(f *fakeGoogle) {
		f.changes["family@group.example.test"] = `{"id":"e-soccer","status":"cancelled"},` + recital
		f.asked = nil
	})
	week(t)
	env.Clock.Advance(time.Minute)
	if err := tick(t, env); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(fake.asked, "GET /calendar/v3/calendars/family@group.example.test/events?updatedMin") {
		t.Fatalf("a read a minute later was not of changes only: %v", fake.asked)
	}
	if got := titles(week(t)); !slices.Equal(got, []string{"Busy", "Recital", "Grandma visits"}) {
		t.Fatalf("the week after the changes: %v", got)
	}
	// Once nobody has asked for a while it goes back to every fifteen.
	env.Clock.Advance(6 * time.Minute)
	before := fake.calls()
	if err := tick(t, env); err != nil || fake.calls() != before {
		t.Fatalf("a tick six minutes on with nobody looking: %v, %d calls", err, fake.calls()-before)
	}
	env.Clock.Advance(9 * time.Minute)
	if err := tick(t, env); err != nil || fake.calls() == before {
		t.Fatalf("a tick fifteen minutes on: %v, %d calls", err, fake.calls()-before)
	}

	// The access tokens run out after an hour: each account buys a new one
	// with its refresh token. One that Google refuses early is bought again
	// and the call made a second time.
	env.Clock.Advance(2 * time.Hour)
	if err := tick(t, env); err != nil || fake.refreshes != 2 {
		t.Fatalf("after the access tokens ran out: %v, %d refreshes", err, fake.refreshes)
	}
	fake.set(func(f *fakeGoogle) { f.access["alex"] = "taken-back-early" })
	env.Clock.Advance(16 * time.Minute)
	if err := tick(t, env); err != nil || fake.refreshes != 3 {
		t.Fatalf("after an access token was refused early: %v, %d refreshes", err, fake.refreshes)
	}

	// Failing: Admin says so in a sentence that names nothing, the parents
	// get one notice however often it is tried, and the wall keeps what it
	// had.
	notices := func() []wire.Notice {
		t.Helper()
		return apitest.Decode[wire.NoticeList](t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/notices", nil)).Notices
	}
	fake.set(func(f *fakeGoogle) { f.status = http.StatusBadGateway })
	for range 2 {
		env.Clock.Advance(16 * time.Minute)
		if err := tick(t, env); err == nil {
			t.Fatal("a sync against a dead Google did not fail")
		}
	}
	failing := find(t, env)
	if failing.State != "failing" || failing.Failure != "It did not answer." || failing.Failures != 2 {
		t.Fatalf("while it is down: %+v", failing)
	}
	up := notices()
	if len(up) != 1 || up[0].Type != "admin.integration" || up[0].Subject != calendar.Google ||
		up[0].Title != "Google Calendar is not answering" {
		t.Fatalf("notices while it is down: %+v", up)
	}
	if got := titles(week(t)); len(got) != 3 {
		t.Fatalf("the week while Google is down: %v", got)
	}

	// Recovered: "Sync now" reads it and the notice comes down.
	fake.set(func(f *fakeGoogle) { f.status = http.StatusOK })
	synced := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/google_calendar/sync", nil)
	apitest.WantStatus(t, synced, http.StatusOK)
	if got := apitest.Decode[wire.Integration](t, synced); got.State != "connected" || got.Failures != 0 {
		t.Fatalf("after it came back: %+v", got)
	}
	if len(notices()) != 0 {
		t.Fatal("the notice stayed up after it came back")
	}

	// Jo takes her permission back in Google. Hers fails and says what
	// to do; Alex's goes on working.
	fake.set(func(f *fakeGoogle) { f.revoked["jo"] = true })
	env.Clock.Advance(2 * time.Hour)
	if err := tick(t, env); err == nil {
		t.Fatal("a sync with a permission taken back did not fail")
	}
	revoked := find(t, env)
	states := map[int64]wire.IntegrationAccount{}
	for _, account := range revoked.Accounts {
		states[account.PersonID] = account
	}
	if revoked.Failure != "It needs connecting again." || states[alexID].State != "connected" ||
		states[joID].State != "failing" || states[joID].Failure != "It needs connecting again." {
		t.Fatalf("after Jo took her permission back: %+v", revoked)
	}

	// Nothing a screen was given names a secret, a token, a calendar's
	// address or where Google is.
	runs := apitest.Decode[wire.LogList](t,
		apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?level=debug,info,warn,error&subject=google_calendar", nil)).Entries
	said := make([]string, 0, len(runs)*2+5)
	said = append(said, failing.Failure, revoked.Failure, up[0].Title, up[0].Detail, notices()[0].Detail)
	for _, run := range runs {
		said = append(said, run.Message, run.Detail)
	}
	for _, text := range said {
		for _, secret := range []string{clientSecret, clientID, "access-", "refresh-", google.URL, "googleapis", "example.test"} {
			if strings.Contains(text, secret) {
				t.Fatalf("what a screen is told names %q: %q", secret, text)
			}
		}
	}
	// The calls in the log say where each went, and never what it carried.
	for _, run := range runs {
		for _, secret := range []string{clientSecret, "access-", "refresh-", "?"} {
			if strings.Contains(run.Error, secret) {
				t.Fatalf("an error in the log carries %q: %q", secret, run.Error)
			}
		}
		for _, step := range run.Calls {
			for _, secret := range []string{clientSecret, clientID, "access-", "refresh-", "?"} {
				if strings.Contains(step.Request+step.Note, secret) {
					t.Fatalf("a call in the log carries %q: %+v", secret, step)
				}
			}
		}
	}
	if len(runs) < 10 || runs[0].PersonID == nil || len(runs[len(runs)-1].Calls) == 0 {
		t.Fatalf("the log: %d entries, newest %+v", len(runs), runs[0])
	}

	// She connects again, and it is whole.
	fake.set(func(f *fakeGoogle) { f.revoked["jo"] = false })
	apitest.Authorize(t, env.AsPerson(t, joID), calendar.Google, "code-jo")
	if got := find(t, env); got.State != "connected" || len(notices()) != 0 {
		t.Fatalf("after Jo connected again: %+v", got)
	}

	// Alex disconnects. The calendar they share stays on the wall as it
	// was set, and Jo's next sync takes it over.
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete,
		fmt.Sprintf("/api/v1/integrations/google_calendar/accounts/%d", alexID), nil), http.StatusOK)
	if found = feeds(t); found["Family"].ReadAsPersonID != nil || found["Family"].Shows != "everything" {
		t.Fatalf("the family feed after Alex disconnected: %+v", found["Family"])
	}
	env.Clock.Advance(16 * time.Minute)
	if err := tick(t, env); err != nil {
		t.Fatal(err)
	}
	if found = feeds(t); found["Family"].ReadAsPersonID == nil || *found["Family"].ReadAsPersonID != joID ||
		found["Family"].Shows != "everything" {
		t.Fatalf("the family feed after Jo's sync: %+v", found["Family"])
	}
	if got := titles(week(t)); !slices.Contains(got, "Grandma visits") {
		t.Fatalf("the week after the feed changed hands: %v", got)
	}

	// In all of that reading, nothing was written to anyone's calendar.
	if fake.wrote {
		t.Fatal("something was written to Google")
	}
}

// Events go the other way too: one added, changed or removed on the
// dashboard is written to Google as the parent whose connection reads the
// calendar, kept only once Google has it, and never written to a calendar
// that is hidden, read-only or only shows its times.
func TestEventsAreWrittenToGoogle(t *testing.T) {
	t.Parallel()
	fake := &fakeGoogle{
		status: http.StatusOK, revoked: map[string]bool{}, access: map[string]string{},
		calendars: map[string]string{
			"alex": `{"items":[
				{"id":"alex@example.test","summary":"Alex","accessRole":"owner","primary":true},
				{"id":"family@group.example.test","summary":"Family","accessRole":"writer"},
				{"id":"holidays@example.test","summary":"Holidays","accessRole":"reader"}]}`,
		},
		events: map[string]string{
			"family@group.example.test": soccer, "alex@example.test": "", "holidays@example.test": "",
		},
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
	apitest.Authorize(t, env.AsParent(t), calendar.Google, "code-alex")
	feeds := map[string]wire.CalendarFeed{}
	for _, f := range apitest.Decode[wire.CalendarFeedList](t,
		apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/calendar/feeds", nil)).Feeds {
		feeds[f.Name] = f
	}
	if feeds["Family"].CanWrite || feeds["Family"].WriteBlock != "notShown" || feeds["Holidays"].WriteBlock != "readOnlyCalendar" {
		t.Fatalf("which calendars can be written to: %+v", feeds)
	}
	show := func(name, shows string) {
		t.Helper()
		apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut,
			fmt.Sprintf("/api/v1/calendar/feeds/%d", feeds[name].ID), wire.CalendarFeedInput{Shows: shows}), http.StatusOK)
	}
	add := func(feed string, in wire.CalendarEventInput) *http.Response {
		t.Helper()
		in.FeedID = feeds[feed].ID
		return apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/calendar/events", in)
	}
	refused := func(resp *http.Response, sentence string) {
		t.Helper()
		if got := apitest.WantProblem(t, resp, http.StatusConflict); got != sentence {
			t.Fatalf("refused with %q, want %q", got, sentence)
		}
	}
	central := time.FixedZone("CST", -6*60*60)
	picnic := wire.CalendarEventInput{
		Title: "Picnic", Start: time.Date(2026, 12, 19, 12, 0, 0, 0, central), End: time.Date(2026, 12, 19, 14, 0, 0, 0, central),
	}

	// Not to a hidden calendar, one that shows only its times, or one that
	// can only be read; and nothing reached Google for any of them.
	refused(add("Family", picnic), "That calendar is not shown on the wall, so nothing is written to it.")
	show("Family", "busy")
	refused(add("Family", picnic), "That calendar is not shown on the wall, so nothing is written to it.")
	show("Holidays", "everything")
	refused(add("Holidays", picnic), "That calendar can only be read.")
	if fake.wrote {
		t.Fatalf("a refused write reached Google: %v", fake.writes)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodPost, "/api/v1/calendar/events", picnic), http.StatusForbidden)

	// Added: Google is given it, and it is on the wall at once.
	show("Family", "everything")
	resp := add("Family", picnic)
	apitest.WantStatus(t, resp, http.StatusOK)
	made := apitest.Decode[wire.CalendarEvent](t, resp)
	if made.Title != "Picnic" || made.EntryID == 0 || !made.IsEditable || made.IsAllDay || !made.Start.Equal(picnic.Start) ||
		made.TimeLabel == "" {
		t.Fatalf("the event that was added: %+v", made)
	}
	if len(fake.writes) != 1 {
		t.Fatalf("what Google was given: %v", fake.writes)
	}
	wantGoogleWrite(t, fake.writes[0], "POST /calendar/v3/calendars/family@group.example.test/events", map[string]any{
		"summary": "Picnic",
		"start":   map[string]any{"date": nil, "dateTime": "2026-12-19T12:00:00-06:00"},
		"end":     map[string]any{"date": nil, "dateTime": "2026-12-19T14:00:00-06:00"},
	})
	week := func() map[string]wire.CalendarEvent {
		t.Helper()
		out := map[string]wire.CalendarEvent{}
		for _, e := range apitest.Decode[wire.CalendarEventList](t, apitest.Do(t, env.AsDevice(t), http.MethodGet,
			"/api/v1/calendar/events?from=2026-12-14&to=2026-12-27", nil)).Events {
			out[e.Title] = e
		}
		return out
	}
	if got := week(); got["Picnic"].EntryID != made.EntryID || !got["Soccer practice"].IsEditable {
		t.Fatalf("the wall after adding: %+v", got)
	}

	// Admin is told what is kept: the calendars on the wall first, with how
	// many events each has.
	for _, i := range apitest.Decode[wire.IntegrationList](t,
		apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)).Integrations {
		if i.Key != calendar.Google {
			continue
		}
		said := make([]string, 0, len(i.Holds))
		for _, held := range i.Holds {
			said = append(said, held.Name+": "+held.Detail)
		}
		want := []string{"Family: 2 events", "Holidays: 0 events", "Alex: Hidden"}
		if !slices.Equal(said, want) || i.Holds[0].SyncedAt == nil || i.HoldsLabel != "Calendars" || !i.CanOpenHolds {
			t.Fatalf("what the integration holds: %v", said)
		}
		// A calendar opens onto its events, from today on.
		inside := apitest.Decode[wire.IntegrationHeldList](t, apitest.Do(t, env.AsParent(t), http.MethodGet,
			"/api/v1/integrations/google_calendar/holds/"+i.Holds[0].ID, nil)).Items
		if len(inside) != 2 || inside[0].Name != "Soccer practice" || inside[1].Name != "Picnic" ||
			inside[1].Detail != "Saturday, December 19, 12:00 to 2:00" {
			t.Fatalf("inside the family calendar: %+v", inside)
		}
		apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodGet,
			"/api/v1/integrations/google_calendar/holds/999", nil), http.StatusNotFound)
	}
	for _, f := range apitest.Decode[wire.CalendarFeedList](t,
		apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/calendar/feeds", nil)).Feeds {
		if f.Name == "Family" && f.EventCount != 2 {
			t.Fatalf("the family calendar keeps %d events", f.EventCount)
		}
	}

	// Read on its own, to change it from.
	if got := apitest.Decode[wire.CalendarEventDetail](t, apitest.Do(t, env.AsParent(t), http.MethodGet,
		fmt.Sprintf("/api/v1/calendar/events/%d", made.EntryID), nil)).Event; got.Title != "Picnic" || !got.IsEditable {
		t.Fatalf("the event read on its own: %+v", got)
	}

	// Changed, to two whole days: Google is given days, the last not
	// included, and the wall has the new words.
	change := fmt.Sprintf("/api/v1/calendar/events/%d", made.EntryID)
	resp = apitest.Do(t, env.AsParent(t), http.MethodPut, change, wire.CalendarEventInput{
		Title: "Picnic weekend", IsAllDay: true,
		Start: time.Date(2026, 12, 19, 9, 0, 0, 0, central), End: time.Date(2026, 12, 20, 9, 0, 0, 0, central),
	})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.CalendarEvent](t, resp); got.Title != "Picnic weekend" || !got.IsAllDay || got.EntryID != made.EntryID {
		t.Fatalf("the event that was changed: %+v", got)
	}
	wantGoogleWrite(t, fake.writes[len(fake.writes)-1], "PATCH /calendar/v3/calendars/family@group.example.test/events/made-1", map[string]any{
		"summary": "Picnic weekend",
		"start":   map[string]any{"date": "2026-12-19", "dateTime": nil},
		"end":     map[string]any{"date": "2026-12-21", "dateTime": nil},
	})
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, change, wire.CalendarEventInput{
		Title: "Backwards", Start: picnic.End, End: picnic.Start,
	}), http.StatusUnprocessableEntity)

	// What Google refuses is not kept, and says what to do.
	fake.set(func(f *fakeGoogle) { f.status = http.StatusForbidden })
	refused(add("Family", picnic), "Google would not allow it. Connect Google Calendar again under Admin, Integrations, to let the dashboard write.")
	fake.set(func(f *fakeGoogle) { f.status = http.StatusOK })
	if got := week(); len(got) != 2 {
		t.Fatalf("the wall after a refused write: %+v", got)
	}

	// Removed: gone from Google and from the wall. An event Google had all
	// along can be removed the same way.
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete, change, nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete,
		fmt.Sprintf("/api/v1/calendar/events/%d", week()["Soccer practice"].EntryID), nil), http.StatusNoContent)
	if last := fake.writes[len(fake.writes)-1]; last != "DELETE /calendar/v3/calendars/family@group.example.test/events/e-soccer " {
		t.Fatalf("what Google was given: %s", last)
	}
	if got := week(); len(got) != 0 {
		t.Fatalf("the wall after removing: %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete, change, nil), http.StatusNotFound)

	// Each write is in the log with who made it and the call to Google.
	logged := apitest.Decode[wire.LogList](t, apitest.Do(t, env.AsParent(t), http.MethodGet,
		"/api/v1/logs?module=calendar&kind=add-calendar-event&level=info", nil)).Entries
	if len(logged) != 1 || logged[0].Actor.Kind != "person" || len(logged[0].Calls) != 1 ||
		logged[0].Calls[0].Request != "POST www.googleapis.com/calendar/v3/calendars/family@group.example.test/events" {
		t.Fatalf("the write in the log: %+v", logged)
	}

	// And each read says what it changed, thing by thing: the calendars it
	// found, then the event of the one that was shown. It was shown with
	// only its times first, so its words stay out of the log.
	said := []string{}
	for _, entry := range apitest.Decode[wire.LogList](t, apitest.Do(t, env.AsParent(t), http.MethodGet,
		"/api/v1/logs?module=calendar&kind=sync&level=info,debug&limit=500", nil)).Entries {
		for _, c := range entry.Changes {
			said = append(said, c.Did+" "+c.What+" "+c.Name+" in "+c.In)
		}
	}
	for _, want := range []string{
		"added calendar Family in ", "added calendar Holidays in ", "added event Busy in Family",
	} {
		if !slices.Contains(said, want) {
			t.Fatalf("the reads changed %v, without %q", said, want)
		}
	}
	if slices.Contains(said, "added event Soccer practice in Family") {
		t.Fatalf("the read of a busy calendar named its events: %v", said)
	}

	// An event that repeats is written with its rule and where the household
	// lives, and comes back as its occurrences. One is removed on its own;
	// the series goes whole when that is what was asked.
	fake.set(func(f *fakeGoogle) {
		f.events["family@group.example.test"], f.changes["family@group.example.test"] = "", ""
	})
	weekly := picnic
	weekly.Title, weekly.Repeats, weekly.RepeatCount = "Swim lesson", "weekly", 2
	resp = add("Family", weekly)
	apitest.WantStatus(t, resp, http.StatusOK)
	first := apitest.Decode[wire.CalendarEvent](t, resp)
	if !first.IsRepeating || first.Title != "Swim lesson" || !first.Start.Equal(picnic.Start) {
		t.Fatalf("the first of the series: %+v", first)
	}
	var rule string
	fake.set(func(f *fakeGoogle) { rule = f.writes[len(f.writes)-1] })
	if !strings.Contains(rule, `"recurrence":["RRULE:FREQ=WEEKLY;COUNT=2"]`) || !strings.Contains(rule, `"timeZone":"America/Chicago"`) {
		t.Fatalf("what Google was given for a series: %s", rule)
	}
	lessons := func() []wire.CalendarEvent {
		t.Helper()
		return apitest.Decode[wire.CalendarEventList](t, apitest.Do(t, env.AsDevice(t), http.MethodGet,
			"/api/v1/calendar/events?from=2026-12-14&to=2027-01-10", nil)).Events
	}
	both := lessons()
	if len(both) != 2 || !both[1].IsRepeating || both[1].Start.Sub(both[0].Start) != 7*24*time.Hour {
		t.Fatalf("the series on the wall: %+v", both)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete,
		fmt.Sprintf("/api/v1/calendar/events/%d", both[0].EntryID), nil), http.StatusNoContent)
	fake.set(func(f *fakeGoogle) { rule = f.writes[len(f.writes)-1] })
	if !strings.HasSuffix(rule, "_1 ") || len(lessons()) != 1 {
		t.Fatalf("after removing one occurrence: %s, %+v", rule, lessons())
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete,
		fmt.Sprintf("/api/v1/calendar/events/%d?series=true", both[1].EntryID), nil), http.StatusNoContent)
	fake.set(func(f *fakeGoogle) { rule = f.writes[len(f.writes)-1] })
	if strings.Contains(rule, "_") || !strings.HasPrefix(rule, "DELETE ") || len(lessons()) != 0 {
		t.Fatalf("after removing the series: %s, %+v", rule, lessons())
	}

	// Where it is and its notes are written with it. A change that leaves
	// them as they are does not send them again: what is kept of a long
	// note is its beginning, and sending that back would cut Google's.
	last := func() string {
		t.Helper()
		var said string
		fake.set(func(f *fakeGoogle) { said = f.writes[len(f.writes)-1] })
		return said
	}
	fake.set(func(f *fakeGoogle) {
		f.events["family@group.example.test"], f.changes["family@group.example.test"] = "", ""
	})
	show("Alex", "everything")
	party := picnic
	park, cake := "The park", "Bring a cake"
	party.Title, party.Location, party.Notes = "Party", &park, &cake
	resp = add("Alex", party)
	apitest.WantStatus(t, resp, http.StatusOK)
	thrown := apitest.Decode[wire.CalendarEvent](t, resp)
	about := func(id int64) wire.CalendarEventDetail {
		t.Helper()
		one := apitest.Do(t, env.AsDevice(t), http.MethodGet, fmt.Sprintf("/api/v1/calendar/events/%d", id), nil)
		apitest.WantStatus(t, one, http.StatusOK)
		return apitest.Decode[wire.CalendarEventDetail](t, one)
	}
	if got := about(thrown.EntryID); got.Location != "The park" || got.Notes != "Bring a cake" || got.Event.Title != "Party" ||
		!strings.Contains(last(), `"location":"The park"`) || !strings.Contains(last(), `"description":"Bring a cake"`) {
		t.Fatalf("an event with a place: %+v, %s", thrown, last())
	}
	set := func(id int64, query string, in wire.CalendarEventInput) *http.Response {
		t.Helper()
		return apitest.Do(t, env.AsParent(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/events/%d%s", id, query), in)
	}
	party.Title = "Birthday party"
	apitest.WantStatus(t, set(thrown.EntryID, "", party), http.StatusOK)
	if strings.Contains(last(), "location") || strings.Contains(last(), "description") {
		t.Fatalf("a change that left the place alone sent it: %s", last())
	}

	// To another calendar of the same account: Google moves it, and it is
	// on the wall once, on the calendar it went to.
	party.FeedID = feeds["Family"].ID
	resp = set(thrown.EntryID, "", party)
	apitest.WantStatus(t, resp, http.StatusOK)
	moved := apitest.Decode[wire.CalendarEvent](t, resp)
	var moves []string
	fake.set(func(f *fakeGoogle) { moves = f.writes[len(f.writes)-2:] })
	if !strings.HasPrefix(moves[0], "POST /calendar/v3/calendars/alex@example.test/events/") ||
		!strings.Contains(moves[0], "/move ") ||
		!strings.HasPrefix(moves[1], "PATCH /calendar/v3/calendars/family@group.example.test/events/") ||
		moved.Title != "Birthday party" || !moved.IsFamily || len(lessons()) != 1 {
		t.Fatalf("a move: %v, %+v, on the wall %+v", moves, moved, lessons())
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodDelete,
		fmt.Sprintf("/api/v1/calendar/events/%d", moved.EntryID), nil), http.StatusNoContent)

	// Every occurrence at once: the event they are occurrences of is what
	// changes, by as much as the one that was named would. An hour later
	// for the second is an hour later for the first.
	fake.set(func(f *fakeGoogle) {
		f.events["family@group.example.test"], f.changes["family@group.example.test"] = "", ""
	})
	apitest.WantStatus(t, add("Family", weekly), http.StatusOK)
	both = lessons()
	later := weekly
	later.Repeats, later.RepeatCount, later.Title = "", 0, "Swim squad"
	later.Start, later.End = both[1].Start.Add(time.Hour), both[1].End.Add(time.Hour)
	if got := apitest.WantProblem(t, set(thrown.EntryID, "?series=true", later), http.StatusNotFound); got == "" {
		t.Fatal("a series change to an event that is gone said nothing")
	}
	apitest.WantStatus(t, set(both[1].EntryID, "?series=true", later), http.StatusOK)
	if said := last(); !strings.HasPrefix(said, "PATCH ") || strings.Contains(said, "_2 ") ||
		!strings.Contains(said, `"summary":"Swim squad"`) || !strings.Contains(said, `"dateTime":"2026-12-19T13:00:00-06:00"`) ||
		!strings.Contains(said, `"timeZone":"America/Chicago"`) {
		t.Fatalf("what Google was given for the whole series: %s", said)
	}
	// The occurrences are kept afresh, each once: Google names one by when
	// it starts, so a series that moved comes back under new names.
	if both = lessons(); len(both) != 2 || both[1].Title != "Swim squad" {
		t.Fatalf("the series after it moved: %+v", both)
	}
	party.FeedID = feeds["Alex"].ID
	if got := apitest.WantProblem(t, set(both[1].EntryID, "", party), http.StatusUnprocessableEntity); got != "A repeating event stays on its calendar." {
		t.Fatalf("moving one occurrence: %q", got)
	}

	// How it repeats is told in the details, and changed with the series.
	// A repeat that was set on one occurrence alone is refused.
	if got := about(both[1].EntryID); got.Repeats != "weekly" || got.RepeatCount != 2 {
		t.Fatalf("the details of an occurrence: %+v", got)
	}
	again := later
	again.Repeats = "daily"
	if got := apitest.WantProblem(t, set(both[1].EntryID, "", again), http.StatusUnprocessableEntity); got !=
		"How an event repeats is changed for every occurrence, not one. Change the whole series." {
		t.Fatalf("a repeat for one occurrence: %q", got)
	}
	again.Repeats = ""
	again.ClearRepeat = true
	if got := apitest.WantProblem(t, set(both[1].EntryID, "", again), http.StatusUnprocessableEntity); got !=
		"How an event repeats is changed for every occurrence, not one. Change the whole series." {
		t.Fatalf("a clear for one occurrence: %q", got)
	}
	again.Repeats = "daily"
	if got := apitest.WantProblem(t, set(both[1].EntryID, "?series=true", again), http.StatusUnprocessableEntity); got !=
		"Clear the repeat or set one, not both." {
		t.Fatalf("a clear beside a rule: %q", got)
	}
	again.ClearRepeat = false
	again.Repeats, again.RepeatCount = "monthly", 12
	apitest.WantStatus(t, set(both[1].EntryID, "?series=true", again), http.StatusOK)
	if said := last(); !strings.Contains(said, `"recurrence":["RRULE:FREQ=MONTHLY;COUNT=12"]`) {
		t.Fatalf("what Google was given for a new rule: %s", said)
	}
	both = lessons()
	if got := about(both[0].EntryID); len(both) != 2 || got.Repeats != "monthly" || got.RepeatCount != 12 {
		t.Fatalf("after the rule changed: %+v, %+v", got, both)
	}
	// A health calendar holds back how its events repeat, as it holds back
	// the rest of the details, from every reader.
	health := true
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", feeds["Family"].ID),
		wire.CalendarFeedInput{Shows: "everything", IsHealth: &health}), http.StatusOK)
	for name, c := range map[string]*apitest.Client{
		"parent": env.AsParent(t), "bare wall": env.AsDevice(t), "read token": env.AsService(t, auth.ScopeRead),
		"write token": env.AsService(t, auth.ScopeWrite), "admin token": env.AsService(t, auth.ScopeAdmin),
	} {
		one := apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/calendar/events/%d", both[0].EntryID), nil)
		apitest.WantStatus(t, one, http.StatusOK)
		if got := apitest.Decode[wire.CalendarEventDetail](t, one); got.Repeats != "" || got.RepeatCount != 0 || got.Event.Title != "Appointment" {
			t.Fatalf("a health event's repeat, as the %s: %+v", name, got)
		}
	}
	health = false
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, fmt.Sprintf("/api/v1/calendar/feeds/%d", feeds["Family"].ID),
		wire.CalendarFeedInput{Shows: "everything", IsHealth: &health}), http.StatusOK)
	// Left out, how it repeats stays as it is.
	again.Repeats, again.RepeatCount = "", 0
	apitest.WantStatus(t, set(both[0].EntryID, "?series=true", again), http.StatusOK)
	if strings.Contains(last(), "recurrence") {
		t.Fatalf("a change that left the rule alone sent it: %s", last())
	}
	// Stopped: one event is left, which no longer repeats.
	again.Repeats = "never"
	resp = set(lessons()[0].EntryID, "?series=true", again)
	apitest.WantStatus(t, resp, http.StatusOK)
	if said := last(); !strings.Contains(said, `"recurrence":null`) {
		t.Fatalf("what Google was given to stop it: %s", said)
	}
	if one := lessons(); len(one) != 1 || one[0].IsRepeating || about(one[0].EntryID).Repeats != "" {
		t.Fatalf("after it stopped repeating: %+v", one)
	}
	// An event that happens once starts repeating from itself.
	single := lessons()[0]
	again.Repeats, again.RepeatCount = "weekly", 2
	apitest.WantStatus(t, set(single.EntryID, "", again), http.StatusOK)
	if said := last(); !strings.Contains(said, `"recurrence":["RRULE:FREQ=WEEKLY;COUNT=2"]`) {
		t.Fatalf("what Google was given to start a repeat: %s", said)
	}
	if two := lessons(); len(two) != 2 || !two[0].IsRepeating || about(two[0].EntryID).Repeats != "weekly" {
		t.Fatalf("after it started repeating: %+v", two)
	}
	// Cleared by name, it is the same as "never".
	again.Repeats, again.RepeatCount, again.ClearRepeat = "", 0, true
	apitest.WantStatus(t, set(lessons()[0].EntryID, "?series=true", again), http.StatusOK)
	if said := last(); !strings.Contains(said, `"recurrence":null`) {
		t.Fatalf("what Google was given to clear it: %s", said)
	}
	if one := lessons(); len(one) != 1 || one[0].IsRepeating {
		t.Fatalf("after it was cleared: %+v", one)
	}
	again.ClearRepeat = false
	again.Repeats, again.RepeatCount = "weekly", 2
	apitest.WantStatus(t, set(lessons()[0].EntryID, "", again), http.StatusOK)
	// Its rule names no day, so it reads back on its first day's weekday.
	chicago, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := about(lessons()[0].EntryID).RepeatLabel, "Every week on "+lessons()[0].Start.In(chicago).Weekday().String()[:3]+", 2 times"; got != want {
		t.Fatalf("the words of a plain weekly rule, read after its write = %q, want %q", got, want)
	}
	// A full rule goes to Google whole, its last day the end of that day
	// where the household lives, and reads back as itself and its words.
	// The old words are left out of a rule they cannot say; a read sent
	// back as it came is a valid write, and words that say something else
	// are refused.
	two := lessons()
	again.Repeats, again.RepeatCount = "", 0
	again.Repeat = &wire.Repeat{Every: "week", Interval: 2, Weekdays: 1 | 4, EndsOn: "2027-06-30"}
	apitest.WantStatus(t, set(two[0].EntryID, "?series=true", again), http.StatusOK)
	if said := last(); !strings.Contains(said, `"recurrence":["RRULE:FREQ=WEEKLY;INTERVAL=2;BYDAY=MO,WE;UNTIL=20270701T045959Z"]`) {
		t.Fatalf("what Google was given for a full rule: %s", said)
	}
	full := about(lessons()[0].EntryID)
	if full.Repeat == nil || *full.Repeat != *again.Repeat || full.RepeatLabel != "Every 2 weeks on Mon, Wed, until Jun 30, 2027" ||
		full.Repeats != "" || full.RepeatCount != 0 {
		t.Fatalf("the details of a full rule: %+v", full)
	}
	again.Repeat, again.Repeats, again.RepeatCount = full.Repeat, full.Repeats, full.RepeatCount
	apitest.WantStatus(t, set(lessons()[0].EntryID, "?series=true", again), http.StatusOK)
	again.Repeats = "weekly"
	if got := apitest.WantProblem(t, set(lessons()[0].EntryID, "?series=true", again), http.StatusUnprocessableEntity); got !=
		"Repeats says something different from the rule sent with it." {
		t.Fatalf("old words that say something else: %q", got)
	}
	again.Repeat, again.Repeats = nil, ""

	// What Google says about an event is read with it: where, the notes,
	// its page, and who is invited. Not for a calendar that shows only its
	// times.
	fake.set(func(f *fakeGoogle) {
		f.changes["family@group.example.test"] = `{"id":"e-dinner","status":"confirmed","etag":"\"1\"","summary":"Dinner",
			"location":"Luigi's",
			"description":"<p>Table for <b>six</b> &amp; a high chair</p><ul><li>Bring wine</li></ul><a href=\"https://menu.example.test\">Menu</a><script>alert(1)</script> Call <sam@example.test>",
			"htmlLink":"https://calendar.example.test/e-dinner",
			"start":{"dateTime":"2026-12-20T18:00:00-06:00"},"end":{"dateTime":"2026-12-20T20:00:00-06:00"},
			"attendees":[{"displayName":"Jo","email":"jo@example.test","responseStatus":"accepted"},
				{"email":"sam@example.test","responseStatus":"needsAction"},
				{"displayName":"Back room","resource":true,"responseStatus":"accepted"}]}`
		f.events["family@group.example.test"] = f.changes["family@group.example.test"]
	})
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/google_calendar/sync", nil),
		http.StatusOK)
	dinner := func() wire.CalendarEvent {
		t.Helper()
		for _, e := range lessons() {
			if e.Start.Day() == 20 || e.Start.Day() == 21 {
				return e
			}
		}
		t.Fatalf("dinner is not on the wall: %+v", lessons())
		return wire.CalendarEvent{}
	}
	// The notes are words alone, whatever markup Google held them in, and
	// a guest Google has no name for goes by the front of their address.
	if got := about(dinner().EntryID); got.Location != "Luigi's" || got.Link == "" ||
		got.Notes != "Table for six & a high chair\n\n- Bring wine\nMenu (https://menu.example.test) Call <sam@example.test>" ||
		!slices.Equal(got.Guests, []wire.CalendarGuest{{Name: "Jo", Response: "yes"}, {Name: "sam", Response: "waiting"}}) {
		t.Fatalf("what is read about an event: %+v", got)
	}
	show("Family", "busy")
	if got := about(dinner().EntryID); got.Location+got.Notes+got.Link != "" || len(got.Guests) != 0 || got.Event.Title != "Busy" {
		t.Fatalf("a calendar that shows only its times said more: %+v", got)
	}
}

// The events answer says which parents' Google calendars are missing: one
// who never connected, one who is connected, and one whose connection has
// failed. It says nothing else about them.
func TestTheEventsSayWhoseCalendarIsNotConnected(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	ctx := t.Context()
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	read := func() (wire.CalendarEventList, string) {
		t.Helper()
		resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/calendar/events", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		var list wire.CalendarEventList
		if err := json.Unmarshal(raw, &list); err != nil {
			t.Fatal(err)
		}
		return list, string(raw)
	}
	want := func(label string, got []wire.CalendarNotConnected, expect ...wire.CalendarNotConnected) {
		t.Helper()
		if !slices.Equal(got, append([]wire.CalendarNotConnected{}, expect...)) {
			t.Fatalf("%s: %+v, want %+v", label, got, expect)
		}
	}

	list, _ := read()
	want("nobody connected", list.NotConnected,
		wire.CalendarNotConnected{PersonID: alex, Reason: "never"},
		wire.CalendarNotConnected{PersonID: jo, Reason: "never"})

	connect := func(person int64) store.IntegrationAccount {
		t.Helper()
		a, err := env.DB.IntegrationAccountSave(ctx, calendar.Google, person, "sealed-secret-value", "", false)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	connect(alex)
	jAccount := connect(jo)
	if list, _ = read(); len(list.NotConnected) != 0 {
		t.Fatalf("both connected: %+v", list.NotConnected)
	}

	if err := env.DB.IntegrationAccountChecked(ctx, jAccount.ID, "It needs connecting again.", "jo@example.test"); err != nil {
		t.Fatal(err)
	}
	list, raw := read()
	want("Jo lost", list.NotConnected, wire.CalendarNotConnected{PersonID: jo, Reason: "lost"})
	for _, secret := range []string{"sealed-secret-value", "example.test", "connecting again"} {
		if strings.Contains(raw, secret) {
			t.Fatalf("the answer carries %q: %s", secret, raw)
		}
	}

	if err := env.DB.IntegrationAccountChecked(ctx, jAccount.ID, "", ""); err != nil {
		t.Fatal(err)
	}
	if list, _ = read(); len(list.NotConnected) != 0 {
		t.Fatalf("recovered: %+v", list.NotConnected)
	}
}

// wantGoogleWrite checks a recorded write ("METHOD path body") by what it
// says: the request line and the JSON the body decodes to, not its bytes.
func wantGoogleWrite(t *testing.T, got, line string, body map[string]any) {
	t.Helper()
	head, raw, ok := strings.Cut(got, " {")
	if !ok || head != line {
		t.Fatalf("what Google was given: %q, want %q", got, line)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte("{"+raw), &decoded); err != nil || !reflect.DeepEqual(decoded, body) {
		t.Fatalf("what Google was given: %v (%v), want %v", decoded, err, body)
	}
}
