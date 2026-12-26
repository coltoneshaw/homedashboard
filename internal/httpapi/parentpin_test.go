package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The PINs of the tests below. Alex's is long and unlike anything a log
// line holds, so finding it anywhere is a leak and not a chance.
const (
	alexPIN  = "73918264"
	joPIN    = "52846173"
	fiPIN    = "2468"
	wrongPIN = "64829137"
)

// allLevels is every entry in Admin's log: a write that worked and told
// nobody is a debug line.
var allLevels = []string{store.LogDebug, store.LogInfo, store.LogWarn, store.LogError}

// pinPeople gives the sample family their PINs: Alex and Jo are parents, Fi
// is a kid.
func pinPeople(t *testing.T, ts *testServer) (alex, jo, fi store.Person) {
	t.Helper()
	alex, jo, fi = ts.Person(t, "Alex"), ts.Person(t, "Jo"), ts.Person(t, "Fi")
	for id, pin := range map[int64]string{alex.ID: alexPIN, jo.ID: joPIN, fi.ID: fiPIN} {
		if err := ts.Auth.SetPIN(t.Context(), id, pin); err != nil {
			t.Fatal(err)
		}
	}
	return alex, jo, fi
}

// withPIN is the client sending a parent's PIN with each request.
func withPIN(c *apitest.Client, pin string) *apitest.Client {
	return c.With(auth.ParentPINHeader, pin)
}

// signedInOn is a client on the device of c with that person's PIN session
// open, as the wall is after they tap their PIN.
func signedInOn(t *testing.T, ts *testServer, c *apitest.Client, personID int64) *apitest.Client {
	t.Helper()
	token, _, err := ts.Auth.OpenPinSession(t.Context(), c.DeviceID, personID)
	if err != nil {
		t.Fatal(err)
	}
	signed := c.With("X-Signed-In", "yes")
	signed.SetCookie(auth.PinCookieName, token)
	signed.PersonID = personID
	return signed
}

// pinSignIn is the parent key: POST /session/pin with parentOnly.
func pinSignIn(t *testing.T, c *apitest.Client, pin string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: pin, ParentOnly: true})
}

// clearNotice is a change anyone at the wall may make: taking a notice down.
func clearNotice(t *testing.T, c *apitest.Client) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodDelete, "/api/v1/notices?type=house.garage&subject=door", nil)
}

// whoIs is who the screen is, from GET /session.
func whoIs(t *testing.T, c *apitest.Client) wire.Session {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, "/api/v1/session", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.Session](t, resp)
}

// wantStill fails unless the screen is still who it was: the bare wall, or
// that person signed in.
func wantStill(t *testing.T, c *apitest.Client, personID int64) {
	t.Helper()
	s := whoIs(t, c)
	switch {
	case personID == 0 && (s.Kind != string(auth.KindDevice) || s.PersonID != nil):
		t.Errorf("the bare wall is now %s, person %v", s.Kind, s.PersonID)
	case personID != 0 && (s.Kind != string(auth.KindPIN) || s.PersonID == nil || *s.PersonID != personID):
		t.Errorf("person %d is no longer signed in: %s, person %v", personID, s.Kind, s.PersonID)
	}
}

// wantNoCookie fails when an answer sets or clears a cookie.
func wantNoCookie(t *testing.T, label string, resp *http.Response) {
	t.Helper()
	if set := resp.Header.Values("Set-Cookie"); len(set) > 0 {
		t.Errorf("%s: an answer to a parent PIN set a cookie: %d of them", label, len(set))
	}
}

// pinProbe is a parent-only write registered on a test's server, which keeps
// who it ran as and does what its query says: answer, refuse, fail, or wait
// until its request is canceled.
type pinProbe struct {
	mu   sync.Mutex
	seen auth.Identity
	// actFor is kit.ActFor for the person named in the query.
	actFor error
	// seenHeader is X-Parent-Pin as the handler could read it.
	seenHeader string
	// started is told when a waiting probe has begun, done when it ends.
	started, done chan struct{}
}

