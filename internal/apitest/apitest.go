// Package apitest is the harness a test drives the API with: a real server
// over a scratch database of its own, a stopped clock, and clients that are
// a wall, a person, a parent or a script.
//
// Every Env is its own world (database, clock, bus, server), so tests using
// it share nothing: call t.Parallel() first.
//
// A module's test starts one with moduletest.New. This package does not
// import the server, so the server's own tests can use it too; they hand
// Start the handler to serve.
package apitest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// Now is where every test's clock starts: Monday 2026-12-14 at 10:05 in
// America/Chicago, the instant the screenshots were taken at.
var Now = time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)

// Today is the local date at Now.
const Today = "2026-12-14"

// PublicURL is the server's PUBLIC_URL in tests.
const PublicURL = "http://wall.test"

// Params are argon2id settings small enough to hash a PIN in a test without
// anyone noticing.
var Params = auth.Params{Memory: 8, Time: 1, Threads: 1, KeyLen: 16, SaltLen: 8}

// Env is one test's world: a real server on a scratch database, with one
// stopped clock shared by the store, the services and the handlers. Move
// the clock with Clock.Advance.
type Env struct {
	// URL is the server's root, such as http://127.0.0.1:54321.
	URL string
	// http sends to the server on a transport of its own. Never the default
	// one: every test server's Close drops the default transport's idle
	// connections, which breaks a request another test just started on one.
	http    *http.Client
	DB      *store.DB
	Clock   *clock.Manual
	Bus     *events.Bus
	Auth    *auth.Service
	Modules *modules.Registry
	// Src is the shared sources; a test may swap one for a fake.
	Src *home.Sources

	family  []store.Person
	cfg     config
	serve   func(Parts) http.Handler
	address string        // the database's, for a twin
	bridged bool          // the bus is joined to the other copies
	devices *atomic.Int64 // counts the devices and tokens made, shared with the twin (their names are rows in one database); tests may make them in parallel
}

// Parts is what a server is built from, handed to whoever builds it.
type Parts struct {
	Home    home.Deps
	Modules *modules.Registry
	Auth    *auth.Service
}

type config struct {
	auth    []func(*auth.Config)
	modules func(home.Deps) []modules.Module
	log     *slog.Logger
	secrets outside.Secrets
	routes  map[string]string
	sealKey string
	address string
	timeout time.Duration
}

// Option adjusts an Env before its server is built.
type Option func(*config)

// WithAuth adjusts the sign-in configuration: a proxy to trust, a shorter
// PIN session.
func WithAuth(adjust func(*auth.Config)) Option {
	return func(c *config) { c.auth = append(c.auth, adjust) }
}

// WithModules serves these modules in place of the dashboard's own list. A
// module that is not listed yet (or the example) is tested this way; one
// that is listed needs no option.
func WithModules(list func(home.Deps) []modules.Module) Option {
	return func(c *config) { c.modules = list }
}

// WithSecrets starts the server with secrets for outside systems, as the
// environment would give them: integration key, then name, then value.
func WithSecrets(values map[string]map[string]string) Option {
	return func(c *config) { c.secrets = outside.SecretsOf(values) }
}

// WithOutside stands a server the test runs in for an outside system: every
// call the server makes to an address starting with real goes to fake
// instead. Nothing in a test reaches the internet.
func WithOutside(realAddress, fake string) Option {
	return func(c *config) {
		if c.routes == nil {
			c.routes = map[string]string{}
		}
		c.routes[realAddress] = fake
	}
}

// WithOutsideTimeout shortens how long a call to an outside system is held
// to, so a test of a system that never answers does not wait the real limit.
func WithOutsideTimeout(d time.Duration) Option {
	return func(c *config) { c.timeout = d }
}

// realSystems are the outside addresses the server's own modules call. Each
// answers 503 at once unless a test routes it to a fake (WithOutside), which
// replaces it. A new integration's address belongs here.
var realSystems = []string{
	"https://api.ynab.com", "https://app.ynab.com",
	"https://accounts.google.com", "https://oauth2.googleapis.com", "https://www.googleapis.com", "https://www.strava.com",
	"https://feeds.npr.org", "https://feeds.bbci.co.uk", "https://www.pbs.org",
	"https://query1.finance.yahoo.com", "https://query2.finance.yahoo.com",
	"https://fcm.googleapis.com", "https://updates.push.services.mozilla.com", "https://web.push.apple.com", "https://api.push.apple.com",
}

