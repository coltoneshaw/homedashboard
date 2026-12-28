package httpapi

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// reply is what a screen sees: the status, the sentence in the body, and
// how many wrong PINs the store holds after.
type reply struct {
	status int
	detail string
	misses int
}

var (
	// notSetUp is a screen that was removed, or wiped by a reseed: the
	// request stops at the screen, before any PIN is read, so nothing is counted.
	notSetUp = reply{http.StatusUnauthorized, "This screen is not set up.", 0}
	// wrongOnce is a counted wrong PIN.
	wrongOnce = reply{http.StatusUnauthorized, "Wrong PIN. 4 tries left.", 1}
	// personGoneReply is a named person who is gone, answered before the PIN is read.
	personGoneReply = reply{http.StatusNotFound, "That person is not here.", 0}
)

// Each state a parent can cause while a screen shows the PIN pad, then the
// pad is used: for signing in with a PIN, for signing in as one person, and
// for a parent's PIN on a parent-only write. Each gets its own status,
// sentence and count of wrong PINs, with the right PIN and with a wrong one.
// None is a 5xx or carries driver text. Each row has a world of its own.
func TestAPINPadAfterAStateChangeAnswersItsOwnRefusal(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		state func(t *testing.T, ts *testServer, wall *apitest.Client, alex store.Person)
		// The right PIN, then a wrong one, for each of the three asks.
		signIn, named, pad                reply
		signInWrong, namedWrong, padWrong reply
	}{
		{
			name: "the screen is removed",
			state: func(t *testing.T, ts *testServer, wall *apitest.Client, _ store.Person) {
				if _, err := ts.DB.DeviceRevoke(t.Context(), wall.DeviceID); err != nil {
					t.Fatal(err)
				}
			},
			signIn: notSetUp, named: notSetUp, pad: notSetUp,
			signInWrong: notSetUp, namedWrong: notSetUp, padWrong: notSetUp,
		},
		{
			name: "the screen is wiped by a reseed",
			state: func(t *testing.T, ts *testServer, _ *apitest.Client, _ store.Person) {
				_, err := seed.Run(t.Context(), ts.DB, ts.Clock, ts.Auth, nil, seed.Options{Reset: true, Database: dbName(t, ts.DB)}, ts.Modules.SeedSteps())
				if err != nil {
					t.Fatal(err)
				}
			},
			signIn: notSetUp, named: notSetUp, pad: notSetUp,
			signInWrong: notSetUp, namedWrong: notSetUp, padWrong: notSetUp,
		},
		{
			name: "the person is deleted",
			state: func(t *testing.T, ts *testServer, _ *apitest.Client, alex store.Person) {
				if err := ts.DB.PersonDelete(t.Context(), alex.ID, false); err != nil {
					t.Fatal(err)
				}
			},
			signIn: wrongOnce, named: personGoneReply, pad: wrongOnce,
			signInWrong: wrongOnce, namedWrong: personGoneReply, padWrong: wrongOnce,
		},
		{
			name: "the person is made inactive",
			state: func(t *testing.T, ts *testServer, _ *apitest.Client, alex store.Person) {
				err := ts.DB.InTx(t.Context(), func(tx store.Tx) error {
					_, err := ts.DB.PersonUpdateTx(t.Context(), tx, alex.ID, store.PersonParams{
						Name: alex.Name, Initial: alex.Initial, Color: alex.Color, Role: alex.Role,
						SortOrder: alex.SortOrder, Active: false,
					})
					return err
				})
				if err != nil {
					t.Fatal(err)
				}
			},
			signIn: wrongOnce, named: personGoneReply, pad: wrongOnce,
			signInWrong: wrongOnce, namedWrong: personGoneReply, padWrong: wrongOnce,
		},
		{
			name: "the PIN is reset",
			state: func(t *testing.T, ts *testServer, _ *apitest.Client, alex store.Person) {
				if err := ts.Auth.SetPIN(t.Context(), alex.ID, "11223344"); err != nil {
					t.Fatal(err)
				}
			},
			signIn: wrongOnce, named: wrongOnce, pad: wrongOnce,
			signInWrong: wrongOnce, namedWrong: wrongOnce, padWrong: wrongOnce,
		},
	} {
		for _, how := range []string{"signs in", "signs in as them", "a parent's PIN on a write"} {
			for _, pin := range []string{"right", "wrong"} {
				t.Run(tc.name+", "+how+", "+pin+" PIN", func(t *testing.T) {
					t.Parallel()
					ts := newTestServer(t)
					alex, _, _ := pinPeople(t, ts)
					registerProbe(ts)
					wall := ts.AsDevice(t)
					tc.state(t, ts, wall, alex)

					p := alexPIN
					if pin == "wrong" {
						p = wrongPIN
					}
					var (
						resp *http.Response
						want reply
					)
					switch how {
					case "signs in":
						resp = apitest.Do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: p})
						want = pick(pin, tc.signIn, tc.signInWrong)
					case "signs in as them":
						resp = apitest.Do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: p, PersonID: alex.ID})
						want = pick(pin, tc.named, tc.namedWrong)
					default:
						resp = apitest.Do(t, withPIN(wall, p), http.MethodPost, "/api/v1/pin-probe", nil)
						want = pick(pin, tc.pad, tc.padWrong)
					}
					body, _ := io.ReadAll(resp.Body)
					_ = resp.Body.Close()
					if resp.StatusCode != want.status {
						t.Fatalf("status %d, want %d", resp.StatusCode, want.status)
					}
					text := string(body)
					if !strings.Contains(text, `"detail":"`+want.detail+`"`) {
						t.Errorf("the body is not the sentence %q", want.detail)
					}
					for _, leak := range []string{"SQLSTATE", "pgx", "violates", "store:", "auth:", p} {
						if strings.Contains(text, leak) {
							t.Errorf("the body carries %q", leak)
						}
					}
					if cookies := resp.Header.Values("Set-Cookie"); len(cookies) > 0 {
						t.Errorf("a refusal set %d cookies", len(cookies))
					}
					misses, _, err := ts.DB.PinMissesSince(t.Context(), ts.Clock.Now().Add(-48*time.Hour))
					if err != nil {
						t.Fatal(err)
					}
					if len(misses) != want.misses {
						t.Fatalf("the store holds %d misses, want %d", len(misses), want.misses)
					}
				})
			}
		}
	}
}

