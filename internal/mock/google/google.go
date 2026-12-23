// Package google is a stand-in for Google Calendar that anyone can run: the
// sign-in address, the token endpoint and the calendar API that
// internal/calendar reads and writes, over made-up data (data.go) kept in
// memory. It holds no real id, secret or token, and nothing in it reaches
// the internet. Run it with `make mock` and point the server at it with
// MOCK_GOOGLE_URL.
//
// It answers as Google does where the reader depends on it: an access token
// is the latest one given to its account, and a refresh token is never
// replaced, as Google's is not. Restarting it forgets every token and every
// event that was written, so a connection made before needs connecting again.
//
// Two accounts can sign in, Alex and Jo, and each sees the calendars of the
// sample family that were shared with them. An event that is written, changed
// or deleted is kept in memory and read back, on a whole read, on a read of
// what changed since (updatedMin), or with a sync token.
package google

import (
	"cmp"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	calendarmod "github.com/coltoneshaw/homedashboard/internal/calendar"
)

// ClientID and ClientSecret are the only ones the stand-in accepts. The app
// uses them in place of the environment's whenever it is rerouted here, so a
// real secret is never sent to a stand-in.
const (
	ClientID     = calendarmod.StandInClientID
	ClientSecret = calendarmod.StandInClientSecret
)

// Scope is what every token is granted.
const Scope = "https://www.googleapis.com/auth/calendar.calendarlist.readonly https://www.googleapis.com/auth/calendar.events"

// ScopeReadOnly is what a parent grants who unticks the events box on
// Google's consent screen.
const ScopeReadOnly = "https://www.googleapis.com/auth/calendar.calendarlist.readonly"

// ReadOnlySuffix is added to a code to say the person did not allow events
// to be written. The sign-in page adds it when its address says events=no.
const ReadOnlySuffix = "-readonly"

// CodeFor is the code the sign-in page sends the browser back with for an
// account, and RefreshFor the refresh token it buys. Both are lasting.
func CodeFor(account string) string { return "mock-code-" + account }

// RefreshFor is the refresh token of an account.
func RefreshFor(account string) string { return "mock-refresh-" + account }

// Mock is the stand-in Google Calendar.
type Mock struct {
	now func() time.Time
	mux *http.ServeMux

	mu sync.Mutex
	// access is each account's current access token: the one given last.
	access map[string]string
	// sentTo is the redirect_uri each account's sign-in was started with,
	// which its code must be traded with.
	sentTo map[string]string
	// readOnly is each account that granted no write of events: its token
	// carries the narrower scope and Google refuses its writes.
	readOnly map[string]bool
	issued   int
	// calendars is every calendar by id, and seq counts the changes made to
	// events, so a read can ask for what is newer than it saw.
	calendars map[string]*calendar
	seq       int
	// next numbers the events that are made.
	next int
}

// New is a stand-in Google Calendar whose events are dated from the day now
// gives.
func New(now func() time.Time) http.Handler {
	m := &Mock{now: now, mux: http.NewServeMux(), access: map[string]string{}, sentTo: map[string]string{}, readOnly: map[string]bool{}}
	m.seed(now())
	m.mux.HandleFunc("GET /o/oauth2/v2/auth", m.authorize)
	m.mux.HandleFunc("POST /token", m.token)
	m.mux.HandleFunc("GET /calendar/v3/users/me/calendarList", m.api(m.calendarList))
	m.mux.HandleFunc("GET /calendar/v3/calendars/{calendar}/events", m.api(m.list))
	m.mux.HandleFunc("POST /calendar/v3/calendars/{calendar}/events", m.api(m.insert))
	m.mux.HandleFunc("GET /calendar/v3/calendars/{calendar}/events/{event}", m.api(m.get))
	m.mux.HandleFunc("PATCH /calendar/v3/calendars/{calendar}/events/{event}", m.api(m.patch))
	m.mux.HandleFunc("PUT /calendar/v3/calendars/{calendar}/events/{event}", m.api(m.patch))
	m.mux.HandleFunc("DELETE /calendar/v3/calendars/{calendar}/events/{event}", m.api(m.remove))
	m.mux.HandleFunc("POST /calendar/v3/calendars/{calendar}/events/{event}/move", m.api(m.move))
	return m
}

