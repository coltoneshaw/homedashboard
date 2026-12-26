package fitness_test

import (
	"net/http"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A fresh seed fills every table of the module but the sessions, which
// start clean so no lift is going on, and every page reads rows.
func TestTheSeedFillsEveryTableAndRoute(t *testing.T) {
	t.Parallel()
	env := moduletest.New(t)
	env.Seeded(t)
	tables := []struct {
		name, query string
		empty       bool
	}{
		{"plan days", `SELECT count(*) FROM fitness_plan_days`, false},
		{"workouts", `SELECT count(*) FROM fitness_workouts`, false},
		{"splits", `SELECT count(*) FROM fitness_splits`, false},
		{"sets", `SELECT count(*) FROM fitness_sets`, false},
		{"warmup sets", `SELECT count(*) FROM fitness_sets WHERE is_warmup`, false},
		{"regulars", `SELECT count(*) FROM fitness_regulars`, false},
		{"regular lifts", `SELECT count(*) FROM fitness_regular_lifts`, false},
		{"sessions", `SELECT count(*) FROM fitness_sessions`, true},
		{"session sets", `SELECT count(*) FROM fitness_session_sets`, true},
	}
	for _, tc := range tables {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			n, err := store.QueryOne(t.Context(), env.DB, "count "+tc.name, store.Value[int], tc.query)
			if err != nil {
				t.Fatal(err)
			}
			if tc.empty != (n == 0) {
				t.Errorf("%s has %d rows, want empty %v", tc.name, n, tc.empty)
			}
		})
	}

	parent := env.AsParent(t)
	week := getWeek(t, parent)
	if len(week.People) == 0 {
		t.Fatal("the week has nobody")
	}
	for _, p := range week.People {
		who := itoa(p.PersonID)
		strength := apitest.Decode[wire.FitnessStrengthList](t, apitest.Do(t, parent, http.MethodGet, base+"/strength?personId="+who, nil))
		if len(strength.Lifts) == 0 {
			t.Fatalf("person %s has no lifts", who)
		}
		for _, lift := range strength.Lifts {
			if lift.Lift == "Squat" && (len(lift.Recent) < 5 || lift.NextTenths == 0) {
				t.Errorf("person %s squat: %d recent sessions, next %d; want weeks of trend and a next weight", who, len(lift.Recent), lift.NextTenths)
			}
		}
		// Each lifter has squatted weekly for six weeks; this week's may be ahead.
		history := apitest.Decode[wire.FitnessHistory](t, apitest.Do(t, parent, http.MethodGet, base+"/history?personId="+who+"&exercise=Squat", nil))
		if len(history.Sessions) < 5 {
			t.Errorf("person %s has %d squat sessions in history, want weeks of them", who, len(history.Sessions))
		}
		coming := apitest.Decode[wire.FitnessComing](t, apitest.Do(t, parent, http.MethodGet, base+"/coming?personId="+who, nil))
		lift := ""
		for _, c := range coming.Sessions {
			if c.Kind == "lift" && len(c.Lifts) > 0 && lift == "" {
				lift = c.Day
			}
		}
		if lift == "" {
			t.Errorf("person %s has no lift coming", who)
			continue
		}
		next := apitest.Decode[wire.FitnessNext](t, apitest.Do(t, parent, http.MethodGet, base+"/next?personId="+who+"&kind=lift&day="+lift, nil))
		if len(next.Lifts) == 0 || next.Last == nil {
			t.Errorf("person %s on %s: %d next lifts, last %v", who, lift, len(next.Lifts), next.Last)
		}
	}
	workouts := apitest.Decode[wire.FitnessWorkouts](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts?from="+day(-42)+"&to="+day(6), nil))
	if len(workouts.Workouts) == 0 {
		t.Fatal("no workouts")
	}
	detail := apitest.Decode[wire.FitnessWorkoutDetail](t, apitest.Do(t, parent, http.MethodGet, base+"/workouts/"+itoa(workouts.Workouts[0].ID), nil))
	if len(detail.Lifts) == 0 && len(detail.Splits) == 0 {
		t.Errorf("workout %d has no lifts and no splits", detail.Workout.ID)
	}
	if regulars := listRegulars(t, parent, ""); len(regulars.Regulars) == 0 {
		t.Error("no regulars")
	}
	plates := apitest.Decode[wire.FitnessPlates](t, apitest.Do(t, parent, http.MethodGet, base+"/plates?tenths=2250", nil))
	if len(plates.PlatesPerSide) == 0 {
		t.Error("no plates for 225")
	}
	sessions := apitest.Decode[wire.FitnessSessions](t, apitest.Do(t, parent, http.MethodGet, base+"/sessions", nil))
	if len(sessions.Sessions) != 0 {
		t.Errorf("%d sessions going on, want none", len(sessions.Sessions))
	}
}