// RealSystems are the outside addresses every test server answers with a
// 503 unless a test routes one to a fake: a copy, so a test can route all.
func RealSystems() []string { return slices.Clone(realSystems) }

// SealKey is the INTEGRATIONS_SEAL_KEY every test server is started with.
const SealKey = "dGVzdC1zZWFsLWtleS10ZXN0LXNlYWwta2V5LTEyMzQ="

// WithSealKey starts the server with another INTEGRATIONS_SEAL_KEY in
// place of SealKey; "" starts it with none, so nothing can be sealed.
func WithSealKey(key string) Option {
	return func(c *config) { c.sealKey = key }
}

// WithPublicURL starts the server's modules with another address of its own
// than PublicURL, for what is only done at an https one. Sign-in keeps
// PublicURL, so the cookies still travel over the test's plain http.
func WithPublicURL(address string) Option {
	return func(c *config) { c.address = address }
}

// WithLog sends what the server logs somewhere a test can read it. Left
// out, the logs are discarded.
func WithLog(log *slog.Logger) Option {
	return func(c *config) { c.log = log }
}

// Start builds one test's world and serves it. serve turns the parts into
// the handler; moduletest.New passes the real server's.
func Start(t *testing.T, serve func(Parts) http.Handler, opts ...Option) *Env {
	t.Helper()
	cfg := config{log: slog.New(slog.DiscardHandler), sealKey: SealKey, address: PublicURL}
	for _, opt := range opts {
		opt(&cfg)
	}
	clk := clock.Fixed(Now)
	db, address := storetest.OpenAtWithURL(t, clk)
	return build(t, serve, cfg, clk, db, address)
}

// build is one server over db: its own bus, outside runtime, modules and
// auth, sharing only the clock and the database. Start makes the first;
// Twin makes the rest.
func build(t *testing.T, serve func(Parts) http.Handler, cfg config, clk *clock.Manual, db *store.DB, address string) *Env {
	t.Helper()
	bus := events.NewBus(clk, cfg.log)
	src := &home.Sources{}
	var opts []outside.Option
	if cfg.timeout > 0 {
		opts = append(opts, outside.ShortTimeout(t, cfg.timeout))
	}
	runtime, err := outside.NewRuntime("test", cfg.sealKey, opts...)
	if err != nil {
		t.Fatal(err)
	}
	// Nothing in a test reaches the internet: an address no test routed to
	// a fake of its own is answered at once with a 503, whatever the
	// network or the load.
	closed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "no outside system in a test", http.StatusServiceUnavailable)
	}))
	t.Cleanup(closed.Close)
	for _, real := range realSystems {
		runtime.Reroute(real, closed.URL)
	}
	for from, to := range cfg.routes {
		runtime.Reroute(from, to)
	}
	deps := home.Deps{
		DB: db, Clock: clk, Bus: bus, Log: cfg.log, Src: src, PublicURL: cfg.address, Version: "test",
		Secrets: cfg.secrets, Outside: runtime,
	}
	// One registry only: each hangs its own sinks on the bus, so a second
	// one built and thrown away would hear everything twice.
	var set *modules.Registry
	if cfg.modules != nil {
		set = modules.Of(deps, cfg.modules(deps))
	} else {
		set = modules.New(deps)
	}
	authCfg := auth.Config{PublicURL: PublicURL, Params: Params}
	for _, adjust := range cfg.auth {
		adjust(&authCfg)
	}
	authSvc := auth.New(db, clk, cfg.log, authCfg)

	srv := httptest.NewServer(serve(Parts{Home: set.Deps(), Modules: set, Auth: authSvc}))
	t.Cleanup(srv.Close)
	return &Env{
		URL: srv.URL, http: srv.Client(), DB: db, Clock: clk, Bus: bus, Auth: authSvc, Modules: set, Src: src,
		cfg: cfg, serve: serve, address: address, devices: &atomic.Int64{},
	}
}

