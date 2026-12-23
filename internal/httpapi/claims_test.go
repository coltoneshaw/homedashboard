package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	chromeOnAndroid = "Mozilla/5.0 (Linux; Android 14; Pixel 8) AppleWebKit/537.36 Chrome/126.0 Mobile Safari/537.36"
	wrongCode       = "That code does not work. Check the screen."
)

var codeShape = regexp.MustCompile(`^[2-9A-HJKMNP-TV-Z]{4}-[2-9A-HJKMNP-TV-Z]{4}$`)

// claimServer is a server that trusts the loopback proxy, so a test says which
// address a browser came from with X-Forwarded-For, and sends cookies as over
// HTTPS.
func claimServer(t *testing.T, opts ...func(*auth.Config)) *testServer {
	t.Helper()
	return newTestServer(t, append([]func(*auth.Config){func(c *auth.Config) {
		c.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		c.CookieSecure = true
	}}, opts...)...)
}

// browser is a browser with no device, on an address.
func browser(ts *testServer, ip string) *apitest.Client {
	return ts.Anonymous().With("X-Forwarded-For", ip).With("User-Agent", chromeOnAndroid)
}

// parent is a parent signed in on their own screen, on an address.
func parent(t *testing.T, ts *testServer, name, ip string) *apitest.Client {
	t.Helper()
	return ts.AsPerson(t, ts.Person(t, name).ID).With("X-Forwarded-For", ip)
}

func ask(t *testing.T, c *apitest.Client) (wire.DeviceClaim, *http.Response) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPost, "/api/v1/session/claim", nil)
	if resp.StatusCode != http.StatusCreated {
		return wire.DeviceClaim{}, resp
	}
	return apitest.Decode[wire.DeviceClaim](t, resp), resp
}

func mustAsk(t *testing.T, c *apitest.Client) wire.DeviceClaim {
	t.Helper()
	claim, resp := ask(t, c)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return claim
}

func check(t *testing.T, c *apitest.Client, code string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, "/api/v1/devices/claims/check", wire.DeviceClaimCheckInput{Code: code})
}

func claim(t *testing.T, c *apitest.Client, code, name string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, "/api/v1/devices/claims", wire.DeviceClaimInput{Code: code, Name: name, Kind: "wall"})
}

func poll(t *testing.T, c *apitest.Client) wire.DeviceClaimState {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/session/claim", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.DeviceClaimState](t, resp)
}

func finish(t *testing.T, c *apitest.Client) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, "/api/v1/session/claim/finish", nil)
}

