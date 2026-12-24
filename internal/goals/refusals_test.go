package goals_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A container that is not there is a 404 on every route that names one.
func TestContainerRoutesRefuseAContainerThatIsNotThere(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		method   string
		path     string
		body     any
		sentence string
	}{
		{"putting it away", http.MethodPut, containersPath + "/99999/put-away", nil, "Not found"},
		{"bringing it back", http.MethodDelete, containersPath + "/99999/put-away", nil, "Not found"},
		{"changing it", http.MethodPut, containersPath + "/99999", wire.GoalContainerChange{Name: "Gone"}, "Not found"},
		{"reading its entries", http.MethodGet, containersPath + "/99999/entries?from=2027-03-01&to=2027-03-10", nil, "Not found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			resp := apitest.Do(t, w.parent(t), tc.method, tc.path, tc.body)
			if got := apitest.WantProblem(t, resp, http.StatusNotFound); got != tc.sentence {
				t.Errorf("said %q, want %q", got, tc.sentence)
			}
		})
	}
}

// Ticking a step names a goal and a step of it; neither may be missing, and
// a step of another list is not this list's.
func TestSetGoalStepRefusesWhatIsNotThere(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		path     func(list, other goals.MadeGoal) string
		sentence string
	}{
		{"a goal that is not there", func(list, _ goals.MadeGoal) string {
			return fmt.Sprintf("/api/v1/goals/99999/steps/%d", list.Steps[0].ID)
		}, "Not found"},
		{"a step that is not there", func(list, _ goals.MadeGoal) string {
			return fmt.Sprintf("/api/v1/goals/%d/steps/99999", list.Goal.ID)
		}, "Not found"},
		{"a step of another list", func(list, other goals.MadeGoal) string {
			return fmt.Sprintf("/api/v1/goals/%d/steps/%d", list.Goal.ID, other.Steps[0].ID)
		}, "Not found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, march10)
			list := goals.AChecklist(t, w.db)
			other := goals.AChecklist(t, w.db)
			resp := apitest.Do(t, w.parent(t), http.MethodPut, tc.path(list, other), wire.GoalStepSet{IsDone: true})
			if got := apitest.WantProblem(t, resp, http.StatusNotFound); got != tc.sentence {
				t.Errorf("said %q, want %q", got, tc.sentence)
			}
		})
	}
}
