package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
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
	// Nothing about the household before a screen is set up: only the time
	// and the version.
	if !s.ServerTime.Equal(testNow) || s.Version != "test" || s.LayoutMode != "auto" || s.ColorScheme != "auto" {
		t.Fatalf("shell settings: %+v", s)
	}
	if s.ClockFrozen || s.Timezone != "" || s.IdleSeconds != 0 || s.PinIdleSeconds != 0 || s.PublicURL != "" {
		t.Fatalf("an unset screen was told about the household: %+v", s)
	}
}

func TestEnrollFlowSetsTheCookie(t *testing.T) {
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
	if _, err := ts.DB.DeviceRevoke(t.Context(), device.ID); err != nil {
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
	_, token, err := ts.Auth.DeviceAdd(t.Context(), store.DeviceParams{Name: "Wall", Kind: "wall"}) // an enroll code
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
	apitest.WantStatus(t, pin(wall, ""), http.StatusUnprocessableEntity)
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
		s.PinExpiresAt == nil || !s.PinExpiresAt.Equal(testNow.Add(auth.ParentPinMaxAge)) {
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
		// The fifth wrong PIN is still a 401, with the lockout sentence: the
		// first of the five ages out of the 15 minutes at 10:20 AM.
		"Too many wrong PINs. Try again after 10:20 AM.",
	} {
		if got := apitest.WantProblem(t, try("0000"), http.StatusUnauthorized); got != want {
			t.Fatalf("wrong PIN %d: %q, want %q", i+1, got, want)
		}
	}

	// Locked: 429 with Retry-After, and the right PIN is not looked at.
	ts.Clock.Advance(90 * time.Second)
	resp := try("1234")
	if got := apitest.WantProblem(t, resp, http.StatusTooManyRequests); got != "Too many wrong PINs. Try again after 10:20 AM." {
		t.Fatalf("detail %q", got)
	}
	if got, _ := strconv.Atoi(resp.Header.Get("Retry-After")); got != 810 {
		t.Fatalf("Retry-After = %q, want 810", resp.Header.Get("Retry-After"))
	}
	if setCookie(resp, auth.PinCookieName) != nil {
		t.Fatal("a locked-out try set a cookie")
	}

	// The lock runs out on the clock, and the right PIN works again.
	ts.Clock.Advance(810 * time.Second)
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
	settings := wire.SettingsInput{Timezone: kit.Ptr("America/Chicago"), ResetWeekday: kit.Ptr(7), DinnerTime: kit.Ptr("18:00"), IdleSeconds: kit.Ptr(90)}
	apitest.WantStatus(t, apitest.Do(t, writing, http.MethodPut, "/api/v1/settings", settings), http.StatusOK)
	ts.Clock.Advance(4 * time.Minute)
	if got := details(writing); got != http.StatusOK {
		t.Fatalf("a write at four minutes should carry the session to nine: status %d at eight", got)
	}
}

// A parent's PIN session ends at auth.ParentPinMaxAge however busy they
// are, and a kid's at PIN_MAX_AGE (30 minutes).
func TestPinSessionAbsoluteExpiryThroughTheAPI(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		who   string
		limit time.Duration
	}{
		{"a parent", "Alex", auth.ParentPinMaxAge},
		{"a kid", "Fi", 30 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			active := ts.AsPerson(t, ts.Person(t, tc.who).ID).With("X-HD-Active", "1")
			who := func() string { return getSession(t, active).Kind }
			for ts.Clock.Now().Before(testNow.Add(tc.limit - 4*time.Minute)) {
				ts.Clock.Advance(4 * time.Minute)
				if got := who(); got != string(auth.KindPIN) {
					t.Fatalf("at %v: %s", ts.Clock.Now().Sub(testNow), got)
				}
			}
			ts.Clock.Set(testNow.Add(tc.limit - time.Second))
			if got := who(); got != string(auth.KindPIN) {
				t.Fatalf("a second before the limit: %s", got)
			}
			ts.Clock.Set(testNow.Add(tc.limit))
			if got := who(); got != string(auth.KindDevice) {
				t.Fatalf("at the limit: %s", got)
			}
		})
	}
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

// family is the sample family by role: the parents and the kids, in the
// order the family lists them. Nobody has a PIN until a test sets one.
func family(t *testing.T, ts *testServer) (parents, kids []store.Person) {
	t.Helper()
	for _, p := range ts.People(t) {
		if p.Role == auth.RoleParent {
			parents = append(parents, p)
		} else {
			kids = append(kids, p)
		}
	}
	if len(parents) < 2 || len(kids) < 2 {
		t.Fatalf("the sample family has %d parents and %d kids; these tests need two of each", len(parents), len(kids))
	}
	return parents, kids
}