// logged is everything in the log as one string, to look for what must not
// be in it.
func logged(t *testing.T, ts *testServer) string {
	t.Helper()
	entries, err := ts.DB.LogEntries(t.Context(), store.LogFilter{Limit: 500, Levels: []string{"debug", "info", "warn", "error"}})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestClaimFlow(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	screen := browser(ts, "203.0.113.7")
	alex := parent(t, ts, "Alex", "203.0.113.7")

	got, resp := ask(t, screen)
	apitest.WantStatus(t, resp, http.StatusCreated)
	if !codeShape.MatchString(got.Code) || got.PollSeconds != 3 || !got.ExpiresAt.Equal(testNow.Add(auth.ClaimCodeLife)) {
		t.Fatalf("claim: %+v", got)
	}

	// The secret is a cookie, set the way the design says, and never in a body.
	secret := setCookie(resp, auth.ClaimCookieName)
	if secret == nil || !strings.HasPrefix(secret.Value, "hdc_") || !secret.HttpOnly || !secret.Secure ||
		secret.SameSite != http.SameSiteStrictMode || secret.Path != "/api/v1/session/claim" ||
		secret.MaxAge != int(auth.ClaimCodeLife.Seconds()) {
		t.Fatalf("claim cookie: %+v", secret)
	}

	if s := poll(t, screen); s.State != "waiting" || s.ExpiresAt == nil || !s.ExpiresAt.Equal(got.ExpiresAt) {
		t.Fatalf("poll: %+v", s)
	}

	// A parent types it any way they like.
	typed := strings.ToLower(strings.ReplaceAll(got.Code, "-", " "))
	resp = check(t, alex, typed)
	apitest.WantStatus(t, resp, http.StatusOK)
	preview := apitest.Decode[wire.DeviceClaimPreview](t, resp)
	if preview.Browser != "Chrome on Android" || !preview.SameNetwork || !preview.AskedAt.Equal(testNow) ||
		!preview.ExpiresAt.Equal(got.ExpiresAt) {
		t.Fatalf("preview: %+v", preview)
	}
	if s := poll(t, screen); s.State != "waiting" {
		t.Fatalf("looking at a code claimed it: %+v", s)
	}

	events := ts.Published(t)
	resp = claim(t, alex, got.Code, "Kitchen tablet")
	apitest.WantStatus(t, resp, http.StatusCreated)
	device := apitest.Decode[wire.Device](t, resp)
	if device.Name != "Kitchen tablet" || device.Kind != "wall" || device.LastSeenAt != nil {
		t.Fatalf("device: %+v", device)
	}
	if got := strings.Join(events(), ";"); !strings.Contains(got, "device.created") {
		t.Fatalf("events after a claim: %q", got)
	}
	if s := poll(t, screen); s.State != "claimed" {
		t.Fatalf("poll after a claim: %+v", s)
	}

	// Nobody holds the device's token yet: the screen takes it.
	events = ts.Published(t)
	resp = finish(t, screen)
	apitest.WantStatus(t, resp, http.StatusNoContent)
	if c := setCookie(resp, auth.DeviceCookieName); c == nil || c.Value == "" || !c.HttpOnly {
		t.Fatalf("device cookie: %+v", c)
	}
	if c := setCookie(resp, auth.ClaimCookieName); c == nil || c.MaxAge >= 0 || c.Path != "/api/v1/session/claim" {
		t.Fatalf("claim cookie after finish: %+v", c)
	}
	if got := strings.Join(events(), ";"); !strings.Contains(got, "device.enrolled") {
		t.Fatalf("events after a finish: %q", got)
	}
	if s := getSession(t, screen); !s.Authenticated || s.Kind != "device" || s.DeviceID == nil || *s.DeviceID != device.ID {
		t.Fatalf("the screen after it finished: %+v", s)
	}

	// Admin's log says who did it, never the code.
	entries, err := ts.DB.LogEntries(t.Context(), store.LogFilter{Kind: "device_claimed", Limit: 5})
	if err != nil || len(entries) != 1 || entries[0].Title != "Alex added Kitchen tablet by code" {
		t.Fatalf("log: %v %+v", err, entries)
	}
	all := logged(t, ts)
	for _, secretThing := range []string{got.Code, strings.ReplaceAll(got.Code, "-", ""), secret.Value} {
		if strings.Contains(all, secretThing) {
			t.Fatalf("the log holds %q", secretThing)
		}
	}
}

func TestClaimLastMinutesAreHeldOpen(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	screen := browser(ts, "203.0.113.7")
	got := mustAsk(t, screen)

	for ts.Clock.Now().Add(30 * time.Second).Before(got.ExpiresAt) {
		ts.Clock.Advance(30 * time.Second) // the screen keeps asking
		poll(t, screen)
	}
	alex := parent(t, ts, "Alex", "203.0.113.7")
	apitest.WantStatus(t, claim(t, alex, got.Code, "Hall"), http.StatusCreated)
	s := poll(t, screen)
	if s.State != "claimed" || s.ExpiresAt == nil || !s.ExpiresAt.Equal(ts.Clock.Now().Add(auth.ClaimFinishLife)) {
		t.Fatalf("after a late claim: %+v", s)
	}
	ts.Clock.Advance(auth.ClaimFinishLife - time.Second)
	apitest.WantStatus(t, finish(t, screen), http.StatusNoContent)

	// And a claim nobody finishes runs out.
	alex = parent(t, ts, "Alex", "203.0.113.7")
	other := browser(ts, "203.0.113.8")
	second := mustAsk(t, other)
	apitest.WantStatus(t, claim(t, alex, second.Code, "Den"), http.StatusCreated)
	ts.Clock.Advance(auth.ClaimCodeLife + time.Second)
	apitest.WantProblem(t, finish(t, other), http.StatusUnauthorized)
}

// Every way a code fails reads the same to a parent, and every way a secret
// fails reads the same to a screen.
func TestClaimAnswersAreUniform(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)

	lapsed := mustAsk(t, browser(ts, "203.0.113.21"))
	outdated := browser(ts, "203.0.113.22")
	mustAsk(t, outdated)
	ts.Clock.Advance(auth.ClaimCodeLife + time.Second)
	alex := parent(t, ts, "Alex", "203.0.113.7")
	jo := parent(t, ts, "Jo", "203.0.113.7")
	claimed := mustAsk(t, browser(ts, "203.0.113.20"))
	apitest.WantStatus(t, claim(t, alex, claimed.Code, "Taken"), http.StatusCreated)

	codes := []struct{ name, code string }{
		{"unknown", "AAAA-BBBB"},
		{"malformed", "!!!!!!!!"},
		{"lapsed", lapsed.Code},
		{"already claimed", claimed.Code},
	}
	for _, who := range []struct {
		name string
		do   func(code string) *http.Response
	}{
		{"check", func(code string) *http.Response { return check(t, alex, code) }},
		{"claim", func(code string) *http.Response { return claim(t, jo, code, "Nope") }},
	} {
		for _, c := range codes {
			if got := apitest.WantProblem(t, who.do(c.code), http.StatusNotFound); got != wrongCode {
				t.Errorf("%s of a %s code: %q", who.name, c.name, got)
			}
		}
	}
	// No device came of any of it but the one claim.
	list := apitest.Decode[wire.DeviceList](t, apitest.Do(t, alex, http.MethodGet, "/api/v1/devices", nil))
	for _, d := range list.Devices {
		if d.Name == "Nope" {
			t.Fatalf("a wrong code made a device: %+v", d)
		}
	}

	// The screen's side: nothing says whether a secret ever existed.
	spent := browser(ts, "203.0.113.30")
	got, resp := ask(t, spent)
	apitest.WantStatus(t, resp, http.StatusCreated)
	spentSecret := setCookie(resp, auth.ClaimCookieName).Value
	apitest.WantStatus(t, claim(t, alex, got.Code, "Spent"), http.StatusCreated)
	apitest.WantStatus(t, finish(t, spent), http.StatusNoContent)
	unclaimed := browser(ts, "203.0.113.31")
	mustAsk(t, unclaimed)
	withSecret := func(ip, secret string) *apitest.Client {
		c := browser(ts, ip)
		c.SetCookie(auth.ClaimCookieName, secret)
		return c
	}
	forged := withSecret("203.0.113.33", "hdc_"+strings.Repeat("x", 43))
	replayed := withSecret("203.0.113.35", spentSecret)
	for name, c := range map[string]*apitest.Client{
		"no cookie": browser(ts, "203.0.113.34"), "unknown": forged, "lapsed": outdated, "finished": replayed,
	} {
		if s := poll(t, c); s.State != "gone" || s.ExpiresAt != nil {
			t.Errorf("poll with %s: %+v", name, s)
		}
	}
	for name, c := range map[string]*apitest.Client{
		"no cookie": browser(ts, "203.0.113.36"), "unknown": forged, "lapsed": outdated, "not claimed": unclaimed,
		"replayed secret": replayed,
	} {
		resp := finish(t, c)
		if got := apitest.WantProblem(t, resp, http.StatusUnauthorized); got != "This code ran out. Ask for a new one." {
			t.Errorf("finish with %s: %q", name, got)
		}
		if setCookie(resp, auth.DeviceCookieName) != nil {
			t.Errorf("finish with %s set a device cookie", name)
		}
	}
}

