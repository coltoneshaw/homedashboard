package fitness_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func sessionOf(person int64, lifts ...wire.FitnessLift) wire.FitnessSessionInput {
	if len(lifts) == 0 {
		lifts = []wire.FitnessLift{
			{Name: "Squat", Sets: sets(2, 5, 2250)},
			{Name: "Plank", Sets: []wire.FitnessSet{{Seconds: 60}}},
		}
	}
	return wire.FitnessSessionInput{PersonID: person, Title: "Day A", Lifts: lifts}
}

func start(t *testing.T, c *apitest.Client, in wire.FitnessSessionInput) wire.FitnessSession {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPost, base+"/sessions", in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.FitnessSession](t, resp)
}

func setPath(id int64, n int) string {
	return base + "/sessions/" + itoa(id) + "/sets/" + itoa(int64(n))
}

func listSessions(t *testing.T, c *apitest.Client, query string) []wire.FitnessSession {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, base+"/sessions"+query, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FitnessSessions](t, resp).Sessions
}

type asFunc func(*testing.T, *apitest.Env) *apitest.Client

// The same readers as a workout's edit: a parent for themselves or the other
// parent, the admin token; nobody else changes a lift going on.
var sessionWriters = []struct {
	name string
	as   asFunc
	ok   bool
}{
	{"a parent", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, true},
	{"an admin token", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, true},
	{"a kid", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, false},
	{"a locked wall", func(t *testing.T, e *apitest.Env) *apitest.Client { return lockedWall(t, e) }, false},
	{"a bare wall", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, false},
	{"a read token", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, false},
	{"a write token", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, false},
}

// Who may start, change, add and remove sets and exercises in, finish and
// drop a lift going on: parents and the admin token, under kit.ActFor; a
// reader who is no one is a 401.
func TestWhoMayRunALiveSession(t *testing.T) {
	t.Parallel()
	type step struct {
		name   string
		ok     int
		create bool
		do     func(*testing.T, *apitest.Client, int64, wire.FitnessSession) *http.Response
	}
	steps := []step{
		{"start", http.StatusCreated, false, func(t *testing.T, c *apitest.Client, who int64, _ wire.FitnessSession) *http.Response {
			return apitest.Do(t, c, http.MethodPost, base+"/sessions", sessionOf(who))
		}},
		{"change a set", http.StatusOK, true, func(t *testing.T, c *apitest.Client, _ int64, s wire.FitnessSession) *http.Response {
			return apitest.Do(t, c, http.MethodPatch, setPath(s.ID, 1), wire.FitnessSessionSetInput{Reps: 5, Tenths: 2250, Done: true})
		}},
		{"add a set", http.StatusCreated, true, func(t *testing.T, c *apitest.Client, _ int64, s wire.FitnessSession) *http.Response {
			return apitest.Do(t, c, http.MethodPost, base+"/sessions/"+itoa(s.ID)+"/lifts/Squat/sets", nil)
		}},
		{"remove a set", http.StatusOK, true, func(t *testing.T, c *apitest.Client, _ int64, s wire.FitnessSession) *http.Response {
			return apitest.Do(t, c, http.MethodDelete, setPath(s.ID, 1), nil)
		}},
		{"add an exercise", http.StatusCreated, true, func(t *testing.T, c *apitest.Client, _ int64, s wire.FitnessSession) *http.Response {
			return apitest.Do(t, c, http.MethodPost, base+"/sessions/"+itoa(s.ID)+"/lifts", wire.FitnessSessionLiftInput{Name: "Bench", Sets: 1, Reps: 5})
		}},
		{"remove an exercise", http.StatusOK, true, func(t *testing.T, c *apitest.Client, _ int64, s wire.FitnessSession) *http.Response {
			return apitest.Do(t, c, http.MethodDelete, base+"/sessions/"+itoa(s.ID)+"/lifts/2", nil)
		}},
		{"move an exercise", http.StatusOK, true, func(t *testing.T, c *apitest.Client, _ int64, s wire.FitnessSession) *http.Response {
			return apitest.Do(t, c, http.MethodPost, base+"/sessions/"+itoa(s.ID)+"/lifts/2/move", wire.FitnessSessionLiftMove{To: 1})
		}},
		{"finish", http.StatusOK, true, func(t *testing.T, c *apitest.Client, _ int64, s wire.FitnessSession) *http.Response {
			return apitest.Do(t, c, http.MethodPost, base+"/sessions/"+itoa(s.ID)+"/finish", nil)
		}},
		{"drop", http.StatusNoContent, true, func(t *testing.T, c *apitest.Client, _ int64, s wire.FitnessSession) *http.Response {
			return apitest.Do(t, c, http.MethodDelete, base+"/sessions/"+itoa(s.ID), nil)
		}},
	}
	for _, st := range steps {
		writers := append(slices.Clone(sessionWriters), struct {
			name string
			as   asFunc
			ok   bool
		}{"nobody signed in", func(_ *testing.T, e *apitest.Env) *apitest.Client { return e.Anonymous() }, false})
		for _, w := range writers {
			t.Run(st.name+"/"+w.name, func(t *testing.T) {
				t.Parallel()
				env := world(t, 3)
				alex := env.Person(t, "Alex").ID
				var s wire.FitnessSession
				if st.create {
					s = start(t, env.AsParent(t), sessionOf(alex))
					if st.name == "finish" {
						apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPatch, setPath(s.ID, 1), wire.FitnessSessionSetInput{Reps: 5, Tenths: 2250, Done: true}), http.StatusOK)
					}
				}
				want := st.ok
				switch {
				case w.name == "nobody signed in":
					want = http.StatusUnauthorized
				case !w.ok:
					want = http.StatusForbidden
				}
				apitest.WantStatus(t, st.do(t, w.as(t, env), alex, s), want)
			})
		}
	}
}

