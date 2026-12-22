package goals_test

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func putAwayPath(id int64) string { return fmt.Sprintf("/api/v1/goal-containers/%d/put-away", id) }

// line is one line of a put-away body.
func line(goalID int64, with body) body {
	l := body{"goalId": goalID}
	for k, v := range with {
		l[k] = v
	}
	return l
}

func TestPuttingAwayAContainerWithOpenGoals(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	summer := makeContainer(t, alex, body{"name": "Summer 2026"})
	inner := makeContainer(t, alex, body{"name": "Outdoors", "parentId": summer.ID})
	next := makeContainer(t, alex, body{"name": "Autumn 2026"})
	reach := makeGoal(t, alex, countGoal("Read", body{"containerId": summer.ID}))
	miss := makeGoal(t, alex, countGoal("Swim", body{"containerId": inner.ID}))
	keep := makeGoal(t, alex, countGoal("Hike", body{"containerId": inner.ID}))
	lines := []body{
		line(reach.ID, body{"outcome": "reached"}),
		line(miss.ID, body{"outcome": "missed"}),
		line(keep.ID, body{"containerId": next.ID}),
	}

	// Refused before anything is written.
	for _, tc := range []struct {
		name  string
		lines []body
		want  int
		said  string
	}{
		{"a goal with no line", lines[:2], http.StatusUnprocessableEntity, `"Hike"`},
		{"a goal not inside", []body{line(999999, body{"outcome": "missed"})}, http.StatusNotFound, ""},
		{"both an outcome and a place", []body{line(reach.ID, body{"outcome": "missed", "containerId": next.ID})}, http.StatusUnprocessableEntity, ""},
		{"neither", []body{line(reach.ID, nil)}, http.StatusUnprocessableEntity, ""},
		{"kept going inside the container", append(slices.Clone(lines[:2]), line(keep.ID, body{"containerId": inner.ID})), http.StatusUnprocessableEntity, ""},
		{"kept going in the container itself", append(slices.Clone(lines[:2]), line(keep.ID, body{"containerId": summer.ID})), http.StatusUnprocessableEntity, ""},
	} {
		got := problem(t, alex, http.MethodPut, putAwayPath(summer.ID), body{"goals": tc.lines}, tc.want)
		if tc.said != "" && !strings.Contains(got, tc.said) {
			t.Errorf("%s: says %q, want it to name %s", tc.name, got, tc.said)
		}
	}
	if got := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(reach.ID), nil, http.StatusOK); got.State == "closed" {
		t.Error("a refused put away closed a goal")
	}

	// A line that names a goal in another container is no line of this one.
	other := makeGoal(t, alex, countGoal("Elsewhere", body{"containerId": next.ID}))
	problem(t, alex, http.MethodPut, putAwayPath(summer.ID), body{"goals": append(slices.Clone(lines), line(other.ID, body{"outcome": "dropped"}))}, http.StatusUnprocessableEntity)

	// A kept goal may not go into a container that is put away.
	gone := makeContainer(t, alex, body{"name": "Gone"})
	send[wire.GoalContainer](t, alex, http.MethodPut, putAwayPath(gone.ID), body{"goals": []any{}}, http.StatusOK)
	problem(t, alex, http.MethodPut, putAwayPath(summer.ID), body{"goals": append(slices.Clone(lines[:2]), line(keep.ID, body{"containerId": gone.ID}))}, http.StatusUnprocessableEntity)

	away := send[wire.GoalContainer](t, alex, http.MethodPut, putAwayPath(summer.ID), body{"goals": lines}, http.StatusOK)
	if !away.IsPutAway || away.PutAwayOn == nil || *away.PutAwayOn != march10.String() {
		t.Errorf("put away on %v, want %s", away.PutAwayOn, march10)
	}
	// Only this one row is stamped.
	byName, _, _ := containers(t, alex, "?state=all")
	if in := byName["Outdoors"]; in.PutAwayOn != nil || !in.IsPutAway {
		t.Errorf("the container inside: put away on %v, away %v; want no stamp of its own but away through the one above", in.PutAwayOn, in.IsPutAway)
	}
	for _, tc := range []struct {
		id        int64
		outcome   string
		container int64
	}{
		{reach.ID, "reached", summer.ID},
		{miss.ID, "missed", inner.ID},
		{keep.ID, "", next.ID},
	} {
		got := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(tc.id), nil, http.StatusOK)
		if got.Outcome != tc.outcome || got.ContainerID != tc.container {
			t.Errorf("goal %d: outcome %q in %d, want %q in %d", tc.id, got.Outcome, got.ContainerID, tc.outcome, tc.container)
		}
	}
	// A second send doubles nothing.
	problem(t, alex, http.MethodPut, putAwayPath(summer.ID), body{"goals": lines}, http.StatusConflict)

	// Nothing here wrote a board row.
	for _, id := range []int64{summer.ID, inner.ID, next.ID} {
		if _, err := w.db.BoardGet(t.Context(), fmt.Sprintf("goals.container.%d", id)); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("container %d has a board after a put away: %v", id, err)
		}
	}
}

