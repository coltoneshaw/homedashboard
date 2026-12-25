package fitness_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func getNext(t *testing.T, c *apitest.Client, query string) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodGet, base+"/next?"+query, nil)
}

func decodeNext(t *testing.T, c *apitest.Client, query string) wire.FitnessNext {
	t.Helper()
	resp := getNext(t, c, query)
	apitest.WantStatus(t, resp, http.StatusOK)
	return apitest.Decode[wire.FitnessNext](t, resp)
}

// workoutA is Alex's regular lift for these tests: 5x5 squat with a 5 lb step,
// a deadlift with a 10 lb step, and a timed plank.
func workoutA(person int64) wire.FitnessRegularInput {
	return wire.FitnessRegularInput{PersonID: person, Name: "Workout A", Kind: "lift", Lifts: []wire.FitnessRegularLift{
		{Exercise: "Squat", Sets: 5, Reps: 5, TenthPound: 2250},
		{Exercise: "Deadlift", Sets: 1, Reps: 5, TenthPound: 3050},
		{Exercise: "Plank", Sets: 3, Seconds: 60},
	}}
}

func sets(n, reps, weight int) []wire.FitnessSet {
	out := make([]wire.FitnessSet, 0, n)
	for range n {
		out = append(out, wire.FitnessSet{Reps: reps, TenthPound: weight})
	}
	return out
}

// The next session is filled from the plan's regular, and each exercise's
// weight follows the last session: up by the step when it went as planned,
// repeated when it did not, however light.
func TestTheNextLiftIsFilledFromThePlan(t *testing.T) {
	t.Parallel()
	env := world(t, 3) // Wednesday 16 December
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	a := makeRegular(t, parent, workoutA(alex))
	id := a.ID
	planAs(t, parent, alex, wire.FitnessPlanDay{Weekday: 3, Kind: "lift", RegularID: &id}, planDay(5, "run"))
	q := "personId=" + itoa(alex) + "&kind=lift"

	// Never done: the regular's starting weights.
	got := decodeNext(t, parent, q)
	if !got.IsPlanned || got.RegularID == nil || *got.RegularID != a.ID || got.Name != "Workout A" || got.Day != day(2) || got.Last != nil {
		t.Fatalf("never done: %+v", got)
	}
	if len(got.Lifts) != 3 || got.Lifts[0].TenthPound != 2250 || got.Lifts[1].TenthPound != 3050 || got.Lifts[1].StepTenthPound != 100 ||
		got.Lifts[2].Seconds != 60 || got.Lifts[0].LastTenthPound != nil || got.Lifts[0].IsAsPlanned {
		t.Errorf("starting lifts %+v", got.Lifts)
	}

	// A full session at 245, a squat set short and a plank cut short elsewhere.
	logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(0), Kind: "lift", Lifts: []wire.FitnessLift{
		{Name: "Squat", Sets: sets(5, 5, 2450)},
		{Name: "Deadlift", Sets: sets(1, 5, 3050)},
		{Name: "Plank", Sets: []wire.FitnessSet{{Seconds: 60}, {Seconds: 45}, {Seconds: 60}}},
	}})
	got = decodeNext(t, parent, q)
	squat, dead, plank := got.Lifts[0], got.Lifts[1], got.Lifts[2]
	if squat.TenthPound != 2500 || !squat.IsAsPlanned || *squat.LastTenthPound != 2450 || squat.LastDay != day(0) {
		t.Errorf("squat after a full session at 245: %+v", squat)
	}
	if dead.TenthPound != 3150 || !dead.IsAsPlanned {
		t.Errorf("deadlift steps by 10 lb: %+v", dead)
	}
	if plank.TenthPound != 0 || plank.IsAsPlanned || plank.StepTenthPound != 50 {
		t.Errorf("a plank cut short repeats: %+v", plank)
	}
	if got.Last == nil || got.Last.Kind != "lift" {
		t.Errorf("last %+v", got.Last)
	}

	// A lighter day done in full moves up from the lighter weight; a day with a
	// missed rep repeats what was used.
	logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(1), Kind: "lift", Lifts: []wire.FitnessLift{
		{Name: "Squat", Sets: sets(5, 5, 2000)},
		{Name: "Deadlift", Sets: []wire.FitnessSet{{Reps: 3, TenthPound: 3150}}},
	}})
	got = decodeNext(t, parent, q)
	if got.Lifts[0].TenthPound != 2050 || !got.Lifts[0].IsAsPlanned {
		t.Errorf("a lighter day done in full: %+v", got.Lifts[0])
	}
	if got.Lifts[1].TenthPound != 3150 || got.Lifts[1].IsAsPlanned {
		t.Errorf("a missed rep: %+v", got.Lifts[1])
	}

	// Asked for an earlier day it is the session before that day; a day ahead
	// is filled from the last session, up to 13 days on, and no further;
	// sessions of the day itself are not "last".
	if got := decodeNext(t, parent, q+"&regularId="+itoa(a.ID)+"&day="+day(0)); got.Lifts[0].TenthPound != 2250 || got.Lifts[0].LastTenthPound != nil {
		t.Errorf("the day of the first session: %+v", got.Lifts[0])
	}
	for _, ahead := range []int{5, 2 + 13} {
		if got := decodeNext(t, parent, q+"&regularId="+itoa(a.ID)+"&day="+day(ahead)); got.Day != day(ahead) || got.Lifts[0].LastTenthPound == nil {
			t.Errorf("%d days on: %+v", ahead-2, got)
		}
	}
	if said := apitest.WantProblem(t, getNext(t, parent, q+"&day="+day(2+14)), http.StatusUnprocessableEntity); said != "That day is too far ahead." {
		t.Errorf("14 days on: %q", said)
	}
}

