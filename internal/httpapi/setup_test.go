package httpapi

import (
	"bytes"
	"cmp"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// setupLine is the one line the server prints, with the code in it.
var setupLine = regexp.MustCompile(
	`^Setup code: ([2-9A-HJKMNP-TV-Z]{4}-[2-9A-HJKMNP-TV-Z]{4}-[2-9A-HJKMNP-TV-Z]{4})\. Works once, until (\d{1,2}:\d\d [AP]M)\. Open (\S+) and choose "First time\?"\.\n$`)

// setupWorld is a server over an empty household, the way a fresh install
// is, trusting the loopback proxy so a test names the address of a browser.
type setupWorld struct {
	*testServer
	logs *apitest.LogBuffer
}

func newSetupWorld(t *testing.T) *setupWorld {
	t.Helper()
	logs := &apitest.LogBuffer{}
	ts := &testServer{}
	ts.Env = apitest.Start(t, func(p apitest.Parts) http.Handler {
		ts.Server = New(Deps{
			Home: p.Home, Modules: p.Modules, Auth: p.Auth,
			UI: fstest.MapFS{"index.html": {Data: []byte("<html></html>")}},
		})
		ts.Handler = ts.Server.Handler()
		return ts.Handler
	}, apitest.WithAuth(func(c *auth.Config) {
		c.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}
		c.CookieSecure = true
	}), apitest.WithLog(slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	return &setupWorld{testServer: ts, logs: logs}
}

// print runs the setup check as the job does and returns what it wrote: the
// code, or "" when it wrote nothing.
func (w *setupWorld) print(t *testing.T) (code, line string) {
	t.Helper()
	var out bytes.Buffer
	if err := w.Auth.SetupTick(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 {
		return "", ""
	}
	m := setupLine.FindStringSubmatch(out.String())
	if m == nil {
		t.Fatalf("setup line %q", out.String())
	}
	return m[1], out.String()
}

func (w *setupWorld) mustPrint(t *testing.T) string {
	t.Helper()
	code, _ := w.print(t)
	if code == "" {
		t.Fatal("no setup code was printed")
	}
	return code
}

func checkSetup(t *testing.T, c *apitest.Client, code string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, "/api/v1/session/setup/check", wire.SetupCheckInput{SetupCode: code})
}

func finishSetup(t *testing.T, c *apitest.Client, in wire.SetupInput) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, "/api/v1/session/setup", in)
}

func firstParentInput(code string) wire.SetupInput {
	return wire.SetupInput{SetupCode: code, Name: "Alex", PIN: "4821", DeviceName: "Kitchen wall", Kind: "wall"}
}

func TestSetupCodeIsPrintedWhileNoDeviceExists(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// act runs after the first print and says what a second tick does.
		act       func(t *testing.T, w *setupWorld)
		wantNewer bool
		wantOld   bool
	}{
		{"a second tick while the code is live prints nothing", func(*testing.T, *setupWorld) {}, false, true},
		{"a tick after the code lapses prints a fresh one and kills the old", func(_ *testing.T, w *setupWorld) {
			w.Clock.Advance(auth.SetupCodeLife)
		}, true, false},
		{"a tick just before the lapse prints nothing", func(_ *testing.T, w *setupWorld) {
			w.Clock.Advance(auth.SetupCodeLife - time.Second)
		}, false, true},
		{"a device added since forgets the code", func(t *testing.T, w *setupWorld) {
			if _, _, err := w.Auth.DeviceAdd(t.Context(), store.DeviceParams{Name: "Hall", Kind: "wall"}); err != nil {
				t.Fatal(err)
			}
		}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSetupWorld(t)
			first, line := w.print(t)
			if first == "" {
				t.Fatal("nothing printed at the first check")
			}
			m := setupLine.FindStringSubmatch(line)
			if m[3] != testPublicURL {
				t.Errorf("the line names %q, want the public URL %q", m[3], testPublicURL)
			}
			tc.act(t, w)
			second, _ := w.print(t)
			if (second != "") != tc.wantNewer {
				t.Fatalf("second print %q, want one: %v", second, tc.wantNewer)
			}
			if second == first {
				t.Fatal("the same code was printed twice")
			}
			browserA := browser(w.testServer, "203.0.113.1")
			got := checkSetup(t, browserA, first).StatusCode == http.StatusOK
			if got != tc.wantOld {
				t.Fatalf("the first code works: %v, want %v", got, tc.wantOld)
			}
			if second != "" && checkSetup(t, browser(w.testServer, "203.0.113.2"), second).StatusCode != http.StatusOK {
				t.Fatal("the fresh code does not work")
			}
		})
	}
}

