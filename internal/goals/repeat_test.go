package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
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

// TestARepeatHandsOnNothingFromAnEarlierGoalTheReaderMayNotSee: a parent-only
// goal with entries, repeated into Everyone with the parent's yes, shows the
// wall no last entry day and no carried marks.
func TestARepeatHandsOnNothingFromAnEarlierGoalTheReaderMayNotSee(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 3, 10))
	alex := w.parent(t)
	secret := makeContainer(t, alex, body{"name": "Parents only", "seenBy": body{"audience": "parents"}})
	open := makeContainer(t, alex, body{"name": "Everyone"})
	old := makeGoal(t, alex, yearGoal("Hike", body{"containerId": secret.ID}))
	loggedOKByPath(t, alex, old.ID, "2027-02-01")
	loggedOKByPath(t, alex, old.ID, "2027-03-05")

	got := send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(old.ID),
		body{"containerId": open.ID, "isSeenByMoreAccepted": true}, http.StatusCreated)
	if tr := got.Tracks[0]; tr.LastOn == nil || *tr.LastOn != "2027-03-05" {
		t.Fatalf("the parent reads last time %v, want 2027-03-05", tr.LastOn)
	}

	wall := w.wall(t)
	seen := send[wire.GoalDetail](t, wall, http.MethodGet, goalPath(got.ID), nil, http.StatusOK)
	tr := seen.Tracks[0]
	if tr.LastOn != nil {
		t.Errorf("the wall reads last time %v from a goal it may not see", *tr.LastOn)
	}
	if tr.Amounts != nil && tr.Amounts.CurrentMilli != 0 {
		t.Errorf("the wall reads %+v carried from a goal it may not see", tr.Amounts)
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

func TestAGoalDoneAgainStartsAtZeroAndRemembersTheLastTime(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 3, 10))
	alex := w.parent(t)
	old := makeGoal(t, alex, yearGoal("Hike", nil))
	loggedOKByPath(t, alex, old.ID, "2027-02-01")
	loggedOKByPath(t, alex, old.ID, "2027-03-05")

	got := send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(old.ID), body{}, http.StatusCreated)
	tr := got.Tracks[0]
	if tr.Amounts == nil || tr.Amounts.CurrentMilli != 0 || tr.Fraction == nil || *tr.Fraction != 0 {
		t.Errorf("the repeat starts with %+v, want nothing done", tr.Amounts)
	}
	if tr.LastOn == nil || *tr.LastOn != "2027-03-05" {
		t.Errorf("last time is %v, want the old goal's last entry, 2027-03-05", tr.LastOn)
	}
}

