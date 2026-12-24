package example_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestAPostThatOnlyReadsLeavesNoRowInTheLog holds kit.Reads to what it says:
// the answer is the plants found, nothing is told, and neither an answer nor
// a refusal about what was asked is in Admin's logs, where a change is; a
// refusal about who asked (401, 403, 423) is.
func TestAPostThatOnlyReadsLeavesNoRowInTheLog(t *testing.T) {
	t.Parallel()
	y := newYard(t)
	wall := y.env.AsDevice(t)
	events := y.env.Published(t)
	events()

	for _, tc := range []struct {
		name   string
		body   string
		status int
	}{
		{"found", "fer", http.StatusOK},
		{"nothing found", "zzz", http.StatusOK},
		{"empty", "", http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/plants/find", map[string]string{"text": tc.body}), tc.status)
		})
	}
	resp := apitest.Do(t, wall, http.MethodPost, "/api/v1/plants/find", map[string]string{"text": "fer"})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[struct {
		Names []string `json:"names"`
	}](t, resp).Names; !slices.Equal(got, []string{"Fern"}) {
		t.Fatalf("found %v", got)
	}
	if got := events(); len(got) != 0 {
		t.Fatalf("a read told %v", got)
	}

	// A refusal about who asked is a row, as it was before: a token that may
	// only read, nobody signed in, and a locked screen, which Reads does not
	// let through (it is not kit.EvenLocked).
	body := map[string]string{"text": "fer"}
	apitest.WantStatus(t, apitest.Do(t, y.env.AsService(t, "read"), http.MethodPost, "/api/v1/plants/find", body), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, y.env.Anonymous(), http.MethodPost, "/api/v1/plants/find", body), http.StatusUnauthorized)
	locked := y.env.AsDevice(t)
	token, _, err := y.env.Auth.OpenPinSession(t.Context(), locked.DeviceID, y.env.Person(t, "Alex").ID)
	if err != nil {
		t.Fatal(err)
	}
	parentOnLocked := locked.With("X-Signed-In", "yes")
	parentOnLocked.SetCookie(auth.PinCookieName, token)
	apitest.WantStatus(t, apitest.Do(t, parentOnLocked, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, locked, http.MethodPost, "/api/v1/plants/find", body), http.StatusLocked)

	// A change made right after is in the log, so the log is being written.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/plants/Basil/watered", nil), http.StatusOK)
	logs := apitest.Decode[wire.LogList](t, apitest.Do(t, y.env.AsParent(t), http.MethodGet,
		"/api/v1/logs?source=api&level=debug,info,warn,error", nil)).Entries
	var watered bool
	var refused []int
	for _, e := range logs {
		if e.Kind == "find-plants" {
			refused = append(refused, e.Status)
		}
		watered = watered || e.Kind == "water-plant"
	}
	slices.Sort(refused)
	if !slices.Equal(refused, []int{401, 403, 423}) {
		t.Fatalf("the log holds the read's rows with statuses %v, want only the refusals about who asked: 401, 403, 423", refused)
	}
	if !watered {
		t.Fatalf("the watering is not in the log: %d entries", len(logs))
	}
}
