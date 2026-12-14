package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// operation is one entry of the OpenAPI document.
type operation struct {
	method, path string
	op           *huma.Operation
}

// operations walks the OpenAPI document of a built server.
func operations(t *testing.T, ts *testServer) []operation {
	t.Helper()
	var out []operation
	for path, item := range ts.Server.api.OpenAPI().Paths {
		for method, op := range map[string]*huma.Operation{
			http.MethodGet: item.Get, http.MethodPut: item.Put, http.MethodPost: item.Post,
			http.MethodDelete: item.Delete, http.MethodPatch: item.Patch, http.MethodHead: item.Head,
			http.MethodOptions: item.Options, http.MethodTrace: item.Trace,
		} {
			if op != nil {
				out = append(out, operation{method, path, op})
			}
		}
	}
	slices.SortFunc(out, func(a, b operation) int { return strings.Compare(a.path+a.method, b.path+b.method) })
	if len(out) < 30 {
		t.Fatalf("walked only %d operations; the document is not being read", len(out))
	}
	return out
}

// Every operation says who may call it. One registered without op() would
// be refused at run time; this makes it fail here first, by name.
func TestEveryOperationHasACapability(t *testing.T) {
	ts := newTestServer(t)
	ids := map[string]bool{}
	for _, o := range operations(t, ts) {
		id := o.op.OperationID
		need, ok := o.op.Metadata[capKey].(auth.Cap)
		if !ok || (need != auth.CapPublic && need != auth.CapWall && need != auth.CapParent) {
			t.Errorf("%s %s (%s) has no capability: build it with op()", o.method, o.path, id)
			continue
		}
		if id == "" || o.op.Summary == "" || len(o.op.Tags) != 1 {
			t.Errorf("%s %s lacks an operation id, a summary or a tag", o.method, o.path)
		}
		if ids[id] {
			t.Errorf("operation id %q is used twice", id)
		}
		ids[id] = true
		// The document tells a reader the same thing the middleware enforces.
		if public := need == auth.CapPublic; public != (len(o.op.Security) == 0) {
			t.Errorf("%s: capability %s but security %v", id, need, o.op.Security)
		}
	}

	// The capabilities the contract gives Foundation's operations.
	want := map[string]auth.Cap{
		"get-health": auth.CapPublic, "stream-events": auth.CapWall, "list-integrations": auth.CapWall,
		"get-session": auth.CapPublic, "enroll-device": auth.CapPublic,
		"start-pin-session": auth.CapWall, "end-pin-session": auth.CapWall,
		"get-settings": auth.CapWall, "update-settings": auth.CapParent,
		"list-people": auth.CapWall, "list-people-details": auth.CapParent, "create-person": auth.CapParent,
		"update-person": auth.CapParent, "delete-person": auth.CapParent,
		"set-person-pin": auth.CapParent, "clear-person-pin": auth.CapParent, "list-pillars": auth.CapWall,
		"list-devices": auth.CapParent, "create-device": auth.CapParent, "update-device": auth.CapParent,
		"rotate-device-token": auth.CapParent, "revoke-device": auth.CapParent,
		"list-api-tokens": auth.CapParent, "create-api-token": auth.CapParent, "revoke-api-token": auth.CapParent,
		"list-todos": auth.CapWall, "complete-todo": auth.CapWall, "reopen-todo": auth.CapWall,
		"get-star-bank": auth.CapWall, "quick-log-goal": auth.CapWall,
	}
	got := map[string]auth.Cap{}
	for _, o := range operations(t, ts) {
		got[o.op.OperationID], _ = o.op.Metadata[capKey].(auth.Cap)
	}
	for id, need := range want {
		if got[id] != need {
			t.Errorf("%s needs %s, want %s", id, got[id], need)
		}
	}
}

// An operation that slipped past op() is refused, whoever asks.
func TestAnOperationWithoutACapabilityIsRefused(t *testing.T) {
	ts := newTestServer(t)
	huma.Register(ts.Server.api, huma.Operation{
		OperationID: "forgotten", Method: http.MethodGet, Path: "/forgotten",
	}, func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })

	for name, c := range map[string]*testClient{
		"nobody": ts.anonymous(), "a parent": ts.asParent(t), "an admin token": ts.asService(t, auth.ScopeAdmin),
	} {
		resp := do(t, c, http.MethodGet, "/api/v1/forgotten", nil)
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403", name, resp.StatusCode)
		}
	}
}