func pick(which string, right, wrong reply) reply {
	if which == "right" {
		return right
	}
	return wrong
}

// A reseed under a running server: the tables are dropped and made again
// while the pool keeps its connections. The old screen's cookie gets a 401
// on every call, and the screen enrolled again by the seed's link signs in
// with each seeded PIN. Nothing is a 5xx.
func TestAPINAfterAReseedUnderALiveServerIsARefusalThenSignsIn(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	pinPeople(t, ts)
	wall := ts.AsDevice(t)
	// Warm every connection's statement cache with a PIN call first.
	for range 8 {
		apitest.WantStatus(t, pinSignIn(t, wall, alexPIN), http.StatusOK)
	}

	res, err := seed.Run(t.Context(), ts.DB, ts.Clock, ts.Auth, nil, seed.Options{Reset: true, Database: dbName(t, ts.DB)}, ts.Modules.SeedSteps())
	if err != nil {
		t.Fatal(err)
	}
	for i := range 8 {
		resp := pinSignIn(t, wall, wrongPIN)
		if got := apitest.WantProblem(t, resp, http.StatusUnauthorized); got != "This screen is not set up." {
			t.Fatalf("call %d after the reseed: %q", i, got)
		}
	}

	// Enrolled again by the seed's link, the same screen taps a seeded PIN.
	_, token, err := ts.Auth.EnrollDevice(t.Context(), res.EnrollURL[strings.Index(res.EnrollURL, "#")+1:], false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.PINs) == 0 {
		t.Fatal("the seed gave no PINs")
	}
	for _, p := range res.PINs {
		fresh := ts.Anonymous()
		fresh.SetCookie(auth.DeviceCookieName, token)
		apitest.WantStatus(t, apitest.Do(t, fresh, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: p.PIN}), http.StatusOK)
	}
}

// dbName is the connected database's own name, the one a reset must give.
func dbName(t *testing.T, db *store.DB) string {
	t.Helper()
	name, err := db.DatabaseName(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return name
}