// A spent code and a spent secret are of no use to whoever has kept them.
func TestClaimReplay(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	alex := parent(t, ts, "Alex", "203.0.113.7")
	screen := browser(ts, "203.0.113.9")
	got, resp := ask(t, screen)
	apitest.WantStatus(t, resp, http.StatusCreated)
	secret := setCookie(resp, auth.ClaimCookieName).Value

	apitest.WantStatus(t, claim(t, alex, got.Code, "Hall"), http.StatusCreated)
	apitest.WantProblem(t, claim(t, alex, got.Code, "Hall again"), http.StatusNotFound)
	apitest.WantProblem(t, check(t, alex, got.Code), http.StatusNotFound)

	apitest.WantStatus(t, finish(t, screen), http.StatusNoContent)
	thief := browser(ts, "203.0.113.66")
	thief.SetCookie(auth.ClaimCookieName, secret)
	apitest.WantProblem(t, finish(t, thief), http.StatusUnauthorized)
	if s := poll(t, thief); s.State != "gone" {
		t.Fatalf("a finished claim polled: %+v", s)
	}
}

func TestClaimCaps(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)

	// Six per address, however they come.
	for range auth.ClaimsPerAddress {
		mustAsk(t, browser(ts, "198.51.100.1"))
	}
	_, resp := ask(t, browser(ts, "198.51.100.1"))
	if got := apitest.WantProblem(t, resp, http.StatusTooManyRequests); got != "Too many codes. Try again in a few minutes." {
		t.Fatalf("seventh code: %q", got)
	}
	if resp.Header.Get("Retry-After") == "" || setCookie(resp, auth.ClaimCookieName) != nil {
		t.Fatalf("a refused ask: Retry-After %q, cookie %v", resp.Header.Get("Retry-After"), setCookie(resp, auth.ClaimCookieName))
	}
	// A reload replaces the code the browser held, so it is not refused.
	held := browser(ts, "198.51.100.2")
	mustAsk(t, held)
	for range auth.ClaimsPerAddress - 1 {
		mustAsk(t, browser(ts, "198.51.100.2"))
	}
	mustAsk(t, held)
	mustAsk(t, held)
	// Another address is not held to this one's count.
	mustAsk(t, browser(ts, "198.51.100.3"))

	// Fifty in the house.
	for i := range auth.ClaimsInHouse {
		ip := fmt.Sprintf("192.0.2.%d", i+1)
		if _, resp := ask(t, browser(ts, ip)); resp.StatusCode == http.StatusTooManyRequests {
			break
		}
	}
	_, resp = ask(t, browser(ts, "192.0.2.200"))
	apitest.WantProblem(t, resp, http.StatusTooManyRequests)
	if resp.Header.Get("Retry-After") == "" {
		t.Fatal("no Retry-After at the house cap")
	}

	// And they lapse.
	ts.Clock.Advance(auth.ClaimCodeLife + time.Second)
	mustAsk(t, browser(ts, "192.0.2.200"))
}

