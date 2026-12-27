package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The weeks of the skip tests: March 10, 2027 is a Wednesday, and the goals
// start on Monday, January 4.
var (
	feb15 = dates.New(2027, 2, 15)
	feb22 = dates.New(2027, 2, 22)
)

// hitEveryWeekBut logs three days of every finished week of a weekly habit's
// track from its start, except the weeks named.
func hitEveryWeekBut(t *testing.T, w *world, track goals.TrackRow, except ...dates.Date) {
	t.Helper()
	for monday := goals.FixtureDay; monday.Before(march10.Monday()); monday = monday.AddDays(7) {
		if slices.Contains(except, monday) {
			continue
		}
		for d := range 3 {
			goals.Logged(t, w.db, track, monday.AddDays(d), quantity.Whole(1))
		}
	}
}

// yearMark is how the year grid of a goal's track marks the window that
// starts on a day, as a reader is sent it.
func yearMark(t *testing.T, c *apitest.Client, goalID int64, track int, from dates.Date) string {
	t.Helper()
	g := read[wire.GoalDetail](t, c, fmt.Sprintf("/api/v1/goal-series/%d?span=year", goalID))
	y := g.Tracks[track].Year
	if y == nil {
		t.Fatal("the track has no year")
	}
	for _, m := range y.Marks {
		if m.From == from.String() {
			return m.Mark
		}
	}
	t.Fatalf("no window starts on %s", from)
	return ""
}

func skipBody(goalID int64, on dates.Date) wire.GoalSkipInput {
	return wire.GoalSkipInput{GoalID: goalID, On: on.String()}
}

func TestSkippingAWindow(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db)
	hitEveryWeekBut(t, w, habit.Tracks[0], feb15)
	parent := w.parent(t)
	streak := func() int {
		return read[wire.GoalDetail](t, parent, fmt.Sprintf("/api/v1/goals/%d", habit.Goal.ID)).Tracks[0].Streak.Count
	}
	// Six weeks hit, then the miss: it ended a streak.
	if got := yearMark(t, parent, habit.Goal.ID, 0, feb15); got != "streak_ended" {
		t.Fatalf("the missed week reads %s", got)
	}
	before := streak()

	// A day midweek skips the whole week, after the fact.
	body := skipBody(habit.Goal.ID, feb15.AddDays(2))
	body.Reason = "Down with flu"
	resp := send(t, parent, http.MethodPost, "/api/v1/goal-skips", body)
	apitest.WantStatus(t, resp, http.StatusOK)
	made := apitest.Decode[wire.GoalSkip](t, resp)
	if made.FromOn != feb15.String() || made.ToOn != feb15.AddDays(6).String() || made.Kind != "skip" ||
		made.Reason != "Down with flu" || made.CreatedByID == nil || *made.CreatedByID != w.alex.ID {
		t.Errorf("the skip = %+v", made)
	}
	if got := yearMark(t, parent, habit.Goal.ID, 0, feb15); got != "skipped" {
		t.Errorf("the skipped week reads %s", got)
	}
	if after := streak(); after <= before {
		t.Errorf("the streak is %d after the skip and %d before: it should run through the skipped week", after, before)
	}

	// Undo puts the miss back.
	apitest.WantStatus(t, send(t, parent, http.MethodDelete, fmt.Sprintf("/api/v1/goal-skips/%d", made.ID), nil), http.StatusNoContent)
	if got := yearMark(t, parent, habit.Goal.ID, 0, feb15); got != "streak_ended" {
		t.Errorf("after undo the week reads %s", got)
	}
	if got := streak(); got != before {
		t.Errorf("after undo the streak is %d, want %d", got, before)
	}
}