func TestNoCodeIsPrintedWhileADeviceExists(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	w.AsDevice(t)
	for range 3 {
		if code, _ := w.print(t); code != "" {
			t.Fatalf("a code was printed with a device enrolled: %s", code)
		}
	}
	// Once every device is removed, the code comes back.
	devices, err := w.DB.DeviceList(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range devices {
		if _, err := w.DB.DeviceRevoke(t.Context(), d.ID); err != nil {
			t.Fatal(err)
		}
	}
	if code, _ := w.print(t); code == "" {
		t.Fatal("no code came back after every device was removed")
	}
}

func TestSetupFirstParent(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	code := w.mustPrint(t)
	screen := browser(w.testServer, "203.0.113.7")

	resp := checkSetup(t, screen, strings.ToLower(strings.ReplaceAll(code, "-", " ")))
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.SetupCheck](t, resp); got.FirstParent != "new" {
		t.Fatalf("check: %+v", got)
	}
	// Looking does not spend it.
	apitest.WantStatus(t, checkSetup(t, screen, code), http.StatusOK)

	events := w.Published(t)
	resp = finishSetup(t, screen, firstParentInput(code))
	apitest.WantStatus(t, resp, http.StatusCreated)
	if got := events(); len(got) != 1 || !strings.Contains(got[0], "device.created") {
		t.Fatalf("events: %v", got)
	}
	session := apitest.Decode[wire.Session](t, resp)
	if !session.Authenticated || session.Role == nil || *session.Role != "parent" || !session.CanAdmin ||
		session.DeviceName == nil || *session.DeviceName != "Kitchen wall" || session.DeviceKind == nil || *session.DeviceKind != "wall" {
		t.Fatalf("session: %+v", session)
	}
	device, pin := setCookie(resp, auth.DeviceCookieName), setCookie(resp, auth.PinCookieName)
	if device == nil || !device.HttpOnly || !device.Secure || device.SameSite != http.SameSiteLaxMode ||
		pin == nil || !pin.HttpOnly || !pin.Secure || pin.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookies: %+v %+v", device, pin)
	}

	// The cookies are the screen: it is a device, signed in as the parent.
	screen.SetCookie(auth.DeviceCookieName, device.Value)
	screen.SetCookie(auth.PinCookieName, pin.Value)
	if s := getSession(t, screen); s.Role == nil || *s.Role != "parent" || s.PersonID == nil {
		t.Fatalf("after: %+v", s)
	}
	people, err := w.DB.PeopleList(t.Context(), false)
	if err != nil || len(people) != 1 || people[0].Name != "Alex" || people[0].Role != "parent" || people[0].PinHash == nil {
		t.Fatalf("people: %+v %v", people, err)
	}

	// The code is spent, and no new one comes, since a device exists.
	apitest.WantStatus(t, checkSetup(t, browser(w.testServer, "203.0.113.8"), code), http.StatusNotFound)
	if again, _ := w.print(t); again != "" {
		t.Fatalf("a code was printed after setup: %s", again)
	}
	// An enrolled screen is told so.
	apitest.WantStatus(t, checkSetup(t, screen, code), http.StatusConflict)
	apitest.WantStatus(t, finishSetup(t, screen, firstParentInput(code)), http.StatusConflict)
}

