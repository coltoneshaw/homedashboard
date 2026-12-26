package httpapi

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// unknownPath is a path under the API that has never existed.
const unknownPath = "/api/v1/nothing-was-ever-here"

// raw is an answer as the screen gets it: the status, every header and the
// body. The time and the request's own id are left out, since no two answers
// share them.
func raw(t *testing.T, c *apitest.Client, method, path string, body any) string {
	t.Helper()
	resp := apitest.Do(t, c, method, path, body)
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	resp.Header.Del("Date")
	resp.Header.Del("X-Request-Id")
	var out strings.Builder
	fmt.Fprintf(&out, "%d\n", resp.StatusCode)
	for _, k := range slices.Sorted(maps.Keys(resp.Header)) {
		fmt.Fprintf(&out, "%s: %q\n", k, resp.Header[k])
	}
	out.Write(b)
	return out.String()
}

var pathParam = regexp.MustCompile(`\{[^}]*\}`)

// apiCalls is every method and path the server registered under the API, with
// 1 for each parameter: the operations, the stream and the document.
func apiCalls(t *testing.T, ts *testServer) [][2]string {
	t.Helper()
	var out [][2]string
	for _, p := range ts.Server.mux.patterns {
		method, path, ok := strings.Cut(p, " ")
		if ok && underAPI(path) {
			out = append(out, [2]string{method, pathParam.ReplaceAllString(path, "1")})
		}
	}
	if len(out) < 100 {
		t.Fatalf("walked only %d routes; the mux is not being read", len(out))
	}
	return out
}

// TestAnAwayWallIsToldNothingIsThere sends an away wall every method against
// every route there is. What is not on the list is, to the byte, a path that
// never existed.
func TestAnAwayWallIsToldNothingIsThere(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	w.set(t, true, w.alex.ID)
	methods := []string{
		http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodOptions,
	}
	want := map[string]string{}
	for _, m := range methods {
		want[m] = raw(t, w.phone, m, unknownPath, nil)
		if !strings.HasPrefix(want[m], "404\n") {
			t.Fatalf("%s on an unknown path: %s", m, want[m])
		}
		if got := raw(t, w.wall, m, unknownPath, nil); got != want[m] {
			t.Errorf("%s on an unknown path differs at an away wall:\n%s\nwant:\n%s", m, got, want[m])
		}
	}
	paths := map[string]bool{"/api/v1": true, "/api/v1/": true}
	for _, c := range apiCalls(t, w.ts) {
		paths[c[1]] = true
	}
	for path := range paths {
		for _, m := range methods {
			if awayAllows(m, path) {
				continue
			}
			if got := raw(t, w.wall, m, path, nil); got != want[m] {
				t.Errorf("%s %s at an away wall:\n%s\nwant:\n%s", m, path, got, want[m])
			}
		}
	}
}

// TestAwayRoutesAreRoutes: a route that was renamed must not leave a dead
// line on the list.
func TestAwayRoutesAreRoutes(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	for _, a := range awayRoutes {
		if !slices.Contains(ts.Server.mux.patterns, a.method+" "+APIPrefix+a.path) {
			t.Errorf("%s %s is on the away list and is not a route", a.method, a.path)
		}
	}
	for _, tc := range []struct {
		method, path string
		want         bool
	}{
		{"GET", "/api/v1/session", true},
		{"GET", "/api/v1/session/", false},
		{"HEAD", "/api/v1/session", false},
		{"POST", "/api/v1/session/pin", false},
		{"DELETE", "/api/v1/notices/12", true},
		{"DELETE", "/api/v1/notices/", false},
		{"DELETE", "/api/v1/notices/12/more", false},
		{"DELETE", "/api/v1/notices", false},
		{"GET", "/api/v1/notices/12", false},
		{"GET", "/session", false},
	} {
		if got := awayAllows(tc.method, tc.path); got != tc.want {
			t.Errorf("%s %s allowed: %v, want %v", tc.method, tc.path, got, tc.want)
		}
	}
}