func TestSkipRefusals(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("r", 81)
	for _, tc := range []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		body   func(w *world, g map[string]int64) wire.GoalSkipInput
		status int
		want   string
	}{
		{
			"a kid", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.fi.ID) },
			func(_ *world, g map[string]int64) wire.GoalSkipInput { return skipBody(g["each"], feb15) },
			http.StatusForbidden, "This needs a parent.",
		},
		{
			"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.wall(t) },
			func(_ *world, g map[string]int64) wire.GoalSkipInput { return skipBody(g["each"], feb15) },
			http.StatusForbidden, "",
		},
		{
			"a kid-locked wall", func(w *world, t *testing.T) *apitest.Client { return lockedWall(t, w) },
			func(_ *world, g map[string]int64) wire.GoalSkipInput { return skipBody(g["each"], feb15) },
			http.StatusLocked, "",
		},
		{
			"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") },
			func(_ *world, g map[string]int64) wire.GoalSkipInput { return skipBody(g["each"], feb15) },
			http.StatusForbidden, "",
		},
		{
			"a write token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "write") },
			func(_ *world, g map[string]int64) wire.GoalSkipInput { return skipBody(g["each"], feb15) },
			http.StatusForbidden, "This needs a parent.",
		},
		{
			"a kid, a goal they may not see", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.fi.ID) },
			func(_ *world, g map[string]int64) wire.GoalSkipInput { return skipBody(g["hidden"], feb15) },
			http.StatusNotFound, "",
		},
		{
			"a closed goal", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) },
			func(_ *world, g map[string]int64) wire.GoalSkipInput { return skipBody(g["closed"], feb15) },
			http.StatusConflict, "This goal is closed.",
		},
		{
			"an ended goal", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) },
			func(_ *world, g map[string]int64) wire.GoalSkipInput { return skipBody(g["ended"], feb15) },
			http.StatusConflict, "This goal has ended.",
		},
		{
			"a goal with no window", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) },
			func(_ *world, g map[string]int64) wire.GoalSkipInput { return skipBody(g["countdown"], feb15) },
			http.StatusUnprocessableEntity, "This goal has no week or month to skip.",
		},
		{
			"before the goal began", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) },
			func(_ *world, g map[string]int64) wire.GoalSkipInput {
				return skipBody(g["each"], goals.FixtureDay.AddDays(-7))
			},
			http.StatusUnprocessableEntity, "That is before this goal began.",
		},
		{
			"a person on a shared number", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) },
			func(w *world, g map[string]int64) wire.GoalSkipInput {
				b := skipBody(g["shared"], feb15)
				b.PersonID = &w.fi.ID
				return b
			},
			http.StatusUnprocessableEntity, "That person is not one this goal is for.",
		},
		{
			"a person not on the goal", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) },
			func(w *world, g map[string]int64) wire.GoalSkipInput {
				b := skipBody(g["each"], feb15)
				b.PersonID = &w.jo.ID
				return b
			},
			http.StatusUnprocessableEntity, "That person is not one this goal is for.",
		},
		{
			"a reason too long", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) },
			func(_ *world, g map[string]int64) wire.GoalSkipInput {
				b := skipBody(g["each"], feb15)
				b.Reason = long
				return b
			},
			http.StatusUnprocessableEntity, "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			box, kept := goals.AContainer(t, w.db), goals.AContainer(t, w.db)
			made := map[string]int64{
				"each":      goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi, w.wren)).Goal.ID,
				"shared":    goals.AHabit(t, w.db, goals.PlacedIn(box), goals.SharedBy(w.fi, w.wren)).Goal.ID,
				"hidden":    goals.AHabit(t, w.db, goals.PlacedIn(kept)).Goal.ID,
				"closed":    goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ClosedOn(march10, "missed")).Goal.ID,
				"countdown": goals.ACountdown(t, w.db, goals.PlacedIn(box)).Goal.ID,
			}
			made["ended"] = goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.wren)).Goal.ID
			w.makeActive(t, w.wren, false)
			w.forParents(t, goals.ContainerThing(kept.ID))
			resp := send(t, tc.client(w, t), http.MethodPost, "/api/v1/goal-skips", tc.body(w, made))
			if tc.want == "" {
				apitest.WantStatus(t, resp, tc.status)
				return
			}
			if got := apitest.WantProblem(t, resp, tc.status); got != tc.want {
				t.Errorf("refused with %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSkippingForAnInactivePersonIsRefused(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	each := goals.AHabit(t, w.db, goals.ForEach(w.fi, w.wren))
	setInactive(t, w.db, w.wren.ID)
	body := skipBody(each.Goal.ID, feb15)
	body.PersonID = &w.wren.ID
	if got := apitest.WantProblem(t, send(t, w.parent(t), http.MethodPost, "/api/v1/goal-skips", body), http.StatusConflict); got != "That person is not here any more." {
		t.Errorf("refused with %q", got)
	}
}

func TestSkippingTheSameWindowTwice(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db)
	parent := w.parent(t)
	statuses := make([]int, 6)
	var wg sync.WaitGroup
	for i := range statuses {
		wg.Go(func() {
			resp := send(t, parent, http.MethodPost, "/api/v1/goal-skips", skipBody(habit.Goal.ID, feb15.AddDays(i)))
			statuses[i] = resp.StatusCode
			_ = resp.Body.Close()
		})
	}
	wg.Wait()
	slices.Sort(statuses)
	if want := []int{200, 409, 409, 409, 409, 409}; !slices.Equal(statuses, want) {
		t.Errorf("six skips of one week at once answered %v, want one made and the rest refused", statuses)
	}
	got := read[wire.GoalSkipList](t, parent, fmt.Sprintf("/api/v1/goal-skips?goalId=%d", habit.Goal.ID)).Skips
	if len(got) != 1 {
		t.Errorf("%d skips stored, want 1", len(got))
	}
}

