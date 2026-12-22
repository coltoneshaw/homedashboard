package goals_test

import (
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// twiceAtOnce sends one request from two goroutines and answers the statuses.
func twiceAtOnce(t *testing.T, c *apitest.Client, method, path string, in any) []int {
	t.Helper()
	statuses := make([]int, 2)
	var wg sync.WaitGroup
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := apitest.Do(t, c, method, path, in)
			statuses[i] = resp.StatusCode
			_ = resp.Body.Close()
		}()
	}
	wg.Wait()
	slices.Sort(statuses)
	return statuses
}

func TestTwoPutsAwayAtOnceStampOnceAndTheSecondIsAConflict(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)

	empty := makeContainer(t, alex, body{"name": "Quiet"})
	if got := twiceAtOnce(t, alex, http.MethodPut, putAwayPath(empty.ID), body{"goals": []any{}}); !slices.Equal(got, []int{200, 409}) {
		t.Errorf("two puts away of an empty container answered %v, want one 200 and one 409", got)
	}

	full := makeContainer(t, alex, body{"name": "Busy"})
	g := makeGoal(t, alex, countGoal("Read", body{"containerId": full.ID}))
	in := body{"goals": []body{line(g.ID, body{"outcome": "reached"})}}
	if got := twiceAtOnce(t, alex, http.MethodPut, putAwayPath(full.ID), in); !slices.Equal(got, []int{200, 409}) {
		t.Errorf("two puts away of a container with a goal answered %v, want one 200 and one 409", got)
	}
}

func TestPutAwayWritesNoBoardAndIsOneStamp(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	outer := makeContainer(t, alex, body{"name": "Summer"})
	next := makeContainer(t, alex, body{"name": "Autumn"})
	closed := makeGoal(t, alex, countGoal("Read", body{"containerId": outer.ID}))
	kept := makeGoal(t, alex, countGoal("Hike", body{"containerId": outer.ID}))
	loggedOKByPath(t, alex, kept.ID, "2027-03-10")

	// The Goals board, arranged before anything is put away.
	items := []store.BoardItem{
		{ID: fmt.Sprintf("goals.container:%d", outer.ID), Widget: "goals.container", Cols: 2, Rows: 2},
		{ID: fmt.Sprintf("goals.goal:%d", closed.ID), Widget: "goals.goal", Cols: 1, Rows: 1},
		{ID: fmt.Sprintf("goals.goal:%d", kept.ID), Widget: "goals.goal", Cols: 1, Rows: 1},
	}
	if _, err := w.db.BoardPut(t.Context(), "goals", items, &store.BoardGrid{Across: 4, Down: 3}); err != nil {
		t.Fatal(err)
	}
	_, boardBefore := get(t, alex, "/api/v1/boards/goals")
	before := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(kept.ID), nil, http.StatusOK)

	events := w.env.Published(t)
	in := body{"goals": []body{line(closed.ID, body{"outcome": "reached"}), line(kept.ID, body{"containerId": next.ID})}}
	send[wire.GoalContainer](t, alex, http.MethodPut, putAwayPath(outer.ID), in, http.StatusOK)
	if got := events(); !slices.Equal(got, []string{"goal.changed: goals,todos,calendar"}) {
		t.Errorf("a put away published %v, want one goal.changed on goals, todos and calendar", got)
	}
	if _, got := get(t, alex, "/api/v1/boards/goals"); got != boardBefore {
		t.Errorf("a put away changed the Goals board:\n%s\nwas\n%s", got, boardBefore)
	}

	after := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(kept.ID), nil, http.StatusOK)
	if after.ID != before.ID || after.ContainerID != next.ID || after.Outcome != "" {
		t.Errorf("the kept goal is %d in %d (%q), want the same goal open in %d", after.ID, after.ContainerID, after.Outcome, next.ID)
	}
	if len(after.Tracks) != 1 || before.Tracks[0].Amounts.CurrentMilli != after.Tracks[0].Amounts.CurrentMilli {
		t.Errorf("the kept goal's entries changed: %+v, was %+v", after.Tracks, before.Tracks)
	}
	revs := containerRevisions(t, w, kept.ID)
	if len(revs) != 1 || revs[0].OldContainerID == nil || *revs[0].OldContainerID != outer.ID || revs[0].NewContainerID == nil || *revs[0].NewContainerID != next.ID {
		t.Fatalf("the kept goal's container revisions are %+v, want one from %d to %d", revs, outer.ID, next.ID)
	}
	closedAt := storedGoal(t, w, closed.ID).ClosedOn

	// The second send changes nothing.
	problem(t, alex, http.MethodPut, putAwayPath(outer.ID), in, http.StatusConflict)
	if got := events(); len(got) != 0 {
		t.Errorf("a refused put away published %v", got)
	}
	if got := containerRevisions(t, w, kept.ID); len(got) != 1 {
		t.Errorf("after the 409 the kept goal has %d container revisions, want 1", len(got))
	}
	if again := storedGoal(t, w, closed.ID).ClosedOn; again != closedAt {
		t.Errorf("the second send closed the goal again: %v, was %v", again, closedAt)
	}

	// Bringing it back leaves the board as it was, too.
	send[wire.GoalContainer](t, alex, http.MethodDelete, putAwayPath(outer.ID), nil, http.StatusOK)
	if _, got := get(t, alex, "/api/v1/boards/goals"); got != boardBefore {
		t.Errorf("a restore changed the Goals board:\n%s\nwas\n%s", got, boardBefore)
	}
}