// A run's next session says its type (the regular's name), its planned
// distance and the last run.
func TestTheNextRunHasItsTypeAndDistance(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	easy := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Easy run", Kind: "run", HundredthMiles: 300})
	long := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Long run", Kind: "run", HundredthMiles: 600})
	planAs(t, parent, alex, wire.FitnessPlanDay{Weekday: 3, Kind: "run", RegularID: &easy.ID})
	q := "personId=" + itoa(alex) + "&kind=run"

	got := decodeNext(t, parent, q)
	if got.Kind != "run" || got.Name != "Easy run" || *got.HundredthMiles != 300 || len(got.Lifts) != 0 || got.Last != nil || !got.IsPlanned {
		t.Fatalf("before any run: %+v", got)
	}
	in := runOf(alex, day(0), 304, 2740)
	in.RegularID = &easy.ID
	logAs(t, parent, in)
	other := runOf(alex, day(1), 620, 5700)
	other.RegularID = &long.ID
	logAs(t, parent, other)

	got = decodeNext(t, parent, q)
	if got.Last == nil || *got.Last.HundredthMiles != 304 || got.Last.Day != day(0) {
		t.Errorf("the last easy run: %+v", got.Last)
	}
	// Another regular asked for, whatever the plan says.
	got = decodeNext(t, parent, q+"&regularId="+itoa(long.ID))
	if got.Name != "Long run" || *got.HundredthMiles != 600 || got.Last == nil || *got.Last.HundredthMiles != 620 {
		t.Errorf("asked for the long run: %+v", got)
	}
	// No regular for the day: no name; the last run of the kind.
	planAs(t, parent, alex, planDay(5, "run"))
	got = decodeNext(t, parent, q)
	if got.RegularID != nil || got.Name != "" || got.IsPlanned || got.Last == nil || *got.Last.HundredthMiles != 620 {
		t.Errorf("no regular planned: %+v", got)
	}
}

// A regular that is not the person's or not the kind asked for is refused, and
// a person the reader may not see is not there.
func TestTheNextSessionRefusals(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	hers := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: jo, Name: "Jo run", Kind: "run"})
	mine := makeRegular(t, parent, workoutA(alex))
	for name, q := range map[string]string{
		"another person's regular":  "personId=" + itoa(alex) + "&kind=run&regularId=" + itoa(hers.ID),
		"a regular of another kind": "personId=" + itoa(alex) + "&kind=run&regularId=" + itoa(mine.ID),
		"a regular not there":       "personId=" + itoa(alex) + "&kind=run&regularId=99999",
	} {
		if said := apitest.WantProblem(t, getNext(t, parent, q), http.StatusUnprocessableEntity); !strings.Contains(said, "not that person's") {
			t.Errorf("%s: %q", name, said)
		}
	}
	apitest.WantStatus(t, getNext(t, parent, "personId="+itoa(env.Person(t, "Fi").ID)+"&kind=run"), http.StatusNotFound)
	apitest.WantStatus(t, getNext(t, parent, "personId="+itoa(alex)+"&kind=swim"), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, getNext(t, parent, "kind=run"), http.StatusUnprocessableEntity)
}

