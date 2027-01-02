package httpapi

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// problemType is the type member of an answer, "" for none.
func problemType(t *testing.T, resp *http.Response) string {
	t.Helper()
	return apitest.Decode[struct {
		Type string `json:"type"`
	}](t, resp).Type
}

// wantPadSignIn fails unless an answer signed a parent in: it sets the PIN
// session's cookie and nothing else.
func wantPadSignIn(t *testing.T, label string, resp *http.Response) {
	t.Helper()
	set := resp.Header.Values("Set-Cookie")
	if c := setCookie(resp, auth.PinCookieName); len(set) != 1 || c == nil || c.Value == "" || !c.HttpOnly ||
		c.SameSite != http.SameSiteStrictMode {
		t.Errorf("%s: the pad did not sign the parent in: %v", label, set)
	}
}

// registerPINProbe adds a write marked kit.NeedsPIN that answers 204, for
// asking whether a typed PIN stands behind a request.
func registerPINProbe(ts *testServer) {
	huma.Register(ts.Server.api, kit.Op("pin-needs-probe", http.MethodPost, "/pin-needs-probe", "A write a PIN stands behind",
		"Test", auth.CapParent, kit.NeedsPIN(), kit.Quiet("a test")),
		func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
}

// needsPIN sends the probe as c and returns the status and problem type.
func needsPIN(t *testing.T, c *apitest.Client) (int, string) {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPost, "/api/v1/pin-needs-probe", nil)
	if resp.StatusCode == http.StatusNoContent {
		return resp.StatusCode, ""
	}
	return resp.StatusCode, problemType(t, resp)
}

// heard collects what the bus publishes, with each event's body.
func heard(t *testing.T, ts *testServer) func() []events.Event {
	t.Helper()
	ch, cancel := ts.Bus.Subscribe()
	t.Cleanup(cancel)
	return func() []events.Event {
		var out []events.Event
		for {
			select {
			case e := <-ch:
				out = append(out, e)
			default:
				return out
			}
		}
	}
}

// The pad at a bare unlocked screen signs the parent in: that answer sets
// the session's cookie, the bus tells the session topic with no body, and
// the next write needs no PIN. With a kid or another parent signed in, on a
// locked screen, or with a wrong PIN, nobody is signed in and nothing is
// told.
func TestThePadSignsAParentInAtABareScreen(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// who is signed in first: "", "fi" or "jo".
		who     string
		locked  bool
		pin     string
		status  int
		signsIn bool
	}{
		{name: "a bare screen", pin: alexPIN, status: http.StatusNoContent, signsIn: true},
		{name: "a kid signed in", who: "fi", pin: alexPIN, status: http.StatusNoContent},
		{name: "another parent signed in", who: "jo", pin: alexPIN, status: http.StatusNoContent},
		{name: "a locked bare screen", locked: true, pin: alexPIN, status: http.StatusNoContent},
		{name: "a wrong PIN at a bare screen", pin: wrongPIN, status: http.StatusUnauthorized},
		{name: "a kid's PIN at a bare screen", pin: fiPIN, status: http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			alex, jo, fi := pinPeople(t, ts)
			registerPINProbe(ts)
			screen := ts.AsDevice(t)
			if tc.locked {
				if _, err := ts.DB.DeviceSetLocked(t.Context(), screen.DeviceID, true); err != nil {
					t.Fatal(err)
				}
			}
			var was int64
			switch tc.who {
			case "fi":
				was, screen = fi.ID, signedInOn(t, ts, screen, fi.ID)
			case "jo":
				was, screen = jo.ID, signedInOn(t, ts, screen, jo.ID)
			}
			told := heard(t, ts)

			resp := apitest.Do(t, withPIN(screen, tc.pin), http.MethodPost, "/api/v1/pin-needs-probe", nil)
			apitest.WantStatus(t, resp, tc.status)
			var signedIn []events.Event
			for _, e := range told() {
				if e.Type == SignedInEvent {
					signedIn = append(signedIn, e)
				}
			}
			if !tc.signsIn {
				wantNoCookie(t, tc.name, resp)
				if len(signedIn) != 0 {
					t.Errorf("told %d sign-ins", len(signedIn))
				}
				wantStill(t, screen, was)
				// The next write is asked again.
				if status, kind := needsPIN(t, screen); was == 0 && (status != http.StatusForbidden || kind != kit.ParentNeeded) {
					t.Errorf("the next write: %d %q, want 403 parent_needed", status, kind)
				}
				return
			}
			wantPadSignIn(t, tc.name, resp)
			if len(signedIn) != 1 || strings.Join(signedIn[0].Topics, ",") != "session" || signedIn[0].Data != nil {
				t.Fatalf("told %+v, want one %s on session with no body", signedIn, SignedInEvent)
			}
			signed := screen.With("X-Signed-In", "pad")
			signed.SetCookie(auth.PinCookieName, setCookie(resp, auth.PinCookieName).Value)
			wantStill(t, signed, alex.ID)
			if status, _ := needsPIN(t, signed); status != http.StatusNoContent {
				t.Errorf("the next write as the parent signed in: %d", status)
			}
		})
	}
}

