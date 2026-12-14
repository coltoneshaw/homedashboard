package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/services"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// testNow is where every API test's clock starts: Monday 2026-12-14 at 10:05
// in America/Chicago, the instant the screenshots were taken at.
var testNow = time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)

// testToday is the local date at testNow.
const testToday = "2026-12-14"

// testPublicURL is the server's PUBLIC_URL in tests.
const testPublicURL = "http://wall.test"

// testParams are argon2id settings small enough to hash a PIN in a test
// without anyone noticing.
var testParams = auth.Params{Memory: 8, Time: 1, Threads: 1, KeyLen: 16, SaltLen: 8}

// testServer is a real server on a scratch database, with one stopped clock
// shared by the store, the services and the handlers. Move the clock with
// ts.Clock.Advance.
//
// It is built the way the real one is, from services.New, so a feature's
// test sees its own service wired to every other feature's (stubs, until
// they land).
type testServer struct {
	// URL is the server's root, such as http://127.0.0.1:54321.
	URL      string
	DB       *store.DB
	Clock    *clock.Manual
	Bus      *events.Bus
	Auth     *auth.Service
	Services *services.Set
	// Src is the shared sources; a test may swap one for a fake.
	Src *home.Sources
	// Server is the handler's owner, for tests that reach inside.
	Server *Server
	// Handler is the complete handler, for a test that serves it itself.
	Handler http.Handler

	family  []store.Person
	devices int
}