func TestSetupWithAParentAlreadyNeedsTheirPIN(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, pin  string
		wantStatus int
		wantWho    string
	}{
		{"the parent's PIN", "2468", http.StatusCreated, "Alex"},
		{"a wrong PIN", "1111", http.StatusUnauthorized, ""},
		{"a wrong PIN too short to be anyone's", "246", http.StatusUnauthorized, ""},
		{"a wrong PIN too long to be anyone's", "246824682", http.StatusUnauthorized, ""},
		{"a kid's PIN, which is right but not a parent's", "1357", http.StatusUnauthorized, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSetupWorld(t)
			alex, fi := w.Person(t, "Alex"), w.Person(t, "Fi")
			for id, pin := range map[int64]string{alex.ID: "2468", fi.ID: "1357"} {
				if err := w.Auth.SetPIN(t.Context(), id, pin); err != nil {
					t.Fatal(err)
				}
			}
			code := w.mustPrint(t)
			screen := browser(w.testServer, "203.0.113.7")

			resp := checkSetup(t, screen, code)
			apitest.WantStatus(t, resp, http.StatusOK)
			if got := apitest.Decode[wire.SetupCheck](t, resp); got.FirstParent != "existing" {
				t.Fatalf("check: %+v", got)
			}

			in := firstParentInput(code)
			in.Name, in.PIN = "Someone Else", tc.pin
			resp = finishSetup(t, screen, in)
			apitest.WantStatus(t, resp, tc.wantStatus)
			devices, _ := w.DB.DeviceList(t.Context())
			if tc.wantStatus != http.StatusCreated {
				if len(devices) != 0 {
					t.Fatalf("a wrong PIN made a device: %+v", devices)
				}
				// The code was not spent by a wrong PIN.
				apitest.WantStatus(t, checkSetup(t, screen, code), http.StatusOK)
				return
			}
			if s := apitest.Decode[wire.Session](t, resp); s.PersonID == nil || *s.PersonID != alex.ID {
				t.Fatalf("signed in as %+v, want %s", s, tc.wantWho)
			}
			// The name that was sent is ignored: nobody new was made.
			if people, _ := w.DB.PeopleList(t.Context(), false); len(people) != 4 {
				t.Fatalf("%d people", len(people))
			}
		})
	}
}

func TestSetupWrongPINsCountTowardTheAddress(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	if err := w.Auth.SetPIN(t.Context(), w.Person(t, "Alex").ID, "2468"); err != nil {
		t.Fatal(err)
	}
	code := w.mustPrint(t)
	screen := browser(w.testServer, "203.0.113.7")
	in := firstParentInput(code)
	in.PIN = "1111"
	for range auth.SetupAddressTries {
		apitest.WantStatus(t, finishSetup(t, screen, in), http.StatusUnauthorized)
	}
	in.PIN = "2468"
	resp := finishSetup(t, screen, in)
	apitest.WantStatus(t, resp, http.StatusTooManyRequests)
	if resp.Header.Get("Retry-After") == "" {
		t.Fatal("no Retry-After")
	}
}

// killedByPINs sets up a household with a parent who has a PIN, prints a
// code, and sends wrong PINs from as many addresses as the cap, so the code
// is dead.
func killedByPINs(t *testing.T, w *setupWorld) string {
	t.Helper()
	if err := w.Auth.SetPIN(t.Context(), w.Person(t, "Alex").ID, "2468"); err != nil {
		t.Fatal(err)
	}
	code := w.mustPrint(t)
	for i := range auth.SetupPINTries {
		in := firstParentInput(code)
		in.PIN = "1111"
		apitest.WantStatus(t, finishSetup(t, browser(w.testServer, fmt.Sprintf("10.2.0.%d", i+1)), in), http.StatusUnauthorized)
	}
	return code
}

func TestWrongPINsFromManyAddressesKillTheCode(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	code := killedByPINs(t, w)
	// A right PIN from a fresh address is refused: the code is dead, with the
	// same 404 as any wrong code.
	in := firstParentInput(code)
	in.PIN = "2468"
	apitest.WantStatus(t, finishSetup(t, browser(w.testServer, "192.0.2.50"), in), http.StatusNotFound)
	apitest.WantStatus(t, checkSetup(t, browser(w.testServer, "192.0.2.51"), code), http.StatusNotFound)
	if devices, _ := w.DB.DeviceList(t.Context()); len(devices) != 0 {
		t.Fatalf("a dead code made a device: %+v", devices)
	}
	// It stays dead until it lapses; then a fresh code works with the right PIN.
	if again, _ := w.print(t); again != "" {
		t.Fatal("a fresh code was printed before the dead one lapsed")
	}
	w.Clock.Advance(auth.SetupCodeLife)
	fresh := w.mustPrint(t)
	in.SetupCode = fresh
	apitest.WantStatus(t, finishSetup(t, browser(w.testServer, "192.0.2.52"), in), http.StatusCreated)
}

func TestWrongPINsAtOnceCannotSlipUnderTheCap(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	if err := w.Auth.SetPIN(t.Context(), w.Person(t, "Alex").ID, "2468"); err != nil {
		t.Fatal(err)
	}
	code := w.mustPrint(t)
	const tries = 16
	statuses := make([]int, tries)
	var wg sync.WaitGroup
	for i := range tries {
		wg.Go(func() {
			in := firstParentInput(code)
			in.PIN = fmt.Sprintf("%04d", 1000+i)
			statuses[i] = finishSetup(t, browser(w.testServer, fmt.Sprintf("10.3.0.%d", i+1)), in).StatusCode
		})
	}
	wg.Wait()
	wrong := 0
	for _, s := range statuses {
		if s == http.StatusUnauthorized {
			wrong++
		}
	}
	if wrong > auth.SetupPINTries {
		t.Fatalf("%d wrong PINs were looked at, the cap is %d: %v", wrong, auth.SetupPINTries, statuses)
	}
}