// The pad's sign-in tells the session topic even when the write it came
// with is then refused: the session was made.
func TestThePadTellsTheSessionWhenTheWriteFails(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	pinPeople(t, ts)
	told := ts.Published(t)
	// An empty body is a 422 once past the gate.
	resp := apitest.Do(t, withPIN(ts.AsDevice(t), alexPIN), http.MethodPost, "/api/v1/chores/jobs", map[string]any{})
	apitest.WantStatus(t, resp, http.StatusUnprocessableEntity)
	wantPadSignIn(t, "a refused write", resp)
	if got := strings.Join(told(), "; "); got != SignedInEvent+": session" {
		t.Fatalf("told %q", got)
	}
}

// A parent's session stands behind a write that needs a PIN for as long as
// it lives: idle ends it at five minutes, only real input keeps it, and a
// kid's ends at the same time.
func TestAParentsSessionIsThePINWhileItLives(t *testing.T) {
	t.Parallel()
	const idle = 5 * time.Minute
	type step struct {
		at time.Duration
		// active is a read that follows a tap (X-HD-Active), polling a
		// read without it.
		active, polling bool
	}
	for _, tc := range []struct {
		name  string
		steps []step
		// ask is when the probe is sent, after the steps.
		ask  time.Duration
		want int
	}{
		{name: "a second before the idle time", ask: idle - time.Second, want: http.StatusNoContent},
		{name: "at the idle time", ask: idle, want: http.StatusForbidden},
		{
			name:  "kept by input every four minutes",
			steps: []step{{at: 4 * time.Minute, active: true}, {at: 8 * time.Minute, active: true}, {at: 12 * time.Minute, active: true}},
			ask:   16*time.Minute + 59*time.Second, want: http.StatusNoContent,
		},
		{
			name:  "polling does not keep it",
			steps: []step{{at: 2 * time.Minute, polling: true}, {at: 4 * time.Minute, polling: true}},
			ask:   idle, want: http.StatusForbidden,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			pinPeople(t, ts)
			registerPINProbe(ts)
			ts.Clock.Set(testNow)
			screen := ts.AsDevice(t)
			resp := pinSignIn(t, screen, alexPIN)
			apitest.WantStatus(t, resp, http.StatusOK)
			for _, s := range tc.steps {
				ts.Clock.Set(testNow.Add(s.at))
				c := screen
				if s.active {
					c = screen.With("X-HD-Active", "1")
				}
				apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, "/api/v1/session", nil), http.StatusOK)
			}
			ts.Clock.Set(testNow.Add(tc.ask))
			status, kind := needsPIN(t, screen)
			if status != tc.want || (status == http.StatusForbidden && kind != kit.ParentNeeded) {
				t.Fatalf("at %v: %d %q, want %d", tc.ask, status, kind, tc.want)
			}
		})
	}

	// A kid's session has the same idle time.
	for _, tc := range []struct {
		at   time.Duration
		want auth.Kind
	}{{idle - time.Second, auth.KindPIN}, {idle, auth.KindDevice}} {
		t.Run("a kid at "+tc.at.String(), func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			pinPeople(t, ts)
			ts.Clock.Set(testNow)
			screen := ts.AsDevice(t)
			apitest.WantStatus(t, apitest.Do(t, screen, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: fiPIN}),
				http.StatusOK)
			ts.Clock.Set(testNow.Add(tc.at))
			if got := getSession(t, screen); got.Kind != string(tc.want) || got.PinIdleSeconds != int(idle.Seconds()) {
				t.Fatalf("%s with %d idle seconds, want %s", got.Kind, got.PinIdleSeconds, tc.want)
			}
		})
	}
}

