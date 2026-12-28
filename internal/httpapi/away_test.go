package httpapi

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const awayPath = "/api/v1/away"

// awayWorld is a home with two walls and a phone, and PINs for Alex and Jo
// (parents) and Fi (a kid).
type awayWorld struct {
	ts          *testServer
	wall, other *apitest.Client
	phone       *apitest.Client
	alex, jo    store.Person
	fi          store.Person
}

func newAwayWorld(t *testing.T) *awayWorld {
	t.Helper()
	ts := startTestServer(t, []apitest.Option{apitest.WithHousehold()})
	w := &awayWorld{ts: ts, wall: ts.AsDevice(t), other: ts.AsDevice(t), phone: ts.AsDevice(t)}
	w.alex, w.jo, w.fi = pinPeople(t, ts)
	if err := store.ExecOne(t.Context(), ts.DB, "make it a phone",
		`UPDATE devices SET kind = 'browser' WHERE id = $1`, w.phone.DeviceID); err != nil {
		t.Fatal(err)
	}
	return w
}

// household is a parent the household sign-in names, linked to nobody.
func (w *awayWorld) household() *apitest.Client {
	return w.ts.Anonymous().With("X-HD-Proxy-Secret", "0123456789abcdef0123456789abcdef").
		With("X-authentik-username", "nobody-linked").With("X-authentik-groups", "family|dashboard-parents")
}

