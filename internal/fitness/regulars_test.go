package fitness_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func intp(n int) *int { return &n }

func squatRegular(person int64, name string) wire.FitnessRegularInput {
	return wire.FitnessRegularInput{PersonID: person, Name: name, Kind: "lift", Lifts: []wire.FitnessRegularLift{
		{Exercise: "Squat", Sets: 5, Reps: 5, TenthPound: 2250},
		{Exercise: "Deadlift", Sets: 1, Reps: 5, TenthPound: 3050},
		{Exercise: "Plank", Sets: 3, Seconds: 60, StepTenthPound: intp(0)},
		{Exercise: "Bench press", Sets: 5, Reps: 5, TenthPound: 1550, StepTenthPound: intp(25)},
	}}
}

func makeRegular(t *testing.T, c *apitest.Client, in wire.FitnessRegularInput) wire.FitnessRegular {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodPost, base+"/regulars", in)
	apitest.WantStatus(t, resp, http.StatusCreated)
	return apitest.Decode[wire.FitnessRegular](t, resp)
}

func listRegulars(t *testing.T, c *apitest.Client, query string) wire.FitnessRegulars {
	t.Helper()
	resp := apitest.Do(t, c, http.MethodGet, base+"/regulars"+query, nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FitnessRegulars](t, resp)
}

// A regular lift and a regular run are made, read back whole, changed whole and
// removed. A step left out is 5 lb, and 10 lb for a deadlift.
func TestRegularWorkoutsAreKeptReadAndChanged(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	lift := makeRegular(t, parent, squatRegular(alex, "  Workout A "))
	run := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Long run", Kind: "run", HundredthMiles: 600})

	if lift.Name != "Workout A" || lift.Kind != "lift" || len(lift.Lifts) != 4 || lift.HundredthMiles != nil {
		t.Fatalf("the lift is %+v", lift)
	}
	steps := make([]int, 0, len(lift.Lifts))
	for _, l := range lift.Lifts {
		steps = append(steps, *l.StepTenthPound)
	}
	if !slices.Equal(steps, []int{50, 100, 0, 25}) || lift.Lifts[2].Seconds != 60 || lift.Lifts[2].Reps != 0 {
		t.Errorf("steps %v, exercises %+v", steps, lift.Lifts)
	}
	if run.Kind != "run" || *run.HundredthMiles != 600 || len(run.Lifts) != 0 {
		t.Errorf("the run is %+v", run)
	}
	got := listRegulars(t, parent, "?personId="+itoa(alex)).Regulars
	if len(got) != 2 || got[0].ID != lift.ID || got[1].ID != run.ID {
		t.Errorf("the list is %+v", got)
	}

	// Changed whole: the name, the distance, the exercises. The kind stays.
	resp := apitest.Do(t, parent, http.MethodPut, base+"/regulars/"+itoa(run.ID), wire.FitnessRegularEdit{Name: "Easy run", HundredthMiles: 300})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.FitnessRegular](t, resp); got.Name != "Easy run" || *got.HundredthMiles != 300 || got.Kind != "run" || got.PersonID != alex {
		t.Errorf("the changed run is %+v", got)
	}
	resp = apitest.Do(t, parent, http.MethodPut, base+"/regulars/"+itoa(lift.ID), wire.FitnessRegularEdit{Name: "Workout A", Lifts: []wire.FitnessRegularLift{{Exercise: "Squat", Sets: 3, Reps: 8, TenthPound: 1350}}})
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.FitnessRegular](t, resp); len(got.Lifts) != 1 || got.Lifts[0].Sets != 3 || *got.Lifts[0].StepTenthPound != 50 {
		t.Errorf("the changed lift is %+v", got)
	}

	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, base+"/regulars/"+itoa(run.ID), nil), http.StatusNoContent)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, base+"/regulars/"+itoa(run.ID), nil), http.StatusNotFound)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, base+"/regulars/"+itoa(run.ID), wire.FitnessRegularEdit{Name: "x", HundredthMiles: 100}), http.StatusNotFound)
	if got := listRegulars(t, parent, "").Regulars; len(got) != 1 {
		t.Errorf("after removing one there are %d", len(got))
	}
}