func TestSetupAnswersAreUniform(t *testing.T) {
	t.Parallel()
	type answer struct {
		status int
		body   string
	}
	read := func(t *testing.T, resp *http.Response) answer {
		t.Helper()
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(resp.Body)
		_ = resp.Body.Close()
		return answer{resp.StatusCode, buf.String()}
	}
	wrong := "AAAA-AAAA-AAAA"
	for _, tc := range []struct {
		name string
		// setup returns the code the browser then sends.
		setup func(t *testing.T, w *setupWorld) string
	}{
		{"a code that was never printed", func(*testing.T, *setupWorld) string { return wrong }},
		{"none issued at all", func(*testing.T, *setupWorld) string { return "K7QM-3XPD-HR4T" }},
		{"a lapsed code", func(t *testing.T, w *setupWorld) string {
			code := w.mustPrint(t)
			w.Clock.Advance(auth.SetupCodeLife)
			return code
		}},
		{"a code another copy replaced when it took over the job", func(t *testing.T, w *setupWorld) string {
			code := w.mustPrint(t)
			// The copy that leads now runs its first tick: it prints its own
			// code and the one before is no longer good.
			other := w.Twin(t)
			var out bytes.Buffer
			if err := other.Auth.SetupTick(t.Context(), &out); err != nil || out.Len() == 0 {
				t.Fatalf("the new leader printed %q: %v", out.String(), err)
			}
			return code
		}},
		{"a code from before a device was added", func(t *testing.T, w *setupWorld) string {
			code := w.mustPrint(t)
			if _, _, err := w.Auth.DeviceAdd(t.Context(), store.DeviceParams{Name: "Hall", Kind: "wall"}); err != nil {
				t.Fatal(err)
			}
			return code
		}},
		{"a code spent already", func(t *testing.T, w *setupWorld) string {
			code := w.mustPrint(t)
			apitest.WantStatus(t, finishSetup(t, browser(w.testServer, "198.51.100.1"), firstParentInput(code)), http.StatusCreated)
			return code
		}},
		{"a code killed by wrong PINs", killedByPINs},
		{"a dead code", func(t *testing.T, w *setupWorld) string {
			code := w.mustPrint(t)
			for i := range auth.SetupCodeTries {
				checkSetup(t, browser(w.testServer, fmt.Sprintf("10.0.%d.%d", i/4, i%4)), wrong)
			}
			return code
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSetupWorld(t)
			code := tc.setup(t, w)
			// Fresh addresses, so a limit is not what answers.
			c1 := read(t, checkSetup(t, browser(w.testServer, "192.0.2.1"), code))
			f1 := read(t, finishSetup(t, browser(w.testServer, "192.0.2.2"), firstParentInput(code)))
			ref := newSetupWorld(t)
			want := read(t, checkSetup(t, browser(ref.testServer, "192.0.2.1"), wrong))
			if c1.status != http.StatusNotFound || c1 != want {
				t.Fatalf("check answered %+v, want %+v", c1, want)
			}
			if f1.status != http.StatusNotFound || f1.body != want.body {
				t.Fatalf("finish answered %+v, want the same 404 as a check %+v", f1, want)
			}
			if !strings.Contains(c1.body, "That code does not work. Use the newest one the server printed.") {
				t.Fatalf("body %q", c1.body)
			}
			if devices, _ := w.DB.DeviceList(t.Context()); strings.Contains(tc.name, "device was added") && len(devices) != 1 {
				t.Fatalf("a refused setup made a device: %+v", devices)
			}
		})
	}
}