// TestNothingOfTheHouseholdsIsOutsideTheAPI: the gate lets every path that is
// not under the API through, so only these may be there.
func TestNothingOfTheHouseholdsIsOutsideTheAPI(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	for _, p := range ts.Server.mux.patterns {
		_, path, ok := strings.Cut(p, " ")
		if !ok {
			path = p
		}
		if !underAPI(path) && p != "GET /healthz" && p != "/" {
			t.Errorf("%q is served outside the API, where an away wall can read it", p)
		}
	}
}

// TestHomeTheGateChangesNothing: every route still reaches its own handler or
// its own refusal, never the 404 of a path that is not there.
func TestHomeTheGateChangesNothing(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	for _, c := range apiCalls(t, w.ts) {
		if c[0] == http.MethodGet && c[1] == eventsPath {
			continue // held open; the stream's own tests read it
		}
		if got := raw(t, w.wall, c[0], c[1], nil); strings.Contains(got, nothingHereDetail) {
			t.Errorf("%s %s at a wall at home is not there", c[0], c[1])
		}
	}
}

// TestWhoTheGateHidesFrom: the walls, however they are signed in, and nobody
// else.
func TestWhoTheGateHidesFrom(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	w.set(t, true, w.alex.ID)
	revoked := w.ts.AsDevice(t)
	if err := store.ExecOne(t.Context(), w.ts.DB, "revoke",
		`UPDATE devices SET revoked_at = now() WHERE id = $1`, revoked.DeviceID); err != nil {
		t.Fatal(err)
	}
	proxied := w.household()
	for name, value := range cookiesOf(w.wall) {
		proxied.SetCookie(name, value)
	}
	unknown := w.ts.Anonymous()
	unknown.SetCookie("hd_device", "no-such-device")
	for _, tc := range []struct {
		name string
		c    *apitest.Client
		want int
	}{
		{"a bare wall", w.wall, http.StatusNotFound},
		{"a parent signed in at a wall", signedInOn(t, w.ts, w.other, w.jo.ID), http.StatusNotFound},
		{"a wall behind the household sign-in", proxied, http.StatusNotFound},
		{"a parent's PIN in the header", withPIN(w.wall, alexPIN), http.StatusNotFound},
		{"a phone", w.phone, http.StatusOK},
		{"a parent signed in on a phone", signedInOn(t, w.ts, w.phone, w.jo.ID), http.StatusOK},
		{"the household sign-in without a wall", w.household(), http.StatusOK},
		{"a read token", w.ts.AsService(t, "read"), http.StatusOK},
		{"a revoked wall", revoked, http.StatusUnauthorized},
		{"a cookie nobody was given", unknown, http.StatusUnauthorized},
	} {
		if got := apitest.Do(t, tc.c, http.MethodGet, "/api/v1/people", nil).StatusCode; got != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, got, tc.want)
		}
	}
	// Off again, and the same wall reads.
	w.set(t, false, w.alex.ID)
	apitest.WantStatus(t, apitest.Do(t, w.wall, http.MethodGet, "/api/v1/people", nil), http.StatusOK)
}

// cookiesOf is the cookies a client sends.
func cookiesOf(c *apitest.Client) map[string]string {
	req := &http.Request{Header: http.Header{}}
	c.Sign(req)
	out := map[string]string{}
	for _, k := range req.Cookies() {
		out[k.Name] = k.Value
	}
	return out
}

// TestAHiddenRouteTakesNoGuess: a PIN sent to what is hidden is not tried, so
// the answer cannot be told from a path that is not there by its count.
func TestAHiddenRouteTakesNoGuess(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	w.set(t, true, w.alex.ID)
	for _, path := range []string{"/api/v1/goals", "/api/v1/session/pin", unknownPath} {
		for _, pin := range []string{wrongPIN, fiPIN, alexPIN} {
			apitest.WantStatus(t, apitest.Do(t, withPIN(w.wall, pin), http.MethodPost, path, map[string]any{"pin": pin}), http.StatusNotFound)
		}
	}
	if n := countWhere(t, w.ts, `SELECT count(*)::int FROM pin_misses`); n != 0 {
		t.Fatalf("%d wrong guesses counted, want none", n)
	}
}

// awaySessionKeys is all an away wall is told of its session. It is written
// out, not read off the struct, so a field added there fails here.
var awaySessionKeys = []string{
	"authenticated", "away", "canAdmin", "colorScheme", "deviceId", "deviceKind", "idleSeconds",
	"isLocked", "kind", "layoutMode", "pinIdleSeconds", "serverTime", "timezone", "version",
}