// The other parent runs a session of their own; a kid cannot have one.
func TestWhoseSessionItIs(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	jo := env.Person(t, "Jo")
	got := start(t, env.AsPerson(t, jo.ID), sessionOf(jo.ID))
	if got.PersonID != jo.ID || got.Title != "Day A" || got.StartedAt.IsZero() {
		t.Errorf("started %+v", got)
	}
	apitest.WantProblem(t, apitest.Do(t, env.AsParent(t), http.MethodPost, base+"/sessions", sessionOf(env.Person(t, "Fi").ID)), http.StatusConflict)
}

// A session numbers its sets from 1 across its exercises, none done, and a
// timed set keeps its seconds.
func TestAStartedSessionHasItsSets(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	got := start(t, env.AsParent(t), sessionOf(env.Person(t, "Alex").ID))
	want := []wire.FitnessSessionLift{
		{Name: "Squat", Sets: []wire.FitnessSessionSet{{N: 1, Reps: 5, Tenths: 2250}, {N: 2, Reps: 5, Tenths: 2250}}},
		{Name: "Plank", Sets: []wire.FitnessSessionSet{{N: 3, Seconds: 60}}},
	}
	if !slices.EqualFunc(got.Lifts, want, func(a, b wire.FitnessSessionLift) bool {
		return a.Name == b.Name && slices.Equal(a.Sets, b.Sets)
	}) {
		t.Errorf("lifts = %+v, want %+v", got.Lifts, want)
	}
}

// One session at a time for each person, whoever starts the second.
func TestOneSessionAPerson(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	alex := env.Person(t, "Alex").ID
	start(t, env.AsParent(t), sessionOf(alex))
	resp := apitest.Do(t, env.AsService(t, "admin"), http.MethodPost, base+"/sessions", sessionOf(alex))
	if got := apitest.WantProblem(t, resp, http.StatusConflict); got != "You already have a workout going." {
		t.Errorf("sentence = %q", got)
	}
	start(t, env.AsParent(t), sessionOf(env.Person(t, "Jo").ID))
}

// What a session starts with is checked as a logged lift is.
func TestASessionStartsWithGoodSets(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		lifts []wire.FitnessLift
		want  string
	}{
		{"no exercise", []wire.FitnessLift{}, "A lift needs at least one exercise."},
		{"no name", []wire.FitnessLift{{Name: " ", Sets: sets(1, 5, 100)}}, "An exercise needs a name."},
		{"twice", []wire.FitnessLift{{Name: "Squat", Sets: sets(1, 5, 100)}, {Name: "squat", Sets: sets(1, 5, 100)}}, "An exercise is listed twice."},
		{"reps and seconds", []wire.FitnessLift{{Name: "Plank", Sets: []wire.FitnessSet{{Reps: 5, Seconds: 30}}}}, "A set has reps or seconds, not both and not neither."},
		{"neither", []wire.FitnessLift{{Name: "Plank", Sets: []wire.FitnessSet{{Tenths: 100}}}}, "A set has reps or seconds, not both and not neither."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			in := sessionOf(env.Person(t, "Alex").ID)
			in.Lifts = tc.lifts
			resp := apitest.Do(t, env.AsParent(t), http.MethodPost, base+"/sessions", in)
			if got := apitest.WantProblem(t, resp, http.StatusUnprocessableEntity); got != tc.want {
				t.Errorf("sentence = %q, want %q", got, tc.want)
			}
		})
	}
}

