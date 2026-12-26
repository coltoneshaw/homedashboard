package fitness

import (
	"strings"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A session holds at most 400 sets, the schema's limit: a regular filled with
// warmups past it is refused with a sentence, not a failed insert.
func TestSessionSetsOfCapsTheCount(t *testing.T) {
	t.Parallel()
	lifts := func(n, each int) []wire.FitnessLift {
		out := make([]wire.FitnessLift, n)
		for i := range out {
			sets := make([]wire.FitnessSet, each)
			for j := range sets {
				sets[j] = wire.FitnessSet{Reps: 5, Tenths: 1000}
			}
			out[i] = wire.FitnessLift{Name: "Lift " + string(rune('A'+i)), Sets: sets}
		}
		return out
	}
	for _, tc := range []struct {
		name    string
		lifts   []wire.FitnessLift
		refused bool
	}{
		{"twenty of twenty", lifts(20, 20), false},
		{"twenty of twenty with warmups", lifts(20, 24), true},
		{"one past", append(lifts(19, 20), wire.FitnessLift{Name: "Last", Sets: lifts(1, 21)[0].Sets}), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := sessionSetsOf(tc.lifts)
			if tc.refused {
				if err == nil || !strings.Contains(err.Error(), sentenceSessionMany) {
					t.Fatalf("err = %v, want %q", err, sentenceSessionMany)
				}
				return
			}
			if err != nil || len(got) != maxSessionSets || got[len(got)-1].N != maxSessionSets {
				t.Fatalf("got %d sets, err %v", len(got), err)
			}
		})
	}
}