func TestClaimReloadKeepsTheAllowance(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	other := browser(ts, "198.51.100.5")
	mustAsk(t, other)
	screen := browser(ts, "198.51.100.5")
	for range 5 {
		// The same browser asking over and over holds one code, not five.
		mustAsk(t, screen)
	}
	// The other browser on the address still has its place.
	if s := poll(t, other); s.State != "waiting" {
		t.Fatalf("the other browser's claim: %+v", s)
	}
}

func TestParentThrottle(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	alex := parent(t, ts, "Alex", "203.0.113.7")
	jo := parent(t, ts, "Jo", "203.0.113.7")
	got := mustAsk(t, browser(ts, "203.0.113.9"))

	// Four wrong, one right, four wrong: the right one cleared the count.
	for range 4 {
		apitest.WantProblem(t, check(t, alex, "AAAA-BBBB"), http.StatusNotFound)
	}
	apitest.WantStatus(t, check(t, alex, got.Code), http.StatusOK)
	for range 4 {
		apitest.WantProblem(t, check(t, alex, "AAAA-BBBB"), http.StatusNotFound)
	}

	// The fifth wrong in the window is still a 404; then even the right code
	// is a 429 until the window ends.
	apitest.WantProblem(t, check(t, alex, "AAAA-BBBB"), http.StatusNotFound)
	resp := check(t, alex, got.Code)
	apitest.WantProblem(t, resp, http.StatusTooManyRequests)
	if resp.Header.Get("Retry-After") == "" {
		t.Fatal("no Retry-After")
	}
	apitest.WantProblem(t, claim(t, alex, got.Code, "Hall"), http.StatusTooManyRequests)

	// Another parent is not held to Alex's count.
	apitest.WantStatus(t, check(t, jo, got.Code), http.StatusOK)

	ts.Clock.Advance(auth.ClaimWindow + time.Second)
	got = mustAsk(t, browser(ts, "203.0.113.9"))
	alex = parent(t, ts, "Alex", "203.0.113.7")
	apitest.WantStatus(t, claim(t, alex, got.Code, "Hall"), http.StatusCreated)
}

