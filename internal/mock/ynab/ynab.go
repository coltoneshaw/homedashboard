// Package ynab is a stand-in for YNAB that anyone can run: the sign-in page,
// the token endpoint and the /v1 API that internal/money/ynab reads, over
// made-up data (data.go). It holds no real id, secret or token, and nothing
// in it reaches the internet. Run it with `make mock-ynab` and point the
// server at it with MOCK_YNAB_URL.
//
// It answers as YNAB does where the reader depends on it: the access token
// that was given last is the only one the API takes, and a refresh token
// works once, then a new one is given in its place. Restarting it forgets
// every token, so a connection made before needs connecting again.
package ynab

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	moneyynab "github.com/coltoneshaw/homedashboard/internal/money/ynab"
)

// ClientID and ClientSecret are the only ones the stand-in accepts. The app
// uses them in place of the environment's whenever it is rerouted here, so a
// real secret is never sent to a stand-in.
const (
	ClientID     = moneyynab.StandInClientID
	ClientSecret = moneyynab.StandInClientSecret
)

// Code is the code the sign-in page sends the browser back with.
const Code = "mock-code"

// planID is the one budget the stand-in has.
const planID = "household"

// knowledge is how far YNAB's count of changes has got. The data never
// changes, so a read that says it has read this far is sent nothing new.
const knowledge = 100

// Mock is the stand-in YNAB.
type Mock struct {
	now  func() time.Time
	mux  *http.ServeMux
	mu   sync.Mutex
	gave int
	// sentTo is the redirect_uri the sign-in was started with, which the
	// code must be traded with.
	sentTo string
}

// New is a stand-in YNAB whose data runs up to the day now gives.
func New(now func() time.Time) http.Handler {
	m := &Mock{now: now, mux: http.NewServeMux()}
	m.mux.HandleFunc("GET /oauth/authorize", m.authorize)
	m.mux.HandleFunc("POST /oauth/token", m.token)
	m.mux.HandleFunc("GET /v1/user", m.api(func(w http.ResponseWriter, _ *http.Request) {
		reply(w, map[string]any{"user": map[string]string{"id": "mock-user"}})
	}))
	m.mux.HandleFunc("GET /v1/plans", m.api(func(w http.ResponseWriter, _ *http.Request) {
		reply(w, map[string]any{"plans": []map[string]string{{"id": planID, "name": "Alex and Jo"}}})
	}))
	m.mux.HandleFunc("GET /v1/plans/{plan}/months", m.plan(m.months))
	m.mux.HandleFunc("GET /v1/plans/{plan}/months/{month}", m.plan(m.month))
	m.mux.HandleFunc("GET /v1/plans/{plan}/accounts", m.plan(m.accounts))
	m.mux.HandleFunc("GET /v1/plans/{plan}/payees", m.plan(m.payees))
	m.mux.HandleFunc("GET /v1/plans/{plan}/transactions", m.plan(m.transactions))
	m.mux.HandleFunc("GET /v1/plans/{plan}/scheduled_transactions", m.plan(m.scheduled))
	return m
}

// ServeHTTP answers as YNAB does.
func (m *Mock) ServeHTTP(w http.ResponseWriter, r *http.Request) { m.mux.ServeHTTP(w, r) }

// authorize is the page a parent is sent to. It says yes at once: the
// browser goes straight back with a code and the state it came with.
func (m *Mock) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	back, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || (back.Scheme != "http" && back.Scheme != "https") || back.Host == "" || q.Get("response_type") != "code" {
		http.Error(w, "the mock YNAB needs response_type=code and an http redirect_uri", http.StatusBadRequest)
		return
	}
	m.mu.Lock()
	m.sentTo = q.Get("redirect_uri")
	m.mu.Unlock()
	got := back.Query()
	got.Set("code", Code)
	if state := q.Get("state"); state != "" {
		got.Set("state", state)
	}
	back.RawQuery = got.Encode()
	// The address is the one the app sent; this is a development tool on a loopback port.
	http.Redirect(w, r, back.String(), http.StatusFound) //nolint:gosec // G710: the app's own callback, named by the caller of a development stand-in
}

