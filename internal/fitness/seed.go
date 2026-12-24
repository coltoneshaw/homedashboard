package fitness

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/seed"
)

// sampleRun is a run: how many days after the Monday of its week, the
// distance in hundredths of a mile and its average pace in seconds a mile.
type sampleRun struct {
	weekday, miles, pace int
	note                 string
}

// sampleLift is a lift day: its day and its exercises, each with the weight
// in tenths of a pound and the reps of every set.
type sampleLift struct {
	weekday int
	title   string
	lifts   []lift
}

// samplePerson is one parent's plan and what they did, the week before last,
// last week and this week up to today.
type samplePerson struct {
	name  string
	plan  []planDay
	runs  [3][]sampleRun
	lifts [3][]sampleLift
}

func fives(weight int) []set {
	return []set{{Reps: 5, TenthLb: weight}, {Reps: 5, TenthLb: weight}, {Reps: 5, TenthLb: weight}, {Reps: 5, TenthLb: weight}, {Reps: 5, TenthLb: weight}}
}

var samplePeople = []samplePerson{{
	name: "Alex",
	plan: []planDay{{Weekday: 2, Kind: kindRun}, {Weekday: 4, Kind: kindRun}, {Weekday: 6, Kind: kindRun}, {Weekday: 1, Kind: kindLift}, {Weekday: 3, Kind: kindLift}},
	runs: [3][]sampleRun{
		{{2, 310, 545, ""}, {4, 301, 552, ""}, {6, 500, 561, ""}},
		{{2, 315, 538, ""}, {4, 300, 547, ""}, {6, 620, 556, "Long one. Felt easy the whole way."}},
		{{2, 320, 534, ""}, {4, 304, 543, ""}},
	},
	lifts: [3][]sampleLift{
		{{1, "Workout A", []lift{{"Squat", fives(2250)}, {"Bench press", fives(1550)}}}, {3, "Workout B", []lift{{"Squat", fives(2300)}, {"Deadlift", []set{{Reps: 5, TenthLb: 2950}}}}}},
		{{1, "Workout A", []lift{{"Squat", fives(2350)}, {"Bench press", fives(1600)}, {"Plank", []set{{Seconds: 45}, {Seconds: 45}, {Seconds: 40}}}}}, {3, "Workout B", []lift{{"Squat", fives(2400)}, {"Deadlift", []set{{Reps: 5, TenthLb: 3050}}}}}},
		{{1, "Workout A", []lift{{"Squat", fives(2450)}, {"Bench press", fives(1650)}}}},
	},
}, {
	name: "Jo",
	plan: []planDay{{Weekday: 1, Kind: kindRun}, {Weekday: 4, Kind: kindRun}, {Weekday: 2, Kind: kindLift}, {Weekday: 5, Kind: kindLift}, {Weekday: 6, Kind: kindLift}},
	runs: [3][]sampleRun{
		{{1, 400, 566, ""}, {4, 250, 574, ""}},
		{{1, 410, 562, ""}},
		{{1, 400, 558, ""}},
	},
	lifts: [3][]sampleLift{
		{{2, "Upper", []lift{{"Overhead press", fives(750)}, {"Row", fives(1100)}}}, {5, "Lower", []lift{{"Squat", fives(1650)}}}},
		{{2, "Upper", []lift{{"Overhead press", fives(800)}, {"Row", fives(1150)}}}, {5, "Lower", []lift{{"Squat", fives(1700)}}}, {6, "Arms", []lift{{"Curl", []set{{Reps: 10, TenthLb: 300}, {Reps: 10, TenthLb: 300}, {Reps: 8, TenthLb: 350}}}}}},
		{{2, "Upper", []lift{{"Overhead press", fives(800)}, {"Row", fives(1200)}}}},
	},
}}

// Seed writes the two parents' plans and three weeks of training, up to
// today, unless something was logged already. The rows are the same as the
// ones people make: the weeks are cut off at today, so none is in the future.
func (s *Service) Seed(ctx context.Context, env *seed.Env) error {
	if has, err := hasWorkouts(ctx, env.DB); err != nil {
		return fmt.Errorf("fitness: seed: %w", err)
	} else if has {
		return nil
	}
	at := env.Clock.Now()
	for pi := range samplePeople {
		p := &samplePeople[pi]
		id := env.P(p.name)
		if err := replacePlan(ctx, env.DB, id, withPerson(p.plan, id)); err != nil {
			return fmt.Errorf("fitness: seed plan: %w", err)
		}
		for i := range p.runs {
			monday := env.W.AddDays(7 * (i - 2))
			for _, r := range p.runs[i] {
				splits, seconds := splitsOf(r)
				if err := seedWorkout(ctx, env, newWorkout{
					PersonID: id, Day: monday.AddDays(r.weekday - 1), Kind: kindRun, HundredthMiles: &r.miles, Seconds: &seconds,
					Splits: splits, Note: r.note,
				}, at); err != nil {
					return err
				}
			}
			for _, l := range p.lifts[i] {
				if err := seedWorkout(ctx, env, newWorkout{
					PersonID: id, Day: monday.AddDays(l.weekday - 1), Kind: kindLift, Title: l.title, Lifts: l.lifts,
				}, at); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func withPerson(plan []planDay, id int64) []planDay {
	out := make([]planDay, len(plan))
	for i, d := range plan {
		d.PersonID = id
		out[i] = d
	}
	return out
}

// wobble is how far each whole mile of a run strays from its average, in
// seconds: ordinary variation, a slower start and a faster finish.
var wobble = []int{12, 4, -6, 3, -9, 7, -5, 2}

// splitsOf is the seconds of each whole mile of a run, which stray from its
// pace by the wobble and add up to its average over those miles, and the
// seconds the whole run took, its last part of a mile at the same pace.
func splitsOf(r sampleRun) (splits []int, seconds int) {
	whole := r.miles / 100
	splits = make([]int, whole)
	sum := 0
	for i := range splits {
		splits[i] = r.pace + wobble[i%len(wobble)]
		sum += splits[i]
	}
	if whole > 0 {
		splits[whole-1] += r.pace*whole - sum
	}
	rest := r.miles - whole*100
	return splits, r.pace*whole + (rest*r.pace+50)/100
}

// seedWorkout keeps one workout when its day has come.
func seedWorkout(ctx context.Context, env *seed.Env, n newWorkout, at time.Time) error {
	if n.Day.After(env.Today) {
		return nil
	}
	n.Source, n.Seeded = sourceHand, true
	if _, err := createWorkout(ctx, env.DB, n, at); err != nil {
		return fmt.Errorf("fitness: seed workout: %w", err)
	}
	return nil
}
