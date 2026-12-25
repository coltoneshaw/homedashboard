package fitness_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

func getComing(t *testing.T, c *apitest.Client, person int64) *http.Response {
	t.Helper()
	return apitest.Do(t, c, http.MethodGet, base+"/coming?personId="+itoa(person), nil)
}

// The coming sessions are every planned session from today through 13 days
// on, in order, each filled as the next session is; today's run, done, is
// left out.
func TestTheComingSessionsAreThePlanFilledInOrder(t *testing.T) {
	t.Parallel()
	env := world(t, 3) // Wednesday 16 December
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	a := makeRegular(t, parent, workoutA(alex))
	easy := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Easy run", Kind: "run", HundredthMiles: 300})
	planAs(t, parent, alex,
		wire.FitnessPlanDay{Weekday: 1, Kind: "lift", RegularID: &a.ID},
		wire.FitnessPlanDay{Weekday: 3, Kind: "run", RegularID: &easy.ID},
		wire.FitnessPlanDay{Weekday: 5, Kind: "lift", RegularID: &a.ID},
	)
	logAs(t, parent, liftOf(alex, day(0), "Squat", 2250))
	logAs(t, parent, runOf(alex, day(2), 300, 1650))

	resp := getComing(t, parent, alex)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.FitnessComing](t, resp)
	want := []struct{ day, kind string }{
		{day(4), "lift"}, {day(7), "lift"}, {day(9), "run"}, {day(11), "lift"}, {day(14), "lift"},
	}
	if len(got.Sessions) != len(want) {
		t.Fatalf("sessions: %+v", got.Sessions)
	}
	for i, w := range want {
		s := got.Sessions[i]
		if s.Day != w.day || s.Kind != w.kind || !s.IsPlanned || s.RegularID == nil {
			t.Errorf("session %d: %+v, want %s %s", i, s, w.day, w.kind)
		}
	}
	first := got.Sessions[0]
	if first.Name != a.Name || len(first.Lifts) == 0 || first.Lifts[0].LastTenthPound == nil || *first.Lifts[0].LastTenthPound != 2250 {
		t.Errorf("the first, filled: %+v", first)
	}
	if run := got.Sessions[2]; run.Name != "Easy run" || run.HundredthMiles == nil || *run.HundredthMiles != 300 || run.Last == nil {
		t.Errorf("the run, filled: %+v", run)
	}
}

func TestWhoSeesTheComingSessions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		reader func(*testing.T, *apitest.Env) *apitest.Client
		want   int
	}{
		{"a parent", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsParent(t) }, http.StatusOK},
		{"a kid", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsPerson(t, e.Person(t, "Fi").ID) }, http.StatusNotFound},
		{"a bare wall", func(t *testing.T, e *apitest.Env) *apitest.Client { return e.AsDevice(t) }, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			apitest.WantStatus(t, getComing(t, tc.reader(t, env), env.Person(t, "Alex").ID), tc.want)
		})
	}
}

// Each coming session's last is the latest before its own day, so what was
// logged today is the last for every session after it.
func TestTheComingSessionsReadTodayAsLast(t *testing.T) {
	t.Parallel()
	env := world(t, 3) // Wednesday 16 December
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	a := makeRegular(t, parent, workoutA(alex))
	easy := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Easy run", Kind: "run", HundredthMiles: 300})
	planAs(t, parent, alex,
		wire.FitnessPlanDay{Weekday: 3, Kind: "run", RegularID: &easy.ID},
		wire.FitnessPlanDay{Weekday: 5, Kind: "lift", RegularID: &a.ID},
	)
	logAs(t, parent, liftOf(alex, day(0), "Squat", 2250))
	logAs(t, parent, runOf(alex, day(0), 250, 1500))
	logAs(t, parent, liftOf(alex, day(2), "Squat", 2300))
	logAs(t, parent, runOf(alex, day(2), 300, 1650))

	resp := getComing(t, parent, alex)
	apitest.WantStatus(t, resp, http.StatusOK)
	got := apitest.Decode[wire.FitnessComing](t, resp)
	for _, s := range got.Sessions {
		if s.Last == nil || s.Last.Day != day(2) {
			t.Errorf("%s %s: last %+v, want today's", s.Day, s.Kind, s.Last)
		}
		if s.Kind == "lift" && (s.Lifts[0].LastTenthPound == nil || *s.Lifts[0].LastTenthPound != 2300 || s.Lifts[0].LastDay != day(2)) {
			t.Errorf("%s: squat last %+v, want 230 pounds today", s.Day, s.Lifts[0])
		}
	}
	if len(got.Sessions) != 3 {
		t.Errorf("sessions: %d, want 3 (Friday's lift, next Wednesday's run, next Friday's lift)", len(got.Sessions))
	}
}
