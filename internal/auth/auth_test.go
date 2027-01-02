package auth_test

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// start is where each test's clock begins: Monday 2026-12-14, 10:05 in
// Chicago.
var start = time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)

// tiny are argon2id settings small enough that a test hashing a PIN a dozen
// times takes no time.
var tiny = auth.Params{Memory: 8, Time: 1, Threads: 1, KeyLen: 16, SaltLen: 8}

const (
	proxySecret = "0123456789abcdef0123456789abcdef"
	proxyAddr   = "10.42.0.7:51234"
)

// fixture is an auth service on a scratch database with a stopped clock, a
// parent and a kid, and one enrolled device.
type fixture struct {
	svc         *auth.Service
	db          *store.DB
	clk         *clock.Manual
	alex        store.Person
	fi          store.Person
	device      store.Device
	deviceToken string
}

func newFixture(t *testing.T, at time.Time, opts ...func(*auth.Config)) *fixture {
	t.Helper()
	clk := clock.Fixed(at)
	db := storetest.OpenAt(t, clk)
	// Proxy sign-in is on, so Rowan (below) counts as a parent who can sign
	// in. With no proxy secret no proxy header is honored all the same.
	cfg := auth.Config{PublicURL: "http://wall.test/", Params: tiny, SSOEnabled: true}
	for _, opt := range opts {
		opt(&cfg)
	}
	f := &fixture{svc: auth.New(db, clk, nil, cfg), db: db, clk: clk}

	var err error
	f.alex, err = db.PersonCreate(t.Context(), store.PersonParams{
		Name: "Alex", Initial: "A", Color: "#9ec9ff", Role: auth.RoleParent, SortOrder: 1, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	f.fi, err = db.PersonCreate(t.Context(), store.PersonParams{
		Name: "Fi", Initial: "F", Color: "#9be7b8", Role: auth.RoleKid, SortOrder: 2, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SetPIN(t.Context(), f.alex.ID, "1234"); err != nil {
		t.Fatal(err)
	}
	// Rowan, a second parent who signs in through the proxy only, so a test may take
	// Alex's PIN away or delete Alex without leaving no parent who can sign in
	// (store.ErrLastParent).
	if _, err := db.PersonCreate(t.Context(), store.PersonParams{
		Name: "Rowan", Initial: "R", Color: "#c9b6ff", Role: auth.RoleParent, SortOrder: 3, Active: true,
		SSOSubject: new("rowan"),
	}); err != nil {
		t.Fatal(err)
	}
	var code string
	_, code, err = f.svc.DeviceAdd(t.Context(), store.DeviceParams{Name: "Living room wall", Kind: "wall"})
	if err != nil {
		t.Fatal(err)
	}
	f.device, f.deviceToken, err = f.svc.EnrollDevice(t.Context(), code, false)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// withSSO turns the sign-in proxy on, trusting 10.42.0.0/16.
func withSSO(cfg *auth.Config) {
	cfg.SSOEnabled = true
	cfg.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("10.42.0.0/16")}
	cfg.SSOProxySecret = proxySecret
	cfg.SSOSecretHeader = "X-HD-Proxy-Secret"
	cfg.SSOUserHeader = "X-Authentik-Username"
	cfg.SSOGroupsHeader = "X-Authentik-Groups"
	cfg.SSOParentGroup = "parents"
}

func headers(h map[string]string) func(string) string {
	return func(name string) string { return h[name] }
}

func (f *fixture) resolve(t *testing.T, r auth.Request) auth.Identity {
	t.Helper()
	id, err := f.svc.Resolve(t.Context(), r)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	return id
}

// signIn starts a PIN session for Alex with the right PIN.
func (f *fixture) signIn(t *testing.T) string {
	t.Helper()
	token, _, err := f.svc.StartPIN(t.Context(), f.device.ID, "1234", false)
	if err != nil {
		t.Fatalf("StartPIN: %v", err)
	}
	return token
}

func TestResolveEachCredential(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start, withSSO)
	ctx := t.Context()
	subject := "alex@example.test"
	if _, err := personUpdate(ctx, f.db, f.alex.ID, store.PersonParams{
		Name: "Alex", Initial: "A", Color: "#9ec9ff", Role: auth.RoleParent, SSOSubject: &subject, SortOrder: 1, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	kidSubject := "fi@example.test"
	if _, err := personUpdate(ctx, f.db, f.fi.ID, store.PersonParams{
		Name: "Fi", Initial: "F", Color: "#9be7b8", Role: auth.RoleKid, SSOSubject: &kidSubject, SortOrder: 2, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	reader, readSecret, err := f.svc.APITokenAdd(ctx, "Reader", auth.ScopeRead)
	if err != nil {
		t.Fatal(err)
	}
	backup, adminSecret, err := f.svc.APITokenAdd(ctx, "Backup", auth.ScopeAdmin)
	if err != nil {
		t.Fatal(err)
	}
	pinToken := f.signIn(t)
	sso := func(user, groups string) func(string) string {
		return headers(map[string]string{
			"X-HD-Proxy-Secret": proxySecret, "X-Authentik-Username": user, "X-Authentik-Groups": groups,
		})
	}

	tests := []struct {
		name string
		req  auth.Request
		want auth.Principal
	}{
		{"nothing at all", auth.Request{}, auth.Principal{Kind: auth.KindNone}},
		{
			"a device cookie",
			auth.Request{DeviceToken: f.deviceToken},
			auth.Principal{Kind: auth.KindDevice, DeviceID: f.device.ID},
		},
		{"an unknown device cookie", auth.Request{DeviceToken: "hdd_nope"}, auth.Principal{Kind: auth.KindNone}},
		{
			"a PIN session on its device",
			auth.Request{DeviceToken: f.deviceToken, PinToken: pinToken},
			auth.Principal{Kind: auth.KindPIN, DeviceID: f.device.ID, PersonID: f.alex.ID, Role: auth.RoleParent},
		},
		{"a PIN cookie with no device", auth.Request{PinToken: pinToken}, auth.Principal{Kind: auth.KindNone}},
		{
			"an unknown PIN cookie falls back to the device",
			auth.Request{DeviceToken: f.deviceToken, PinToken: "nope"},
			auth.Principal{Kind: auth.KindDevice, DeviceID: f.device.ID},
		},
		{
			"a read token",
			auth.Request{Authorization: "Bearer " + readSecret},
			auth.Principal{Kind: auth.KindService, Scope: auth.ScopeRead, TokenID: reader.ID},
		},
		{
			"an admin token, any case of the scheme",
			auth.Request{Authorization: "bearer " + adminSecret},
			auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin, TokenID: backup.ID},
		},
		{
			"a proxy sign-in linked to a parent",
			auth.Request{RemoteAddr: proxyAddr, Header: sso(subject, "")},
			auth.Principal{Kind: auth.KindSSO, PersonID: f.alex.ID, Role: auth.RoleParent},
		},
		{
			"a proxy sign-in linked to a kid",
			auth.Request{RemoteAddr: proxyAddr, Header: sso(kidSubject, "family")},
			auth.Principal{Kind: auth.KindSSO, PersonID: f.fi.ID, Role: auth.RoleKid},
		},
		{
			"a kid in the parent group is a parent",
			auth.Request{RemoteAddr: proxyAddr, Header: sso(kidSubject, "family|parents")},
			auth.Principal{Kind: auth.KindSSO, PersonID: f.fi.ID, Role: auth.RoleParent},
		},
		{
			"a proxy sign-in linked to nobody",
			auth.Request{RemoteAddr: proxyAddr, Header: sso("stranger", "")},
			auth.Principal{Kind: auth.KindSSO, Role: auth.RoleKid},
		},
		{
			"a stranger in the parent group",
			auth.Request{RemoteAddr: proxyAddr, Header: sso("stranger", "parents")},
			auth.Principal{Kind: auth.KindSSO, Role: auth.RoleParent},
		},

		// Precedence: bearer, then the proxy, then the device and its PIN.
		{
			"a token beats the proxy and the cookies",
			auth.Request{
				Authorization: "Bearer " + readSecret, RemoteAddr: proxyAddr, Header: sso(subject, "parents"),
				DeviceToken: f.deviceToken, PinToken: pinToken,
			},
			auth.Principal{Kind: auth.KindService, Scope: auth.ScopeRead, TokenID: reader.ID},
		},
		{
			"the proxy beats the cookies",
			auth.Request{RemoteAddr: proxyAddr, Header: sso(kidSubject, ""), DeviceToken: f.deviceToken, PinToken: pinToken},
			auth.Principal{Kind: auth.KindSSO, PersonID: f.fi.ID, Role: auth.RoleKid},
		},
		{
			"a scheme that is not Bearer is not a token",
			auth.Request{Authorization: "Basic Zm9vOmJhcg==", DeviceToken: f.deviceToken},
			auth.Principal{Kind: auth.KindDevice, DeviceID: f.device.ID},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := f.resolve(t, tt.req).Principal
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}

	// The proxy says who; the screen it signs in on rides along, so the
	// screen's kid lock and away mode still hold.
	carried := []struct {
		name   string
		req    auth.Request
		device int64
	}{
		{"on an enrolled screen", auth.Request{RemoteAddr: proxyAddr, Header: sso(kidSubject, ""), DeviceToken: f.deviceToken, PinToken: pinToken}, f.device.ID},
		{"with no cookie", auth.Request{RemoteAddr: proxyAddr, Header: sso(kidSubject, "")}, 0},
		{"with an unknown cookie", auth.Request{RemoteAddr: proxyAddr, Header: sso(kidSubject, ""), DeviceToken: "hdd_nope"}, 0},
	}
	for _, tt := range carried {
		t.Run("the proxy carries the screen "+tt.name, func(t *testing.T) {
			id := f.resolve(t, tt.req)
			var got int64
			if id.Device != nil {
				got = id.Device.ID
			}
			if got != tt.device || id.PinSession != nil {
				t.Fatalf("device %d, session %v; want device %d and no session", got, id.PinSession, tt.device)
			}
		})
	}

	// An open stream stands as the proxy's person whatever screen it is on:
	// never as the screen, nor as the parent whose PIN session is live there.
	_, hallCode, err := f.svc.DeviceAdd(ctx, store.DeviceParams{Name: "Hall", Kind: "wall"})
	if err != nil {
		t.Fatal(err)
	}
	_, bareToken, err := f.svc.EnrollDevice(ctx, hallCode, false)
	if err != nil {
		t.Fatal(err)
	}
	standing := []struct {
		name string
		req  auth.Request
		want auth.Principal
	}{
		{
			"a proxy kid where a parent is signed in",
			auth.Request{RemoteAddr: proxyAddr, Header: sso(kidSubject, ""), DeviceToken: f.deviceToken},
			auth.Principal{Kind: auth.KindSSO, PersonID: f.fi.ID, Role: auth.RoleKid},
		},
		{
			"a proxy user linked to nobody where a parent is signed in",
			auth.Request{RemoteAddr: proxyAddr, Header: sso("stranger", ""), DeviceToken: f.deviceToken},
			auth.Principal{Kind: auth.KindSSO, Role: auth.RoleKid},
		},
		{
			"a proxy parent on a bare screen",
			auth.Request{RemoteAddr: proxyAddr, Header: sso(subject, ""), DeviceToken: bareToken},
			auth.Principal{Kind: auth.KindSSO, PersonID: f.alex.ID, Role: auth.RoleParent},
		},
	}
	for _, tt := range standing {
		t.Run("the stream stands as "+tt.name, func(t *testing.T) {
			got, err := f.svc.Standing(t.Context(), f.resolve(t, tt.req))
			if err != nil || got != tt.want {
				t.Fatalf("got %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}

	// A bad bearer token is an error, and never falls through to the cookies
	// that came with it.
	for _, header := range []string{"Bearer hds_nope", "Bearer ", "Bearer " + f.deviceToken} {
		_, err := f.svc.Resolve(ctx, auth.Request{Authorization: header, DeviceToken: f.deviceToken, PinToken: pinToken})
		if !errors.Is(err, auth.ErrBadToken) {
			t.Errorf("%q: got %v, want ErrBadToken", header, err)
		}
	}
}

func TestResolveKeepsTheRowsItFound(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	pinToken := f.signIn(t)

	id := f.resolve(t, auth.Request{DeviceToken: f.deviceToken, PinToken: pinToken})
	if id.Device == nil || id.Device.ID != f.device.ID || id.PinSession == nil || id.PinSession.PersonID != f.alex.ID {
		t.Fatalf("identity lacks its rows: %+v", id)
	}
	id = f.resolve(t, auth.Request{DeviceToken: f.deviceToken})
	if id.Device == nil || id.PinSession != nil {
		t.Fatalf("a device alone: %+v", id)
	}

	// The device was seen.
	if got, _ := f.db.DeviceGet(t.Context(), f.device.ID); got.LastSeenAt == nil || !got.LastSeenAt.Equal(start) {
		t.Fatalf("device last seen: %v", got.LastSeenAt)
	}
}

func TestSSOHeadersAreIgnoredUnlessTheProxyProvesItself(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start, withSSO)
	ctx := t.Context()
	subject := "alex@example.test"
	if _, err := personUpdate(ctx, f.db, f.alex.ID, store.PersonParams{
		Name: "Alex", Initial: "A", Color: "#9ec9ff", Role: auth.RoleParent, SSOSubject: &subject, SortOrder: 1, Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	full := map[string]string{
		"X-HD-Proxy-Secret": proxySecret, "X-Authentik-Username": subject, "X-Authentik-Groups": "parents",
	}
	without := func(name string) map[string]string {
		out := map[string]string{}
		for k, v := range full {
			if k != name {
				out[k] = v
			}
		}
		return out
	}
	wrongSecret := without("X-HD-Proxy-Secret")
	wrongSecret["X-HD-Proxy-Secret"] = strings.Repeat("x", len(proxySecret))

	tests := []struct {
		name    string
		addr    string
		headers map[string]string
		want    auth.Kind
	}{
		{"trusted address with the secret", proxyAddr, full, auth.KindSSO},
		{"trusted IPv4-mapped IPv6 address", "[::ffff:10.42.0.7]:4000", full, auth.KindSSO},
		{"untrusted address, even with the secret", "192.168.1.50:4000", full, auth.KindNone},
		{"loopback is not trusted unless listed", "127.0.0.1:4000", full, auth.KindNone},
		{"trusted address without the secret", proxyAddr, without("X-HD-Proxy-Secret"), auth.KindNone},
		{"trusted address with the wrong secret", proxyAddr, wrongSecret, auth.KindNone},
		{"trusted address, secret, no user", proxyAddr, without("X-Authentik-Username"), auth.KindNone},
		{"an address that does not parse", "not-an-address", full, auth.KindNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := f.resolve(t, auth.Request{RemoteAddr: tt.addr, Header: headers(tt.headers)}).Principal
			if got.Kind != tt.want {
				t.Fatalf("got %+v, want kind %s", got, tt.want)
			}
		})
	}

	// The wall comes through the same proxy without forward-auth: no secret,
	// so the headers a browser forged are ignored and the cookie decides.
	got := f.resolve(t, auth.Request{
		RemoteAddr: proxyAddr, Header: headers(without("X-HD-Proxy-Secret")), DeviceToken: f.deviceToken,
	}).Principal
	if got.Kind != auth.KindDevice {
		t.Fatalf("forged headers through the proxy: %+v", got)
	}

	// With SSO off, even a perfect set of headers is nothing.
	off := newFixture(t, start)
	if got := off.resolve(t, auth.Request{RemoteAddr: proxyAddr, Header: headers(full)}).Principal; got.Kind != auth.KindNone {
		t.Fatalf("SSO is off but the headers were honored: %+v", got)
	}
}

// wrong tries a wrong PIN and returns the refusal.
func (f *fixture) wrong(t *testing.T) *auth.PinError {
	t.Helper()
	_, _, err := f.svc.StartPIN(t.Context(), f.device.ID, "0000", false)
	pinErr, ok := errors.AsType[*auth.PinError](err)
	if !ok {
		t.Fatalf("a wrong PIN gave %v, want a *PinError", err)
	}
	return pinErr
}

func TestPinThrottleFourWrongThenRight(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	for i, want := range []string{
		"Wrong PIN. 4 tries left.", "Wrong PIN. 3 tries left.", "Wrong PIN. 2 tries left.", "Wrong PIN. 1 try left.",
	} {
		e := f.wrong(t)
		if e.Locked || e.Refused || e.Message() != want {
			t.Fatalf("wrong PIN %d: %+v %q, want %q", i+1, e, e.Message(), want)
		}
	}
	// The fifth try is a parent's right PIN: in, and the short count starts
	// again.
	f.signIn(t)
	if e := f.wrong(t); e.Message() != "Wrong PIN. 4 tries left." {
		t.Fatalf("after a parent's right PIN the count should restart, got %q", e.Message())
	}
}

func TestPinThrottleIsPerDevice(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	if err := f.svc.SetPIN(ctx, f.fi.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		f.wrong(t)
	}
	// The wall takes nobody's PIN now, since nobody said whose they were guessing.
	_, _, err := f.svc.StartPIN(ctx, f.device.ID, "2468", false)
	if e, ok := errors.AsType[*auth.PinError](err); !ok || !e.Refused {
		t.Fatalf("another person's PIN on a locked wall: %v", err)
	}
	// A phone is another device, and is not locked.
	phone, _, err := f.svc.DeviceAdd(ctx, store.DeviceParams{Name: "Phone", Kind: "browser"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.svc.StartPIN(ctx, phone.ID, "1234", false); err != nil {
		t.Fatalf("a lock on one device should not reach another: %v", err)
	}
	// Setting a PIN is the way out: it forgets the wrong guesses everywhere.
	if err := f.svc.SetPIN(ctx, f.fi.ID, "1357"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.svc.StartPIN(ctx, f.device.ID, "1234", false); err != nil {
		t.Fatalf("after a PIN was set: %v", err)
	}
}

func TestThePinSaysWhoItIs(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	if err := f.svc.SetPIN(ctx, f.fi.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	for pin, want := range map[string]int64{"1234": f.alex.ID, "2468": f.fi.ID} {
		_, sess, err := f.svc.StartPIN(ctx, f.device.ID, pin, false)
		if err != nil || sess.PersonID != want {
			t.Fatalf("PIN %s: person %d, %v; want %d", pin, sess.PersonID, err, want)
		}
	}
	// Where only a parent will do, a child's PIN opens nothing and is not a
	// wrong guess.
	if _, _, err := f.svc.StartPIN(ctx, f.device.ID, "2468", true); !errors.Is(err, auth.ErrNotParent) {
		t.Fatalf("a child's PIN where a parent is needed: %v", err)
	}
	_, _, err := f.svc.StartPIN(ctx, f.device.ID, "0000", true)
	if e, ok := errors.AsType[*auth.PinError](err); !ok || e.TriesLeft != 4 {
		t.Fatalf("the count after a child's PIN and one wrong one: %v", err)
	}
	if _, sess, err := f.svc.StartPIN(ctx, f.device.ID, "1234", true); err != nil || sess.PersonID != f.alex.ID {
		t.Fatalf("a parent's PIN where a parent is needed: %v", err)
	}

	// Two people cannot have the same PIN, or it would say nothing.
	if err := f.svc.SetPIN(ctx, f.fi.ID, "1234"); !errors.Is(err, auth.ErrPinTaken) {
		t.Fatalf("taking a parent's PIN: %v", err)
	}
	// Keeping your own is fine.
	if err := f.svc.SetPIN(ctx, f.alex.ID, "1234"); err != nil {
		t.Fatalf("setting the PIN you already have: %v", err)
	}
}

func TestStartPINRefusals(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()

	// A PIN that is nobody's counts.
	_, _, err := f.svc.StartPIN(ctx, f.device.ID, "9876", false)
	if e, ok := errors.AsType[*auth.PinError](err); !ok || e.TriesLeft != 4 {
		t.Fatalf("nobody's PIN: %v", err)
	}
	// Someone inactive, even with the right PIN.
	if _, err := personUpdate(ctx, f.db, f.alex.ID, store.PersonParams{
		Name: "Alex", Initial: "A", Color: "#9ec9ff", Role: auth.RoleParent, SortOrder: 1, Active: false,
	}); err != nil {
		t.Fatal(err)
	}
	_, _, err = f.svc.StartPIN(ctx, f.device.ID, "1234", false)
	if _, ok := errors.AsType[*auth.PinError](err); !ok {
		t.Fatalf("an inactive person: %v", err)
	}
}

func TestPinSessionAbsoluteExpiry(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		pin   string
		limit time.Duration
	}{
		{"a parent", "1234", auth.ParentPinMaxAge},
		{"a kid", "2468", 30 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, start)
			if err := f.svc.SetPIN(t.Context(), f.fi.ID, "2468"); err != nil {
				t.Fatal(err)
			}
			pinToken, _, err := f.svc.StartPIN(t.Context(), f.device.ID, tc.pin, false)
			if err != nil {
				t.Fatal(err)
			}
			active := auth.Request{DeviceToken: f.deviceToken, PinToken: pinToken, Active: true}

			// Someone is there the whole time, tapping every two minutes. The
			// idle rule never fires; the absolute limit does.
			for f.clk.Now().Before(start.Add(tc.limit - 2*time.Minute)) {
				f.clk.Advance(2 * time.Minute)
				if got := f.resolve(t, active).Principal; got.Kind != auth.KindPIN {
					t.Fatalf("at %v the session should be alive: %+v", f.clk.Now().Sub(start), got)
				}
			}
			f.clk.Set(start.Add(tc.limit - time.Second))
			if got := f.resolve(t, active).Principal; got.Kind != auth.KindPIN {
				t.Fatalf("a second before the limit: %+v", got)
			}
			f.clk.Set(start.Add(tc.limit))
			if got := f.resolve(t, active).Principal; got.Kind != auth.KindDevice {
				t.Fatalf("at the limit the session should be over, leaving the device: %+v", got)
			}
		})
	}
}

func TestPinSessionIdleExpiryCountsOnlyRealInput(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	pinToken := f.signIn(t)
	polling := auth.Request{DeviceToken: f.deviceToken, PinToken: pinToken}
	active := auth.Request{DeviceToken: f.deviceToken, PinToken: pinToken, Active: true}

	// A wall left on Admin polls every 20 seconds. That is not someone being
	// there: the session dies five minutes after the last real input.
	for range 14 {
		f.clk.Advance(20 * time.Second)
		if got := f.resolve(t, polling).Principal; got.Kind != auth.KindPIN {
			t.Fatalf("at %v the session should still be alive: %+v", f.clk.Now().Sub(start), got)
		}
	}
	f.clk.Set(start.Add(5*time.Minute - time.Second))
	if got := f.resolve(t, polling).Principal; got.Kind != auth.KindPIN {
		t.Fatalf("a second before five minutes: %+v", got)
	}
	f.clk.Set(start.Add(5 * time.Minute))
	if got := f.resolve(t, polling).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("polling kept a PIN session alive past five minutes: %+v", got)
	}
	// It stays dead, even for an active request.
	if got := f.resolve(t, active).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("an expired session came back: %+v", got)
	}

	// The same five minutes with real input in them: alive.
	pinToken = f.signIn(t)
	began := f.clk.Now()
	polling.PinToken, active.PinToken = pinToken, pinToken
	f.clk.Advance(4 * time.Minute)
	if got := f.resolve(t, active).Principal; got.Kind != auth.KindPIN {
		t.Fatalf("at four minutes: %+v", got)
	}
	f.clk.Set(began.Add(8 * time.Minute))
	if got := f.resolve(t, polling).Principal; got.Kind != auth.KindPIN {
		t.Fatalf("input at four minutes should carry the session to nine: %+v", got)
	}
	f.clk.Set(began.Add(9 * time.Minute))
	if got := f.resolve(t, polling).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("five minutes after the last input: %+v", got)
	}
}

// Nothing may read Postgres's clock: under CLOCK_FIXED the server's time and
// the database's differ by however long ago the screenshots were dated, and a
// PIN session written with one and checked with the other would never work.
func TestPinLoginWorksAYearInThePast(t *testing.T) {
	t.Parallel()
	lastYear := clock.System().Now().AddDate(-1, 0, 0).UTC().Truncate(time.Second)
	f := newFixture(t, lastYear)

	token, sess, err := f.svc.StartPIN(t.Context(), f.device.ID, "1234", false)
	if err != nil {
		t.Fatalf("StartPIN a year ago: %v", err)
	}
	if !sess.CreatedAt.Equal(lastYear) || !sess.LastSeenAt.Equal(lastYear) || !sess.ExpiresAt.Equal(lastYear.Add(auth.ParentPinMaxAge)) {
		t.Fatalf("the session is not dated from the fixed clock: %+v", sess)
	}
	got := f.resolve(t, auth.Request{DeviceToken: f.deviceToken, PinToken: token, Active: true}).Principal
	if got.Kind != auth.KindPIN || got.PersonID != f.alex.ID {
		t.Fatalf("the session does not resolve: %+v", got)
	}
	// And it still ends when that clock says so.
	f.clk.Advance(5 * time.Minute)
	if got := f.resolve(t, auth.Request{DeviceToken: f.deviceToken, PinToken: token}).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("idle expiry a year ago: %+v", got)
	}

	// The lock is on the same clock.
	for range 5 {
		f.wrong(t)
	}
	f.clk.Advance(auth.PinShortWindow)
	f.signIn(t)
}

func TestOnePersonAtATimeOnADevice(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	first := f.signIn(t)
	second, sess, err := f.svc.OpenPinSession(ctx, f.device.ID, f.fi.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.resolve(t, auth.Request{DeviceToken: f.deviceToken, PinToken: first}).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("the first session should have ended: %+v", got)
	}
	got := f.resolve(t, auth.Request{DeviceToken: f.deviceToken, PinToken: second}).Principal
	if got.Kind != auth.KindPIN || got.PersonID != f.fi.ID || got.Role != auth.RoleKid {
		t.Fatalf("the second session: %+v", got)
	}

	// A session only works on the device it was started on.
	_, phoneCode, err := f.svc.DeviceAdd(ctx, store.DeviceParams{Name: "Phone", Kind: "browser"})
	if err != nil {
		t.Fatal(err)
	}
	_, phoneToken, err := f.svc.EnrollDevice(ctx, phoneCode, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.resolve(t, auth.Request{DeviceToken: phoneToken, PinToken: second}).Principal; got.Kind != auth.KindDevice || got.PersonID != 0 {
		t.Fatalf("a PIN cookie carried to another device: %+v", got)
	}

	// Ending it is the end of it.
	if err := f.svc.EndPinSession(ctx, sess.ID); err != nil {
		t.Fatal(err)
	}
	if got := f.resolve(t, auth.Request{DeviceToken: f.deviceToken, PinToken: second}).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("an ended session: %+v", got)
	}
}

func TestSessionsEndWhenTheCredentialsBehindThemChange(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	req := func(pin string) auth.Request { return auth.Request{DeviceToken: f.deviceToken, PinToken: pin} }

	// A new PIN signs the person out.
	token := f.signIn(t)
	if err := f.svc.SetPIN(ctx, f.alex.ID, "9999"); err != nil {
		t.Fatal(err)
	}
	if got := f.resolve(t, req(token)).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("after a new PIN: %+v", got)
	}
	if _, _, err := f.svc.StartPIN(ctx, f.device.ID, "1234", false); err == nil {
		t.Fatal("the old PIN still works")
	}
	token, _, err := f.svc.StartPIN(ctx, f.device.ID, "9999", false)
	if err != nil {
		t.Fatal(err)
	}

	// Going inactive ends it without anyone ending it.
	if _, err := personUpdate(ctx, f.db, f.alex.ID, store.PersonParams{
		Name: "Alex", Initial: "A", Color: "#9ec9ff", Role: auth.RoleParent, SortOrder: 1, Active: false,
	}); err != nil {
		t.Fatal(err)
	}
	if got := f.resolve(t, req(token)).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("an inactive person's session: %+v", got)
	}
	if _, err := personUpdate(ctx, f.db, f.alex.ID, store.PersonParams{
		Name: "Alex", Initial: "A", Color: "#9ec9ff", Role: auth.RoleParent, SortOrder: 1, Active: true,
	}); err != nil {
		t.Fatal(err)
	}

	// Clearing the PIN signs out, and then no PIN is right.
	token, _, err = f.svc.StartPIN(ctx, f.device.ID, "9999", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.ClearPIN(ctx, f.alex.ID); err != nil {
		t.Fatal(err)
	}
	if got := f.resolve(t, req(token)).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("after clearing the PIN: %+v", got)
	}
	if _, _, err := f.svc.StartPIN(ctx, f.device.ID, "9999", false); err == nil {
		t.Fatal("a cleared PIN still works")
	}

	// Rotating the device's token kills the old token and the session on it.
	if err := f.svc.SetPIN(ctx, f.alex.ID, "1234"); err != nil {
		t.Fatal(err)
	}
	token = f.signIn(t)
	_, newCode, err := f.svc.DeviceRotate(ctx, f.device.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, newDeviceToken, err := f.svc.EnrollDevice(ctx, newCode, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.resolve(t, req(token)).Principal; got.Kind != auth.KindNone {
		t.Fatalf("the old device token after a rotate: %+v", got)
	}
	if got := f.resolve(t, auth.Request{DeviceToken: newDeviceToken, PinToken: token}).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("the new device token should be a device with nobody signed in: %+v", got)
	}

	// Revoking the device is the end of it.
	if _, err := f.db.DeviceRevoke(ctx, f.device.ID); err != nil {
		t.Fatal(err)
	}
	if got := f.resolve(t, auth.Request{DeviceToken: newDeviceToken}).Principal; got.Kind != auth.KindNone {
		t.Fatalf("a revoked device: %+v", got)
	}
	if _, _, err := f.svc.DeviceRotate(ctx, f.device.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("rotating a revoked device: %v", err)
	}
}

func TestRevokedServiceTokenStopsWorking(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	token, secret, err := f.svc.APITokenAdd(ctx, "Home Assistant", auth.ScopeWrite)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(secret, "hds_") {
		t.Fatalf("a service token should start hds_: %q", secret)
	}
	f.clk.Advance(time.Minute)
	if got := f.resolve(t, auth.Request{Authorization: "Bearer " + secret}).Principal; got.Scope != auth.ScopeWrite {
		t.Fatalf("got %+v", got)
	}
	if got, _ := f.db.APITokenByHash(ctx, auth.HashToken(secret)); got.LastUsedAt == nil || !got.LastUsedAt.Equal(f.clk.Now()) {
		t.Fatalf("last used: %v", got.LastUsedAt)
	}
	if err := f.db.APITokenRevoke(ctx, token.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Resolve(ctx, auth.Request{Authorization: "Bearer " + secret}); !errors.Is(err, auth.ErrBadToken) {
		t.Fatalf("a revoked token: %v", err)
	}
	if _, _, err := f.svc.APITokenAdd(ctx, "Home Assistant", auth.ScopeRead); err != nil {
		t.Fatalf("a revoked token's name should be free: %v", err)
	}
}

func TestMayChangeCredentials(t *testing.T) {
	t.Parallel()
	pin := "$argon2id$..."
	alex := auth.Principal{Kind: auth.KindPIN, PersonID: 1, Role: auth.RoleParent}
	joWithPin := store.Person{ID: 2, Role: auth.RoleParent, PinHash: &pin}
	joWithout := store.Person{ID: 2, Role: auth.RoleParent}
	kidWithPin := store.Person{ID: 3, Role: auth.RoleKid, PinHash: &pin}

	tests := []struct {
		name   string
		by     auth.Principal
		target store.Person
		want   bool
	}{
		{"another parent who has a PIN (q254)", alex, joWithPin, true},
		{"another parent who has a PIN, through the proxy", auth.Principal{Kind: auth.KindSSO, PersonID: 1, Role: auth.RoleParent}, joWithPin, true},
		{"a proxy parent linked to nobody", auth.Principal{Kind: auth.KindSSO, Role: auth.RoleParent}, joWithPin, false},
		{"a kid is not a parent", auth.Principal{Kind: auth.KindPIN, PersonID: 3, Role: auth.RoleKid}, joWithPin, false},
		{"a screen is nobody", auth.Principal{Kind: auth.KindDevice, DeviceID: 1}, joWithPin, false},
		{"another parent with no PIN yet", alex, joWithout, true},
		{"a kid, PIN or not", alex, kidWithPin, true},
		{"yourself", alex, store.Person{ID: 1, Role: auth.RoleParent, PinHash: &pin}, true},
		{"yourself, through the proxy", auth.Principal{Kind: auth.KindSSO, PersonID: 2, Role: auth.RoleParent}, joWithPin, true},
		{"an admin token is not that parent", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}, joWithPin, false},
		{"an admin token and a parent with no PIN", auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}, joWithout, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := auth.MayChangeCredentials(tt.by, tt.target); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPrincipalCapabilities(t *testing.T) {
	t.Parallel()
	principals := map[string]auth.Principal{
		"nobody":       {Kind: auth.KindNone},
		"zero":         {},
		"device":       {Kind: auth.KindDevice, DeviceID: 1},
		"kid by PIN":   {Kind: auth.KindPIN, DeviceID: 1, PersonID: 3, Role: auth.RoleKid},
		"parent PIN":   {Kind: auth.KindPIN, DeviceID: 1, PersonID: 1, Role: auth.RoleParent},
		"kid by SSO":   {Kind: auth.KindSSO, PersonID: 3, Role: auth.RoleKid},
		"parent SSO":   {Kind: auth.KindSSO, PersonID: 1, Role: auth.RoleParent},
		"read token":   {Kind: auth.KindService, Scope: auth.ScopeRead},
		"write token":  {Kind: auth.KindService, Scope: auth.ScopeWrite},
		"admin token":  {Kind: auth.KindService, Scope: auth.ScopeAdmin},
		"unknown kind": {Kind: "martian", Role: auth.RoleParent},
	}
	// For each: wall GET, wall write, parent.
	want := map[string][3]bool{
		"nobody":       {false, false, false},
		"zero":         {false, false, false},
		"device":       {true, true, false},
		"kid by PIN":   {true, true, false},
		"parent PIN":   {true, true, true},
		"kid by SSO":   {true, true, false},
		"parent SSO":   {true, true, true},
		"read token":   {true, false, false},
		"write token":  {true, true, false},
		"admin token":  {true, true, true},
		"unknown kind": {true, true, false},
	}
	for name, p := range principals {
		got := [3]bool{
			p.Allows(auth.CapWall, http.MethodGet),
			p.Allows(auth.CapWall, http.MethodPost),
			p.Allows(auth.CapParent, http.MethodPost),
		}
		if got != want[name] {
			t.Errorf("%s: wall GET, wall write, parent = %v, want %v", name, got, want[name])
		}
		if !p.Allows(auth.CapPublic, http.MethodPost) {
			t.Errorf("%s: public should always be allowed", name)
		}
		if p.Allows(auth.Cap(0), http.MethodGet) {
			t.Errorf("%s: an operation with no capability must be refused", name)
		}
	}

	if !principals["parent PIN"].Is(1) || principals["parent PIN"].Is(2) || principals["parent PIN"].Is(0) {
		t.Error("Is should match the signed-in person only")
	}
	if principals["device"].Is(0) || principals["admin token"].Is(0) {
		t.Error("a device or a token is nobody")
	}
	for c, want := range map[auth.Cap]string{auth.CapPublic: "public", auth.CapWall: "wall", auth.CapParent: "parent", auth.Cap(0): "unknown"} {
		if c.String() != want {
			t.Errorf("Cap(%d).String() = %q, want %q", c, c.String(), want)
		}
	}
}

func TestContextCarriesTheIdentity(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	if got := auth.From(ctx); got.Authenticated() || got.Parent() {
		t.Fatalf("outside a request there is nobody: %+v", got)
	}
	want := auth.Identity{Principal: auth.Principal{Kind: auth.KindPIN, PersonID: 4, Role: auth.RoleParent}}
	ctx = auth.With(ctx, want)
	if got := auth.From(ctx); got != want.Principal {
		t.Fatalf("got %+v", got)
	}
	if got := auth.IdentityFrom(ctx); got.Principal != want.Principal {
		t.Fatalf("got %+v", got)
	}
}

func TestPinHashing(t *testing.T) {
	t.Parallel()
	hash, err := auth.HashPIN("1234", tiny)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=8,t=1,p=1$") {
		t.Fatalf("not a PHC string: %s", hash)
	}
	if ok, err := auth.VerifyPIN("1234", hash); err != nil || !ok {
		t.Fatalf("the right PIN: %v %v", ok, err)
	}
	if ok, err := auth.VerifyPIN("1235", hash); err != nil || ok {
		t.Fatalf("a wrong PIN: %v %v", ok, err)
	}
	// Salted: the same PIN never hashes the same twice.
	again, _ := auth.HashPIN("1234", tiny)
	if again == hash {
		t.Fatal("two hashes of one PIN are identical")
	}
	// The settings come from the hash, so a hash made with other settings
	// still verifies.
	other, _ := auth.HashPIN("987654", auth.Params{Memory: 16, Time: 2, Threads: 2, KeyLen: 24, SaltLen: 12})
	if ok, err := auth.VerifyPIN("987654", other); err != nil || !ok {
		t.Fatalf("a hash with other settings: %v %v", ok, err)
	}
	if auth.DefaultParams.Memory != 19456 || auth.DefaultParams.Time != 2 || auth.DefaultParams.Threads != 1 {
		t.Fatalf("the default settings changed: %+v", auth.DefaultParams)
	}

	for _, bad := range []string{
		"", "plaintext", "$argon2i$v=19$m=8,t=1,p=1$c2FsdA$aGFzaA", "$argon2id$v=18$m=8,t=1,p=1$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=8,t=1$c2FsdA$aGFzaA", "$argon2id$v=19$m=8,t=1,p=1$!!!$aGFzaA",
		"$argon2id$v=19$m=8,t=1,p=1$c2FsdA$!!!", "$argon2id$v=19$m=8,t=1,p=1$c2FsdA$",
	} {
		if ok, err := auth.VerifyPIN("1234", bad); err == nil || ok {
			t.Errorf("%q should not verify: %v %v", bad, ok, err)
		}
	}

	for pin, want := range map[string]bool{
		"1234": true, "123456": true, "12345678": true, "123": false, "123456789": false, "12a4": false, "": false, "１２３４": false,
	} {
		if auth.ValidPIN(pin) != want {
			t.Errorf("ValidPIN(%q) = %v", pin, !want)
		}
	}
}

func TestTokens(t *testing.T) {
	t.Parallel()
	device, err := auth.NewDeviceToken()
	if err != nil {
		t.Fatal(err)
	}
	service, _ := auth.NewServiceToken()
	pin, _ := auth.NewPinToken()
	if !strings.HasPrefix(device, "hdd_") || !strings.HasPrefix(service, "hds_") || len(pin) != 43 || len(device) != 47 {
		t.Fatalf("tokens: %q %q %q", device, service, pin)
	}
	if other, _ := auth.NewDeviceToken(); other == device {
		t.Fatal("two tokens are the same")
	}
	hash := auth.HashToken(device)
	if len(hash) != 64 || hash != auth.HashToken(device) || hash == auth.HashToken(service) {
		t.Fatalf("HashToken: %q", hash)
	}
}

func TestCookies(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	d := f.svc.DeviceCookie("hdd_x")
	if d.Name != "hd_device" || d.Value != "hdd_x" || !d.HttpOnly || d.Secure || d.Path != "/" ||
		d.SameSite != http.SameSiteLaxMode || d.MaxAge != 400*24*60*60 {
		t.Fatalf("device cookie: %+v", d)
	}
	p := f.svc.PinCookie("tok")
	if p.Name != "hd_pin" || !p.HttpOnly || p.MaxAge != 0 || p.SameSite != http.SameSiteStrictMode {
		t.Fatalf("PIN cookie: %+v", p)
	}
	if c := f.svc.ClearPinCookie(); c.Value != "" || c.MaxAge >= 0 {
		t.Fatalf("clearing cookie: %+v", c)
	}

	secure := newFixture(t, start, func(cfg *auth.Config) { cfg.CookieSecure = true })
	if !secure.svc.DeviceCookie("x").Secure || !secure.svc.PinCookie("x").Secure {
		t.Fatal("COOKIE_SECURE should mark both cookies Secure")
	}

	if got := f.svc.EnrollURL("hdd_x"); got != "http://wall.test/enroll#hdd_x" {
		t.Fatalf("EnrollURL = %q", got)
	}
	if f.svc.PinIdleTimeout() != 5*time.Minute {
		t.Fatalf("PinIdleTimeout = %v", f.svc.PinIdleTimeout())
	}
}

func TestParentAddAndPinReset(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(start)
	db := storetest.OpenAt(t, clk)
	svc := auth.New(db, clk, nil, auth.Config{Params: tiny})
	ctx := t.Context()

	// On an empty database.
	jo, err := svc.ParentAdd(ctx, "  jo ", "4321")
	if err != nil {
		t.Fatal(err)
	}
	if jo.Name != "jo" || jo.Initial != "J" || jo.Role != auth.RoleParent || !jo.HasPin() || !jo.Active {
		t.Fatalf("new parent: %+v", jo)
	}
	alex, err := svc.ParentAdd(ctx, "Alex", "1234")
	if err != nil {
		t.Fatal(err)
	}
	if alex.Color == jo.Color || alex.SortOrder <= jo.SortOrder {
		t.Fatalf("a second parent should get the next color and place: %+v then %+v", jo, alex)
	}

	if _, err := svc.ParentAdd(ctx, "Alex", "9753"); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("a taken name: %v", err)
	}
	// A taken PIN is refused before anyone is made.
	if _, err := svc.ParentAdd(ctx, "Dana", "1234"); !errors.Is(err, auth.ErrPinTaken) {
		t.Fatalf("a taken PIN: %v", err)
	}
	if _, err := db.PersonByName(ctx, "Dana"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a taken name: %v", err)
	}
	if _, err := svc.ParentAdd(ctx, "   ", "1234"); err == nil {
		t.Fatal("a blank name should be refused")
	}
	if _, err := svc.ParentAdd(ctx, "Zed", "12"); !errors.Is(err, auth.ErrInvalidPIN) {
		t.Fatalf("a short PIN: %v", err)
	}
	if n, _ := db.PeopleCount(ctx); n != 2 {
		t.Fatalf("%d people after two refusals, want 2", n)
	}

	// pin reset: a parent locked out of their own PIN gets back in from the
	// host, lockout and all.
	device, _, err := svc.DeviceAdd(ctx, store.DeviceParams{Name: "Wall", Kind: "wall"})
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if _, _, err := svc.StartPIN(ctx, device.ID, "0000", false); err == nil {
			t.Fatal("a wrong PIN worked")
		}
	}
	if _, err := svc.PinReset(ctx, "Alex", "2468"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.StartPIN(ctx, device.ID, "2468", false); err != nil {
		t.Fatalf("the new PIN right after a reset, despite the earlier lock: %v", err)
	}
	if _, _, err := svc.StartPIN(ctx, device.ID, "1234", false); err == nil {
		t.Fatal("the old PIN still works after a reset")
	}

	if _, err := svc.PinReset(ctx, "Nobody", "2468"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("resetting nobody's PIN: %v", err)
	}
	if _, err := svc.PinReset(ctx, "Alex", "abcd"); !errors.Is(err, auth.ErrInvalidPIN) {
		t.Fatalf("resetting to a bad PIN: %v", err)
	}
	if err := svc.SetPIN(ctx, 999_999, "1234"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("SetPIN for nobody: %v", err)
	}
}

func TestStartPINForNamesWhoMustHaveThePIN(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	if err := f.svc.SetPIN(ctx, f.fi.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	jo, err := f.db.PersonCreate(ctx, store.PersonParams{
		Name: "Jo", Initial: "J", Color: "#f0a0c0", Role: auth.RoleKid, SortOrder: 3, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SetPIN(ctx, jo.ID, "1357"); err != nil {
		t.Fatal(err)
	}
	nopin, err := f.db.PersonCreate(ctx, store.PersonParams{
		Name: "Tiny", Initial: "T", Color: "#a0c0f0", Role: auth.RoleKid, SortOrder: 4, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	// No PIN set: refused, and nothing was guessed.
	if _, _, err := f.svc.StartPINFor(ctx, f.device.ID, nopin.ID, "2468"); !errors.Is(err, auth.ErrNoPIN) {
		t.Fatalf("a kid with no PIN: %v", err)
	}
	// A sibling's PIN and a parent's PIN are wrong, and count.
	_, _, err = f.svc.StartPINFor(ctx, f.device.ID, f.fi.ID, "1357")
	if e, ok := errors.AsType[*auth.PinError](err); !ok || e.TriesLeft != 4 {
		t.Fatalf("a sibling's PIN: %v", err)
	}
	_, _, err = f.svc.StartPINFor(ctx, f.device.ID, f.fi.ID, "1234")
	if e, ok := errors.AsType[*auth.PinError](err); !ok || e.TriesLeft != 3 {
		t.Fatalf("a parent's PIN: %v", err)
	}
	// Their own opens a session for them.
	_, sess, err := f.svc.StartPINFor(ctx, f.device.ID, f.fi.ID, "2468")
	if err != nil || sess.PersonID != f.fi.ID {
		t.Fatalf("their own PIN: %d, %v", sess.PersonID, err)
	}
	// Unknown person.
	if _, _, err := f.svc.StartPINFor(ctx, f.device.ID, 9999, "2468"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("a person who is not there: %v", err)
	}
	// The lock holds, even for their own PIN.
	for range 5 {
		_, _, err = f.svc.StartPINFor(ctx, f.device.ID, f.fi.ID, "1357")
	}
	if e, ok := errors.AsType[*auth.PinError](err); !ok || !e.Locked {
		t.Fatalf("the fifth wrong: %v", err)
	}
	_, _, err = f.svc.StartPINFor(ctx, f.device.ID, f.fi.ID, "2468")
	if e, ok := errors.AsType[*auth.PinError](err); !ok || !e.Refused {
		t.Fatalf("their own PIN on a locked device: %v", err)
	}
}

// kidWithNoPIN adds a second kid, with no PIN, beside the fixture's.
func (f *fixture) kidWithNoPIN(t *testing.T) store.Person {
	t.Helper()
	kid, err := f.db.PersonCreate(t.Context(), store.PersonParams{
		Name: "Wren", Initial: "W", Color: "#ffd59e", Role: auth.RoleKid, SortOrder: 3, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return kid
}

func TestAFaceOpensASessionForAKidWithNoPIN(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	kid := f.fi
	req := func(pin string) auth.Request { return auth.Request{DeviceToken: f.deviceToken, PinToken: pin} }

	parentToken := f.signIn(t)
	// Four wrong PINs on the wall: a face is not a guess, so it neither
	// counts nor clears them.
	for range 4 {
		f.wrong(t)
	}
	token, sess, err := f.svc.StartFace(ctx, f.device.ID, kid.ID)
	if err != nil {
		t.Fatalf("StartFace: %v", err)
	}
	if token == "" || sess.PersonID != kid.ID || sess.DeviceID != f.device.ID || sess.PersonRole != auth.RoleKid ||
		!sess.ExpiresAt.Equal(start.Add(30*time.Minute)) {
		t.Fatalf("the face session: %+v", sess)
	}
	got := f.resolve(t, req(token)).Principal
	if got.Kind != auth.KindPIN || got.PersonID != kid.ID || got.Role != auth.RoleKid || got.Parent() {
		t.Fatalf("the face session resolves to %+v", got)
	}
	// One person at a time: the parent who was here is not any more.
	if got := f.resolve(t, req(parentToken)).Principal; got.Kind != auth.KindDevice {
		t.Fatalf("the parent's session after a face: %+v", got)
	}
	// The count of wrong PINs is where it was: one more locks the pad.
	if e := f.wrong(t); !e.Locked {
		t.Fatalf("the fifth wrong PIN after a face: %+v", e)
	}
}

func TestAFaceIsRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	parentWithPIN, kidWithPIN := f.alex, f.fi
	if err := f.svc.SetPIN(ctx, kidWithPIN.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	parentWithNoPIN, err := f.db.PersonCreate(ctx, store.PersonParams{
		Name: "Jo", Initial: "J", Color: "#f4b6c2", Role: auth.RoleParent, SortOrder: 3, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	gone, err := f.db.PersonCreate(ctx, store.PersonParams{
		Name: "Pat", Initial: "P", Color: "#c5b3ff", Role: auth.RoleKid, SortOrder: 4, Active: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	goneParent, err := f.db.PersonCreate(ctx, store.PersonParams{
		Name: "Sam", Initial: "S", Color: "#b3e5fc", Role: auth.RoleParent, SortOrder: 5, Active: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	kid := f.kidWithNoPIN(t)
	_, phoneCode, err := f.svc.DeviceAdd(ctx, store.DeviceParams{Name: "Phone", Kind: "browser"})
	if err != nil {
		t.Fatal(err)
	}
	phone, phoneToken, err := f.svc.EnrollDevice(ctx, phoneCode, false)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name     string
		device   store.Device
		token    string
		personID int64
		want     error
	}{
		{"nobody", f.device, f.deviceToken, 999999, store.ErrNotFound},
		{"someone not active", f.device, f.deviceToken, gone.ID, auth.ErrFaceGone},
		{"a parent with no PIN", f.device, f.deviceToken, parentWithNoPIN.ID, auth.ErrFaceParent},
		{"a parent with a PIN", f.device, f.deviceToken, parentWithPIN.ID, auth.ErrFaceParent},
		{"a kid with a PIN", f.device, f.deviceToken, kidWithPIN.ID, auth.ErrFaceHasPIN},
		{"a kid with no PIN, on a browser", phone, phoneToken, kid.ID, auth.ErrFaceNotWall},
		// The order: not active before anything, and the screen before
		// who it is.
		{"a parent not active", f.device, f.deviceToken, goneParent.ID, auth.ErrFaceGone},
		{"a parent, on a browser", phone, phoneToken, parentWithNoPIN.ID, auth.ErrFaceNotWall},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Each case starts with the parent here; a refusal ends nothing.
			here, _, err := f.svc.OpenPinSession(ctx, tc.device.ID, parentWithPIN.ID)
			if err != nil {
				t.Fatal(err)
			}
			token, sess, err := f.svc.StartFace(ctx, tc.device.ID, tc.personID)
			if !errors.Is(err, tc.want) {
				t.Fatalf("StartFace: %v, want %v", err, tc.want)
			}
			if token != "" || sess.ID != 0 {
				t.Fatalf("a refusal opened a session: %+v", sess)
			}
			id, err := f.svc.Resolve(ctx, auth.Request{DeviceToken: tc.token, PinToken: here})
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			got := id.Principal
			if got.Kind != auth.KindPIN || got.PersonID != parentWithPIN.ID {
				t.Fatalf("the session already open after a refusal: %+v", got)
			}
		})
	}
}

func TestGivingAKidAPINEndsTheirFaceSession(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	kid := f.fi
	req := func(pin string) auth.Request { return auth.Request{DeviceToken: f.deviceToken, PinToken: pin} }

	token, _, err := f.svc.StartFace(ctx, f.device.ID, kid.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SetPIN(ctx, kid.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	if got := f.resolve(t, req(token)).Principal; got.Kind != auth.KindDevice || got.PersonID != 0 {
		t.Fatalf("a face session after the kid was given a PIN: %+v", got)
	}
	// From now on the kid types it.
	if _, _, err := f.svc.StartFace(ctx, f.device.ID, kid.ID); !errors.Is(err, auth.ErrFaceHasPIN) {
		t.Fatalf("a face after the PIN was set: %v", err)
	}
	if _, sess, err := f.svc.StartPIN(ctx, f.device.ID, "2468", false); err != nil || sess.PersonID != kid.ID {
		t.Fatalf("the kid's new PIN: %v", err)
	}

	// Taking the PIN away again makes the face work again.
	if err := f.svc.ClearPIN(ctx, kid.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.svc.StartFace(ctx, f.device.ID, kid.ID); err != nil {
		t.Fatalf("a face after the PIN was cleared: %v", err)
	}
}

// A face checks the person's role on the row held by the transaction that
// opens the session. A role change in flight is waited for, then seen.
func TestAFaceSeesARoleChangeCommittedBeforeTheSessionOpens(t *testing.T) {
	t.Parallel()
	f := newFixture(t, start)
	ctx := t.Context()
	kid := f.fi

	errs := make(chan error, 1)
	err := f.db.InTx(ctx, func(tx store.Tx) error {
		// Hold the kid's row, as a role change in progress does.
		held, err := f.db.PersonGetForUpdateTx(ctx, tx, kid.ID)
		if err != nil {
			return err
		}
		go func() {
			_, _, err := f.svc.StartFace(ctx, f.device.ID, kid.ID)
			errs <- err
		}()
		// Commit only once StartFace is blocked on the held row, which
		// Postgres reports as a backend waiting on a lock.
		for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) {
			select {
			case err := <-errs:
				t.Errorf("StartFace did not wait for the held row: %v", err)
				return nil
			default:
			}
			waiting, err := store.QueryOne(ctx, f.db, "count backends waiting on a lock", store.Value[int],
				`SELECT count(*)::int FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`)
			if err != nil {
				return err
			}
			if waiting > 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Error("StartFace never waited on the held row")
				return nil
			}
		}
		_, err = f.db.PersonUpdateTx(ctx, tx, kid.ID, store.PersonParams{
			Name: held.Name, Initial: held.Initial, Color: held.Color, Role: auth.RoleParent,
			SortOrder: held.SortOrder, Active: true,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-errs; !errors.Is(err, auth.ErrFaceParent) {
		t.Fatalf("a face after the kid became a parent: %v, want %v", err, auth.ErrFaceParent)
	}
}

// personUpdate replaces a person's details in a transaction of its own.
func personUpdate(ctx context.Context, db *store.DB, id int64, p store.PersonParams) (store.Person, error) {
	var out store.Person
	err := db.InTx(ctx, func(tx store.Tx) error {
		var err error
		out, err = db.PersonUpdateTx(ctx, tx, id, p)
		return err
	})
	return out, err
}
