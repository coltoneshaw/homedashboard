package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// setCookie finds a cookie a response set.
func setCookie(resp *http.Response, name string) *http.Cookie {
	for _, c := range resp.Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func getSession(t *testing.T, c *testClient) wire.Session {
	t.Helper()
	resp := do(t, c, http.MethodGet, "/api/v1/session", nil)
	wantStatus(t, resp, http.StatusOK)
	return decode[wire.Session](t, resp)
}

func TestSessionForNobody(t *testing.T) {
	ts := newTestServer(t)
	resp := do(t, ts.anonymous(), http.MethodGet, "/api/v1/session", nil)
	wantStatus(t, resp, http.StatusOK)
	if len(resp.Cookies()) != 0 {
		t.Fatalf("nobody was sent cookies: %v", resp.Cookies())
	}
	s := decode[wire.Session](t, resp)
	if s.Authenticated || s.Kind != "none" || s.CanAdmin || s.DeviceID != nil || s.PersonID != nil || s.Role != nil {
		t.Fatalf("session for nobody: %+v", s)
	}
	// What the shell needs even before it is set up.
	if !s.ServerTime.Equal(testNow) || !s.ClockFrozen || s.Timezone != "America/Chicago" || s.IdleSeconds != 90 ||
		s.PinIdleSeconds != 300 || s.LayoutMode != "auto" || s.ColorScheme != "auto" ||
		s.PublicURL != testPublicURL || s.Version != "test" {
		t.Fatalf("shell settings: %+v", s)
	}
}

func TestEnrolFlowSetsTheCookie(t *testing.T) {
	ts := newTestServer(t)
	idle := 45
	device, token, err := ts.Auth.DeviceAdd(t.Context(), store.DeviceParams{
		Name: "Kitchen tablet", Kind: "browser", IdleSeconds: &idle, LayoutMode: "stack", ColorScheme: "dark",
	})
	if err != nil {
		t.Fatal(err)
	}
	browser := ts.anonymous()

	// A link that was never issued, or has been revoked.
	resp := do(t, browser, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: "hdd_" + strings.Repeat("x", 43)})
	if got := wantProblem(t, resp, http.StatusUnauthorized); !strings.Contains(got, "does not work any more") {
		t.Fatalf("detail %q", got)
	}
	if setCookie(resp, auth.DeviceCookieName) != nil {
		t.Fatal("a bad token set a cookie")
	}
	// Too short to be a token at all.
	wantStatus(t, do(t, browser, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: "short"}), http.StatusUnprocessableEntity)

	resp = do(t, browser, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: token})
	wantStatus(t, resp, http.StatusNoContent)
	cookie := setCookie(resp, auth.DeviceCookieName)
	if cookie == nil {
		t.Fatal("enrolling did not set hd_device")
	}
	if cookie.Value != token || !cookie.HttpOnly || cookie.Path != "/" || cookie.SameSite != http.SameSiteLaxMode ||
		cookie.MaxAge != 400*24*60*60 || cookie.Secure {
		t.Fatalf("hd_device: %+v", cookie)
	}

	// The browser is now that device, with the device's own settings.
	resp = do(t, browser, http.MethodGet, "/api/v1/session", nil)
	s := decode[wire.Session](t, resp)
	if !s.Authenticated || s.Kind != "device" || s.CanAdmin || s.DeviceID == nil || *s.DeviceID != device.ID ||
		*s.DeviceName != "Kitchen tablet" || *s.DeviceKind != "browser" || s.PersonID != nil ||
		s.IdleSeconds != 45 || s.LayoutMode != "stack" || s.ColorScheme != "dark" {
		t.Fatalf("session after enrolling: %+v", s)
	}
	// And asking renews the cookie, so a screen opened now and then stays
	// enrolled.
	if renewed := setCookie(resp, auth.DeviceCookieName); renewed == nil || renewed.Value != token || renewed.MaxAge != 400*24*60*60 {
		t.Fatalf("GET /session did not renew hd_device: %+v", renewed)
	}
	wantStatus(t, do(t, browser, http.MethodGet, "/api/v1/people", nil), http.StatusOK)

	// Revoked: the cookie is worth nothing, and is not renewed.
	if err := ts.DB.DeviceRevoke(t.Context(), device.ID); err != nil {
		t.Fatal(err)
	}
	resp = do(t, browser, http.MethodGet, "/api/v1/session", nil)
	if s := decode[wire.Session](t, resp); s.Authenticated {
		t.Fatalf("a revoked device is still signed in: %+v", s)
	}
	if setCookie(resp, auth.DeviceCookieName) != nil {
		t.Fatal("a revoked device's cookie was renewed")
	}
	wantStatus(t, do(t, browser, http.MethodGet, "/api/v1/people", nil), http.StatusUnauthorized)
}

