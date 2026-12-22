package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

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

func getSession(t *testing.T, c *apitest.Client) wire.Session {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/session", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.Session](t, resp)
}

func TestSessionForNobody(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	resp := apitest.Do(t, ts.Anonymous(), http.MethodGet, "/api/v1/session", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	if len(resp.Cookies()) != 0 {
		t.Fatalf("nobody was sent cookies: %v", resp.Cookies())
	}
	s := apitest.Decode[wire.Session](t, resp)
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
	t.Parallel()
	ts := newTestServer(t)
	idle := 45
	device, code, err := ts.Auth.DeviceAdd(t.Context(), store.DeviceParams{
		Name: "Kitchen tablet", Kind: "browser", IdleSeconds: &idle, LayoutMode: "stack", ColorScheme: "dark",
	})
	if err != nil {
		t.Fatal(err)
	}
	browser := ts.Anonymous()

	// A link that was never issued, or has been revoked.
	resp := apitest.Do(t, browser, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: "hdd_" + strings.Repeat("x", 43)})
	if got := apitest.WantProblem(t, resp, http.StatusUnauthorized); !strings.Contains(got, "does not work any more") {
		t.Fatalf("detail %q", got)
	}
	if setCookie(resp, auth.DeviceCookieName) != nil {
		t.Fatal("a bad token set a cookie")
	}
	// Too short to be a token at all.
	apitest.WantStatus(t, apitest.Do(t, browser, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: "short"}), http.StatusUnprocessableEntity)

	resp = apitest.Do(t, browser, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: code})
	apitest.WantStatus(t, resp, http.StatusNoContent)
	cookie := setCookie(resp, auth.DeviceCookieName)
	if cookie == nil {
		t.Fatal("enrolling did not set hd_device")
	}
	token := cookie.Value
	if token == code || !strings.HasPrefix(token, "hdd_") || !cookie.HttpOnly || cookie.Path != "/" || cookie.SameSite != http.SameSiteLaxMode ||
		cookie.MaxAge != 400*24*60*60 || cookie.Secure {
		t.Fatalf("hd_device: %+v", cookie)
	}

	// The link is used up: a second browser, or the same one again, is refused
	// with the same sentence, and the first browser keeps working.
	other := ts.Anonymous()
	resp = apitest.Do(t, other, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: code})
	if got := apitest.WantProblem(t, resp, http.StatusUnauthorized); !strings.Contains(got, "does not work any more") {
		t.Fatalf("second use: detail %q", got)
	}
	if setCookie(resp, auth.DeviceCookieName) != nil {
		t.Fatal("a used code set a cookie")
	}

	// The browser is now that device, with the device's own settings.
	resp = apitest.Do(t, browser, http.MethodGet, "/api/v1/session", nil)
	s := apitest.Decode[wire.Session](t, resp)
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
	apitest.WantStatus(t, apitest.Do(t, browser, http.MethodGet, "/api/v1/people", nil), http.StatusOK)

	// Revoked: the cookie is worth nothing, and is not renewed.
	if err := ts.DB.DeviceRevoke(t.Context(), device.ID); err != nil {
		t.Fatal(err)
	}
	resp = apitest.Do(t, browser, http.MethodGet, "/api/v1/session", nil)
	if s := apitest.Decode[wire.Session](t, resp); s.Authenticated {
		t.Fatalf("a revoked device is still signed in: %+v", s)
	}
	if setCookie(resp, auth.DeviceCookieName) != nil {
		t.Fatal("a revoked device's cookie was renewed")
	}
	apitest.WantStatus(t, apitest.Do(t, browser, http.MethodGet, "/api/v1/people", nil), http.StatusUnauthorized)
}

func TestSecureCookies(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t, func(cfg *auth.Config) { cfg.CookieSecure = true })
	_, token, err := ts.Auth.DeviceAdd(t.Context(), store.DeviceParams{Name: "Wall", Kind: "wall"}) // an enrol code
	if err != nil {
		t.Fatal(err)
	}
	resp := apitest.Do(t, ts.Anonymous(), http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: token})
	if c := setCookie(resp, auth.DeviceCookieName); c == nil || !c.Secure {
		t.Fatalf("COOKIE_SECURE: hd_device %+v", c)
	}
}