// The cap is on the clock whatever the input: with a tap every two minutes
// a parent's session passes a write that needs a PIN at 1:59:59 and is asked
// again at 2:00:00, and a kid's session ends at 30 minutes.
func TestTheCapEndsASessionWithInputRunning(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		pin    string
		cap    time.Duration
		parent bool
	}{
		{"a parent", alexPIN, 2 * time.Hour, true},
		{"a kid", fiPIN, 30 * time.Minute, false},
	} {
		for _, edge := range []struct {
			name   string
			before bool
		}{{"a second before", true}, {"at the cap", false}} {
			t.Run(tc.name+" "+edge.name, func(t *testing.T) {
				t.Parallel()
				ts := newTestServer(t)
				pinPeople(t, ts)
				registerPINProbe(ts)
				ts.Clock.Set(testNow)
				screen := ts.AsDevice(t)
				apitest.WantStatus(t, apitest.Do(t, screen, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: tc.pin}),
					http.StatusOK)
				active := screen.With("X-HD-Active", "1")
				ask := tc.cap
				if edge.before {
					ask -= time.Second
				}
				for at := 2 * time.Minute; at < ask; at += 2 * time.Minute {
					ts.Clock.Set(testNow.Add(at))
					apitest.WantStatus(t, apitest.Do(t, active, http.MethodGet, "/api/v1/session", nil), http.StatusOK)
				}
				ts.Clock.Set(testNow.Add(ask))
				status, kind := needsPIN(t, active)
				switch {
				case tc.parent && edge.before && status != http.StatusNoContent:
					t.Fatalf("a second before the cap: %d %q", status, kind)
				case tc.parent && !edge.before && (status != http.StatusForbidden || kind != kit.ParentNeeded):
					t.Fatalf("at the cap: %d %q", status, kind)
				case !tc.parent && getSession(t, active).Kind != string(map[bool]auth.Kind{true: auth.KindPIN, false: auth.KindDevice}[edge.before]):
					t.Fatalf("a kid %s the cap: wrong sign-in state", edge.name)
				}
			})
		}
	}
}

// padSignIn signs a parent in at a bare screen by the pad, with a write,
// and returns the screen carrying the session's cookie.
func padSignIn(t *testing.T, screen *apitest.Client, pin string) *apitest.Client {
	t.Helper()
	resp := apitest.Do(t, withPIN(screen, pin), http.MethodPost, "/api/v1/pin-needs-probe", nil)
	apitest.WantStatus(t, resp, http.StatusNoContent)
	cookie := setCookie(resp, auth.PinCookieName)
	if cookie == nil {
		t.Fatal("the pad did not sign the parent in")
	}
	signed := screen.With("X-Signed-In", "pad")
	signed.SetCookie(auth.PinCookieName, cookie.Value)
	return signed
}