func TestSetupGuessLimits(t *testing.T) {
	t.Parallel()
	wrong := "AAAA-AAAA-AAAA"
	t.Run("an address gets five wrong codes, then 429 even for the right one", func(t *testing.T) {
		t.Parallel()
		w := newSetupWorld(t)
		code := w.mustPrint(t)
		c := browser(w.testServer, "203.0.113.7")
		for range auth.SetupAddressTries {
			apitest.WantStatus(t, checkSetup(t, c, wrong), http.StatusNotFound)
		}
		resp := checkSetup(t, c, code)
		apitest.WantStatus(t, resp, http.StatusTooManyRequests)
		if resp.Header.Get("Retry-After") == "" {
			t.Fatal("no Retry-After")
		}
		apitest.WantStatus(t, finishSetup(t, c, firstParentInput(code)), http.StatusTooManyRequests)
		// Another address is not held back.
		apitest.WantStatus(t, checkSetup(t, browser(w.testServer, "203.0.113.8"), code), http.StatusOK)
		// The window ends.
		w.Clock.Advance(auth.SetupAddressWindow)
		apitest.WantStatus(t, checkSetup(t, c, code), http.StatusOK)
	})
	t.Run("the same count whether or not a code exists", func(t *testing.T) {
		t.Parallel()
		w := newSetupWorld(t) // nothing printed
		c := browser(w.testServer, "203.0.113.7")
		for range auth.SetupAddressTries {
			apitest.WantStatus(t, checkSetup(t, c, wrong), http.StatusNotFound)
		}
		apitest.WantStatus(t, checkSetup(t, c, wrong), http.StatusTooManyRequests)
	})
	t.Run("twenty wrong codes kill the code, however many addresses", func(t *testing.T) {
		t.Parallel()
		w := newSetupWorld(t)
		code := w.mustPrint(t)
		for i := range auth.SetupCodeTries {
			apitest.WantStatus(t, checkSetup(t, browser(w.testServer, fmt.Sprintf("10.1.%d.%d", i/4, i%4)), wrong), http.StatusNotFound)
		}
		apitest.WantStatus(t, checkSetup(t, browser(w.testServer, "192.0.2.9"), code), http.StatusNotFound)
		// It stays dead until it lapses, and then a fresh one is printed.
		if again, _ := w.print(t); again != "" {
			t.Fatal("a fresh code was printed before the dead one lapsed")
		}
		w.Clock.Advance(auth.SetupCodeLife)
		fresh := w.mustPrint(t)
		apitest.WantStatus(t, checkSetup(t, browser(w.testServer, "192.0.2.10"), fresh), http.StatusOK)
	})
	t.Run("the client cannot pick its address with a forged header entry", func(t *testing.T) {
		t.Parallel()
		w := newSetupWorld(t)
		for i := range auth.SetupAddressTries {
			c := w.Anonymous().With("X-Forwarded-For", fmt.Sprintf("9.9.9.%d, 203.0.113.7", i))
			apitest.WantStatus(t, checkSetup(t, c, wrong), http.StatusNotFound)
		}
		c := w.Anonymous().With("X-Forwarded-For", "9.9.9.200, 203.0.113.7")
		apitest.WantStatus(t, checkSetup(t, c, wrong), http.StatusTooManyRequests)
	})
}

func TestTwoBrowsersRedeemOneSetupCode(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	code := w.mustPrint(t)
	statuses := make([]int, 2)
	var wg sync.WaitGroup
	for i := range statuses {
		wg.Go(func() {
			in := firstParentInput(code)
			in.Name, in.DeviceName = fmt.Sprintf("Parent %d", i), fmt.Sprintf("Screen %d", i)
			in.PIN = fmt.Sprintf("48%02d", i+10)
			resp := finishSetup(t, browser(w.testServer, fmt.Sprintf("203.0.113.%d", i+1)), in)
			statuses[i] = resp.StatusCode
		})
	}
	wg.Wait()
	created, notFound := 0, 0
	for _, s := range statuses {
		switch s {
		case http.StatusCreated:
			created++
		case http.StatusNotFound:
			notFound++
		}
	}
	if created != 1 || notFound != 1 {
		t.Fatalf("statuses %v", statuses)
	}
	devices, err := w.DB.DeviceList(t.Context())
	if err != nil || len(devices) != 1 {
		t.Fatalf("devices: %+v %v", devices, err)
	}
	if people, _ := w.DB.PeopleList(t.Context(), false); len(people) != 1 {
		t.Fatalf("people: %+v", people)
	}
}

func TestACodePrintedBeforeDeviceAddIsRefusedAfter(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	code := w.mustPrint(t)
	// The host makes a screen after the code was printed, with no tick since.
	if _, _, err := w.Auth.DeviceAdd(t.Context(), store.DeviceParams{Name: "Hall", Kind: "wall"}); err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, checkSetup(t, browser(w.testServer, "203.0.113.1"), code), http.StatusNotFound)
	apitest.WantStatus(t, finishSetup(t, browser(w.testServer, "203.0.113.2"), firstParentInput(code)), http.StatusNotFound)
	if devices, _ := w.DB.DeviceList(t.Context()); len(devices) != 1 {
		t.Fatalf("devices: %+v", devices)
	}
	if people, _ := w.DB.PeopleList(t.Context(), false); len(people) != 0 {
		t.Fatalf("people: %+v", people)
	}
}

