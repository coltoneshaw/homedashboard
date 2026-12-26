package httpapi

import (
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func newEnrollCode(t *testing.T, ts *testServer, name string) (store.Device, string) {
	t.Helper()
	d, code, err := ts.Auth.DeviceAdd(t.Context(), store.DeviceParams{Name: name, Kind: "wall"})
	if err != nil {
		t.Fatal(err)
	}
	return d, code
}

func TestEnrollCodeRefusals(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	enroll := func(code string) *http.Response {
		return apitest.Do(t, ts.Anonymous(), http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: code})
	}

	// Each refusal is the same 401 with the same sentence.
	_, usedCode := newEnrollCode(t, ts, "Used")
	apitest.WantStatus(t, enroll(usedCode), http.StatusNoContent)
	_, expiredCode := newEnrollCode(t, ts, "Expired")
	revoked, revokedCode := newEnrollCode(t, ts, "Revoked")
	if _, err := ts.DB.DeviceRevoke(t.Context(), revoked.ID); err != nil {
		t.Fatal(err)
	}
	ts.Clock.Advance(auth.EnrollCodeLife + time.Second)

	details := make([]string, 0, 6)
	for name, code := range map[string]string{
		"used":            usedCode,
		"expired":         expiredCode,
		"revoked":         revokedCode,
		"unknown":         "hde_" + strings.Repeat("x", 43),
		"trailing period": usedCode + ".",
		"inner space":     usedCode[:10] + " " + usedCode[10:],
	} {
		resp := enroll(code)
		details = append(details, apitest.WantProblem(t, resp, http.StatusUnauthorized))
		if setCookie(resp, auth.DeviceCookieName) != nil {
			t.Fatalf("%s: a refused code set a cookie", name)
		}
	}
	for _, d := range details[1:] {
		if d != details[0] || !strings.Contains(d, "does not work any more") {
			t.Fatalf("refusals differ: %q", details)
		}
	}
}

func TestEnrollCodeWorksOnceForAnHour(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, code := newEnrollCode(t, ts, "Hall")
	ts.Clock.Advance(auth.EnrollCodeLife - time.Second)
	resp := apitest.Do(t, ts.Anonymous(), http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: code})
	apitest.WantStatus(t, resp, http.StatusNoContent)
	c := setCookie(resp, auth.DeviceCookieName)
	if c == nil || c.Value == code || !strings.HasPrefix(c.Value, "hdd_") {
		t.Fatalf("cookie %+v is the link's code or not a device token", c)
	}
	apitest.WantStatus(t, apitest.Do(t, ts.Anonymous(), http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: code}), http.StatusUnauthorized)
}

// A device token that existed before keeps working until a code is redeemed;
// redeeming one ends the old token.
func TestEnrolledTokenSurvivesUntilARedeem(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	screen := ts.AsDevice(t)
	apitest.WantStatus(t, apitest.Do(t, screen, http.MethodGet, "/api/v1/people", nil), http.StatusOK)

	parent := ts.AsParent(t)
	resp := apitest.Do(t, parent, http.MethodPost, "/api/v1/devices/"+itoa(screen.DeviceID)+"/rotate", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	link := apitest.Decode[wire.DeviceCreated](t, resp).EnrollURL
	code := strings.TrimPrefix(link, testPublicURL+"/enroll#")

	nw := ts.Anonymous()
	apitest.WantStatus(t, apitest.Do(t, nw, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: code}), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, nw, http.MethodGet, "/api/v1/people", nil), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, screen, http.MethodGet, "/api/v1/people", nil), http.StatusUnauthorized)
}

func TestTwoRedeemsAtOnceGiveOneSuccess(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	_, code := newEnrollCode(t, ts, "Race")
	const n = 8
	var wg sync.WaitGroup
	statuses := make([]int, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := apitest.Do(t, ts.Anonymous(), http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: code})
			statuses[i] = resp.StatusCode
		}()
	}
	wg.Wait()
	ok := 0
	for _, s := range statuses {
		switch s {
		case http.StatusNoContent:
			ok++
		case http.StatusUnauthorized:
		default:
			t.Fatalf("statuses %v", statuses)
		}
	}
	if ok != 1 {
		t.Fatalf("%d successes: %v", ok, statuses)
	}
}

// A browser that is already an enrolled screen opens a link for another
// device. The link must work on a locked screen (nobody is there to give a
// PIN), and the lock goes with the screen: a link never sheds it.
func TestEnrollLinkCarriesTheLock(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		locked bool
		fresh  bool
	}{
		{"locked screen stays locked", true, false},
		{"unlocked screen stays unlocked", false, false},
		{"fresh browser is unlocked", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			browser := ts.Anonymous()
			if !tc.fresh {
				browser = ts.AsDevice(t)
				if tc.locked {
					if _, err := ts.DB.DeviceSetLocked(t.Context(), browser.DeviceID, true); err != nil {
						t.Fatal(err)
					}
				}
			}
			_, code := newEnrollCode(t, ts, "Replacement")
			resp := apitest.Do(t, browser, http.MethodPost, "/api/v1/session/device", wire.EnrollDevice{Token: code})
			apitest.WantStatus(t, resp, http.StatusNoContent)
			c := setCookie(resp, auth.DeviceCookieName)
			if c == nil {
				t.Fatal("no device cookie")
			}
			d, err := ts.DB.DeviceByTokenHash(t.Context(), auth.HashToken(c.Value))
			if err != nil {
				t.Fatal(err)
			}
			if got := d.LockedAt != nil; got != tc.locked {
				t.Fatalf("locked after the redeem: %v, want %v", got, tc.locked)
			}
		})
	}
}