// ServeHTTP answers as Google does.
func (m *Mock) ServeHTTP(w http.ResponseWriter, r *http.Request) { m.mux.ServeHTTP(w, r) }

// chooser is the page a parent sees when the address does not say who is
// signing in.
var chooser = template.Must(template.New("chooser").Parse(`<!doctype html>
<meta charset="utf-8"><title>Sign in (stand-in Google)</title>
<h1>Sign in with Google</h1>
<p>A stand-in with made-up data. Who is signing in?</p>
<ul>{{range .}}<li><a href="{{.Link}}">{{.Name}}</a></li>{{end}}</ul>
`))

// authorize is the page a parent is sent to. Told who is signing in
// (account=alex, or login_hint=alex@example.test) it says yes at once: the
// browser goes straight back with a code and the state it came with.
// Otherwise it asks which account.
func (m *Mock) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	back, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || (back.Scheme != "http" && back.Scheme != "https") || back.Host == "" || q.Get("response_type") != "code" {
		http.Error(w, "the mock Google needs response_type=code and an http redirect_uri", http.StatusBadRequest)
		return
	}
	if q.Get("client_id") != ClientID {
		http.Error(w, "the mock Google does not know that client_id", http.StatusBadRequest)
		return
	}
	who := q.Get("account")
	if who == "" {
		who, _, _ = strings.Cut(q.Get("login_hint"), "@")
	}
	if _, ok := accounts[who]; !ok {
		type choice struct{ Name, Link string }
		var choices []choice
		for _, name := range accountNames {
			next := q
			next.Set("account", name)
			choices = append(choices, choice{Name: strings.ToUpper(name[:1]) + name[1:], Link: "?" + next.Encode()})
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = chooser.Execute(w, choices)
		return
	}
	m.mu.Lock()
	m.sentTo[who] = q.Get("redirect_uri")
	m.mu.Unlock()
	got := back.Query()
	code := CodeFor(who)
	if q.Get("events") == "no" {
		code += ReadOnlySuffix
	}
	got.Set("code", code)
	if state := q.Get("state"); state != "" {
		got.Set("state", state)
	}
	back.RawQuery = got.Encode()
	// The address is the one the app sent; this is a development tool on a loopback port.
	http.Redirect(w, r, back.String(), http.StatusFound) //nolint:gosec // G710: the app's own callback, named by the caller of a development stand-in
}

// token trades the code for tokens, or a refresh token for a new access
// token. Google gives the refresh token once, with the code, and does not
// change it after.
func (m *Mock) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		refuse(w, http.StatusBadRequest, "invalid_request")
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if r.PostForm.Get("client_id") != ClientID || r.PostForm.Get("client_secret") != ClientSecret {
		refuse(w, http.StatusUnauthorized, "invalid_client")
		return
	}
	var who string
	grant := r.PostForm.Get("grant_type")
	switch grant {
	case "authorization_code":
		code := r.PostForm.Get("code")
		readOnly := strings.HasSuffix(code, ReadOnlySuffix)
		who = strings.TrimSuffix(strings.TrimPrefix(code, "mock-code-"), ReadOnlySuffix)
		if code != CodeFor(who)+map[bool]string{true: ReadOnlySuffix}[readOnly] || m.sentTo[who] == "" || r.PostForm.Get("redirect_uri") != m.sentTo[who] {
			who = ""
		} else {
			// A new grant says what was allowed this time.
			m.readOnly[who] = readOnly
		}
	case "refresh_token":
		who = strings.TrimPrefix(r.PostForm.Get("refresh_token"), "mock-refresh-")
		if r.PostForm.Get("refresh_token") != RefreshFor(who) {
			who = ""
		}
	default:
		refuse(w, http.StatusBadRequest, "unsupported_grant_type")
		return
	}
	if _, known := accounts[who]; !known {
		refuse(w, http.StatusBadRequest, "invalid_grant")
		return
	}
	m.issued++
	m.access[who] = fmt.Sprintf("mock-access-%s-%d", who, m.issued)
	scope := Scope
	if m.readOnly[who] {
		scope = ScopeReadOnly
	}
	out := map[string]any{"access_token": m.access[who], "token_type": "Bearer", "expires_in": 3600, "scope": scope}
	if grant == "authorization_code" {
		out["refresh_token"] = RefreshFor(who)
	}
	send(w, http.StatusOK, out)
}