// Every reader is sent the next session of a person they may see and a 404 for
// one they may not.
func TestWhoSeesTheNextSession(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		opened bool
		reader func(*testing.T, *apitest.Env) *apitest.Client
		want   int
	}{
		{"a parent", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"an admin token", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, http.StatusOK},
		{"a kid", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, http.StatusNotFound},
		{"a locked wall", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return lockedWall(t, e) }, http.StatusNotFound},
		{"a bare wall", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusNotFound},
		{"a read token", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, http.StatusNotFound},
		{"a write token", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, http.StatusNotFound},
		{"a bare wall when it is for everyone", true, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusOK},
		{"a kid when it is for everyone", true, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			alex := env.Person(t, "Alex").ID
			makeRegular(t, env.AsParent(t), workoutA(alex))
			if tc.opened {
				setRule(t, env, "fitness.people", wire.VisibilityInput{Audience: "everyone"})
			}
			resp := getNext(t, tc.reader(t, env), "personId="+itoa(alex)+"&kind=lift")
			apitest.WantStatus(t, resp, tc.want)
		})
	}
}

// The strength answer sends the last eight sessions of a lift, oldest first,
// the next weight and the step.
func TestStrengthHasRecentNextAndStep(t *testing.T) {
	t.Parallel()
	env := world(t, 7) // Sunday 20 December
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	makeRegular(t, parent, workoutA(alex))
	for i, w := range []int{2000, 2050, 2100, 2150, 2200, 2250, 2300, 2350} {
		logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(i - 2), Kind: "lift", Lifts: []wire.FitnessLift{
			{Name: "Squat", Sets: sets(5, 5, w)},
			{Name: "Curl", Sets: sets(3, 10, 300)},
		}})
	}
	// The last squat session had a short set, so the weight repeats.
	logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(6), Kind: "lift", Lifts: []wire.FitnessLift{
		{Name: "Squat", Sets: []wire.FitnessSet{{Reps: 5, TenthPound: 2300}, {Reps: 3, TenthPound: 2300}}},
	}})
	resp := apitest.Do(t, parent, http.MethodGet, base+"/strength?personId="+itoa(alex), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	by := map[string]wire.FitnessStrength{}
	for _, l := range apitest.Decode[wire.FitnessStrengthList](t, resp).Lifts {
		by[l.Lift] = l
	}
	squat := by["Squat"]
	days := make([]string, 0, len(squat.Recent))
	tops := make([]int, 0, len(squat.Recent))
	for _, r := range squat.Recent {
		days, tops = append(days, r.Day), append(tops, r.TenthPound)
	}
	want := []string{day(-1), day(0), day(1), day(2), day(3), day(4), day(5), day(6)}
	if strings.Join(days, ",") != strings.Join(want, ",") || tops[0] != 2050 || tops[7] != 2300 {
		t.Errorf("recent squat %v %v", days, tops)
	}
	if squat.NextTenthPound != 2300 || squat.StepTenthPound != 50 {
		t.Errorf("squat next %d step %d, want the short set repeated and 5 lb", squat.NextTenthPound, squat.StepTenthPound)
	}
	// A lift no regular plans repeats the weight used, with the default step.
	if curl := by["Curl"]; curl.NextTenthPound != 300 || curl.StepTenthPound != 50 || len(curl.Recent) != 8 {
		t.Errorf("curl %+v", curl)
	}
	// The same answer for a hidden person is nothing, and a lift with no
	// session is not invented: the list holds exactly what was done.
	if len(by) != 2 {
		t.Errorf("lifts %v", by)
	}
}

func postAfter(t *testing.T, c *apitest.Client, in wire.FitnessNextAfterInput) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodPost, base+"/next/after", in)
}