// Every refusal is its sentence and keeps nothing.
func TestARegularWorkoutIsRefusedWithItsSentence(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Easy run", Kind: "run", HundredthMiles: 300})
	squat := wire.FitnessRegularLift{Exercise: "Squat", Sets: 5, Reps: 5, TenthPound: 2250}
	for _, tc := range []struct {
		name string
		in   wire.FitnessRegularInput
		want int
		said string
	}{
		{"a name that is blank once cleaned", wire.FitnessRegularInput{PersonID: alex, Name: " \t\n ", Kind: "run"}, 422, "A regular workout needs a name."},
		{"the same name in another case", wire.FitnessRegularInput{PersonID: alex, Name: "EASY RUN", Kind: "run"}, 409, "You already have a regular workout with that name."},
		{"the same name for the other parent is fine", wire.FitnessRegularInput{PersonID: jo, Name: "Easy run", Kind: "run"}, 201, ""},
		{"a run with exercises", wire.FitnessRegularInput{PersonID: alex, Name: "R", Kind: "run", Lifts: []wire.FitnessRegularLift{squat}}, 422, "A regular run has no exercises."},
		{"a lift with none", wire.FitnessRegularInput{PersonID: alex, Name: "L", Kind: "lift"}, 422, "A regular lift needs at least one exercise."},
		{"a lift with a distance", wire.FitnessRegularInput{PersonID: alex, Name: "L", Kind: "lift", HundredthMiles: 100, Lifts: []wire.FitnessRegularLift{squat}}, 422, "A regular lift has no distance."},
		{"an exercise twice", wire.FitnessRegularInput{PersonID: alex, Name: "L", Kind: "lift", Lifts: []wire.FitnessRegularLift{squat, {Exercise: " squat ", Sets: 1, Reps: 1}}}, 422, "An exercise is listed twice."},
		{"an exercise with reps and seconds", wire.FitnessRegularInput{PersonID: alex, Name: "L", Kind: "lift", Lifts: []wire.FitnessRegularLift{{Exercise: "Plank", Sets: 1, Reps: 5, Seconds: 30}}}, 422, "An exercise has reps or seconds, not both and not neither."},
		{"an exercise with neither", wire.FitnessRegularInput{PersonID: alex, Name: "L", Kind: "lift", Lifts: []wire.FitnessRegularLift{{Exercise: "Plank", Sets: 1}}}, 422, "An exercise has reps or seconds, not both and not neither."},
		{"a kid is not kept", wire.FitnessRegularInput{PersonID: env.Person(t, "Fi").ID, Name: "L", Kind: "run"}, 409, "Only a parent keeps workouts here."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := apitest.Do(t, parent, http.MethodPost, base+"/regulars", tc.in)
			if tc.want == 201 {
				apitest.WantStatus(t, resp, 201)
				return
			}
			if got := apitest.WantProblem(t, resp, tc.want); got != tc.said {
				t.Errorf("sentence %q, want %q", got, tc.said)
			}
		})
	}
	if got := listRegulars(t, parent, "?personId="+itoa(alex)).Regulars; len(got) != 1 {
		t.Errorf("a refused one was kept: %d", len(got))
	}
}

// A person keeps at most 30.
func TestARegularWorkoutLimit(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	for i := range 30 {
		makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: fmt.Sprintf("Run %d", i), Kind: "run"})
	}
	got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPost, base+"/regulars", wire.FitnessRegularInput{PersonID: alex, Name: "One more", Kind: "run"}), http.StatusConflict)
	if got != "That is as many regular workouts as one person keeps." {
		t.Errorf("sentence %q", got)
	}
	makeRegular(t, parent, wire.FitnessRegularInput{PersonID: env.Person(t, "Jo").ID, Name: "Jo's own", Kind: "run"})
}

// Every writer, in a world of its own: make, change and remove.
func TestWhoMayKeepRegularWorkouts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		as   func(*testing.T, *apitest.Env) *apitest.Client
		want int
	}{
		{"a parent", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"the other parent", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Jo").ID) }, http.StatusOK},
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
			made := makeRegular(t, env.AsParent(t), squatRegular(alex, "Workout A"))
			c := tc.as(t, env)
			created := tc.want
			if created == http.StatusOK {
				created = http.StatusCreated
			}
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPost, base+"/regulars", squatRegular(alex, "Workout B")), created)
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodPut, base+"/regulars/"+itoa(made.ID),
				wire.FitnessRegularEdit{Name: "Renamed", Lifts: made.Lifts}), tc.want)
			removed := tc.want
			if removed == http.StatusOK {
				removed = http.StatusNoContent
			}
			apitest.WantStatus(t, apitest.Do(t, c, http.MethodDelete, base+"/regulars/"+itoa(made.ID), nil), removed)
		})
	}
}