type probeInput struct {
	Do  string `query:"do" enum:"answer,refuse,fail,wait" default:"answer"`
	For int64  `query:"for"`
	// Seen is the header as a careless handler would read it: the probe
	// logs it and puts it in its answers, so a header that reached it
	// would be found.
	Seen string `header:"X-Parent-Pin"`
}

func registerProbe(ts *testServer) *pinProbe {
	p := &pinProbe{started: make(chan struct{}, 1), done: make(chan struct{}, 1)}
	huma.Register(ts.Server.api, kit.Op("pin-probe", http.MethodPost, "/pin-probe", "A parent-only write for a test",
		"Test", auth.CapParent, kit.Quiet("a test")),
		func(ctx context.Context, in *probeInput) (*struct{}, error) {
			p.mu.Lock()
			p.seen = auth.IdentityFrom(ctx)
			p.actFor = kit.ActFor(ctx, in.For)
			p.seenHeader = in.Seen
			p.mu.Unlock()
			kit.Log(ctx, ts.Server.log).Info("probe ran", "header", in.Seen)
			switch in.Do {
			case "refuse":
				return nil, kit.Fail(ctx, ts.Server.log, kit.Refuse("Not today."+in.Seen))
			case "fail":
				return nil, kit.Fail(ctx, ts.Server.log, errors.New("probe: it broke "+in.Seen))
			case "wait":
				p.started <- struct{}{}
				<-ctx.Done()
				err := kit.Fail(ctx, ts.Server.log, fmt.Errorf("probe: %w", ctx.Err()))
				p.done <- struct{}{}
				return nil, err
			}
			return nil, nil
		})
	return p
}

// ran is who the probe last ran as.
func (p *pinProbe) ran() (auth.Identity, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.seen, p.actFor
}

// Every parent-only write takes a parent's PIN in the header from the bare
// wall and from a kid signed in: it runs as the parent, sets no cookie, and
// the screen is who it was afterwards.
func TestParentPINOnEveryParentWrite(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, _, fi := pinPeople(t, ts)
	wall := ts.AsDevice(t)
	kid := ts.AsPerson(t, fi.ID)
	callers := []struct {
		name   string
		client *apitest.Client
	}{{"the bare wall", wall}, {"a signed-in kid", kid}}

	walked := map[string]bool{}
	for _, o := range operations(t, ts) {
		need, _ := kit.CapOf(o.op)
		if need != auth.CapParent || o.method == http.MethodGet || o.method == http.MethodHead || o.method == http.MethodOptions {
			continue
		}
		walked[o.op.OperationID] = true
		for _, caller := range callers {
			// An empty body: a 422 once past the check, which is all
			// this needs to see.
			var body any
			if o.method != http.MethodDelete {
				body = map[string]any{}
			}
			label := fmt.Sprintf("%s as %s with a parent's PIN", o.op.OperationID, caller.name)
			resp := apitest.Do(t, withPIN(caller.client, alexPIN), o.method, fill(o.path), body)
			switch got := resp.StatusCode; {
			case got == http.StatusBadRequest || got == http.StatusUnauthorized || got == http.StatusForbidden ||
				got == http.StatusLocked || got == http.StatusTooManyRequests:
				t.Errorf("%s: status %d", label, got)
			case got >= http.StatusInternalServerError:
				t.Errorf("%s: status %d", label, got)
			}
			if caller.client == wall {
				wantPadSignIn(t, label, resp)
				// The wall is bare again for the next write: a session
				// that lives on it would stop the pad signing in.
				if err := ts.DB.InTx(t.Context(), func(tx store.Tx) error {
					return ts.DB.PinSessionEndForPersonTx(t.Context(), tx, alex.ID)
				}); err != nil {
					t.Fatal(err)
				}
			} else {
				wantNoCookie(t, label, resp)
			}
		}
	}
	if len(walked) < 20 {
		t.Fatalf("walked only %d parent-only writes", len(walked))
	}

	// Neither screen changed who it is.
	wantStill(t, wall, 0)
	wantStill(t, kid, fi.ID)

	// Admin's log has each of them as Alex's, on the screen it came from.
	entries, err := ts.DB.LogEntries(t.Context(), store.LogFilter{Source: string(kit.SourceAPI), Limit: 1000, Levels: allLevels})
	if err != nil {
		t.Fatal(err)
	}
	logged := map[string]int{}
	for _, e := range entries {
		if !walked[e.Kind] {
			continue
		}
		logged[e.Kind]++
		if e.ActorPersonID == nil || *e.ActorPersonID != alex.ID || e.ActorDeviceID == nil ||
			(*e.ActorDeviceID != wall.DeviceID && *e.ActorDeviceID != kid.DeviceID) {
			t.Errorf("%s is logged as person %v on device %v, want Alex on the screen", e.Kind, e.ActorPersonID, e.ActorDeviceID)
		}
	}
	for id := range walked {
		if logged[id] != len(callers) {
			t.Errorf("%s: %d log entries, want %d", id, logged[id], len(callers))
		}
	}
}

