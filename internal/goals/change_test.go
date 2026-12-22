package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// habitBody is the whole input of the household habit the fixtures make
// (aHabit), with the keys of with laid over it.
func habitBody(title string, with body) body {
	g := body{
		"title": title, "typeKey": "habit", "frame": "repeating", "period": "week", "startOn": "2027-01-04",
		"audience": "household", "tracking": "shared", "targets": []body{{"targetMilli": 3000}},
	}
	for k, v := range with {
		if v == nil {
			delete(g, k)
			continue
		}
		g[k] = v
	}
	return g
}

func goalPath(id int64) string { return fmt.Sprintf("/api/v1/goals/%d", id) }

func recordMarks(t *testing.T, g wire.GoalDetail) []wire.GoalMark {
	t.Helper()
	if len(g.Tracks) == 0 || g.Tracks[0].Record == nil {
		t.Fatal("the goal has no record")
	}
	return g.Tracks[0].Record.Marks
}

func TestAChangeKeepsEarlierDaysAsTheyWere(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 1, 31))
	h := goals.AHabit(t, w.db, goals.StartingOn(dates.New(2027, 1, 4)))
	// Three days in each of the four weeks of January, and three in the week of 1 February.
	for _, monday := range []dates.Date{dates.New(2027, 1, 4), dates.New(2027, 1, 11), dates.New(2027, 1, 18), dates.New(2027, 1, 25), dates.New(2027, 2, 1)} {
		for d := range 3 {
			goals.Logged(t, w.db, h.Tracks[0], monday.AddDays(d), quantity.Whole(1))
		}
	}
	alex := w.parent(t)
	first := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(h.Goal.ID), nil, http.StatusOK)
	if got := recordMarks(t, first)[0].Outcome; got != "hit" {
		t.Fatalf("the first week of January reads %q before the change, want hit", got)
	}

	w.setToday(dates.New(2027, 2, 1))
	alex = w.parent(t)
	in := habitBody(h.Goal.Title, body{
		"targets": []body{{"targetMilli": 4000}}, "reason": "Ready for more", "effectiveOn": "2027-02-01",
	})
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(h.Goal.ID), in, http.StatusOK)

	for _, day := range []dates.Date{dates.New(2027, 1, 31), dates.New(2027, 2, 14)} {
		w.setToday(day)
		alex = w.parent(t)
		got := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(h.Goal.ID), nil, http.StatusOK)
		marks := recordMarks(t, got)
		for i := range 3 {
			if marks[i].Outcome != "hit" {
				t.Errorf("on %s the week %s reads %q, want hit as it did", day, marks[i].From, marks[i].Outcome)
			}
		}
		if day == dates.New(2027, 2, 14) {
			// Three days in the week of 1 February was a hit at 3 and is a miss at 4.
			var feb string
			for _, m := range marks {
				if m.From == "2027-02-01" {
					feb = m.Outcome
				}
			}
			if feb != "missed" {
				t.Errorf("the week of 1 February reads %q against 4 a week, want missed", feb)
			}
		}
	}
	got := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(h.Goal.ID), nil, http.StatusOK)
	if len(got.Revisions) != 1 {
		t.Fatalf("%d revisions, want 1", len(got.Revisions))
	}
	r := got.Revisions[0]
	if r.Field != "target_milli" || r.OldMilli == nil || *r.OldMilli != 3000 || r.NewMilli == nil || *r.NewMilli != 4000 ||
		r.Reason != "Ready for more" || r.ByID == nil || *r.ByID != w.alex.ID || r.EffectiveOn != "2027-02-01" {
		t.Errorf("the revision is %+v, want target 3000 to 4000 by Alex with the reason", r)
	}
}

