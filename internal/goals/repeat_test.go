package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func repeatPath(id int64) string { return goalPath(id) + "/repeat" }

// yearGoal is a goal over a calendar year, ending on its last day.
func yearGoal(title string, with body) body {
	g := countGoal(title, body{"frame": "by_date", "period": nil, "startOn": "2027-01-01", "dueOn": "2027-12-31"})
	for k, v := range with {
		g[k] = v
	}
	return g
}

func TestDoingAGoalAgain(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	c := makeContainer(t, alex, body{"name": "Getting outside"})
	old := makeGoal(t, alex, yearGoal("Hike", body{"containerId": c.ID}))

	got := send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(old.ID), body{}, http.StatusCreated)
	if got.StartOn != "2028-01-01" || got.DueOn == nil || *got.DueOn != "2028-12-31" {
		t.Errorf("the next year runs %s to %v, want 2028-01-01 to 2028-12-31", got.StartOn, got.DueOn)
	}
	if got.ContinuesGoalID == nil || *got.ContinuesGoalID != old.ID || got.ContinuesKind != "repeat" {
		t.Errorf("continues %v as %q, want a repeat of %d", got.ContinuesGoalID, got.ContinuesKind, old.ID)
	}
	if got.SeriesID != old.SeriesID || got.ContainerID != c.ID || got.Title != old.Title {
		t.Errorf("series %d in %d titled %q, want the old goal's series %d in %d", got.SeriesID, got.ContainerID, got.Title, old.SeriesID, c.ID)
	}
	if got.Before == nil || got.Before.ID != old.ID {
		t.Errorf("before is %+v, want the goal it repeats", got.Before)
	}
	if len(got.Tracks) != 1 || got.Tracks[0].Amounts == nil || got.Tracks[0].Amounts.TargetMilli == nil || *got.Tracks[0].Amounts.TargetMilli != 3000 {
		t.Errorf("tracks %+v, want the old target of 3000", got.Tracks)
	}
	// The old goal is not closed by it, and it has a next goal now.
	was := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(old.ID), nil, http.StatusOK)
	if was.Outcome != "" || was.After == nil || was.After.ID != got.ID {
		t.Errorf("the old goal: outcome %q after %+v, want it open and followed by %d", was.Outcome, was.After, got.ID)
	}
	// Only one live goal may follow.
	problem(t, alex, http.MethodPost, repeatPath(old.ID), body{}, http.StatusConflict)
	// A repeat made by mistake is deleted, and then there is room again.
	send[any](t, alex, http.MethodDelete, goalPath(got.ID), nil, http.StatusNoContent)
	send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(old.ID), body{"dueOn": "2028-06-30", "targets": []body{{"targetMilli": 5000}}}, http.StatusCreated)
}

func TestDoingAGoalAgainWithNothingToRepeatOver(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	open := makeGoal(t, alex, countGoal("Read", body{"frame": "open", "period": nil}))
	if got := problem(t, alex, http.MethodPost, repeatPath(open.ID), body{}, http.StatusConflict); got != "It has no end date, so it just runs on." {
		t.Errorf("a goal with no end says %q", got)
	}
	problem(t, alex, http.MethodPost, repeatPath(999999), body{}, http.StatusNotFound)

	g := makeGoal(t, alex, yearGoal("Hike", nil))
	for _, tc := range []struct {
		name string
		in   body
		want int
	}{
		{"an end before the start", body{"dueOn": "2027-12-31"}, http.StatusUnprocessableEntity},
		{"a number the goal has not", body{"targets": []body{{"personId": w.alex.ID, "targetMilli": 4000}}}, http.StatusUnprocessableEntity},
		{"a target of nothing", body{"targets": []body{{"targetMilli": 0}}}, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			problem(t, alex, http.MethodPost, repeatPath(g.ID), tc.in, tc.want)
		})
	}
}