// api lets through only a call that carries the access token its account was
// given last, and runs next as that account with the lock held.
func (m *Mock) api(next func(w http.ResponseWriter, r *http.Request, account string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		for who, token := range m.access {
			if r.Header.Get("Authorization") == "Bearer "+token {
				if r.Method != http.MethodGet && m.readOnly[who] {
					fail(w, http.StatusForbidden, "Insufficient Permission")
					return
				}
				next(w, r, who)
				return
			}
		}
		fail(w, http.StatusUnauthorized, "Invalid Credentials")
	}
}

func (m *Mock) calendarList(w http.ResponseWriter, r *http.Request, account string) {
	grants := accounts[account]
	lo, hi, next := paging(r, len(grants), 250)
	type item struct {
		ID         string `json:"id"`
		Summary    string `json:"summary"`
		AccessRole string `json:"accessRole"`
		Primary    bool   `json:"primary,omitempty"`
	}
	items := make([]item, 0, hi-lo)
	for _, g := range grants[lo:hi] {
		items = append(items, item{ID: g.calendar, Summary: m.calendars[g.calendar].name, AccessRole: g.role, Primary: g.primary})
	}
	send(w, http.StatusOK, map[string]any{"kind": "calendar#calendarList", "items": items, "nextPageToken": next})
}

// paging reads maxResults and pageToken for a list of total items, and gives
// the slice of it to send and the token of the next page, if there is one.
func paging(r *http.Request, total, most int) (lo, hi int, next string) {
	q := r.URL.Query()
	size := most
	if n, err := strconv.Atoi(q.Get("maxResults")); err == nil && n > 0 && n < most {
		size = n
	}
	if n, err := strconv.Atoi(strings.TrimPrefix(q.Get("pageToken"), "mock-page-")); err == nil && n > 0 && n < total {
		lo = n
	}
	hi = min(lo+size, total)
	if hi < total {
		next = "mock-page-" + strconv.Itoa(hi)
	}
	return lo, hi, next
}

// reach is a calendar an account may use, or why not: Google says a calendar
// that is not theirs is not there.
func (m *Mock) reach(w http.ResponseWriter, r *http.Request, account string, write bool) (*calendar, bool) {
	id := r.PathValue("calendar")
	for _, g := range accounts[account] {
		if g.calendar != id {
			continue
		}
		if write && g.role != "owner" && g.role != "writer" {
			fail(w, http.StatusForbidden, "You need to have writer access to this calendar.")
			return nil, false
		}
		return m.calendars[id], true
	}
	fail(w, http.StatusNotFound, "Not Found")
	return nil, false
}