func TestTwoParentsClaimOneCode(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	got := mustAsk(t, browser(ts, "203.0.113.9"))

	parents := []*apitest.Client{
		parent(t, ts, "Alex", "203.0.113.7"), parent(t, ts, "Jo", "203.0.113.7"),
		parent(t, ts, "Alex", "203.0.113.7"), parent(t, ts, "Jo", "203.0.113.7"),
	}
	statuses := make([]int, len(parents))
	var wg sync.WaitGroup
	for i, p := range parents {
		wg.Go(func() {
			statuses[i] = claim(t, p, got.Code, fmt.Sprintf("Screen %d", i)).StatusCode
		})
	}
	wg.Wait()
	created, refused := 0, 0
	for _, s := range statuses {
		switch s {
		case http.StatusCreated:
			created++
		case http.StatusNotFound:
			refused++
		}
	}
	if created != 1 || refused != len(parents)-1 {
		t.Fatalf("statuses %v: want one 201 and the rest 404", statuses)
	}
	list := apitest.Decode[wire.DeviceList](t, apitest.Do(t, ts.AsParent(t), http.MethodGet, "/api/v1/devices", nil))
	named := 0
	for _, d := range list.Devices {
		if strings.HasPrefix(d.Name, "Screen ") {
			named++
		}
	}
	if named != 1 {
		t.Fatalf("%d devices were made, want 1", named)
	}
}

func TestTwoTabsFinishOneClaim(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	screen := browser(ts, "203.0.113.9")
	got := mustAsk(t, screen)
	apitest.WantStatus(t, claim(t, parent(t, ts, "Alex", "203.0.113.7"), got.Code, "Hall"), http.StatusCreated)

	tabs := make([]*apitest.Client, 5)
	for i := range tabs {
		tabs[i] = screen.With("X-Tab", fmt.Sprint(i))
	}
	responses := make([]*http.Response, len(tabs))
	var wg sync.WaitGroup
	for i, tab := range tabs {
		wg.Go(func() { responses[i] = finish(t, tab) })
	}
	wg.Wait()
	winners := 0
	for _, r := range responses {
		switch r.StatusCode {
		case http.StatusNoContent:
			winners++
		case http.StatusUnauthorized:
		default:
			t.Fatalf("a finish answered %d", r.StatusCode)
		}
	}
	if winners != 1 {
		t.Fatalf("%d finishes won, want 1", winners)
	}
}

func TestEnrolledBrowserIsRefused(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	device := ts.AsDevice(t)
	resp := apitest.Do(t, device, http.MethodPost, "/api/v1/session/claim", nil)
	if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "This screen is already set up." {
		t.Fatalf("detail %q", got)
	}
	if setCookie(resp, auth.ClaimCookieName) != nil {
		t.Fatal("an enrolled browser was given a claim")
	}
}

func TestClaimNeedsAParentWhoIsAPerson(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	got := mustAsk(t, browser(ts, "203.0.113.9"))
	for name, c := range map[string]*apitest.Client{
		"an admin token": ts.AsService(t, auth.ScopeAdmin),
	} {
		apitest.WantProblem(t, check(t, c, got.Code), http.StatusForbidden)
		apitest.WantProblem(t, claim(t, c, got.Code, name), http.StatusForbidden)
	}
	// A kid, and a screen with nobody signed in.
	apitest.WantProblem(t, check(t, ts.AsPerson(t, ts.Person(t, "Fi").ID), got.Code), http.StatusForbidden)
	apitest.WantProblem(t, claim(t, ts.AsDevice(t), got.Code, "Hall"), http.StatusForbidden)
	// None of it spent the code.
	apitest.WantStatus(t, check(t, parent(t, ts, "Alex", "203.0.113.7"), got.Code), http.StatusOK)
}

func TestClaimNameTaken(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	alex := parent(t, ts, "Alex", "203.0.113.7")
	apitest.WantStatus(t, claim(t, alex, mustAsk(t, browser(ts, "203.0.113.9")).Code, "Hall"), http.StatusCreated)
	got := mustAsk(t, browser(ts, "203.0.113.10"))
	apitest.WantProblem(t, claim(t, alex, got.Code, "Hall"), http.StatusConflict)
	// The code was right, so it still works with another name.
	apitest.WantStatus(t, claim(t, alex, got.Code, "Den"), http.StatusCreated)
	apitest.WantProblem(t, claim(t, alex, mustAsk(t, browser(ts, "203.0.113.11")).Code, "   "), http.StatusUnprocessableEntity)
}