// Every reader is sent the regular workouts of the people they may see and no
// others; a person they may not see is not there.
func TestWhoSeesRegularWorkouts(t *testing.T) {
	t.Parallel()
	everyone := wire.VisibilityInput{Audience: "everyone"}
	for _, tc := range []struct {
		name     string
		opened   bool
		reader   func(*testing.T, *apitest.Env) *apitest.Client
		want     []string
		wantKept bool
	}{
		{"a parent", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, []string{"Alex", "Jo"}, false},
		{"an admin token", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, []string{"Alex", "Jo"}, false},
		{"a kid", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, nil, true},
		{"a locked wall", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return lockedWall(t, e) }, nil, true},
		{"a bare wall", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, nil, true},
		{"a read token", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, nil, true},
		{"a write token", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, nil, true},
		{"a bare wall when it is for everyone", true, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, []string{"Alex", "Jo"}, false},
		{"a kid when it is for everyone", true, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, []string{"Alex", "Jo"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			parent := env.AsParent(t)
			who := map[int64]string{}
			for _, name := range []string{"Alex", "Jo"} {
				id := env.Person(t, name).ID
				who[id] = name
				makeRegular(t, parent, squatRegular(id, "Workout A"))
			}
			if tc.opened {
				setRule(t, env, "fitness.people", everyone)
			}
			c := tc.reader(t, env)
			got := listRegulars(t, c, "")
			names := make([]string, 0, len(got.Regulars))
			for _, r := range got.Regulars {
				names = append(names, who[r.PersonID])
			}
			if strings.Join(names, ",") != strings.Join(tc.want, ",") || got.IsKept != tc.wantKept {
				t.Errorf("sent %v kept %v, want %v kept %v", names, got.IsKept, tc.want, tc.wantKept)
			}
			resp := apitest.Do(t, c, http.MethodGet, base+"/regulars?personId="+itoa(env.Person(t, "Alex").ID), nil)
			if len(tc.want) == 0 {
				apitest.WantStatus(t, resp, http.StatusNotFound)
			} else {
				apitest.WantStatus(t, resp, http.StatusOK)
			}
		})
	}
}

