package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func outcomes(marks []wire.GoalMark) []string {
	out := make([]string, len(marks))
	for i := range marks {
		out[i] = marks[i].Outcome
	}
	return out
}

func TestSkippingAWindow(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 1))
	h := goals.AHabit(t, w.db, goals.StartingOn(dates.New(2027, 1, 4)))
	// Hit, missed, hit.
	for _, monday := range []dates.Date{dates.New(2027, 1, 4), dates.New(2027, 1, 18)} {
		for d := range 3 {
			goals.Logged(t, w.db, h.Tracks[0], monday.AddDays(d), quantity.Whole(1))
		}
	}
	w.setToday(dates.New(2027, 1, 25))
	alex := w.parent(t)
	read := func() wire.GoalDetail {
		return send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(h.Goal.ID), nil, http.StatusOK)
	}
	before := read()
	if got := outcomes(recordMarks(t, before)); fmt.Sprint(got) != "[hit missed hit]" {
		t.Fatalf("the record reads %v, want hit missed hit", got)
	}
	if s := before.Tracks[0].Streak; s == nil || s.Count != 1 {
		t.Fatalf("the streak is %+v, want 1", s)
	}

	// Any day in the missed week skips it, and stores that Monday to Sunday.
	sk := send[wire.GoalSkip](t, alex, http.MethodPost, "/api/v1/goal-skips", body{"goalId": h.Goal.ID, "on": "2027-01-14", "reason": "Away"}, http.StatusCreated)
	if sk.FromOn != "2027-01-11" || sk.ToOn != "2027-01-17" || sk.Kind != "skip" {
		t.Errorf("the skip is %+v, want 11 to 17 January", sk)
	}
	after := read()
	if got := outcomes(recordMarks(t, after)); fmt.Sprint(got) != "[hit skipped hit]" {
		t.Errorf("after the skip the record reads %v, want hit skipped hit", got)
	}
	if s := after.Tracks[0].Streak; s == nil || s.Count != 2 {
		t.Errorf("the streak after the skip is %+v, want 2", s)
	}
	if n := len(send[wire.GoalSkipList](t, alex, http.MethodGet, "/api/v1/goal-skips?goalId="+fmt.Sprint(h.Goal.ID), nil, http.StatusOK).Skips); n != 1 {
		t.Errorf("list-goal-skips answers %d skips, want 1", n)
	}
	problem(t, alex, http.MethodPost, "/api/v1/goal-skips", body{"goalId": h.Goal.ID, "on": "2027-01-12"}, http.StatusConflict)

	// A week to come can be skipped; so can undo.
	send[wire.GoalSkip](t, alex, http.MethodPost, "/api/v1/goal-skips", body{"goalId": h.Goal.ID, "on": "2027-03-01"}, http.StatusCreated)
	send[struct{}](t, alex, http.MethodDelete, fmt.Sprintf("/api/v1/goal-skips/%d", sk.ID), nil, http.StatusNoContent)
	if got := outcomes(recordMarks(t, read())); fmt.Sprint(got) != "[hit missed hit]" {
		t.Errorf("after the undo the record reads %v, want the miss back", got)
	}

	// Who may: a kid and the bare wall are refused by capability.
	for _, c := range []*apitest.Client{w.env.AsPerson(t, w.finn.ID), w.wall(t)} {
		resp := apitest.Do(t, c, http.MethodPost, "/api/v1/goal-skips", body{"goalId": h.Goal.ID, "on": "2027-01-20"})
		apitest.WantStatus(t, resp, http.StatusForbidden)
	}
	// Not a goal that does not exist.
	problem(t, alex, http.MethodPost, "/api/v1/goal-skips", body{"goalId": 999999, "on": "2027-01-20"}, http.StatusNotFound)
}

