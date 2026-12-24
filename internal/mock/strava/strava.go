// Package strava is a stand-in Strava with made-up activities, so the
// dashboard can be run and looked at with no Strava account or app.
//
// It speaks the part of Strava the Fitness sync uses: the sign-in page and
// the token trade, who the athlete is, the list of activities and one
// activity with its miles one by one. Alex and Jo each have their own.
package strava

import (
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	fitnessmod "github.com/coltoneshaw/homedashboard/internal/fitness"
)

// The made-up client id and secret the stand-in accepts. They are the ones
// the server uses in place of the real ones when it is rerouted here.
const (
	ClientID     = fitnessmod.StandInClientID
	ClientSecret = fitnessmod.StandInClientSecret
)

// CodeFor is the code the sign-in page sends the browser back with for an
// account, and RefreshFor the refresh token it buys.
func CodeFor(account string) string { return "mock-code-" + account }

// RefreshFor is the refresh token of an account.
func RefreshFor(account string) string { return "mock-refresh-" + account }

// accountNames are the people who can sign in, in the order they are offered.
var accountNames = []string{"alex", "jo"}

// metersPerMile is how far a mile is.
const metersPerMile = 1609.344

// Activity is one thing an account did, as the stand-in holds it. daysAgo
// counts back from the day the stand-in is run.
type Activity struct {
	ID      int64
	Name    string
	Sport   string
	DaysAgo int
	Miles   float64
	Seconds int
	Hour    int
	Account string
}

// activities are what each account did: runs with a pace of their own and
// weight sessions with no distance.
var activities = []Activity{
	{ID: 9001, Account: "alex", Name: "Morning run", Sport: "Run", DaysAgo: 1, Miles: 3.1, Seconds: 2790, Hour: 7},
	{ID: 9002, Account: "alex", Name: "Weights", Sport: "WeightTraining", DaysAgo: 2, Seconds: 3000, Hour: 18},
	{ID: 9003, Account: "alex", Name: "Long run", Sport: "Run", DaysAgo: 3, Miles: 5, Seconds: 4650, Hour: 8},
	{ID: 9004, Account: "alex", Name: "Easy run", Sport: "Run", DaysAgo: 6, Miles: 3, Seconds: 2730, Hour: 7},
	{ID: 9005, Account: "alex", Name: "A walk", Sport: "Walk", DaysAgo: 7, Miles: 2, Seconds: 2400, Hour: 12},
	{ID: 9101, Account: "jo", Name: "Lunch run", Sport: "Run", DaysAgo: 1, Miles: 4, Seconds: 3600, Hour: 12},
	{ID: 9102, Account: "jo", Name: "Strength", Sport: "WeightTraining", DaysAgo: 2, Seconds: 2700, Hour: 6},
	{ID: 9103, Account: "jo", Name: "Short run", Sport: "Run", DaysAgo: 4, Miles: 2.5, Seconds: 2160, Hour: 7},
}

// Mock is the stand-in Strava.
type Mock struct {
	now func() time.Time
	mux *http.ServeMux

	mu sync.Mutex
	// access is each account's current access token: the one given last.
	access map[string]string
	// sentTo is the redirect_uri each account's sign-in was started with,
	// which its code must be traded with.
	sentTo map[string]string
	issued int
}

// New is a stand-in Strava whose activities are dated back from the day now
// gives.
func New(now func() time.Time) http.Handler {
	m := &Mock{now: now, mux: http.NewServeMux(), access: map[string]string{}, sentTo: map[string]string{}}
	m.mux.HandleFunc("GET /oauth/authorize", m.authorize)
	m.mux.HandleFunc("POST /oauth/token", m.token)
	m.mux.HandleFunc("GET /api/v3/athlete", m.api(m.athlete))
	m.mux.HandleFunc("GET /api/v3/athlete/activities", m.api(m.list))
	m.mux.HandleFunc("GET /api/v3/activities/{id}", m.api(m.get))
	return m
}

// ServeHTTP answers as Strava does.
func (m *Mock) ServeHTTP(w http.ResponseWriter, r *http.Request) { m.mux.ServeHTTP(w, r) }

// chooser is the page a parent sees when the address does not say who is
// signing in.
var chooser = template.Must(template.New("chooser").Parse(`<!doctype html>
<meta charset="utf-8"><title>Log in (stand-in Strava)</title>
<h1>Authorize on Strava</h1>
<p>A stand-in with made-up data. Who is signing in?</p>
<ul>{{range .}}<li><a href="{{.Link}}">{{.Name}}</a></li>{{end}}</ul>
`))

// authorize is the page a parent is sent to. Told who is signing in
// (account=alex) it says yes at once: the browser goes straight back with a
// code and the state it came with. Otherwise it asks which account.
func (m *Mock) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	back, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || (back.Scheme != "http" && back.Scheme != "https") || back.Host == "" || q.Get("response_type") != "code" {
		http.Error(w, "the mock Strava needs response_type=code and an http redirect_uri", http.StatusBadRequest)
		return
	}
	if q.Get("client_id") != ClientID {
		http.Error(w, "the mock Strava does not know that client_id", http.StatusBadRequest)
		return
	}
	who := q.Get("account")
	if !slices.Contains(accountNames, who) {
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
	got.Set("code", CodeFor(who))
	got.Set("scope", q.Get("scope"))
	if state := q.Get("state"); state != "" {
		got.Set("state", state)
	}
	back.RawQuery = got.Encode()
	// The address is the one the app sent; this is a development tool on a loopback port.
	http.Redirect(w, r, back.String(), http.StatusFound) //nolint:gosec // G710: the app's own callback, named by the caller of a development stand-in
}