// A plan day names a regular workout of that person and of that kind, and a
// workout says which regular it came from; taking the regular away leaves both
// as they were and naming nothing.
func TestAPlanDayAndAWorkoutNameTheirRegular(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	easy := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Easy run", Kind: "run", HundredthMiles: 300})
	lift := makeRegular(t, parent, squatRegular(alex, "Workout A"))
	hers := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: jo, Name: "Jo run", Kind: "run"})
	const notYours = "That regular workout is not that person's, or is not that kind of session."

	// The plan.
	put := func(person int64, days ...wire.FitnessPlanDay) *http.Response {
		return apitest.Do(t, parent, http.MethodPut, base+"/plan/"+itoa(person), wire.FitnessPlanInput{Days: days})
	}
	named := func(weekday int, kind string, id int64) wire.FitnessPlanDay {
		return wire.FitnessPlanDay{Weekday: weekday, Kind: kind, RegularID: &id}
	}
	resp := put(alex, named(2, "run", easy.ID), named(1, "lift", lift.ID), planDay(4, "run"))
	apitest.WantStatus(t, resp, http.StatusOK)
	plan := apitest.Decode[wire.FitnessPlan](t, resp).Days
	if len(plan) != 3 || plan[0].RegularID == nil || *plan[0].RegularID != lift.ID || *plan[1].RegularID != easy.ID || plan[2].RegularID != nil {
		t.Errorf("the plan is %+v", plan)
	}
	for name, days := range map[string][]wire.FitnessPlanDay{
		"a regular of another kind":     {named(2, "lift", easy.ID)},
		"another person's regular":      {named(2, "run", hers.ID)},
		"a regular that is not there":   {named(2, "run", 99999)},
		"the same day and kind twice":   {planDay(2, "run"), named(2, "run", easy.ID)},
		"a regular beside its own kind": {named(2, "run", lift.ID)},
	} {
		want, said := http.StatusUnprocessableEntity, notYours
		if strings.Contains(name, "twice") {
			said = "A day lists the same kind twice."
		}
		if got := apitest.WantProblem(t, put(alex, days...), want); got != said {
			t.Errorf("%s: sentence %q", name, got)
		}
	}
	week := getWeek(t, parent)
	for _, p := range week.People {
		if p.PersonID == alex && (len(p.Plan) != 3 || p.Plan[1].RegularID == nil) {
			t.Errorf("the week's plan lost the regular: %+v", p.Plan)
		}
	}

	// A workout.
	in := runOf(alex, day(0), 300, 2700)
	in.RegularID = &easy.ID
	made := logAs(t, parent, in)
	if made.Workout.IsFromStrava {
		t.Errorf("a typed run is flagged as Strava's")
	}
	if made.Workout.RegularID == nil || *made.Workout.RegularID != easy.ID || made.Workout.Title != "Easy run" {
		t.Errorf("the run is %+v", made.Workout)
	}
	in = runOf(alex, day(1), 300, 2700)
	in.Title, in.RegularID = "Hills", &easy.ID
	if got := logAs(t, parent, in).Workout.Title; got != "Hills" {
		t.Errorf("a title of the person's own was replaced: %q", got)
	}
	for name, regularID := range map[string]int64{"another person's": hers.ID, "another kind": lift.ID, "none there": 99999} {
		bad := runOf(alex, day(1), 300, 2700)
		bad.RegularID = &regularID
		if got := apitest.WantProblem(t, apitest.Do(t, parent, http.MethodPost, base+"/workouts", bad), http.StatusUnprocessableEntity); got != notYours {
			t.Errorf("%s: sentence %q", name, got)
		}
	}
	// Editing says which regular too, and leaving it out takes it away.
	edit := wire.FitnessWorkoutEdit{Day: day(0), HundredthMiles: 300, Seconds: 2700, RegularID: &easy.ID}
	apitest.WantStatus(t, put2(t, parent, made.Workout.ID, edit), http.StatusOK)
	edit.RegularID = nil
	resp = put2(t, parent, made.Workout.ID, edit)
	apitest.WantStatus(t, resp, http.StatusOK)
	if got := apitest.Decode[wire.FitnessWorkoutDetail](t, resp).Workout; got.RegularID != nil {
		t.Errorf("an edit with no regular left %v", *got.RegularID)
	}
	edit.RegularID = &hers.ID
	apitest.WantStatus(t, put2(t, parent, made.Workout.ID, edit), http.StatusUnprocessableEntity)

	// Taking the regular away leaves the plan day and the workout.
	in = runOf(alex, day(2), 300, 2700)
	in.RegularID = &easy.ID
	last := logAs(t, parent, in)
	apitest.WantStatus(t, apitest.Do(t, parent, http.MethodDelete, base+"/regulars/"+itoa(easy.ID), nil), http.StatusNoContent)
	got := detailOf(t, parent, last.Workout.ID).Workout
	if got.RegularID != nil || got.Title != "Easy run" || got.Day != day(2) {
		t.Errorf("the workout after its regular was removed: %+v", got)
	}
	for _, p := range getWeek(t, parent).People {
		if p.PersonID != alex {
			continue
		}
		if len(p.Plan) != 3 || p.Plan[1].RegularID != nil || p.Plan[1].Kind != "run" || p.Plan[1].Weekday != 2 {
			t.Errorf("the plan after its regular was removed: %+v", p.Plan)
		}
		if p.Plan[0].RegularID == nil {
			t.Error("the other regular was taken from the plan too")
		}
	}
}

func put2(t *testing.T, c *apitest.Client, id int64, body wire.FitnessWorkoutEdit) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPut, base+"/workouts/"+itoa(id), body)
}

// Many makes of one name at the same moment keep one.
func TestTheSameRegularNameAtOnceIsKeptOnce(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	codes := make([]int, 8)
	var wg sync.WaitGroup
	for i := range codes {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes[i] = apitest.Do(t, parent, http.MethodPost, base+"/regulars",
				wire.FitnessRegularInput{PersonID: alex, Name: "Easy run", Kind: "run"}).StatusCode
		}()
	}
	wg.Wait()
	created := 0
	for _, c := range codes {
		switch c {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
		default:
			t.Errorf("answered %d", c)
		}
	}
	if created != 1 || len(listRegulars(t, parent, "").Regulars) != 1 {
		t.Errorf("%d kept from %v", created, codes)
	}
}
