package fitness

import (
	"context"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/seed"
)

// sampleRun is a run: how many days after the Monday of its week, the
// distance in hundredths of a mile and the seconds it took.
type sampleRun struct {
	weekday, miles, seconds int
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
	return []set{{5, weight}, {5, weight}, {5, weight}, {5, weight}, {5, weight}}
}

var samplePeople = []samplePerson{{
	name: "Alex",
	plan: []planDay{{Weekday: 2, Kind: kindRun}, {Weekday: 4, Kind: kindRun}, {Weekday: 6, Kind: kindRun}, {Weekday: 1, Kind: kindLift}, {Weekday: 3, Kind: kindLift}},
	runs: [3][]sampleRun{
		{{2, 310, 2790}, {4, 301, 2760}, {6, 500, 4650}},
		{{2, 315, 2830}, {4, 300, 2730}, {6, 620, 5700}},
		{{2, 320, 2860}, {4, 304, 2740}},
	},
	lifts: [3][]sampleLift{
		{{1, "Workout A", []lift{{"Squat", fives(2250)}, {"Bench press", fives(1550)}}}, {3, "Workout B", []lift{{"Squat", fives(2300)}, {"Deadlift", []set{{5, 2950}}}}}},
		{{1, "Workout A", []lift{{"Squat", fives(2350)}, {"Bench press", fives(1600)}}}, {3, "Workout B", []lift{{"Squat", fives(2400)}, {"Deadlift", []set{{5, 3050}}}}}},
		{{1, "Workout A", []lift{{"Squat", fives(2450)}, {"Bench press", fives(1650)}}}},
	},
}, {
	name: "Jo",
	plan: []planDay{{Weekday: 1, Kind: kindRun}, {Weekday: 4, Kind: kindRun}, {Weekday: 2, Kind: kindLift}, {Weekday: 5, Kind: kindLift}, {Weekday: 6, Kind: kindLift}},
	runs: [3][]sampleRun{
		{{1, 400, 3600}, {4, 250, 2160}},
		{{1, 410, 3640}},
		{{1, 400, 3560}},
	},
	lifts: [3][]sampleLift{
		{{2, "Upper", []lift{{"Overhead press", fives(750)}, {"Row", fives(1100)}}}, {5, "Lower", []lift{{"Squat", fives(1650)}}}},
		{{2, "Upper", []lift{{"Overhead press", fives(800)}, {"Row", fives(1150)}}}, {5, "Lower", []lift{{"Squat", fives(1700)}}}, {6, "Arms", []lift{{"Curl", []set{{10, 300}, {10, 300}, {8, 350}}}}}},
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
				if err := seedWorkout(ctx, env, newWorkout{
					PersonID: id, Day: monday.AddDays(r.weekday - 1), Kind: kindRun, HundredthMiles: &r.miles, Seconds: &r.seconds,
					Splits: splitsOf(r),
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

// splitsOf is an even pace over each whole mile of a run.
func splitsOf(r sampleRun) []int {
	miles := r.miles / 100
	out := make([]int, miles)
	for i := range out {
		out[i] = paceSeconds(r.miles, r.seconds)
	}
	return out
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