// fill replaces the path parameters of an OpenAPI path with values that pass
// validation, so the request reaches the capability check and, when allowed,
// the handler.
func fill(path string) string {
	path = strings.ReplaceAll(path, "{source}", "chore")
	path = strings.ReplaceAll(path, "{id}", "999999")
	return APIPrefix + path
}

// Each capability, against each kind of caller: nobody is a 401, somebody
// without the right is a 403, and somebody with it gets past the check.
func TestEveryOperationEnforcesItsCapability(t *testing.T) {
	ts := newTestServer(t)
	kid := ts.person(t, "Philip")
	// The signed-in callers are made afresh for each operation: one of the
	// operations is signing out.
	same := func(c *testClient) func() *testClient { return func() *testClient { return c } }
	callers := []struct {
		name   string
		client func() *testClient
		p      auth.Principal
	}{
		{"nobody", same(ts.anonymous()), auth.Principal{Kind: auth.KindNone}},
		{"a device", same(ts.asDevice(t)), auth.Principal{Kind: auth.KindDevice}},
		{
			"a kid by PIN", func() *testClient { return ts.asPerson(t, kid.ID) },
			auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid},
		},
		{
			"a parent by PIN", func() *testClient { return ts.asParent(t) },
			auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent},
		},
		{"a read token", same(ts.asService(t, auth.ScopeRead)), auth.Principal{Kind: auth.KindService, Scope: auth.ScopeRead}},
		{"a write token", same(ts.asService(t, auth.ScopeWrite)), auth.Principal{Kind: auth.KindService, Scope: auth.ScopeWrite}},
		{"an admin token", same(ts.asService(t, auth.ScopeAdmin)), auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}},
	}

	seen := map[auth.Cap]map[int]bool{auth.CapPublic: {}, auth.CapWall: {}, auth.CapParent: {}}
	for _, o := range operations(t, ts) {
		if o.op.OperationID == "stream-events" {
			// A stream never ends; its capability is checked in the stream's
			// own test.
			continue
		}
		need, _ := o.op.Metadata[capKey].(auth.Cap)
		for _, caller := range callers {
			// An empty body: enough to be refused by the capability check,
			// which runs before validation, and a 422 (not a 401 or 403)
			// once past it.
			var body any
			if o.method != http.MethodGet && o.method != http.MethodDelete {
				body = map[string]any{}
			}
			resp := do(t, caller.client(), o.method, fill(o.path), body)
			got := resp.StatusCode

			var want int
			switch {
			case caller.p.Allows(need, o.method):
				want = 0 // anything but 401 or 403
			case !caller.p.Authenticated():
				want = http.StatusUnauthorized
			default:
				want = http.StatusForbidden
			}
			label := fmt.Sprintf("%s (%s) as %s", o.op.OperationID, need, caller.name)
			switch {
			case want != 0 && got != want:
				t.Errorf("%s: status %d, want %d", label, got, want)
			case want == 0 && got == http.StatusUnauthorized:
				t.Errorf("%s: status 401, but the caller has the capability", label)
			case want == 0 && got == http.StatusForbidden && !forbiddenInHandler(o.op.OperationID, caller.p):
				t.Errorf("%s: status 403, but the caller has the capability", label)
			case got >= 500:
				t.Errorf("%s: status %d", label, got)
			}
			if want != 0 {
				seen[need][want] = true
			}
		}
	}
	// The walk really did meet a 401 and a 403 for each capability that can
	// refuse.
	for _, need := range []auth.Cap{auth.CapWall, auth.CapParent} {
		if !seen[need][http.StatusUnauthorized] || !seen[need][http.StatusForbidden] {
			t.Errorf("capability %s: 401 seen %v, 403 seen %v", need,
				seen[need][http.StatusUnauthorized], seen[need][http.StatusForbidden])
		}
	}
}

// forbiddenInHandler lists the 403s that come from a handler's own rule and
// not from the capability: a PIN needs a device under it.
func forbiddenInHandler(operationID string, p auth.Principal) bool {
	return operationID == "start-pin-session" && p.Kind == auth.KindService
}

