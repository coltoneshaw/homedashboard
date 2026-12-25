package fitness

import (
	"slices"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The warmup ramp is the bar, then about 40, 60 and 80 percent of the working
// weight, each rounded down to what pairs of the smallest plate make, and
// only steps between the bar and the working weight.
func TestWarmupsFor(t *testing.T) {
	t.Parallel()
	w := func(reps, tenths int) wire.FitnessSet {
		return wire.FitnessSet{Reps: reps, Tenths: tenths, IsWarmup: true}
	}
	for _, tc := range []struct {
		name      string
		unit      string
		work, bar int
		want      []wire.FitnessSet
	}{
		{"full ramp", "lb", 2250, 450, []wire.FitnessSet{w(5, 450), w(5, 900), w(3, 1350), w(2, 1800)}},
		{"rounded down to plates", "lb", 2275, 450, []wire.FitnessSet{w(5, 450), w(5, 900), w(3, 1350), w(2, 1800)}},
		{"light: steps under the bar dropped", "lb", 950, 450, []wire.FitnessSet{w(5, 450), w(3, 550), w(2, 750)}},
		{"just over the bar", "lb", 500, 450, []wire.FitnessSet{w(5, 450)}},
		{"the bar alone", "lb", 450, 450, []wire.FitnessSet{}},
		{"under the bar", "lb", 300, 450, []wire.FitnessSet{}},
		{"kilograms", "kg", 1000, 200, []wire.FitnessSet{w(5, 200), w(5, 400), w(3, 600), w(2, 800)}},
		{"unknown unit", "st", 2250, 450, []wire.FitnessSet{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := warmupsFor(tc.unit, tc.work, tc.bar); !slices.Equal(got, tc.want) {
				t.Fatalf("warmupsFor(%s, %d, %d) = %+v, want %+v", tc.unit, tc.work, tc.bar, got, tc.want)
			}
		})
	}
}