// face taps a person's face on a screen.
func face(t *testing.T, c *apitest.Client, personID int64) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, "/api/v1/session/face", wire.StartFaceSession{PersonID: personID})
}

// asBrowser returns a client enrolled as a new browser device: a phone or a
// laptop, not the wall.
func asBrowser(t *testing.T, ts *testServer, name string) *apitest.Client {
	t.Helper()
	_, code, err := ts.Auth.DeviceAdd(t.Context(), store.DeviceParams{Name: name, Kind: "browser"})
	if err != nil {
		t.Fatal(err)
	}
	device, token, err := ts.Auth.EnrollDevice(t.Context(), code, false)
	if err != nil {
		t.Fatal(err)
	}
	c := ts.Anonymous()
	c.SetCookie(auth.DeviceCookieName, token)
	c.DeviceID = device.ID
	return c
}

func TestFaceSessionThroughTheAPI(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, kids := family(t, ts)
	kid := kids[0]
	wall := ts.AsDevice(t)

	resp := face(t, wall, kid.ID)
	apitest.WantStatus(t, resp, http.StatusOK)
	cookie := setCookie(resp, auth.PinCookieName)
	if cookie == nil || cookie.Value == "" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode ||
		cookie.MaxAge != 0 || cookie.Path != "/" {
		t.Fatalf("hd_pin should be the strict session cookie a PIN sets: %+v", cookie)
	}
	s := apitest.Decode[wire.Session](t, resp)
	if s.Kind != "pin" || s.CanAdmin || s.PersonID == nil || *s.PersonID != kid.ID || s.Role == nil || *s.Role != "kid" ||
		s.DeviceID == nil || *s.DeviceID != wall.DeviceID ||
		s.PinExpiresAt == nil || !s.PinExpiresAt.Equal(testNow.Add(30*time.Minute)) {
		t.Fatalf("the answer to a face: %+v", s)
	}
	// The cookie carries it from here, as a kid and nothing more.
	if s := getSession(t, wall); s.Kind != "pin" || s.PersonID == nil || *s.PersonID != kid.ID ||
		s.Role == nil || *s.Role != "kid" || s.CanAdmin {
		t.Fatalf("GET /session after a face: %+v", s)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/people/details", nil), http.StatusForbidden)

	// Signing out is the same as for a PIN.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)
	if s := getSession(t, wall); s.Kind != "device" || s.PersonID != nil {
		t.Fatalf("after signing out: %+v", s)
	}
}

func TestFaceSessionRefusals(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parents, kids := family(t, ts)
	parentWithPIN, parentWithNoPIN := parents[0], parents[1]
	kidWithPIN, kid := kids[0], kids[1]
	if err := ts.Auth.SetPIN(t.Context(), parentWithPIN.ID, "1234"); err != nil {
		t.Fatal(err)
	}
	if err := ts.Auth.SetPIN(t.Context(), kidWithPIN.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	gone, err := ts.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Sky", Initial: "S", Color: "#c5b3ff", Role: auth.RoleKid, SortOrder: 9, Active: false,
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name     string
		personID int64
		status   int
		detail   string
	}{
		{"nobody", 999999, http.StatusNotFound, "Not found"},
		{"someone not active", gone.ID, http.StatusConflict, "That person is not here any more."},
		{"a parent with no PIN", parentWithNoPIN.ID, http.StatusConflict, "A parent needs a PIN."},
		{"a parent with a PIN", parentWithPIN.ID, http.StatusConflict, "A parent needs a PIN."},
		{"a kid with a PIN", kidWithPIN.ID, http.StatusConflict, "Type your PIN."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wall := ts.AsDevice(t)
			resp := face(t, wall, tc.personID)
			if got := apitest.WantProblem(t, resp, tc.status); got != tc.detail {
				t.Fatalf("detail %q, want %q", got, tc.detail)
			}
			if setCookie(resp, auth.PinCookieName) != nil {
				t.Fatal("a refused face set a cookie")
			}
			if s := getSession(t, wall); s.Kind != "device" || s.PersonID != nil {
				t.Fatalf("a refused face signed someone in: %+v", s)
			}
		})
	}

	t.Run("no person at all", func(t *testing.T) {
		apitest.WantStatus(t, face(t, ts.AsDevice(t), 0), http.StatusUnprocessableEntity)
		apitest.WantStatus(t, apitest.Do(t, ts.AsDevice(t), http.MethodPost, "/api/v1/session/face", struct{}{}),
			http.StatusUnprocessableEntity)
	})
	t.Run("no screen", func(t *testing.T) {
		// Nobody at all is not let in.
		apitest.WantStatus(t, face(t, ts.Anonymous(), kid.ID), http.StatusUnauthorized)
		// A token is not a screen, whatever it may do.
		for _, scope := range []string{"write", "admin"} {
			resp := face(t, ts.AsService(t, scope), kid.ID)
			if got := apitest.WantProblem(t, resp, http.StatusForbidden); got != "A face only works on an enrolled screen." {
				t.Fatalf("a %s token: detail %q", scope, got)
			}
		}
	})
	t.Run("the kid it is for", func(t *testing.T) {
		// The same wall, after all of that, still takes the kid with no PIN.
		apitest.WantStatus(t, face(t, ts.AsDevice(t), kid.ID), http.StatusOK)
	})
}

