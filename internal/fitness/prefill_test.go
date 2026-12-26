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

// The warmups the next session and the coming sessions count for an exercise
// are the warmup sets a session started from the regular is filled with.
func TestNextWarmupsAreThePrefilledWarmups(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		lift      wire.FitnessRegularLift
		lastTenth int
		some      bool
	}{
		{"a first barbell session ramps up", wire.FitnessRegularLift{Exercise: "Squat", Sets: 2, Reps: 5, Tenths: 2250, StepTenths: intp(50), Equipment: "barbell"}, 0, true},
		{"a barbell lift done before ramps up", wire.FitnessRegularLift{Exercise: "Squat", Sets: 2, Reps: 5, Tenths: 2250, StepTenths: intp(50), Equipment: "barbell"}, 1000, true},
		{"the bar alone has none", wire.FitnessRegularLift{Exercise: "Squat", Sets: 2, Reps: 5, Tenths: 450, Equipment: "barbell"}, 0, false},
		{"a dumbbell has none", wire.FitnessRegularLift{Exercise: "Curl", Sets: 2, Reps: 10, Tenths: 300, Equipment: "dumbbell"}, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 3)
			parent := env.AsParent(t)
			alex := env.Person(t, "Alex").ID
			if tc.lastTenth > 0 {
				logAs(t, parent, liftOf(alex, day(0), tc.lift.Exercise, tc.lastTenth))
			}
			r := makeRegular(t, parent, wire.FitnessRegularInput{PersonID: alex, Name: "Workout A", Kind: "lift", Lifts: []wire.FitnessRegularLift{tc.lift}})
			id := r.ID
			planAs(t, parent, alex, wire.FitnessPlanDay{Weekday: 3, Kind: "lift", RegularID: &id})

			next := decodeNext(t, parent, "personId="+itoa(alex)+"&kind=lift")
			resp := getComing(t, parent, alex)
			apitest.WantStatus(t, resp, http.StatusOK)
			coming := apitest.Decode[wire.FitnessComing](t, resp)
			s := start(t, parent, wire.FitnessSessionInput{PersonID: alex, RegularID: &id})

			if len(next.Lifts) != 1 || len(coming.Sessions) == 0 || coming.Sessions[0].Day != day(2) || len(coming.Sessions[0].Lifts) != 1 || len(s.Lifts) != 1 {
				t.Fatalf("next = %+v, coming = %+v, session = %+v", next.Lifts, coming.Sessions, s.Lifts)
			}
			prefilled := 0
			for _, x := range s.Lifts[0].Sets {
				if x.IsWarmup {
					prefilled++
				}
			}
			if next.Lifts[0].Warmups != prefilled || coming.Sessions[0].Lifts[0].Warmups != prefilled {
				t.Errorf("warmups: next %d, coming %d, prefilled %d", next.Lifts[0].Warmups, coming.Sessions[0].Lifts[0].Warmups, prefilled)
			}
			if (prefilled > 0) != tc.some {
				t.Errorf("prefilled %d warmups, want some = %v", prefilled, tc.some)
			}
		})
	}
}
