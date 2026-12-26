package httpapi

import (
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The two notices only a parent is told, as the server raises them: a failing
// outside system (raised the way kit's sync does) and a screen that took a day
// of wrong PINs (raised by the real wrong PINs).
const syncNoticeSubject = "google_calendar"

func adminNoticesUp(t *testing.T, ts *testServer) map[string]store.Notice {
	t.Helper()
	list, err := ts.DB.NoticeList(t.Context(), store.ParentReader)
	if err != nil {
		t.Fatal(err)
	}
	up := map[string]store.Notice{}
	for _, n := range list {
		if strings.HasPrefix(n.Type, "admin.") {
			up[n.Type] = n
		}
	}
	return up
}

func raiseSyncFailure(t *testing.T, ts *testServer) {
	t.Helper()
	_, err := kit.Raise(t.Context(), ts.Server.home, store.NoticeParams{
		Type: "admin.integration", Subject: syncNoticeSubject,
		Title: "Google Calendar is not answering", Detail: "It did not answer.",
	}, kit.ForParents())
	if err != nil {
		t.Fatal(err)
	}
}

// Who is told the integration failure and the wrong-PIN notices, who can take
// them down, and what the notice says.
func TestParentsOnlyAdminNotices(t *testing.T) {
	t.Parallel()
	ts := audienceServer(t)
	wall := ts.AsDevice(t)
	registerProbe(ts)

	// Streams open before anything is raised. A parent's PIN session would
	// idle out while the clock moves for the wrong PINs, so the parent's
	// stream is an admin token's, which is told the same.
	parentMessages, kidMessages := stream(t, ts.AsService(t, auth.ScopeAdmin), ts.URL), stream(t, ts.AsPerson(t, ts.Person(t, "Fi").ID), ts.URL)
	for _, m := range []<-chan liveMessage{parentMessages, kidMessages} {
		if hello := next(t, m); hello.event != "hello" {
			t.Fatalf("first message %+v", hello)
		}
	}

	raiseSyncFailure(t, ts)
	fillDay(t, ts, wall, func(c *apitest.Client) *http.Response { return pinSignIn(t, c, wrongPIN) })
	ts.Bus.Publish(t.Context(), events.Event{Type: "notice.fence", Topics: []string{"notices"}})
	parent := ts.AsParent(t)

	// The parent is told of both, then the fence. The kid only the fence.
	for range 2 {
		if first := next(t, parentMessages); !contains(first.data, "notice.raised") {
			t.Fatalf("the parent's stream: %+v", first)
		}
	}
	if fence := next(t, parentMessages); !contains(fence.data, "notice.fence") {
		t.Fatalf("the parent's third message: %+v", fence)
	}
	if first := next(t, kidMessages); !contains(first.data, "notice.fence") {
		t.Fatalf("a kid's stream was sent a parents-only event: %+v", first)
	}

	up := adminNoticesUp(t, ts)
	pin, failure := up["admin.pinDayFull"], up["admin.integration"]
	if pin.ID == 0 || failure.ID == 0 {
		t.Fatalf("what is up: %+v", up)
	}
	if pin.Subject != itoa(wall.DeviceID) || pin.Audience != store.AudienceParents || pin.Level != "attention" ||
		pin.Title != "Test device 1: 20 wrong PINs today" ||
		pin.Detail != "PIN sign-in is locked on this screen. Unlock it in Admin, Devices." {
		t.Fatalf("the PIN notice: %+v", pin)
	}
	if pin.ExpiresAt == nil || !pin.ExpiresAt.After(ts.Clock.Now()) {
		t.Fatalf("the PIN notice expires %v, now %v", pin.ExpiresAt, ts.Clock.Now())
	}
	if text := mustJSON(t, pin); strings.Contains(text, wrongPIN) || strings.Contains(text, alexPIN) || strings.Contains(text, "Alex") {
		t.Fatalf("the PIN notice says too much: %s", text)
	}

	// Each reader: what GET /notices sends, and what clearing does.
	for _, tc := range []struct {
		name   string
		client func(t *testing.T) *apitest.Client
		parent bool
		// byID is the status of clearing a parents-only notice by id.
		byID int
	}{
		{"bare wall", func(*testing.T) *apitest.Client { return wall }, false, http.StatusNotFound},
		{"kid by PIN", func(t *testing.T) *apitest.Client { return ts.AsPerson(t, ts.Person(t, "Fi").ID) }, false, http.StatusNotFound},
		{"read token", func(t *testing.T) *apitest.Client { return ts.AsService(t, auth.ScopeRead) }, false, http.StatusForbidden},
		{"write token", func(t *testing.T) *apitest.Client { return ts.AsService(t, auth.ScopeWrite) }, false, http.StatusNotFound},
		{"admin token", func(t *testing.T) *apitest.Client { return ts.AsService(t, auth.ScopeAdmin) }, true, http.StatusNoContent},
		{"parent by PIN", func(t *testing.T) *apitest.Client { return parent }, true, http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Not parallel: a parent's clear changes what the others see.
			c := tc.client(t)
			got := apitest.Decode[wire.NoticeList](t, apitest.Do(t, c, http.MethodGet, "/api/v1/notices", nil)).Notices
			admin := 0
			for _, n := range got {
				if strings.HasPrefix(n.Type, "admin.") {
					admin++
				}
			}
			if want := map[bool]int{false: 0, true: 2}[tc.parent]; admin != want {
				t.Fatalf("%d admin notices in the list, want %d", admin, want)
			}
			if tc.parent {
				return
			}
			for _, n := range []store.Notice{pin, failure} {
				apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, "/api/v1/notices/"+itoa(n.ID), nil), tc.byID)
				if tc.byID == http.StatusForbidden {
					continue
				}
				resp := apitest.Do(t, c, http.MethodDelete, "/api/v1/notices?type="+n.Type+"&subject="+n.Subject, nil)
				apitest.WantStatus(t, resp, http.StatusNoContent)
			}
			if len(adminNoticesUp(t, ts)) != 2 {
				t.Fatal("a reader who is not a parent took a notice down")
			}
		})
	}

	// Once per window: more wrong PINs on the locked screen raise nothing.
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			resp := pinSignIn(t, wall, wrongPIN)
			_ = resp.Body.Close()
		})
	}
	wg.Wait()
	if got := logOf(t, ts, "pin_day_full"); len(got) != 1 {
		t.Fatalf("%d day lines, want 1", len(got))
	}
	if again := adminNoticesUp(t, ts)["admin.pinDayFull"]; again.ID != pin.ID || again.Count != 1 {
		t.Fatalf("the PIN notice after a burst: %+v", again)
	}

	// The unlock takes it down, and only it. A second fill raises it again.
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, "/api/v1/devices/"+itoa(wall.DeviceID)+"/pin-unlock", nil), http.StatusOK)
	if up := adminNoticesUp(t, ts); len(up) != 1 || up["admin.integration"].ID == 0 {
		t.Fatalf("after the unlock: %+v", up)
	}
	fillDay(t, ts, wall, func(c *apitest.Client) *http.Response { return pinSignIn(t, c, wrongPIN) })
	second := adminNoticesUp(t, ts)["admin.pinDayFull"]
	if second.ID == 0 || second.ID == pin.ID {
		t.Fatalf("a second fill: %+v", second)
	}

	// Removing the screen takes it down too.
	parent = ts.AsParent(t) // the last one idled out while the clock moved
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, "/api/v1/devices/"+itoa(wall.DeviceID), nil), http.StatusNoContent)
	if up := adminNoticesUp(t, ts); len(up) != 1 {
		t.Fatalf("after the screen is removed: %+v", up)
	}

	// The failure notice clears for a parent, by type and subject.
	resp := apitest.Do(t, parent, http.MethodDelete, "/api/v1/notices?type=admin.integration&subject="+syncNoticeSubject, nil)
	apitest.WantStatus(t, resp, http.StatusNoContent)
	if up := adminNoticesUp(t, ts); len(up) != 0 {
		t.Fatalf("after the parent cleared: %+v", up)
	}

	// A parent's DELETE is a dismissal: the next failure stays down.
	raiseSyncFailure(t, ts)
	if up := adminNoticesUp(t, ts); len(up) != 0 {
		t.Fatalf("a failure after the parent dismissed it: %+v", up)
	}

	// An admin key's DELETE is the source's clear: the next failure is raised.
	resp = apitest.Do(t, ts.AsService(t, auth.ScopeAdmin), http.MethodDelete, "/api/v1/notices?type=admin.integration&subject="+syncNoticeSubject, nil)
	apitest.WantStatus(t, resp, http.StatusNoContent)
	raiseSyncFailure(t, ts)
	if up := adminNoticesUp(t, ts); len(up) != 1 || up["admin.integration"].ID == 0 {
		t.Fatalf("a failure after the key cleared it: %+v", up)
	}
}
