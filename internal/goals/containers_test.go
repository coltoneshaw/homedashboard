package goals_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// body is a request body written as a map, so a test says only what it sends.
type body = map[string]any

// send sends a request and answers the status and the decoded answer.
func send[T any](t *testing.T, c *apitest.Client, method, path string, in any, want int) T {
	t.Helper()
	resp := apitest.Do(t, c, method, path, in)
	apitest.WantStatus(t, resp, want)
	var zero T
	if want == http.StatusNoContent {
		return zero
	}
	return apitest.Decode[T](t, resp)
}

// problem sends a request that must be refused and answers its sentence.
func problem(t *testing.T, c *apitest.Client, method, path string, in any, status int) string {
	t.Helper()
	return apitest.WantProblem(t, apitest.Do(t, c, method, path, in), status)
}

// makeContainer makes a container as Alex and answers it.
func makeContainer(t *testing.T, c *apitest.Client, in body) wire.GoalContainer {
	t.Helper()
	return send[wire.GoalContainer](t, c, http.MethodPost, "/api/v1/goal-containers", in, http.StatusCreated)
}

func TestMakingAContainer(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)

	first := makeContainer(t, alex, body{"name": "Getting outside"})
	if first.Depth != 1 || first.ParentID != nil {
		t.Errorf("a first container on an empty database: depth %d parent %v, want a top one", first.Depth, first.ParentID)
	}
	second := makeContainer(t, alex, body{"name": "Learning"})
	if second.SortOrder <= first.SortOrder {
		t.Errorf("a second lands after the first: orders %d then %d", first.SortOrder, second.SortOrder)
	}
	child := makeContainer(t, alex, body{"name": "Trails", "parentId": first.ID})
	if child.Depth != 2 || child.ParentID == nil || *child.ParentID != first.ID {
		t.Errorf("a child has depth %d, parent %v, want 2 under %d", child.Depth, child.ParentID, first.ID)
	}
	if got := problem(t, alex, http.MethodPost, "/api/v1/goal-containers", body{"name": strings.Repeat("a", 61)}, http.StatusUnprocessableEntity); got == "" {
		t.Error("a name of 61 characters is refused with a sentence")
	}

	grand := makeContainer(t, alex, body{"name": "Long ones", "parentId": child.ID})
	great := makeContainer(t, alex, body{"name": "Ridge", "parentId": grand.ID})
	if got := problem(t, alex, http.MethodPost, "/api/v1/goal-containers", body{"name": "Fifth", "parentId": great.ID}, http.StatusConflict); got != "Containers go four deep at most." {
		t.Errorf("a fifth level says %q", got)
	}

	// A container under a put-away one.
	empty := makeContainer(t, alex, body{"name": "Old"})
	send[wire.GoalContainer](t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", empty.ID), body{"goals": []any{}}, http.StatusOK)
	if got := problem(t, alex, http.MethodPost, "/api/v1/goal-containers", body{"name": "Inside old", "parentId": empty.ID}, http.StatusConflict); got != "That one is put away." {
		t.Errorf("under a put-away container says %q", got)
	}
}