// token trades the code for tokens, or a refresh token for a new access
// token. Strava hands back the refresh token each time.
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
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		who = strings.TrimPrefix(r.PostForm.Get("code"), "mock-code-")
		if r.PostForm.Get("code") != CodeFor(who) || m.sentTo[who] == "" || r.PostForm.Get("redirect_uri") != m.sentTo[who] {
			who = ""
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
	if !slices.Contains(accountNames, who) {
		refuse(w, http.StatusBadRequest, "invalid_grant")
		return
	}
	m.issued++
	m.access[who] = fmt.Sprintf("mock-access-%s-%d", who, m.issued)
	send(w, http.StatusOK, map[string]any{
		"access_token": m.access[who], "refresh_token": RefreshFor(who), "token_type": "Bearer", "expires_in": 3600,
		"expires_at": m.now().Add(time.Hour).Unix(),
	})
}

// api lets through only a call that carries the access token its account was
// given last, and runs next as that account.
func (m *Mock) api(next func(w http.ResponseWriter, r *http.Request, account string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		for who, token := range m.access {
			if r.Header.Get("Authorization") == "Bearer "+token {
				next(w, r, who)
				return
			}
		}
		send(w, http.StatusUnauthorized, map[string]any{"message": "Authorization Error"})
	}
}

func (m *Mock) athlete(w http.ResponseWriter, _ *http.Request, account string) {
	send(w, http.StatusOK, map[string]any{"id": 1000 + slices.Index(accountNames, account), "username": account})
}

// started is when an activity began: the local time of its day, as Strava
// writes it, and the instant that is in the zone of the clock.
func (m *Mock) started(a Activity) (local string, at time.Time) {
	day := m.now().AddDate(0, 0, -a.DaysAgo)
	at = time.Date(day.Year(), day.Month(), day.Day(), a.Hour, 0, 0, 0, day.Location())
	return at.Format(time.DateOnly) + fmt.Sprintf("T%02d:00:00Z", a.Hour), at
}

// summary is an activity as the list has it.
func (m *Mock) summary(a Activity) map[string]any {
	local, _ := m.started(a)
	return map[string]any{
		"id": a.ID, "name": a.Name, "sport_type": a.Sport, "type": a.Sport,
		"distance": math.Round(a.Miles * metersPerMile), "moving_time": a.Seconds, "elapsed_time": a.Seconds,
		"start_date_local": local,
	}
}

// list answers the account's activities newest first, only those after the
// time asked for, a page at a time.
func (m *Mock) list(w http.ResponseWriter, r *http.Request, account string) {
	q := r.URL.Query()
	after, _ := strconv.ParseInt(q.Get("after"), 10, 64)
	page, _ := strconv.Atoi(q.Get("page"))
	per, _ := strconv.Atoi(q.Get("per_page"))
	if page < 1 {
		page = 1
	}
	if per < 1 || per > 200 {
		per = 30
	}
	var mine []Activity
	for _, a := range activities {
		if _, at := m.started(a); a.Account == account && at.Unix() > after {
			mine = append(mine, a)
		}
	}
	slices.SortFunc(mine, func(a, b Activity) int { return a.DaysAgo - b.DaysAgo })
	out := []map[string]any{}
	for i := (page - 1) * per; i < min(page*per, len(mine)); i++ {
		out = append(out, m.summary(mine[i]))
	}
	send(w, http.StatusOK, out)
}

// get answers one activity of the account's with its miles one by one: each
// whole mile at the activity's pace, then what is left.
func (m *Mock) get(w http.ResponseWriter, r *http.Request, account string) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	for _, a := range activities {
		if a.ID != id || a.Account != account {
			continue
		}
		out := m.summary(a)
		splits := []map[string]any{}
		pace := 0.0
		if a.Miles > 0 {
			pace = float64(a.Seconds) / a.Miles
		}
		for mile := 1; float64(mile) <= a.Miles; mile++ {
			splits = append(splits, map[string]any{"distance": metersPerMile, "moving_time": int(math.Round(pace)), "split": mile})
		}
		if rest := a.Miles - math.Floor(a.Miles); rest > 0.005 {
			splits = append(splits, map[string]any{"distance": rest * metersPerMile, "moving_time": int(math.Round(pace * rest)), "split": len(splits) + 1})
		}
		out["splits_standard"] = splits
		send(w, http.StatusOK, out)
		return
	}
	send(w, http.StatusNotFound, map[string]any{"message": "Record Not Found"})
}

func send(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// refuse is the token endpoint's no: {"error": "invalid_grant"}.
func refuse(w http.ResponseWriter, status int, what string) {
	send(w, status, map[string]string{"error": what})
}