func TestSecureCookies(t *testing.T) {
	ts := newTestServer(t, func(cfg *auth.Config) { cfg.CookieSecure = true })
	_, token, err := ts.Auth.DeviceAdd(t.Context(), store.DeviceParams{Name: "Wall", Kind: "wall"})
	if err != nil {
		t.Fatal(err)
	}
	resp := do(t, ts.anonymous(), http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: token})
	if c := setCookie(resp, auth.DeviceCookieName); c == nil || !c.Secure {
		t.Fatalf("COOKIE_SECURE: hd_device %+v", c)
	}
}

func TestPinSessionThroughTheAPI(t *testing.T) {
	ts := newTestServer(t)
	colton := ts.person(t, "Colton")
	if err := ts.Auth.SetPIN(t.Context(), colton.ID, "1234"); err != nil {
		t.Fatal(err)
	}
	wall := ts.asDevice(t)
	pin := func(c *testClient, personID int64, pin string) *http.Response {
		return do(t, c, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PersonID: personID, PIN: pin})
	}

	// Not a PIN at all, and nobody at all.
	wantStatus(t, pin(wall, colton.ID, "12"), http.StatusUnprocessableEntity)
	wantStatus(t, pin(wall, colton.ID, "abcd"), http.StatusUnprocessableEntity)
	wantStatus(t, pin(wall, 999_999, "1234"), http.StatusNotFound)

	// Wrong.
	resp := pin(wall, colton.ID, "0000")
	if got := wantProblem(t, resp, http.StatusUnauthorized); got != "Wrong PIN. 4 tries left." {
		t.Fatalf("detail %q", got)
	}
	if setCookie(resp, auth.PinCookieName) != nil {
		t.Fatal("a wrong PIN set a cookie")
	}

	// Right.
	resp = pin(wall, colton.ID, "1234")
	wantStatus(t, resp, http.StatusOK)
	cookie := setCookie(resp, auth.PinCookieName)
	if cookie == nil || cookie.Value == "" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode ||
		cookie.MaxAge != 0 || !cookie.Expires.IsZero() || cookie.Path != "/" {
		t.Fatalf("hd_pin should be a strict session cookie: %+v", cookie)
	}
	s := decode[wire.Session](t, resp)
	if s.Kind != "pin" || !s.CanAdmin || s.PersonID == nil || *s.PersonID != colton.ID || *s.Role != "parent" ||
		s.DeviceID == nil || *s.DeviceID != wall.DeviceID ||
		s.PinExpiresAt == nil || !s.PinExpiresAt.Equal(testNow.Add(30*time.Minute)) {
		t.Fatalf("session after the PIN: %+v", s)
	}
	// The cookie carries it from here.
	if s := getSession(t, wall); s.Kind != "pin" || !s.CanAdmin {
		t.Fatalf("the next request: %+v", s)
	}
	wantStatus(t, do(t, wall, http.MethodGet, "/api/v1/people/details", nil), http.StatusOK)

	// Signing out clears the cookie and the rights; the device stays.
	resp = do(t, wall, http.MethodDelete, "/api/v1/session/pin", nil)
	wantStatus(t, resp, http.StatusNoContent)
	if c := setCookie(resp, auth.PinCookieName); c == nil || c.MaxAge >= 0 {
		t.Fatalf("signing out did not clear hd_pin: %+v", c)
	}
	if s := getSession(t, wall); s.Kind != "device" || s.CanAdmin || s.PersonID != nil {
		t.Fatalf("after signing out: %+v", s)
	}
	wantStatus(t, do(t, wall, http.MethodGet, "/api/v1/people/details", nil), http.StatusForbidden)
	// Signing out twice is not an error.
	wantStatus(t, do(t, wall, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)

	// A stolen PIN cookie on another device is just that device.
	resp = pin(wall, colton.ID, "1234")
	stolen := setCookie(resp, auth.PinCookieName).Value
	other := ts.asDevice(t)
	other.cookies[auth.PinCookieName] = stolen
	if s := getSession(t, other); s.Kind != "device" || s.CanAdmin {
		t.Fatalf("a PIN cookie moved to another device: %+v", s)
	}
}