// Each way a parent's session ends, the next write that needs a PIN asks
// for it again.
func TestEveryWayASessionEndsAsksForThePINAgain(t *testing.T) {
	t.Parallel()
	type world struct {
		ts *testServer
		// signed is the parent's screen, screen the same device bare.
		signed, screen *apitest.Client
		alex           store.Person
	}
	for _, tc := range []struct {
		name string
		end  func(t *testing.T, w world)
	}{
		{"Done", func(t *testing.T, w world) {
			apitest.WantStatus(t, apitest.Do(t, w.signed, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)
		}},
		{"idle", func(_ *testing.T, w world) { w.ts.Clock.Advance(5 * time.Minute) }},
		{"kid lock turned on", func(t *testing.T, w world) {
			apitest.WantStatus(t, apitest.Do(t, w.signed, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}),
				http.StatusOK)
		}},
		{"a kid signs in on that screen", func(t *testing.T, w world) {
			apitest.WantStatus(t, apitest.Do(t, w.screen, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: fiPIN}),
				http.StatusOK)
		}},
		{"their PIN changes", func(t *testing.T, w world) {
			if err := w.ts.Auth.SetPIN(t.Context(), w.alex.ID, "19283746"); err != nil {
				t.Fatal(err)
			}
		}},
		{"they are made a kid", func(t *testing.T, w world) {
			// Straight in the table, so nothing ends the session for them:
			// the role is read on every request.
			if err := store.Exec(t.Context(), w.ts.DB, "make a kid", `UPDATE people SET role = 'kid' WHERE id = $1`, w.alex.ID); err != nil {
				t.Fatal(err)
			}
		}},
		{"they are removed", func(t *testing.T, w world) {
			if err := store.Exec(t.Context(), w.ts.DB, "set inactive", `UPDATE people SET active = false WHERE id = $1`, w.alex.ID); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			alex, _, _ := pinPeople(t, ts)
			registerPINProbe(ts)
			screen := ts.AsDevice(t)
			signed := padSignIn(t, screen, alexPIN)
			if status, _ := needsPIN(t, signed); status != http.StatusNoContent {
				t.Fatalf("before: %d", status)
			}
			tc.end(t, world{ts: ts, signed: signed, screen: screen, alex: alex})
			if status, _ := needsPIN(t, signed); status != http.StatusForbidden {
				t.Fatalf("after: %d, want 403", status)
			}
		})
	}
}

// Who a write that needs a PIN takes, by how they came: a service token
// never, whatever its scope; the household sign-in naming a parent always,
// as it has no pad; a kid or a bare screen only with a parent's PIN on it.
func TestWhoAWriteThatNeedsAPINTakes(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	registerPINProbe(w.testServer)
	for _, tc := range []struct {
		name   string
		client *apitest.Client
		status int
		kind   string
	}{
		{"an admin token", w.AsService(t, auth.ScopeAdmin), http.StatusForbidden, ""},
		{"a write token", w.AsService(t, auth.ScopeWrite), http.StatusForbidden, ""},
		{"the household sign-in, a parent", w.householdParent, http.StatusNoContent, ""},
		{"a kid signed in", w.AsPerson(t, w.Person(t, "Fi").ID), http.StatusForbidden, kit.ParentNeeded},
		{"a bare screen", w.AsDevice(t), http.StatusForbidden, kit.ParentNeeded},
		{"a parent signed in", w.alex, http.StatusNoContent, ""},
	} {
		if status, kind := needsPIN(t, tc.client); status != tc.status || kind != tc.kind {
			t.Errorf("%s: %d %q, want %d %q", tc.name, status, kind, tc.status, tc.kind)
		}
	}
}

