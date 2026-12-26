package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/httpserver"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// liveMessage is one server-sent event as the browser's EventSource sees it.
type liveMessage struct {
	event string
	data  string
}

// stream opens the event stream at baseURL as c and returns its messages. The
// channel closes when the stream ends.
func stream(t *testing.T, c *apitest.Client, baseURL string) <-chan liveMessage {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/events", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	c.Sign(req)
	hc := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(hc.CloseIdleConnections)
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	apitest.WantStatus(t, resp, http.StatusOK)
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("Content-Type = %q, want text/event-stream", ct)
	}

	out := make(chan liveMessage, 16)
	go func() {
		defer close(out)
		var msg liveMessage
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			switch {
			case strings.HasPrefix(line, "event:"):
				msg.event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
			case strings.HasPrefix(line, "data:"):
				msg.data = strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			case line == "" && msg != (liveMessage{}):
				out <- msg
				msg = liveMessage{}
			}
		}
	}()
	return out
}

// next waits for the stream's next message.
func next(t *testing.T, messages <-chan liveMessage) liveMessage {
	t.Helper()
	select {
	case msg, open := <-messages:
		if !open {
			t.Fatal("the stream ended")
		}
		return msg
	case <-time.After(5 * time.Second):
		t.Fatal("no message within 5 seconds")
		return liveMessage{}
	}
}

func TestEventStreamSendsHelloThenChangesUnderTheirOwnNames(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	messages := stream(t, ts.AsDevice(t), ts.URL)

	hello := next(t, messages)
	if hello.event != "hello" {
		t.Fatalf("the first message is %q, want hello", hello.event)
	}
	var h wire.LiveHello
	if err := json.Unmarshal([]byte(hello.data), &h); err != nil || h.Version != "test" {
		t.Fatalf("hello data %q: %+v %v", hello.data, h, err)
	}

	// The payload stays inside the process: the stream says what kind of
	// thing changed and which queries to refetch, nothing more.
	ts.Bus.Publish(t.Context(), events.Event{
		Type: "chore.completed", Topics: []string{"todos", "stars"},
		Data: map[string]any{"secret": "Fi did the bins"},
	})
	change := next(t, messages)
	if change.event != "change" {
		t.Fatalf("a published event went out as %q, want change", change.event)
	}
	if strings.Contains(change.data, "Fi") || strings.Contains(change.data, "secret") {
		t.Fatalf("the payload crossed the stream: %s", change.data)
	}
	var c wire.LiveChange
	if err := json.Unmarshal([]byte(change.data), &c); err != nil {
		t.Fatal(err)
	}
	if c.Type != "chore.completed" || !slices.Equal(c.Topics, []string{"todos", "stars"}) {
		t.Fatalf("change: %+v", c)
	}

	// An event with no topics still goes out, with a list and not null.
	ts.Bus.Publish(t.Context(), events.Event{Type: "token.created"})
	if msg := next(t, messages); msg.event != "change" || !strings.Contains(msg.data, `"topics":[]`) {
		t.Fatalf("an event with no topics: %+v", msg)
	}
}

func TestEventStreamPings(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	// This server's own interval: nothing shared with the tests running beside it.
	ts.Server.pingEvery = 20 * time.Millisecond
	messages := stream(t, ts.AsDevice(t), ts.URL)
	if msg := next(t, messages); msg.event != "hello" {
		t.Fatalf("first message %q", msg.event)
	}
	ping := next(t, messages)
	if ping.event != "ping" {
		t.Fatalf("got %q, want ping", ping.event)
	}
	var p wire.LivePing
	if err := json.Unmarshal([]byte(ping.data), &p); err != nil || !p.At.Equal(testNow) {
		t.Fatalf("ping data %q: %v", ping.data, err)
	}
}

func TestEventStreamNeedsADevice(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/events", nil)
	apitest.WantStatus(t, resp, http.StatusUnauthorized)
}

