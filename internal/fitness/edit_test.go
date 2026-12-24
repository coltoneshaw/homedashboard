package fitness_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func editOf(on string, lifts ...wire.FitnessLift) wire.FitnessWorkoutEdit {
	return wire.FitnessWorkoutEdit{Day: on, Lifts: lifts}
}

func put(t *testing.T, c *apitest.Client, id int64, body wire.FitnessWorkoutEdit) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPut, base+"/workouts/"+itoa(id), body)
}

// An edit replaces a session whole: day, name, note, and every set, and what
// is left out is gone. A timed set and a body weight set are kept as they are.
func TestEditingAWorkoutReplacesItWhole(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	made := logAs(t, parent, liftOf(alex, day(0), "Squat", 2250))

	body := editOf(day(1),
		wire.FitnessLift{Name: "Pull-up", Sets: []wire.FitnessSet{{Reps: 8}, {Reps: 7}, {Reps: 5}}},
		wire.FitnessLift{Name: "Plank", Sets: []wire.FitnessSet{{Seconds: 60}, {Seconds: 45}}},
	)
	body.Title, body.Note = "  Core day  ", "Felt strong"
	resp := put(t, parent, made.Workout.ID, body)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.FitnessWorkoutDetail](t, resp)
	if got.Workout.ID != made.Workout.ID || got.Workout.PersonID != alex || got.Workout.Day != day(1) || got.Workout.Note != "Felt strong" {
		t.Errorf("the workout is %+v", got.Workout)
	}
	if got.Workout.Title != "Core day" {
		t.Errorf("the title was not cleaned: %q", got.Workout.Title)
	}
	if len(got.Lifts) != 2 || got.Lifts[0].Name != "Pull-up" || len(got.Lifts[0].Sets) != 3 || got.Lifts[0].Sets[2].Reps != 5 ||
		got.Lifts[0].Sets[0].TenthPound != 0 || got.Lifts[1].Sets[0].Seconds != 60 || got.Lifts[1].Sets[0].Reps != 0 {
		t.Errorf("the lifts are %+v", got.Lifts)
	}
	if got.Workout.LiftCount == nil || *got.Workout.LiftCount != 2 {
		t.Errorf("lift count %v", got.Workout.LiftCount)
	}
	// Read again, nothing of the old Squat is left, and the list shows the move.
	again := apitest.Decode[wire.FitnessWorkoutDetail](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts/"+itoa(made.Workout.ID), nil))
	if len(again.Lifts) != 2 || again.Lifts[0].Name != "Pull-up" {
		t.Errorf("after reading again %+v", again.Lifts)
	}
	strength := apitest.Decode[wire.FitnessStrengthList](t, apitest.Do(t, parent, http.MethodGet, base+"/strength", nil))
	for _, l := range strength.Lifts {
		if l.Lift == "Squat" {
			t.Errorf("the replaced lift still counts: %+v", l)
		}
	}
}

// A hand-logged run is edited whole too, and its miles one by one with it.
func TestEditingARun(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	in := runOf(alex, day(0), 310, 2790)
	in.Splits = []int{900, 900, 900}
	made := logAs(t, parent, in)

	resp := put(t, parent, made.Workout.ID, wire.FitnessWorkoutEdit{Day: day(1), HundredthMiles: 400, Seconds: 3600, Note: "Hot"})
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.FitnessWorkoutDetail](t, resp)
	if *got.Workout.HundredthMiles != 400 || *got.Workout.PaceSeconds != 900 || got.Workout.Note != "Hot" || len(got.Splits) != 0 || got.Workout.Kind != "run" {
		t.Errorf("the run is %+v splits %v", got.Workout, got.Splits)
	}
}