// Twin starts a second whole server over the same database, as a second copy
// of the app would run beside the first. It shares the database (its own
// pool on it), the clock (move it once, both move) and the options the
// first was started with. Both buses are bridged over Postgres. It has its own bus, outside runtime, modules,
// auth, sources and listener, so nothing in memory is shared: a row written
// through one is read through the other, an event published on one is heard on the other
// through the bridge, as in the app. Clients made from the twin (AsParent, AsDevice) talk
// to the twin.
//
// Only a test that calls Twin pays for it: one more pool and one more
// listener. Cleanup closes the twin's pool before the database is dropped.
func (ts *Env) Twin(t *testing.T) *Env {
	t.Helper()
	db, err := store.Open(t.Context(), ts.address, ts.cfg.log, ts.Clock)
	if err != nil {
		t.Fatalf("open the twin's pool: %v", err)
	}
	// Registered after the database's drop, so it runs before it.
	t.Cleanup(db.Close)
	twin := build(t, ts.serve, ts.cfg, ts.Clock, db, ts.address)
	twin.devices = ts.devices
	// The family is the database's: made once, here, and handed on, so either
	// copy asking gets the same people and nothing seeds twice.
	twin.family = ts.People(t)
	// Both copies join the bridge, as the app does at start: an event
	// published on one reaches the streams and sinks of the other.
	if !ts.bridged {
		ts.bridged = true
		<-ts.Bus.Bridge(t.Context(), ts.DB, nil)
	}
	<-twin.Bus.Bridge(t.Context(), twin.DB, nil)
	return twin
}