func TestAHeadingWithOneGoalForEach(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	events := w.env.Published(t)

	habit := func(who int64, title string) body {
		return body{
			"title": title, "typeKey": "habit", "frame": "repeating", "period": "week", "startOn": "2027-03-10",
			"audience": "people", "tracking": "each",
			"people":  []body{{"personId": who, "role": "owner"}},
			"targets": []body{{"personId": who, "targetMilli": 3000}},
		}
	}
	c := makeContainer(t, alex, body{"name": "Time with each kid", "goals": []body{habit(w.finn.ID, "Time with Finn"), habit(w.wren.ID, "Time with Wren")}})

	detail := send[wire.GoalContainerDetail](t, alex, http.MethodGet, fmt.Sprintf("/api/v1/goal-containers/%d", c.ID), nil, http.StatusOK)
	if got := titles(detail.Goals); len(got) != 2 {
		t.Fatalf("goals read back inside it: %v, want two", got)
	}
	if n := eventCount(events(), "goal.changed"); n != 1 {
		t.Errorf("one request published goal.changed %d times, want 1", n)
	}

	before := len(send[wire.GoalContainerList](t, alex, http.MethodGet, "/api/v1/goal-containers", nil, http.StatusOK).Containers)
	bad := habit(w.wren.ID, "Broken")
	bad["frame"] = "open" // a habit repeats: not offered over this frame
	problem(t, alex, http.MethodPost, "/api/v1/goal-containers",
		body{"name": "Never made", "goals": []body{habit(w.finn.ID, "Fine"), bad}}, http.StatusUnprocessableEntity)
	after := send[wire.GoalContainerList](t, alex, http.MethodGet, "/api/v1/goal-containers", nil, http.StatusOK)
	if len(after.Containers) != before {
		t.Errorf("a bad goal left %d containers, want %d", len(after.Containers), before)
	}
	if got := len(send[wire.GoalList](t, alex, http.MethodGet, "/api/v1/goals", nil, http.StatusOK).Goals); got != 2 {
		t.Errorf("a bad goal left %d goals, want the first two only", got)
	}
}

// countOf is how many of the published events are of a type.
func eventCount(events []string, name string) int {
	n := 0
	for _, e := range events {
		if strings.Contains(e, name) {
			n++
		}
	}
	return n
}

