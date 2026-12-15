package httpapi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Kid lock: a locked screen shows everything and takes no change without a
// parent, until a parent unlocks it.
func TestKidLock(t *testing.T) {
	ts := newTestServer(t)
	colton, philip := ts.person(t, "Colton"), ts.person(t, "Philip")
	if err := ts.Auth.SetPIN(t.Context(), philip.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	wall := ts.asDevice(t)
	other := ts.asDevice(t)
	events := ts.published(t)

	session := func(c *testClient) wire.Session {
		t.Helper()
		resp := do(t, c, http.MethodGet, "/api/v1/session", nil)
		wantStatus(t, resp, http.StatusOK)
		return decode[wire.Session](t, resp)
	}
	// A change anyone at the wall may make: putting a notice up.
	change := func(c *testClient) int {
		t.Helper()
		return do(t, c, http.MethodPost, "/api/v1/notices", wire.NoticeInput{
			Type: "house.garage", Kind: "standing", Level: "attention", Title: "The garage is open",
		}).StatusCode
	}
	// signedIn is the wall with that person's PIN session on it.
	signedIn := func(personID int64) *testClient {
		t.Helper()
		token, _, err := ts.Auth.OpenPinSession(t.Context(), wall.DeviceID, personID)
		if err != nil {
			t.Fatal(err)
		}
		c := wall.with("X-Signed-In", "yes")
		c.cookies[auth.PinCookieName] = token
		return c
	}
	lock := func(c *testClient, locked bool) *http.Response {
		t.Helper()
		return do(t, c, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: locked})
	}

	if session(wall).IsLocked {
		t.Fatal("a new screen is locked")
	}
	if got := change(wall); got != http.StatusOK {
		t.Fatalf("a change on an unlocked wall: %d", got)
	}

	// Only a parent locks it.
	wantStatus(t, lock(wall, true), http.StatusForbidden)
	wantStatus(t, lock(signedIn(philip.ID), true), http.StatusForbidden)
	events()
	resp := lock(signedIn(colton.ID), true)
	wantStatus(t, resp, http.StatusOK)
	if !decode[wire.Session](t, resp).IsLocked {
		t.Fatal("the answer to locking does not say it is locked")
	}
	if got := events(); !slices.Equal(got, []string{"screen.lock.changed: session"}) {
		t.Fatalf("events after locking: %v", got)
	}

	// Locked: it still shows everything, and says it is locked.
	if !session(wall).IsLocked {
		t.Fatal("the wall does not know it is locked")
	}
	wantStatus(t, do(t, wall, http.MethodGet, "/api/v1/notices", nil), http.StatusOK)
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
	wantStatus(t, do(t, wall, http.MethodPost, "/api/v1/session/pin", wire.StartPinSession{PersonID: philip.ID, PIN: "2468"}),
		http.StatusOK)
	wantStatus(t, do(t, wall, http.MethodDelete, "/api/v1/session/pin", nil), http.StatusNoContent)
	// The lock is this screen's, not the house's.
	if got := change(other); got != http.StatusOK {
		t.Fatalf("a change on another screen: %d", got)
	}
	if session(other).IsLocked {
		t.Fatal("another screen says it is locked")
	}

	// A child cannot unlock it; a parent can, and then it is as it was.
	wantStatus(t, lock(signedIn(philip.ID), false), http.StatusForbidden)
	wantStatus(t, lock(wall, false), http.StatusForbidden)
	wantStatus(t, lock(signedIn(colton.ID), false), http.StatusOK)
	if session(wall).IsLocked {
		t.Fatal("the wall is still locked")
	}
	if got := change(wall); got != http.StatusOK {
		t.Fatalf("a change after unlocking: %d", got)
	}

	// There is no screen to lock behind a service token.
	wantStatus(t, lock(ts.asService(t, "admin"), true), http.StatusConflict)
}