// A session from a regular lift with no title takes the regular's name; a
// regular that is someone else's is refused.
func TestASessionFromARegular(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	jo := env.Person(t, "Jo").ID
	r := apitest.Decode[wire.FitnessRegular](t, apitest.Do(t, parent, http.MethodPost, base+"/regulars", wire.FitnessRegularInput{
		PersonID: alex, Name: "Day B", Kind: "lift",
		Lifts: []wire.FitnessRegularLift{{Exercise: "Squat", Sets: 3, Reps: 5, Tenths: 2250}},
	}))
	theirs := sessionOf(jo)
	theirs.RegularID = &r.ID
	apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPost, base+"/sessions", theirs), http.StatusUnprocessableEntity)
	in := sessionOf(alex)
	in.Title = ""
	in.RegularID = &r.ID
	got := start(t, parent, in)
	if got.Title != "Day B" || got.RegularID == nil || *got.RegularID != r.ID {
		t.Errorf("title %q regular %v", got.Title, got.RegularID)
	}
}

// A set is changed whole; its kind of count is checked, and a set or session
// that is not there is a 404.
func TestChangeASet(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	s := start(t, parent, sessionOf(env.Person(t, "Alex").ID))
	events := env.Published(t)
	got := apitest.Decode[wire.FitnessSession](t, apitest.Do(t, parent, http.MethodPatch, setPath(s.ID, 2), wire.FitnessSessionSetInput{Reps: 4, Tenths: 2300, Done: true}))
	if want := (wire.FitnessSessionSet{N: 2, Reps: 4, Tenths: 2300, Done: true}); got.Lifts[0].Sets[1] != want {
		t.Errorf("set = %+v, want %+v", got.Lifts[0].Sets[1], want)
	}
	if e := events(); !slices.Contains(e, "fitness.session: fitness") {
		t.Errorf("published %v", e)
	}
	for _, tc := range []struct {
		name string
		path string
		in   wire.FitnessSessionSetInput
		want int
	}{
		{"both counts", setPath(s.ID, 1), wire.FitnessSessionSetInput{Reps: 5, Seconds: 5}, http.StatusUnprocessableEntity},
		{"no count", setPath(s.ID, 1), wire.FitnessSessionSetInput{Tenths: 5}, http.StatusUnprocessableEntity},
		{"no such set", setPath(s.ID, 9), wire.FitnessSessionSetInput{Reps: 5}, http.StatusNotFound},
		{"no such session", setPath(99999, 1), wire.FitnessSessionSetInput{Reps: 5}, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPatch, tc.path, tc.in), tc.want)
		})
	}
}

// A set added to an exercise copies its last set, not done, and the sets after
// it move down one.
func TestAddASet(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	s := start(t, parent, sessionOf(env.Person(t, "Alex").ID))
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPatch, setPath(s.ID, 2), wire.FitnessSessionSetInput{Reps: 4, Tenths: 2300, Done: true}), http.StatusOK)
	events := env.Published(t)
	resp := apitest.Do(t, parent, http.MethodPost, base+"/sessions/"+itoa(s.ID)+"/lifts/squat/sets", nil)
	apitest.WantStatus(t, resp, http.StatusCreated)
	got := apitest.Decode[wire.FitnessSession](t, resp)
	squat := []wire.FitnessSessionSet{{N: 1, Reps: 5, Tenths: 2250}, {N: 2, Reps: 4, Tenths: 2300, Done: true}, {N: 3, Reps: 4, Tenths: 2300}}
	if len(got.Lifts) != 2 || !slices.Equal(got.Lifts[0].Sets, squat) {
		t.Fatalf("lifts = %+v, want squat %+v", got.Lifts, squat)
	}
	if want := []wire.FitnessSessionSet{{N: 4, Seconds: 60}}; !slices.Equal(got.Lifts[1].Sets, want) {
		t.Errorf("plank = %+v, want %+v", got.Lifts[1].Sets, want)
	}
	if e := events(); !slices.Contains(e, "fitness.session: fitness") {
		t.Errorf("published %v", e)
	}
	for _, tc := range []struct {
		name string
		path string
	}{
		{"no such exercise", base + "/sessions/" + itoa(s.ID) + "/lifts/Bench/sets"},
		{"no such session", base + "/sessions/99999/lifts/Squat/sets"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, tc.path, nil), http.StatusNotFound)
		})
	}
}

