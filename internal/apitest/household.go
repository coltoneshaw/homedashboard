package apitest

import (
	"net/http"
	"net/netip"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const householdSecret = "0123456789abcdef0123456789abcdef"

// WithHousehold turns on the household's sign-in, a trusted proxy that
// names who is asking, so AsHouseholdKid can be made.
func WithHousehold() Option {
	return WithAuth(func(cfg *auth.Config) {
		cfg.SSOEnabled = true
		cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		cfg.SSOProxySecret = householdSecret
		cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
		cfg.SSOUserHeader = "X-authentik-username"
		cfg.SSOGroupsHeader = "X-authentik-groups"
		cfg.SSOParentGroup = "dashboard-parents"
	})
}

// AsHouseholdKid adds a kid, Pip, who signs in only through the household's
// proxy, and returns a client signed in as them. The Env needs WithHousehold,
// and this is called once.
func (ts *Env) AsHouseholdKid(t *testing.T) *Client {
	t.Helper()
	subject := "pip"
	if _, err := ts.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Pip", Initial: "P", Color: "#0c8599", Role: "kid", SSOSubject: &subject, SortOrder: 9, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	return ts.Anonymous().With("X-HD-Proxy-Secret", householdSecret).
		With("X-authentik-username", subject).With("X-authentik-groups", "family")
}

// AsLockedWall returns a wall a parent has kid locked and then left.
func (ts *Env) AsLockedWall(t *testing.T) *Client {
	t.Helper()
	wall := ts.AsDevice(t)
	token, _, err := ts.Auth.OpenPinSession(t.Context(), wall.DeviceID, ts.Person(t, "Alex").ID)
	if err != nil {
		t.Fatal(err)
	}
	parent := wall.With("X-Signed-In", "yes")
	parent.SetCookie(auth.PinCookieName, token)
	resp := Do(t, parent, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true})
	defer func() { _ = resp.Body.Close() }()
	WantStatus(t, resp, http.StatusOK)
	return wall
}