func storedGoal(t *testing.T, w *world, id int64) goals.GoalRow {
	t.Helper()
	g, err := goals.GetGoal(t.Context(), w.db, id)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func containerRevisions(t *testing.T, w *world, goalID int64) []goals.RevisionRow {
	t.Helper()
	all, err := goals.ListRevisions(t.Context(), w.db, []int64{goalID})
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(all, func(r goals.RevisionRow) bool { return r.Field != "container_id" })
}

// loggedOKByPath logs one unit on a day for a goal, as the parent.
func loggedOKByPath(t *testing.T, c *apitest.Client, goalID int64, day string) {
	t.Helper()
	send[wire.GoalEntry](t, c, http.MethodPost, goalPath(goalID)+"/entries", body{"valueMilli": 1000, "on": day}, http.StatusOK)
}

func TestBringingBackKeepsWhatWasClosedAndWhatWasPutAwayAlone(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	outer := makeContainer(t, alex, body{"name": "Summer"})
	inner := makeContainer(t, alex, body{"name": "Outdoors", "parentId": outer.ID})
	g := makeGoal(t, alex, countGoal("Swim", body{"containerId": inner.ID}))

	// The inner one goes first, with its goal closed.
	send[wire.GoalContainer](t, alex, http.MethodPut, putAwayPath(inner.ID), body{"goals": []body{line(g.ID, body{"outcome": "missed"})}}, http.StatusOK)
	innerStamp := *send[wire.GoalContainer](t, alex, http.MethodGet, fmt.Sprintf("/api/v1/goal-containers/%d", inner.ID), nil, http.StatusOK).PutAwayOn

	w.setToday(march10.AddDays(3))
	alex = w.parent(t)
	send[wire.GoalContainer](t, alex, http.MethodPut, putAwayPath(outer.ID), body{"goals": []any{}}, http.StatusOK)

	// With the one above put away, the inner one cannot be brought back alone.
	problem(t, alex, http.MethodDelete, putAwayPath(inner.ID), nil, http.StatusConflict)

	send[wire.GoalContainer](t, alex, http.MethodDelete, putAwayPath(outer.ID), nil, http.StatusOK)
	byName, _, _ := containers(t, alex, "?state=all")
	if got := byName["Summer"]; got.IsPutAway || got.PutAwayOn != nil {
		t.Errorf("Summer after the restore: %+v", got)
	}
	if got := byName["Outdoors"]; !got.IsPutAway || got.PutAwayOn == nil || *got.PutAwayOn != innerStamp {
		t.Errorf("Outdoors after the restore: away %v on %v, want its own stamp %s kept", got.IsPutAway, got.PutAwayOn, innerStamp)
	}
	if got := send[wire.GoalDetail](t, alex, http.MethodGet, goalPath(g.ID), nil, http.StatusOK); got.Outcome != "missed" {
		t.Errorf("the goal closed with the inner container reads %q, want it still missed", got.Outcome)
	}
	send[wire.GoalContainer](t, alex, http.MethodDelete, putAwayPath(inner.ID), nil, http.StatusOK)
}