func TestWhatIsAnEditAndWhatIsAReplacement(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 1))
	h := goals.AHabit(t, w.db, goals.StartingOn(dates.New(2027, 1, 4)))
	alex := w.parent(t)
	path := goalPath(h.Goal.ID)

	// At once, with no history.
	got := send[wire.GoalDetail](t, alex, http.MethodPut, path, habitBody("Outside more", body{"why": "Fresh air", "shortTitle": "Out"}), http.StatusOK)
	if got.Title != "Outside more" || got.Why != "Fresh air" || len(got.Revisions) != 0 {
		t.Errorf("an edit of words reads title %q why %q with %d revisions, want none", got.Title, got.Why, len(got.Revisions))
	}

	// Dated, without a reason or a day.
	for name, in := range map[string]body{
		"target":   habitBody("Outside more", body{"targets": []body{{"targetMilli": 5000}}}),
		"period":   habitBody("Outside more", body{"period": "month"}),
		"due":      habitBody("Outside more", body{"dueOn": "2027-06-30"}),
		"weekdays": habitBody("Outside more", body{"weekdays": 5, "rhythm": "each"}),
	} {
		if got := problem(t, alex, http.MethodPut, path, in, http.StatusUnprocessableEntity); got != "Say why, and from which day, this changes." {
			t.Errorf("a change of the %s with no reason says %q", name, got)
		}
	}
	// A change that takes effect before the goal started.
	if got := problem(t, alex, http.MethodPut, path, habitBody("Outside more", body{
		"targets": []body{{"targetMilli": 5000}}, "reason": "x", "effectiveOn": "2026-12-01",
	}), http.StatusUnprocessableEntity); got != "That day is before this goal started." {
		t.Errorf("a change before the start says %q", got)
	}

	// A change of the same thing may not go back before the last one.
	send[wire.GoalDetail](t, alex, http.MethodPut, path, habitBody("Outside more", body{
		"targets": []body{{"targetMilli": 4000}}, "reason": "More", "effectiveOn": "2027-02-01",
	}), http.StatusOK)
	if got := problem(t, alex, http.MethodPut, path, habitBody("Outside more", body{
		"targets": []body{{"targetMilli": 5000}}, "reason": "Again", "effectiveOn": "2027-01-20",
	}), http.StatusUnprocessableEntity); got != "That day is before an earlier change to the same thing." {
		t.Errorf("a change before an earlier one says %q", got)
	}

	// Turning on catch-up, where the goal cannot use it, is refused.
	if got := problem(t, alex, http.MethodPut, path, habitBody("Outside more", body{
		"targets": []body{{"targetMilli": 4000}}, "isCatchUp": true, "reason": "x", "effectiveOn": "2027-02-01",
	}), http.StatusUnprocessableEntity); got != "Only an amount that adds up in a week or a month can be caught up." {
		t.Errorf("catch-up on a habit says %q", got)
	}

	// A replacement: the unit kind, and a different type's shape.
	if got := problem(t, alex, http.MethodPut, path, habitBody("Outside more", body{"typeKey": "measure"}), http.StatusUnprocessableEntity); got == "" {
		t.Error("a habit made a measure was not refused")
	}
	// Count to habit is for CanBecome to refuse.
	c := makeGoal(t, alex, countGoal("Read", nil))
	if got := problem(t, alex, http.MethodPut, goalPath(c.ID), countGoal("Read", body{"typeKey": "habit"}), http.StatusUnprocessableEntity); got == "" {
		t.Error("count to habit was not refused")
	}
}

