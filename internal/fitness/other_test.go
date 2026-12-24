package fitness_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func otherOf(person int64, on, name string, minutes int, counts bool) wire.FitnessWorkoutInput {
	return wire.FitnessWorkoutInput{PersonID: person, Day: on, Kind: "other", Title: name, Minutes: minutes, CountsTowardPlan: counts, Note: "Easy"}
}

// An other session is a name and minutes, and is edited and removed like any.
func TestAnOtherSessionIsLoggedEditedAndRemoved(t *testing.T) {
	t.Parallel()
	env := world(t, 4)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	made := logAs(t, parent, otherOf(alex, day(1), " Yoga ", 45, true)).Workout
	if made.Kind != "other" || made.Title != "Yoga" || made.Minutes == nil || *made.Minutes != 45 || !made.CountsTowardPlan || made.Note != "Easy" ||
		made.HundredthMiles != nil || made.Seconds != nil || made.PaceSeconds != nil || made.RegularID != nil || made.IsFromStrava {
		t.Fatalf("logged %+v", made)
	}
	resp := put(t, parent, made.ID, wire.FitnessWorkoutEdit{Day: day(2), Title: "Swim", Minutes: 30})
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.FitnessWorkoutDetail](t, resp).Workout
	if got.Title != "Swim" || *got.Minutes != 30 || got.CountsTowardPlan || got.Day != day(2) || got.Note != "" {
		t.Errorf("edited (counts left out turns it off) %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, base+"/workouts/"+itoa(made.ID), nil), http.StatusNoContent)
}

// Every refusal has its sentence.
func TestOtherSessionRefusals(t *testing.T) {
	t.Parallel()
	env := world(t, 4)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	hers := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Easy run", Kind: "run"})
	run := logAs(t, parent, runOf(alex, day(0), 300, 2700)).Workout
	valid := otherOf(alex, day(1), "Yoga", 45, false)
	with := func(f func(*wire.FitnessWorkoutInput)) wire.FitnessWorkoutInput { in := valid; f(&in); return in }
	for _, tc := range []struct {
		name string
		in   wire.FitnessWorkoutInput
		want string
	}{
		{"no name", with(func(in *wire.FitnessWorkoutInput) { in.Title = "  " }), "An other session needs a name."},
		{"no minutes", with(func(in *wire.FitnessWorkoutInput) { in.Minutes = 0 }), "An other session needs its minutes."},
		{"miles", with(func(in *wire.FitnessWorkoutInput) { in.HundredthMiles = 100 }), "An other session is a name and minutes."},
		{"seconds", with(func(in *wire.FitnessWorkoutInput) { in.Seconds = 60 }), "An other session is a name and minutes."},
		{"lifts", with(func(in *wire.FitnessWorkoutInput) { in.Lifts = []wire.FitnessLift{{Name: "Squat"}} }), "An other session is a name and minutes."},
		{"a regular", with(func(in *wire.FitnessWorkoutInput) { in.RegularID = &hers.ID }), "An other session is a name and minutes."},
		{"a day that has not come", with(func(in *wire.FitnessWorkoutInput) { in.Day = day(6) }), "That day has not come."},
		{"a run that counts toward the plan", wire.FitnessWorkoutInput{PersonID: alex, Day: day(0), Kind: "run", HundredthMiles: 300, Seconds: 2700, CountsTowardPlan: true}, "Only an other session can count toward the plan."},
		{"a lift that counts toward the plan", func() wire.FitnessWorkoutInput {
			in := liftOf(alex, day(0), "Squat", 100)
			in.CountsTowardPlan = true
			return in
		}(), "Only an other session can count toward the plan."},
		{"a run with minutes", wire.FitnessWorkoutInput{PersonID: alex, Day: day(0), Kind: "run", HundredthMiles: 300, Seconds: 2700, Minutes: 45}, "Only an other session has minutes."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			resp := apitest.Do(t, parent, http.MethodPost, base+"/workouts", tc.in)
			if got := apitest.WantProblem(t, resp, http.StatusUnprocessableEntity); got != tc.want {
				t.Errorf("sentence %q, want %q", got, tc.want)
			}
		})
	}
	// An edit of a run cannot give it minutes or make it count.
	for _, body := range []wire.FitnessWorkoutEdit{
		{Day: day(0), HundredthMiles: 300, Seconds: 2700, Minutes: 5},
		{Day: day(0), HundredthMiles: 300, Seconds: 2700, CountsTowardPlan: true},
	} {
		apitest.WantProblem(t, put(t, parent, run.ID, body), http.StatusUnprocessableEntity)
	}
}

// The week: an other is always a day worked out; counting toward the plan it
// also stands in for the day's planned session, a run before a lift, and adds
// nothing where a real workout already met it.
func TestOtherSessionsInTheWeek(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		plan          []wire.FitnessPlanDay
		log           []wire.FitnessWorkoutInput
		planned, done int
		workoutsTue   int
		counts        bool
		miles         int
	}{
		{"counts on with a planned run and lift: the run first", []wire.FitnessPlanDay{planDay(2, "run"), planDay(2, "lift")}, nil, 2, 1, 1, true, 0},
		{"counts on, a real run already that day: stands in for the lift", []wire.FitnessPlanDay{planDay(2, "run"), planDay(2, "lift")}, []wire.FitnessWorkoutInput{runOf(0, day(1), 300, 2700)}, 2, 2, 2, true, 300},
		{"counts on, the only planned run already met: adds nothing", []wire.FitnessPlanDay{planDay(2, "run")}, []wire.FitnessWorkoutInput{runOf(0, day(1), 300, 2700)}, 1, 1, 2, true, 300},
		{"counts on, no plan that day: still a day worked out", []wire.FitnessPlanDay{planDay(4, "run")}, nil, 1, 0, 1, true, 0},
		{"counts off: a day worked out only", []wire.FitnessPlanDay{planDay(2, "run")}, nil, 1, 0, 1, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 4)
			parent := env.AsParent(t)
			alex := env.Person(t, "Alex").ID
			planAs(t, parent, alex, tc.plan...)
			for _, in := range tc.log {
				in.PersonID = alex
				logAs(t, parent, in)
			}
			logAs(t, parent, otherOf(alex, day(1), "Yoga", 45, tc.counts))
			var week wire.FitnessPerson
			for _, p := range getWeek(t, parent).People {
				if p.PersonID == alex {
					week = p
				}
			}
			if week.Planned != tc.planned || week.Done != tc.done || len(week.Days[1].Workouts) != tc.workoutsTue || week.HundredthMiles != tc.miles {
				t.Errorf("planned %d done %d tuesday %d miles %d; want %d, %d, %d", week.Planned, week.Done, len(week.Days[1].Workouts), week.HundredthMiles, tc.planned, tc.done, tc.workoutsTue)
			}
		})
	}
}
