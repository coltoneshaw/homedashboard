package fitness_test

import (
	"net/http"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Plans replaced at the same moment take turns: every one is answered, and
// what is kept is one of them whole, never a mix.
func TestPlansReplacedTogetherTakeTurns(t *testing.T) {
	t.Parallel()
	env := world(t, 1)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	plans := [][]wire.FitnessPlanDay{
		{planDay(1, "run"), planDay(3, "run"), planDay(5, "run")},
		{planDay(2, "lift"), planDay(4, "lift")},
		{planDay(1, "run"), planDay(1, "lift"), planDay(7, "lift")},
	}
	var wg sync.WaitGroup
	statuses := make([]int, 12)
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := apitest.Do(t, parent, http.MethodPut, base+"/plan/"+itoa(alex), wire.FitnessPlanInput{Days: plans[i%len(plans)]})
			statuses[i] = resp.StatusCode
			_ = resp.Body.Close()
		}()
	}
	wg.Wait()
	for i, status := range statuses {
		if status != http.StatusOK {
			t.Errorf("replacement %d answered %d", i, status)
		}
	}
	var kept []wire.FitnessPlanDay
	for _, p := range getWeek(t, parent).People {
		if p.PersonID == alex {
			kept = p.Plan
		}
	}
	for _, plan := range plans {
		if len(plan) == len(kept) && equalPlans(plan, kept) {
			return
		}
	}
	t.Errorf("the kept plan %v is none of the plans sent", kept)
}

func equalPlans(a, b []wire.FitnessPlanDay) bool {
	for _, d := range a {
		found := false
		for _, e := range b {
			found = found || d == e
		}
		if !found {
			return false
		}
	}
	return true
}

// Workouts logged at the same moment are all kept, each with its own sets.
func TestWorkoutsLoggedTogetherAreAllKept(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	const n = 12
	var wg sync.WaitGroup
	statuses := make([]int, n)
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := apitest.Do(t, parent, http.MethodPost, base+"/workouts", liftOf(alex, day(i%3), "Squat", 2250+10*i))
			statuses[i] = resp.StatusCode
			_ = resp.Body.Close()
		}()
	}
	wg.Wait()
	for i, status := range statuses {
		if status != http.StatusCreated {
			t.Errorf("log %d answered %d", i, status)
		}
	}
	history := apitest.Decode[wire.FitnessWorkouts](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts", nil))
	if len(history.Workouts) != n {
		t.Fatalf("%d workouts kept, want %d", len(history.Workouts), n)
	}
	for _, w := range history.Workouts {
		if w.LiftCount == nil || *w.LiftCount != 1 || w.TenthPoundsLifted == nil || *w.TenthPoundsLifted%10 != 0 {
			t.Errorf("workout %d is not whole: %+v", w.ID, w)
		}
	}
	strength := apitest.Decode[wire.FitnessStrengthList](t, apitest.Do(t, parent, http.MethodGet, base+"/strength", nil))
	if len(strength.Lifts) != 1 || strength.Lifts[0].BestTenthPound != 2250+10*(n-1) {
		t.Errorf("strength %+v", strength.Lifts)
	}
}

// A workout removed while it is logged again, or removed twice at once, is
// a 204 and a 404, never a 500.
func TestRemovingAWorkoutTwiceAtOnce(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	made := logAs(t, parent, liftOf(alex, day(0), "Squat", 2250))
	var wg sync.WaitGroup
	statuses := make([]int, 6)
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := apitest.Do(t, parent, http.MethodDelete, base+"/workouts/"+itoa(made.Workout.ID), nil)
			statuses[i] = resp.StatusCode
			_ = resp.Body.Close()
		}()
	}
	wg.Wait()
	gone := 0
	for _, status := range statuses {
		switch status {
		case http.StatusNoContent:
			gone++
		case http.StatusNotFound:
		default:
			t.Errorf("a remove answered %d", status)
		}
	}
	if gone != 1 {
		t.Errorf("%d removes took it, want 1", gone)
	}
}