func TestChangingWhatKindOfGoalThisIs(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	old := makeGoal(t, alex, countGoal("Read", body{"seenBy": body{"audience": "parents"}}))
	wallSees := func(id int64) int {
		return apitest.Do(t, w.wall(t), http.MethodGet, goalPath(id), nil).StatusCode
	}
	if got := wallSees(old.ID); got != http.StatusNotFound {
		t.Fatalf("the wall reads the parents-only goal with %d, want 404", got)
	}

	newer := send[wire.GoalDetail](t, alex, http.MethodPost, goalPath(old.ID)+"/replacement", countGoal("Read more", nil), http.StatusCreated)
	if newer.Before == nil || newer.Before.ID != old.ID {
		t.Errorf("the new goal's before is %+v, want the old", newer.Before)
	}
	if newer.SeriesID != old.SeriesID || newer.ContainerID != old.ContainerID {
		t.Errorf("the replacement is in series %d container %d, want %d and %d", newer.SeriesID, newer.ContainerID, old.SeriesID, old.ContainerID)
	}
	if got := wallSees(newer.ID); got != http.StatusNotFound {
		t.Errorf("the replacement is seen by the wall (%d) though the series is parents-only", got)
	}
	was := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(old.ID), nil, http.StatusOK)
	if was.Outcome != "replaced" {
		t.Errorf("the old goal reads outcome %q, want replaced", was.Outcome)
	}
	if len(send[wire.GoalEntryList](t, alex, http.MethodGet, goalPath(newer.ID)+"/entries", nil, http.StatusOK).Entries) != 0 {
		t.Error("an entry was copied to the replacement")
	}
	problem(t, alex, http.MethodPost, goalPath(old.ID)+"/replacement", countGoal("Again", nil), http.StatusConflict)
	if got := problem(t, alex, http.MethodPost, goalPath(newer.ID)+"/replacement", countGoal("Seen", body{"seenBy": body{"audience": "everyone"}}), http.StatusUnprocessableEntity); got == "" {
		t.Error("a replacement with its own seenBy was not refused")
	}

	send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(newer.ID), nil, http.StatusOK)
	send[struct{}](t, alex, http.MethodDelete, goalPath(newer.ID), nil, http.StatusNoContent)
	back := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(old.ID), nil, http.StatusOK)
	if back.Outcome != "" {
		t.Errorf("deleting the replacement left the old goal closed as %q", back.Outcome)
	}
}

func TestDeletingAGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	del := func(id int64) *http.Response { return apitest.Do(t, alex, http.MethodDelete, goalPath(id), nil) }

	empty := makeGoal(t, alex, countGoal("Never used", nil))
	apitest.WantStatus(t, del(empty.ID), http.StatusNoContent)
	problem(t, alex, http.MethodGet, goalPath(empty.ID), nil, http.StatusNotFound)

	used := goals.ACount(t, w.db, goals.With(func(g *goals.GoalRow) { g.Title = "Used" }))
	e := goals.Logged(t, w.db, used.Tracks[0], march10, quantity.Whole(1))
	if _, err := goals.VoidEntry(t.Context(), w.db, e.ID, w.db.Now()); err != nil {
		t.Fatal(err)
	}
	if got := apitest.WantProblem(t, del(used.Goal.ID), http.StatusConflict); got != "This has been used. Put it away instead." {
		t.Errorf("deleting a goal with a voided entry says %q", got)
	}

	first := makeGoal(t, alex, countGoal("First", nil))
	send[wire.GoalDetail](t, alex, http.MethodPost, goalPath(first.ID)+"/replacement", countGoal("Second", nil), http.StatusCreated)
	if got := apitest.WantProblem(t, del(first.ID), http.StatusConflict); got != "This has been used. Put it away instead." {
		t.Errorf("deleting a goal another continues says %q", got)
	}
}

func TestClosingAndReopeningAGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	for _, outcome := range []string{"reached", "missed", "dropped"} {
		g := makeGoal(t, alex, countGoal("Close "+outcome, nil))
		closed := send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(g.ID)+"/outcome", body{"outcome": outcome}, http.StatusOK)
		if closed.Outcome != outcome {
			t.Errorf("closed as %s, reads %q", outcome, closed.Outcome)
		}
	}
	g := makeGoal(t, alex, countGoal("Close twice", nil))
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(g.ID)+"/outcome", body{"outcome": "reached"}, http.StatusOK)
	problem(t, alex, http.MethodPut, goalPath(g.ID)+"/outcome", body{"outcome": "missed"}, http.StatusConflict)
	problem(t, alex, http.MethodPut, goalPath(g.ID), countGoal("Close twice", body{"title": "New name"}), http.StatusConflict)
	problem(t, alex, http.MethodPost, "/api/v1/goal-skips", body{"goalId": g.ID, "on": "2027-03-10"}, http.StatusConflict)

	open := send[wire.GoalDetail](t, alex, http.MethodDelete, goalPath(g.ID)+"/outcome", nil, http.StatusOK)
	if open.Outcome != "" {
		t.Errorf("reopened, it reads outcome %q", open.Outcome)
	}
	problem(t, alex, http.MethodDelete, goalPath(g.ID)+"/outcome", nil, http.StatusConflict)

	// A goal whose container is put away needs another to come back into.
	c := makeContainer(t, alex, body{"name": "Old"})
	in := makeGoal(t, alex, countGoal("Inside", body{"containerId": c.ID}))
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(in.ID)+"/outcome", body{"outcome": "dropped"}, http.StatusOK)
	send[wire.GoalContainer](t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", c.ID), body{"goals": []any{}}, http.StatusOK)
	problem(t, alex, http.MethodDelete, goalPath(in.ID)+"/outcome", nil, http.StatusUnprocessableEntity)
	problem(t, alex, http.MethodDelete, goalPath(in.ID)+"/outcome?containerId="+fmt.Sprint(c.ID), nil, http.StatusConflict)
	other := makeContainer(t, alex, body{"name": "New"})
	moved := send[wire.GoalDetail](t, alex, http.MethodDelete, fmt.Sprintf("%s/outcome?containerId=%d", goalPath(in.ID), other.ID), nil, http.StatusOK)
	if moved.ContainerID != other.ID {
		t.Errorf("reopened into container %d, want %d", moved.ContainerID, other.ID)
	}
	rev := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(in.ID), nil, http.StatusOK).Revisions
	if len(rev) != 0 {
		t.Errorf("a move is history the screen does not draw, but %d revisions were sent", len(rev))
	}
}

func TestArchivingAGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	g := goals.ACount(t, w.db)
	goals.Logged(t, w.db, g.Tracks[0], march10, quantity.Whole(1))
	list := func(q string) int {
		return len(send[wire.GoalList](t, alex, http.MethodGet, "/api/v1/goals"+q, nil, http.StatusOK).Goals)
	}
	if list("") != 1 {
		t.Fatal("the goal is not listed")
	}
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(g.Goal.ID)+"/archive", nil, http.StatusOK)
	if list("") != 0 || list("?state=archived") != 1 {
		t.Errorf("archived: %d listed, %d with state=archived, want 0 and 1", list(""), list("?state=archived"))
	}
	if n := len(send[wire.GoalEntryList](t, alex, http.MethodGet, goalPath(g.Goal.ID)+"/entries", nil, http.StatusOK).Entries); n != 1 {
		t.Errorf("an archived goal keeps %d entries, want 1", n)
	}
	problem(t, alex, http.MethodPut, goalPath(g.Goal.ID)+"/archive", nil, http.StatusConflict)
	send[wire.GoalDetail](t, alex, http.MethodDelete, goalPath(g.Goal.ID)+"/archive", nil, http.StatusOK)
	if list("") != 1 {
		t.Error("a restored goal is not listed")
	}
	problem(t, alex, http.MethodDelete, goalPath(g.Goal.ID)+"/archive", nil, http.StatusConflict)
}

func TestStartingTheStreakAgain(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 1))
	h := goals.AHabit(t, w.db, goals.StartingOn(dates.New(2027, 1, 4)))
	change := func(kept bool) wire.GoalDetail {
		return send[wire.GoalDetail](t, w.parent(t), http.MethodPut, goalPath(h.Goal.ID), habitBody(h.Goal.Title, body{
			"targets": []body{{"targetMilli": 3000 + 1000*int64(map[bool]int{true: 1, false: 0}[kept])}},
			"reason":  "x", "effectiveOn": "2027-02-01", "isStreakKept": kept,
		}), http.StatusOK)
	}
	change(false)
	row, err := goals.GetGoal(t.Context(), w.db, h.Goal.ID)
	if err != nil || row.StreakFromOn != dates.New(2027, 2, 1) {
		t.Fatalf("not kept: streak from %v (%v), want 2027-02-01", row.StreakFromOn, err)
	}
	w.setToday(dates.New(2027, 2, 2))
	send[wire.GoalDetail](t, w.parent(t), http.MethodPut, goalPath(h.Goal.ID), habitBody(h.Goal.Title, body{
		"targets": []body{{"targetMilli": 4000}}, "reason": "y", "effectiveOn": "2027-02-02", "isStreakKept": true,
	}), http.StatusOK)
	row, _ = goals.GetGoal(t.Context(), w.db, h.Goal.ID)
	if !row.StreakFromOn.IsZero() {
		t.Errorf("kept: streak from %v, want cleared", row.StreakFromOn)
	}
}