// list answers a read of one calendar's events as the reader asks for them:
// every occurrence on its own (singleEvents), within timeMin and timeMax,
// or only what changed since updatedMin or a sync token, canceled ones
// included then. A page ends with nextPageToken, the last with
// nextSyncToken.
func (m *Mock) list(w http.ResponseWriter, r *http.Request, account string) {
	cal, ok := m.reach(w, r, account, false)
	if !ok {
		return
	}
	q := r.URL.Query()
	if q.Get("singleEvents") != "true" {
		fail(w, http.StatusBadRequest, "the mock Google reads only with singleEvents=true")
		return
	}
	var (
		since   int
		syncing = q.Get("syncToken") != ""
	)
	if syncing {
		n, err := strconv.Atoi(strings.TrimPrefix(q.Get("syncToken"), "mock-sync-"))
		if err != nil || n < 0 || n > m.seq {
			fail(w, http.StatusGone, "Sync token is no longer valid, a full sync is required.")
			return
		}
		since = n
	}
	updatedMin, hasUpdated := time.Time{}, false
	if raw := q.Get("updatedMin"); raw != "" {
		t, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			fail(w, http.StatusBadRequest, "Invalid updatedMin")
			return
		}
		updatedMin, hasUpdated = t, true
	}
	var timeMin, timeMax time.Time
	horizon := m.now().AddDate(2, 0, 0)
	if !syncing {
		for name, into := range map[string]*time.Time{"timeMin": &timeMin, "timeMax": &timeMax} {
			if raw := q.Get(name); raw != "" {
				t, err := time.Parse(time.RFC3339, raw)
				if err != nil {
					fail(w, http.StatusBadRequest, "Invalid "+name)
					return
				}
				*into = t
			}
		}
		if !timeMax.IsZero() {
			horizon = timeMax
		}
	}
	showDeleted := syncing || q.Get("showDeleted") == "true"

	all := cal.singles(horizon)
	kept := all[:0:0]
	for i := range all {
		e := &all[i]
		switch {
		case e.Status == "cancelled" && !showDeleted:
			continue
		case syncing && e.seq <= since:
			continue
		case hasUpdated && e.changed.Before(updatedMin):
			continue
		case !syncing && !e.overlaps(timeMin, timeMax):
			continue
		}
		kept = append(kept, *e)
	}
	slices.SortFunc(kept, func(a, b event) int {
		return cmp.Or(a.begins().Compare(b.begins()), strings.Compare(a.ID, b.ID))
	})
	lo, hi, next := paging(r, len(kept), 2500)
	out := map[string]any{"kind": "calendar#events", "items": kept[lo:hi], "nextPageToken": next}
	if next == "" {
		out["nextSyncToken"] = "mock-sync-" + strconv.Itoa(m.seq)
	}
	send(w, http.StatusOK, out)
}

func (m *Mock) get(w http.ResponseWriter, r *http.Request, account string) {
	cal, ok := m.reach(w, r, account, false)
	if !ok {
		return
	}
	e, found := cal.find(r.PathValue("event"), m.now().AddDate(20, 0, 0))
	if !found {
		fail(w, http.StatusNotFound, "Not Found")
		return
	}
	send(w, http.StatusOK, e)
}

func (m *Mock) insert(w http.ResponseWriter, r *http.Request, account string) {
	cal, ok := m.reach(w, r, account, true)
	if !ok {
		return
	}
	m.next++
	e := &event{ID: fmt.Sprintf("mock-event-%d", m.next), Status: "confirmed"}
	if !m.merge(w, r, e) {
		return
	}
	m.store(cal, e)
	send(w, http.StatusOK, e)
}

// patch changes an event as Google does: what is sent is merged into what is
// there. An occurrence of a repeating event that is changed becomes an
// exception of its own.
func (m *Mock) patch(w http.ResponseWriter, r *http.Request, account string) {
	cal, ok := m.reach(w, r, account, true)
	if !ok {
		return
	}
	id := r.PathValue("event")
	found, exists := cal.find(id, m.now().AddDate(20, 0, 0))
	if !exists || found.Status == "cancelled" {
		fail(w, http.StatusNotFound, "Not Found")
		return
	}
	e := found
	if !m.merge(w, r, &e) {
		return
	}
	if found.Recurrence != nil && (!slices.Equal(e.Recurrence, found.Recurrence) || e.Start != found.Start) {
		// A series that moves or stops repeating is written out again, and
		// each occurrence is named anew.
		cal.dropExceptions(id)
	}
	m.store(cal, &e)
	send(w, http.StatusOK, e)
}