func TestSetupFieldsAfterTheCode(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		change func(in *wire.SetupInput)
		want   int
	}{
		{"a blank name", func(in *wire.SetupInput) { in.Name = "   " }, http.StatusUnprocessableEntity},
		{"no name for a new parent", func(in *wire.SetupInput) { in.Name = "" }, http.StatusUnprocessableEntity},
		{"a PIN that is not digits", func(in *wire.SetupInput) { in.PIN = "12ab" }, http.StatusUnprocessableEntity},
		{"a new PIN of three digits", func(in *wire.SetupInput) { in.PIN = "482" }, http.StatusUnprocessableEntity},
		{"a new PIN of nine digits", func(in *wire.SetupInput) { in.PIN = "482148214" }, http.StatusUnprocessableEntity},
		{"a new PIN of six digits", func(in *wire.SetupInput) { in.PIN = "482148" }, http.StatusCreated},
		{"a new PIN of eight digits", func(in *wire.SetupInput) { in.PIN = "48214821" }, http.StatusCreated},
		{"a kind that is not one", func(in *wire.SetupInput) { in.Kind = "phone" }, http.StatusUnprocessableEntity},
		{"a screen name of spaces", func(in *wire.SetupInput) { in.DeviceName = "   " }, http.StatusUnprocessableEntity},
		{"a code too short", func(in *wire.SetupInput) { in.SetupCode = "K7QM" }, http.StatusUnprocessableEntity},
		{"all good", func(*wire.SetupInput) {}, http.StatusCreated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSetupWorld(t)
			in := firstParentInput(w.mustPrint(t))
			tc.change(&in)
			apitest.WantStatus(t, finishSetup(t, browser(w.testServer, "203.0.113.7"), in), tc.want)
			if tc.want != http.StatusCreated {
				if devices, _ := w.DB.DeviceList(t.Context()); len(devices) != 0 {
					t.Fatalf("a refused setup made a device")
				}
			}
		})
	}
}

// TestSetupCodeIsNeverLogged runs a whole setup, wrong tries and all, with a
// handler on slog that sees every line the server writes, and looks for the
// code in each of them, in Admin's log, and in every answer.
func TestSetupCodeIsNeverLogged(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	code := w.mustPrint(t)
	bare := strings.ReplaceAll(code, "-", "")
	var answers strings.Builder
	record := func(resp *http.Response) {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(resp.Body)
		_ = resp.Body.Close()
		answers.WriteString(buf.String())
		for _, c := range resp.Cookies() {
			answers.WriteString(c.String())
		}
		fmt.Fprint(&answers, resp.Header)
	}

	c := browser(w.testServer, "203.0.113.7")
	record(checkSetup(t, c, "AAAA-AAAA-AAAA"))
	record(checkSetup(t, c, code))
	bad := firstParentInput(code)
	bad.PIN = "12ab" // rejected by validation: the rejected body must not be logged either
	record(finishSetup(t, c, bad))
	record(finishSetup(t, c, firstParentInput(code)))
	record(checkSetup(t, browser(w.testServer, "203.0.113.8"), code))
	// A tick after setup, and one that lapses.
	w.print(t)
	w.Clock.Advance(auth.SetupCodeLife)
	w.print(t)

	for _, forms := range [][2]string{
		{"the log", w.logs.String()},
		{"Admin's log", logged(t, w.testServer)},
		{"the answers", answers.String()},
	} {
		text := strings.ToUpper(forms[1])
		for _, secret := range []string{code, bare} {
			if strings.Contains(text, secret) {
				t.Errorf("%s holds the setup code", forms[0])
			}
		}
	}
	if w.logs.Len() == 0 {
		t.Fatal("the handler saw no lines, so this test proves nothing")
	}
	pin := firstParentInput(code).PIN
	if apitest.HoldsValue(w.logs.String(), pin) || apitest.HoldsValue(logged(t, w.testServer), pin) {
		t.Errorf("a PIN is in a log")
	}
}