func TestMovingAContainer(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	a := makeContainer(t, alex, body{"name": "A"})
	b := makeContainer(t, alex, body{"name": "B", "parentId": a.ID})
	c := makeContainer(t, alex, body{"name": "C", "parentId": b.ID})
	other := makeContainer(t, alex, body{"name": "Other"})
	put := func(id int64, in body) *http.Response {
		return apitest.Do(t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d", id), in)
	}
	depths := func() map[string]int {
		out := map[string]int{}
		for _, gc := range send[wire.GoalContainerList](t, alex, http.MethodGet, "/api/v1/goal-containers", nil, http.StatusOK).Containers {
			out[gc.Name] = gc.Depth
		}
		return out
	}

	// Move B (and C under it) beneath Other: B is 2, C is 3.
	apitest.WantStatus(t, put(b.ID, body{"name": "B", "parentId": other.ID}), http.StatusOK)
	if d := depths(); d["B"] != 2 || d["C"] != 3 || d["Other"] != 1 {
		t.Errorf("a move renumbers what is beneath: %v", d)
	}
	// Into itself, and under its own child.
	apitest.WantProblem(t, put(other.ID, body{"name": "Other", "parentId": other.ID}), http.StatusConflict)
	if got := apitest.WantProblem(t, put(other.ID, body{"name": "Other", "parentId": c.ID}), http.StatusConflict); got != "A container cannot go inside itself." {
		t.Errorf("under its own child says %q", got)
	}
	// A move that would make a fifth level: Other (with B, C) under a three-deep chain.
	x := makeContainer(t, alex, body{"name": "X"})
	y := makeContainer(t, alex, body{"name": "Y", "parentId": x.ID})
	z := makeContainer(t, alex, body{"name": "Z", "parentId": y.ID})
	if got := apitest.WantProblem(t, put(other.ID, body{"name": "Other", "parentId": z.ID}), http.StatusConflict); got != "Containers go four deep at most." {
		t.Errorf("a fifth level by a move says %q", got)
	}
	// A put-away container refuses every change.
	send[wire.GoalContainer](t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", a.ID), body{"goals": []any{}}, http.StatusOK)
	if got := apitest.WantProblem(t, put(a.ID, body{"name": "Renamed"}), http.StatusConflict); got != "That one is put away." {
		t.Errorf("changing a put-away container says %q", got)
	}
}

func TestAMoveThatShowsMoreNeedsAYes(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	secret := makeContainer(t, alex, body{"name": "Parents only", "seenBy": body{"audience": "parents"}})
	open := makeContainer(t, alex, body{"name": "Everyone"})
	_ = open
	put := func(in body) *http.Response {
		return apitest.Do(t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d", open.ID), in)
	}
	// Moving the open one under the parents-only one hides it: no question.
	apitest.WantStatus(t, put(body{"name": "Everyone", "parentId": secret.ID}), http.StatusOK)
	// Moving it back to the top shows it to the wall again: asked.
	if got := apitest.WantProblem(t, put(body{"name": "Everyone"}), http.StatusConflict); got != "Moving this shows it to everyone. Move it anyway?" {
		t.Errorf("a move that shows more says %q", got)
	}
	apitest.WantStatus(t, put(body{"name": "Everyone", "isSeenByMoreAccepted": true}), http.StatusOK)
}

func TestDeletingAContainerThatWasNeverUsed(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	del := func(id int64) *http.Response {
		return apitest.Do(t, alex, http.MethodDelete, fmt.Sprintf("/api/v1/goal-containers/%d", id), nil)
	}

	arranged := makeContainer(t, alex, body{"name": "Arranged"})
	key := "goals.container." + fmt.Sprint(arranged.ID)
	if _, err := w.db.BoardPut(t.Context(), key, nil, &store.BoardGrid{Across: 4, Down: 3}); err != nil {
		t.Fatal(err)
	}
	apitest.WantStatus(t, del(arranged.ID), http.StatusNoContent)
	if _, err := w.db.BoardGet(t.Context(), key); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("its arranged board after the delete: %v, want not found", err)
	}
	plain := makeContainer(t, alex, body{"name": "Never arranged"})
	apitest.WantStatus(t, del(plain.ID), http.StatusNoContent)

	holdsContainer := makeContainer(t, alex, body{"name": "Holds one"})
	makeContainer(t, alex, body{"name": "Child", "parentId": holdsContainer.ID})
	holdsGoal := makeContainer(t, alex, body{"name": "Holds a goal", "goals": []body{countGoal("Read", nil)}})
	for _, c := range []wire.GoalContainer{holdsContainer, holdsGoal} {
		if got := apitest.WantProblem(t, del(c.ID), http.StatusConflict); got != "This has been used. Put it away instead." {
			t.Errorf("deleting %q says %q", c.Name, got)
		}
	}
	apitest.WantProblem(t, del(999999), http.StatusNotFound)
}

func TestPuttingAwayAnEmptyContainer(t *testing.T) {
	t.Parallel()
	w := newWorld(t, march10)
	alex := w.parent(t)
	c := makeContainer(t, alex, body{"name": "Quiet"})
	path := fmt.Sprintf("/api/v1/goal-containers/%d/put-away", c.ID)

	away := send[wire.GoalContainer](t, alex, http.MethodPut, path, body{"goals": []any{}}, http.StatusOK)
	if !away.IsPutAway || away.PutAwayOn == nil || *away.PutAwayOn != march10.String() {
		t.Errorf("read back as put away on %v (%v), want %s", away.PutAwayOn, away.IsPutAway, march10)
	}
	apitest.WantProblem(t, apitest.Do(t, alex, http.MethodPut, path, body{"goals": []any{}}), http.StatusConflict)

	back := send[wire.GoalContainer](t, alex, http.MethodDelete, path, nil, http.StatusOK)
	if back.IsPutAway {
		t.Error("restored, it still reads as put away")
	}

	busy := makeContainer(t, alex, body{"name": "Busy", "goals": []body{countGoal("Read", nil)}})
	if got := apitest.WantProblem(t, apitest.Do(t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", busy.ID), body{"goals": []any{}}), http.StatusUnprocessableEntity); got != `Say what becomes of "Read": close it or keep it going somewhere.` {
		t.Errorf("with an open goal inside it says %q", got)
	}

	// A container under one that is put away cannot be restored first.
	parent := makeContainer(t, alex, body{"name": "Parent"})
	kid := makeContainer(t, alex, body{"name": "Kid", "parentId": parent.ID})
	send[wire.GoalContainer](t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", kid.ID), body{"goals": []any{}}, http.StatusOK)
	send[wire.GoalContainer](t, alex, http.MethodPut, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", parent.ID), body{"goals": []any{}}, http.StatusOK)
	apitest.WantProblem(t, apitest.Do(t, alex, http.MethodDelete, fmt.Sprintf("/api/v1/goal-containers/%d/put-away", kid.ID), nil), http.StatusConflict)
}