func (w *awayWorld) set(t *testing.T, away bool, by int64) store.Away {
	t.Helper()
	a, err := w.ts.DB.AwaySet(t.Context(), store.AwayParams{Away: away, ByID: by})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func (w *awayWorld) state(t *testing.T) store.Away {
	t.Helper()
	a, err := w.ts.DB.AwayGet(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// open is how many PIN sessions are open on a device.
func (w *awayWorld) open(t *testing.T, c *apitest.Client) int {
	t.Helper()
	return countWhere(t, w.ts, `SELECT count(*)::int FROM pin_sessions WHERE device_id = $1 AND ended_at IS NULL`, c.DeviceID)
}

func (w *awayWorld) lock(t *testing.T, c *apitest.Client) {
	t.Helper()
	if _, err := w.ts.DB.DeviceSetLocked(t.Context(), c.DeviceID, true); err != nil {
		t.Fatal(err)
	}
}

func putAway(t *testing.T, c *apitest.Client, away bool) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPut, awayPath, wire.AwaySet{Away: away})
}

// TestWhoTurnsAwayOnAndOff is every reader against both ways of the switch,
// and how many wrong guesses the ask cost its screen.
func TestWhoTurnsAwayOnAndOff(t *testing.T) {
	t.Parallel()
	signed := func(c func(*awayWorld) *apitest.Client, who func(*awayWorld) int64) func(*testing.T, *awayWorld) *apitest.Client {
		return func(t *testing.T, w *awayWorld) *apitest.Client {
			t.Helper()
			return signedInOn(t, w.ts, c(w), who(w))
		}
	}
	wall := func(w *awayWorld) *apitest.Client { return w.wall }
	phone := func(w *awayWorld) *apitest.Client { return w.phone }
	alex := func(w *awayWorld) int64 { return w.alex.ID }
	fi := func(w *awayWorld) int64 { return w.fi.ID }
	header := func(c func(*awayWorld) *apitest.Client, pin string) func(*testing.T, *awayWorld) *apitest.Client {
		return func(_ *testing.T, w *awayWorld) *apitest.Client { return withPIN(c(w), pin) }
	}
	locked := func(pin string) func(*testing.T, *awayWorld) *apitest.Client {
		return func(t *testing.T, w *awayWorld) *apitest.Client {
			t.Helper()
			w.lock(t, w.wall)
			if pin == "" {
				return w.wall
			}
			return withPIN(w.wall, pin)
		}
	}
	cases := []struct {
		name    string
		as      func(*testing.T, *awayWorld) *apitest.Client
		on, off int
		guesses int
	}{
		{"nobody", func(_ *testing.T, w *awayWorld) *apitest.Client { return w.ts.Anonymous() }, 401, 401, 0},
		{"a bare wall", func(_ *testing.T, w *awayWorld) *apitest.Client { return w.wall }, 403, 403, 0},
		{"a kid signed in at the wall", signed(wall, fi), 403, 403, 0},
		{"a kid signed in on a phone", signed(phone, fi), 403, 403, 0},
		{"a parent signed in at the wall", signed(wall, alex), 200, 403, 0},
		{"a parent signed in on a phone", signed(phone, alex), 200, 403, 0},
		{"a parent's PIN at the wall", header(wall, alexPIN), 200, 200, 0},
		{"a parent's PIN on a phone", header(phone, alexPIN), 200, 200, 0},
		{"a kid's PIN at the wall", header(wall, fiPIN), 403, 403, 0},
		{"a wrong PIN at the wall", header(wall, wrongPIN), 401, 401, 1},
		{"a locked wall", locked(""), 403, 403, 0},
		{"a locked wall and a parent's PIN", locked(alexPIN), 200, 200, 0},
		{"a locked wall and a kid's PIN", locked(fiPIN), 403, 403, 0},
		{"the household sign-in", func(_ *testing.T, w *awayWorld) *apitest.Client { return w.household() }, 200, 200, 0},
		{
			"an admin token",
			func(t *testing.T, w *awayWorld) *apitest.Client { t.Helper(); return w.ts.AsService(t, "admin") },
			403, 403, 0,
		},
	}
	for _, tc := range cases {
		for _, turn := range []struct {
			name string
			away bool
			want int
		}{{"on", true, tc.on}, {"off", false, tc.off}} {
			t.Run(tc.name+", "+turn.name, func(t *testing.T) {
				t.Parallel()
				w := newAwayWorld(t)
				if !turn.away {
					w.set(t, true, w.jo.ID)
				}
				c := tc.as(t, w)
				resp := putAway(t, c, turn.away)
				apitest.WantStatus(t, resp, turn.want)
				wantAway := turn.away == (turn.want == http.StatusOK)
				if got := w.state(t); got.On() != wantAway {
					t.Fatalf("away is %v, want %v", got.On(), wantAway)
				}
				if turn.want == http.StatusOK {
					if got := apitest.Decode[wire.Away](t, resp); got.Away != turn.away {
						t.Fatalf("the answer says away %v", got.Away)
					}
				}
				if got := countWhere(t, w.ts, `SELECT count(*)::int FROM pin_misses`); got != tc.guesses {
					t.Fatalf("%d wrong guesses counted, want %d", got, tc.guesses)
				}
			})
		}
	}
}

// TestARefusedKidIsAskedForAParent: the app reads parent_needed and opens the
// pad.
func TestARefusedKidIsAskedForAParent(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	kid := signedInOn(t, w.ts, w.wall, w.fi.ID)
	if got := apitest.WantProblemOf(t, putAway(t, kid, true), http.StatusForbidden); got.Type != "parent_needed" {
		t.Fatalf("a kid's refusal has the type %q", got.Type)
	}
	if got := apitest.WantProblem(t, putAway(t, withPIN(w.other, fiPIN), true), http.StatusForbidden); got != "That is not a parent's PIN." {
		t.Fatalf("a kid's PIN: %q", got)
	}
}

// TestAwayEndsWallSessions is who is still signed in after a write. A change
// signs everyone out on every wall, on and off alike. One that changes
// nothing signs out only the wall that asked: its PIN may have just opened
// that session. A phone keeps its own.
func TestAwayEndsWallSessions(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name         string
		before, away bool
		as           func(*awayWorld) *apitest.Client
		wall, other  int
	}{
		{"on", false, true, func(w *awayWorld) *apitest.Client { return withPIN(w.wall, alexPIN) }, 0, 0},
		{"off", true, false, func(w *awayWorld) *apitest.Client { return withPIN(w.wall, alexPIN) }, 0, 0},
		{"on from a phone", false, true, func(w *awayWorld) *apitest.Client { return withPIN(w.phone, alexPIN) }, 0, 0},
		{"off from Admin", true, false, (*awayWorld).household, 0, 0},
		{"off while home, a second tap", false, false, func(w *awayWorld) *apitest.Client { return withPIN(w.wall, alexPIN) }, 0, 1},
		{"on while away, a second tap", true, true, func(w *awayWorld) *apitest.Client { return withPIN(w.wall, alexPIN) }, 0, 1},
		{"off while home, from a phone", false, false, func(w *awayWorld) *apitest.Client { return withPIN(w.phone, alexPIN) }, 1, 1},
		{"off while home, from Admin", false, false, (*awayWorld).household, 1, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newAwayWorld(t)
			if tc.before {
				w.set(t, true, w.jo.ID)
			}
			signedInOn(t, w.ts, w.wall, w.fi.ID)
			signedInOn(t, w.ts, w.other, w.fi.ID)
			signedInOn(t, w.ts, w.phone, w.jo.ID)
			apitest.WantStatus(t, putAway(t, tc.as(w), tc.away), http.StatusOK)
			if got := w.open(t, w.wall); got != tc.wall {
				t.Errorf("%d sessions open on the wall, want %d", got, tc.wall)
			}
			if got := w.open(t, w.other); got != tc.other {
				t.Errorf("%d sessions open on the other wall, want %d", got, tc.other)
			}
			if got := w.open(t, w.phone); got == 0 {
				t.Error("the phone was signed out")
			}
		})
	}
}

// TestASecondTapMovesNothing: since and by stay as the first write left them,
// and turning it off and on again starts afresh.
func TestASecondTapMovesNothing(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	apitest.WantStatus(t, putAway(t, withPIN(w.wall, alexPIN), true), http.StatusOK)
	first := w.state(t)
	if first.Since == nil || first.ByID == nil || *first.ByID != w.alex.ID {
		t.Fatalf("after turning it on: %+v", first)
	}
	w.ts.Clock.Advance(time.Minute)
	apitest.WantStatus(t, putAway(t, withPIN(w.other, joPIN), true), http.StatusOK)
	if got := w.state(t); !got.Since.Equal(*first.Since) || *got.ByID != w.alex.ID {
		t.Fatalf("a second on moved it: %+v", got)
	}
	apitest.WantStatus(t, putAway(t, withPIN(w.wall, joPIN), false), http.StatusOK)
	apitest.WantStatus(t, putAway(t, withPIN(w.wall, joPIN), false), http.StatusOK)
	if got := w.state(t); got.Since != nil || got.ByID != nil {
		t.Fatalf("after turning it off: %+v", got)
	}
	apitest.WantStatus(t, putAway(t, w.household(), true), http.StatusOK)
	if got := w.state(t); got.Since == nil || !got.Since.After(*first.Since) || got.ByID != nil {
		t.Fatalf("on again from Admin, by nobody linked: %+v", got)
	}
}