// Every refusal is a 422 with its sentence, and an edit refused changes nothing.
func TestAnEditIsRefusedWithItsSentence(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	lift := logAs(t, parent, liftOf(alex, day(0), "Squat", 2250))
	run := logAs(t, parent, runOf(alex, day(0), 300, 2700))
	squat := wire.FitnessLift{Name: "Squat", Sets: []wire.FitnessSet{{Reps: 5, TenthPound: 2250}}}
	for _, tc := range []struct {
		name string
		id   int64
		body wire.FitnessWorkoutEdit
		want string
	}{
		{"a day that has not come", lift.Workout.ID, editOf(day(5), squat), "That day has not come."},
		{"a day before 2000", lift.Workout.ID, editOf("1999-12-31", squat), "That day is too long ago."},
		{"a lift with no exercise", lift.Workout.ID, editOf(day(0)), "A lift needs at least one exercise."},
		{"a lift with a distance", lift.Workout.ID, wire.FitnessWorkoutEdit{Day: day(0), HundredthMiles: 100, Lifts: []wire.FitnessLift{squat}}, "A lift has no distance, time or miles."},
		{"a set with reps and seconds", lift.Workout.ID, editOf(day(0), wire.FitnessLift{Name: "Plank", Sets: []wire.FitnessSet{{Reps: 5, Seconds: 30}}}), "A set has reps or seconds, not both and not neither."},
		{"a set with neither", lift.Workout.ID, editOf(day(0), wire.FitnessLift{Name: "Plank", Sets: []wire.FitnessSet{{TenthPound: 100}}}), "A set has reps or seconds, not both and not neither."},
		{"an exercise twice", lift.Workout.ID, editOf(day(0), squat, wire.FitnessLift{Name: " squat ", Sets: squat.Sets}), "An exercise is listed twice."},
		{"a run with no time", run.Workout.ID, wire.FitnessWorkoutEdit{Day: day(0), HundredthMiles: 300}, "A run needs a distance and a time."},
		{"a run with a lift", run.Workout.ID, wire.FitnessWorkoutEdit{Day: day(0), HundredthMiles: 300, Seconds: 2700, Lifts: []wire.FitnessLift{squat}}, "A run has no lifts."},
		{"more miles than the run went", run.Workout.ID, wire.FitnessWorkoutEdit{Day: day(0), HundredthMiles: 300, Seconds: 2700, Splits: []int{900, 900, 900, 900}}, "There are more miles than the run went."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := apitest.WantProblem(t, put(t, parent, tc.id, tc.body), http.StatusUnprocessableEntity); got != tc.want {
				t.Errorf("sentence %q, want %q", got, tc.want)
			}
		})
	}
	got := apitest.Decode[wire.FitnessWorkoutDetail](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts/"+itoa(lift.Workout.ID), nil))
	if got.Workout.Day != day(0) || len(got.Lifts) != 1 || got.Lifts[0].Name != "Squat" {
		t.Errorf("a refused edit changed the lift: %+v", got)
	}
}

// Who may edit, in a world of its own for each reader.
func TestWhoMayEditATraining(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		as   func(*testing.T, *apitest.Env) *apitest.Client
		want int
	}{
		{"a parent", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"the other parent's own", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Jo").ID) }, http.StatusOK},
		{"an admin token", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, http.StatusOK},
		{"a kid", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, http.StatusForbidden},
		{"a locked wall", func(t *testing.T, e *apitest.Env) *apitest.Client { return lockedWall(t, e) }, http.StatusForbidden},
		{"a bare wall", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusForbidden},
		{"a read token", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, http.StatusForbidden},
		{"a write token", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, http.StatusForbidden},
		{"nobody signed in", func(_ *testing.T, e *apitest.Env) *apitest.Client { return e.Anonymous() }, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			alex := env.Person(t, "Alex").ID
			made := logAs(t, env.AsParent(t), liftOf(alex, day(0), "Squat", 2250))
			resp := put(t, tc.as(t, env), made.Workout.ID, editOf(day(0), wire.FitnessLift{Name: "Squat", Sets: []wire.FitnessSet{{Reps: 5, TenthPound: 2300}}}))
			apitest.WantStatus(t, resp, tc.want)
			got := apitest.Decode[wire.FitnessWorkoutDetail](t, apitest.Do(t, env.AsParent(t), http.MethodGet, base+"/workouts/"+itoa(made.Workout.ID), nil))
			changed := got.Lifts[0].Sets[0].TenthPound == 2300
			if changed != (tc.want == http.StatusOK) {
				t.Errorf("changed = %v after a %d", changed, tc.want)
			}
		})
	}
	env := world(t, 3)
	apitest.WantStatus(t, put(t, env.AsParent(t), 99999, editOf(day(0))), http.StatusNotFound)
}

