package fitness_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func warmup(reps, tenths int) wire.FitnessSet {
	return wire.FitnessSet{Reps: reps, Tenths: tenths, IsWarmup: true}
}

// A warmup set is kept with the workout and counts for nothing: not the
// weight lifted, not the best in strength, not the next load.
func TestWarmupsAreKeptAndCountForNothing(t *testing.T) {
	t.Parallel()
	env := world(t, 7)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	makeRegular(t, parent, workoutA(alex))
	squat := append([]wire.FitnessSet{warmup(5, 450), warmup(3, 1350)}, sets(5, 5, 2250)...)
	logged := logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(5), Kind: "lift", Lifts: []wire.FitnessLift{
		{Name: "Squat", Sets: squat},
		{Name: "Curl", Sets: []wire.FitnessSet{warmup(10, 200)}},
	}})

	resp := apitest.Do(t, parent, http.MethodGet, base+"/workouts/"+itoa(logged.Workout.ID), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.FitnessWorkoutDetail](t, resp)
	if len(got.Lifts) != 2 || !slices.Equal(got.Lifts[0].Sets, squat) {
		t.Errorf("lifts = %+v, want the warmups kept", got.Lifts)
	}
	if l := got.Workout.TenthsLifted; l == nil || *l != 5*5*2250 {
		t.Errorf("tenths lifted = %v, want only the working sets", l)
	}

	resp = apitest.Do(t, parent, http.MethodGet, base+"/strength?personId="+itoa(alex), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	by := map[string]wire.FitnessStrength{}
	for _, l := range apitest.Decode[wire.FitnessStrengthList](t, resp).Lifts {
		by[l.Lift] = l
	}
	if s := by["Squat"]; len(s.Recent) != 1 || s.Recent[0].Tenths != 2250 || s.NextTenths != 2300 {
		t.Errorf("squat = %+v, want 225 lb as planned and 230 next", s)
	}
	if c, ok := by["Curl"]; ok {
		t.Errorf("curl of only warmups is in strength: %+v", c)
	}
}

// A live session keeps the flag from start to the saved workout.
func TestASessionKeepsItsWarmups(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	s := start(t, parent, sessionOf(alex, wire.FitnessLift{Name: "Squat", Sets: []wire.FitnessSet{warmup(5, 450), {Reps: 5, Tenths: 2250}}}))
	if sets := s.Lifts[0].Sets; len(sets) != 2 || !sets[0].IsWarmup || sets[1].IsWarmup {
		t.Fatalf("started sets = %+v", sets)
	}
	for _, tc := range []struct {
		n  int
		in wire.FitnessSessionSetInput
	}{
		{1, wire.FitnessSessionSetInput{Reps: 5, Tenths: 450, Done: true, IsWarmup: true}},
		{2, wire.FitnessSessionSetInput{Reps: 3, Tenths: 1350, Done: true, IsWarmup: true}},
	} {
		got := apitest.Decode[wire.FitnessSession](t, apitest.Do(t, parent, http.MethodPatch, setPath(s.ID, tc.n), tc.in))
		if st := got.Lifts[0].Sets[tc.n-1]; !st.IsWarmup {
			t.Errorf("set %d = %+v, want a warmup", tc.n, st)
		}
	}
	if got := listSessions(t, parent, ""); len(got) != 1 || !got[0].Lifts[0].Sets[1].IsWarmup {
		t.Errorf("listed = %+v", got)
	}
	resp := apitest.Do(t, parent, http.MethodPost, base+"/sessions/"+itoa(s.ID)+"/finish", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	saved := apitest.Decode[wire.FitnessWorkoutDetail](t, resp)
	want := []wire.FitnessSet{warmup(5, 450), warmup(3, 1350)}
	if len(saved.Lifts) != 1 || !slices.Equal(saved.Lifts[0].Sets, want) {
		t.Errorf("saved = %+v, want %+v", saved.Lifts, want)
	}
}

// The only work set stays while warmups remain, and a warmup may go.
func TestTheOnlyWorkSetStays(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	s := start(t, parent, sessionOf(alex, wire.FitnessLift{Name: "Squat", Sets: []wire.FitnessSet{warmup(5, 450), warmup(3, 1350), {Reps: 5, Tenths: 2250}}}))
	if got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodDelete, setPath(s.ID, 3), nil), http.StatusUnprocessableEntity); got != "An exercise keeps at least one set." {
		t.Errorf("only work set: %q", got)
	}
	got := apitest.Decode[wire.FitnessSession](t, apitest.Do(t, parent, http.MethodDelete, setPath(s.ID, 1), nil))
	if sets := got.Lifts[0].Sets; len(sets) != 2 || !sets[0].IsWarmup || sets[1].IsWarmup {
		t.Errorf("after removing a warmup: %+v", sets)
	}
}