// token trades the code for tokens, or a refresh token for new ones. A
// refresh token is good once, and only the one given last.
func (m *Mock) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		refuse(w, "invalid_request")
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if r.PostForm.Get("client_id") != ClientID || r.PostForm.Get("client_secret") != ClientSecret {
		refuse(w, "invalid_client")
		return
	}
	switch r.PostForm.Get("grant_type") {
	case "authorization_code":
		if r.PostForm.Get("code") != Code || m.sentTo == "" || r.PostForm.Get("redirect_uri") != m.sentTo {
			refuse(w, "invalid_grant")
			return
		}
	case "refresh_token":
		if m.gave == 0 || r.PostForm.Get("refresh_token") != fmt.Sprintf("mock-refresh-%d", m.gave) {
			refuse(w, "invalid_grant")
			return
		}
	default:
		refuse(w, "unsupported_grant_type")
		return
	}
	m.gave++
	send(w, map[string]any{
		"access_token": fmt.Sprintf("mock-access-%d", m.gave), "refresh_token": fmt.Sprintf("mock-refresh-%d", m.gave),
		"token_type": "bearer", "expires_in": 7200, "scope": "read-only",
	})
}

// api lets through only a call that carries the access token given last.
func (m *Mock) api(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		want := fmt.Sprintf("Bearer mock-access-%d", m.gave)
		given := m.gave
		m.mu.Unlock()
		if given == 0 || r.Header.Get("Authorization") != want {
			fail(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next(w, r)
	}
}

// plan is api for a call about the one budget there is.
func (m *Mock) plan(next http.HandlerFunc) http.HandlerFunc {
	return m.api(func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("plan") != planID {
			fail(w, http.StatusNotFound, "not_found")
			return
		}
		next(w, r)
	})
}

func (m *Mock) months(w http.ResponseWriter, _ *http.Request) {
	list := monthsUpTo(m.now())
	out := make([]map[string]string, 0, len(list))
	for _, month := range list {
		out = append(out, map[string]string{"month": month})
	}
	reply(w, map[string]any{"months": out})
}

func (m *Mock) month(w http.ResponseWriter, r *http.Request) {
	which := r.PathValue("month")
	for i, month := range monthsUpTo(m.now()) {
		if month == which {
			reply(w, map[string]any{"month": map[string]any{"month": month, "categories": categories(m.now(), len(monthsUpTo(m.now()))-1-i)}})
			return
		}
	}
	fail(w, http.StatusNotFound, "not_found")
}

func (m *Mock) accounts(w http.ResponseWriter, r *http.Request) {
	reply(w, changes(r, "accounts", accounts()))
}

func (m *Mock) payees(w http.ResponseWriter, r *http.Request) {
	reply(w, changes(r, "payees", payees()))
}

func (m *Mock) transactions(w http.ResponseWriter, r *http.Request) {
	all := transactions(m.now())
	if since := r.URL.Query().Get("since_date"); since != "" {
		kept := all[:0:0]
		for i := range all {
			if all[i].Date >= since {
				kept = append(kept, all[i])
			}
		}
		all = kept
	}
	reply(w, changes(r, "transactions", all))
}

func (m *Mock) scheduled(w http.ResponseWriter, _ *http.Request) {
	reply(w, map[string]any{"scheduled_transactions": scheduled(m.now()), "server_knowledge": knowledge})
}

// changes answers a list as YNAB does: the whole of it, or, to a read that
// says it has read this far, nothing, because nothing here changes.
func changes[T any](r *http.Request, kind string, all []T) map[string]any {
	if r.URL.Query().Get("last_knowledge_of_server") != "" {
		all = []T{}
	}
	return map[string]any{kind: all, "server_knowledge": knowledge}
}

// reply sends YNAB's envelope: everything is under "data".
func reply(w http.ResponseWriter, data any) { send(w, map[string]any{"data": data}) }

func send(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func refuse(w http.ResponseWriter, what string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": what})
}

func fail(w http.ResponseWriter, status int, name string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{
		"id": fmt.Sprint(status), "name": name, "detail": strings.ReplaceAll(name, "_", " "),
	}})
}
