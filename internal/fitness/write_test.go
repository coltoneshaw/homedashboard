package fitness_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Every writer, and what each write says, in a world of its own.
func TestWhoMayKeepTraining(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		as     func(*testing.T, *apitest.Env) *apitest.Client
		person string
		want   int
	}{
		{"a parent for themselves", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, "Alex", http.StatusCreated},
		{"a parent for the other parent", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, "Jo", http.StatusCreated},
		{"an admin token acts as a parent", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, "Alex", http.StatusCreated},
		{"a kid", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, "Alex", http.StatusForbidden},
		{"a wall a parent locked", func(t *testing.T, e *apitest.Env) *apitest.Client { return lockedWall(t, e) }, "Alex", http.StatusForbidden},
		{"a bare wall", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, "Alex", http.StatusForbidden},
		{"a read token", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, "Alex", http.StatusForbidden},
		{"a write token", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, "Alex", http.StatusForbidden},
		{"nobody signed in", func(_ *testing.T, e *apitest.Env) *apitest.Client { return e.Anonymous() }, "Alex", http.StatusUnauthorized},
		{"a kid is not kept", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, "Fi", http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			person := env.Person(t, tc.person).ID
			c := tc.as(t, env)
			logged := apitest.Do(t, c, http.MethodPost, base+"/workouts", runOf(person, day(0), 300, 2700))
			planned := apitest.Do(t, c, http.MethodPut, base+"/plan/"+itoa(person), wire.FitnessPlanInput{Days: []wire.FitnessPlanDay{planDay(1, "run")}})
			wantPlan := tc.want
			if wantPlan == http.StatusCreated {
				wantPlan = http.StatusOK
			}
			apitest.WantStatus(t, logged, tc.want)
			apitest.WantStatus(t, planned, wantPlan)
			if tc.want == http.StatusConflict {
				if got := apitest.WantProblem(t, apitest.Do(t, c, http.MethodPost, base+"/workouts", runOf(person, day(0), 300, 2700)), tc.want); got != "Only a parent keeps workouts here." {
					t.Errorf("sentence %q", got)
				}
			}
		})
	}
}

// A bad body is refused with its sentence and keeps nothing.
func TestAWorkoutIsRefusedWithItsSentence(t *testing.T) {
	t.Parallel()
	bad := func(change func(*wire.FitnessWorkoutInput)) func(int64) wire.FitnessWorkoutInput {
		return func(person int64) wire.FitnessWorkoutInput {
			in := liftOf(person, day(0), "Squat", 2250)
			change(&in)
			return in
		}
	}
	badRun := func(change func(*wire.FitnessWorkoutInput)) func(int64) wire.FitnessWorkoutInput {
		return func(person int64) wire.FitnessWorkoutInput {
			in := runOf(person, day(0), 300, 2700)
			change(&in)
			return in
		}
	}
	for _, tc := range []struct {
		name string
		in   func(int64) wire.FitnessWorkoutInput
		want string
	}{
		{"a day that has not come", badRun(func(in *wire.FitnessWorkoutInput) { in.Day = day(1) }), "That day has not come."},
		{"a day before 2000", badRun(func(in *wire.FitnessWorkoutInput) { in.Day = "1999-12-31" }), "That day is too long ago."},
		{"a run with no distance", badRun(func(in *wire.FitnessWorkoutInput) { in.HundredthMiles = 0 }), "A run needs a distance and a time."},
		{"a run with no time", badRun(func(in *wire.FitnessWorkoutInput) { in.Seconds = 0 }), "A run needs a distance and a time."},
		{"a run with lifts", badRun(func(in *wire.FitnessWorkoutInput) { in.Lifts = liftOf(1, day(0), "Squat", 100).Lifts }), "A run has no lifts."},
		{"a run with more miles split than it went", badRun(func(in *wire.FitnessWorkoutInput) { in.Splits = []int{900, 900, 900, 900} }), "There are more miles than the run went."},
		{"a mile of no time", badRun(func(in *wire.FitnessWorkoutInput) { in.Splits = []int{900, 0} }), "A mile is between 1 second and 2 hours."},
		{"a mile of three hours", badRun(func(in *wire.FitnessWorkoutInput) { in.Splits = []int{10800} }), "A mile is between 1 second and 2 hours."},
		{"a lift with a distance", bad(func(in *wire.FitnessWorkoutInput) { in.HundredthMiles = 100 }), "A lift has no distance, time or miles."},
		{"a lift with a time", bad(func(in *wire.FitnessWorkoutInput) { in.Seconds = 600 }), "A lift has no distance, time or miles."},
		{"a lift with no exercise", bad(func(in *wire.FitnessWorkoutInput) { in.Lifts = nil }), "A lift needs at least one exercise."},
		{"an exercise named only in control characters", bad(func(in *wire.FitnessWorkoutInput) { in.Lifts[0].Name = "\u202e\u200b\t" }), "An exercise needs a name."},
		{"an exercise twice, once with a bidi mark", bad(func(in *wire.FitnessWorkoutInput) {
			in.Lifts = append(in.Lifts, wire.FitnessLift{Name: "squat\u202e", Sets: []wire.FitnessSet{{Reps: 5, TenthPound: 100}}})
		}), "An exercise is listed twice."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 1)
			parent := env.AsParent(t)
			alex := env.Person(t, "Alex").ID
			got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPost, base+"/workouts", tc.in(alex)), http.StatusUnprocessableEntity)
			if got != tc.want {
				t.Errorf("sentence %q, want %q", got, tc.want)
			}
			history := apitest.Decode[wire.FitnessWorkouts](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts", nil))
			if len(history.Workouts) != 0 {
				t.Errorf("the refused workout was kept: %+v", history.Workouts)
			}
		})
	}
}