func TestClaimFromAnotherNetwork(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		askedAt string
		parent  string
		same    bool
	}{
		{"same address", "203.0.113.9", "203.0.113.9", true},
		{"another network", "203.0.113.9", "198.51.100.4", false},
		{"same /64", "2001:db8:1:2::1", "2001:db8:1:2:ffff::9", true},
		{"another /64", "2001:db8:1:2::1", "2001:db8:1:3::1", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := claimServer(t)
			alex := parent(t, ts, "Alex", tc.parent)
			got := mustAsk(t, browser(ts, tc.askedAt))
			resp := check(t, alex, got.Code)
			apitest.WantStatus(t, resp, http.StatusOK)
			if p := apitest.Decode[wire.DeviceClaimPreview](t, resp); p.SameNetwork != tc.same {
				t.Fatalf("sameNetwork %v, want %v", p.SameNetwork, tc.same)
			}
			apitest.WantStatus(t, claim(t, alex, got.Code, "Hall"), http.StatusCreated)
		})
	}
}

func TestClaimLogsNeverHoldACode(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	alex := parent(t, ts, "Alex", "203.0.113.7")
	// A code too short to pass validation, and one that is wrong.
	apitest.WantStatus(t, check(t, alex, "ZZQQ7"), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, check(t, alex, "HHJJ-KKMM"), http.StatusNotFound)
	all := logged(t, ts)
	for _, typed := range []string{"ZZQQ7", "HHJJ-KKMM", "HHJJKKMM"} {
		if strings.Contains(all, typed) {
			t.Fatalf("the log holds %q", typed)
		}
	}
}

func TestStrangerSeesNothingOfTheHousehold(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	s := getSession(t, browser(ts, "203.0.113.9"))
	if s.Authenticated || s.Timezone != "" || s.PublicURL != "" || s.DeviceName != nil || s.Version != "test" {
		t.Fatalf("session for a stranger: %+v", s)
	}
}

// TestClaimScreensBehindOneAddress is a household behind one router: every
// screen up to the cap gets a code, the next is refused, and a code whose
// browser stopped asking frees its slot after ClaimQuiet.
func TestClaimScreensBehindOneAddress(t *testing.T) {
	t.Parallel()
	for _, n := range []int{3, 4, auth.ClaimsPerAddress} {
		t.Run(fmt.Sprintf("%d screens", n), func(t *testing.T) {
			t.Parallel()
			ts := claimServer(t)
			for range n {
				mustAsk(t, browser(ts, "198.51.100.10"))
			}
		})
	}
	t.Run("the seventh is refused", func(t *testing.T) {
		t.Parallel()
		ts := claimServer(t)
		for range auth.ClaimsPerAddress {
			mustAsk(t, browser(ts, "198.51.100.10"))
		}
		_, resp := ask(t, browser(ts, "198.51.100.10"))
		apitest.WantProblem(t, resp, http.StatusTooManyRequests)
	})
	t.Run("an abandoned code frees its slot", func(t *testing.T) {
		t.Parallel()
		ts := claimServer(t)
		screens := make([]*apitest.Client, auth.ClaimsPerAddress)
		for i := range screens {
			screens[i] = browser(ts, "198.51.100.10")
			mustAsk(t, screens[i])
		}
		// Every screen but the last keeps asking; the last has gone.
		for range 4 {
			ts.Clock.Advance(auth.ClaimQuiet / 3)
			for _, c := range screens[:len(screens)-1] {
				if s := poll(t, c); s.State != "waiting" {
					t.Fatalf("a screen that is still asking: %+v", s)
				}
			}
		}
		fresh := browser(ts, "198.51.100.10")
		mustAsk(t, fresh)
		if s := poll(t, screens[len(screens)-1]); s.State != "gone" {
			t.Fatalf("the abandoned screen's claim: %+v", s)
		}
		// Those still asking are all there, and the address is full again.
		_, resp := ask(t, browser(ts, "198.51.100.10"))
		apitest.WantProblem(t, resp, http.StatusTooManyRequests)
	})
	t.Run("a code just inside the quiet time still counts", func(t *testing.T) {
		t.Parallel()
		ts := claimServer(t)
		for range auth.ClaimsPerAddress {
			mustAsk(t, browser(ts, "198.51.100.10"))
		}
		ts.Clock.Advance(auth.ClaimQuiet - time.Second)
		_, resp := ask(t, browser(ts, "198.51.100.10"))
		apitest.WantProblem(t, resp, http.StatusTooManyRequests)
	})
	t.Run("the same browser keeps one slot", func(t *testing.T) {
		t.Parallel()
		ts := claimServer(t)
		screen := browser(ts, "198.51.100.10")
		first := mustAsk(t, screen)
		for range 3 * auth.ClaimsPerAddress {
			mustAsk(t, screen)
		}
		// The browser's first code was replaced, not kept beside the new one.
		parentOn := parent(t, ts, "Alex", "198.51.100.11")
		apitest.WantStatus(t, check(t, parentOn, first.Code), http.StatusNotFound)
		for range auth.ClaimsPerAddress - 1 {
			mustAsk(t, browser(ts, "198.51.100.10"))
		}
	})
}