// The real server has a write timeout, and the stream has to outlive it: a
// wall that lost its stream after a minute would only ever update by polling.
func TestEventStreamOutlivesTheWriteTimeout(t *testing.T) {
	// This test measures real time (the exception to "no timing in tests"):
	// the write deadline is the socket's own and no clock of ours reaches it.
	// The timeouts are a full second, so a box under load that is slow to
	// answer the first request still stays inside them, and each wait is
	// half as long again as the write timeout. Not parallel for the same reason.
	const timeout = time.Second
	ts := newTestServer(t)

	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := httpserver.New(ln.Addr().String(), ts.Handler, httpserver.Timeouts{
		ReadHeader: timeout, Read: timeout, Write: timeout, Idle: timeout,
	})
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	baseURL := "http://" + ln.Addr().String()

	// The timeout is real: an ordinary request on this server still works.
	hc := &http.Client{Transport: &http.Transport{}}
	t.Cleanup(hc.CloseIdleConnections)
	resp, err := hc.Get(baseURL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	messages := stream(t, ts.AsDevice(t), baseURL)
	if msg := next(t, messages); msg.event != "hello" {
		t.Fatalf("first message %q", msg.event)
	}

	// Well past both timeouts, twice over.
	for _, kind := range []string{"first.change", "second.change"} {
		time.Sleep(timeout + timeout/2)
		ts.Bus.Publish(t.Context(), events.Event{Type: kind, Topics: []string{"todos"}})
		msg := next(t, messages)
		if msg.event != "change" || !strings.Contains(msg.data, kind) {
			t.Fatalf("after the write timeout: %+v", msg)
		}
	}
}

func TestEventStreamEndsWhenItFallsBehind(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	// A reader that stops reading: take hello, then publish far more bytes
	// than the sockets hold, so the handler blocks on a write while the bus
	// fills its subscription's buffer and drops it.
	messages := stream(t, ts.AsDevice(t), ts.URL)
	if msg := next(t, messages); msg.event != "hello" {
		t.Fatalf("first message %q", msg.event)
	}
	big := strings.Repeat("x", 30_000)
	for range 1500 {
		ts.Bus.Publish(t.Context(), events.Event{Type: big, Topics: []string{"todos"}})
	}
	// Reading again, the stream still delivers what it had, then ends.
	for {
		select {
		case _, open := <-messages:
			if !open {
				return
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the stream did not end after it fell behind")
		}
	}
}

// Admin lists the outside systems the modules use, each waiting for the
// secrets the server was not started with, then what the plan names and
// nobody has built, each as planned. The list is the parents': a wall is
// refused.
func TestIntegrationsListsWhatIsPlanned(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	apitest.WantStatus(t, apitest.Do(t, ts.AsDevice(t), http.MethodGet, "/api/v1/integrations", nil), http.StatusForbidden)
	list := apitest.Decode[wire.IntegrationList](t, apitest.Do(t, ts.AsParent(t), http.MethodGet, "/api/v1/integrations", nil))
	keys := make([]string, 0, 10)
	for _, i := range list.Integrations {
		keys = append(keys, i.Key)
		if i.Key == "google_calendar" || i.Key == "ynab" {
			if i.State != "needs_setup" || i.Module == "" || len(i.MissingEnv) != 2 || !i.IsPerPerson || !i.CanSync {
				t.Errorf("%s is built: %+v", i.Key, i)
			}
			continue
		}
		if i.Key == "immich" {
			if i.State != "needs_setup" || i.Module != "idle" || !i.CanSync || len(i.MissingEnv) != 1 {
				t.Errorf("immich is built: %+v", i)
			}
			continue
		}
		if i.Key == "mealie" {
			if i.State != "needs_setup" || i.Module != "meals" || !i.CanSync || len(i.MissingEnv) != 1 {
				t.Errorf("mealie is built: %+v", i)
			}
			continue
		}
		if i.Key == "seerr" {
			if i.State != "needs_setup" || i.Module != "movies" || !i.CanSync || len(i.MissingEnv) != 1 {
				t.Errorf("seerr is built: %+v", i)
			}
			continue
		}
		if i.Key == "strava" {
			if i.State != "needs_setup" || i.Module != "fitness" || !i.CanSync || len(i.MissingEnv) != 2 {
				t.Errorf("strava is built: %+v", i)
			}
			continue
		}
		if i.Key == "home_assistant" {
			if i.State != "needs_setup" || i.Module != "house" || !i.CanSync || len(i.MissingEnv) != 1 {
				t.Errorf("home_assistant is built: %+v", i)
			}
			continue
		}
		if i.Key == "webpush" {
			if i.State != "needs_setup" || i.Module != "admin" || i.CanSync || len(i.MissingEnv) != 1 {
				t.Errorf("webpush is built: %+v", i)
			}
			continue
		}
		if i.Key == "news_headlines" || i.Key == "stock_prices" {
			if i.State != "ready" || i.Module != "basics" {
				t.Errorf("%s is built: %+v", i.Key, i)
			}
			continue
		}
		// A list a screen walks is never null, built or planned.
		if i.Accounts == nil || i.Fields == nil || i.MissingEnv == nil {
			t.Errorf("%s has a null list: %+v", i.Key, i)
		}
		if i.State != "planned" || i.Module != "" || !strings.Contains(i.Detail, "Phase ") {
			t.Errorf("%s: state %q, module %q, detail %q", i.Key, i.State, i.Module, i.Detail)
		}
	}
	want := []string{"google_calendar", "mealie", "home_assistant", "seerr", "strava", "ynab", "news_headlines", "stock_prices", "immich", "webpush", "gmail", "actual", "plex", "voice", "authentik"}
	if !slices.Equal(keys, want) {
		t.Fatalf("keys %v", keys)
	}
	// One nobody has built cannot be set up or asked.
	apitest.WantStatus(t, apitest.Do(t, ts.AsParent(t), http.MethodPut, "/api/v1/integrations/gmail",
		wire.IntegrationInput{Settings: map[string]string{}}), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, ts.AsParent(t), http.MethodPost, "/api/v1/integrations/gmail/check", nil),
		http.StatusNotFound)
}

func TestHealthIsDegradedWhenTheDatabaseIsGone(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	ts.DB.Close()
	resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/health", nil)
	apitest.WantStatus(t, resp, http.StatusServiceUnavailable)
	h := apitest.Decode[wire.Health](t, resp)
	if h.Status != "degraded" || h.Database != "unreachable" || h.Version != "test" {
		t.Fatalf("health: %+v", h)
	}
	// The liveness probe does not care: restarting the app does not bring a
	// database back.
	apitest.WantStatus(t, apitest.Do(t, ts.Anonymous(), http.MethodGet, "/healthz", nil), http.StatusOK)
	// And anything that needs the database is a 500 that says nothing.
	holder := ts.Anonymous()
	holder.SetCookie(auth.DeviceCookieName, "hdd_anything")
	resp = apitest.Do(t, holder, http.MethodGet, "/api/v1/session", nil)
	if got := apitest.WantProblem(t, resp, http.StatusInternalServerError); got != "internal error" {
		t.Fatalf("detail %q", got)
	}
}

func TestOpenAPIDocumentIsServed(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/openapi.json", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	doc := apitest.Decode[struct {
		Paths      map[string]any `json:"paths"`
		Components struct {
			SecuritySchemes map[string]any `json:"securitySchemes"`
		} `json:"components"`
	}](t, resp)
	if doc.Paths["/people"] == nil || doc.Paths["/todos/{source}/{id}/done"] == nil {
		t.Fatalf("paths missing from the document: %d paths", len(doc.Paths))
	}
	for scheme := range kit.SecuritySchemes() {
		if doc.Components.SecuritySchemes[scheme] == nil {
			t.Errorf("security scheme %q missing", scheme)
		}
	}
}