func TestSkippingOneOwnerOfAnEachGoal(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 1))
	g := goals.AHabit(t, w.db, goals.StartingOn(dates.New(2027, 1, 4)), goals.ForEach(w.finn, w.wren))
	alex := w.parent(t)
	send[wire.GoalSkip](t, alex, http.MethodPost, "/api/v1/goal-skips", body{"goalId": g.Goal.ID, "personId": w.finn.ID, "on": "2027-01-05"}, http.StatusCreated)
	got := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(g.Goal.ID), nil, http.StatusOK)
	for _, tr := range got.Tracks {
		first := tr.Record.Marks[0].Outcome
		if *tr.PersonID == w.finn.ID && first != "skipped" {
			t.Errorf("Finn's first week reads %q, want skipped", first)
		}
		if *tr.PersonID == w.wren.ID && first == "skipped" {
			t.Error("Wren's week was skipped with Finn's")
		}
	}
	problem(t, alex, http.MethodPost, "/api/v1/goal-skips", body{"goalId": g.Goal.ID, "personId": w.alex.ID, "on": "2027-01-12"}, http.StatusUnprocessableEntity)

	// A date goal has no window; a closed goal takes no skip.
	cd := makeGoal(t, alex, body{
		"title": "Lake trip", "typeKey": "countdown", "frame": "by_date", "startOn": "2027-02-01", "dueOn": "2027-06-10",
		"audience": "household", "tracking": "shared",
	})
	problem(t, alex, http.MethodPost, "/api/v1/goal-skips", body{"goalId": cd.ID, "on": "2027-03-01"}, http.StatusUnprocessableEntity)
}

func TestTimeAway(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 7, 26))
	start := dates.New(2027, 6, 28)
	finnHabit := goals.AHabit(t, w.db, goals.StartingOn(start), goals.ForEach(w.finn), goals.With(func(g *goals.GoalRow) { g.Title = "Finn's" }))
	both := goals.AHabit(t, w.db, goals.StartingOn(start), goals.ForEach(w.finn, w.wren), goals.With(func(g *goals.GoalRow) { g.Title = "Both" }))
	family := goals.AHabit(t, w.db, goals.StartingOn(start), goals.With(func(g *goals.GoalRow) { g.Title = "Family" }))
	alex := w.parent(t)
	skippedWeeks := func(id int64, who *int64) int {
		t.Helper()
		g := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(id), nil, http.StatusOK)
		for _, tr := range g.Tracks {
			if (who == nil) != (tr.PersonID == nil) || (who != nil && *tr.PersonID != *who) {
				continue
			}
			n := 0
			for _, m := range tr.Record.Marks {
				if m.Outcome == "skipped" {
					n++
				}
			}
			return n
		}
		t.Fatalf("goal %d has no such track", id)
		return 0
	}

	send[wire.GoalAway](t, alex, http.MethodPost, "/api/v1/goal-away", body{"personId": w.finn.ID, "fromOn": "2027-07-14", "toOn": "2027-07-20"}, http.StatusCreated)
	if got := skippedWeeks(finnHabit.Goal.ID, &w.finn.ID); got != 2 {
		t.Errorf("Finn's weekly habit has %d skipped weeks, want the 2 touched", got)
	}
	if got := skippedWeeks(both.Goal.ID, &w.finn.ID); got != 2 {
		t.Errorf("Finn's track of an each goal has %d skipped weeks, want 2", got)
	}
	if got := skippedWeeks(both.Goal.ID, &w.wren.ID); got != 0 {
		t.Errorf("Wren's track has %d skipped weeks, want 0", got)
	}
	if got := skippedWeeks(family.Goal.ID, nil); got != 0 {
		t.Errorf("the household's goal has %d skipped weeks while one person is away, want 0", got)
	}

	if n := len(send[wire.GoalAwayList](t, w.wall(t), http.MethodGet, "/api/v1/goal-away", nil, http.StatusOK).Away); n != 1 {
		t.Errorf("the wall reads %d runs of time away, want 1", n)
	}
	send[wire.GoalAway](t, alex, http.MethodPost, "/api/v1/goal-away", body{"fromOn": "2027-07-14", "toOn": "2027-07-20"}, http.StatusCreated)
	if got := skippedWeeks(family.Goal.ID, nil); got != 2 {
		t.Errorf("the household's goal has %d skipped weeks while everyone is away, want 2", got)
	}

	everyone := send[wire.GoalAwayList](t, alex, http.MethodGet, "/api/v1/goal-away", nil, http.StatusOK).Away
	for _, a := range everyone {
		send[struct{}](t, alex, http.MethodDelete, fmt.Sprintf("/api/v1/goal-away/%d", a.ID), nil, http.StatusNoContent)
	}
	if got := skippedWeeks(finnHabit.Goal.ID, &w.finn.ID); got != 0 {
		t.Errorf("after the undo Finn's habit has %d skipped weeks, want 0", got)
	}

	// Overlaps, too long, and nobody in the family.
	send[wire.GoalAway](t, alex, http.MethodPost, "/api/v1/goal-away", body{"personId": w.finn.ID, "fromOn": "2027-07-14", "toOn": "2027-07-20"}, http.StatusCreated)
	problem(t, alex, http.MethodPost, "/api/v1/goal-away", body{"personId": w.finn.ID, "fromOn": "2027-07-20", "toOn": "2027-07-22"}, http.StatusConflict)
	problem(t, alex, http.MethodPost, "/api/v1/goal-away", body{"personId": w.wren.ID, "fromOn": "2027-01-01", "toOn": "2028-01-02"}, http.StatusUnprocessableEntity)
	problem(t, alex, http.MethodPost, "/api/v1/goal-away", body{"personId": 999999, "fromOn": "2027-08-01", "toOn": "2027-08-02"}, http.StatusUnprocessableEntity)
	apitest.WantStatus(t, apitest.Do(t, w.env.AsPerson(t, w.finn.ID), http.MethodPost, "/api/v1/goal-away", body{"fromOn": "2027-08-01", "toOn": "2027-08-02"}), http.StatusForbidden)
}