// A right PIN makes the request the parent's in every way a module asks.
// At the bare wall it signs the parent in there (the answer carries the
// session's cookie); with someone signed in, the session the screen had is
// there for the next request.
func TestParentPINRunsOneRequestAsTheParent(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, jo, fi := pinPeople(t, ts)
	p := registerProbe(ts)
	wall := ts.AsDevice(t)

	for _, tc := range []struct {
		name string
		// screen is the client before the PIN, and who it is.
		screen func() *apitest.Client
		was    int64
		pin    string
		as     int64
	}{
		{"the bare wall", func() *apitest.Client { return wall }, 0, alexPIN, alex.ID},
		{"a kid signed in", func() *apitest.Client { return signedInOn(t, ts, wall, fi.ID) }, fi.ID, alexPIN, alex.ID},
		// The header wins over a parent's session, and is still checked.
		{"another parent signed in", func() *apitest.Client { return signedInOn(t, ts, wall, jo.ID) }, jo.ID, alexPIN, alex.ID},
		{"the same parent signed in", func() *apitest.Client { return signedInOn(t, ts, wall, jo.ID) }, jo.ID, joPIN, jo.ID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Not parallel: the cases take turns on one screen, as a wall does.
			screen := tc.screen()
			pinned := withPIN(screen, tc.pin)
			resp := apitest.Do(t, pinned, http.MethodPost, "/api/v1/pin-probe?for="+itoa(fi.ID), nil)
			apitest.WantStatus(t, resp, http.StatusNoContent)
			signsIn := tc.was == 0
			cookie := setCookie(resp, auth.PinCookieName)
			if !signsIn {
				wantNoCookie(t, tc.name, resp)
			} else if cookie == nil {
				t.Fatalf("%s: the pad did not sign the parent in", tc.name)
			}
			id, actFor := p.ran()
			if id.Principal != (auth.Principal{Kind: auth.KindPIN, DeviceID: wall.DeviceID, PersonID: tc.as, Role: auth.RoleParent}) {
				t.Errorf("ran as %+v", id.Principal)
			}
			if (id.PinSession != nil) != signsIn || id.Device == nil || id.Device.ID != wall.DeviceID {
				t.Errorf("ran with session %v on device %v", id.PinSession, id.Device)
			}
			if actFor != nil {
				t.Errorf("kit.ActFor for a kid: %v", actFor)
			}
			if signsIn {
				// The cookie it set carries the parent from here.
				signed := screen.With("X-Signed-In", "pad")
				signed.SetCookie(auth.PinCookieName, cookie.Value)
				wantStill(t, signed, tc.as)
			}
			wantStill(t, screen, tc.was)

			// A wrong PIN is refused even with a parent's session under it.
			resp = apitest.Do(t, withPIN(screen, wrongPIN), http.MethodPost, "/api/v1/pin-probe", nil)
			if got := apitest.WantProblem(t, resp, http.StatusUnauthorized); got != "Wrong PIN. 4 tries left." {
				t.Errorf("a wrong PIN: %q", got)
			}
			wantNoCookie(t, tc.name+", wrong", resp)
			wantStill(t, screen, tc.was)
			// A right one after it clears the count, as at sign-in.
			apitest.WantStatus(t, apitest.Do(t, withPIN(screen, tc.pin), http.MethodPost, "/api/v1/pin-probe", nil),
				http.StatusNoContent)
		})
	}

	// Admin's log says how the parent was known.
	entries, err := ts.DB.LogEntries(t.Context(), store.LogFilter{Kind: "pin-probe", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	said := 0
	for _, e := range entries {
		for _, f := range e.Facts {
			if f.Label == "signed in" && f.Value == "a parent PIN for this request" {
				said++
			}
		}
	}
	if said != 8 {
		t.Errorf("%d of %d entries say a parent PIN was used, want 8", said, len(entries))
	}
}

// A wrong PIN in the header and a wrong PIN at sign-in are one count on the
// screen, with one lock, and a right PIN that is not a parent's is counted
// the same way in both.
func TestParentPINCountsWithSignIn(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, _, _ := pinPeople(t, ts)
	p := registerProbe(ts)
	wall := ts.AsDevice(t)
	write := func(pin string) *http.Response {
		t.Helper()
		return apitest.Do(t, withPIN(wall, pin), http.MethodPost, "/api/v1/pin-probe", nil)
	}

	for _, step := range []struct {
		name   string
		try    func() *http.Response
		status int
		detail string
	}{
		{"a wrong PIN on a write", func() *http.Response { return write(wrongPIN) }, 401, "Wrong PIN. 4 tries left."},
		{"another on a write", func() *http.Response { return write(wrongPIN) }, 401, "Wrong PIN. 3 tries left."},
		{"one at sign-in", func() *http.Response { return pinSignIn(t, wall, wrongPIN) }, 401, "Wrong PIN. 2 tries left."},
		{"a kid's PIN on a write", func() *http.Response { return write(fiPIN) }, 403, "That is not a parent's PIN."},
		{"a kid's PIN at sign-in", func() *http.Response { return pinSignIn(t, wall, fiPIN) }, 403, "That is not a parent's PIN."},
		{"a wrong PIN on a write after them", func() *http.Response { return write(wrongPIN) }, 401, "Wrong PIN. 1 try left."},
		{"the fifth, at sign-in", func() *http.Response { return pinSignIn(t, wall, wrongPIN) }, 401, "Too many wrong PINs. Try again after 10:20 AM."},
		{"the right PIN on a write", func() *http.Response { return write(alexPIN) }, 429, "Too many wrong PINs. Try again after 10:20 AM."},
		{"the right PIN at sign-in", func() *http.Response { return pinSignIn(t, wall, alexPIN) }, 429, "Too many wrong PINs. Try again after 10:20 AM."},
	} {
		resp := step.try()
		if got := apitest.WantProblem(t, resp, step.status); got != step.detail {
			t.Errorf("%s: %q, want %q", step.name, got, step.detail)
		}
		if step.status == http.StatusTooManyRequests && resp.Header.Get("Retry-After") != "900" {
			t.Errorf("%s: Retry-After %q", step.name, resp.Header.Get("Retry-After"))
		}
	}
	// The lock is on PINs, not on the screen: a change without one still
	// goes through.
	apitest.WantStatus(t, clearNotice(t, wall), http.StatusNoContent)

	// When the lock runs out, the right PIN works again, and only once a
	// wrong one is tried does it lock again.
	ts.Clock.Advance(auth.PinShortWindow)
	apitest.WantStatus(t, write(alexPIN), http.StatusNoContent)
	if id, _ := p.ran(); id.Principal.PersonID != alex.ID {
		t.Errorf("after the lock: ran as %+v", id.Principal)
	}
	wantStill(t, wall, 0)
}

// The header is refused before anything about the PIN is looked at where no
// PIN is read, and ignored where there is no screen to count it against.
func TestParentPINWhereItIsNotTaken(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	pinPeople(t, ts)
	wall := ts.AsDevice(t)
	notice := wire.NoticeInput{Type: "house.garage", Kind: "standing", Level: "attention", Title: "The garage is open"}

	for _, tc := range []struct {
		name   string
		client *apitest.Client
		method string
		path   string
		body   any
		pin    string
		status int
		detail string
	}{
		{"a read", wall, http.MethodGet, "/api/v1/people", nil, alexPIN, 400, "A parent PIN only goes with a change."},
		{"a read with a wrong PIN", wall, http.MethodGet, "/api/v1/people", nil, wrongPIN, 400, "A parent PIN only goes with a change."},
		{"a parent-only read", wall, http.MethodGet, "/api/v1/devices", nil, alexPIN, 400, "A parent PIN only goes with a change."},
		{"signing in", wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: wrongPIN}, alexPIN, 400, "This does not take a parent PIN."},
		{"signing out", wall, http.MethodDelete, "/api/v1/session/pin", nil, wrongPIN, 400, "This does not take a parent PIN."},
		{"a face", wall, http.MethodPost, "/api/v1/session/face", wire.StartFaceSession{PersonID: 1}, alexPIN, 400, "This does not take a parent PIN."},
		{"enrolling", wall, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: "x"}, alexPIN, 400, "This does not take a parent PIN."},
		{"the setup code", ts.Anonymous(), http.MethodPost, "/api/v1/session/setup/check", map[string]string{"setupCode": "AAAA-AAAA-AAAA"}, wrongPIN, 400, "This does not take a parent PIN."},
		{"claiming a screen", ts.Anonymous(), http.MethodPost, "/api/v1/session/claim", nil, wrongPIN, 400, "This does not take a parent PIN."},
		{"letters", wall, http.MethodPost, "/api/v1/notices", notice, "12ab", 400, "A PIN is digits."},
		{"longer than any guess", wall, http.MethodPost, "/api/v1/notices", notice, strings.Repeat("1", 65), 400, "A PIN is digits."},
		{"empty", wall, http.MethodPost, "/api/v1/notices", notice, "", 400, "A PIN is digits."},
		{"a screen not set up", ts.Anonymous(), http.MethodPost, "/api/v1/notices", notice, alexPIN, 401, "This screen is not set up."},
		{"a read-only token", ts.AsService(t, auth.ScopeRead), http.MethodPost, "/api/v1/notices", notice, alexPIN, 403, "This token can only read."},
	} {
		// Not parallel: every case is on one screen, whose count is checked
		// after them.
		resp := apitest.Do(t, withPIN(tc.client, tc.pin), tc.method, tc.path, tc.body)
		if got := apitest.WantProblem(t, resp, tc.status); got != tc.detail {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.detail)
		}
		wantNoCookie(t, tc.name, resp)
	}

	// Two lines of it are one too many.
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, ts.URL+"/api/v1/notices",
		strings.NewReader(mustJSON(t, notice)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	wall.Sign(req)
	req.Header.Add(auth.ParentPINHeader, alexPIN)
	req.Header.Add(auth.ParentPINHeader, alexPIN)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	if got := apitest.WantProblem(t, resp, http.StatusBadRequest); got != "Send one parent PIN." {
		t.Errorf("two lines: %q", got)
	}

	// An admin token is a parent already; a PIN beside it is not read.
	apitest.WantStatus(t, apitest.Do(t, withPIN(ts.AsService(t, auth.ScopeAdmin), wrongPIN), http.MethodPost,
		"/api/v1/notices", notice), http.StatusOK)

	// None of it was a guess.
	if got := apitest.WantProblem(t, pinSignIn(t, wall, wrongPIN), http.StatusUnauthorized); got != "Wrong PIN. 4 tries left." {
		t.Errorf("after the refusals: %q", got)
	}
}