func TestAPlanTwiceOnADayIsRefused(t *testing.T) {
	t.Parallel()
	env := world(t, 1)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	resp := apitest.Do(t, parent, http.MethodPut, base+"/plan/"+itoa(alex), wire.FitnessPlanInput{Days: []wire.FitnessPlanDay{planDay(2, "run"), planDay(2, "run")}})
	if got := apitest.WantProblem(t, resp, http.StatusUnprocessableEntity); got != "A day lists the same kind twice." {
		t.Errorf("sentence %q", got)
	}
}

// A title is cleaned before it is kept, and a lift and a run are read back
// whole with what was kept.
func TestAWorkoutIsKeptCleanAndReadBackWhole(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID

	in := runOf(alex, day(1), 310, 2790)
	in.Title = "  Morning\n\u202erun\x00  "
	in.Splits = []int{880, 900, 910, 100}
	made := logAs(t, parent, in)
	if made.Workout.Title != "Morningrun" {
		t.Errorf("title %q, want Morningrun", made.Workout.Title)
	}
	got := apitest.Decode[wire.FitnessWorkoutDetail](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts/"+itoa(made.Workout.ID), nil))
	if len(got.Splits) != 4 || got.Splits[2] != 910 || len(got.Lifts) != 0 {
		t.Errorf("run read back %+v", got)
	}

	lifted := logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(2), Kind: "lift", Lifts: []wire.FitnessLift{
		{Name: "Squat", Sets: []wire.FitnessSet{{Reps: 5, TenthPound: 2250}, {Reps: 5, TenthPound: 2300}}},
		{Name: "Bench press", Sets: []wire.FitnessSet{{Reps: 8, TenthPound: 0}}},
	}})
	got = apitest.Decode[wire.FitnessWorkoutDetail](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts/"+itoa(lifted.Workout.ID), nil))
	if len(got.Lifts) != 2 || got.Lifts[0].Name != "Squat" || got.Lifts[0].Sets[1].TenthPound != 2300 || got.Lifts[1].Sets[0].Reps != 8 || len(got.Splits) != 0 {
		t.Errorf("lift read back %+v", got)
	}
	if lifted.Workout.TenthPoundsLifted == nil || *lifted.Workout.TenthPoundsLifted != 5*2250+5*2300 {
		t.Errorf("lifted %v", lifted.Workout.TenthPoundsLifted)
	}

	strength := apitest.Decode[wire.FitnessStrengthList](t, apitest.Do(t, parent, http.MethodGet, base+"/strength", nil))
	if len(strength.Lifts) != 2 || strength.Lifts[0].Lift != "Bench press" || strength.Lifts[1].BestTenthPound != 2300 || strength.Lifts[1].LastTenthPound != 2300 {
		t.Errorf("strength %+v", strength.Lifts)
	}
}

// Removing a workout takes its sets and miles with it, and a second remove
// finds nothing.
func TestRemovingAWorkout(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	made := logAs(t, parent, liftOf(alex, day(0), "Squat", 2250))
	path := base + "/workouts/" + itoa(made.Workout.ID)
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodDelete, path, nil), http.StatusForbidden)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, path, nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, path, nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, path, nil), http.StatusNotFound)
	strength := apitest.Decode[wire.FitnessStrengthList](t, apitest.Do(t, parent, http.MethodGet, base+"/strength", nil))
	if len(strength.Lifts) != 0 {
		t.Errorf("a removed lift still counts: %+v", strength.Lifts)
	}
}