func TestPinSessionThroughTheAPI(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex := ts.Person(t, "Alex")
	if err := ts.Auth.SetPIN(t.Context(), alex.ID, "1234"); err != nil {
		t.Fatal(err)
	}
	wall := ts.AsDevice(t)
	pin := func(c *apitest.Client, pin string) *http.Response {
		return apitest.Do(t, c, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: pin})
	}

	// Not a PIN at all.
	apitest.WantStatus(t, pin(wall, "12"), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, pin(wall, "abcd"), http.StatusUnprocessableEntity)

	// Wrong.
	resp := pin(wall, "0000")
	if got := apitest.WantProblem(t, resp, http.StatusUnauthorized); got != "Wrong PIN. 4 tries left." {
		t.Fatalf("detail %q", got)
	}
	if setCookie(resp, auth.PinCookieName) != nil {
		t.Fatal("a wrong PIN set a cookie")
	}

	// Right.
	resp = pin(wall, "1234")
	apitest.WantStatus(t, resp, http.StatusOK)
	cookie := setCookie(resp, auth.PinCookieName)
	if cookie == nil || cookie.Value == "" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode ||
		cookie.MaxAge != 0 || !cookie.Expires.IsZero() || cookie.Path != "/" {
		t.Fatalf("hd_pin should be a strict session cookie: %+v", cookie)
	}
	s := apitest.Decode[wire.Session](t, resp)
	if s.Kind != "pin" || !s.CanAdmin || s.PersonID == nil || *s.PersonID != alex.ID || *s.Role != "parent" ||
		s.DeviceID == nil || *s.DeviceID != wall.DeviceID ||
		s.PinExpiresAt == nil || !s.PinExpiresAt.Equal(testNow.Add(30*time.Minute)) {
		t.Fatalf("session after the PIN: %+v", s)
	}
	// The cookie carries it from here.
	if s := getSession(t, wall); s.Kind != "pin" || !s.CanAdmin {
		t.Fatalf("the next request: %+v", s)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/people/details", nil), http.StatusOK)

	// Signing out clears the cookie and the rights; the device stays.
	resp = apitest.Do(t, wall, http.MethodDelete, "/api/v1/session/pin", nil)
	apitest.WantStatus(t, resp, http.StatusNoContent)
	if c := setCookie(resp, auth.PinCookieName); c == nil || c.MaxAge >= 0 {
		t.Fatalf("signing out did not clear hd_pin: %+v", c)
	}
	if s := getSession(t, wall); s.Kind != "device" || s.CanAdmin || s.PersonID != nil {
		t.Fatalf("after signing out: %+v", s)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/people/details", nil), http.StatusForbidden)
	// Signing out twice is not an error.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)

	// A stolen PIN cookie on another device is just that device.
	resp = pin(wall, "1234")
	stolen := setCookie(resp, auth.PinCookieName).Value
	other := ts.AsDevice(t)
	other.SetCookie(auth.PinCookieName, stolen)
	if s := getSession(t, other); s.Kind != "device" || s.CanAdmin {
		t.Fatalf("a PIN cookie moved to another device: %+v", s)
	}
}

func TestPinNeedsADeviceUnderIt(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex := ts.Person(t, "Alex")
	if err := ts.Auth.SetPIN(t.Context(), alex.ID, "1234"); err != nil {
		t.Fatal(err)
	}
	body := wire.StartPinSession{PIN: "1234"}

	// No device: nothing to try a PIN on.
	apitest.WantStatus(t, apitest.Do(t, ts.Anonymous(), http.MethodPost, "/api/v1/session/pin", body), http.StatusUnauthorized)
	// A token is not a screen.
	resp := apitest.Do(t, ts.AsService(t, auth.ScopeAdmin), http.MethodPost, "/api/v1/session/pin", body)
	if got := apitest.WantProblem(t, resp, http.StatusForbidden); got != "A PIN only works on an enrolled screen." {
		t.Fatalf("detail %q", got)
	}
	// Someone already signed in may switch person: the kid hands the wall to
	// a parent.
	kid := ts.AsPerson(t, ts.Person(t, "Fi").ID)
	resp = apitest.Do(t, kid, http.MethodPost, "/api/v1/session/pin", body)
	apitest.WantStatus(t, resp, http.StatusOK)
	if s := getSession(t, kid); s.PersonID == nil || *s.PersonID != alex.ID || !s.CanAdmin {
		t.Fatalf("after switching person: %+v", s)
	}
}

func TestPinLockoutThroughTheAPI(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex := ts.Person(t, "Alex")
	if err := ts.Auth.SetPIN(t.Context(), alex.ID, "1234"); err != nil {
		t.Fatal(err)
	}
	wall := ts.AsDevice(t)
	try := func(pin string) *http.Response {
		return apitest.Do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: pin})
	}

	for i, want := range []string{
		"Wrong PIN. 4 tries left.", "Wrong PIN. 3 tries left.", "Wrong PIN. 2 tries left.", "Wrong PIN. 1 try left.",
		// The fifth wrong PIN is still a 401, with the lockout sentence.
		"Too many tries. Try again in 5 minutes.",
	} {
		if got := apitest.WantProblem(t, try("0000"), http.StatusUnauthorized); got != want {
			t.Fatalf("wrong PIN %d: %q, want %q", i+1, got, want)
		}
	}

	// Locked: 429 with Retry-After, and the right PIN is not looked at.
	ts.Clock.Advance(90 * time.Second)
	resp := try("1234")
	if got := apitest.WantProblem(t, resp, http.StatusTooManyRequests); got != "Too many tries. Try again in 4 minutes." {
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
	apitest.WantStatus(t, try("1234"), http.StatusOK)
}

