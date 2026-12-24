package chores_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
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

// canTick on a person's row and the tick route say the same, for every
// reader and every row, with kid lock off: where it is true the route takes the
// tick, where it is false the route refuses. A locked screen is the next test. The one row that differs on purpose is a screen
// with nobody signed in: canTick is true because the screen then asks which
// of you, and the route answers that question itself.
func TestCanTickIsWhatTheTickRouteDoes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		// can is canTick on Fi's row and on Wren's.
		fi, wren bool
		// status is the tick route's answer on Fi's job and on Wren's.
		fiStatus, wrenStatus int
	}{
		{"a parent", func(w *world, _ *testing.T) *apitest.Client { return w.parent }, true, true, 200, 200},
		{"Fi on their own row and a sibling's", func(w *world, _ *testing.T) *apitest.Client { return w.fi }, true, false, 200, 403},
		{"Wren on their own row and a sibling's", func(w *world, _ *testing.T) *apitest.Client { return w.wren }, false, true, 403, 200},
		{"the bare wall asks who first", func(w *world, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }, true, true, 409, 409},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, false, false, 403, 403},
		{"a write token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") }, false, false, 403, 403},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			fiJob, wrenJob := w.owned(t, w.fiID, "weekly", 2), w.owned(t, w.wrenID, "weekly", 2)
			c := tc.client(w, t)
			b := w.board(t, c, "")
			for _, row := range []struct {
				who    int64
				job    int64
				can    bool
				status int
			}{
				{w.fiID, fiJob, tc.fi, tc.fiStatus},
				{w.wrenID, wrenJob, tc.wren, tc.wrenStatus},
			} {
				if got := person(t, b, row.who).CanTick; got != row.can {
					t.Errorf("canTick on %d's row = %v, want %v", row.who, got, row.can)
				}
				resp := apitest.Do(t, c, http.MethodPut, donePath(row.job, "2026-12-14"), nil)
				apitest.WantStatus(t, resp, row.status)
				// Apart from the bare wall, true is exactly what the route takes.
				if row.status != http.StatusConflict && row.can != (row.status == http.StatusOK) {
					t.Errorf("canTick %v on %d's row but the route answered %d", row.can, row.who, row.status)
				}
			}
		})
	}
}

// Kid lock is the platform's, not canTick's: a locked screen answers 423 to a
// tick before the handler runs, whoever is signed in and whatever canTick says,
// and the board still says who could tick once a parent has unlocked it. A
// parent signed in on a locked screen is not stopped.
func TestKidLockIsNotPartOfCanTick(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		// canTick on Fi's row and on Wren's, the same as with the screen unlocked.
		fi, wren bool
		status   int
	}{
		{"nobody signed in", func(w *world, t *testing.T) *apitest.Client { return w.lockedWith(t, 0) }, true, true, http.StatusLocked},
		{"Fi", func(w *world, t *testing.T) *apitest.Client { return w.lockedWith(t, w.fiID) }, true, false, http.StatusLocked},
		{"Wren", func(w *world, t *testing.T) *apitest.Client { return w.lockedWith(t, w.wrenID) }, false, true, http.StatusLocked},
		{"a parent", func(w *world, t *testing.T) *apitest.Client { return w.lockedWith(t, w.alex) }, true, true, http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			fiJob, wrenJob := w.owned(t, w.fiID, "weekly", 2), w.owned(t, w.wrenID, "weekly", 2)
			c := tc.client(w, t)
			b := w.board(t, c, "")
			if got := person(t, b, w.fiID).CanTick; got != tc.fi {
				t.Errorf("canTick on Fi's row = %v, want %v", got, tc.fi)
			}
			if got := person(t, b, w.wrenID).CanTick; got != tc.wren {
				t.Errorf("canTick on Wren's row = %v, want %v", got, tc.wren)
			}
			for _, job := range []int64{fiJob, wrenJob} {
				apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, donePath(job, "2026-12-14"), nil), tc.status)
			}
			if n := len(w.allTicks(t)); tc.status == http.StatusLocked && n != 0 {
				t.Fatalf("%d ticks were written on a locked screen", n)
			}
		})
	}
}