// People returns the sample family (Alex and Jo, parents; Fi and
// Wren, kids), creating it the first time it is asked for. Nobody has a
// PIN until a test sets one.
func (ts *Env) People(t *testing.T) []store.Person {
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

// Person returns one of the sample family by name.
func (ts *Env) Person(t *testing.T, name string) store.Person {
	t.Helper()
	family := ts.People(t)
	for i := range family {
		if family[i].Name == name {
			return family[i]
		}
	}
	t.Fatalf("no person named %s in the sample family", name)
	return store.Person{}
}

// Client is one browser, or one script: it carries cookies and headers
// from request to request, and keeps the cookies a response sets.
type Client struct {
	env *Env
	// url is where requests go when it is not the Env's own server.
	url     string
	cookies map[string]string
	headers map[string]string
	// DeviceID and PersonID say who the client was made as; zero when not
	// applicable.
	DeviceID int64
	PersonID int64
}

// HTTP is the client's server's own HTTP client, for a test that builds a
// request itself: sign it with Sign and send it with this, never with
// http.DefaultClient (see Env).
func (c *Client) HTTP() *http.Client {
	return c.env.http
}

// Anonymous returns a client with no credentials at all.
func (ts *Env) Anonymous() *Client {
	return &Client{env: ts, cookies: map[string]string{}, headers: map[string]string{}}
}

// AsDevice returns a client enrolled as a new wall device, with nobody
// signed in.
func (ts *Env) AsDevice(t *testing.T) *Client {
	t.Helper()
	n := ts.devices.Add(1)
	added, code, err := ts.Auth.DeviceAdd(t.Context(), store.DeviceParams{
		Name: fmt.Sprintf("Test device %d", n), Kind: "wall",
	})
	if err != nil {
		t.Fatal(err)
	}
	device, token, err := ts.Auth.EnrollDevice(t.Context(), code, false)
	if err != nil || device.ID != added.ID {
		t.Fatal(err)
	}
	c := ts.Anonymous()
	c.cookies[auth.DeviceCookieName] = token
	c.DeviceID = device.ID
	return c
}

// AsPerson returns a client on a new device with that person signed in by
// PIN (without the PIN: the session is opened directly).
func (ts *Env) AsPerson(t *testing.T, personID int64) *Client {
	t.Helper()
	c := ts.AsDevice(t)
	token, _, err := ts.Auth.OpenPinSession(t.Context(), c.DeviceID, personID)
	if err != nil {
		t.Fatal(err)
	}
	c.cookies[auth.PinCookieName] = token
	c.PersonID = personID
	return c
}

// AsParent returns a client with Alex, a parent, signed in by PIN.
func (ts *Env) AsParent(t *testing.T) *Client {
	t.Helper()
	return ts.AsPerson(t, ts.Person(t, "Alex").ID)
}

// ParentPIN is the PIN AsParentWithPIN gives Alex.
const ParentPIN = "73918264"

// AsParentWithPIN is AsParent sending a parent's PIN with every request, as
// a write that needs one (settings that change an integration's address, a
// typed key) is made at an enrolled screen.
func (ts *Env) AsParentWithPIN(t *testing.T) *Client {
	t.Helper()
	alex := ts.Person(t, "Alex")
	if err := ts.Auth.SetPIN(t.Context(), alex.ID, ParentPIN); err != nil {
		t.Fatal(err)
	}
	return ts.AsPerson(t, alex.ID).With(auth.ParentPINHeader, ParentPIN)
}

// AsService returns a client holding a new service token with the scope.
func (ts *Env) AsService(t *testing.T, scope string) *Client {
	t.Helper()
	n := ts.devices.Add(1)
	_, secret, err := ts.Auth.APITokenAdd(t.Context(), fmt.Sprintf("Test token %d", n), scope)
	if err != nil {
		t.Fatal(err)
	}
	c := ts.Anonymous()
	c.headers["Authorization"] = "Bearer " + secret
	return c
}

// With returns a copy of the client that also sends a header.
func (c *Client) With(header, value string) *Client {
	clone := c.clone()
	clone.headers[header] = value
	return clone
}

// SetCookie puts a cookie on the client, as if a response had set it.
func (c *Client) SetCookie(name, value string) { c.cookies[name] = value }

// Sign puts the client's cookies and headers on a request a test builds by
// hand, such as one that holds a stream open.
func (c *Client) Sign(req *http.Request) {
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	for name, value := range c.cookies {
		//nolint:gosec // G124: a cookie a test client sends, not one a server sets
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}
}

// At returns a copy of the client that talks to another server: the same
// cookies and headers, sent to a handler a test is serving by itself.
func (c *Client) At(address string) *Client {
	clone := c.clone()
	clone.url = address
	return clone
}

func (c *Client) clone() *Client {
	clone := &Client{
		env: c.env, url: c.url, cookies: map[string]string{}, headers: map[string]string{},
		DeviceID: c.DeviceID, PersonID: c.PersonID,
	}
	for k, v := range c.cookies {
		clone.cookies[k] = v
	}
	for k, v := range c.headers {
		clone.headers[k] = v
	}
	return clone
}

// Do sends a request as the client and returns the response. path is from the
// server's root, such as "/api/v1/people". A body is sent as JSON. Cookies
// the response sets are kept on the client, as a browser would.
func Do(t *testing.T, c *Client, method, path string, body any) *http.Response {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r = bytes.NewReader(b)
	}
	base := c.env.URL
	if c.url != "" {
		base = c.url
	}
	req, err := http.NewRequestWithContext(t.Context(), method, base+path, r)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	c.Sign(req)
	resp, err := c.HTTP().Do(req)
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

// Authorize connects the client's person to an outside system that takes
// OAuth, as a browser would: it asks where to go, then comes back to the
// callback with the code the system would have given and the state it was
// sent with. It returns the address the callback sends the browser on to.
// The system itself is a server the test runs (WithOutside), which is
// asked to trade the code.
func Authorize(t *testing.T, c *Client, key, code string) string {
	t.Helper()
	//nolint:bodyclose // Do closes the body when the test ends
	begun := Do(t, c, http.MethodPost, "/api/v1/integrations/"+key+"/authorize", struct{}{})
	WantStatus(t, begun, http.StatusOK)
	sent, err := url.Parse(Decode[struct {
		URL string `json:"url"`
	}](t, begun).URL)
	if err != nil {
		t.Fatal(err)
	}
	var browser string
	for _, set := range begun.Cookies() {
		if set.Name == "hd_oauth" {
			browser = set.Value
		}
	}
	return CallbackFrom(t, c.env, key, sent.Query().Get("state"), browser, code)
}

// Callback is an outside system sending a browser back with a state and a
// code. The browser has no session there, so it is sent as nobody. It
// returns where the browser is sent on to.
func Callback(t *testing.T, ts *Env, key, state, code string) string {
	t.Helper()
	return CallbackFrom(t, ts, key, state, "", code)
}

// CallbackFrom is Callback from a browser holding the cookie Authorize set,
// when browser is not empty.
func CallbackFrom(t *testing.T, ts *Env, key, state, browser, code string) string {
	t.Helper()
	back := ts.URL + "/api/v1/integrations/" + key + "/authorize/callback?" +
		url.Values{"state": {state}, "code": {code}}.Encode()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, back, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	if browser != "" {
		req.AddCookie(&http.Cookie{Name: "hd_oauth", Value: browser}) //nolint:gosec // G124: a request cookie, as a browser would send it
	}
	// The answer is a redirect to the app, which no test is serving.
	noFollow := &http.Client{Transport: ts.http.Transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := noFollow.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("the callback answered %d, want 303", resp.StatusCode)
	}
	return resp.Header.Get("Location")
}

// Decode reads a JSON response body.
func Decode[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("decode %T: %v", v, err)
	}
	return v
}