func TestRefusalsSayWhy(t *testing.T) {
	ts := newTestServer(t)
	device := ts.asDevice(t)

	if got := wantProblem(t, do(t, ts.anonymous(), http.MethodGet, "/api/v1/people", nil), http.StatusUnauthorized); got != "This screen is not set up." {
		t.Errorf("nobody: %q", got)
	}
	if got := wantProblem(t, do(t, device, http.MethodGet, "/api/v1/devices", nil), http.StatusForbidden); got != "This needs a parent." {
		t.Errorf("a device on a parent operation: %q", got)
	}
	read := ts.asService(t, auth.ScopeRead)
	if got := wantProblem(t, do(t, read, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusForbidden); got != "This token can only read." {
		t.Errorf("a read token writing: %q", got)
	}

	// A bad bearer token is a 401 even with good cookies beside it, and even
	// on an operation open to anyone: it never falls through.
	bad := device.with("Authorization", "Bearer hds_not-a-real-token")
	for _, path := range []string{"/api/v1/people", "/api/v1/session", "/api/v1/health"} {
		if got := wantProblem(t, do(t, bad, http.MethodGet, path, nil), http.StatusUnauthorized); got != "That token is not valid." {
			t.Errorf("%s with a bad token: %q", path, got)
		}
	}

	// The guard is on the API only.
	for _, path := range []string{"/healthz", "/", "/admin/people"} {
		if resp := do(t, ts.anonymous(), http.MethodGet, path, nil); resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d for nobody, want 200", path, resp.StatusCode)
		}
	}
}

func TestOriginCheck(t *testing.T) {
	ts := newTestServer(t)
	parent := ts.asParent(t)
	host := strings.TrimPrefix(ts.URL, "http://")
	settings := map[string]any{"timezone": "America/Chicago", "resetWeekday": 7, "dinnerTime": "18:00", "idleSeconds": 90}

	tests := []struct {
		name   string
		origin string
		want   int
	}{
		{"no Origin", "", http.StatusOK},
		{"the Origin the request was sent to", "http://" + host, http.StatusOK},
		{"the same host, any case", "http://" + strings.ToUpper(host), http.StatusOK},
		{"PUBLIC_URL", testPublicURL, http.StatusOK},
		{"a foreign Origin", "https://evil.example", http.StatusForbidden},
		{"the same name on another port", "http://127.0.0.1:1", http.StatusForbidden},
		{"PUBLIC_URL's name on another port", testPublicURL + ":8443", http.StatusForbidden},
		{"an opaque Origin", "null", http.StatusForbidden},
		{"an Origin that does not parse", "http://[::1", http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := parent
			if tt.origin != "" {
				c = parent.with("Origin", tt.origin)
			}
			resp := do(t, c, http.MethodPut, "/api/v1/settings", settings)
			if resp.StatusCode != tt.want {
				t.Fatalf("status %d, want %d", resp.StatusCode, tt.want)
			}
			if tt.want == http.StatusForbidden {
				if got := decode[problem](t, resp).Detail; got != "This request came from another site." {
					t.Fatalf("detail %q", got)
				}
			}
		})
	}

	// Reads are not writes: a foreign page can already issue a GET, and the
	// SameSite cookies decide whether it carries anything.
	foreign := parent.with("Origin", "https://evil.example")
	if resp := do(t, foreign, http.MethodGet, "/api/v1/settings", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("a GET with a foreign Origin: status %d", resp.StatusCode)
	}
	// The check comes before the capability: a foreign write learns nothing
	// about who is signed in.
	if resp := do(t, ts.anonymous().with("Origin", "https://evil.example"), http.MethodPut, "/api/v1/settings", settings); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a foreign write from nobody: status %d, want 403", resp.StatusCode)
	}
	// Public writes are checked too: enrolling sets a cookie.
	enrol := map[string]any{"token": strings.Repeat("x", 30)}
	if resp := do(t, ts.anonymous().with("Origin", "https://evil.example"), http.MethodPost, "/api/v1/session/device", enrol); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a foreign enrol: status %d, want 403", resp.StatusCode)
	}
}