func TestFaceNeedsAWall(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parents, kids := family(t, ts)
	phone := asBrowser(t, ts, "Phone")

	// A kid with no PIN cannot be here on a phone, and neither can anyone
	// else by their face.
	for _, p := range []store.Person{kids[0], parents[0]} {
		resp := face(t, phone, p.ID)
		if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "On this screen you need a PIN." {
			t.Fatalf("a face on a browser: detail %q", got)
		}
		if setCookie(resp, auth.PinCookieName) != nil {
			t.Fatal("a face on a browser set a cookie")
		}
	}
	if s := getSession(t, phone); s.Kind != "device" || s.PersonID != nil {
		t.Fatalf("the phone after a face: %+v", s)
	}
	// A PIN still works there.
	if err := ts.Auth.SetPIN(t.Context(), kids[0].ID, "2468"); err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, apitest.Do(t, phone, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: "2468"}), http.StatusOK)
}

func TestAFaceEndsTheParentWhoWasHere(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	parents, kids := family(t, ts)
	if err := ts.Auth.SetPIN(t.Context(), parents[0].ID, "1234"); err != nil {
		t.Fatal(err)
	}
	wall := ts.AsDevice(t)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: "1234"}), http.StatusOK)
	parentCookie := wall.With("X-Test", "parent")

	apitest.WantStatus(t, face(t, wall, kids[0].ID), http.StatusOK)
	if s := getSession(t, wall); s.PersonID == nil || *s.PersonID != kids[0].ID || s.CanAdmin {
		t.Fatalf("after the kid's face: %+v", s)
	}
	// The parent's cookie, kept from before, is worth nothing now.
	if s := getSession(t, parentCookie); s.CanAdmin || (s.PersonID != nil && *s.PersonID == parents[0].ID) {
		t.Fatalf("the parent's old session after a face: %+v", s)
	}
}