// TestTheSessionOfAnAwayWall is cut down to what the clock needs, whoever is
// signed in, and whole again when the household is home.
func TestTheSessionOfAnAwayWall(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	proxied := w.household()
	for name, value := range cookiesOf(w.wall) {
		proxied.SetCookie(name, value)
	}
	parent := signedInOn(t, w.ts, w.other, w.jo.ID)
	// The row alone, so Jo's PIN session is still open when the wall asks.
	if err := store.ExecOne(t.Context(), w.ts.DB, "away",
		`UPDATE household_settings SET away_at = now(), away_by_id = $1 WHERE id = 1`, w.alex.ID); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		c    *apitest.Client
	}{
		{"a bare wall", w.wall},
		{"a parent signed in at a wall", parent},
		{"a wall behind the household sign-in", proxied},
	} {
		body := apitest.Decode[map[string]any](t, apitest.Do(t, tc.c, http.MethodGet, "/api/v1/session", nil))
		if got := slices.Sorted(maps.Keys(body)); !slices.Equal(got, awaySessionKeys) {
			t.Errorf("%s is sent %v\nwant %v", tc.name, got, awaySessionKeys)
		}
		if body["away"] != true || body["canAdmin"] != false || body["kind"] != "device" || body["deviceKind"] != "wall" {
			t.Errorf("%s is sent %v", tc.name, body)
		}
	}
	if got := apitest.Decode[map[string]any](t, apitest.Do(t, w.phone, http.MethodGet, "/api/v1/session", nil)); got["publicUrl"] == nil {
		t.Errorf("a phone's session is cut down: %v", got)
	}
	away := apitest.Decode[wire.Away](t, apitest.Do(t, proxied, http.MethodGet, awayPath, nil))
	if !away.Away || away.Since != nil || away.By != nil {
		t.Errorf("a wall behind the household sign-in is told %+v", away)
	}
}

// awayNotices puts up one of each kind of notice and returns them by name.
func awayNotices(t *testing.T, w *awayWorld) map[string]store.Notice {
	t.Helper()
	out := map[string]store.Notice{}
	for _, n := range []struct {
		name, level string
		opts        []kit.RaiseOption
	}{
		{"urgent", "urgent", nil},
		{"plain", "attention", nil},
		{"parents", "urgent", []kit.RaiseOption{kit.ForParents()}},
		{"person", "urgent", []kit.RaiseOption{kit.For(w.jo.ID)}},
	} {
		raised, err := kit.Raise(t.Context(), w.ts.Server.home, store.NoticeParams{
			Type: noticeType, Subject: n.name, Kind: "event", Title: "About " + n.name, Detail: "More about it", Level: n.level,
		}, n.opts...)
		if err != nil {
			t.Fatal(err)
		}
		out[n.name] = raised
	}
	return out
}

var pinCookie = regexp.MustCompile(`Set-Cookie: \["hd_pin=.*\n`)

func noticePath(n store.Notice) string { return fmt.Sprintf("/api/v1/notices/%d", n.ID) }