// TestQuietCodeStopsWorkingAndComesBack: a code nobody is polling for cannot be
// typed in, so abandoned codes are no bigger a target for a blind guess; when
// its screen asks again the same code works again.
func TestQuietCodeStopsWorkingAndComesBack(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	screen := browser(ts, "198.51.100.20")
	code := mustAsk(t, screen).Code
	ts.Clock.Advance(auth.ClaimQuiet + time.Second)
	alex := parent(t, ts, "Alex", "198.51.100.21")
	apitest.WantStatus(t, check(t, alex, code), http.StatusNotFound)
	if s := poll(t, screen); s.State != "waiting" {
		t.Fatalf("a slept screen asking again: %+v", s)
	}
	apitest.WantStatus(t, check(t, alex, code), http.StatusOK)
}

// TestQuietCodeReviveRespectsTheCaps: a code that went quiet takes its own slot
// back only if the address (and the house) have room; one address never holds
// more than the cap of working codes at once.
func TestQuietCodeReviveRespectsTheCaps(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	slept := browser(ts, "198.51.100.40")
	sleptCode := mustAsk(t, slept).Code
	ts.Clock.Advance(auth.ClaimQuiet + time.Second)
	// The address fills up while it sleeps.
	others := make([]*apitest.Client, auth.ClaimsPerAddress)
	codes := make([]string, len(others))
	for i := range others {
		others[i] = browser(ts, "198.51.100.40")
		codes[i] = mustAsk(t, others[i]).Code
	}
	if s := poll(t, slept); s.State != "gone" {
		t.Fatalf("a slept screen on a full address: %+v", s)
	}
	alex := parent(t, ts, "Alex", "198.51.100.41")
	apitest.WantStatus(t, check(t, alex, sleptCode), http.StatusNotFound)
	// Each of the others still works; the address holds exactly the cap.
	for _, code := range codes {
		apitest.WantStatus(t, check(t, alex, code), http.StatusOK)
	}
	// Room again: the slept screen is gone for good (its poll said so), but
	// a new ask is let in.
	ts.Clock.Advance(auth.ClaimQuiet + time.Second)
	mustAsk(t, browser(ts, "198.51.100.40"))
}

// TestClaimPollIsWellUnderTheQuietTime holds the poll interval and the quiet
// time together: raise one and this says to look at the other.
func TestClaimPollIsWellUnderTheQuietTime(t *testing.T) {
	t.Parallel()
	if poll := time.Duration(auth.ClaimPollSeconds) * time.Second; poll*3 > auth.ClaimQuiet {
		t.Fatalf("poll every %v is more than a third of the quiet time %v", poll, auth.ClaimQuiet)
	}
}

// TestClaimQuietPollKeepsACodeAlive: a screen that asks every few seconds
// keeps its code for the whole ClaimCodeLife and no longer.
func TestClaimQuietPollKeepsACodeAlive(t *testing.T) {
	t.Parallel()
	ts := claimServer(t)
	screen := browser(ts, "198.51.100.30")
	code := mustAsk(t, screen).Code
	for range int(auth.ClaimCodeLife/(time.Duration(auth.ClaimPollSeconds)*time.Second)) - 2 {
		ts.Clock.Advance(time.Duration(auth.ClaimPollSeconds) * time.Second)
		if s := poll(t, screen); s.State != "waiting" {
			t.Fatalf("a polled claim: %+v", s)
		}
	}
	parentOn := parent(t, ts, "Alex", "198.51.100.31")
	apitest.WantStatus(t, check(t, parentOn, code), http.StatusOK)
	ts.Clock.Advance(auth.ClaimCodeLife)
	if s := poll(t, screen); s.State != "gone" {
		t.Fatalf("a claim past its life: %+v", s)
	}
}