// A locked screen takes a write that carries a right parent's PIN, from the
// bare wall and from a kid, and stays locked.
func TestParentPINOnALockedScreen(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, _, fi := pinPeople(t, ts)
	wall := ts.AsDevice(t)
	apitest.WantStatus(t, apitest.Do(t, signedInOn(t, ts, wall, alex.ID), http.MethodPut, "/api/v1/session/lock",
		wire.ScreenLock{IsLocked: true}), http.StatusOK)
	kid := signedInOn(t, ts, wall, fi.ID)

	for _, tc := range []struct {
		name   string
		client *apitest.Client
		was    int64
	}{{"the bare wall", wall, 0}, {"a kid", kid, fi.ID}} {
		apitest.WantStatus(t, clearNotice(t, tc.client), http.StatusLocked)
		resp := clearNotice(t, withPIN(tc.client, alexPIN))
		apitest.WantStatus(t, resp, http.StatusNoContent)
		wantNoCookie(t, tc.name, resp)
		// A wrong PIN is a wrong PIN, not a 423.
		if got := apitest.WantProblem(t, clearNotice(t, withPIN(tc.client, wrongPIN)), http.StatusUnauthorized); !strings.HasPrefix(got, "Wrong PIN.") {
			t.Errorf("%s, a wrong PIN on a locked screen: %q", tc.name, got)
		}
		apitest.WantStatus(t, clearNotice(t, withPIN(tc.client, alexPIN)), http.StatusNoContent)
		// Still locked, still who it was.
		apitest.WantStatus(t, clearNotice(t, tc.client), http.StatusLocked)
		if !whoIs(t, tc.client).IsLocked {
			t.Errorf("%s: the screen is no longer locked", tc.name)
		}
		wantStill(t, tc.client, tc.was)
	}
}