// WantStatus fails the test, with the response body, when the status is not
// the one expected.
func WantStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode == want {
		return
	}
	body, _ := io.ReadAll(resp.Body)
	t.Fatalf("%s %s: status %d, want %d; body: %s",
		resp.Request.Method, resp.Request.URL.Path, resp.StatusCode, want, strings.TrimSpace(string(body)))
}

// Problem is the body of an error answer.
type Problem struct {
	Status int    `json:"status"`
	Type   string `json:"type"`
	Detail string `json:"detail"`
	Errors []struct {
		Message  string `json:"message"`
		Location string `json:"location"`
	} `json:"errors"`
}

// WantProblem checks an error answer's status and returns its sentence.
func WantProblem(t *testing.T, resp *http.Response, status int) string {
	t.Helper()
	WantStatus(t, resp, status)
	return Decode[Problem](t, resp).Detail
}

// WantProblemOf checks an error answer's status and returns the whole problem:
// its sentence, its type and the field it names.
func WantProblemOf(t *testing.T, resp *http.Response, status int) Problem {
	t.Helper()
	WantStatus(t, resp, status)
	return Decode[Problem](t, resp)
}

// Published subscribes to the bus and returns a function that reports the
// events this copy published since it was last called, as "type:
// topic,topic". An event another copy published and the bridge brought here
// is not counted: with a twin it arrives when the notify does, which a test
// cannot order. Heard counts those too.
func (ts *Env) Published(t *testing.T) func() []string {
	t.Helper()
	return ts.listen(t, false)
}

// Heard is Published for what this copy hears from the other copies as well:
// the test of the bridge, which waits for an event from the twin.
func (ts *Env) Heard(t *testing.T) func() []string {
	t.Helper()
	return ts.listen(t, true)
}

func (ts *Env) listen(t *testing.T, remote bool) func() []string {
	t.Helper()
	ch, cancel := ts.Bus.Subscribe()
	t.Cleanup(cancel)
	return func() []string {
		var out []string
		for {
			select {
			case e := <-ch:
				if remote || !e.Remote {
					out = append(out, e.Type+": "+strings.Join(e.Topics, ","))
				}
			default:
				return out
			}
		}
	}
}

// Seeded runs the whole development seed on the world's database, as `make
// seed` does, and takes the family it wrote as the world's own. Ask for no
// person before it: the seed makes them.
func (ts *Env) Seeded(t *testing.T) {
	t.Helper()
	if _, err := seed.Run(t.Context(), ts.DB, ts.Clock, ts.Auth, nil, seed.Options{}, ts.Modules.SeedSteps()); err != nil {
		t.Fatal(err)
	}
	family, err := ts.DB.PeopleList(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}
	ts.family = family
}

// HoldsValue reports whether text has value standing on its own. A log is
// full of digits and hex (a timestamp's nanoseconds, a duration, a request
// id), and a short needle such as 4500 turns up in them by chance. A value
// that leaks is a value of its own, so a match that runs into more digits or
// hex on either side is not it. Use it for any test that looks for a PIN, a
// code or an amount in a log or a dump.
func HoldsValue(text, value string) bool {
	return regexp.MustCompile(`(^|[^0-9a-fA-F])` + regexp.QuoteMeta(value) + `([^0-9a-fA-F]|$)`).MatchString(text)
}

// HoldsAmount reports whether text has an amount of money, given in
// milliunits, standing on its own in any form a log could carry it: the
// milliunits (93210), the decimal (93.21 and 93.2).
func HoldsAmount(text string, milliunits int64) bool {
	forms := []string{
		fmt.Sprintf("%d", milliunits),
		fmt.Sprintf("%d.%02d", milliunits/1000, milliunits%1000/10),
		strings.TrimRight(fmt.Sprintf("%d.%03d", milliunits/1000, milliunits%1000), "0"),
	}
	for _, f := range forms {
		if strings.HasSuffix(f, ".") {
			continue
		}
		if HoldsValue(text, f) {
			return true
		}
	}
	return false
}
