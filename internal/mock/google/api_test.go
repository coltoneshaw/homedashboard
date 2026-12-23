package google_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/mock/google"
)

// client is a caller of the stand-in with an access token bought the way the
// app buys one.
type client struct {
	t      *testing.T
	server *httptest.Server
	token  string
}

func signedIn(t *testing.T, account string) *client {
	t.Helper()
	server := httptest.NewServer(google.New(func() time.Time { return apitest.Now }))
	t.Cleanup(server.Close)
	c := &client{t: t, server: server}
	c.start(account, "http://wall.test/back")
	resp := c.form(url.Values{
		"grant_type": {"authorization_code"}, "code": {google.CodeFor(account)}, "redirect_uri": {"http://wall.test/back"},
		"client_id": {google.ClientID}, "client_secret": {google.ClientSecret},
	})
	var got struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	c.decode(resp, http.StatusOK, &got)
	if got.AccessToken == "" || got.RefreshToken != google.RefreshFor(account) || got.ExpiresIn != 3600 {
		t.Fatalf("what the code bought: %+v", got)
	}
	c.token = got.AccessToken
	return c
}

func (c *client) form(values url.Values) *http.Response {
	c.t.Helper()
	resp, err := c.server.Client().PostForm(c.server.URL+"/token", values)
	if err != nil {
		c.t.Fatal(err)
	}
	return resp
}

func (c *client) decode(resp *http.Response, want int, into any) {
	c.t.Helper()
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != want {
		c.t.Fatalf("answered %d, want %d: %s", resp.StatusCode, want, raw)
	}
	if into != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, into); err != nil {
			c.t.Fatalf("%v: %s", err, raw)
		}
	}
}