// A face only checks the role when the session opens, and the session reads
// the role from the person's row on every request. Making the kid a parent
// must end the face session, or a tapped face becomes a parent without a PIN.
func TestARoleChangeEndsAFaceSession(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, kids := family(t, ts)
	kid := kids[0]
	wall := ts.AsDevice(t)
	apitest.WantStatus(t, face(t, wall, kid.ID), http.StatusOK)
	if s := getSession(t, wall); s.Kind != "pin" || s.PersonID == nil || *s.PersonID != kid.ID {
		t.Fatalf("after the kid's face: %+v", s)
	}

	in := wire.PersonInput{
		Name: kid.Name, Initial: kid.Initial, Color: kid.Color, Role: auth.RoleParent,
		SortOrder: kid.SortOrder, Active: true,
	}
	apitest.WantStatus(t, apitest.Do(t, ts.AsParent(t), http.MethodPut, "/api/v1/people/"+itoa(kid.ID), in), http.StatusOK)

	if s := getSession(t, wall); s.Kind != "device" || s.PersonID != nil || s.CanAdmin {
		t.Fatalf("the face session after the kid was made a parent: %+v", s)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/people/details", nil), http.StatusForbidden)
}

// A change that is not to who someone is leaves their session alone.
func TestANameChangeKeepsAFaceSession(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, kids := family(t, ts)
	kid := kids[0]
	wall := ts.AsDevice(t)
	apitest.WantStatus(t, face(t, wall, kid.ID), http.StatusOK)

	in := wire.PersonInput{
		Name: kid.Name + " Jr", Initial: kid.Initial, Color: kid.Color, Role: kid.Role,
		SortOrder: kid.SortOrder, Active: true,
	}
	apitest.WantStatus(t, apitest.Do(t, ts.AsParent(t), http.MethodPut, "/api/v1/people/"+itoa(kid.ID), in), http.StatusOK)

	if s := getSession(t, wall); s.Kind != "pin" || s.PersonID == nil || *s.PersonID != kid.ID {
		t.Fatalf("the face session after a new name: %+v", s)
	}
}

func TestAKidSignedInByFaceArrangesTheirOwnPage(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, kids := family(t, ts)
	kid, sibling := kids[0], kids[1]
	wall := ts.AsDevice(t)
	apitest.WantStatus(t, face(t, wall, kid.ID), http.StatusOK)

	own := fmt.Sprintf("me.%d", kid.ID)
	theirs := fmt.Sprintf("me.%d", sibling.ID)
	in := wire.BoardInput{Items: []wire.BoardItem{{ID: "chores.mine", Widget: "chores.mine", Size: "2x2"}}}
	want := func(key string, may bool) {
		t.Helper()
		got := apitest.Decode[wire.Board](t, apitest.Do(t, wall, http.MethodGet, "/api/v1/boards/"+key, nil))
		if got.CanArrange != may {
			t.Errorf("reading %s: canArrange = %v, want %v", key, got.CanArrange, may)
		}
		status := http.StatusForbidden
		if may {
			status = http.StatusOK
		}
		if resp := apitest.Do(t, wall, http.MethodPut, "/api/v1/boards/"+key, in); resp.StatusCode != status {
			t.Errorf("arranging %s: status %d, want %d", key, resp.StatusCode, status)
		}
	}
	want(own, true)
	want(theirs, false)
	want("today", false)

	// A parent locks the kid's page; the kid by face no longer arranges it.
	resp := apitest.Do(t, ts.AsParent(t), http.MethodPut, "/api/v1/people/"+itoa(kid.ID), wire.PersonInput{
		Name: kid.Name, Initial: kid.Initial, Color: kid.Color, Role: kid.Role,
		SortOrder: kid.SortOrder, Active: true, BoardLocked: true,
	})
	apitest.WantStatus(t, resp, http.StatusOK)
	want(own, false)
}

// Saving a new PIN and ending the person's sessions are one commit. If ending
// the sessions fails, the new PIN is not kept, so the old one still works and
// the same save can be tried again.
func TestAFailedSessionEndKeepsTheOldPin(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, kids := family(t, ts)
	kid := kids[0]
	ctx := t.Context()
	if err := ts.Auth.SetPIN(ctx, kid.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	if err := store.Exec(ctx, ts.Server.db, "break ending sessions", `
		CREATE FUNCTION refuse_session_end() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'no ending sessions'; END $$;
		CREATE TRIGGER refuse_session_end BEFORE UPDATE ON pin_sessions
		FOR EACH ROW EXECUTE FUNCTION refuse_session_end()`); err != nil {
		t.Fatal(err)
	}
	wall := ts.AsDevice(t)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: "2468"}), http.StatusOK)

	if err := ts.Auth.SetPIN(ctx, kid.ID, "1357"); err == nil {
		t.Fatal("a new PIN whose session end failed was saved without error")
	}
	got, err := ts.Server.db.PersonGet(ctx, kid.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.PinHash == nil {
		t.Fatal("the PIN was cleared by a failed save")
	}
	if same, err := auth.VerifyPIN("2468", *got.PinHash); err != nil || !same {
		t.Fatalf("the old PIN after a failed save: same=%v err=%v", same, err)
	}
	if s := getSession(t, wall); s.PersonID == nil || *s.PersonID != kid.ID {
		t.Fatalf("the session after a failed save: %+v", s)
	}
}

// Saving the change and ending the sessions are one commit. If ending the
// sessions fails, the new role is not kept, so the same save can be tried
// again and still ends them.
func TestAFailedSessionEndKeepsTheOldRole(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, kids := family(t, ts)
	kid := kids[0]
	wall := ts.AsDevice(t)
	apitest.WantStatus(t, face(t, wall, kid.ID), http.StatusOK)

	ctx := t.Context()
	if err := store.Exec(ctx, ts.Server.db, "break ending sessions", `
		CREATE FUNCTION refuse_session_end() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'no ending sessions'; END $$;
		CREATE TRIGGER refuse_session_end BEFORE UPDATE ON pin_sessions
		FOR EACH ROW EXECUTE FUNCTION refuse_session_end()`); err != nil {
		t.Fatal(err)
	}

	in := wire.PersonInput{
		Name: kid.Name, Initial: kid.Initial, Color: kid.Color, Role: auth.RoleParent,
		SortOrder: kid.SortOrder, Active: true,
	}
	put := func() int {
		return apitest.Do(t, ts.AsParent(t), http.MethodPut, "/api/v1/people/"+itoa(kid.ID), in).StatusCode
	}
	if code := put(); code < 500 {
		t.Fatalf("a save whose session end failed: status %d", code)
	}
	got, err := ts.Server.db.PersonGet(ctx, kid.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Role != kid.Role {
		t.Fatalf("the role after a failed session end: %q, want %q", got.Role, kid.Role)
	}

	// Mend it: the same save now works and ends the session.
	if err := store.Exec(ctx, ts.Server.db, "mend ending sessions", `DROP TRIGGER refuse_session_end ON pin_sessions`); err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, apitest.Do(t, ts.AsParent(t), http.MethodPut, "/api/v1/people/"+itoa(kid.ID), in), http.StatusOK)
	if s := getSession(t, wall); s.Kind != "device" || s.PersonID != nil {
		t.Fatalf("the face session after the retry: %+v", s)
	}
}
