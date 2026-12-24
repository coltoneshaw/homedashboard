package speech_test

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestReadingAloudPassesALockedWallAndChangesNothing is the kid lock
// exception, held to what it claims: on a locked screen a kid, a parent
// and the bare wall get audio (no 423, no PIN pad), and saying a sentence
// writes no row, tells no topic and leaves no line in the logs.
func TestReadingAloudPassesALockedWallAndChangesNothing(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	wall := h.env.AsDevice(t)
	signedIn := func(personID int64) *apitest.Client {
		t.Helper()
		token, _, err := h.env.Auth.OpenPinSession(t.Context(), wall.DeviceID, personID)
		if err != nil {
			t.Fatal(err)
		}
		c := wall.With("X-Signed-In", "yes")
		c.SetCookie(auth.PinCookieName, token)
		return c
	}
	alex, wren := h.env.Person(t, "Alex"), h.env.Person(t, "Wren")
	apitest.WantStatus(t, apitest.Do(t, signedIn(alex.ID), http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)

	// The lock holds for anything that changes something...
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/notices/none", nil), http.StatusLocked)

	logs := func() []wire.LogEntry {
		t.Helper()
		resp := apitest.Do(t, h.parent, http.MethodGet, "/api/v1/logs?level=debug,info,warn,error&limit=500", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.LogList](t, resp).Entries
	}
	notices := func() int {
		t.Helper()
		return len(apitest.Decode[wire.NoticeList](t, apitest.Do(t, h.parent, http.MethodGet, "/api/v1/notices", nil)).Notices)
	}
	events := h.env.Published(t)
	events()
	beforeLogs, beforeNotices := len(logs()), notices()

	// ...and not for a sentence.
	for name, c := range map[string]*apitest.Client{"the bare wall": wall, "a kid": signedIn(wren.ID), "a parent": signedIn(alex.ID)} {
		t.Run(name, func(t *testing.T) {
			apitest.WantStatus(t, sayText(t, c, said), http.StatusOK)
			// A refusal is no different on a locked wall.
			apitest.WantStatus(t, sayText(t, c, ""), http.StatusUnprocessableEntity)
		})
	}
	if got := events(); len(got) != 0 {
		t.Errorf("saying a sentence told %v", got)
	}
	if after := len(logs()); after != beforeLogs {
		t.Errorf("the logs went from %d to %d entries: %v", beforeLogs, after, slices.Collect(func(yield func(string) bool) {
			for _, e := range logs() {
				if !yield(e.Kind) {
					return
				}
			}
		}))
	}
	if after := notices(); after != beforeNotices {
		t.Errorf("notices went from %d to %d", beforeNotices, after)
	}
}

// TestTheSentenceIsNeverLogged reads every line the server wrote and every
// entry Admin would show: the sentence is in neither, whether it was said,
// refused or the service failed.
func TestTheSentenceIsNeverLogged(t *testing.T) {
	t.Parallel()
	h := newHouse(t)
	wall := h.env.AsDevice(t)
	const secret = "The surprise party is on Saturday at noon."
	apitest.WantStatus(t, sayText(t, wall, secret), http.StatusOK)
	h.mock.SetDown(true)
	apitest.WantStatus(t, sayText(t, wall, secret+" Again."), http.StatusServiceUnavailable)
	// An engine that quotes the sentence back in its refusal.
	h.mock.SetDown(false)
	h.mock.SetEcho(true)
	apitest.WantStatus(t, sayText(t, wall, secret+" Echoed."), http.StatusServiceUnavailable)

	if out := h.logs.String(); out == "" || strings.Contains(out, "surprise") || strings.Contains(out, "Saturday") {
		t.Errorf("the server's log (%d bytes) holds the sentence", len(out))
	}
	resp := apitest.Do(t, h.parent, http.MethodGet, "/api/v1/logs/export?level=debug,info,warn,error", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	export, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(export), "surprise") || strings.Contains(string(export), "Saturday") {
		t.Error("Admin's logs hold the sentence")
	}
}