func TestHoldsPINAsValue(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		text string
		want bool
	}{
		{`{"time":"2026-12-23T03:51:08.844821243Z"}`, false},
		{`{"request_id":"9f4821ab03cd"}`, false},
		{`{"duration":48210000}`, false},
		{`{"pin":"4821"}`, true},
		{`body: pin=4821&name=Alex`, true},
		{`{"port":4821}`, true}, // strict on purpose: a bare number equal to the PIN is a hit, and the test server logs none
		{`{"duration_ms":4821}`, true},
		{`PIN 4821.`, true},
		{`4821`, true},
	} {
		t.Run(tc.text, func(t *testing.T) {
			t.Parallel()
			if got := apitest.HoldsValue(tc.text, "4821"); got != tc.want {
				t.Errorf("holdsPIN = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSetupFirstParentColor(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		color string
		// before runs on the new world; it may add people.
		before func(t *testing.T, w *setupWorld)
		want   int
		// wantColor is the first parent's color after a good setup.
		wantColor string
	}{
		{"absent takes the default", "", nil, http.StatusCreated, "#9ec9ff"},
		{"a color the parent picked", "#cbb8ff", nil, http.StatusCreated, "#cbb8ff"},
		{"not a hex color", "lilac", nil, http.StatusUnprocessableEntity, ""},
		{"upper case hex", "#CBB8FF", nil, http.StatusUnprocessableEntity, ""},
		{"a color someone already has", "#ffb3d4", func(t *testing.T, w *setupWorld) {
			if _, err := w.DB.PersonCreate(t.Context(), store.PersonParams{
				Name: "Jo", Initial: "J", Color: "#ffb3d4", Role: "kid", Active: true,
			}); err != nil {
				t.Fatal(err)
			}
		}, http.StatusConflict, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSetupWorld(t)
			if tc.before != nil {
				tc.before(t, w)
			}
			in := firstParentInput(w.mustPrint(t))
			in.Color = tc.color
			apitest.WantStatus(t, finishSetup(t, browser(w.testServer, "203.0.113.7"), in), tc.want)
			people, _ := w.DB.PeopleList(t.Context(), false)
			if tc.want != http.StatusCreated {
				for _, p := range people {
					if p.Name == "Alex" {
						t.Fatalf("a refused setup made a parent: %+v", p)
					}
				}
				return
			}
			for _, p := range people {
				if p.Name == "Alex" && p.Color != tc.wantColor {
					t.Fatalf("color %q, want %q", p.Color, tc.wantColor)
				}
			}
		})
	}
}

// TestSetupRefusalsCarryTheirType: a screen puts a refusal under its field by
// the problem type, never by reading the sentence.
func TestSetupRefusalsCarryTheirType(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	if _, err := w.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Jo", Initial: "J", Color: "#ffb3d4", Role: "kid", Active: true,
	}); err != nil {
		t.Fatal(err)
	}
	in := firstParentInput(w.mustPrint(t))
	in.Color = "#ffb3d4"
	got := apitest.WantProblemOf(t, finishSetup(t, browser(w.testServer, "203.0.113.7"), in), http.StatusConflict)
	if got.Type != "color_taken" || got.Detail != "Someone else is already that color." {
		t.Fatalf("a taken color answered %q, type %q", got.Detail, got.Type)
	}
}

// TestSetupColorIgnoredForAnExistingParent: with a parent who has a PIN, the
// setup signs that parent in and a color changes nothing, as a name does not.
func TestSetupColorIgnoredForAnExistingParent(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	jo, err := w.Auth.ParentAdd(t.Context(), "Jo", "1357")
	if err != nil {
		t.Fatal(err)
	}
	in := wire.SetupInput{SetupCode: w.mustPrint(t), PIN: "1357", Color: "#cbb8ff", DeviceName: "Hall", Kind: "wall"}
	apitest.WantStatus(t, finishSetup(t, browser(w.testServer, "203.0.113.7"), in), http.StatusCreated)
	got, err := w.DB.PersonGet(t.Context(), jo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Color != jo.Color {
		t.Fatalf("color changed from %q to %q", jo.Color, got.Color)
	}
}

func TestSetupFirstParentTimezone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		zone     string
		want     int
		wantZone string // the household's zone afterward
	}{
		{"absent keeps the default", "", http.StatusCreated, ""},
		{"a zone", "America/Chicago", http.StatusCreated, "America/Chicago"},
		{"a zone that is not one", "Mars/Olympus", http.StatusUnprocessableEntity, ""},
		{"Local is refused", "Local", http.StatusUnprocessableEntity, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSetupWorld(t)
			before, err := w.DB.SettingsGet(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			in := firstParentInput(w.mustPrint(t))
			in.Timezone = tc.zone
			resp := finishSetup(t, browser(w.testServer, "203.0.113.7"), in)
			apitest.WantStatus(t, resp, tc.want)
			after, err := w.DB.SettingsGet(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			want := cmp.Or(tc.wantZone, before.Timezone)
			if after.Timezone != want {
				t.Fatalf("timezone %q, want %q", after.Timezone, want)
			}
			if tc.want != http.StatusCreated {
				if people, _ := w.DB.PeopleList(t.Context(), false); len(people) != 0 {
					t.Fatalf("a refused setup made a parent")
				}
			}
		})
	}
}