// call sends a request with the account's token, and decodes the answer.
func (c *client) call(method, path, body string, want int, into any) {
	c.t.Helper()
	req, err := http.NewRequestWithContext(c.t.Context(), method, c.server.URL+"/calendar/v3"+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.server.Client().Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	c.decode(resp, want, into)
}

type events struct {
	Items []struct {
		ID, Status, Summary string
		RecurringEventID    string
	}
	NextPageToken string
	NextSyncToken string
}

const (
	window = "singleEvents=true&timeMin=2026-12-01T00:00:00Z&timeMax=2027-02-01T00:00:00Z"
	family = "/calendars/family@group.example.test/events"
)

// A read pages, tells where to start next, and a sync token brings back only
// what changed since, deletions included.
func TestEventsReadWithPagingAndSyncTokens(t *testing.T) {
	t.Parallel()
	c := signedIn(t, "alex")
	var all events
	c.call(http.MethodGet, family+"?"+window+"&maxResults=2500", "", http.StatusOK, &all)
	if len(all.Items) < 20 || all.NextPageToken != "" || !strings.HasPrefix(all.NextSyncToken, "mock-sync-") {
		t.Fatalf("a whole read: %d items, %+v", len(all.Items), all)
	}

	// Pages of five end on the same events, each page naming the next.
	var seen []string
	token := ""
	for pages := 0; ; pages++ {
		if pages > 100 {
			t.Fatal("paging does not end")
		}
		var page events
		c.call(http.MethodGet, family+"?"+window+"&maxResults=5&pageToken="+token, "", http.StatusOK, &page)
		for _, item := range page.Items {
			seen = append(seen, item.ID)
		}
		if token = page.NextPageToken; token == "" {
			if page.NextSyncToken != all.NextSyncToken {
				t.Fatalf("the last page's sync token is %q, want %q", page.NextSyncToken, all.NextSyncToken)
			}
			break
		}
		if len(page.Items) != 5 || page.NextSyncToken != "" {
			t.Fatalf("a page that is not the last: %+v", page)
		}
	}
	if len(seen) != len(all.Items) {
		t.Fatalf("paged %d events, whole is %d", len(seen), len(all.Items))
	}

	// A change, a new event, and a deletion: only they come back.
	var made struct{ ID string }
	c.call(http.MethodPost, family, `{"summary":"Picnic","start":{"date":"2026-12-20","dateTime":null},"end":{"date":"2026-12-21","dateTime":null}}`, http.StatusOK, &made)
	c.call(http.MethodPatch, family+"/seed-groceries", `{"summary":"Grocery run","start":{"date":null,"dateTime":"2026-12-14T17:00:00Z"},"end":{"date":null,"dateTime":"2026-12-14T17:30:00Z"}}`, http.StatusOK, nil)
	c.call(http.MethodDelete, family+"/seed-dentist", "", http.StatusNoContent, nil)
	var changed events
	c.call(http.MethodGet, family+"?singleEvents=true&syncToken="+all.NextSyncToken, "", http.StatusOK, &changed)
	got := map[string]string{}
	for _, item := range changed.Items {
		got[item.ID] = item.Status + " " + item.Summary
	}
	want := map[string]string{made.ID: "confirmed Picnic", "seed-groceries": "confirmed Grocery run", "seed-dentist": "cancelled Dentist, Wren"}
	if len(got) != len(want) {
		t.Fatalf("what changed: %v", got)
	}
	for id, what := range want {
		if got[id] != what {
			t.Fatalf("%s is %q, want %q (%v)", id, got[id], what, got)
		}
	}
	// Read again with that token, nothing changed.
	var none events
	c.call(http.MethodGet, family+"?singleEvents=true&syncToken="+changed.NextSyncToken, "", http.StatusOK, &none)
	if len(none.Items) != 0 {
		t.Fatalf("nothing changed, yet: %+v", none.Items)
	}
	// A token that was never given is no good.
	c.call(http.MethodGet, family+"?singleEvents=true&syncToken=mock-sync-99999", "", http.StatusGone, nil)
	// The changes since a moment ago are the same, with cancelled ones shown on asking.
	var recent events
	c.call(http.MethodGet, family+"?"+window+"&showDeleted=true&updatedMin="+apitest.Now.Add(-time.Minute).Format(time.RFC3339), "", http.StatusOK, &recent)
	if len(recent.Items) != len(all.Items)+1 {
		// Every seed event was made at that moment, and the new one with them.
		t.Fatalf("changes since a moment ago: %d, whole was %d", len(recent.Items), len(all.Items))
	}
}

// A repeating event is read as each occurrence, and writing to one
// occurrence or to the whole does what Google does.
func TestRepeatingEventsAreWrittenOut(t *testing.T) {
	t.Parallel()
	c := signedIn(t, "alex")
	var series events
	c.call(http.MethodGet, family+"?"+window, "", http.StatusOK, &series)
	var dinners []string
	for _, item := range series.Items {
		if item.RecurringEventID == "seed-dinner" {
			dinners = append(dinners, item.ID)
		}
	}
	if len(dinners) < 6 {
		t.Fatalf("occurrences of the family dinner: %v", dinners)
	}
	// One is cancelled on its own, one is renamed; the rest stay.
	c.call(http.MethodDelete, family+"/"+dinners[1], "", http.StatusNoContent, nil)
	c.call(http.MethodPatch, family+"/"+dinners[2], `{"summary":"Birthday dinner"}`, http.StatusOK, nil)
	c.call(http.MethodDelete, family+"/"+dinners[1], "", http.StatusGone, nil)
	var after events
	c.call(http.MethodGet, family+"?"+window, "", http.StatusOK, &after)
	titles := map[string]string{}
	for _, item := range after.Items {
		titles[item.ID] = item.Summary
	}
	if _, there := titles[dinners[1]]; there || titles[dinners[2]] != "Birthday dinner" || titles[dinners[0]] != "Family dinner" {
		t.Fatalf("after changing two occurrences: %q %q %q", titles[dinners[0]], titles[dinners[1]], titles[dinners[2]])
	}
	// The whole stops repeating: the occurrences go and one event is left.
	c.call(http.MethodPatch, family+"/seed-dinner", `{"recurrence":null}`, http.StatusOK, nil)
	var stopped events
	// The first dinner was three weeks back, before the window the others use.
	c.call(http.MethodGet, family+"?singleEvents=true&timeMin=2026-11-01T00:00:00Z&timeMax=2027-02-01T00:00:00Z", "", http.StatusOK, &stopped)
	count := 0
	for _, item := range stopped.Items {
		if item.ID == "seed-dinner" {
			count++
		}
		if item.RecurringEventID == "seed-dinner" {
			t.Fatalf("an occurrence is left: %+v", item)
		}
	}
	if count != 1 {
		t.Fatalf("the event that is left is there %d times", count)
	}
}

// Who may do what: a call with no token, a stale one, another account's
// calendar, a calendar only to be read, and a secret that is not the made-up
// one are all refused.
func TestTheStandInRefuses(t *testing.T) {
	t.Parallel()
	jo := signedIn(t, "jo")
	for _, tc := range []struct {
		name, method, path, body string
		want                     int
	}{
		{"a calendar that is Alex's alone", http.MethodGet, "/calendars/alex@example.test/events?" + window, "", http.StatusNotFound},
		{"a calendar to read only", http.MethodPost, "/calendars/wren@example.test/events", `{"summary":"x","start":{"date":"2026-12-20"},"end":{"date":"2026-12-21"}}`, http.StatusForbidden},
		{"an end before the start", http.MethodPost, family, `{"summary":"x","start":{"date":"2026-12-22"},"end":{"date":"2026-12-21"}}`, http.StatusBadRequest},
		{"a start that is both a day and an instant", http.MethodPost, family, `{"summary":"x","start":{"date":"2026-12-20","dateTime":"2026-12-20T10:00:00Z"},"end":{"date":"2026-12-21"}}`, http.StatusBadRequest},
		{"an event that is not there", http.MethodPatch, family + "/nope", `{"summary":"x"}`, http.StatusNotFound},
		{"a read that is not single events", http.MethodGet, family, "", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			jo.call(tc.method, tc.path, tc.body, tc.want, nil)
		})
	}
	var list struct {
		Items []struct{ ID, AccessRole string }
	}
	jo.call(http.MethodGet, "/users/me/calendarList", "", http.StatusOK, &list)
	if len(list.Items) != 4 || list.Items[0].ID != "jo@example.test" {
		t.Fatalf("Jo's calendars: %+v", list.Items)
	}

	// A token that was replaced is no longer taken.
	old := jo.token
	resp := jo.form(url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {google.RefreshFor("jo")}, "client_id": {google.ClientID}, "client_secret": {google.ClientSecret},
	})
	var fresh struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	jo.decode(resp, http.StatusOK, &fresh)
	if fresh.RefreshToken != "" || fresh.AccessToken == old {
		t.Fatalf("a refresh gave %+v", fresh)
	}
	jo.call(http.MethodGet, "/users/me/calendarList", "", http.StatusUnauthorized, nil)
	jo.token = fresh.AccessToken
	jo.call(http.MethodGet, "/users/me/calendarList", "", http.StatusOK, nil)

	for name, values := range map[string]url.Values{
		"a real secret":        {"grant_type": {"refresh_token"}, "refresh_token": {google.RefreshFor("jo")}, "client_id": {google.ClientID}, "client_secret": {"a-real-secret"}},
		"no secret":            {"grant_type": {"refresh_token"}, "refresh_token": {google.RefreshFor("jo")}, "client_id": {google.ClientID}},
		"another's refresh":    {"grant_type": {"refresh_token"}, "refresh_token": {"mock-refresh-nobody"}, "client_id": {google.ClientID}, "client_secret": {google.ClientSecret}},
		"a code that is wrong": {"grant_type": {"authorization_code"}, "code": {"nope"}, "redirect_uri": {"http://wall.test"}, "client_id": {google.ClientID}, "client_secret": {google.ClientSecret}},
	} {
		resp := jo.form(values)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s answered %d", name, resp.StatusCode)
		}
	}
}

// start signs the account in, as the browser does, saying where to send it back.
func (c *client) start(account, redirect string) {
	c.t.Helper()
	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(c.t.Context(), http.MethodGet,
		c.server.URL+"/o/oauth2/v2/auth?response_type=code&client_id="+google.ClientID+"&account="+account+"&redirect_uri="+url.QueryEscape(redirect), http.NoBody)
	if err != nil {
		c.t.Fatal(err)
	}
	resp, err := noFollow.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		c.t.Fatalf("sign-in answered %d", resp.StatusCode)
	}
}
