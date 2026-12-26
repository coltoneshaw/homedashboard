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

func threeLifts(person int64) wire.FitnessSessionInput {
	return sessionOf(person,
		wire.FitnessLift{Name: "A", Sets: sets(2, 5, 1000)},
		wire.FitnessLift{Name: "B", Sets: sets(1, 5, 1000)},
		wire.FitnessLift{Name: "C", Sets: sets(3, 5, 1000)})
}

// Removing or moving an exercise renumbers the places and the sets from 1, in
// the new order.
func TestRemoveAndMoveAnExercise(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		method string
		path   string
		body   any
		want   []string
	}{
		{"remove first", http.MethodDelete, "/1", nil, []string{"B", "C"}},
		{"remove middle", http.MethodDelete, "/2", nil, []string{"A", "C"}},
		{"remove last", http.MethodDelete, "/3", nil, []string{"A", "B"}},
		{"move first to last", http.MethodPost, "/1/move", wire.FitnessSessionLiftMove{To: 3}, []string{"B", "C", "A"}},
		{"move last to first", http.MethodPost, "/3/move", wire.FitnessSessionLiftMove{To: 1}, []string{"C", "A", "B"}},
		{"move down one", http.MethodPost, "/1/move", wire.FitnessSessionLiftMove{To: 2}, []string{"B", "A", "C"}},
		{"stay", http.MethodPost, "/2/move", wire.FitnessSessionLiftMove{To: 2}, []string{"A", "B", "C"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env, parent, alex := withSquat(t)
			s := start(t, parent, threeLifts(alex))
			count := map[string]int{"A": 2, "B": 1, "C": 3}
			events := env.Published(t)
			resp := apitest.Do(t, parent, tc.method, liftsPath(s.ID)+tc.path, tc.body)
			apitest.WantStatus(t, resp, http.StatusOK)
			got := apitest.Decode[wire.FitnessSession](t, resp)
			if len(got.Lifts) != len(tc.want) {
				t.Fatalf("lifts = %+v", got.Lifts)
			}
			n := 0
			for i, lift := range got.Lifts {
				if lift.Name != tc.want[i] || lift.Order != i+1 || len(lift.Sets) != count[lift.Name] {
					t.Errorf("lift %d = %s place %d with %d sets", i, lift.Name, lift.Order, len(lift.Sets))
				}
				for _, set := range lift.Sets {
					n++
					if set.N != n {
						t.Errorf("%s set numbered %d, want %d", lift.Name, set.N, n)
					}
				}
			}
			if e := events(); !slices.Contains(e, "fitness.session: fitness") {
				t.Errorf("published %v", e)
			}
		})
	}
}

// What cannot be removed or moved is refused, and the session is as it was.
func TestRemoveAndMoveAnExerciseRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		only   bool
		method string
		path   string
		body   any
		want   int
	}{
		{"the only exercise", true, http.MethodDelete, "/1", nil, http.StatusUnprocessableEntity},
		{"remove no such place", false, http.MethodDelete, "/4", nil, http.StatusNotFound},
		{"move no such place", false, http.MethodPost, "/4/move", wire.FitnessSessionLiftMove{To: 1}, http.StatusNotFound},
		{"move past the last", false, http.MethodPost, "/1/move", wire.FitnessSessionLiftMove{To: 4}, http.StatusUnprocessableEntity},
		{"move to no place", false, http.MethodPost, "/1/move", wire.FitnessSessionLiftMove{}, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, parent, alex := withSquat(t)
			in := threeLifts(alex)
			if tc.only {
				in = plankOnly(alex)
			}
			s := start(t, parent, in)
			apitest.WantStatus(t, apitest.Do(t, parent, tc.method, liftsPath(s.ID)+tc.path, tc.body), tc.want)
			got := listSessions(t, parent, "?personId="+itoa(alex))
			if len(got) != 1 || len(got[0].Lifts) != len(s.Lifts) || got[0].Lifts[0].Name != s.Lifts[0].Name {
				t.Errorf("session changed: %+v", got)
			}
		})
	}
	_, parent, _ := withSquat(t)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, liftsPath(99999)+"/1", nil), http.StatusNotFound)
}
