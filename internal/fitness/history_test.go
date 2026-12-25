package fitness_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// TestTheHistoryOfOneExercise gives the last sessions of one exercise, set by
// set, newest first, to a reader who may see the person.
func TestTheHistoryOfOneExercise(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		logged   int
		exercise string
		reader   func(*testing.T, *apitest.Env) *apitest.Client
		open     bool
		status   int
		days     []string
	}{
		{name: "a parent sees newest first", logged: 2, exercise: "Squat", status: http.StatusOK, days: []string{day(0), day(-1)}},
		{name: "the case does not matter", logged: 1, exercise: "sQUAT", status: http.StatusOK, days: []string{day(0)}},
		{name: "another exercise has none", logged: 2, exercise: "Bench", status: http.StatusOK, days: []string{}},
		{name: "at most ten", logged: 12, exercise: "Squat", status: http.StatusOK, days: []string{
			day(0), day(-1), day(-2), day(-3), day(-4), day(-5), day(-6), day(-7), day(-8), day(-9),
		}},
		{
			name: "a kid with the person closed", logged: 1, exercise: "Squat", status: http.StatusNotFound,
			reader: func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) },
		},
		{
			name: "a kid with the person open", logged: 1, exercise: "Squat", open: true, status: http.StatusOK, days: []string{day(0)},
			reader: func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) },
		},
		{name: "no exercise", logged: 1, exercise: "", status: http.StatusUnprocessableEntity},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			parent := env.AsParent(t)
			alex := env.Person(t, "Alex").ID
			if tc.open {
				setRule(t, env, "fitness.person."+itoa(alex), wire.VisibilityInput{Audience: "everyone"})
			}
			for i := range tc.logged {
				in := liftOf(alex, day(-i), "Squat", 1000+10*i)
				in.Lifts[0].Sets = append([]wire.FitnessSet{{Reps: 5, Tenths: 450, IsWarmup: true}}, in.Lifts[0].Sets...)
				in.Lifts = append(in.Lifts, wire.FitnessLift{Name: "Row", Sets: sets(1, 8, 600)})
				logAs(t, parent, in)
			}
			reader := parent
			if tc.reader != nil {
				reader = tc.reader(t, env)
			}
			q := url.Values{"personId": {itoa(alex)}, "exercise": {tc.exercise}}
			resp := apitest.Do(t, reader, http.MethodGet, base+"/history?"+q.Encode(), nil)
			apitest.WantStatus(t, resp, tc.status)
			if tc.status != http.StatusOK {
				return
			}
			got := apitest.Decode[wire.FitnessHistory](t, resp)
			if len(got.Sessions) != len(tc.days) {
				t.Fatalf("%d sessions, want %d", len(got.Sessions), len(tc.days))
			}
			for i, s := range got.Sessions {
				if s.Day != tc.days[i] {
					t.Errorf("session %d on %s, want %s", i, s.Day, tc.days[i])
				}
				if len(s.Sets) != 3 || !s.Sets[0].IsWarmup || s.Sets[1].IsWarmup || s.Sets[1].Reps != 5 || s.Sets[1].Tenths != 1000+10*i {
					t.Errorf("session %d sets %+v", i, s.Sets)
				}
			}
		})
	}
}