// Setting or clearing a PIN and making a token ask for a PIN on the write
// itself, even from a parent signed in, with the parent_needed 403 the pad
// answers. The pad's PIN for one at a bare screen still signs the parent
// in; with a kid signed in it covers the one write. The household sign-in
// has no pad and is not asked. A token never may.
func TestTheWritesThatAskEveryTime(t *testing.T) {
	t.Parallel()
	type route struct {
		name, method, path string
		body               func(n int) any
		status             int
	}
	routes := func(fi store.Person) []route {
		pinPath := "/api/v1/people/" + itoa(fi.ID) + "/pin"
		return []route{
			{"set a PIN", http.MethodPut, pinPath, func(n int) any { return wire.SetPin{PIN: "1357" + itoa(int64(n))} }, http.StatusNoContent},
			{"clear a PIN", http.MethodDelete, pinPath, func(int) any { return nil }, http.StatusNoContent},
			{"make a token", http.MethodPost, "/api/v1/tokens", func(n int) any {
				return wire.ApiTokenInput{Name: "Script " + itoa(int64(n)), Scope: "read"}
			}, http.StatusCreated},
		}
	}
	for _, tc := range []struct {
		name string
		// client makes the asker; signsIn says the answer signs a parent in.
		client  func(t *testing.T, w *secretsWorld) *apitest.Client
		status  int // 0 for the route's own success
		kind    string
		signsIn bool
	}{
		{
			"a parent signed in, no PIN on the write", func(_ *testing.T, w *secretsWorld) *apitest.Client { return w.alex },
			http.StatusForbidden, kit.ParentNeeded, false,
		},
		{
			"a parent signed in, their PIN on the write", func(_ *testing.T, w *secretsWorld) *apitest.Client { return withPIN(w.alex, alexPIN) },
			0, "", false,
		},
		{
			"a bare screen, a parent's PIN", func(t *testing.T, w *secretsWorld) *apitest.Client { return withPIN(w.AsDevice(t), alexPIN) },
			0, "", true,
		},
		{"a kid signed in, a parent's PIN", func(t *testing.T, w *secretsWorld) *apitest.Client {
			return withPIN(w.AsPerson(t, w.Person(t, "Wren").ID), alexPIN)
		}, 0, "", false},
		{
			"the household sign-in, a parent", func(_ *testing.T, w *secretsWorld) *apitest.Client { return w.householdParent },
			0, "", false,
		},
		{
			"an admin token", func(t *testing.T, w *secretsWorld) *apitest.Client { return w.AsService(t, auth.ScopeAdmin) },
			http.StatusForbidden, "", false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newSecretsWorld(t)
			for n, r := range routes(w.Person(t, "Fi")) {
				resp := apitest.Do(t, tc.client(t, w), r.method, r.path, r.body(n))
				want := tc.status
				if want == 0 {
					want = r.status
				}
				if resp.StatusCode != want {
					t.Errorf("%s: %d, want %d", r.name, resp.StatusCode, want)
					continue
				}
				if want >= http.StatusBadRequest {
					if got := problemType(t, resp); got != tc.kind {
						t.Errorf("%s: type %q, want %q", r.name, got, tc.kind)
					}
				}
				if tc.signsIn {
					wantPadSignIn(t, r.name, resp)
				} else {
					wantNoCookie(t, r.name, resp)
				}
			}
		})
	}
}

// A household where nobody has typed a PIN yet can still set the first:
// first-boot setup takes it on its own route, and the household sign-in has
// no pad and is not asked.
func TestTheFirstPINCanStillBeSet(t *testing.T) {
	t.Parallel()
	w := newSecretsWorld(t)
	sam, err := w.DB.PersonBySSOSubject(t.Context(), "sam")
	if err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, apitest.Do(t, w.householdParent, http.MethodPut, "/api/v1/people/"+itoa(sam.ID)+"/pin",
		wire.SetPin{PIN: "86420975"}), http.StatusNoContent)
	if stored, _ := w.DB.PersonGet(t.Context(), sam.ID); !stored.HasPin() {
		t.Fatal("the first PIN was not stored")
	}
}

// Wrong PINs on the pad count as at sign-in, whoever is signed in, and a
// write that passes on a parent's session neither counts nor clears them.
func TestASessionDoesNotTouchTheWrongPINCount(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, _, _ := pinPeople(t, ts)
	registerPINProbe(ts)
	screen := ts.AsDevice(t)
	signed := signedInOn(t, ts, screen, alex.ID)
	for range 2 {
		apitest.WantStatus(t, apitest.Do(t, withPIN(signed, wrongPIN), http.MethodPost, "/api/v1/pin-needs-probe", nil),
			http.StatusUnauthorized)
	}
	if status, _ := needsPIN(t, signed); status != http.StatusNoContent {
		t.Fatalf("on the session: %d", status)
	}
	misses := countWhere(t, ts, `SELECT count(*)::int FROM pin_misses WHERE device_id = $1`, screen.DeviceID)
	cleared := countWhere(t, ts, `SELECT count(*)::int FROM pin_throttle WHERE device_id = $1 AND cleared_through IS NOT NULL`,
		screen.DeviceID)
	if misses != 2 || cleared != 0 {
		t.Fatalf("after a write on the session: %d misses, %d cleared", misses, cleared)
	}
	resp := apitest.Do(t, withPIN(signed, wrongPIN), http.MethodPost, "/api/v1/pin-needs-probe", nil)
	if got := apitest.WantProblem(t, resp, http.StatusUnauthorized); got != "Wrong PIN. 2 tries left." {
		t.Fatalf("the third wrong PIN: %q", got)
	}
}

