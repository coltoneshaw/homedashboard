package fitness_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// finished is a run that began at noon UTC on the Monday.
func finished(person int64, change func(*wire.FitnessWorkoutImport)) wire.FitnessWorkoutImport {
	in := wire.FitnessWorkoutImport{
		PersonID: person, Kind: "run", Start: time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC),
		Seconds: 1815, HundredthMiles: 312, SourceID: "A1",
	}
	if change != nil {
		change(&in)
	}
	return in
}

func importAs(t *testing.T, c *apitest.Client, in wire.FitnessWorkoutImport) wire.FitnessWorkoutDetail {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPost, base+"/workouts/import", in)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FitnessWorkoutDetail](t, resp)
}

func TestAFinishedWorkoutIsFiled(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name                  string
		change                func(*wire.FitnessWorkoutImport)
		miles, seconds, lifts int
		title                 string
		minutes               int // sent for an other session only
	}{
		{"a run", nil, 312, 1815, 0, "", 0},
		{"a lift keeps no time or distance", func(in *wire.FitnessWorkoutImport) { in.Kind = "lift" }, 0, 0, 0, "", 0},
		{"a lift with sets", func(in *wire.FitnessWorkoutImport) {
			in.Kind, in.Lifts = "lift", []wire.FitnessLift{{Name: "Squat", Sets: []wire.FitnessSet{{Reps: 5, Tenths: 1350}}}}
		}, 0, 0, 1, "", 0},
		{"an other session keeps its seconds", func(in *wire.FitnessWorkoutImport) { in.Kind, in.Title = "other", "Cycling" }, 0, 0, 0, "Cycling", 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			got := importAs(t, env.AsParent(t), finished(env.Person(t, "Alex").ID, tc.change))
			w := got.Workout
			minutes := 0
			if w.Minutes != nil {
				minutes = *w.Minutes
			}
			if val(w.HundredthMiles) != tc.miles || val(w.Seconds) != tc.seconds || len(got.Lifts) != tc.lifts || w.Title != tc.title || minutes != tc.minutes || w.Day != day(0) {
				t.Errorf("filed %+v with %d lifts", w, len(got.Lifts))
			}
		})
	}
}

// The day is the start's in the household's zone, not in UTC.
func TestAnImportIsFiledOnTheHouseholdsDay(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	got := importAs(t, env.AsParent(t), finished(env.Person(t, "Alex").ID, func(in *wire.FitnessWorkoutImport) {
		in.Start = time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC)
	}))
	if got.Workout.Day != day(0) {
		t.Errorf("day %s, want %s", got.Workout.Day, day(0))
	}
}

func TestTheSameSourceIDAnswersTheWorkoutAlreadyFiled(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	events := env.Published(t)
	first := importAs(t, parent, finished(alex, nil))
	again := importAs(t, parent, finished(alex, func(in *wire.FitnessWorkoutImport) { in.HundredthMiles, in.Kind = 0, "other" }))
	if again.Workout.ID != first.Workout.ID || val(again.Workout.HundredthMiles) != 312 {
		t.Errorf("again %+v, first %+v", again.Workout, first.Workout)
	}
	if other := importAs(t, parent, finished(jo, nil)); other.Workout.ID == first.Workout.ID {
		t.Error("one person's source id took another's workout")
	}
	if !slices.Contains(events(), "fitness.logged: fitness") {
		t.Error("nothing told Fitness")
	}
}

func TestWhoMayImportAWorkout(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		as     func(*testing.T, *apitest.Env) *apitest.Client
		person string
		want   int
	}{
		{"a parent for themselves", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, "Alex", http.StatusOK},
		{"a parent for the other parent", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, "Jo", http.StatusOK},
		{"a kid", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, "Alex", http.StatusForbidden},
		{"a wall a parent locked", func(t *testing.T, e *apitest.Env) *apitest.Client { return lockedWall(t, e) }, "Alex", http.StatusForbidden},
		{"a bare wall", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, "Alex", http.StatusForbidden},
		{"a write token", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, "Alex", http.StatusForbidden},
		{"nobody signed in", func(_ *testing.T, e *apitest.Env) *apitest.Client { return e.Anonymous() }, "Alex", http.StatusUnauthorized},
		{"a kid is not kept", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, "Fi", http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			in := finished(env.Person(t, tc.person).ID, nil)
			apitest.WantStatus(t, apitest.Do(t, tc.as(t, env), http.MethodPost, base+"/workouts/import", in), tc.want)
		})
	}
}

func TestAnImportIsRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		change func(*wire.FitnessWorkoutImport)
	}{
		{"a run with no distance", func(in *wire.FitnessWorkoutImport) { in.HundredthMiles = 0 }},
		{"an other session with no name", func(in *wire.FitnessWorkoutImport) { in.Kind = "other" }},
		{"no source id", func(in *wire.FitnessWorkoutImport) { in.SourceID = "" }},
		{"no time", func(in *wire.FitnessWorkoutImport) { in.Seconds = 0 }},
		{"a day still to come", func(in *wire.FitnessWorkoutImport) { in.Start = in.Start.AddDate(0, 1, 0) }},
		{"a run with lifts", func(in *wire.FitnessWorkoutImport) { in.Lifts = []wire.FitnessLift{{Name: "Squat"}} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			in := finished(env.Person(t, "Alex").ID, tc.change)
			apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPost, base+"/workouts/import", in), http.StatusUnprocessableEntity)
		})
	}
}

// val is the number sent, or nought when none is.
func val(n *int) int {
	if n == nil {
		return 0
	}
	return *n
}