func TestPinNeedsADeviceUnderIt(t *testing.T) {
	ts := newTestServer(t)
	colton := ts.person(t, "Colton")
	if err := ts.Auth.SetPIN(t.Context(), colton.ID, "1234"); err != nil {
		t.Fatal(err)
	}
	body := wire.StartPinSession{PersonID: colton.ID, PIN: "1234"}

	// No device: nothing to try a PIN on.
	wantStatus(t, do(t, ts.anonymous(), http.MethodPost, "/api/v1/session/pin", body), http.StatusUnauthorized)
	// A token is not a screen.
	resp := do(t, ts.asService(t, auth.ScopeAdmin), http.MethodPost, "/api/v1/session/pin", body)
	if got := wantProblem(t, resp, http.StatusForbidden); got != "A PIN only works on an enrolled screen." {
		t.Fatalf("detail %q", got)
	}
	// Someone already signed in may switch person: the kid hands the wall to
	// a parent.
	kid := ts.asPerson(t, ts.person(t, "Philip").ID)
	resp = do(t, kid, http.MethodPost, "/api/v1/session/pin", body)
	wantStatus(t, resp, http.StatusOK)
	if s := getSession(t, kid); s.PersonID == nil || *s.PersonID != colton.ID || !s.CanAdmin {
		t.Fatalf("after switching person: %+v", s)
	}
}

func TestPinLockoutThroughTheAPI(t *testing.T) {
	ts := newTestServer(t)
	colton := ts.person(t, "Colton")
	if err := ts.Auth.SetPIN(t.Context(), colton.ID, "1234"); err != nil {
		t.Fatal(err)
	}
	wall := ts.asDevice(t)
	try := func(pin string) *http.Response {
		return do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PersonID: colton.ID, PIN: pin})
	}

	for i, want := range []string{
		"Wrong PIN. 4 tries left.", "Wrong PIN. 3 tries left.", "Wrong PIN. 2 tries left.", "Wrong PIN. 1 try left.",
		// The fifth wrong PIN is still a 401, with the lockout sentence.
		"Too many tries. Try again in 5 minutes.",
	} {
		if got := wantProblem(t, try("0000"), http.StatusUnauthorized); got != want {
			t.Fatalf("wrong PIN %d: %q, want %q", i+1, got, want)
		}
	}

	// Locked: 429 with Retry-After, and the right PIN is not looked at.
	ts.Clock.Advance(90 * time.Second)
	resp := try("1234")
	if got := wantProblem(t, resp, http.StatusTooManyRequests); got != "Too many tries. Try again in 4 minutes." {
		t.Fatalf("detail %q", got)
	}
	if got, _ := strconv.Atoi(resp.Header.Get("Retry-After")); got != 210 {
		t.Fatalf("Retry-After = %q, want 210", resp.Header.Get("Retry-After"))
	}
	if setCookie(resp, auth.PinCookieName) != nil {
		t.Fatal("a locked-out try set a cookie")
	}

	// The lock runs out on the clock, and the right PIN works again.
	ts.Clock.Advance(210 * time.Second)
	wantStatus(t, try("1234"), http.StatusOK)
}