// TestTheNoticesOfAnAwayWall: the urgent one for everyone, and of it five
// fields; the rest neither shows nor says it is there, to a parent either.
func TestTheNoticesOfAnAwayWall(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	all := awayNotices(t, w)
	w.set(t, true, w.alex.ID)
	for _, c := range []*apitest.Client{w.wall, signedInOn(t, w.ts, w.other, w.jo.ID)} {
		got := apitest.Decode[map[string][]map[string]any](t, apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil))
		if len(got) != 1 || len(got["notices"]) != 1 {
			t.Fatalf("an away wall is sent %v", got)
		}
		n := got["notices"][0]
		if keys := slices.Sorted(maps.Keys(n)); !slices.Equal(keys, []string{"createdAt", "id", "kind", "level", "title"}) {
			t.Errorf("a notice carries %v", keys)
		}
		if n["title"] != "About urgent" {
			t.Errorf("an away wall is sent %v", n)
		}
	}
	want := raw(t, w.phone, http.MethodDelete, unknownPath, nil)
	parent := signedInOn(t, w.ts, w.other, w.jo.ID)
	for _, name := range []string{"plain", "parents", "person"} {
		for who, c := range map[string]*apitest.Client{
			"a bare wall": w.wall, "a signed-in parent": parent,
		} {
			if got := raw(t, c, http.MethodDelete, noticePath(all[name]), nil); got != want {
				t.Errorf("%s taking down the %s notice:\n%s\nwant:\n%s", who, name, got, want)
			}
		}
		// The first right PIN at an unlocked wall brings its session's cookie,
		// before any notice is looked for, so the cookie is left out.
		withJo := func(path string) string {
			return pinCookie.ReplaceAllString(raw(t, withPIN(w.wall, joPIN), http.MethodDelete, path, nil), "")
		}
		if got, never := withJo(noticePath(all[name])), withJo("/api/v1/notices/999999"); got != never || got != want {
			t.Errorf("a parent's PIN taking down the %s notice:\n%s\nwant:\n%s", name, got, never)
		}
		if n := countWhere(t, w.ts, `SELECT count(*)::int FROM notices WHERE id = $1 AND cleared_at IS NULL`, all[name].ID); n != 1 {
			t.Errorf("the %s notice was taken down at an away wall", name)
		}
	}
	if resp := apitest.Do(t, parent, http.MethodDelete, noticePath(all["urgent"]), nil); resp.StatusCode >= 300 {
		t.Fatalf("a parent taking down the urgent notice: %d", resp.StatusCode)
	}
	if got := apitest.Decode[wire.NoticeList](t, apitest.Do(t, w.wall, http.MethodGet, "/api/v1/notices", nil)); len(got.Notices) != 0 {
		t.Errorf("still up: %+v", got.Notices)
	}
}

// TestALockedAwayWall: a kid-locked wall cannot sign in while away, so the
// app sends the write again with the parent's PIN in the header, and that is
// enough by itself.
func TestALockedAwayWall(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		pin           string
		away, notice  int
		guessesByEach int
	}{
		{"no PIN", "", http.StatusForbidden, http.StatusLocked, 0},
		{"a parent's PIN", alexPIN, http.StatusOK, http.StatusNoContent, 0},
		{"a kid's PIN", fiPIN, http.StatusForbidden, http.StatusForbidden, 0},
		{"nobody's PIN", wrongPIN, http.StatusUnauthorized, http.StatusUnauthorized, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newAwayWorld(t)
			urgent := awayNotices(t, w)["urgent"]
			w.set(t, true, w.alex.ID)
			w.lock(t, w.wall)
			c := w.wall
			if tc.pin != "" {
				c = withPIN(c, tc.pin)
			}
			for i, step := range []struct {
				do   func() *http.Response
				want int
			}{
				{func() *http.Response { return apitest.Do(t, c, http.MethodDelete, noticePath(urgent), nil) }, tc.notice},
				{func() *http.Response { return putAway(t, c, false) }, tc.away},
			} {
				apitest.WantStatus(t, step.do(), step.want)
				if got := countWhere(t, w.ts, `SELECT count(*)::int FROM pin_misses`); got != tc.guessesByEach*(i+1) {
					t.Errorf("step %d: %d wrong guesses counted, want %d", i, got, tc.guessesByEach*(i+1))
				}
			}
			if got := w.state(t).On(); got != (tc.away != http.StatusOK) {
				t.Errorf("away is %v after", got)
			}
			if got := w.open(t, w.wall); got != 0 {
				t.Errorf("%d PIN sessions were opened on the wall", got)
			}
		})
	}
}

// TestTheGateShowsNothingWhenItCannotTell: a wall gets an error, not the
// household, when whether it is away cannot be read.
func TestTheGateShowsNothingWhenItCannotTell(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	if err := store.Exec(t.Context(), w.ts.DB, "break", `ALTER TABLE household_settings RENAME COLUMN away_at TO gone`); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/v1/people", "/api/v1/session", unknownPath} {
		resp := apitest.Do(t, w.wall, http.MethodGet, path, nil)
		if detail := apitest.WantProblem(t, resp, http.StatusInternalServerError); detail != "internal error" {
			t.Errorf("%s says %q", path, detail)
		}
	}
}