// twice sends the same request from two screens together and answers both
// statuses.
func twice(t *testing.T, c *apitest.Client, path string, in body) []int {
	t.Helper()
	got := make([]int, 2)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got[i] = apitest.Do(t, c, http.MethodPost, path, in).StatusCode
		}()
	}
	close(start)
	wg.Wait()
	slices.Sort(got)
	return got
}

func TestTwoTapsOnSkipMakeOneSkip(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 1))
	h := goals.AHabit(t, w.db, goals.StartingOn(dates.New(2027, 1, 4)))
	alex := w.parent(t)
	path := "/api/v1/goal-skips?goalId=" + fmt.Sprint(h.Goal.ID)
	if got := twice(t, alex, "/api/v1/goal-skips", body{"goalId": h.Goal.ID, "on": "2027-01-14"}); got[0] != http.StatusCreated || got[1] != http.StatusConflict {
		t.Fatalf("two skips of one week answer %v, want 201 and 409", got)
	}
	if n := len(send[wire.GoalSkipList](t, alex, http.MethodGet, path, nil, http.StatusOK).Skips); n != 1 {
		t.Fatalf("%d skips stored, want 1", n)
	}
}

func TestTwoRunsOfTimeAwayThatOverlapMakeOne(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 1))
	alex := w.parent(t)
	in := body{"personId": w.finn.ID, "fromOn": "2027-02-10", "toOn": "2027-02-14"}
	defer func() {
		if n := len(send[wire.GoalAwayList](t, alex, http.MethodGet, "/api/v1/goal-away", nil, http.StatusOK).Away); n != 1 {
			t.Errorf("%d runs of time away stored, want 1", n)
		}
	}()
	if got := twice(t, alex, "/api/v1/goal-away", in); got[0] != http.StatusCreated || got[1] != http.StatusConflict {
		t.Fatalf("two runs of time away answer %v, want 201 and 409", got)
	}
}