func TestMovingToAWiderPlaceWarns(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	secret := makeContainer(t, alex, body{"name": "Parents only", "seenBy": body{"audience": "parents"}})
	open := makeContainer(t, alex, body{"name": "Everyone"})
	move := func(g wire.GoalDetail, to int64, with body) *http.Response {
		in := countGoal(g.Title, body{"containerId": to, "reason": "Moved", "effectiveOn": "2027-03-10"})
		for k, v := range with {
			in[k] = v
		}
		return apitest.Do(t, alex, http.MethodPut, goalPath(g.ID), in)
	}
	g := makeGoal(t, alex, countGoal("Plain", body{"containerId": secret.ID}))
	if got := apitest.WantProblem(t, move(g, open.ID, nil), http.StatusConflict); got != "Moving this shows it to everyone. Move it anyway?" {
		t.Errorf("a move to a wider place says %q", got)
	}
	apitest.WantStatus(t, move(g, open.ID, body{"isSeenByMoreAccepted": true}), http.StatusOK)
	// A move that hides asks nothing.
	apitest.WantStatus(t, move(g, secret.ID, nil), http.StatusOK)
	// A goal with its own rule moves with it and asks nothing.
	own := makeGoal(t, alex, countGoal("Own rule", body{"containerId": secret.ID, "seenBy": body{"audience": "parents"}}))
	apitest.WantStatus(t, move(own, open.ID, nil), http.StatusOK)
	// Not into a container that is put away.
	gone := makeContainer(t, alex, body{"name": "Gone"})
	send[wire.GoalContainer](t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", gone.ID), body{"goals": []any{}}, http.StatusOK)
	if got := apitest.WantProblem(t, move(own, gone.ID, nil), http.StatusConflict); got != "That one is put away." {
		t.Errorf("a move into a put-away container says %q", got)
	}
}

// TestMovingTheNewestGoalKeepsTheEarlierOnesFromShowingIt is the series
// finding of COL-34 (item 2): a series' earlier goals that the reader may not
// see are dropped, so moving the newest goal of a series into a container the
// wall may not see must leave the wall reading what it could, and nothing of
// the goal that went.
func TestMovingTheNewestGoalKeepsTheEarlierOnesFromShowingIt(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	secret := makeContainer(t, alex, body{"name": "Parents only", "seenBy": body{"audience": "parents"}})
	c := goals.AContainer(t, w.db)
	jan := dates.New(2027, 1, 1)
	first := goals.AHabit(t, w.db, goals.PlacedIn(c), titled("Get outside, autumn"), goals.StartingOn(dates.New(2026, 9, 7)), goals.ClosedOn(jan, "reached"))
	newest := goals.AHabit(t, w.db, append(again(first, "repeat", jan), goals.PlacedIn(c), titled("Get outside, winter"))...)
	older := wire.GoalDetail{Goal: wire.Goal{ID: first.Goal.ID}}
	in := habitBody("Get outside, winter", body{
		"startOn": jan.String(), "containerId": secret.ID, "reason": "Private now", "effectiveOn": "2027-03-10",
	})
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(newest.Goal.ID), in, http.StatusOK)

	wall := w.wall(t)
	problem(t, wall, http.MethodGet, goalPath(newest.Goal.ID), nil, http.StatusNotFound)
	got := send[wire.GoalDetail](t, wall, http.MethodGet, goalPath(older.ID), nil, http.StatusOK)
	if got.After != nil {
		t.Errorf("the wall reads the earlier goal with after %+v, naming the goal it may not see", got.After)
	}
	series := send[wire.GoalDetail](t, wall, http.MethodGet, fmt.Sprintf("/api/v1/goal-series/%d", older.ID), nil, http.StatusOK)
	if series.ID != older.ID {
		t.Errorf("the wall's series answers goal %d, want the one it may see, %d", series.ID, older.ID)
	}
}