// The PIN in the header is never written anywhere: not in the server's log,
// Admin's log, an answer or a notice, whatever happens to the request.
func TestParentPINIsNeverLogged(t *testing.T) {
	t.Parallel()
	w := newSetupWorld(t)
	alex, _, _ := pinPeople(t, w.testServer)
	p := registerProbe(w.testServer)
	wall := w.AsDevice(t)

	var answers strings.Builder
	record := func(resp *http.Response) {
		var b strings.Builder
		_, _ = fmt.Fprint(&b, resp.Header)
		buf := make([]byte, 4096)
		for {
			n, err := resp.Body.Read(buf)
			b.Write(buf[:n])
			if err != nil {
				break
			}
		}
		answers.WriteString(b.String())
	}
	probeWith := func(pin, do string) *http.Response {
		t.Helper()
		return apitest.Do(t, withPIN(wall, pin), http.MethodPost, "/api/v1/pin-probe?do="+do, nil)
	}

	// Through: success, a refusal, a handler's failure, a read, a wrong PIN.
	for _, tc := range []struct {
		name   string
		resp   func() *http.Response
		status int
	}{
		{"success", func() *http.Response { return probeWith(alexPIN, "answer") }, http.StatusNoContent},
		{"a refusal", func() *http.Response { return probeWith(alexPIN, "refuse") }, http.StatusConflict},
		{"a failure", func() *http.Response { return probeWith(alexPIN, "fail") }, http.StatusInternalServerError},
		{"a read", func() *http.Response {
			return apitest.Do(t, withPIN(wall, alexPIN), http.MethodGet, "/api/v1/people", nil)
		}, http.StatusBadRequest},
		{"a wrong PIN", func() *http.Response { return probeWith(wrongPIN, "answer") }, http.StatusUnauthorized},
	} {
		resp := tc.resp()
		if resp.StatusCode != tc.status {
			t.Errorf("%s: status %d, want %d", tc.name, resp.StatusCode, tc.status)
		}
		record(resp)
	}

	// A request canceled while its handler runs.
	ctx, cancel := context.WithCancel(t.Context())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.URL+"/api/v1/pin-probe?do=wait", nil)
	if err != nil {
		t.Fatal(err)
	}
	withPIN(wall, alexPIN).Sign(req)
	gone := make(chan error, 1)
	go func() {
		resp, err := http.DefaultClient.Do(req)
		if resp != nil {
			_ = resp.Body.Close()
		}
		gone <- err
	}()
	<-p.started
	cancel()
	<-gone
	<-p.done
	// The record is written as the handler's answer is, just after it
	// returns. This waits on the clock, the one place this test does.
	deadline := time.Now().Add(5 * time.Second)
	for {
		// success, the refusal, the failure, the wrong PIN, and this one.
		entries, err := w.DB.LogEntries(t.Context(), store.LogFilter{Kind: "pin-probe", Limit: 50})
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) >= 5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the canceled request was never logged: %d entries\n%s", len(entries), w.logs.String())
		}
		time.Sleep(20 * time.Millisecond)
	}

	// The canceled request had the right PIN, which cleared the count: five
	// wrong lock the screen, and then the right one is a 429.
	for range 5 {
		record(probeWith(wrongPIN, "answer"))
	}
	locked := probeWith(alexPIN, "answer")
	apitest.WantStatus(t, locked, http.StatusTooManyRequests)
	record(locked)

	notices, err := w.DB.NoticeList(t.Context(), store.ParentReader)
	if err != nil {
		t.Fatal(err)
	}
	noticeText, err := json.Marshal(notices)
	if err != nil {
		t.Fatal(err)
	}
	adminLog := logged(t, w.testServer)
	if !strings.Contains(adminLog, "pin-probe") {
		t.Fatal("Admin's log has no probe in it, so this test proves nothing")
	}
	if w.logs.Len() == 0 {
		t.Fatal("the server logged nothing, so this test proves nothing")
	}
	if id, _ := p.ran(); id.Principal.PersonID != alex.ID {
		t.Fatalf("the probe never ran as Alex: %+v", id.Principal)
	}
	p.mu.Lock()
	if p.seenHeader != "" {
		t.Errorf("a handler could read the header")
	}
	p.mu.Unlock()
	for _, where := range []struct{ name, text string }{
		{"the server's log", w.logs.String()},
		{"Admin's log", adminLog},
		{"the answers", answers.String()},
		{"the notices", string(noticeText)},
	} {
		for _, pin := range []string{alexPIN, wrongPIN} {
			if apitest.HoldsValue(where.text, pin) {
				t.Errorf("%s holds a PIN from the header", where.name)
			}
		}
		if strings.Contains(strings.ToLower(where.text), strings.ToLower(auth.ParentPINHeader)) {
			t.Errorf("%s names the header, and so holds it", where.name)
		}
	}
}