// Each write tells the module's topic, and a read tells nothing.
func TestWritesTellTheModule(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	events := env.Published(t)
	planAs(t, parent, alex, planDay(1, "run"))
	made := logAs(t, parent, runOf(alex, day(0), 100, 900))
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, base+"/workouts/"+itoa(made.Workout.ID), nil), http.StatusNoContent)
	getWeek(t, parent)
	want := []string{"fitness.planned: fitness", "fitness.logged: fitness", "fitness.removed: fitness"}
	got := events()
	var mine []string
	for _, e := range got {
		if strings.HasPrefix(e, "fitness.") {
			mine = append(mine, e)
		}
	}
	if strings.Join(mine, "|") != strings.Join(want, "|") {
		t.Errorf("events %v, want %v", mine, want)
	}
}

// An inactive person is never named on a read, and cannot be kept.
func TestAnInactivePersonIsNotNamed(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	jo := env.Person(t, "Jo").ID
	logAs(t, parent, runOf(jo, day(0), 300, 2700))
	if err := store.Exec(t.Context(), env.DB, "retire a person", `UPDATE people SET active = FALSE WHERE id = $1`, jo); err != nil {
		t.Fatal(err)
	}
	week := getWeek(t, parent)
	for _, p := range week.People {
		if p.PersonID == jo {
			t.Errorf("an inactive person is in the week")
		}
	}
	history := apitest.Decode[wire.FitnessWorkouts](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts", nil))
	if len(history.Workouts) != 0 {
		t.Errorf("an inactive person's workouts are in the history: %+v", history.Workouts)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPost, base+"/workouts", runOf(jo, day(0), 300, 2700)), http.StatusConflict)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodGet, base+"/workouts?personId="+itoa(jo), nil), http.StatusNotFound)
}

// Nobody who is not a parent is sent a person's log line about a workout, a
// person who may see the person is, and no weight, pace or distance is in it.
func TestTheLogLineFollowsWhoMaySeeThePerson(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		open   bool
		reader func(*testing.T, *apitest.Env) *apitest.Client
		want   int
	}{
		{"a parent", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, 1},
		{"a bare wall with the person closed", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, 0},
		{"a kid with the person closed", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, 0},
		{"a read token with the person closed", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, 0},
		{"a bare wall with the person open", true, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, 1},
		{"a kid with the person open", true, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			parent := env.AsParent(t)
			alex := env.Person(t, "Alex").ID
			if tc.open {
				setRule(t, env, "fitness.person."+itoa(alex), wire.VisibilityInput{Audience: "everyone"})
			}
			logAs(t, parent, runOf(alex, day(0), 312, 2790))
			resp := apitest.Do(t, tc.reader(t, env), http.MethodGet, "/api/v1/log?personId="+itoa(alex), nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			log := apitest.Decode[wire.PersonLog](t, resp)
			var lines int
			for _, e := range log.Entries {
				if e.Module != "fitness" {
					continue
				}
				lines++
				if e.Title != "Logged a run" || strings.ContainsAny(e.Title, "0123456789") {
					t.Errorf("the line is %q", e.Title)
				}
			}
			if lines != tc.want {
				t.Errorf("%d fitness lines, want %d", lines, tc.want)
			}
		})
	}
}

// lockedWall is a wall with nobody signed in, after a parent locked it.
func lockedWall(t *testing.T, env *apitest.Env) *apitest.Client {
	t.Helper()
	wall := env.AsDevice(t)
	alex := env.Person(t, "Alex").ID
	token, _, err := env.Auth.OpenPinSession(t.Context(), wall.DeviceID, alex)
	if err != nil {
		t.Fatal(err)
	}
	by := wall.With("X-Signed-In", "yes")
	by.SetCookie(auth.PinCookieName, token)
	apitest.WantStatus(t, apitest.Do(t, by, http.MethodPut, "/api/v1/session/lock", wire.ScreenLock{IsLocked: true}), http.StatusOK)
	return wall
}

// Removing a workout adds a line to the person's log, under the same thing as
// the line it was logged with, so a reader who may not see the person is not
// sent either.
func TestRemovingAWorkoutIsInTheLogToo(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		reader func(*testing.T, *apitest.Env) *apitest.Client
		want   []string
	}{
		{"a parent", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, []string{"Removed a lift", "Logged a lift"}},
		{"a bare wall", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, []string{}},
		{"a kid", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			parent := env.AsParent(t)
			alex := env.Person(t, "Alex").ID
			made := logAs(t, parent, liftOf(alex, day(0), "Squat", 2250))
			env.Clock.Advance(time.Minute)
			apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, base+"/workouts/"+itoa(made.Workout.ID), nil), http.StatusNoContent)
			resp := apitest.Do(t, tc.reader(t, env), http.MethodGet, "/api/v1/log?personId="+itoa(alex), nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			got := []string{}
			for _, e := range apitest.Decode[wire.PersonLog](t, resp).Entries {
				if e.Module == "fitness" {
					got = append(got, e.Title)
				}
			}
			if strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Errorf("the log holds %v, want %v", got, tc.want)
			}
		})
	}
}
