package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/feeds"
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

// Every operation says who may call it. One registered without kit.Op() would
// be refused at run time; this makes it fail here first, by name.
func TestEveryOperationHasACapability(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	ids := map[string]bool{}
	for _, o := range operations(t, ts) {
		id := o.op.OperationID
		need, ok := kit.CapOf(o.op)
		if !ok || (need != auth.CapPublic && need != auth.CapWall && need != auth.CapParent && need != auth.CapHomeAssistant) {
			t.Errorf("%s %s (%s) has no capability: build it with kit.Op()", o.method, o.path, id)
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
		"get-health": auth.CapPublic, "stream-events": auth.CapWall, "list-integrations": auth.CapParent, "list-connection-states": auth.CapWall,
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
		"get-star-bank": auth.CapWall,
	}
	got := map[string]auth.Cap{}
	for _, o := range operations(t, ts) {
		got[o.op.OperationID], _ = kit.CapOf(o.op)
	}
	for id, need := range want {
		if got[id] != need {
			t.Errorf("%s needs %s, want %s", id, got[id], need)
		}
	}
}

// An operation that slipped past kit.Op() is refused, whoever asks.
func TestAnOperationWithoutACapabilityIsRefused(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	huma.Register(ts.Server.api, huma.Operation{
		OperationID: "forgotten", Method: http.MethodGet, Path: "/forgotten",
	}, func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })

	for name, c := range map[string]*apitest.Client{
		"nobody": ts.Anonymous(), "a parent": ts.AsParent(t), "an admin token": ts.AsService(t, auth.ScopeAdmin),
	} {
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/forgotten", nil)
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
	t.Parallel()
	ts := newTestServer(t)
	kid := ts.Person(t, "Fi")
	// The feeds answer from their sample: with the real sources on, a news
	// read would go to a feed, and its answer would be the network's.
	if err := ts.DB.ModuleSettingsSet(t.Context(), feeds.Module, []byte(`{"sample":true}`)); err != nil {
		t.Fatal(err)
	}
	// The signed-in callers are made afresh for each operation: one of the
	// operations is signing out.
	same := func(c *apitest.Client) func() *apitest.Client { return func() *apitest.Client { return c } }
	callers := []struct {
		name   string
		client func() *apitest.Client
		p      auth.Principal
	}{
		{"nobody", same(ts.Anonymous()), auth.Principal{Kind: auth.KindNone}},
		{"a device", same(ts.AsDevice(t)), auth.Principal{Kind: auth.KindDevice}},
		{
			"a kid by PIN", func() *apitest.Client { return ts.AsPerson(t, kid.ID) },
			auth.Principal{Kind: auth.KindPIN, Role: auth.RoleKid},
		},
		{
			"a parent by PIN", func() *apitest.Client { return ts.AsParent(t) },
			auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent},
		},
		{"a read token", same(ts.AsService(t, auth.ScopeRead)), auth.Principal{Kind: auth.KindService, Scope: auth.ScopeRead}},
		{"a write token", same(ts.AsService(t, auth.ScopeWrite)), auth.Principal{Kind: auth.KindService, Scope: auth.ScopeWrite}},
		{"an admin token", same(ts.AsService(t, auth.ScopeAdmin)), auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}},
	}

	seen := map[auth.Cap]map[int]bool{auth.CapPublic: {}, auth.CapWall: {}, auth.CapParent: {}}
	for _, o := range operations(t, ts) {
		if o.op.OperationID == "stream-events" {
			// A stream never ends; its capability is checked in the stream's
			// own test.
			continue
		}
		if kit.IsSocket(o.op) {
			// A socket route answers 404 to everyone until its way in is
			// open; its refusals are checked in its own test.
			continue
		}
		need, _ := kit.CapOf(o.op)
		for _, caller := range callers {
			// An empty body: enough to be refused by the capability check,
			// which runs before validation, and a 422 (not a 401 or 403)
			// once past it.
			var body any
			if o.method != http.MethodGet && o.method != http.MethodDelete {
				body = map[string]any{}
			}
			resp := apitest.Do(t, caller.client(), o.method, fill(o.path), body)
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
			case want == 0 && got == http.StatusUnauthorized && !unauthorizedInHandler(o.op.OperationID):
				t.Errorf("%s: status 401, but the caller has the capability", label)
			case want == 0 && got == http.StatusForbidden && !forbiddenInHandler(o.op.OperationID, caller.p) &&
				// A write that takes a PIN on the request is refused to a
				// parent without one (secrets_test.go walks who may).
				!takesPIN(o.op):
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
	return operationID == "start-pin-session" && p.Kind == auth.KindService ||
		// A kid's Money is for a kid signed in as themselves, and no one else.
		operationID == "get-money-kid" && !p.Kid() ||
		// Spending stars is for the wall and the people at it: a token has no
		// hand there.
		(operationID == "buy-reward" || operationID == "spin-wheel") && p.Kind == auth.KindService ||
		// An ask is somebody at the screen's, and no token's.
		operationID == "ask-for-movie-film" && p.Kind == auth.KindService ||
		// A camera's picture, and a vacuum's map, is for a screen: a token
		// lives outside the house.
		(operationID == "get-house-camera-picture" || operationID == "get-house-vacuum-map") && p.Kind == auth.KindService ||
		// A contact's private part is for a parent signed in as a person: a
		// token of any scope never reads or writes it (docs/people.md).
		operationID == "set-people-contact-details" && p.Kind == auth.KindService ||
		operationID == "add-people-contact-touch" && p.Kind == auth.KindService ||
		operationID == "remove-people-contact-touch" && p.Kind == auth.KindService ||
		// Notices on a phone are stopped by a person signed in on it.
		operationID == "unsubscribe-push" && p.Kind != auth.KindPIN
}

// unauthorizedInHandler lists the 401s that come from a handler's own rule: a
// claim is finished with its own secret, and every failure is the same 401.
func unauthorizedInHandler(operationID string) bool {
	return operationID == "finish-device-claim"
}

func TestRefusalsSayWhy(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	device := ts.AsDevice(t)

	if got := apitest.WantProblem(t, apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/people", nil), http.StatusUnauthorized); got != "This screen is not set up." {
		t.Errorf("nobody: %q", got)
	}
	if got := apitest.WantProblem(t, apitest.Do(t, device, http.MethodGet, "/api/v1/devices", nil), http.StatusForbidden); got != "This needs a parent." {
		t.Errorf("a device on a parent operation: %q", got)
	}
	read := ts.AsService(t, auth.ScopeRead)
	if got := apitest.WantProblem(t, apitest.Do(t, read, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusForbidden); got != "This token can only read." {
		t.Errorf("a read token writing: %q", got)
	}

	// A bad bearer token is a 401 even with good cookies beside it, and even
	// on an operation open to anyone: it never falls through.
	bad := device.With("Authorization", "Bearer hds_not-a-real-token")
	for _, path := range []string{"/api/v1/people", "/api/v1/session", "/api/v1/health"} {
		if got := apitest.WantProblem(t, apitest.Do(t, bad, http.MethodGet, path, nil), http.StatusUnauthorized); got != "That token is not valid." {
			t.Errorf("%s with a bad token: %q", path, got)
		}
	}

	// The guard is on the API only.
	for _, path := range []string{"/healthz", "/", "/admin/people"} {
		if resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, path, nil); resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d for nobody, want 200", path, resp.StatusCode)
		}
	}
}