// What a session being entered would mean next time, from the same rule as the
// next session: as planned steps up, anything else repeats what was used.
func TestWhatAnEnteredSessionWouldMean(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	a := makeRegular(t, parent, workoutA(alex))
	entered := []wire.FitnessLift{
		{Name: "Squat", Sets: sets(5, 5, 2500)},
		{Name: "Deadlift", Sets: []wire.FitnessSet{{Reps: 3, TenthPound: 3150}}},
		{Name: " plank ", Sets: []wire.FitnessSet{{Seconds: 60}, {Seconds: 60}, {Seconds: 90}}},
		{Name: "Curl", Sets: sets(3, 10, 300)},
	}
	for name, regularID := range map[string]*int64{"against the first regular that has it": nil, "against the one asked for": &a.ID} {
		resp := postAfter(t, parent, wire.FitnessNextAfterInput{PersonID: alex, RegularID: regularID, Lifts: entered})
		apitest.WantStatus(t, resp, http.StatusOK)
		got := apitest.Decode[wire.FitnessNextAfter](t, resp).Lifts
		want := []wire.FitnessNextAfterLift{
			{Exercise: "Squat", IsAsPlanned: true, NextTenthPound: 2550},
			{Exercise: "Deadlift", IsAsPlanned: false, NextTenthPound: 3150},
			{Exercise: "plank", IsAsPlanned: true, NextTenthPound: 50},
			{Exercise: "Curl", IsAsPlanned: false, NextTenthPound: 300},
		}
		if name == "against the one asked for" {
			want[3] = wire.FitnessNextAfterLift{Exercise: "Curl", NextTenthPound: 300}
		}
		if len(got) != len(want) {
			t.Fatalf("%s: %+v", name, got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s: lift %d is %+v, want %+v", name, i, got[i], want[i])
			}
		}
	}
	// It is the same answer the next session gives once the session is logged.
	logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(0), Kind: "lift", Lifts: entered[:2]})
	next := decodeNext(t, parent, "personId="+itoa(alex)+"&kind=lift&regularId="+itoa(a.ID))
	if next.Lifts[0].TenthPound != 2550 || next.Lifts[1].TenthPound != 3150 {
		t.Errorf("the next session after logging it: %+v", next.Lifts)
	}
}

// It keeps nothing, tells nobody and adds nothing to the log.
func TestTheLiveAnswerKeepsNothing(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	makeRegular(t, parent, workoutA(alex))
	events := env.Published(t)
	apitest.WantStatus(t, postAfter(t, parent, wire.FitnessNextAfterInput{PersonID: alex, Lifts: []wire.FitnessLift{{Name: "Squat", Sets: sets(5, 5, 2500)}}}), http.StatusOK)
	for _, e := range events() {
		if strings.HasPrefix(e, "fitness.") && !strings.HasPrefix(e, "fitness.regulars") {
			t.Errorf("it told %q", e)
		}
	}
	if got := len(history(t, parent, alex)); got != 0 {
		t.Errorf("it kept %d workouts", got)
	}
	resp := apitest.Do(t, parent, http.MethodGet, "/api/v1/log?personId="+itoa(alex), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	for _, e := range apitest.Decode[wire.PersonLog](t, resp).Entries {
		if e.Module == "fitness" {
			t.Errorf("the log has %q", e.Title)
		}
	}
}

// Its refusals, each with its sentence, and its bounds.
func TestTheLiveAnswerRefusals(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	hers := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: jo, Name: "Jo run", Kind: "run"})
	run := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Easy run", Kind: "run"})
	squat := []wire.FitnessLift{{Name: "Squat", Sets: sets(1, 5, 100)}}
	tooMany := make([]wire.FitnessLift, 21)
	for i := range tooMany {
		tooMany[i] = squat[0]
	}
	for _, tc := range []struct {
		name   string
		in     wire.FitnessNextAfterInput
		status int
		said   string
	}{
		{"another person's regular", wire.FitnessNextAfterInput{PersonID: alex, RegularID: &hers.ID, Lifts: squat}, 422, "That regular workout is not that person's, or is not that kind of session."},
		{"a run regular", wire.FitnessNextAfterInput{PersonID: alex, RegularID: &run.ID, Lifts: squat}, 422, "That regular workout is not that person's, or is not that kind of session."},
		{"an exercise with no name", wire.FitnessNextAfterInput{PersonID: alex, Lifts: []wire.FitnessLift{{Name: " ", Sets: sets(1, 5, 100)}}}, 422, "An exercise needs a name."},
		{"a set with reps and seconds", wire.FitnessNextAfterInput{PersonID: alex, Lifts: []wire.FitnessLift{{Name: "Plank", Sets: []wire.FitnessSet{{Reps: 5, Seconds: 30}}}}}, 422, "A set has reps or seconds, not both and not neither."},
		{"more exercises than a workout holds", wire.FitnessNextAfterInput{PersonID: alex, Lifts: tooMany}, 422, ""},
		{"more sets than a lift holds", wire.FitnessNextAfterInput{PersonID: alex, Lifts: []wire.FitnessLift{{Name: "Squat", Sets: sets(21, 5, 100)}}}, 422, ""},
		{"a person who is not a parent", wire.FitnessNextAfterInput{PersonID: env.Person(t, "Fi").ID, Lifts: squat}, 404, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := postAfter(t, parent, tc.in)
			if tc.said == "" {
				apitest.WantStatus(t, resp, tc.status)
			} else if got := apitest.WantProblem(t, resp, tc.status); got != tc.said {
				t.Errorf("sentence %q, want %q", got, tc.said)
			}
		})
	}
}