// A wall left on an Admin page polls for ever. Polling is not someone being
// there: the parent's rights end five minutes after the last real input.
func TestPinSessionIdlesOutUnlessSomeoneIsThere(t *testing.T) {
	ts := newTestServer(t)
	details := func(c *testClient) int {
		return do(t, c, http.MethodGet, "/api/v1/people/details", nil).StatusCode
	}

	polling := ts.asParent(t)
	for range 14 { // 4 min 40 s of polling every 20 s
		ts.Clock.Advance(20 * time.Second)
		if got := details(polling); got != http.StatusOK {
			t.Fatalf("at %v: status %d", ts.Clock.Now().Sub(testNow), got)
		}
	}
	ts.Clock.Set(testNow.Add(5*time.Minute - time.Second))
	if got := details(polling); got != http.StatusOK {
		t.Fatalf("a second before five minutes: status %d", got)
	}
	ts.Clock.Set(testNow.Add(5 * time.Minute))
	if got := details(polling); got != http.StatusForbidden {
		t.Fatalf("GET polling kept a PIN session alive: status %d at five minutes, want 403", got)
	}
	if s := getSession(t, polling); s.Kind != "device" || s.CanAdmin {
		t.Fatalf("after idling out: %+v", s)
	}

	// The same schedule, but the browser marks its requests as following a
	// tap: alive well past five minutes, until the absolute limit.
	ts.Clock.Set(testNow)
	tapping := ts.asParent(t)
	active := tapping.with("X-HD-Active", "1")
	for ts.Clock.Now().Before(testNow.Add(24 * time.Minute)) {
		ts.Clock.Advance(4 * time.Minute)
		if got := details(active); got != http.StatusOK {
			t.Fatalf("with X-HD-Active at %v: status %d", ts.Clock.Now().Sub(testNow), got)
		}
	}
	// Only "1" counts.
	ts.Clock.Set(testNow)
	sloppy := ts.asParent(t)
	ts.Clock.Advance(4 * time.Minute)
	details(sloppy.with("X-HD-Active", "true"))
	ts.Clock.Advance(4 * time.Minute)
	if got := details(sloppy); got != http.StatusForbidden {
		t.Fatalf("X-HD-Active: true kept the session alive: status %d", got)
	}

	// A write is someone being there, header or not.
	ts.Clock.Set(testNow)
	writing := ts.asParent(t)
	ts.Clock.Advance(4 * time.Minute)
	settings := wire.SettingsInput{Timezone: "America/Chicago", ResetWeekday: 7, DinnerTime: "18:00", IdleSeconds: 90}
	wantStatus(t, do(t, writing, http.MethodPut, "/api/v1/settings", settings), http.StatusOK)
	ts.Clock.Advance(4 * time.Minute)
	if got := details(writing); got != http.StatusOK {
		t.Fatalf("a write at four minutes should carry the session to nine: status %d at eight", got)
	}
}

func TestPinSessionAbsoluteExpiryThroughTheAPI(t *testing.T) {
	ts := newTestServer(t)
	parent := ts.asParent(t)
	active := parent.with("X-HD-Active", "1")
	for ts.Clock.Now().Before(testNow.Add(28 * time.Minute)) {
		ts.Clock.Advance(4 * time.Minute)
		wantStatus(t, do(t, active, http.MethodGet, "/api/v1/people/details", nil), http.StatusOK)
	}
	ts.Clock.Set(testNow.Add(30 * time.Minute))
	wantStatus(t, do(t, active, http.MethodGet, "/api/v1/people/details", nil), http.StatusForbidden)
}