func TestWhatEachReaderIsSentOfASkip(t *testing.T) {
	t.Parallel()
	for _, r := range []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		parent bool
	}{
		{"a parent", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) }, true},
		{"Fi, a kid", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, false},
		{"Wren, a kid", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.wren.ID) }, false},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.wall(t) }, false},
		{"a kid-locked wall", func(w *world, t *testing.T) *apitest.Client { return lockedWall(t, w) }, false},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, false},
	} {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			box, kept := goals.AContainer(t, w.db), goals.AContainer(t, w.db)
			each := goals.AHabit(t, w.db, goals.PlacedIn(box), goals.ForEach(w.fi, w.wren, w.jo))
			hidden := goals.AHabit(t, w.db, goals.PlacedIn(kept))
			parent := w.parent(t)
			for _, b := range []wire.GoalSkipInput{
				{GoalID: each.Goal.ID, On: feb15.String(), Reason: "Away at camp", PersonID: &w.fi.ID},
				{GoalID: each.Goal.ID, On: feb22.String(), PersonID: &w.jo.ID},
				{GoalID: hidden.Goal.ID, On: feb15.String()},
			} {
				apitest.WantStatus(t, send(t, parent, http.MethodPost, "/api/v1/goal-skips", b), http.StatusOK)
			}
			setInactive(t, w.db, w.jo.ID)
			w.forParents(t, goals.ContainerThing(kept.ID))
			c := r.client(w, t)

			listed := read[wire.GoalSkipList](t, c, fmt.Sprintf("/api/v1/goal-skips?goalId=%d", each.Goal.ID)).Skips
			detail := read[wire.GoalDetail](t, c, fmt.Sprintf("/api/v1/goals/%d", each.Goal.ID)).Skips
			for name, skips := range map[string][]wire.GoalSkip{"the list": listed, "the goal": detail} {
				if len(skips) != 1 || skips[0].PersonID == nil || *skips[0].PersonID != w.fi.ID {
					t.Fatalf("%s holds %+v, want Fi's skip alone (Jo is not active)", name, skips)
				}
				if shown := skips[0].Reason != ""; shown != r.parent {
					t.Errorf("%s sends the reason: %v, want %v", name, shown, r.parent)
				}
			}
			want := http.StatusOK
			if !r.parent {
				want = http.StatusNotFound
			}
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, fmt.Sprintf("/api/v1/goal-skips?goalId=%d", hidden.Goal.ID), nil), want)
		})
	}
}

func TestUndoingASkip(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		client func(w *world, t *testing.T) *apitest.Client
		hidden bool
		status int
	}{
		{"a parent", func(w *world, t *testing.T) *apitest.Client { return w.parent(t) }, false, http.StatusNoContent},
		{"a kid", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, false, http.StatusForbidden},
		{"the bare wall", func(w *world, t *testing.T) *apitest.Client { return w.wall(t) }, false, http.StatusForbidden},
		{"a read token", func(w *world, t *testing.T) *apitest.Client { return w.env.AsService(t, "read") }, false, http.StatusForbidden},
		{"a kid, a goal they may not see", func(w *world, t *testing.T) *apitest.Client { return w.env.AsPerson(t, w.fi.ID) }, true, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			box := goals.AContainer(t, w.db)
			habit := goals.AHabit(t, w.db, goals.PlacedIn(box))
			resp := send(t, w.parent(t), http.MethodPost, "/api/v1/goal-skips", skipBody(habit.Goal.ID, feb15))
			apitest.WantStatus(t, resp, http.StatusOK)
			made := apitest.Decode[wire.GoalSkip](t, resp)
			if tc.hidden {
				w.forParents(t, goals.ContainerThing(box.ID))
			}
			apitest.WantStatus(t, send(t, tc.client(w, t), http.MethodDelete, fmt.Sprintf("/api/v1/goal-skips/%d", made.ID), nil), tc.status)
			left := read[wire.GoalSkipList](t, w.parent(t), fmt.Sprintf("/api/v1/goal-skips?goalId=%d", habit.Goal.ID)).Skips
			if gone := len(left) == 0; gone != (tc.status == http.StatusNoContent) {
				t.Errorf("skips left: %+v", left)
			}
		})
	}
}

// lockedWall is a wall a parent has locked, with nobody signed in.
func lockedWall(t *testing.T, w *world) *apitest.Client {
	t.Helper()
	if err := w.env.Auth.SetPIN(t.Context(), w.alex.ID, "2468"); err != nil {
		t.Fatal(err)
	}
	wall := w.env.AsDevice(t)
	token, _, err := w.env.Auth.OpenPinSession(t.Context(), wall.DeviceID, w.alex.ID)
	if err != nil {
		t.Fatal(err)
	}
	parent := wall.With("X-Signed-In", "yes")
	parent.SetCookie(auth.PinCookieName, token)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	return wall
}

// A reason is kept without control or direction marks.
func TestASkipsReasonIsCleaned(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	habit := goals.AHabit(t, w.db)
	body := skipBody(habit.Goal.ID, feb15)
	body.Reason = " \u202eSick\u0000 day\u200f "
	resp := send(t, w.parent(t), http.MethodPost, "/api/v1/goal-skips", body)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.GoalSkip](t, resp).Reason; got != "Sick day" {
		t.Errorf("the reason kept is %q", got)
	}
}