func TestDoingAGoalAgainFromAPutAwayContainer(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	old := makeContainer(t, alex, body{"name": "2027"})
	next := makeContainer(t, alex, body{"name": "2028"})
	g := makeGoal(t, alex, yearGoal("Hike", body{"containerId": old.ID}))
	send[wire.GoalContainer](t, alex, http.MethodPut, putAwayPath(old.ID), body{"goals": []body{line(g.ID, body{"outcome": "reached"})}}, http.StatusOK)

	problem(t, alex, http.MethodPost, repeatPath(g.ID), body{}, http.StatusUnprocessableEntity)
	problem(t, alex, http.MethodPost, repeatPath(g.ID), body{"containerId": old.ID}, http.StatusConflict)
	got := send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(g.ID), body{"containerId": next.ID}, http.StatusCreated)
	if got.ContainerID != next.ID {
		t.Errorf("the repeat is in %d, want %d", got.ContainerID, next.ID)
	}
	list := read[wire.GoalPutAwayList](t, alex, "/api/v1/goal-put-away")
	for _, grp := range list.Groups {
		for _, r := range grp.Goals {
			if r.Goal.ID == g.ID && r.CanRepeat {
				t.Error("a goal with a live goal after it can be repeated")
			}
		}
	}
}

// TestARepeatIntoAParentsOnlyContainerKeepsTheEarlierGoalFromNamingIt is the
// series finding of COL-34 (item 2) for a repeat: the earlier goals of a series
// that the reader may not see are dropped, so a repeat put into a container
// the wall may not see leaves the wall reading what it could, naming nothing
// of the repeat.
func TestARepeatIntoAParentsOnlyContainerKeepsTheEarlierGoalFromNamingIt(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	secret := makeContainer(t, alex, body{"name": "Parents only", "seenBy": body{"audience": "parents"}})
	open := makeContainer(t, alex, body{"name": "Everyone"})
	first := makeGoal(t, alex, yearGoal("Get outside", body{"containerId": open.ID}))

	got := send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(first.ID),
		body{"containerId": secret.ID}, http.StatusCreated)
	if got.ContainerID != secret.ID {
		t.Fatalf("the repeat is in %d, want %d", got.ContainerID, secret.ID)
	}

	// Back into the open, it shows the series to more people, and asks.
	again := makeGoal(t, alex, yearGoal("Swim", body{"containerId": secret.ID}))
	problem(t, alex, http.MethodPost, repeatPath(again.ID), body{"containerId": open.ID}, http.StatusConflict)
	send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(again.ID), body{"containerId": open.ID, "isSeenByMoreAccepted": true}, http.StatusCreated)

	wall := w.wall(t)
	problem(t, wall, http.MethodGet, goalPath(got.ID), nil, http.StatusNotFound)
	older := send[wire.GoalDetail](t, wall, http.MethodGet, goalPath(first.ID), nil, http.StatusOK)
	if older.After != nil {
		t.Errorf("the wall reads the earlier goal with after %+v, naming the goal it may not see", older.After)
	}
	series := send[wire.GoalDetail](t, wall, http.MethodGet, fmt.Sprintf("/api/v1/goal-series/%d", first.ID), nil, http.StatusOK)
	if series.ID != first.ID {
		t.Errorf("the wall's series answers goal %d, want the one it may see, %d", series.ID, first.ID)
	}
}

func TestTheStreakOfARepeat(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 3, 10))
	alex := w.parent(t)
	old := makeGoal(t, alex, yearGoal("Hike", nil))

	kept := send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(old.ID), body{"isStreakKept": true}, http.StatusCreated)
	if got := goals.StreakFromOn(t, w.db, kept.ID); got != "" {
		t.Errorf("a kept streak counts from %s, want no restart", got)
	}
	send[any](t, alex, http.MethodDelete, goalPath(kept.ID), nil, http.StatusNoContent)
	fresh := send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(old.ID), body{"isStreakKept": false}, http.StatusCreated)
	if got := goals.StreakFromOn(t, w.db, fresh.ID); got != "2028-01-01" {
		t.Errorf("a streak started again counts from %q, want 2028-01-01", got)
	}
}