// An edit never moves a workout to another person: the body has no person,
// and the one it had stays.
func TestAnEditKeepsWhoseItIs(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	jo := env.Person(t, "Jo").ID
	made := logAs(t, parent, runOf(jo, day(0), 300, 2700))
	got := apitest.Decode[wire.FitnessWorkoutDetail](t, put(t, parent, made.Workout.ID, wire.FitnessWorkoutEdit{Day: day(0), HundredthMiles: 310, Seconds: 2800}))
	if got.Workout.PersonID != jo {
		t.Errorf("the run is now person %d's", got.Workout.PersonID)
	}
}

// An edit adds a line to the person's log, under the same rule as the others,
// and tells the module; it never names a weight or a pace.
func TestAnEditIsInTheLogAndTellsTheModule(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	made := logAs(t, parent, runOf(alex, day(0), 300, 2700))
	events := env.Published(t)
	env.Clock.Advance(time.Minute)
	apitest.WantStatus(t, put(t, parent, made.Workout.ID, wire.FitnessWorkoutEdit{Day: day(0), HundredthMiles: 310, Seconds: 2800}), http.StatusOK)
	if got := events(); !slices.Contains(got, "fitness.changed: fitness") {
		t.Errorf("events %v", got)
	}
	for _, tc := range []struct {
		name   string
		reader *apitest.Client
		want   []string
	}{
		{"a parent", parent, []string{"Changed a run", "Logged a run"}},
		{"a bare wall", env.AsDevice(t), []string{}},
		{"a kid", env.AsPerson(t, env.Person(t, "Fi").ID), []string{}},
	} {
		resp := apitest.Do(t, tc.reader, http.MethodGet, "/api/v1/log?personId="+itoa(alex), nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		got := []string{}
		for _, e := range apitest.Decode[wire.PersonLog](t, resp).Entries {
			if e.Module == "fitness" {
				got = append(got, e.Title)
			}
		}
		if strings.Join(got, "|") != strings.Join(tc.want, "|") {
			t.Errorf("%s: the log holds %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A workout read from Strava keeps its link and its facts through an edit:
// the note, the miles one by one and a lift's sets are the person's, the day,
// name, distance and time are Strava's. A typed run that took Strava's id is
// the person's whole and stays linked.
func TestEditingWhatStravaBrought(t *testing.T) {
	t.Parallel()
	env, mock := stravaWorld(t)
	alex := env.Person(t, "Alex").ID
	parent := env.AsParent(t)
	typed := logAs(t, parent, runOf(alex, "2026-12-13", 310, 2790))
	connect(t, env, mock, "Alex", "alex")
	syncStrava(t, env)

	var own, weights wire.FitnessWorkout
	for _, w := range history(t, parent, alex) {
		switch w.Title {
		case "Long run":
			own = w
		case "Weights":
			weights = w
		}
	}
	if own.ID == 0 || weights.ID == 0 {
		t.Fatalf("Strava's own run and weights were not found among %+v", history(t, parent, alex))
	}
	// The flag says which rows Strava keeps the facts of: the two it read, and
	// not the typed run that took its id.
	if !own.IsFromStrava || !weights.IsFromStrava {
		t.Errorf("rows read from Strava are not flagged: %+v %+v", own, weights)
	}
	if kept := detailOf(t, parent, typed.Workout.ID).Workout; kept.IsFromStrava {
		t.Errorf("a typed run that took Strava's id is flagged: %+v", kept)
	}
	// Facts that are Strava's are refused.
	for name, body := range map[string]wire.FitnessWorkoutEdit{
		"another day":      {Day: "2026-12-10", Title: own.Title, HundredthMiles: *own.HundredthMiles, Seconds: *own.Seconds},
		"another distance": {Day: own.Day, Title: own.Title, HundredthMiles: 400, Seconds: *own.Seconds},
		"another name":     {Day: own.Day, Title: "Mine", HundredthMiles: *own.HundredthMiles, Seconds: *own.Seconds},
	} {
		if got := apitest.WantProblem(t, put(t, parent, own.ID, body), http.StatusUnprocessableEntity); got != "Strava keeps the day, name, distance and time of a workout it read." {
			t.Errorf("%s: sentence %q", name, got)
		}
	}
	// A note and miles are the person's.
	apitest.WantStatus(t, put(t, parent, own.ID, wire.FitnessWorkoutEdit{
		Day: own.Day, Title: own.Title, HundredthMiles: *own.HundredthMiles, Seconds: *own.Seconds, Note: "Windy", Splits: []int{930, 930},
	}), http.StatusOK)
	// A lift Strava read has no exercises, and a note alone is an edit.
	noted := editOf(weights.Day)
	noted.Title, noted.Note = weights.Title, "Heavy day"
	resp := put(t, parent, weights.ID, noted)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.FitnessWorkoutDetail](t, resp); got.Workout.Note != "Heavy day" || len(got.Lifts) != 0 {
		t.Errorf("the note-only edit of Strava's lift: %+v", got)
	}
	lifted := editOf(weights.Day, wire.FitnessLift{Name: "Squat", Sets: []wire.FitnessSet{{Reps: 5, TenthPound: 1350}}})
	lifted.Title = weights.Title
	apitest.WantStatus(t, put(t, parent, weights.ID, lifted), http.StatusOK)
	// The typed run that took Strava's id is the person's: its day moves freely.
	apitest.WantStatus(t, put(t, parent, typed.Workout.ID, wire.FitnessWorkoutEdit{Day: "2026-12-12", HundredthMiles: 310, Seconds: 2790}), http.StatusOK)

	// Reading Strava again adds no second row, takes nothing of the edits
	// back, and the typed run is not read in again.
	before := len(history(t, parent, alex))
	syncStrava(t, env)
	after := history(t, parent, alex)
	if len(after) != before {
		t.Errorf("the second read left %d workouts, was %d", len(after), before)
	}
	got := detailOf(t, parent, own.ID)
	if got.Workout.Note != "Windy" || !slices.Equal(got.Splits, []int{930, 930}) {
		t.Errorf("Strava's run after a read: %+v %v", got.Workout, got.Splits)
	}
	if lifts := detailOf(t, parent, weights.ID).Lifts; len(lifts) != 1 || lifts[0].Name != "Squat" {
		t.Errorf("the lift's sets were taken back: %+v", lifts)
	}
	if kept := detailOf(t, parent, typed.Workout.ID); kept.Workout.Day != "2026-12-12" || kept.Workout.Title != "" {
		t.Errorf("the typed run after a read: %+v", kept.Workout)
	}
}

// Two edits at once leave one whole session, never a mix.
func TestTwoEditsAtOnceLeaveOneWholeSession(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	made := logAs(t, parent, liftOf(alex, day(0), "Squat", 2250))
	one := editOf(day(0), wire.FitnessLift{Name: "Squat", Sets: []wire.FitnessSet{{Reps: 5, TenthPound: 2300}, {Reps: 5, TenthPound: 2300}, {Reps: 5, TenthPound: 2300}}})
	two := editOf(day(0), wire.FitnessLift{Name: "Bench press", Sets: []wire.FitnessSet{{Reps: 8, TenthPound: 1550}}})
	done := make(chan int, 8)
	for i := range 8 {
		go func() {
			body := one
			if i%2 == 1 {
				body = two
			}
			done <- put(t, parent, made.Workout.ID, body).StatusCode
		}()
	}
	for range 8 {
		if code := <-done; code != http.StatusOK && code != http.StatusConflict && code != http.StatusInternalServerError {
			t.Errorf("an edit answered %d", code)
		}
	}
	lifts := detailOf(t, parent, made.Workout.ID).Lifts
	whole := len(lifts) == 1 && ((lifts[0].Name == "Squat" && len(lifts[0].Sets) == 3) || (lifts[0].Name == "Bench press" && len(lifts[0].Sets) == 1))
	if !whole {
		t.Errorf("a mix of two edits: %+v", lifts)
	}
}
