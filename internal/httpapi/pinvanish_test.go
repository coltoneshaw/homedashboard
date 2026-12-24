package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/seed"
)

// A reseed under a running server: the tables are dropped and made again
// while the pool keeps its connections. A screen that was enrolled before it
// and taps a PIN after it must get a refusal, never a 500.
func TestAPINAfterAReseedUnderALiveServerIsNeverA500(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	ts := newTestServerLogging(t, slog.New(slog.NewTextHandler(&logs, nil)))
	pinPeople(t, ts)
	wall := ts.AsDevice(t)
	// Warm every connection's statement cache with a PIN call first.
	for range 8 {
		apitest.WantStatus(t, pinSignIn(t, wall, alexPIN), http.StatusOK)
	}

	opts := seed.Options{Reset: true}
	res, err := seed.Run(t.Context(), ts.DB, ts.Clock, ts.Auth, nil, opts, ts.Modules.SeedSteps())
	if err != nil {
		t.Fatal(err)
	}

	for i := range 8 {
		resp := pinSignIn(t, wall, wrongPIN)
		t.Logf("call %d: %d", i, resp.StatusCode)
		if resp.StatusCode >= 500 {
			t.Fatalf("call %d after the reseed: %d\nlog: %s", i, resp.StatusCode, logs.String())
		}
		_ = resp.Body.Close()
	}

	// Enrolled again by the seed's link, the same screen taps a seeded PIN.
	_, token, err := ts.Auth.EnrollDevice(t.Context(), res.EnrollURL[strings.Index(res.EnrollURL, "#")+1:], false)
	if err != nil {
		t.Fatal(err)
	}
	fresh := ts.Anonymous()
	fresh.SetCookie(auth.DeviceCookieName, token)
	for _, p := range res.PINs {
		resp := pinSignIn(t, fresh, p.PIN)
		t.Logf("%s: %d", p.Name, resp.StatusCode)
		if resp.StatusCode >= 500 {
			t.Fatalf("%s after the reseed: %d\nlog: %s", p.Name, resp.StatusCode, logs.String())
		}
	}
}