// TestWhatAReaderIsToldOfAway: a wall learns only that it is on, whoever is
// signed in there, and only a parent learns who did it.
func TestWhatAReaderIsToldOfAway(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	readers := []struct {
		name      string
		c         *apitest.Client
		since, by bool
	}{
		{"a bare wall", w.wall, false, false},
		{"a parent at a wall", signedInOn(t, w.ts, w.other, w.jo.ID), false, false},
		{"a bare phone", w.phone, true, false},
		{"a kid on a phone", signedInOn(t, w.ts, w.phone, w.fi.ID), true, false},
		{"a parent on a phone", signedInOn(t, w.ts, w.phone, w.jo.ID), true, true},
		{"Admin", w.household(), true, true},
		{"a read token", w.ts.AsService(t, "read"), true, false},
	}
	read := func(c *apitest.Client) wire.Away {
		resp := apitest.Do(t, c, http.MethodGet, awayPath, nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.Away](t, resp)
	}
	session := func(c *apitest.Client) bool {
		return apitest.Decode[wire.Session](t, apitest.Do(t, c, http.MethodGet, "/api/v1/session", nil)).Away
	}
	for _, r := range readers {
		if got := read(r.c); got.Away || got.Since != nil || got.By != nil {
			t.Errorf("%s, while home: %+v", r.name, got)
		}
		if session(r.c) {
			t.Errorf("%s: the session says away while home", r.name)
		}
	}
	// The database directly, so nobody is signed out before they read.
	if err := store.ExecOne(t.Context(), w.ts.DB, "away",
		`UPDATE household_settings SET away_at = now(), away_by_id = $1 WHERE id = 1`, w.alex.ID); err != nil {
		t.Fatal(err)
	}
	for _, r := range readers {
		got := read(r.c)
		if !got.Away || (got.Since != nil) != r.since || (got.By != nil) != r.by {
			t.Errorf("%s, while away: %+v", r.name, got)
		}
		if got.By != nil && (got.By.PersonID != w.alex.ID || got.By.Name != "Alex") {
			t.Errorf("%s is told it was %+v", r.name, *got.By)
		}
		if !session(r.c) {
			t.Errorf("%s: the session does not say away", r.name)
		}
	}
	// A browser nobody set up is not told.
	apitest.WantStatus(t, apitest.Do(t, w.ts.Anonymous(), http.MethodGet, awayPath, nil), http.StatusUnauthorized)
	if session(w.ts.Anonymous()) {
		t.Error("a browser nobody set up is told the household is away")
	}
}

// TestAwayIsToldAndLogged: open screens hear of it, and the log says who did
// it, how they signed in and which way.
func TestAwayIsToldAndLogged(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	heard := w.ts.Published(t)
	apitest.WantStatus(t, putAway(t, withPIN(w.wall, alexPIN), true), http.StatusOK)
	if got := heard(); !slices.Equal(got, []string{SignedInEvent + ": session", "away.changed: session"}) {
		t.Fatalf("told: %v", got)
	}
	apitest.WantStatus(t, putAway(t, withPIN(w.wall, joPIN), false), http.StatusOK)

	resp := apitest.Do(t, w.household(), http.MethodGet, "/api/v1/logs?limit=50", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	var got []string
	for _, e := range apitest.Decode[wire.LogList](t, resp).Entries {
		if e.Kind != "put-away" {
			continue
		}
		got = append(got, e.Actor.Name+"; "+e.Fields["signed in"]+"; away "+e.Fields["away"])
	}
	want := []string{
		"Jo; a parent PIN for this request; away off",
		"Alex; a parent PIN for this request; away on",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the log says %q, want %q", got, want)
	}
}

// TestRemovingWhoTurnedAwayOnKeepsIt: the household is still away, by nobody.
func TestRemovingWhoTurnedAwayOnKeepsIt(t *testing.T) {
	t.Parallel()
	w := newAwayWorld(t)
	added, err := w.ts.DB.PersonCreate(t.Context(), store.PersonParams{
		Name: "Wren's sitter", Initial: "S", Color: "#0c8599", Role: "parent", SortOrder: 9, Active: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	w.set(t, true, added.ID)
	if err := w.ts.DB.PersonDelete(t.Context(), added.ID, false); err != nil {
		t.Fatal(err)
	}
	if got := w.state(t); !got.On() || got.ByID != nil || got.ByName != nil {
		t.Fatalf("after removing who turned it on: %+v", got)
	}
}
