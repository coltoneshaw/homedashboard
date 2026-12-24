package chores_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// person finds one person's row on a board.
func person(t *testing.T, b wire.ChoresBoard, id int64) wire.ChorePerson {
	t.Helper()
	for _, p := range b.People {
		if p.PersonID == id {
			return p
		}
	}
	t.Fatalf("person %d is not on the board", id)
	return wire.ChorePerson{}
}

// hideRace shows one person's race to the parents only.
func (w *world) hideRace(t *testing.T, id int64) {
	t.Helper()
	rule := apitest.Do(t, w.parent, http.MethodPut, "/api/v1/visibility/"+url.PathEscape("chores.race."+strconv.FormatInt(id, 10)),
		wire.VisibilityInput{Audience: "parents"})
	apitest.WantStatus(t, rule, http.StatusOK)
}

func ptr[T any](v T) *T { return &v }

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

func TestLeftTodayCountsTheOpenJobsDueNow(t *testing.T) {
	t.Parallel()
	// The clock is Monday 14 December.
	tests := []struct {
		name  string
		build func(t *testing.T, w *world)
		want  int
	}{
		{"an open daily job", func(t *testing.T, w *world) { w.owned(t, w.fiID, "daily", 1) }, 1},
		{"a done daily job", func(t *testing.T, w *world) {
			tick(t, w.parent, w.owned(t, w.fiID, "daily", 1), "2026-12-14", nil, http.StatusOK)
		}, 0},
		{"a weekly job with no day is later in the week", func(t *testing.T, w *world) { w.owned(t, w.fiID, "weekly", 1) }, 0},
		{"a weekly job due today", func(t *testing.T, w *world) {
			w.job(t, wire.ChoreJobInput{Title: "Bins", Cadence: "weekly", PersonID: &w.fiID, Stars: 2, DayPart: "anytime", DueWeekday: ptr(1)})
		}, 1},
		{"a monthly job is not due today", func(t *testing.T, w *world) { w.owned(t, w.fiID, "monthly", 3) }, 0},
		{"two daily jobs and one weekly", func(t *testing.T, w *world) {
			w.owned(t, w.fiID, "daily", 1)
			w.owned(t, w.fiID, "daily", 1)
			w.owned(t, w.fiID, "weekly", 1)
		}, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			tc.build(t, w)
			if got := person(t, w.board(t, w.parent, ""), w.fiID).LeftToday; got != tc.want {
				t.Fatalf("leftToday = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestBehindNextAndTheChangeOnLastWeek(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		query     string
		who       func(w *world) int64
		behind    *wire.ChoreAhead // nil: none; PersonID 0 is filled with Wren
		change    int
		hasChange bool
	}{
		{"second place is behind the leader", "", func(w *world) int64 { return w.fiID }, &wire.ChoreAhead{Stars: 3}, -3, true},
		{"first place has nobody ahead", "", func(w *world) int64 { return w.wrenID }, nil, 3, true},
		{"a tie has nobody ahead", "?date=2026-12-01", func(w *world) int64 { return w.fiID }, nil, 3, true},
		{"a week nobody earned has nobody ahead", "?date=2026-11-25", func(w *world) int64 { return w.wrenID }, nil, -3, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := raceWorld(t)
			p := person(t, w.board(t, w.parent, tc.query), tc.who(w))
			switch {
			case tc.behind == nil && p.BehindNext != nil:
				t.Fatalf("behindNext = %+v, want none", p.BehindNext)
			case tc.behind != nil && (p.BehindNext == nil || p.BehindNext.PersonID != w.wrenID || p.BehindNext.Stars != tc.behind.Stars):
				t.Fatalf("behindNext = %+v, want Wren by %d", p.BehindNext, tc.behind.Stars)
			}
			if p.StarsChange == nil || *p.StarsChange != tc.change {
				t.Fatalf("starsChange = %v, want %d", intPtr(p.StarsChange), tc.change)
			}
		})
	}
}

// Who is named by the race, and by what: a reader who may not see a person's
// race gets none of the three fields on their row, and never reads a hidden
// person as the one ahead.
func TestTheRaceFieldsFollowWhoMaySeeTheRace(t *testing.T) {
	t.Parallel()
	type reader struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		// sees is whether this reader may see the race of the hidden person.
		sees bool
	}
	readers := []reader{
		{"a parent", func(w *world, _ *testing.T) *apitest.Client { return w.parent }, true},
		{"the kid whose race it is", func(w *world, _ *testing.T) *apitest.Client { return w.fi }, false},
		{"a sibling", func(w *world, _ *testing.T) *apitest.Client { return w.wren }, false},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.env.AsDevice(t) }, false},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, false},
		{"a write token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") }, false},
	}
	hidden := []struct {
		name   string
		hide   func(w *world) int64
		row    func(w *world) int64 // whose row is read
		behind bool                 // a parent reads behindNext on it
	}{
		{"Fi's race is hidden", func(w *world) int64 { return w.fiID }, func(w *world) int64 { return w.fiID }, true},
		{"Wren, who is ahead, is hidden", func(w *world) int64 { return w.wrenID }, func(w *world) int64 { return w.fiID }, true},
	}
	for _, h := range hidden {
		for _, r := range readers {
			t.Run(h.name+", read by "+r.name, func(t *testing.T) {
				t.Parallel()
				w := raceWorld(t)
				w.hideRace(t, h.hide(w))
				resp := apitest.Do(t, r.client(w, t), http.MethodGet, "/api/v1/chores", nil)
				apitest.WantStatus(t, resp, http.StatusOK)
				p := person(t, apitest.Decode[wire.ChoresBoard](t, resp), h.row(w))
				if r.sees {
					if p.StarsChange == nil || p.BehindNext == nil || p.BehindNext.PersonID != w.wrenID {
						t.Fatalf("a parent reads Fi's row as %+v", p)
					}
					return
				}
				// Fi's own row goes when Fi is hidden; when Wren is hidden,
				// Fi's row keeps its change but never names Wren.
				if h.hide(w) == h.row(w) && (p.StarsChange != nil || p.BehindNext != nil || p.StarsThisWeek != nil) {
					t.Fatalf("a hidden race sent starsChange %v, behindNext %+v", intPtr(p.StarsChange), p.BehindNext)
				}
				if p.BehindNext != nil {
					t.Fatalf("behindNext names %+v, a person the reader may not see", p.BehindNext)
				}
			})
		}
	}
}

func TestBehindNextNeverNamesAnInactivePerson(t *testing.T) {
	t.Parallel()
	w := raceWorld(t)
	w.deactivate(t, w.wrenID)
	b := w.board(t, w.parent, "")
	for _, p := range b.People {
		if p.PersonID == w.wrenID {
			t.Fatalf("an inactive person is on the board: %+v", p)
		}
	}
	if fi := person(t, b, w.fiID); fi.BehindNext != nil {
		t.Fatalf("behindNext names %+v, an inactive person", fi.BehindNext)
	}
}
