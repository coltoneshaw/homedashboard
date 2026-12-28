package httpapi

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// pinRoute is one parent-only write the bare wall sends with a parent's PIN,
// and how to tell from the database whether it happened.
type pinRoute struct {
	name   string
	method string
	// path and body are for one goal (0 for a route that has none).
	path func(goalID int64) string
	body any
	// needsGoal makes a goal for the request to act on.
	needsGoal bool
	// status is what the route answers when it works.
	status int
	// written reports whether the write is in the database.
	written func(t *testing.T, ts *testServer, goalID int64) bool
	// actor reads who the write says did it: its own record where it has
	// one, and the request's line in Admin's log, which every write has.
	// kind is the operation's id in that log.
	kind string
	// creatorOf is the person stored on the row as its maker; nil where
	// the route stores none.
	creatorOf func(t *testing.T, ts *testServer, goalID int64) *int64
}

const (
	pinJobTitle  = "Pin route job"
	pinGoalTitle = "Pin route goal"
	pinGoalEdit  = "Pin route goal, edited"
)

func countWhere(t *testing.T, ts *testServer, query string, args ...any) int {
	t.Helper()
	n, err := store.QueryOne(t.Context(), ts.DB, "count rows", store.Value[int], query, args...)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// theParentPINRoutes are the three routes the bare wall sends with the
// header: add a job, add a goal, and change a goal (an edit, and End).
func theParentPINRoutes() []pinRoute {
	goalPath := func(id int64) string { return fmt.Sprintf("/api/v1/goals/%d", id) }
	goalWhere := func(t *testing.T, ts *testServer, title string) bool {
		return countWhere(t, ts, `SELECT count(*)::int FROM goals WHERE title = $1`, title) > 0
	}
	creator := func(t *testing.T, ts *testServer, goalID int64) *int64 {
		t.Helper()
		by, err := store.QueryOne(t.Context(), ts.DB, "who made the goal", store.Value[*int64],
			`SELECT created_by_id FROM goals WHERE title = $1`, pinGoalTitle)
		if err != nil {
			t.Fatal(err)
		}
		return by
	}
	return []pinRoute{
		{
			name: "add a chore job", method: http.MethodPost, status: http.StatusCreated,
			path: func(int64) string { return "/api/v1/chores/jobs" },
			body: wire.ChoreJobInput{Title: pinJobTitle, Repeat: &wire.Repeat{Every: "day", Interval: 1}, Stars: 1, DayPart: "anytime"},
			written: func(t *testing.T, ts *testServer, _ int64) bool {
				return countWhere(t, ts, `SELECT count(*)::int FROM chore_jobs WHERE title = $1`, pinJobTitle) > 0
			},
			kind: "add-chore-job",
		},
		{
			name: "add a goal", method: http.MethodPost, status: http.StatusOK,
			path: func(int64) string { return "/api/v1/goals" },
			// The container and the owner are filled in by the test.
			body: wire.GoalNew{Title: pinGoalTitle},
			written: func(t *testing.T, ts *testServer, _ int64) bool {
				return goalWhere(t, ts, pinGoalTitle)
			},
			kind: "create-goal", creatorOf: creator,
		},
		{
			name: "edit a goal", method: http.MethodPatch, status: http.StatusOK, needsGoal: true,
			path: goalPath,
			body: wire.GoalChange{Title: kit.Ptr(pinGoalEdit)},
			written: func(t *testing.T, ts *testServer, _ int64) bool {
				return goalWhere(t, ts, pinGoalEdit)
			},
			kind: "change-goal",
		},
		{
			name: "end a goal", method: http.MethodPatch, status: http.StatusOK, needsGoal: true,
			path: goalPath,
			body: wire.GoalChange{State: kit.Ptr("closed"), Outcome: kit.Ptr("dropped")},
			written: func(t *testing.T, ts *testServer, id int64) bool {
				return countWhere(t, ts, `SELECT count(*)::int FROM goals WHERE id = $1 AND outcome IS NOT NULL`, id) > 0
			},
			kind: "change-goal",
		},
	}
}

// TestParentPINOnTheWallsRoutes: the routes the bare wall sends with a
// parent's PIN do what the header promises, route by route: no PIN is
// refused with parent_needed, a right parent's PIN works as that parent and
// leaves the screen as it was, a wrong one counts toward the cap, and a
// kid's is refused. Each case has a device of its own, so counts do not mix.
func TestParentPINOnTheWallsRoutes(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, _, _ := pinPeople(t, ts)
	fi := ts.Person(t, "Fi")
	parent := ts.AsPerson(t, alex.ID)

	container := apitest.Decode[wire.GoalContainer](t,
		apitest.Do(t, parent, http.MethodPost, "/api/v1/goal-containers", wire.GoalContainerInput{Name: "Pin routes"}))
	target := int64(3000)
	newGoal := func(title string) wire.GoalNew {
		return wire.GoalNew{
			ContainerID: container.ID, Title: title, TypeKey: "habit", Frame: "repeating", Period: "week",
			Rhythm: "week", TargetMilli: &target, StartOn: "2026-12-14", Audience: "people", Tracking: "each",
			OwnerIDs: []int64{fi.ID},
		}
	}

	// prepare makes the goal a route acts on, as the parent, and fills in
	// a new goal's body.
	prepare := func(t *testing.T, r pinRoute) (goalID int64, body any) {
		t.Helper()
		body = r.body
		if _, isNew := r.body.(wire.GoalNew); isNew {
			body = newGoal(pinGoalTitle)
		}
		if r.needsGoal {
			made := apitest.Decode[wire.GoalDetail](t,
				apitest.Do(t, parent, http.MethodPost, "/api/v1/goals", newGoal(pinGoalTitle)))
			goalID = made.ID
		}
		return goalID, body
	}
	// reset takes away what a case left, as the database, so the next
	// starts from nothing.
	reset := func(t *testing.T) {
		t.Helper()
		if err := store.Exec(t.Context(), ts.DB, "clear the jobs", `DELETE FROM chore_jobs WHERE title = $1`, pinJobTitle); err != nil {
			t.Fatal(err)
		}
		if err := store.Exec(t.Context(), ts.DB, "clear the goals", `DELETE FROM goals WHERE title IN ($1, $2)`,
			pinGoalTitle, pinGoalEdit); err != nil {
			t.Fatal(err)
		}
	}

	for _, r := range theParentPINRoutes() {
		cases := []struct {
			name string
			run  func(t *testing.T, wall *apitest.Client, goalID int64, body any)
		}{
			{"no PIN is parent_needed and writes nothing", func(t *testing.T, wall *apitest.Client, goalID int64, body any) {
				resp := apitest.Do(t, wall, r.method, r.path(goalID), body)
				apitest.WantStatus(t, resp, http.StatusForbidden)
				problem := apitest.Decode[struct {
					Type string `json:"type"`
				}](t, resp)
				if problem.Type != kit.ParentNeeded {
					t.Errorf("problem type %q, want %q", problem.Type, kit.ParentNeeded)
				}
				if r.written(t, ts, goalID) {
					t.Error("the write is there")
				}
				wantStill(t, wall, 0)
			}},
			{"a right parent's PIN works as that parent", func(t *testing.T, wall *apitest.Client, goalID int64, body any) {
				resp := apitest.Do(t, withPIN(wall, alexPIN), r.method, r.path(goalID), body)
				apitest.WantStatus(t, resp, r.status)
				wantPadSignIn(t, r.name, resp)
				wantStill(t, wall, 0)
				if !r.written(t, ts, goalID) {
					t.Error("the write is not there")
				}
				// Admin's log has every write, and says who did it.
				entries, err := ts.DB.LogEntries(t.Context(), store.LogFilter{Kind: r.kind, Levels: allLevels, Limit: 50})
				if err != nil {
					t.Fatal(err)
				}
				if len(entries) == 0 {
					t.Fatalf("no log entry for %s", r.kind)
				}
				if e := entries[0]; e.Actor != "person" || e.ActorPersonID == nil || *e.ActorPersonID != alex.ID {
					t.Errorf("the log says %s did it, person %v, want person %d", e.Actor, e.ActorPersonID, alex.ID)
				}
				if r.creatorOf != nil {
					if by := r.creatorOf(t, ts, goalID); by == nil || *by != alex.ID {
						t.Errorf("created_by_id = %v, want %d", by, alex.ID)
					}
				}
			}},
			{"a wrong PIN is 401, writes nothing and counts toward the cap", func(t *testing.T, wall *apitest.Client, goalID int64, body any) {
				for i, want := range []string{
					"Wrong PIN. 4 tries left.", "Wrong PIN. 3 tries left.", "Wrong PIN. 2 tries left.", "Wrong PIN. 1 try left.",
				} {
					resp := apitest.Do(t, withPIN(wall, wrongPIN), r.method, r.path(goalID), body)
					if got := apitest.WantProblem(t, resp, http.StatusUnauthorized); got != want {
						t.Errorf("wrong PIN %d: %q, want %q", i+1, got, want)
					}
				}
				// The fifth locks the screen's PINs, as at sign-in; with
				// it locked a right PIN is answered 429.
				resp := apitest.Do(t, withPIN(wall, wrongPIN), r.method, r.path(goalID), body)
				if got := apitest.WantProblem(t, resp, http.StatusUnauthorized); got != "Too many wrong PINs. Try again after 10:20 AM." {
					t.Errorf("the fifth wrong PIN: %q", got)
				}
				resp = apitest.Do(t, withPIN(wall, alexPIN), r.method, r.path(goalID), body)
				apitest.WantStatus(t, resp, http.StatusTooManyRequests)
				if r.written(t, ts, goalID) {
					t.Error("the write is there")
				}
				wantStill(t, wall, 0)
			}},
			{"a kid's right PIN is 403 and writes nothing", func(t *testing.T, wall *apitest.Client, goalID int64, body any) {
				resp := apitest.Do(t, withPIN(wall, fiPIN), r.method, r.path(goalID), body)
				if got := apitest.WantProblem(t, resp, http.StatusForbidden); got != "That is not a parent's PIN." {
					t.Errorf("a kid's PIN: %q", got)
				}
				if r.written(t, ts, goalID) {
					t.Error("the write is there")
				}
				wantStill(t, wall, 0)
			}},
		}
		for _, c := range cases {
			t.Run(r.name+": "+c.name, func(t *testing.T) {
				// Not parallel: the cases count rows in one database.
				reset(t)
				goalID, body := prepare(t, r)
				c.run(t, ts.AsDevice(t), goalID, body)
			})
		}
	}
}

// TestParentPINDeleteGoalFromTheBareWall states what DELETE /goals/{id} does
// today from a bare wall with a right parent's PIN. The web does not offer
// Delete there, so this is the route's answer written down.
func TestParentPINDeleteGoalFromTheBareWall(t *testing.T) {
	t.Parallel()
	ts := newTestServer(t)
	alex, _, _ := pinPeople(t, ts)
	fi := ts.Person(t, "Fi")
	parent := ts.AsPerson(t, alex.ID)
	container := apitest.Decode[wire.GoalContainer](t,
		apitest.Do(t, parent, http.MethodPost, "/api/v1/goal-containers", wire.GoalContainerInput{Name: "Pin delete"}))
	target := int64(3000)
	made := apitest.Decode[wire.GoalDetail](t, apitest.Do(t, parent, http.MethodPost, "/api/v1/goals", wire.GoalNew{
		ContainerID: container.ID, Title: pinGoalTitle, TypeKey: "habit", Frame: "repeating", Period: "week",
		Rhythm: "week", TargetMilli: &target, StartOn: "2026-12-14", Audience: "people", Tracking: "each",
		OwnerIDs: []int64{fi.ID},
	}))
	wall := ts.AsDevice(t)
	path := fmt.Sprintf("/api/v1/goals/%d", made.ID)

	// No PIN: the bare wall is refused, and the goal stays.
	resp := apitest.Do(t, wall, http.MethodDelete, path, nil)
	apitest.WantStatus(t, resp, http.StatusForbidden)
	if countWhere(t, ts, `SELECT count(*)::int FROM goals WHERE id = $1`, made.ID) != 1 {
		t.Fatal("the goal went without a PIN")
	}

	// A right parent's PIN deletes an empty goal and signs the parent in;
	// without that cookie the screen is still the bare wall.
	resp = apitest.Do(t, withPIN(wall, alexPIN), http.MethodDelete, path, nil)
	apitest.WantStatus(t, resp, http.StatusNoContent)
	wantPadSignIn(t, "delete a goal", resp)
	wantStill(t, wall, 0)
	if countWhere(t, ts, `SELECT count(*)::int FROM goals WHERE id = $1`, made.ID) != 0 {
		t.Error("the goal is still there")
	}
}
