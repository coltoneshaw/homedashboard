package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// asHomeAssistant returns a client holding a new Home Assistant link token.
func asHomeAssistant(t *testing.T, ts *testServer) *apitest.Client {
	t.Helper()
	_, secret, _, err := ts.Auth.HouseLinkTokenMake(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	return ts.Anonymous().With("Authorization", "Bearer "+secret)
}

// The facts route does not exist yet (D brings it). This test registers a
// stand-in at the exact method and path of each link route not yet there,
// with the capability it will have, then walks every registered operation
// with the link token: each answers 403 but those two. The link itself is
// reached when its answer is not a refusal of the token; without the
// upgrade headers it is not a websocket.
func TestHomeAssistantTokenReachesOnlyItsRoutes(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	for _, r := range homeAssistantRoutes {
		if pi := ts.Server.api.OpenAPI().Paths[r.path]; r.method == http.MethodGet && pi != nil && pi.Get != nil {
			continue
		}
		huma.Register(ts.Server.api, kit.Op("stand-in"+strings.ReplaceAll(r.path, "/", "-"), r.method, r.path,
			"A stand-in for a link route", "Test", auth.CapHomeAssistant),
			func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
	}
	ha := asHomeAssistant(t, ts)

	reached := 0
	for _, o := range operations(t, ts) {
		need, _ := kit.CapOf(o.op)
		allowed := homeAssistantAllows(o.op)
		if need == auth.CapHomeAssistant && !allowed {
			t.Errorf("%s %s is for the link token but not on homeAssistantRoutes", o.method, o.path)
		}
		var body any
		if o.method != http.MethodGet && o.method != http.MethodDelete {
			body = map[string]any{}
		}
		resp := apitest.Do(t, ha, o.method, fill(o.path), body)
		label := fmt.Sprintf("%s %s (%s)", o.method, o.path, o.op.OperationID)
		if allowed {
			reached++
			if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden ||
				resp.StatusCode == http.StatusNotFound || resp.StatusCode >= 500 {
				t.Errorf("%s: status %d, want it reached", label, resp.StatusCode)
			}
			continue
		}
		if got := apitest.WantProblem(t, resp, http.StatusForbidden); got != notForHomeAssistant {
			t.Errorf("%s: %q", label, got)
		}
	}
	if reached != len(homeAssistantRoutes) {
		t.Errorf("reached %d routes, want %d", reached, len(homeAssistantRoutes))
	}

	// Nothing else opens the link's routes.
	kid := ts.Person(t, "Fi")
	for name, c := range map[string]*apitest.Client{
		"nobody": ts.Anonymous(), "a device": ts.AsDevice(t), "a kid": ts.AsPerson(t, kid.ID), "a parent": ts.AsParent(t),
		"a read token": ts.AsService(t, auth.ScopeRead), "a write token": ts.AsService(t, auth.ScopeWrite),
		"an admin token": ts.AsService(t, auth.ScopeAdmin),
	} {
		for _, r := range homeAssistantRoutes {
			got := apitest.Do(t, c, r.method, APIPrefix+r.path, nil).StatusCode
			if got != http.StatusUnauthorized && got != http.StatusForbidden {
				t.Errorf("%s on %s %s: status %d, want refused", name, r.method, r.path, got)
			}
		}
	}
}

// CapWall and CapParent never admit the link token, whatever the method.
func TestHomeAssistantScopeHasNoOtherCapability(t *testing.T) {
	t.Parallel()
	p := auth.Principal{Kind: auth.KindService, Scope: auth.ScopeHomeAssistant, TokenID: 1}
	cases := []struct {
		need   auth.Cap
		method string
		want   bool
	}{
		{auth.CapWall, http.MethodGet, false},
		{auth.CapWall, http.MethodPost, false},
		{auth.CapParent, http.MethodGet, false},
		{auth.CapParent, http.MethodDelete, false},
		{auth.CapHomeAssistant, http.MethodGet, true},
	}
	for _, c := range cases {
		if got := p.Allows(c.need, c.method); got != c.want {
			t.Errorf("%s %s: %v, want %v", c.need, c.method, got, c.want)
		}
	}
	if p.Parent() {
		t.Error("the link token is a parent")
	}
	for _, other := range []auth.Principal{
		{Kind: auth.KindService, Scope: auth.ScopeAdmin},
		{Kind: auth.KindPIN, Role: auth.RoleParent},
		{Kind: auth.KindDevice},
	} {
		if other.Allows(auth.CapHomeAssistant, http.MethodGet) {
			t.Errorf("%+v reaches a link route", other)
		}
	}
}

func TestHouseLinkTokenLifecycle(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	// The PIN first: setting it signs Alex out elsewhere.
	typing := ts.AsParentWithPIN(t)
	parent := ts.AsParent(t)
	events := ts.Published(t)
	const path = "/api/v1/house/link/token"

	state := apitest.Decode[wire.HouseLinkTokenState](t, apitest.Do(t, parent, http.MethodGet, path, nil))
	if state.Token != nil {
		t.Fatalf("a token before any was made: %+v", state.Token)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, path, nil), http.StatusNotFound)

	// Who may make, read and revoke it: a parent, and making takes the PIN
	// on the write every time.
	refused := []struct {
		name   string
		client *apitest.Client
		method string
	}{
		{"a parent without the PIN", parent, http.MethodPost},
		{"an admin token", ts.AsService(t, auth.ScopeAdmin), http.MethodPost},
		{"a device", ts.AsDevice(t), http.MethodPost},
		{"a device", ts.AsDevice(t), http.MethodGet},
		{"a write token", ts.AsService(t, auth.ScopeWrite), http.MethodDelete},
	}
	for _, r := range refused {
		if got := apitest.Do(t, r.client, r.method, path, nil).StatusCode; got < 400 {
			t.Errorf("%s %s: status %d, want refused", r.name, r.method, got)
		}
	}
	events()

	makeOne := func() wire.HouseLinkTokenMade {
		t.Helper()
		resp := apitest.Do(t, typing, http.MethodPost, path, nil)
		apitest.WantStatus(t, resp, http.StatusCreated)
		return apitest.Decode[wire.HouseLinkTokenMade](t, resp)
	}
	first := makeOne()
	if !strings.HasPrefix(first.Secret, "hds_") || first.Token.CreatedBy == nil || *first.Token.CreatedBy != "Alex" {
		t.Fatalf("made: %+v", first.Token)
	}
	if got := events(); !slices.Equal(got, []string{"token.revoked: tokens"}) {
		t.Fatalf("events after make: %v", got)
	}

	// The token reaches no ordinary route, and its use is recorded.
	ha := ts.Anonymous().With("Authorization", "Bearer "+first.Secret)
	if got := apitest.WantProblem(t, apitest.Do(t, ha, http.MethodGet, "/api/v1/session", nil), http.StatusForbidden); got != notForHomeAssistant {
		t.Fatalf("the link token on the session: %q", got)
	}
	resp := apitest.Do(t, parent, http.MethodGet, path, nil)
	raw := mustJSON(t, apitest.Decode[map[string]any](t, resp))
	if strings.Contains(raw, first.Secret) || strings.Contains(raw, "hds_") || strings.Contains(raw, auth.HashToken(first.Secret)) {
		t.Fatalf("the read carries the token: %s", raw)
	}
	state = apitest.Decode[wire.HouseLinkTokenState](t, apitest.Do(t, parent, http.MethodGet, path, nil))
	if state.Token == nil || state.Token.LastUsedAt == nil || !state.Token.CreatedAt.Equal(testNow) || *state.Token.CreatedBy != "Alex" {
		t.Fatalf("state: %+v", state.Token)
	}

	// It is not an ordinary token: not listed, not revoked there, and its
	// name does not take an ordinary token's. POST /tokens never makes one.
	list := apitest.Decode[wire.ApiTokenList](t, apitest.Do(t, parent, http.MethodGet, "/api/v1/tokens", nil))
	if len(list.Tokens) != 2 { // the admin and write tokens above
		t.Fatalf("the tokens list: %+v", list.Tokens)
	}
	live, err := ts.DB.HouseLinkTokenGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/tokens/"+itoa(live.ID), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, typing, http.MethodPost, "/api/v1/tokens",
		wire.ApiTokenInput{Name: "Home Assistant", Scope: "read"}), http.StatusCreated)
	apitest.WantStatus(t, apitest.Do(t, typing, http.MethodPost, "/api/v1/tokens",
		map[string]string{"name": "Sneaky", "scope": auth.ScopeHomeAssistant}), http.StatusUnprocessableEntity)
	events()

	// A new one ends the old one at once.
	second := makeOne()
	if second.Secret == first.Secret {
		t.Fatal("the same secret twice")
	}
	if got := events(); !slices.Equal(got, []string{"token.revoked: tokens"}) {
		t.Fatalf("events after a new one: %v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, ha, http.MethodGet, "/api/v1/session", nil), http.StatusUnauthorized)
	ha = ts.Anonymous().With("Authorization", "Bearer "+second.Secret)
	apitest.WantStatus(t, apitest.Do(t, ha, http.MethodGet, "/api/v1/session", nil), http.StatusForbidden)

	// Revoked: dead at once, and told.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, path, nil), http.StatusNoContent)
	if got := events(); !slices.Equal(got, []string{"token.revoked: tokens"}) {
		t.Fatalf("events after revoke: %v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, ha, http.MethodGet, "/api/v1/session", nil), http.StatusUnauthorized)
	state = apitest.Decode[wire.HouseLinkTokenState](t, apitest.Do(t, parent, http.MethodGet, path, nil))
	if state.Token != nil {
		t.Fatalf("a token after revoke: %+v", state.Token)
	}

	// The log says who made and revoked it, never the token or its hash.
	entries, err := ts.DB.LogEntries(t.Context(), store.LogFilter{Module: platformModule, Limit: 500, Levels: []string{"debug", "info", "warn", "error"}})
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, e := range entries {
		line := mustJSON(t, e)
		for _, secret := range []string{first.Secret, second.Secret} {
			if strings.Contains(line, secret) || strings.Contains(line, auth.HashToken(secret)) {
				t.Fatalf("the log carries a token: %s", line)
			}
		}
		if strings.HasPrefix(e.Kind, "house_link_token_") {
			kinds = append(kinds, e.Kind+": "+e.Title)
		}
	}
	want := []string{
		"house_link_token_revoked: Alex revoked the Home Assistant link token",
		"house_link_token_made: Alex made a Home Assistant link token; the old one stopped working",
		"house_link_token_made: Alex made a Home Assistant link token",
	}
	if !slices.Equal(kinds, want) {
		t.Fatalf("log: %v", kinds)
	}
}