func TestOriginCheck(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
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
				c = parent.With("Origin", tt.origin)
			}
			resp := apitest.Do(t, c, http.MethodPut, "/api/v1/settings", settings)
			if resp.StatusCode != tt.want {
				t.Fatalf("status %d, want %d", resp.StatusCode, tt.want)
			}
			if tt.want == http.StatusForbidden {
				if got := apitest.Decode[apitest.Problem](t, resp).Detail; got != "This request came from another site." {
					t.Fatalf("detail %q", got)
				}
			}
		})
	}

	// Reads are not writes: a foreign page can already issue a GET, and the
	// SameSite cookies decide whether it carries anything.
	foreign := parent.With("Origin", "https://evil.example")
	if resp := apitest.Do(t, foreign, http.MethodGet, "/api/v1/settings", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("a GET with a foreign Origin: status %d", resp.StatusCode)
	}
	// The check comes before the capability: a foreign write learns nothing
	// about who is signed in.
	if resp := apitest.Do(t, ts.Anonymous().With("Origin", "https://evil.example"), http.MethodPut, "/api/v1/settings", settings); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a foreign write from nobody: status %d, want 403", resp.StatusCode)
	}
	// Public writes are checked too: enrolling sets a cookie.
	enroll := map[string]any{"token": strings.Repeat("x", 30)}
	if resp := apitest.Do(t, ts.Anonymous().With("Origin", "https://evil.example"), http.MethodPost, "/api/v1/session/device", enroll); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a foreign enroll: status %d, want 403", resp.StatusCode)
	}
}