// A wall left on an Admin page polls for ever. Polling is not someone being
// there: the parent's rights end five minutes after the last real input.
func TestPinSessionIdlesOutUnlessSomeoneIsThere(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	details := func(c *apitest.Client) int {
		return apitest.Do(t, c, http.MethodGet, "/api/v1/people/details", nil).StatusCode
	}

	polling := ts.AsParent(t)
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
	tapping := ts.AsParent(t)
	active := tapping.With("X-HD-Active", "1")
	for ts.Clock.Now().Before(testNow.Add(24 * time.Minute)) {
		ts.Clock.Advance(4 * time.Minute)
		if got := details(active); got != http.StatusOK {
			t.Fatalf("with X-HD-Active at %v: status %d", ts.Clock.Now().Sub(testNow), got)
		}
	}
	// Only "1" counts.
	ts.Clock.Set(testNow)
	sloppy := ts.AsParent(t)
	ts.Clock.Advance(4 * time.Minute)
	details(sloppy.With("X-HD-Active", "true"))
	ts.Clock.Advance(4 * time.Minute)
	if got := details(sloppy); got != http.StatusForbidden {
		t.Fatalf("X-HD-Active: true kept the session alive: status %d", got)
	}

	// A write is someone being there, header or not.
	ts.Clock.Set(testNow)
	writing := ts.AsParent(t)
	ts.Clock.Advance(4 * time.Minute)
	settings := wire.SettingsInput{Timezone: "America/Chicago", ResetWeekday: 7, DinnerTime: "18:00", IdleSeconds: 90}
	apitest.WantStatus(t, apitest.Do(t, writing, http.MethodPut, "/api/v1/settings", settings), http.StatusOK)
	ts.Clock.Advance(4 * time.Minute)
	if got := details(writing); got != http.StatusOK {
		t.Fatalf("a write at four minutes should carry the session to nine: status %d at eight", got)
	}
}

func TestPinSessionAbsoluteExpiryThroughTheAPI(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parent := ts.AsParent(t)
	active := parent.With("X-HD-Active", "1")
	for ts.Clock.Now().Before(testNow.Add(28 * time.Minute)) {
		ts.Clock.Advance(4 * time.Minute)
		apitest.WantStatus(t, apitest.Do(t, active, http.MethodGet, "/api/v1/people/details", nil), http.StatusOK)
	}
	ts.Clock.Set(testNow.Add(30 * time.Minute))
	apitest.WantStatus(t, apitest.Do(t, active, http.MethodGet, "/api/v1/people/details", nil), http.StatusForbidden)
}

func TestPinSessionForANamedKid(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex := ts.Person(t, "Alex")
	fi := ts.Person(t, "Fi")
	other := ts.Person(t, "Wren")
	for id, pin := range map[int64]string{alex.ID: "1234", fi.ID: "2468"} {
		if err := ts.Auth.SetPIN(t.Context(), id, pin); err != nil {
			t.Fatal(err)
		}
	}
	wall := ts.AsDevice(t)
	named := func(id int64, pin string) *http.Response {
		return apitest.Do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: pin, PersonID: id})
	}
	// No PIN set: a clear refusal, and no try is spent.
	if got := apitest.WantProblem(t, named(other.ID, "2468"), http.StatusConflict); got == "" {
		t.Fatal("no words for a person with no PIN")
	}
	// A parent's PIN is wrong for the kid, and counts.
	if got := apitest.WantProblem(t, named(fi.ID, "1234"), http.StatusUnauthorized); got != "Wrong PIN. 4 tries left." {
		t.Fatalf("detail %q", got)
	}
	resp := named(fi.ID, "2468")
	apitest.WantStatus(t, resp, http.StatusOK)
	if s := apitest.Decode[wire.Session](t, resp); s.PersonID == nil || *s.PersonID != fi.ID {
		t.Fatalf("session: %+v", s)
	}
	// Five wrong lock the device, and then even their own PIN waits.
	for range 5 {
		named(fi.ID, "1234")
	}
	apitest.WantStatus(t, named(fi.ID, "2468"), http.StatusTooManyRequests)
}