func TestDoAgainHandsTheStreakOn(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 15))
	alex := w.parent(t)
	mondays := []string{"2027-01-04", "2027-01-11", "2027-01-18", "2027-01-25", "2027-02-01"}
	run := func(title string) wire.GoalDetail {
		g := makeGoal(t, alex, habitBody(title, body{"dueOn": "2027-02-07"}))
		for _, m := range mondays {
			day, _ := dates.Parse(m)
			for d := range 3 {
				loggedOKByPath(t, alex, g.ID, day.AddDays(d).String())
			}
		}
		return g
	}
	firstWeek := func(g wire.GoalDetail) wire.GoalDetail {
		for d := range 3 {
			loggedOKByPath(t, alex, g.ID, dates.New(2027, 2, 8).AddDays(d).String())
		}
		return send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(g.ID), nil, http.StatusOK)
	}
	streak := func(g wire.GoalDetail) int {
		if g.Tracks[0].Streak == nil {
			return 0
		}
		return g.Tracks[0].Streak.Count
	}

	if got := streak(send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(run("Walk").ID), nil, http.StatusOK)); got != 5 {
		t.Fatalf("the old habit has a streak of %d, want 5", got)
	}
	for _, tc := range []struct {
		name string
		in   body
		want int
	}{
		{"unchanged keeps the streak", body{}, 6},
		{"asked to start again", body{"isStreakKept": false}, 1},
		{"a changed target with the field left out starts again", body{"targets": []body{{"targetMilli": 3000 + 1000}}}, 1},
		{"a changed target asked to keep it", body{"targets": []body{{"targetMilli": 4000}}, "isStreakKept": true}, 6},
	} {
		old := run(tc.name)
		again := send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(old.ID), tc.in, http.StatusCreated)
		if tc.in["targets"] != nil {
			// The week must reach the new target of four to count.
			loggedOKByPath(t, alex, again.ID, "2027-02-11")
		}
		if got := streak(firstWeek(again)); got != tc.want {
			t.Errorf("%s: the streak is %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestADoneAgainGoalIsSeenByWhoSawItBefore(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	forFinn := yearGoal("Finn's reading", body{
		"audience": "people", "tracking": "each",
		"people":  []body{{"personId": w.finn.ID, "role": "owner"}},
		"targets": []body{{"personId": w.finn.ID, "targetMilli": 3000}},
	})
	old := makeGoal(t, alex, forFinn)
	// Who sees a goal is the rule on its series, set before the repeat.
	w.putRule(t, goals.GoalThing(old.SeriesID), wire.VisibilityInput{Audience: "people", PersonIDs: []int64{w.finn.ID}})
	_, rulesBefore := get(t, alex, "/api/v1/visibility")

	again := send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(old.ID), body{}, http.StatusCreated)
	for _, r := range []struct {
		name   string
		client *apitest.Client
		sees   bool
	}{
		{"Alex", alex, true},
		{"Jo", w.env.AsPerson(t, w.jo.ID), true},
		{"Finn", w.env.AsPerson(t, w.finn.ID), true},
		{"Wren", w.env.AsPerson(t, w.wren.ID), false},
		{"the wall", w.wall(t), false},
	} {
		status, _ := get(t, r.client, goalPath(again.ID))
		if (status == http.StatusOK) != r.sees {
			t.Errorf("%s reads the repeat with %d, want seen %v", r.name, status, r.sees)
		}
	}
	if _, rulesAfter := get(t, alex, "/api/v1/visibility"); rulesAfter != rulesBefore {
		t.Errorf("a repeat wrote a visibility rule:\n%s\nwas\n%s", rulesAfter, rulesBefore)
	}
}

func TestAnEachGoalDoneAgainKeepsEachPersonsOwnStreak(t *testing.T) {
	t.Parallel()
	w := newWorld(t, dates.New(2027, 2, 15))
	alex := w.parent(t)
	old := makeGoal(t, alex, habitBody("Reading", body{
		"dueOn": "2027-02-07", "audience": "people", "tracking": "each",
		"people":  []body{{"personId": w.finn.ID, "role": "owner"}, {"personId": w.wren.ID, "role": "owner"}},
		"targets": []body{{"personId": w.finn.ID, "targetMilli": 3000}, {"personId": w.wren.ID, "targetMilli": 3000}},
	}))
	log := func(goalID, person int64, day dates.Date) {
		send[wire.GoalEntry](t, alex, http.MethodPost, goalPath(goalID)+"/entries", body{"valueMilli": 1000, "on": day.String(), "personId": person}, http.StatusOK)
	}
	for week, monday := range []dates.Date{dates.New(2027, 1, 4), dates.New(2027, 1, 11), dates.New(2027, 1, 18), dates.New(2027, 1, 25), dates.New(2027, 2, 1)} {
		for d := range 3 {
			log(old.ID, w.finn.ID, monday.AddDays(d))
			if week < 2 { // Wren stops after two weeks
				log(old.ID, w.wren.ID, monday.AddDays(d))
			}
		}
	}
	again := send[wire.GoalDetail](t, alex, http.MethodPost, repeatPath(old.ID), body{}, http.StatusCreated)
	for d := range 3 {
		log(again.ID, w.finn.ID, dates.New(2027, 2, 8).AddDays(d))
		log(again.ID, w.wren.ID, dates.New(2027, 2, 8).AddDays(d))
	}
	got := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(again.ID), nil, http.StatusOK)
	counts := map[int64]int{}
	for _, tr := range got.Tracks {
		if tr.PersonID != nil && tr.Streak != nil {
			counts[*tr.PersonID] = tr.Streak.Count
		}
	}
	if counts[w.finn.ID] != 6 || counts[w.wren.ID] != 1 {
		t.Errorf("streaks by person %v, want Finn 6 (five weeks and the new one) and Wren 1 (she stopped)", counts)
	}
}
