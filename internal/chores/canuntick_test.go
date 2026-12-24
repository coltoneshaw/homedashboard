package chores_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// itemOn finds one job on a board, in a person's jobs or among the grabs.
func itemOn(t *testing.T, b wire.ChoresBoard, id int64) wire.ChoreItem {
	t.Helper()
	for _, p := range b.People {
		for _, it := range p.Jobs {
			if it.ID == id {
				return it
			}
		}
	}
	for _, it := range b.Grabs {
		if it.ID == id {
			return it
		}
	}
	t.Fatalf("job %d is not on the board", id)
	return wire.ChoreItem{}
}

// canUntickWorld has, on Tuesday 15 December, done jobs of every kind: Fi's
// ticked yesterday and today, grabs done by Fi, by a parent and by Wren, and
// one job nobody has done.
type canUntickWorld struct {
	*world
	earlier, today, grabFi, grabParent, grabWren, open int64
}

func newCanUntickWorld(t *testing.T) canUntickWorld {
	t.Helper()
	w := newWorld(t)
	k := canUntickWorld{world: w}
	k.earlier = w.owned(t, w.fiID, "weekly", 2)
	k.today = w.owned(t, w.fiID, "weekly", 2)
	k.open = w.owned(t, w.fiID, "weekly", 2)
	k.grabFi, k.grabParent, k.grabWren = w.grab(t, "weekly", 1), w.grab(t, "weekly", 1), w.grab(t, "weekly", 1)
	tick(t, w.parent, k.earlier, "", nil, http.StatusOK)
	w.advance(t, day)
	tick(t, w.parent, k.today, "", nil, http.StatusOK)
	tick(t, w.parent, k.grabFi, "", &wire.ChoreTickInput{PersonID: &w.fiID}, http.StatusOK)
	tick(t, w.parent, k.grabParent, "", nil, http.StatusOK)
	tick(t, w.parent, k.grabWren, "", &wire.ChoreTickInput{PersonID: &w.wrenID}, http.StatusOK)
	return k
}

// canUntick on a job and the un-tick route say the same, for every reader and
// every kind of done job: where it is true the route takes the tick back,
// where it is false the route refuses. A screen with nobody signed in is told
// yes and the route asks who first: the one row that differs on purpose.
func TestCanUntickIsWhatTheUntickRouteDoes(t *testing.T) {
	t.Parallel()
	const face = http.StatusConflict // "Tap your face first." at a screen with nobody
	type want struct {
		can    bool
		status int
	}
	// Per job, in order: parent, Fi, Wren, the bare wall, a read token, a write token.
	readers := []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
	}{
		{"a parent", func(w *world, _ *testing.T) *apitest.Client { return w.parent }},
		{"Fi", func(w *world, _ *testing.T) *apitest.Client { return w.fi }},
		{"Wren", func(w *world, _ *testing.T) *apitest.Client { return w.wren }},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }},
		{"a write token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") }},
	}
	rows := []struct {
		name string
		job  func(k canUntickWorld) int64
		// want is one per reader, in the order above.
		want [6]want
	}{
		{"Fi's own job done today", func(k canUntickWorld) int64 { return k.today }, [6]want{
			{true, 200}, {true, 200}, {false, 403}, {true, face}, {false, 403}, {false, 403},
		}},
		{"Fi's own job done yesterday", func(k canUntickWorld) int64 { return k.earlier }, [6]want{
			{true, 200}, {false, 409}, {false, 403}, {true, face}, {false, 403}, {false, 403},
		}},
		{"a grab Fi did today", func(k canUntickWorld) int64 { return k.grabFi }, [6]want{
			{true, 200}, {true, 200}, {false, 403}, {true, face}, {false, 403}, {false, 403},
		}},
		{"a grab a parent did today", func(k canUntickWorld) int64 { return k.grabParent }, [6]want{
			{true, 200}, {false, 403}, {false, 403}, {true, face}, {false, 403}, {false, 403},
		}},
		{"a grab Wren did today", func(k canUntickWorld) int64 { return k.grabWren }, [6]want{
			{true, 200}, {false, 403}, {true, 200}, {true, face}, {false, 403}, {false, 403},
		}},
	}
	for _, rd := range readers {
		for _, row := range rows {
			t.Run(rd.name+", "+row.name, func(t *testing.T) {
				t.Parallel()
				k := newCanUntickWorld(t)
				c := rd.client(k.world, t)
				idx := map[string]int{"a parent": 0, "Fi": 1, "Wren": 2, "the bare wall": 3, "a read token": 4, "a write token": 5}[rd.name]
				w := row.want[idx]
				job := row.job(k)
				if got := itemOn(t, k.board(t, c, ""), job).CanUntick; got != w.can {
					t.Errorf("canUntick = %v, want %v", got, w.can)
				}
				resp := apitest.Do(t, c, http.MethodDelete, donePath(job, ""), nil)
				apitest.WantStatus(t, resp, w.status)
				// Apart from a screen asking who first, true is what the route takes.
				if w.status != face && w.can != (w.status == http.StatusOK) {
					t.Errorf("canUntick %v but the route answered %d", w.can, w.status)
				}
			})
		}
	}
}

// A job that is not done has nothing to take back, for every reader; the
// answers to a tick and an un-tick carry the flag of the job as it now is.
func TestCanUntickIsFalseUntilTheJobIsDoneAndFollowsIt(t *testing.T) {
	t.Parallel()
	k := newCanUntickWorld(t)
	for name, c := range map[string]*apitest.Client{"a parent": k.parent, "Fi": k.fi, "the bare wall": k.env.AsDevice(t)} {
		if itemOn(t, k.board(t, c, ""), k.open).CanUntick {
			t.Errorf("%s: an open job can be taken back", name)
		}
	}
	done := tick(t, k.fi, k.open, "", nil, http.StatusOK)
	if !done.Item.IsDone || !done.Item.CanUntick {
		t.Fatalf("after Fi ticks it: %+v", done.Item)
	}
	undone := untick(t, k.fi, k.open, "", http.StatusOK)
	if undone.Item.IsDone || undone.Item.CanUntick {
		t.Fatalf("after Fi takes it back: %+v", undone.Item)
	}
}

// Kid lock is the platform's: a locked screen answers 423 to an un-tick, and
// canUntick says the same as on an unlocked one.
func TestCanUntickIgnoresKidLock(t *testing.T) {
	t.Parallel()
	k := newCanUntickWorld(t)
	c := k.lockedWith(t, 0)
	if !itemOn(t, k.board(t, c, ""), k.today).CanUntick {
		t.Fatal("a locked screen with nobody signed in is told no")
	}
	apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, donePath(k.today, ""), nil), http.StatusLocked)
}
