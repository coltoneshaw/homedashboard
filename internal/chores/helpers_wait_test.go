package chores_test

// These two helpers also live in the star-ticks pull request (#646). When that
// is on main this file goes: the rebase deletes it.

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// lockedWith opens a screen, has a parent lock it, and returns a client of
// that screen with who signed in (0 for nobody).
func (w *world) lockedWith(t *testing.T, who int64) *apitest.Client {
	t.Helper()
	wall := w.env.AsDevice(t)
	open := func(id int64) *apitest.Client {
		token, _, err := w.env.Auth.OpenPinSession(t.Context(), wall.DeviceID, id)
		if err != nil {
			t.Fatal(err)
		}
		c := wall.With("X-Signed-In", "yes")
		c.SetCookie(auth.PinCookieName, token)
		return c
	}
	by := open(w.alex)
	apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	if who == 0 {
		return wall
	}
	return open(who)
}

// deactivate retires a person: they stay in the database and leave the family.
func (w *world) deactivate(t *testing.T, id int64) {
	t.Helper()
	db := w.env.DB
	p, err := db.PersonGet(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	err = db.InTx(t.Context(), func(tx store.Tx) error {
		_, err := db.PersonUpdateTx(t.Context(), tx, id, store.PersonParams{
			Name: p.Name, Initial: p.Initial, Color: p.Color, Role: p.Role, Birthday: p.Birthday,
			SSOSubject: p.SSOSubject, SortOrder: p.SortOrder, Active: false, BoardLocked: p.BoardLocked,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