// pinSides is every write a typed PIN must stand behind, and what it takes:
// a parent's session or a PIN (kit.SessionOrPIN), or a PIN on the write
// every time (kit.EveryTime). A new kit.NeedsPIN or kit.RequirePIN must be
// added here, on a side someone chose.
var pinSides = map[string]kit.PINAsk{
	"set-integration-secret":   kit.SessionOrPIN,
	"clear-integration-secret": kit.SessionOrPIN,
	"put-away":                 kit.SessionOrPIN, // on; off is EveryTime, in requirePINs
	"set-person-pin":           kit.EveryTime,
	"clear-person-pin":         kit.EveryTime,
	"create-api-token":         kit.EveryTime,
	"make-house-link-token":    kit.EveryTime,
	"say-yes-to-movie-film":    kit.SessionOrPIN,
	"say-no-to-movie-film":     kit.SessionOrPIN,
	"retry-movie-film":         kit.SessionOrPIN,
}

// requirePINs is each source file that calls kit.RequirePIN, with how many
// calls and the side they take.
var requirePINs = map[string]struct {
	calls int
	ask   kit.PINAsk
}{
	"internal/httpapi/routes_integrations.go": {1, kit.SessionOrPIN},
	"internal/httpapi/routes_away.go":         {1, kit.EveryTime},
	"internal/house/pin.go":                   {1, kit.SessionOrPIN},
	"internal/push/routes.go":                 {1, kit.EveryTime},
	"internal/house/loosen.go":                {1, kit.EveryTime},
}

// Every write that needs a PIN is on a side someone chose.
func TestEveryPINWriteIsOnADeclaredSide(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	seen := map[string]bool{}
	for _, o := range operations(t, ts) {
		ask, marked := kit.TakesPIN(o.op)
		if !marked {
			continue
		}
		id := o.op.OperationID
		seen[id] = true
		want, declared := pinSides[id]
		switch {
		case !declared:
			t.Errorf("%s takes kit.NeedsPIN but is on no side in pinSides", id)
		case ask != want:
			t.Errorf("%s asks %d, declared %d", id, ask, want)
		}
	}
	for id := range pinSides {
		if !seen[id] {
			t.Errorf("%s is in pinSides but takes no kit.NeedsPIN", id)
		}
	}

	// The walk starts at internal/, one up from this package: every
	// kit.RequirePIN is in a module or the platform under it.
	call := regexp.MustCompile(`kit\.RequirePIN\(([^()]*)\)`)
	found := map[string]int{}
	err := filepath.WalkDir("..", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel("..", path)
		if err != nil {
			return err
		}
		file := "internal/" + filepath.ToSlash(rel)
		for _, m := range call.FindAllStringSubmatch(string(src), -1) {
			found[file]++
			want, ok := requirePINs[file]
			every := strings.Contains(m[1], "kit.EveryTime")
			if ok && every != (want.ask == kit.EveryTime) {
				t.Errorf("%s: kit.RequirePIN(%s) is not on its declared side", file, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for file, n := range found {
		if want, ok := requirePINs[file]; !ok || want.calls != n {
			t.Errorf("%s calls kit.RequirePIN %d times; requirePINs says %d", file, n, want.calls)
		}
	}
	for file, want := range requirePINs {
		if found[file] != want.calls {
			t.Errorf("%s: %d kit.RequirePIN calls, want %d", file, found[file], want.calls)
		}
	}
}