func TestSameOriginUsesPublicURLHostAndPort(t *testing.T) {
	t.Parallel()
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

// The sign-in proxy's headers through the whole stack: honored from the
// proxy with its secret, ignored otherwise.
func TestSSOThroughTheAPI(t *testing.T) {
	t.Parallel()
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
	signedIn := func(ts *testServer) *apitest.Client {
		return ts.Anonymous().
			With("X-authentik-username", "jo").
			With("X-authentik-groups", "family|dashboard-parents")
	}

	// The test client connects from 127.0.0.1.
	ts := newTestServer(t, sso("127.0.0.0/8"))
	resp := apitest.Do(t, signedIn(ts).With("X-HD-Proxy-Secret", secret), http.MethodGet, "/api/v1/people/details", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	// From the trusted address without the secret, which is every request on
	// the route that skips forward-auth: the headers are a browser's own.
	resp = apitest.Do(t, signedIn(ts), http.MethodGet, "/api/v1/people/details", nil)
	apitest.WantStatus(t, resp, http.StatusUnauthorized)
	resp = apitest.Do(t, signedIn(ts).With("X-HD-Proxy-Secret", "wrong"), http.MethodGet, "/api/v1/people/details", nil)
	apitest.WantStatus(t, resp, http.StatusUnauthorized)

	// From an address that is not a trusted proxy, even with the secret.
	untrusted := newTestServer(t, sso("10.42.0.0/16"))
	resp = apitest.Do(t, signedIn(untrusted).With("X-HD-Proxy-Secret", secret), http.MethodGet, "/api/v1/people/details", nil)
	apitest.WantStatus(t, resp, http.StatusUnauthorized)
}

// Every write says what it tells the other screens: kit.Tells, kit.Touches
// when its handler publishes by itself, or kit.Quiet with a reason. A write
// that says nothing leaves every other screen showing what was true before.
func TestEveryWriteSaysWhatItTells(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	for _, o := range operations(t, ts) {
		told, tells := kit.ToldBy(o.op)
		switch {
		case o.method == http.MethodGet:
			if tells || kit.IsQuiet(o.op) {
				t.Errorf("%s %s reads, and a read tells nobody: drop its kit.Tells", o.method, o.path)
			}
		case tells && kit.IsQuiet(o.op):
			t.Errorf("%s %s is both kit.Quiet and telling", o.method, o.path)
		case tells && len(told.Topics) == 0:
			t.Errorf("%s %s tells of %q and names no topic, so no screen would read anything again", o.method, o.path, told.Event)
		case !tells && !kit.IsQuiet(o.op):
			t.Errorf("%s %s (%s) changes something and does not say what it tells: add kit.Tells, kit.Touches or kit.Quiet",
				o.method, o.path, o.op.OperationID)
		}
	}
}

// TestParentNeededIsSaidWhereAParentCouldStepIn walks every operation: a
// parent-only route answers a bare wall and a kid 403 with the problem type
// parent_needed, and nobody else gets it from the capability check: not a
// parent, not a caller with no screen, not a token. A route that is not
// parent-only never sends it to a parent, a token or nobody.
func TestParentNeededIsSaidWhereAParentCouldStepIn(t *testing.T) {
	t.Parallel()
	const secret = "0123456789abcdef0123456789abcdef"
	ts := newTestServer(t, func(cfg *auth.Config) {
		cfg.SSOEnabled = true
		cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		cfg.SSOProxySecret = secret
		cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
		cfg.SSOUserHeader = "X-authentik-username"
		cfg.SSOGroupsHeader = "X-authentik-groups"
		cfg.SSOParentGroup = "dashboard-parents"
	})
	kid := ts.Person(t, "Fi")
	proxyKid := "pip"
	if _, err := ts.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Pip", Initial: "P", Color: "#0c8599", Role: "kid", SSOSubject: &proxyKid, SortOrder: 9, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := ts.DB.ModuleSettingsSet(t.Context(), feeds.Module, []byte(`{"sample":true}`)); err != nil {
		t.Fatal(err)
	}
	callers := []struct {
		name    string
		client  func() *apitest.Client
		stepsIn bool // a parent could take over at this caller's screen
	}{
		{"nobody", ts.Anonymous, false},
		{"a device", func() *apitest.Client { return ts.AsDevice(t) }, true},
		{"a kid by PIN", func() *apitest.Client { return ts.AsPerson(t, kid.ID) }, true},
		{"a parent by PIN", func() *apitest.Client { return ts.AsParent(t) }, false},
		{"a kid on their own phone", func() *apitest.Client {
			return ts.Anonymous().With("X-HD-Proxy-Secret", secret).
				With("X-authentik-username", proxyKid).With("X-authentik-groups", "family")
		}, false},
		{"a read token", func() *apitest.Client { return ts.AsService(t, auth.ScopeRead) }, false},
		{"a write token", func() *apitest.Client { return ts.AsService(t, auth.ScopeWrite) }, false},
	}
	parentOnly := 0
	for _, o := range operations(t, ts) {
		if o.op.OperationID == "stream-events" {
			continue
		}
		need, _ := kit.CapOf(o.op)
		for _, c := range callers {
			var body any
			if o.method != http.MethodGet && o.method != http.MethodDelete {
				body = map[string]any{}
			}
			resp := apitest.Do(t, c.client(), o.method, fill(o.path), body)
			status := resp.StatusCode
			// Any answer may be read: a good one has no type.
			var problem struct {
				Type string `json:"type"`
			}
			raw, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			_ = json.Unmarshal(raw, &problem)
			said := problem.Type == kit.ParentNeeded
			label := fmt.Sprintf("%s (%s) as %s", o.op.OperationID, need, c.name)
			switch {
			case need == auth.CapParent && c.stepsIn:
				parentOnly++
				if status != http.StatusForbidden || !said {
					t.Errorf("%s: status %d, type %q, want 403 parent_needed", label, status, problem.Type)
				}
			case said && (need != auth.CapParent && c.stepsIn):
				// A module's own parent check, through kit.NeedsParent: a
				// 403, and a kid or a screen is who gets it.
				if status != http.StatusForbidden {
					t.Errorf("%s: type parent_needed on status %d", label, status)
				}
			case said && takesPIN(o.op) && c.name == "a parent by PIN":
				// A parent at a screen gives the PIN once more for this write.
			case said:
				t.Errorf("%s: sent parent_needed (status %d), and a parent could not step in", label, status)
			}
		}
	}
	if parentOnly == 0 {
		t.Error("the walk met no parent-only operation")
	}
}

// takesPIN reports whether an operation was marked kit.NeedsPIN.
func takesPIN(o *huma.Operation) bool {
	_, marked := kit.TakesPIN(o)
	return marked
}