// Every reader gets exactly what they may read of GET /next, and nothing else.
func TestWhoSeesTheLiveAnswer(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		opened bool
		reader func(*testing.T, *apitest.Env) *apitest.Client
		want   int
	}{
		{"a parent", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"an admin token", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, http.StatusOK},
		{"a kid", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, http.StatusNotFound},
		{"a locked wall (a POST is a change: kid lock answers 423)", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return lockedWall(t, e) }, http.StatusLocked},
		{"a bare wall", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusNotFound},
		{"a read token (a POST needs more than read)", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, http.StatusForbidden},
		{"a write token", false, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, http.StatusNotFound},
		{"a bare wall when it is for everyone", true, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusOK},
		{"a kid when it is for everyone", true, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, http.StatusOK},
		{"nobody signed in", false, func(_ *testing.T, e *apitest.Env) *apitest.Client { return e.Anonymous() }, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			alex := env.Person(t, "Alex").ID
			makeRegular(t, env.AsParent(t), workoutA(alex))
			if tc.opened {
				setRule(t, env, "fitness.people", wire.VisibilityInput{Audience: "everyone"})
			}
			resp := postAfter(t, tc.reader(t, env), wire.FitnessNextAfterInput{PersonID: alex, Lifts: []wire.FitnessLift{{Name: "Squat", Sets: sets(5, 5, 2500)}}})
			apitest.WantStatus(t, resp, tc.want)
		})
	}
}

// There is one last session: strength's last weight, the next session's last
// weight and the next weight all read the same workout, and two sessions of
// one day are two sessions, the later one last. Exercises are told apart by
// name whatever the case.
func TestOneDefinitionOfTheLastSession(t *testing.T) {
	t.Parallel()
	env := world(t, 7)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	a := makeRegular(t, parent, workoutA(alex))
	logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(2), Kind: "lift", Lifts: []wire.FitnessLift{{Name: "Squat", Sets: sets(5, 5, 2500)}}})
	// The same day, a lighter session typed in another case: the later one is last.
	logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(2), Kind: "lift", Lifts: []wire.FitnessLift{{Name: "squat", Sets: sets(5, 5, 2000)}}})

	resp := apitest.Do(t, parent, http.MethodGet, base+"/strength?personId="+itoa(alex), nil)
	apitest.WantStatus(t, resp, http.StatusOK)
	lifts := apitest.Decode[wire.FitnessStrengthList](t, resp).Lifts
	if len(lifts) != 1 {
		t.Fatalf("one exercise in two cases is %d: %+v", len(lifts), lifts)
	}
	strength := lifts[0]
	next := decodeNext(t, parent, "personId="+itoa(alex)+"&kind=lift&regularId="+itoa(a.ID))
	squat := next.Lifts[0]
	if strength.LastTenthPound != 2000 || strength.Lift != "squat" || len(strength.Recent) != 2 || strength.BestTenthPound != 2500 {
		t.Errorf("strength %+v", strength)
	}
	if squat.LastTenthPound == nil || *squat.LastTenthPound != strength.LastTenthPound || squat.TenthPound != strength.NextTenthPound {
		t.Errorf("next says last %v next %d, strength says last %d next %d", squat.LastTenthPound, squat.TenthPound, strength.LastTenthPound, strength.NextTenthPound)
	}
	if strength.NextTenthPound != 2050 {
		t.Errorf("next after a lighter session done in full is %d, want 2050", strength.NextTenthPound)
	}
}