// The value taken off a request never prints, whatever prints it.
func TestParentPINValueNeverPrints(t *testing.T) {
	t.Parallel()
	pin := parentPIN{pin: alexPIN, lines: 1}
	for _, text := range []string{
		fmt.Sprint(pin), fmt.Sprintf("%v %+v %#v %s %q %d", pin, pin, pin, pin, pin, pin),
		fmt.Sprint(context.WithValue(context.Background(), parentPINKey{}, pin)), pin.LogValue().String(),
	} {
		if strings.Contains(text, alexPIN) {
			t.Errorf("printed: %s", text)
		}
	}
}

// Where a refusal says parent_needed, the same write with a right parent's
// PIN runs as the parent and is not refused: the capability check, and a
// module's own check for a parent (arranging a board).
func TestParentPINAnswersParentNeeded(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, _, fi := pinPeople(t, ts)
	wall := ts.AsDevice(t)
	kid := ts.AsPerson(t, fi.ID)
	board := wire.BoardInput{Items: []wire.BoardItem{{ID: "chores.mine", Widget: "chores.mine", Size: "2x2"}}}
	lock := wire.ScreenLock{IsLocked: false}

	for _, tc := range []struct {
		name   string
		client *apitest.Client
		was    int64
		method string
		path   string
		body   any
	}{
		{"the bare wall, a parent-only route", wall, 0, http.MethodPut, "/api/v1/session/lock", lock},
		{"a kid, a parent-only route", kid, fi.ID, http.MethodPut, "/api/v1/session/lock", lock},
		{"a kid arranging the main board", kid, fi.ID, http.MethodPut, "/api/v1/boards/today", board},
	} {
		resp := apitest.Do(t, tc.client, tc.method, tc.path, tc.body)
		apitest.WantStatus(t, resp, http.StatusForbidden)
		problem := apitest.Decode[struct {
			Type string `json:"type"`
		}](t, resp)
		if problem.Type != kit.ParentNeeded {
			t.Fatalf("%s without a PIN: type %q, want %q", tc.name, problem.Type, kit.ParentNeeded)
		}
		resp = apitest.Do(t, withPIN(tc.client, alexPIN), tc.method, tc.path, tc.body)
		apitest.WantStatus(t, resp, http.StatusOK)
		// The bare wall's pad signs the parent in; a kid's covers the write.
		if tc.was != 0 {
			wantNoCookie(t, tc.name, resp)
		} else if setCookie(resp, auth.PinCookieName) == nil {
			t.Errorf("%s: the pad did not sign the parent in", tc.name)
		}
		wantStill(t, tc.client, tc.was)
	}
}

