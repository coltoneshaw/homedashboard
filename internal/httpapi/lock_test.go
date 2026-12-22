package httpapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Kid lock: a locked screen shows everything and takes no change without a
// parent, until a parent unlocks it.
func TestKidLock(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	colton, philip := ts.Person(t, "Colton"), ts.Person(t, "Philip")
	if err := ts.Auth.SetPIN(t.Context(), philip.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	wall := ts.AsDevice(t)
	other := ts.AsDevice(t)
	events := ts.Published(t)

	session := func(c *apitest.Client) wire.Session {
		t.Helper()
		resp := apitest.Do(t, c, http.MethodGet, "/api/v1/session", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.Session](t, resp)
	}
	// A change anyone at the wall may make: putting a notice up.
	change := func(c *apitest.Client) int {
		t.Helper()
		return apitest.Do(t, c, http.MethodPost, "/api/v1/notices", wire.NoticeInput{
			Type: "house.garage", Kind: "standing", Level: "attention", Title: "The garage is open",
		}).StatusCode
	}
	// signedIn is the wall with that person's PIN session on it.
	signedIn := func(personID int64) *apitest.Client {
		t.Helper()
		token, _, err := ts.Auth.OpenPinSession(t.Context(), wall.DeviceID, personID)
		if err != nil {
			t.Fatal(err)
		}
		c := wall.With("X-Signed-In", "yes")
		c.SetCookie(auth.PinCookieName, token)
		return c
	}
	lock := func(c *apitest.Client, locked bool) *http.Response {
		t.Helper()
		return apitest.Do(t, c, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: locked})
	}

	if session(wall).IsLocked {
		t.Fatal("a new screen is locked")
	}
	if got := change(wall); got != http.StatusOK {
		t.Fatalf("a change on an unlocked wall: %d", got)
	}

	// Only a parent locks it.
	apitest.WantStatus(t, lock(wall, true), http.StatusForbidden)
	apitest.WantStatus(t, lock(signedIn(philip.ID), true), http.StatusForbidden)
	events()
	resp := lock(signedIn(colton.ID), true)
	apitest.WantStatus(t, resp, http.StatusOK)
	if !apitest.Decode[wire.Session](t, resp).IsLocked {
		t.Fatal("the answer to locking does not say it is locked")
	}
	if got := events(); !slices.Equal(got, []string{"screen.lock.changed: session"}) {
		t.Fatalf("events after locking: %v", got)
	}

	// Locked: it still shows everything, and says it is locked.
	if !session(wall).IsLocked {
		t.Fatal("the wall does not know it is locked")
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/notices", nil), http.StatusOK)
	// It takes no change from the wall or from a child who has signed in...
	if got := change(wall); got != http.StatusLocked {
		t.Fatalf("a change on a locked wall: %d, want 423", got)
	}
	if got := change(signedIn(philip.ID)); got != http.StatusLocked {
		t.Fatalf("a child's change on a locked wall: %d, want 423", got)
	}
	// ...but a parent's goes through, and so does signing in and out.
	if got := change(signedIn(colton.ID)); got != http.StatusOK {
		t.Fatalf("a parent's change on a locked wall: %d", got)
	}
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PIN: "2468"}),
		http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)
	// A kid with no PIN can still tap their face, but the lock still takes
	// no change from them.
	var kidWithNoPIN int64
	for _, p := range ts.People(t) {
		if p.Role == auth.RoleKid && p.PinHash == nil && p.ID != philip.ID {
			kidWithNoPIN = p.ID
		}
	}
	byFace := wall.With("X-Signed-In", "by face")
	apitest.WantStatus(t, apitest.Do(t, byFace, http.MethodPost, "/api/v1/session/face",
		wire.StartFaceSession{PersonID: kidWithNoPIN}), http.StatusOK)
	if s := session(byFace); s.PersonID == nil || *s.PersonID != kidWithNoPIN || !s.IsLocked {
		t.Fatalf("a face on a locked wall: %+v", s)
	}
	if got := change(byFace); got != http.StatusLocked {
		t.Fatalf("a change by a kid's face on a locked wall: %d, want 423", got)
	}
	apitest.WantStatus(t, apitest.Do(t, byFace, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)
	// The lock is this screen's, not the house's.
	if got := change(other); got != http.StatusOK {
		t.Fatalf("a change on another screen: %d", got)
	}
	if session(other).IsLocked {
		t.Fatal("another screen says it is locked")
	}

	// A child cannot unlock it; a parent can, and then it is as it was.
	apitest.WantStatus(t, lock(signedIn(philip.ID), false), http.StatusForbidden)
	apitest.WantStatus(t, lock(wall, false), http.StatusForbidden)
	apitest.WantStatus(t, lock(signedIn(colton.ID), false), http.StatusOK)
	if session(wall).IsLocked {
		t.Fatal("the wall is still locked")
	}
	if got := change(wall); got != http.StatusOK {
		t.Fatalf("a change after unlocking: %d", got)
	}

	// There is no screen to lock behind a service token.
	apitest.WantStatus(t, lock(ts.AsService(t, "admin"), true), http.StatusConflict)
}