// A lift whose name has a non-ASCII capital is listed in strength with its
// sessions: the folding is Go's alone, never the database's for one side and
// Go's for the other. A second session in another case is the same lift.
func TestStrengthKeepsLiftsWithNonASCIICapitals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, again string }{
		{"Élévation", "élévation"},
		{"ÖVERHEAD", "överhead"},
		{"İnce row", "ince row"},
		{"Ünder grip", "ÜNDER GRIP"},
		{"Squat", "SQUAT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 7)
			parent := env.AsParent(t)
			alex := env.Person(t, "Alex").ID
			makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Day", Kind: "lift", Lifts: []wire.FitnessRegularLift{
				{Exercise: tc.again, Sets: 5, Reps: 5, TenthPound: 1000},
			}})
			logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(1), Kind: "lift", Lifts: []wire.FitnessLift{{Name: tc.name, Sets: sets(5, 5, 1000)}}})
			logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(2), Kind: "lift", Lifts: []wire.FitnessLift{{Name: tc.again, Sets: sets(5, 5, 1100)}}})
			resp := apitest.Do(t, parent, http.MethodGet, base+"/strength?personId="+itoa(alex), nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			lifts := apitest.Decode[wire.FitnessStrengthList](t, resp).Lifts
			if len(lifts) != 1 {
				t.Fatalf("one lift typed in two cases is %d: %+v", len(lifts), lifts)
			}
			l := lifts[0]
			if l.Lift != tc.again || l.BestTenthPound != 1100 || l.LastTenthPound != 1100 || len(l.Recent) != 2 || l.NextTenthPound != 1150 {
				t.Errorf("strength %+v", l)
			}
		})
	}
}

// A barbell lift says its unit, its bar and the plates on each side of the
// next weight; any other lift sends no bar and no plates.
func TestStrengthDrawsTheBar(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		settings  map[string]any
		equipment string
		weight    int
		unit      string
		bar       int
		plates    []int
	}{
		{name: "a barbell in pounds", equipment: "barbell", weight: 1600, unit: "lb", bar: 450, plates: []int{4500, 1000, 250}},
		{name: "the bar alone", equipment: "barbell", weight: 450, unit: "lb", bar: 450, plates: []int{}},
		{name: "lighter than the bar", equipment: "barbell", weight: 300, unit: "lb", bar: 450, plates: []int{}},
		{name: "a dumbbell", equipment: "dumbbell", weight: 1600, unit: "lb", plates: []int{}},
		{name: "nobody said", weight: 1600, unit: "lb", plates: []int{}},
		{
			name: "kilograms on the household's own bar", settings: map[string]any{"weightUnit": "kg", "barTenth": 150},
			equipment: "barbell", weight: 625, unit: "kg", bar: 150, plates: []int{2000, 250, 125},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 7)
			parent := env.AsParent(t)
			alex := env.Person(t, "Alex").ID
			if tc.settings != nil {
				apitest.WantStatus(t, apitest.Do(t, parent, http.MethodPut, "/api/v1/modules/fitness/settings", map[string]any{"settings": tc.settings}), http.StatusOK)
			}
			makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Workout A", Kind: "lift", Lifts: []wire.FitnessRegularLift{
				{Exercise: "Squat", Sets: 3, Reps: 5, TenthPound: tc.weight, StepTenthPound: new(int), Equipment: tc.equipment},
			}})
			logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(0), Kind: "lift", Lifts: []wire.FitnessLift{
				{Name: "Squat", Sets: sets(3, 5, tc.weight)},
			}})
			resp := apitest.Do(t, parent, http.MethodGet, base+"/strength?personId="+itoa(alex), nil)
			apitest.WantStatus(t, resp, http.StatusOK)
			lifts := apitest.Decode[wire.FitnessStrengthList](t, resp).Lifts
			if len(lifts) != 1 {
				t.Fatalf("lifts %+v", lifts)
			}
			got := lifts[0]
			if got.Unit != tc.unit || got.BarTenth != tc.bar || !slices.Equal(got.PlatesPerSide, tc.plates) {
				t.Errorf("unit %q bar %d plates %v, want %q %d %v", got.Unit, got.BarTenth, got.PlatesPerSide, tc.unit, tc.bar, tc.plates)
			}
		})
	}
}