// A request that carries a PIN touches no session, whatever the PIN: a kid
// cannot keep their own session alive past its idle time with guesses, and
// the bare wall's device row is as an ordinary request leaves it.
func TestParentPINTouchesNoSession(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		// pins are sent one after the other, each on its own write.
		pins []string
	}{
		{"a right PIN", []string{alexPIN}},
		{"a wrong PIN", []string{wrongPIN}},
		{"a locked out try", []string{wrongPIN, wrongPIN, wrongPIN, wrongPIN, wrongPIN, wrongPIN}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			_, _, fi := pinPeople(t, ts)
			registerProbe(ts)
			wall := ts.AsDevice(t)
			token, sess, err := ts.Auth.OpenPinSession(t.Context(), wall.DeviceID, fi.ID)
			if err != nil {
				t.Fatal(err)
			}
			kid := wall.With("X-Signed-In", "yes")
			kid.SetCookie(auth.PinCookieName, token)

			// Past the touch interval, so an ordinary write would move both.
			ts.Clock.Advance(time.Minute)
			for _, pin := range tc.pins {
				resp := apitest.Do(t, withPIN(kid, pin), http.MethodPost, "/api/v1/pin-probe", nil)
				_ = resp.Body.Close()
			}
			after, err := ts.DB.PinSessionByTokenHash(t.Context(), auth.HashToken(token))
			if err != nil {
				t.Fatal(err)
			}
			if !after.LastSeenAt.Equal(sess.LastSeenAt) || !after.ExpiresAt.Equal(sess.ExpiresAt) || after.EndedAt != nil {
				t.Errorf("the kid's session moved: last seen %v to %v, expires %v to %v, ended %v",
					sess.LastSeenAt, after.LastSeenAt, sess.ExpiresAt, after.ExpiresAt, after.EndedAt)
			}

			// The bare wall's device row is as the ordinary path leaves it:
			// the same as a twin that only asked who it is.
			bare, twin := ts.AsDevice(t), ts.AsDevice(t)
			ts.Clock.Advance(time.Minute)
			for _, pin := range tc.pins {
				resp := apitest.Do(t, withPIN(bare, pin), http.MethodPost, "/api/v1/pin-probe", nil)
				_ = resp.Body.Close()
			}
			_ = whoIs(t, twin)
			got, err := ts.DB.DeviceGet(t.Context(), bare.DeviceID)
			if err != nil {
				t.Fatal(err)
			}
			want, err := ts.DB.DeviceGet(t.Context(), twin.DeviceID)
			if err != nil {
				t.Fatal(err)
			}
			if got.LastSeenAt == nil || want.LastSeenAt == nil || !got.LastSeenAt.Equal(*want.LastSeenAt) {
				t.Errorf("the bare wall's device last seen %v, an ordinary request leaves %v", got.LastSeenAt, want.LastSeenAt)
			}
		})
	}
}
