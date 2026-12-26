package fitness_test

import (
	"cmp"
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func liftsPath(id int64) string { return base + "/sessions/" + itoa(id) + "/lifts" }

// withSquat is a world where Alex has a regular lift: a barbell squat.
func withSquat(t *testing.T) (*apitest.Env, *apitest.Client, int64) {
	t.Helper()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, base+"/regulars", wire.FitnessRegularInput{
		PersonID: alex, Name: "Day B", Kind: "lift",
		Lifts: []wire.FitnessRegularLift{{Exercise: "Squat", Sets: 3, Reps: 5, Tenths: 2250, Equipment: "barbell"}},
	}), http.StatusCreated)
	return env, parent, alex
}

func plankOnly(person int64) wire.FitnessSessionInput {
	return sessionOf(person, wire.FitnessLift{Name: "Plank", Sets: []wire.FitnessSet{{Seconds: 60}}})
}

// An exercise added to a session goes last, numbered after the sets there;
// a planned one gets its warmups first.
func TestAddAnExercise(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		in       wire.FitnessSessionLiftInput
		working  wire.FitnessSessionSet
		warmups  bool
		wantSets int
	}{
		{"planned", wire.FitnessSessionLiftInput{Name: "squat", Sets: 3, Reps: 5, Tenths: 2250}, wire.FitnessSessionSet{Reps: 5, Tenths: 2250}, true, 3},
		{"free name", wire.FitnessSessionLiftInput{Name: "Bench", Sets: 2, Reps: 8, Tenths: 600}, wire.FitnessSessionSet{Reps: 8, Tenths: 600}, false, 2},
		{"timed", wire.FitnessSessionLiftInput{Name: "Wall sit", Sets: 1, Seconds: 45}, wire.FitnessSessionSet{Seconds: 45}, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, parent, alex := withSquat(t)
			s := start(t, parent, plankOnly(alex))
			events := env.Published(t)
			resp := apitest.Do(t, parent, http.MethodPost, liftsPath(s.ID), tc.in)
			apitest.WantStatus(t, resp, http.StatusCreated)
			got := apitest.Decode[wire.FitnessSession](t, resp)
			if len(got.Lifts) != 2 || got.Lifts[0].Name != "Plank" {
				t.Fatalf("lifts = %+v", got.Lifts)
			}
			added := got.Lifts[1].Sets
			warm := slices.IndexFunc(added, func(s wire.FitnessSessionSet) bool { return !s.IsWarmup })
			if (warm > 0) != tc.warmups || len(added)-warm != tc.wantSets {
				t.Fatalf("sets = %+v", added)
			}
			for i, set := range added {
				want := tc.working
				want.N = i + 2
				if i >= warm && set != want {
					t.Errorf("set %d = %+v, want %+v", i, set, want)
				}
				if set.N != i+2 {
					t.Errorf("set %d numbered %d", i, set.N)
				}
			}
			if e := events(); !slices.Contains(e, "fitness.session: fitness") {
				t.Errorf("published %v", e)
			}
		})
	}
}

// What cannot be added is refused, and the session is as it was. Past 400
// sets counts the planned squat's warmups.
func TestAddAnExerciseRefused(t *testing.T) {
	t.Parallel()
	many := func(n, each int) []wire.FitnessLift {
		out := make([]wire.FitnessLift, n)
		for i := range out {
			out[i] = wire.FitnessLift{Name: "Lift " + itoa(int64(i+1)), Sets: sets(each, 5, 1000)}
		}
		return out
	}
	bench := wire.FitnessSessionLiftInput{Name: "Bench", Sets: 1, Reps: 5}
	for _, tc := range []struct {
		name  string
		lifts []wire.FitnessLift
		in    wire.FitnessSessionLiftInput
		path  string
		want  int
	}{
		{"already there", nil, wire.FitnessSessionLiftInput{Name: " SQUAT", Sets: 1, Reps: 5}, "", http.StatusUnprocessableEntity},
		{"no count", nil, wire.FitnessSessionLiftInput{Name: "Bench", Sets: 1}, "", http.StatusUnprocessableEntity},
		{"both counts", nil, wire.FitnessSessionLiftInput{Name: "Bench", Sets: 1, Reps: 5, Seconds: 5}, "", http.StatusUnprocessableEntity},
		{"no sets", nil, wire.FitnessSessionLiftInput{Name: "Bench", Reps: 5}, "", http.StatusUnprocessableEntity},
		{"no name", nil, wire.FitnessSessionLiftInput{Name: "  ", Sets: 1, Reps: 5}, "", http.StatusUnprocessableEntity},
		{"a 21st exercise", many(20, 1), bench, "", http.StatusUnprocessableEntity},
		{"past 400 sets", many(19, 20), wire.FitnessSessionLiftInput{Name: "Squat", Sets: 20, Reps: 5, Tenths: 2250}, "", http.StatusUnprocessableEntity},
		{"no such session", nil, bench, liftsPath(99999), http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, parent, alex := withSquat(t)
			s := start(t, parent, sessionOf(alex, tc.lifts...))
			path := cmp.Or(tc.path, liftsPath(s.ID))
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, path, tc.in), tc.want)
			if got := listSessions(t, parent, "?personId="+itoa(alex)); len(got) != 1 || len(got[0].Lifts) != len(s.Lifts) {
				t.Errorf("session changed: %+v", got)
			}
		})
	}
}

// A person's exercises are their planned lifts first, with the next weight,
// then what they have lifted; nobody else's list is shown.
func TestExercises(t *testing.T) {
	t.Parallel()
	env, parent, alex := withSquat(t)
	logAs(t, parent, liftOf(alex, day(0), "Bench", 600))
	resp := apitest.Do(t, parent, http.MethodGet, base+"/exercises?personId="+itoa(alex), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.FitnessExercises](t, resp).Exercises
	if len(got) != 2 || got[0].Name != "Squat" || got[0].Sets != 3 || got[0].Tenths != 2250 || got[1].Name != "Bench" || got[1].Sets != 2 || got[1].Reps != 5 || got[1].Tenths < 600 {
		t.Errorf("exercises = %+v", got)
	}
	kid := env.AsPerson(t, env.Person(t, "Fi").ID)
	apitest.WantStatus(t, apitest.Do(t, kid, http.MethodGet, base+"/exercises?personId="+itoa(alex), nil), http.StatusNotFound)
}