// A session holding 400 sets takes no more.
func TestAddASetPastTheCap(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	lifts := make([]wire.FitnessLift, 20)
	for i := range lifts {
		lifts[i] = wire.FitnessLift{Name: "Lift " + itoa(int64(i+1)), Sets: sets(20, 5, 1000)}
	}
	s := start(t, parent, sessionOf(env.Person(t, "Alex").ID, lifts...))
	apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPost, base+"/sessions/"+itoa(s.ID)+"/lifts/Lift%201/sets", nil), http.StatusUnprocessableEntity)
}

// Removing a set, done or not, moves the sets after it up one, so n keeps
// counting from 1; an exercise keeps its last set.
func TestRemoveASet(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	three := []wire.FitnessLift{
		{Name: "Squat", Sets: sets(3, 5, 2250)},
		{Name: "Plank", Sets: []wire.FitnessSet{{Seconds: 60}}},
	}
	for _, tc := range []struct {
		name   string
		done   int
		remove int
		squat  []wire.FitnessSessionSet
	}{
		{"the first", 0, 1, []wire.FitnessSessionSet{{N: 1, Reps: 5, Tenths: 2250}, {N: 2, Reps: 5, Tenths: 2250}}},
		{"a middle one, done", 2, 2, []wire.FitnessSessionSet{{N: 1, Reps: 5, Tenths: 2250}, {N: 2, Reps: 5, Tenths: 2250}}},
		{"the last, keeping a done one", 1, 3, []wire.FitnessSessionSet{{N: 1, Reps: 4, Tenths: 2300, Done: true}, {N: 2, Reps: 5, Tenths: 2250}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			parent := env.AsParent(t)
			s := start(t, parent, sessionOf(env.Person(t, "Alex").ID, three...))
			if tc.done > 0 {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPatch, setPath(s.ID, tc.done), wire.FitnessSessionSetInput{Reps: 4, Tenths: 2300, Done: true}), http.StatusOK)
			}
			events := env.Published(t)
			resp := apitest.Do(t, parent, http.MethodDelete, setPath(s.ID, tc.remove), nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			got := apitest.Decode[wire.FitnessSession](t, resp)
			if len(got.Lifts) != 2 || !slices.Equal(got.Lifts[0].Sets, tc.squat) {
				t.Fatalf("lifts = %+v, want squat %+v", got.Lifts, tc.squat)
			}
			if want := []wire.FitnessSessionSet{{N: 3, Seconds: 60}}; !slices.Equal(got.Lifts[1].Sets, want) {
				t.Errorf("plank = %+v, want %+v", got.Lifts[1].Sets, want)
			}
			if e := events(); !slices.Contains(e, "fitness.session: fitness") {
				t.Errorf("published %v", e)
			}
		})
	}
	s := start(t, parent, sessionOf(env.Person(t, "Alex").ID, three...))
	if got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodDelete, setPath(s.ID, 4), nil), http.StatusUnprocessableEntity); got != "An exercise keeps at least one set." {
		t.Errorf("sentence = %q", got)
	}
	// A warmup does not count as the exercise's set: its only work set stays,
	// and so does the only set of a warmup-only exercise.
	other := world(t, 3)
	otherParent := other.AsParent(t)
	warm := start(t, otherParent, sessionOf(other.Person(t, "Alex").ID,
		wire.FitnessLift{Name: "Squat", Sets: []wire.FitnessSet{{Reps: 5, Tenths: 450, IsWarmup: true}, {Reps: 5, Tenths: 2250}}},
		wire.FitnessLift{Name: "Row", Sets: []wire.FitnessSet{{Reps: 5, Tenths: 450, IsWarmup: true}}},
	))
	for _, tc := range []struct {
		name string
		n    int
	}{
		{"the only work set beside a warmup", 2},
		{"the only set, a warmup", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantProblem(t, apitest.Do(t, otherParent, http.MethodDelete, setPath(warm.ID, tc.n), nil), http.StatusUnprocessableEntity)
		})
	}
	for _, tc := range []struct {
		name string
		path string
	}{
		{"no such set", setPath(s.ID, 9)},
		{"no such session", setPath(99999, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, tc.path, nil), http.StatusNotFound)
		})
	}
}