func TestEveryRequestHasAnIDThatIsInTheLog(t *testing.T) {
	t.Parallel()
	var out apitest.LogBuffer
	env := apitest.Start(t, func(p apitest.Parts) http.Handler {
		return New(Deps{Home: p.Home, Modules: p.Modules, Auth: p.Auth}).Handler()
	}, apitest.WithLog(slog.New(slog.NewTextHandler(&out, nil))))
	resp := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/people", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	id := resp.Header.Get("X-Request-Id")
	if len(id) != 12 {
		t.Fatalf("X-Request-Id %q", id)
	}
	// The request line is written after the response is sent.
	out.WaitFor(t, "a request line with id "+id, func(log string) bool {
		return strings.Contains(log, "request_id="+id) && strings.Contains(log, "path=/api/v1/people")
	})
	other := apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/people", nil)
	if other.Header.Get("X-Request-Id") == id {
		t.Fatal("two requests share an id")
	}
}

// The request line names the route that took the request, the bytes sent and
// the page it came from, and nothing a caller could use to put more in the
// log: no query, no host of the Referer, no control characters, no long text.
func TestTheRequestLineHasRouteBytesAndPage(t *testing.T) {
	t.Parallel()
	var out apitest.LogBuffer
	env := apitest.Start(t, func(p apitest.Parts) http.Handler {
		return New(Deps{Home: p.Home, Modules: p.Modules, Auth: p.Auth}).Handler()
	}, apitest.WithLog(slog.New(slog.NewJSONHandler(&out, nil))))
	wall := env.AsDevice(t)
	tests := []struct {
		name, path, referer string
		wantRoute, wantPage string
		wantBytes           bool
	}{
		{"a route with a parameter", "/api/v1/boards/goals", "", "/api/v1/boards/{key}", "", true},
		{"a plain route and its page", "/api/v1/people", "http://wall.test/chores?token=secret#frag", "/api/v1/people", "/chores", true},
		{"a query is not in the line", "/api/v1/people?key=sekrit", "", "/api/v1/people", "", true},
		{"a path nothing in the API took", "/api/v1/nothing/here/at-all", "", "/api/v1/", "", true},
		{"a hostile referer", "/api/v1/people", "http://user:pw@evil.test/a%0Ab%0D%00c\u202ed?x=1", "/api/v1/people", "/abcd", true},
		{"a long referer", "/api/v1/people", "http://wall.test/" + strings.Repeat("a", 500), "/api/v1/people", "/" + strings.Repeat("a", 119), true},
		{"a referer that is not a URL", "/api/v1/people", "%zz", "/api/v1/people", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, wall.With("Referer", tc.referer), http.MethodGet, tc.path, nil)
			id := resp.Header.Get("X-Request-Id")
			line := out.WaitFor(t, "the line of "+id, func(log string) bool { return strings.Contains(log, `"request_id":"`+id+`"`) })
			var got map[string]any
			for _, l := range strings.Split(line, "\n") {
				if strings.Contains(l, `"request_id":"`+id+`"`) {
					if err := json.Unmarshal([]byte(l), &got); err != nil {
						t.Fatal(err)
					}
				}
			}
			route, _ := got["route"].(string)
			if route != tc.wantRoute {
				t.Errorf("route %q, want %q", route, tc.wantRoute)
			}
			page, _ := got["page"].(string)
			if page != tc.wantPage {
				t.Errorf("page %q, want %q", page, tc.wantPage)
			}
			if b, _ := got["bytes"].(float64); tc.wantBytes && b <= 0 {
				t.Errorf("bytes %v, want some", got["bytes"])
			}
			if p, _ := got["path"].(string); strings.ContainsAny(p, "?#") {
				t.Errorf("path %q has a query", p)
			}
			text := fmt.Sprint(got)
			for _, secret := range []string{"sekrit", "secret", "evil.test", "pw@"} {
				if strings.Contains(text, secret) {
					t.Errorf("the line carries %q: %v", secret, got)
				}
			}
		})
	}
}