func TestPuttingAwayANamedGoalTheReaderMaySeeNot(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	c := makeContainer(t, alex, body{"name": "Mixed"})
	g := makeGoal(t, alex, countGoal("Plain", body{"containerId": c.ID}))
	wall := w.wall(t)
	// The wall is no parent, so a put away is not its to make at all.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, putAwayPath(c.ID), body{"goals": []body{line(g.ID, body{"outcome": "missed"})}}), http.StatusForbidden)
}

func TestRestoringAndReopeningAfterAPutAway(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	c := makeContainer(t, alex, body{"name": "Summer"})
	live := makeContainer(t, alex, body{"name": "Autumn"})
	g := makeGoal(t, alex, countGoal("Read", body{"containerId": c.ID}))
	send[wire.GoalContainer](t, alex, http.MethodPut, putAwayPath(c.ID), body{"goals": []body{line(g.ID, body{"outcome": "reached"})}}, http.StatusOK)

	// Reopening a goal whose container is put away asks where it goes.
	reopen := goalPath(g.ID) + "/outcome"
	problem(t, alex, http.MethodDelete, reopen, nil, http.StatusUnprocessableEntity)
	problem(t, alex, http.MethodDelete, reopen+fmt.Sprintf("?containerId=%d", c.ID), nil, http.StatusConflict)
	got := send[wire.GoalDetail](t, alex, http.MethodDelete, reopen+fmt.Sprintf("?containerId=%d", live.ID), nil, http.StatusOK)
	if got.Outcome != "" || got.ContainerID != live.ID {
		t.Errorf("reopened: outcome %q in %d, want open in %d", got.Outcome, got.ContainerID, live.ID)
	}

	// Bringing the container back leaves a goal where it went.
	back := send[wire.GoalContainer](t, alex, http.MethodDelete, putAwayPath(c.ID), nil, http.StatusOK)
	if back.IsPutAway {
		t.Error("restored, it still reads as put away")
	}
	if got := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(g.ID), nil, http.StatusOK); got.ContainerID != live.ID {
		t.Errorf("the goal came back to %d, want it left in %d", got.ContainerID, live.ID)
	}
	problem(t, alex, http.MethodDelete, putAwayPath(c.ID), nil, http.StatusConflict)
}

func TestThePutAwayList(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	summer := makeContainer(t, alex, body{"name": "Summer 2026"})
	autumn := makeContainer(t, alex, body{"name": "Autumn 2026"})
	reached := makeGoal(t, alex, countGoal("Read", body{"containerId": summer.ID, "frame": "by_date", "period": nil, "dueOn": "2027-06-30"}))
	kept := makeGoal(t, alex, countGoal("Hike", body{"containerId": summer.ID}))
	closedLive := makeGoal(t, alex, countGoal("Swim", body{"containerId": autumn.ID}))
	mistake := makeGoal(t, alex, countGoal("Typo", body{"containerId": autumn.ID}))
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(closedLive.ID)+"/outcome", body{"outcome": "dropped"}, http.StatusOK)
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(mistake.ID)+"/outcome", body{"outcome": "dropped"}, http.StatusOK)
	send[wire.GoalDetail](t, alex, http.MethodPut, goalPath(mistake.ID)+"/archive", nil, http.StatusOK)
	send[wire.GoalContainer](t, alex, http.MethodPut, putAwayPath(summer.ID), body{"goals": []body{
		line(reached.ID, body{"outcome": "reached"}), line(kept.ID, body{"containerId": autumn.ID}),
	}}, http.StatusOK)

	list := read[wire.GoalPutAwayList](t, alex, "/api/v1/goal-put-away")
	if len(list.Groups) != 2 || list.Groups[0].Container == nil || list.Groups[1].Container != nil {
		t.Fatalf("groups %+v, want the put-away container and then the closed goals of live ones", list.Groups)
	}
	if got := list.Groups[0].Container.Name; got != "Summer 2026" {
		t.Errorf("the first group is %q", got)
	}
	rows := map[string]wire.GoalPutAwayRow{}
	for _, g := range list.Groups[0].Goals {
		rows[g.Goal.Title] = g
	}
	if got := rows["Read"]; got.EndedLabel != "Put away with Summer 2026" || !got.CanRepeat {
		t.Errorf("the goal closed with it: %+v", got)
	}
	if got := rows["Hike"]; got.KeptIn != "Still going in Autumn 2026" || got.EndedLabel != "Put away with Summer 2026" || got.CanRepeat {
		t.Errorf("the goal kept going: %+v", got)
	}
	last := list.Groups[1].Goals
	if len(last) != 1 || last[0].Goal.Title != "Swim" || last[0].EndedLabel != "Ended in March" || len(last[0].Goal.ContainerPath) == 0 {
		t.Errorf("the closed goals of live containers: %+v, want Swim alone (an archived goal is not listed)", last)
	}

	// The wall may see what the household's rules show it, and nothing more.
	w.forParents(t, "goals.container."+fmt.Sprint(summer.ID))
	wall := read[wire.GoalPutAwayList](t, w.wall(t), "/api/v1/goal-put-away")
	for _, g := range wall.Groups {
		if g.Container != nil && g.Container.ID == summer.ID {
			t.Error("the wall is shown a put-away container it may not see")
		}
	}
	if !wall.IsMoreForParents {
		t.Error("the wall is not told something was left out")
	}
}
