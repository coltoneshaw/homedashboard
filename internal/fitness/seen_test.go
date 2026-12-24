package fitness_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func setRule(t *testing.T, env *apitest.Env, thing string, in wire.VisibilityInput) {
	t.Helper()
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/visibility/"+thing, in), http.StatusOK)
}

// Every kind of reader, over each rule a parent can set, is sent exactly the
// people they may see, by the week, the history, the strength list and one
// workout asked for by id, and a person they may not see is not there.
func TestWhoSeesWhoseTraining(t *testing.T) {
	t.Parallel()
	type rule struct {
		thing string
		in    wire.VisibilityInput
	}
	everyone := rule{"fitness.people", wire.VisibilityInput{Audience: "everyone"}}
	for _, tc := range []struct {
		name   string
		rules  []rule
		reader func(*testing.T, *apitest.Env) *apitest.Client
		want   []string
		kept   bool
	}{
		{"a parent sees both", nil, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, []string{"Alex", "Jo"}, false},
		{"an admin token sees both", nil, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "admin") }, []string{"Alex", "Jo"}, false},
		{"a kid sees neither", nil, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, nil, true},
		{"a locked wall sees neither", nil, func(t *testing.T, e *apitest.Env) *apitest.Client { return lockedWall(t, e) }, nil, true},
		{"a bare wall sees neither", nil, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, nil, true},
		{"a read token sees neither", nil, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, nil, true},
		{"a write token sees neither", nil, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "write") }, nil, true},
		{"a bare wall sees what is for everyone", []rule{everyone}, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, []string{"Alex", "Jo"}, false},
		{"a read token sees what is for everyone", []rule{everyone}, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsService(t, "read") }, []string{"Alex", "Jo"}, false},
		{"a kid sees what is for everyone", []rule{everyone}, func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, []string{"Alex", "Jo"}, false},
		{
			"a wall sees one parent a parent opened",
			[]rule{everyone, {"fitness.person.JO", wire.VisibilityInput{Audience: "parents"}}},
			func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) },
			[]string{"Alex"},
			true,
		},
		{
			"a kid named on one parent",
			[]rule{{"fitness.person.ALEX", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{-1}}}},
			func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) },
			[]string{"Alex"},
			true,
		},
		{
			"another kid is not named",
			[]rule{{"fitness.person.ALEX", wire.VisibilityInput{Audience: "people", PersonIDs: []int64{-1}}}},
			func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Wren").ID) }, nil, true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			parent := env.AsParent(t)
			ids := map[string]int64{"Alex": env.Person(t, "Alex").ID, "Jo": env.Person(t, "Jo").ID}
			workouts := map[string]int64{}
			for name, id := range ids {
				planAs(t, parent, id, planDay(2, "run"))
				workouts[name] = logAs(t, parent, runOf(id, day(1), 300, 2700)).Workout.ID
				logAs(t, parent, liftOf(id, day(0), "Squat", 2250))
			}
			for _, r := range tc.rules {
				thing := r.thing
				for name, id := range ids {
					thing = replaceName(thing, name, id)
				}
				in := r.in
				in.PersonIDs = slices.Clone(in.PersonIDs)
				if len(in.PersonIDs) == 1 && in.PersonIDs[0] == -1 {
					in.PersonIDs[0] = env.Person(t, "Fi").ID
				}
				setRule(t, env, thing, in)
			}
			c := tc.reader(t, env)

			seen := make([]string, 0, len(tc.want))
			week := getWeek(t, c)
			for _, p := range week.People {
				seen = append(seen, nameOf(ids, p.PersonID))
			}
			slices.Sort(seen)
			if !slices.Equal(seen, tc.want) {
				t.Fatalf("the week names %v, want %v", seen, tc.want)
			}
			if week.IsKept != tc.kept {
				t.Errorf("the week says isKept %v, want %v", week.IsKept, tc.kept)
			}

			history := apitest.Decode[wire.FitnessWorkouts](t, apitest.Do(t, c, http.MethodGet, base+"/workouts", nil))
			var owners []string
			for _, w := range history.Workouts {
				if n := nameOf(ids, w.PersonID); !slices.Contains(owners, n) {
					owners = append(owners, n)
				}
			}
			slices.Sort(owners)
			if !slices.Equal(owners, tc.want) {
				t.Errorf("the history holds %v, want %v", owners, tc.want)
			}
			if len(history.Workouts) != 2*len(tc.want) || history.IsKept != tc.kept {
				t.Errorf("the history has %d workouts and isKept %v", len(history.Workouts), history.IsKept)
			}

			lifts := apitest.Decode[wire.FitnessStrengthList](t, apitest.Do(t, c, http.MethodGet, base+"/strength", nil))
			if len(lifts.Lifts) != len(tc.want) {
				t.Errorf("strength holds %d lifts, want %d", len(lifts.Lifts), len(tc.want))
			}

			for name, id := range workouts {
				resp := apitest.Do(t, c, http.MethodGet, base+"/workouts/"+itoa(id), nil)
				if slices.Contains(tc.want, name) {
					apitest.WantStatus(t, resp, http.StatusOK)
					continue
				}
				apitest.WantStatus(t, resp, http.StatusNotFound)
			}
			for name, id := range ids {
				if slices.Contains(tc.want, name) {
					continue
				}
				apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, base+"/workouts?personId="+itoa(id), nil), http.StatusNotFound)
				apitest.WantStatus(t, apitest.Do(t, c, http.MethodGet, base+"/strength?personId="+itoa(id), nil), http.StatusNotFound)
			}
		})
	}
}

func nameOf(ids map[string]int64, id int64) string {
	for name, each := range ids {
		if each == id {
			return name
		}
	}
	return "?"
}

// replaceName turns the markers ALEX and JO in a thing's id into the person's.
func replaceName(thing, name string, id int64) string {
	marker := map[string]string{"Alex": "ALEX", "Jo": "JO"}[name]
	if i := len(thing) - len(marker); i > 0 && thing[i:] == marker {
		return thing[:i] + itoa(id)
	}
	return thing
}