func TestSameOriginUsesPublicURLHostAndPort(t *testing.T) {
	ts := newTestServer(t, func(cfg *auth.Config) { cfg.PublicURL = "https://home.example:8443/" })
	u, _ := url.Parse(ts.URL)
	for origin, want := range map[string]bool{
		"":                          true,
		"https://home.example:8443": true,
		"http://home.example:8443":  true, // the scheme is the proxy's business; host and port are ours
		"https://home.example":      false,
		"http://" + u.Host:          true,
	} {
		if got := ts.Server.sameOrigin(origin, u.Host); got != want {
			t.Errorf("sameOrigin(%q) = %v, want %v", origin, got, want)
		}
	}
}

// The sign-in proxy's headers through the whole stack: honoured from the
// proxy with its secret, ignored otherwise.
func TestSSOThroughTheAPI(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	sso := func(trusted string) func(*auth.Config) {
		return func(cfg *auth.Config) {
			cfg.SSOEnabled = true
			cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix(trusted)}
			cfg.SSOProxySecret = secret
			cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
			cfg.SSOUserHeader = "X-authentik-username"
			cfg.SSOGroupsHeader = "X-authentik-groups"
			cfg.SSOParentGroup = "dashboard-parents"
		}
	}
	signedIn := func(ts *testServer) *testClient {
		return ts.anonymous().
			with("X-authentik-username", "haley").
			with("X-authentik-groups", "family|dashboard-parents")
	}

	// The test client connects from 127.0.0.1.
	ts := newTestServer(t, sso("127.0.0.0/8"))
	resp := do(t, signedIn(ts).with("X-HD-Proxy-Secret", secret), http.MethodGet, "/api/v1/people/details", nil)
	wantStatus(t, resp, http.StatusOK)
	// From the trusted address without the secret, which is every request on
	// the route that skips forward-auth: the headers are a browser's own.
	resp = do(t, signedIn(ts), http.MethodGet, "/api/v1/people/details", nil)
	wantStatus(t, resp, http.StatusUnauthorized)
	resp = do(t, signedIn(ts).with("X-HD-Proxy-Secret", "wrong"), http.MethodGet, "/api/v1/people/details", nil)
	wantStatus(t, resp, http.StatusUnauthorized)

	// From an address that is not a trusted proxy, even with the secret.
	untrusted := newTestServer(t, sso("10.42.0.0/16"))
	resp = do(t, signedIn(untrusted).with("X-HD-Proxy-Secret", secret), http.MethodGet, "/api/v1/people/details", nil)
	wantStatus(t, resp, http.StatusUnauthorized)
}

func TestFailMapsErrorsToAnswers(t *testing.T) {
	ts := newTestServer(t)
	secret := errors.New("pq: password authentication failed for user homedashboard")
	tests := []struct {
		err    error
		status int
		detail string
	}{
		{home.Refused{Msg: "You already spun this week."}, http.StatusConflict, "You already spun this week."},
		{fmt.Errorf("goals: %w", home.ErrForbidden), http.StatusForbidden, "You cannot see or change this."},
		{fmt.Errorf("store: get person: %w", store.ErrNotFound), http.StatusNotFound, "Not found"},
		{store.ErrConflict, http.StatusConflict, "That name is already taken"},
		{store.ErrReferenced, http.StatusConflict, "Still in use"},
		{store.ErrInsufficientStars, http.StatusConflict, "Not enough stars yet"},
		{huma.Error422UnprocessableEntity("date must be a date, as YYYY-MM-DD"), http.StatusUnprocessableEntity, "date must be a date, as YYYY-MM-DD"},
		// Anything else is a 500 that says nothing about why.
		{secret, http.StatusInternalServerError, "internal error"},
		{fmt.Errorf("wrapped: %w", secret), http.StatusInternalServerError, "internal error"},
	}
	for _, tt := range tests {
		got := ts.Server.fail(t.Context(), tt.err)
		status, ok := errors.AsType[huma.StatusError](got)
		if !ok {
			t.Errorf("%v: fail returned %T", tt.err, got)
			continue
		}
		if status.GetStatus() != tt.status || !strings.Contains(got.Error(), tt.detail) {
			t.Errorf("%v: got %d %q, want %d %q", tt.err, status.GetStatus(), got.Error(), tt.status, tt.detail)
		}
		if strings.Contains(got.Error(), "password") {
			t.Errorf("the cause leaked: %q", got.Error())
		}
	}
}
