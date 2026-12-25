package fitness_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Starting from a regular with no exercises sent fills each one from its next
// weight, with a warmup ramp before a barbell's working sets.
func TestASessionFromARegularIsPrefilled(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	r := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Workout A", Kind: "lift", Lifts: []wire.FitnessRegularLift{
		{Exercise: "Squat", Sets: 3, Reps: 5, Tenths: 2250, Equipment: "barbell"},
		{Exercise: "Curl", Sets: 2, Reps: 10, Tenths: 300, Equipment: "dumbbell"},
		{Exercise: "Plank", Sets: 2, Seconds: 60},
	}})
	id := r.ID
	s := start(t, parent, wire.FitnessSessionInput{PersonID: alex, RegularID: &id})

	type set struct {
		reps, seconds, tenths int
		warmup                bool
	}
	want := map[string][]set{
		"Squat": {{5, 0, 450, true}, {5, 0, 900, true}, {3, 0, 1350, true}, {2, 0, 1800, true}, {5, 0, 2250, false}, {5, 0, 2250, false}, {5, 0, 2250, false}},
		"Curl":  {{10, 0, 300, false}, {10, 0, 300, false}},
		"Plank": {{0, 60, 0, false}, {0, 60, 0, false}},
	}
	if s.Title != "Workout A" || len(s.Lifts) != 3 {
		t.Fatalf("session = %+v", s)
	}
	for _, l := range s.Lifts {
		got := make([]set, 0, len(l.Sets))
		for _, x := range l.Sets {
			got = append(got, set{x.Reps, x.Seconds, x.Tenths, x.IsWarmup})
		}
		if !slices.Equal(got, want[l.Name]) {
			t.Errorf("%s sets = %+v, want %+v", l.Name, got, want[l.Name])
		}
	}

	// Exercises sent are kept as sent.
	resp := apitest.Do(t, parent, http.MethodDelete, base+"/sessions/"+itoa(s.ID), nil)
	apitest.WantStatus(t, resp, http.StatusNoContent)
	sent := start(t, parent, wire.FitnessSessionInput{PersonID: alex, RegularID: &id, Lifts: []wire.FitnessLift{{Name: "Squat", Sets: sets(1, 5, 1000)}}})
	if len(sent.Lifts) != 1 || len(sent.Lifts[0].Sets) != 1 || sent.Lifts[0].Sets[0].Tenths != 1000 {
		t.Fatalf("sent = %+v", sent.Lifts)
	}
}
