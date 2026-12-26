package fitness

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// rampStep is one warmup under the working weight: a share of it, in
// percent, and the reps. Zero percent is the bar alone.
type rampStep struct{ percent, reps int }

// ramp is the suggested warmup: the bar, then about 40, 60 and 80 percent of
// the working weight.
var ramp = []rampStep{{0, 5}, {40, 5}, {60, 3}, {80, 2}}

// loadStep is the least a bar's weight can change by in tenths of the unit:
// a pair of the smallest plates the household has.
func loadStep(unit string) int {
	set := plateSets[unit]
	if len(set) == 0 {
		return 0
	}
	return set[len(set)-1] * 2 / 10
}

// warmupsFor is the warmup ramp under a working weight on a bar: each step
// rounded down to a weight the plates make, and only steps lighter than the
// working weight and heavier than the one before. Nothing when the working
// weight is the bar or less.
func warmupsFor(unit string, workTenth, barTenth int) []wire.FitnessSet {
	step := loadStep(unit)
	out := []wire.FitnessSet{}
	if step == 0 || workTenth <= barTenth {
		return out
	}
	last := 0
	for _, r := range ramp {
		w := barTenth
		if r.percent > 0 {
			w = workTenth * r.percent / 100
			w = barTenth + (w-barTenth)/step*step
		}
		if w < barTenth || w <= last || w >= workTenth {
			continue
		}
		out = append(out, wire.FitnessSet{Reps: r.reps, Tenths: w, IsWarmup: true})
		last = w
	}
	return out
}

// warmupsOf is the warmup sets before a planned exercise's working sets at
// weight: the ramp for a barbell move counted in reps, else none. The start
// card counts them and a prefilled session holds them, so both read it here.
func warmupsOf(planned *regularLift, weight int, set Settings) []wire.FitnessSet {
	if planned.Reps > 0 && equipmentOf(planned.Equipment) == equipmentBarbell {
		return warmupsFor(set.WeightUnit, weight, set.bar())
	}
	return []wire.FitnessSet{}
}

// prefill is a regular's exercises filled to start a session with: each
// one's working sets from its next weight (sets x reps or seconds), and on a
// bar a warmup ramp before them.
func prefill(h *history, reg *regular, day dates.Date, set Settings) []wire.FitnessLift {
	out := make([]wire.FitnessLift, 0, len(reg.Lifts))
	for i := range reg.Lifts {
		planned := reg.Lifts[i]
		weight, _ := nextWeight(&planned, h.lastLift(planned.Exercise, day))
		sets := warmupsOf(&planned, weight, set)
		for range planned.Sets {
			sets = append(sets, wire.FitnessSet{Reps: planned.Reps, Seconds: planned.Seconds, Tenths: weight})
		}
		out = append(out, wire.FitnessLift{Name: planned.Exercise, Sets: sets})
	}
	return out
}

// prefilled is a regular's exercises filled from today's next weights, in the
// household's unit and bar.
func (s *Service) prefilled(ctx context.Context, reg *regular) ([]wire.FitnessLift, error) {
	set, err := kit.Settings(ctx, s.deps.DB, moduleID, defaults())
	if err != nil {
		return nil, fmt.Errorf("fitness: prefill: %w", err)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("fitness: prefill: %w", err)
	}
	h, err := loadHistory(ctx, s.deps.DB, reg.PersonID, local.Today, local.Today)
	if err != nil {
		return nil, fmt.Errorf("fitness: prefill: %w", err)
	}
	return prefill(h, reg, local.Today, set), nil
}
