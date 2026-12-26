package fitness_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// startRun makes a run regular for the person, with the planned distance
// given (0 for none), and starts a session from it.
func startRun(t *testing.T, c *apitest.Client, person int64, planned int) wire.FitnessSession {
	t.Helper()
	r := apitest.Decode[wire.FitnessRegular](t, apitest.Do(t, c, http.MethodPost, base+"/regulars", wire.FitnessRegularInput{
		PersonID: person, Name: "Easy run", Kind: "run", HundredthMiles: planned,
	}))
	return start(t, c, wire.FitnessSessionInput{PersonID: person, RegularID: &r.ID})
}

// A run regular starts a run: one set, its distance from the plan and its
// time from a ten minute mile when there is no run before it; the lifts sent
// with it are not kept.
func TestARunStartsFromItsPlan(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		planned  int
		wantDist int
		wantSecs int
	}{
		{"planned", 500, 500, 3000},
		{"no plan", 0, 300, 1800},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			parent := env.AsParent(t)
			got := startRun(t, parent, env.Person(t, "Alex").ID, tc.planned)
			if got.Kind != "run" || got.Title != "Easy run" || len(got.Lifts) != 1 || len(got.Lifts[0].Sets) != 1 {
				t.Fatalf("session = %+v", got)
			}
			if want := (wire.FitnessSessionSet{N: 1, Seconds: tc.wantSecs, HundredthMiles: tc.wantDist}); got.Lifts[0].Sets[0] != want {
				t.Errorf("set = %+v, want %+v", got.Lifts[0].Sets[0], want)
			}
		})
	}
}

// A run's next time keeps the pace of the last run.
func TestARunKeepsTheLastPace(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	s := startRun(t, parent, alex, 200)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPatch, setPath(s.ID, 1), wire.FitnessSessionSetInput{Seconds: 960, HundredthMiles: 200, Done: true}), http.StatusOK)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, base+"/sessions/"+itoa(s.ID)+"/finish", nil), http.StatusOK)
	r := apitest.Decode[wire.FitnessRegular](t, apitest.Do(t, parent, http.MethodPost, base+"/regulars", wire.FitnessRegularInput{
		PersonID: alex, Name: "Long run", Kind: "run", HundredthMiles: 400,
	}))
	next := start(t, parent, wire.FitnessSessionInput{PersonID: alex, RegularID: &r.ID})
	if want := (wire.FitnessSessionSet{N: 1, Seconds: 1920, HundredthMiles: 400}); next.Lifts[0].Sets[0] != want {
		t.Errorf("set = %+v, want %+v", next.Lifts[0].Sets[0], want)
	}
}

// A run's set has a distance and a time and nothing else; a lift's set has no
// distance and an hour at most.
func TestChangeARunSet(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	run := startRun(t, parent, env.Person(t, "Alex").ID, 300)
	lift := start(t, parent, sessionOf(env.Person(t, "Jo").ID))
	got := apitest.Decode[wire.FitnessSession](t, apitest.Do(t, parent, http.MethodPatch, setPath(run.ID, 1), wire.FitnessSessionSetInput{Seconds: 5400, HundredthMiles: 1000, Done: true}))
	if want := (wire.FitnessSessionSet{N: 1, Seconds: 5400, HundredthMiles: 1000, Done: true}); got.Lifts[0].Sets[0] != want {
		t.Errorf("set = %+v, want %+v", got.Lifts[0].Sets[0], want)
	}
	for _, tc := range []struct {
		name string
		id   int64
		in   wire.FitnessSessionSetInput
		want string
	}{
		{"a run with no time", run.ID, wire.FitnessSessionSetInput{HundredthMiles: 300}, "A run needs a distance and a time."},
		{"a run with no distance", run.ID, wire.FitnessSessionSetInput{Seconds: 1800}, "A run needs a distance and a time."},
		{"a run with reps", run.ID, wire.FitnessSessionSetInput{Seconds: 1800, HundredthMiles: 300, Reps: 5}, "A run needs a distance and a time."},
		{"a run with weight", run.ID, wire.FitnessSessionSetInput{Seconds: 1800, HundredthMiles: 300, Tenths: 50}, "A run needs a distance and a time."},
		{"a lift with distance", lift.ID, wire.FitnessSessionSetInput{Seconds: 60, HundredthMiles: 300}, "A set has reps or seconds, not both and not neither."},
		{"a lift over an hour", lift.ID, wire.FitnessSessionSetInput{Seconds: 3601}, "A set has reps or seconds, not both and not neither."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPatch, setPath(tc.id, 1), tc.in), http.StatusUnprocessableEntity); got != tc.want {
				t.Errorf("sentence = %q, want %q", got, tc.want)
			}
		})
	}
}

// A run is one set: nothing adds, removes or moves a set or an exercise in it.
func TestARunIsOneSet(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	s := startRun(t, parent, env.Person(t, "Alex").ID, 300)
	path := base + "/sessions/" + itoa(s.ID)
	for _, tc := range []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{"add a set", http.MethodPost, path + "/lifts/Run/sets", nil},
		{"remove a set", http.MethodDelete, setPath(s.ID, 1), nil},
		{"add an exercise", http.MethodPost, path + "/lifts", wire.FitnessSessionLiftInput{Name: "Bench", Sets: 1, Reps: 5}},
		{"remove an exercise", http.MethodDelete, path + "/lifts/1", nil},
		{"move an exercise", http.MethodPost, path + "/lifts/1/move", wire.FitnessSessionLiftMove{To: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := apitest.WantProblem(t, apitest.Do(t, parent, tc.method, tc.path, tc.body), http.StatusUnprocessableEntity); got != "A run is one set." {
				t.Errorf("sentence = %q", got)
			}
		})
	}
}

// Finishing a run logs a run of its distance and time, done or not.
func TestFinishARun(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	s := startRun(t, parent, alex, 310)
	resp := apitest.Do(t, parent, http.MethodPost, base+"/sessions/"+itoa(s.ID)+"/finish", nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	w := apitest.Decode[wire.FitnessWorkoutDetail](t, resp).Workout
	if w.Kind != "run" || w.PersonID != alex || w.Title != "Easy run" || w.HundredthMiles == nil || *w.HundredthMiles != 310 || w.Seconds == nil || *w.Seconds != 1860 {
		t.Errorf("workout = %+v", w)
	}
	if left := listSessions(t, parent, ""); len(left) != 0 {
		t.Errorf("sessions left: %+v", left)
	}
}