// The wall reads whether each outside system is on, whoever is at the
// screen, and gets nothing but the key, the name and the state.
func TestConnectionStatesAreForAnyReader(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	for _, who := range []*apitest.Client{ts.AsDevice(t), ts.AsParent(t)} {
		list := apitest.Decode[wire.ConnectionStateList](t, apitest.Do(t, who, http.MethodGet, "/api/v1/integrations/states", nil))
		got := map[string]string{}
		for _, c := range list.States {
			got[c.Key] = c.State
			if c.Name == "" {
				t.Errorf("%s has no name", c.Key)
			}
		}
		if got["ynab"] != "needs_setup" || got["actual"] != "planned" {
			t.Errorf("states = %v", got)
		}
	}
}

// A request the mux refuses before any route (a method it does not serve) is
// logged as "unmatched", not as its raw path a second time.
func TestAnUnmatchedRouteIsLoggedAsAFixedWord(t *testing.T) {
	t.Parallel()
	var m statusRecorder
	if got := m.route(); got != unmatchedRoute {
		t.Errorf("route %q, want %q", got, unmatchedRoute)
	}
	m.pattern = "GET /api/v1/goals/{id}"
	if got := m.route(); got != "/api/v1/goals/{id}" {
		t.Errorf("route %q", got)
	}
}