// newTestServer starts a server for one test. Options adjust the auth
// configuration before the server is built.
func newTestServer(t *testing.T, opts ...func(*auth.Config)) *testServer {
	t.Helper()
	clk := clock.Fixed(testNow)
	db := storetest.OpenAt(t, clk)
	log := slog.New(slog.DiscardHandler)
	bus := events.NewBus(clk, log)
	src := &home.Sources{}
	set := services.New(home.Deps{
		DB: db, Clock: clk, Bus: bus, Log: log, Src: src, PublicURL: testPublicURL, Version: "test",
	})
	cfg := auth.Config{PublicURL: testPublicURL, Params: testParams}
	for _, opt := range opts {
		opt(&cfg)
	}
	authSvc := auth.New(db, clk, log, cfg)

	s := New(Deps{Home: set.Deps(), Services: set, Auth: authSvc})
	s.ui = fstest.MapFS{
		"index.html":    {Data: []byte(`<html><script src="/assets/app.js"></script></html>`)},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
	handler := s.Handler()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &testServer{
		URL: srv.URL, DB: db, Clock: clk, Bus: bus, Auth: authSvc, Services: set, Src: src, Server: s,
		Handler: handler,
	}
}

// people returns the sample family (Colton and Haley, parents; Philip and
// Winston, kids), creating it the first time it is asked for. Nobody has a
// PIN until a test sets one.
func (ts *testServer) people(t *testing.T) []store.Person {
	t.Helper()
	if ts.family == nil {
		family, err := seed.Family(t.Context(), ts.DB)
		if err != nil {
			t.Fatal(err)
		}
		ts.family = family
	}
	return ts.family
}

// person returns one of the sample family by name.
func (ts *testServer) person(t *testing.T, name string) store.Person {
	t.Helper()
	for _, p := range ts.people(t) {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("no person named %s in the sample family", name)
	return store.Person{}
}

// testClient is one browser, or one script: it carries cookies and headers
// from request to request, and keeps the cookies a response sets.
type testClient struct {
	ts      *testServer
	cookies map[string]string
	headers map[string]string
	// DeviceID and PersonID say who the client was made as; zero when not
	// applicable.
	DeviceID int64
	PersonID int64
}

// anonymous returns a client with no credentials at all.
func (ts *testServer) anonymous() *testClient {
	return &testClient{ts: ts, cookies: map[string]string{}, headers: map[string]string{}}
}

// asDevice returns a client enrolled as a new wall device, with nobody
// signed in.
func (ts *testServer) asDevice(t *testing.T) *testClient {
	t.Helper()
	ts.devices++
	device, token, err := ts.Auth.DeviceAdd(t.Context(), store.DeviceParams{
		Name: fmt.Sprintf("Test device %d", ts.devices), Kind: "wall",
	})
	if err != nil {
		t.Fatal(err)
	}
	c := ts.anonymous()
	c.cookies[auth.DeviceCookieName] = token
	c.DeviceID = device.ID
	return c
}

// asPerson returns a client on a new device with that person signed in by
// PIN (without the PIN: the session is opened directly).
func (ts *testServer) asPerson(t *testing.T, personID int64) *testClient {
	t.Helper()
	c := ts.asDevice(t)
	token, _, err := ts.Auth.OpenPinSession(t.Context(), c.DeviceID, personID)
	if err != nil {
		t.Fatal(err)
	}
	c.cookies[auth.PinCookieName] = token
	c.PersonID = personID
	return c
}

// asParent returns a client with Colton, a parent, signed in by PIN.
func (ts *testServer) asParent(t *testing.T) *testClient {
	t.Helper()
	return ts.asPerson(t, ts.person(t, "Colton").ID)
}

// asService returns a client holding a new service token with the scope.
func (ts *testServer) asService(t *testing.T, scope string) *testClient {
	t.Helper()
	ts.devices++
	_, secret, err := ts.Auth.APITokenAdd(t.Context(), fmt.Sprintf("Test token %d", ts.devices), scope)
	if err != nil {
		t.Fatal(err)
	}
	c := ts.anonymous()
	c.headers["Authorization"] = "Bearer " + secret
	return c
}

// with returns a copy of the client that also sends a header.
func (c *testClient) with(header, value string) *testClient {
	clone := &testClient{
		ts: c.ts, cookies: map[string]string{}, headers: map[string]string{},
		DeviceID: c.DeviceID, PersonID: c.PersonID,
	}
	for k, v := range c.cookies {
		clone.cookies[k] = v
	}
	for k, v := range c.headers {
		clone.headers[k] = v
	}
	clone.headers[header] = value
	return clone
}

// do sends a request as the client and returns the response. path is from the
// server's root, such as "/api/v1/people". A body is sent as JSON. Cookies
// the response sets are kept on the client, as a browser would.
func do(t *testing.T, c *testClient, method, path string, body any) *http.Response {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, c.ts.URL+path, r)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	for name, value := range c.cookies {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	for _, set := range resp.Cookies() {
		if set.MaxAge < 0 || set.Value == "" {
			delete(c.cookies, set.Name)
			continue
		}
		c.cookies[set.Name] = set.Value
	}
	return resp
}

// decode reads a JSON response body.
func decode[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("decode %T: %v", v, err)
	}
	return v
}

// wantStatus fails the test, with the response body, when the status is not
// the one expected.
func wantStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode == want {
		return
	}
	body, _ := io.ReadAll(resp.Body)
	t.Fatalf("%s %s: status %d, want %d; body: %s",
		resp.Request.Method, resp.Request.URL.Path, resp.StatusCode, want, strings.TrimSpace(string(body)))
}

// problem is the body of an error answer.
type problem struct {
	Status int    `json:"status"`
	Detail string `json:"detail"`
	Errors []struct {
		Message  string `json:"message"`
		Location string `json:"location"`
	} `json:"errors"`
}

// wantProblem checks an error answer's status and returns its sentence.
func wantProblem(t *testing.T, resp *http.Response, status int) string {
	t.Helper()
	wantStatus(t, resp, status)
	return decode[problem](t, resp).Detail
}

// published subscribes to the bus and returns a function that reports the
// events published since it was last called, as "type: topic,topic".
func (ts *testServer) published(t *testing.T) func() []string {
	t.Helper()
	ch, cancel := ts.Bus.Subscribe()
	t.Cleanup(cancel)
	return func() []string {
		var out []string
		for {
			select {
			case e := <-ch:
				out = append(out, e.Type+": "+strings.Join(e.Topics, ","))
			default:
				return out
			}
		}
	}
}

// itoa writes an id for a path.
func itoa(id int64) string { return strconv.FormatInt(id, 10) }

// mustJSON writes a value as JSON, for a test that searches the text.
func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