// TestSetupTimezoneIgnoredForAnExistingParent: the zone is the first parent's
// to set; a later setup with a parent already there leaves it alone.
func TestSetupTimezoneIgnoredForAnExistingParent(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	if _, err := w.Auth.ParentAdd(t.Context(), "Jo", "1357"); err != nil {
		t.Fatal(err)
	}
	before, _ := w.DB.SettingsGet(t.Context())
	in := wire.SetupInput{SetupCode: w.mustPrint(t), PIN: "1357", Timezone: "Asia/Tokyo", DeviceName: "Hall", Kind: "wall"}
	apitest.WantStatus(t, finishSetup(t, browser(w.testServer, "203.0.113.7"), in), http.StatusCreated)
	after, _ := w.DB.SettingsGet(t.Context())
	if after.Timezone != before.Timezone {
		t.Fatalf("timezone changed from %q to %q", before.Timezone, after.Timezone)
	}
}

// Two copies of the server share one setup code: the one that leads prints it,
// either redeems it, and wrong guesses made on both add up to one cap, for an
// address and for the code.
func TestTwoCopiesShareTheSetupCodeAndItsGuessCounts(t *testing.T) {
	t.Parallel()
	const wrong = "AAAA-AAAA-AAAA"
	for _, tc := range []struct {
		name string
		// run guesses on both copies and returns the status the right code
		// then gets from the other copy.
		run  func(t *testing.T, a, b *setupWorld, code string) int
		want int
	}{
		{"the other copy redeems what the first printed", func(t *testing.T, a, b *setupWorld, code string) int {
			return finishSetup(t, at(b, "192.0.2.1"), soloInput(code)).StatusCode
		}, http.StatusCreated},
		{"an address's wrong codes on both copies add up to five", func(t *testing.T, a, b *setupWorld, code string) int {
			for range 3 {
				checkSetup(t, at(a, "192.0.2.7"), wrong)
			}
			for range 2 {
				checkSetup(t, at(b, "192.0.2.7"), wrong)
			}
			return checkSetup(t, at(a, "192.0.2.7"), code).StatusCode
		}, http.StatusTooManyRequests},
		{"the code's wrong guesses on both copies add up to twenty", func(t *testing.T, a, b *setupWorld, code string) int {
			for i := range auth.SetupCodeTries {
				w := a
				if i%2 == 1 {
					w = b
				}
				checkSetup(t, at(w, fmt.Sprintf("10.0.%d.%d", i/4, i%4)), wrong)
			}
			return checkSetup(t, at(b, "192.0.2.9"), code).StatusCode
		}, http.StatusNotFound},
		{"setup finished on one copy ends it on the other", func(t *testing.T, a, b *setupWorld, code string) int {
			apitest.WantStatus(t, finishSetup(t, at(a, "192.0.2.1"), soloInput(code)), http.StatusCreated)
			return checkSetup(t, at(b, "192.0.2.2"), code).StatusCode
		}, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newSetupWorld(t)
			b := &setupWorld{testServer: &testServer{Env: a.Twin(t)}, logs: a.logs}
			b.Server, b.Handler = a.Server, a.Handler
			code := a.mustPrint(t)
			if got := tc.run(t, a, b, code); got != tc.want {
				t.Fatalf("status %d, want %d", got, tc.want)
			}
		})
	}
}

// at is a browser at an address, talking to the copy w.
func at(w *setupWorld, ip string) *apitest.Client {
	return browser(w.testServer, ip).At(w.URL)
}

// soloInput is a first parent whose name the twin's seeded family does not have.
func soloInput(code string) wire.SetupInput {
	in := firstParentInput(code)
	in.Name, in.Color = "Zed", "#123456"
	return in
}