// Finishing keeps the sets marked done, as a lift for today, and the session
// is gone; with nothing done it is refused and the session stays.
func TestFinishASession(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	s := start(t, parent, sessionOf(alex))
	finish := base + "/sessions/" + itoa(s.ID) + "/finish"
	if got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPost, finish, nil), http.StatusUnprocessableEntity); got != "Mark a set done first." {
		t.Errorf("sentence = %q", got)
	}
	for _, n := range []int{1, 3} {
		apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPatch, setPath(s.ID, n), wire.FitnessSessionSetInput{Reps: 3, Seconds: 0, Tenths: 2250, Done: true}), http.StatusOK)
	}
	events := env.Published(t)
	resp := apitest.Do(t, parent, http.MethodPost, finish, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.FitnessWorkoutDetail](t, resp)
	if got.Workout.PersonID != alex || got.Workout.Kind != "lift" || got.Workout.Day != day(2) || got.Workout.Title != "Day A" {
		t.Errorf("workout = %+v", got.Workout)
	}
	want := []wire.FitnessLift{{Name: "Squat", Sets: []wire.FitnessSet{{Reps: 3, Tenths: 2250}}}, {Name: "Plank", Sets: []wire.FitnessSet{{Reps: 3, Tenths: 2250}}}}
	if !slices.EqualFunc(got.Lifts, want, func(a, b wire.FitnessLift) bool { return a.Name == b.Name && slices.Equal(a.Sets, b.Sets) }) {
		t.Errorf("lifts = %+v, want %+v", got.Lifts, want)
	}
	if e := events(); !slices.Contains(e, "fitness.logged: fitness") {
		t.Errorf("published %v", e)
	}
	if left := listSessions(t, parent, ""); len(left) != 0 {
		t.Errorf("sessions left: %+v", left)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, finish, nil), http.StatusNotFound)
}

// Dropping a session keeps nothing of it.
func TestDropASession(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	s := start(t, parent, sessionOf(env.Person(t, "Alex").ID))
	path := base + "/sessions/" + itoa(s.ID)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, path, nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, path, nil), http.StatusNotFound)
	if left := listSessions(t, parent, ""); len(left) != 0 {
		t.Errorf("sessions left: %+v", left)
	}
	if got := apitest.Decode[wire.FitnessWorkouts](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts", nil)); len(got.Workouts) != 0 {
		t.Errorf("workouts = %+v", got.Workouts)
	}
}

// A session is read by the rule on the person's workouts: a parent sees both,
// a kid neither, and a person they may not see is a 404.
func TestWhoSeesASession(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	alex := env.Person(t, "Alex").ID
	jo := env.Person(t, "Jo").ID
	start(t, env.AsParent(t), sessionOf(alex))
	start(t, env.AsPerson(t, jo), sessionOf(jo))
	for _, tc := range []struct {
		name  string
		as    asFunc
		query string
		want  int
		count int
	}{
		{"a parent, everyone", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, "", http.StatusOK, 2},
		{"a parent, one", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, "?personId=" + itoa(jo), http.StatusOK, 1},
		{"a kid, everyone", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, "", http.StatusOK, 0},
		{"a kid, one", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, "?personId=" + itoa(alex), http.StatusNotFound, 0},
		{"a bare wall", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, "", http.StatusOK, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			resp := apitest.Do(t, tc.as(t, env), http.MethodGet, base+"/sessions"+tc.query, nil)
			apitest.WantStatus(t, resp, tc.want)
			if tc.want == http.StatusOK {
				if got := apitest.Decode[wire.FitnessSessions](t, resp).Sessions; len(got) != tc.count {
					t.Errorf("sessions = %d, want %d", len(got), tc.count)
				}
			}
		})
	}
}