func (m *Mock) remove(w http.ResponseWriter, r *http.Request, account string) {
	cal, ok := m.reach(w, r, account, true)
	if !ok {
		return
	}
	found, exists := cal.find(r.PathValue("event"), m.now().AddDate(20, 0, 0))
	if !exists {
		fail(w, http.StatusNotFound, "Not Found")
		return
	}
	if found.Status == "cancelled" {
		fail(w, http.StatusGone, "Resource has been deleted")
		return
	}
	found.Status = "cancelled"
	m.store(cal, &found)
	w.WriteHeader(http.StatusNoContent)
}

// move takes an event to another calendar the account may write to, keeping
// its id, and leaves a canceled one behind for a reader of the first to see.
func (m *Mock) move(w http.ResponseWriter, r *http.Request, account string) {
	from, ok := m.reach(w, r, account, true)
	if !ok {
		return
	}
	to, ok := m.calendars[r.URL.Query().Get("destination")], false
	for _, g := range accounts[account] {
		if g.calendar == r.URL.Query().Get("destination") && (g.role == "owner" || g.role == "writer") {
			ok = true
		}
	}
	if !ok || to == nil {
		fail(w, http.StatusNotFound, "Not Found")
		return
	}
	found, exists := from.find(r.PathValue("event"), m.now().AddDate(20, 0, 0))
	if !exists || found.Status == "cancelled" || found.Recurrence != nil || found.RecurringEventID != "" {
		fail(w, http.StatusNotFound, "Not Found")
		return
	}
	gone := found
	gone.Status = "cancelled"
	m.store(from, &gone)
	m.store(to, &found)
	send(w, http.StatusOK, found)
}

// writeBody is what a write may carry. A field that is not there is left as
// it was; one that is null is cleared.
type writeBody struct {
	Summary     *string         `json:"summary"`
	Start       *whenIn         `json:"start"`
	End         *whenIn         `json:"end"`
	Location    *string         `json:"location"`
	Description *string         `json:"description"`
	Recurrence  json.RawMessage `json:"recurrence"`
}

// whenIn is a start or an end as it is written: a day or an instant, and
// null for the other.
type whenIn struct {
	Date     *string `json:"date"`
	DateTime *string `json:"dateTime"`
	TimeZone string  `json:"timeZone"`
}

// merge reads a write and puts it into e, or answers 400 and says so.
func (m *Mock) merge(w http.ResponseWriter, r *http.Request, e *event) bool {
	var body writeBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, "Invalid JSON")
		return false
	}
	if body.Summary != nil {
		e.Summary = *body.Summary
	}
	for _, c := range []struct {
		in  *whenIn
		out *when
	}{{body.Start, &e.Start}, {body.End, &e.End}} {
		if c.in == nil {
			continue
		}
		*c.out = when{Date: deref(c.in.Date), DateTime: deref(c.in.DateTime), TimeZone: cmp.Or(c.in.TimeZone, c.out.TimeZone)}
	}
	if body.Location != nil {
		e.Location = *body.Location
	}
	if body.Description != nil {
		e.Description = *body.Description
	}
	if len(body.Recurrence) > 0 {
		e.Recurrence = nil
		if err := json.Unmarshal(body.Recurrence, &e.Recurrence); err != nil || len(e.Recurrence) == 0 {
			e.Recurrence = nil
		}
	}
	starts, startsOK := e.Start.instant(nil)
	ends, endsOK := e.End.instant(nil)
	if !startsOK || !endsOK || e.Start.allDay() != e.End.allDay() || ends.Before(starts) {
		fail(w, http.StatusBadRequest, "The start and the end must both be a date or both a dateTime, and not end before they start.")
		return false
	}
	if e.Start.allDay() {
		e.Start.TimeZone, e.End.TimeZone = "", ""
	}
	return true
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// reply helpers: Google's errors are {"error": {"code", "message"}}.
func send(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, status int, message string) {
	send(w, status, map[string]any{"error": map[string]any{"code": status, "message": message}})
}

// refuse is the token endpoint's no: {"error": "invalid_grant"}.
func refuse(w http.ResponseWriter, status int, what string) {
	send(w, status, map[string]string{"error": what})
}
