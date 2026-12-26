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

// sampleOther is an other session: its day, name and minutes, and whether it
// stands in for the day's planned session.
type sampleOther struct {
	weekday, minutes int
	name, note       string
	counts           bool
}

// sampleLift is a lift day: its day and its exercises, each with the weight
// in tenths of the unit and the reps of every set.
type sampleLift struct {
	weekday int
	title   string
	lifts   []lift
}

// sampleRegular is a regular workout a seeded parent keeps: a run with the
// distance it plans or a lift with its exercises.
type sampleRegular struct {
	name  string
	kind  string
	miles int
	lifts []regularLift
}

// sampleNamed says which regular workout a plan day names.
type sampleNamed struct {
	weekday int
	kind    string
	regular string
}

// weeks is how many weeks of training the seed writes, this one the last.
const weeks = 6

// samplePerson is one parent's plan and what they did in each of the last
// six weeks, oldest first, this week up to today.
type samplePerson struct {
	name     string
	plan     []planDay
	regulars []sampleRegular
	named    []sampleNamed
	runs     [weeks][]sampleRun
	lifts    [weeks][]sampleLift
	others   [weeks][]sampleOther
}

// warm is a lift's warmup sets ahead of its working sets.
func warm(sets []set, warmups ...set) []set {
	for i := range warmups {
		warmups[i].Warmup = true
	}
	return append(warmups, sets...)
}

func fives(weight int) []set {
	return []set{{Reps: 5, Tenths: weight}, {Reps: 5, Tenths: weight}, {Reps: 5, Tenths: weight}, {Reps: 5, Tenths: weight}, {Reps: 5, Tenths: weight}}
}

var samplePeople = []samplePerson{{
	name: "Alex",
	others: [weeks][]sampleOther{
		{{weekday: 7, minutes: 60, name: "Hike"}},
		nil,
		{{weekday: 5, minutes: 45, name: "Yoga"}},
		{{weekday: 4, minutes: 40, name: "Swim", note: "Pool closed early", counts: true}},
		{{weekday: 5, minutes: 45, name: "Yoga"}},
		nil,
	},
	plan: []planDay{{Weekday: 2, Kind: kindRun}, {Weekday: 4, Kind: kindRun}, {Weekday: 6, Kind: kindRun}, {Weekday: 1, Kind: kindLift}, {Weekday: 3, Kind: kindLift}},
	regulars: []sampleRegular{
		{name: "Easy run", kind: kindRun, miles: 300},
		{name: "Long run", kind: kindRun, miles: 600},
		{name: "Workout A", kind: kindLift, lifts: []regularLift{
			{Exercise: "Squat", Sets: 5, Reps: 5, Tenths: 2450, StepTenths: 50, Equipment: equipmentBarbell},
			{Exercise: "Bench press", Sets: 5, Reps: 5, Tenths: 1650, StepTenths: 50, Equipment: equipmentBarbell},
			{Exercise: "Plank", Sets: 3, Seconds: 45},
		}},
		{name: "Workout B", kind: kindLift, lifts: []regularLift{
			{Exercise: "Squat", Sets: 5, Reps: 5, Tenths: 2400, StepTenths: 50, Equipment: equipmentBarbell},
			{Exercise: "Deadlift", Sets: 1, Reps: 5, Tenths: 3050, StepTenths: 100, Equipment: equipmentBarbell},
		}},
	},
	named: []sampleNamed{{2, kindRun, "Easy run"}, {4, kindRun, "Easy run"}, {6, kindRun, "Long run"}, {1, kindLift, "Workout A"}, {3, kindLift, "Workout B"}},
	runs: [weeks][]sampleRun{
		{{2, 300, 562, ""}, {4, 300, 566, ""}, {6, 450, 579, ""}},
		{{2, 305, 557, ""}, {4, 300, 560, ""}, {6, 500, 574, "Hills at the end."}},
		{{2, 300, 551, ""}, {6, 550, 568, ""}},
		{{2, 310, 545, ""}, {4, 301, 552, ""}, {6, 500, 561, ""}},
		{{2, 315, 538, ""}, {4, 300, 547, ""}, {6, 620, 556, "Long one. Felt easy the whole way."}},
		{{2, 320, 534, ""}, {4, 304, 543, ""}},
	},
	lifts: [weeks][]sampleLift{
		{{1, "Workout A", []lift{{"Squat", fives(1950)}, {"Bench press", fives(1400)}}}, {3, "Workout B", []lift{{"Squat", fives(2000)}, {"Deadlift", []set{{Reps: 5, Tenths: 2650}}}}}},
		{{1, "Workout A", []lift{{"Squat", fives(2050)}, {"Bench press", fives(1450)}}}, {3, "Workout B", []lift{{"Squat", fives(2100)}, {"Deadlift", []set{{Reps: 5, Tenths: 2750}}}}}},
		{{1, "Workout A", []lift{{"Squat", fives(2150)}, {"Bench press", fives(1500)}, {"Plank", []set{{Seconds: 40}, {Seconds: 40}, {Seconds: 35}}}}}, {3, "Workout B", []lift{{"Squat", fives(2200)}, {"Deadlift", []set{{Reps: 5, Tenths: 2850}}}}}},
		{{1, "Workout A", []lift{{"Squat", fives(2250)}, {"Bench press", fives(1550)}}}, {3, "Workout B", []lift{{"Squat", fives(2300)}, {"Deadlift", []set{{Reps: 5, Tenths: 2950}}}}}},
		{{1, "Workout A", []lift{{"Squat", fives(2350)}, {"Bench press", fives(1600)}, {"Plank", []set{{Seconds: 45}, {Seconds: 45}, {Seconds: 40}}}}}, {3, "Workout B", []lift{{"Squat", fives(2400)}, {"Deadlift", []set{{Reps: 5, Tenths: 3050}}}}}},
		{{1, "Workout A", []lift{{"Squat", warm(fives(2450), set{Reps: 5, Tenths: 450}, set{Reps: 5, Tenths: 950}, set{Reps: 3, Tenths: 1450})}, {"Bench press", warm(fives(1650), set{Reps: 5, Tenths: 450}, set{Reps: 3, Tenths: 950})}}}},
	},
}, {
	name: "Jo",
	plan: []planDay{{Weekday: 1, Kind: kindRun}, {Weekday: 4, Kind: kindRun}, {Weekday: 2, Kind: kindLift}, {Weekday: 5, Kind: kindLift}, {Weekday: 6, Kind: kindLift}},
	regulars: []sampleRegular{
		{name: "Lunch run", kind: kindRun, miles: 400},
		{name: "Short run", kind: kindRun, miles: 250},
		{name: "Upper", kind: kindLift, lifts: []regularLift{
			{Exercise: "Overhead press", Sets: 5, Reps: 5, Tenths: 800, StepTenths: 25, Equipment: equipmentBarbell},
			{Exercise: "Row", Sets: 5, Reps: 5, Tenths: 1200, StepTenths: 50, Equipment: equipmentDumbbell},
		}},
		{name: "Lower", kind: kindLift, lifts: []regularLift{{Exercise: "Squat", Sets: 5, Reps: 5, Tenths: 1700, StepTenths: 50, Equipment: equipmentBarbell}}},
	},
	named: []sampleNamed{{1, kindRun, "Lunch run"}, {4, kindRun, "Short run"}, {2, kindLift, "Upper"}, {5, kindLift, "Lower"}},
	runs: [weeks][]sampleRun{
		{{1, 350, 584, ""}, {4, 250, 590, ""}},
		{{1, 375, 578, ""}},
		{{1, 400, 571, ""}, {4, 250, 581, "Windy."}},
		{{1, 400, 566, ""}, {4, 250, 574, ""}},
		{{1, 410, 562, ""}},
		{{1, 400, 558, ""}},
	},
	lifts: [weeks][]sampleLift{
		{{2, "Upper", []lift{{"Overhead press", fives(700)}, {"Row", fives(950)}}}, {5, "Lower", []lift{{"Squat", fives(1500)}}}},
		{{2, "Upper", []lift{{"Overhead press", fives(700)}, {"Row", fives(1000)}}}, {5, "Lower", []lift{{"Squat", fives(1550)}}}},
		{{2, "Upper", []lift{{"Overhead press", fives(725)}, {"Row", fives(1050)}}}, {5, "Lower", []lift{{"Squat", warm(fives(1600), set{Reps: 5, Tenths: 450}, set{Reps: 3, Tenths: 950})}}}},
		{{2, "Upper", []lift{{"Overhead press", fives(750)}, {"Row", fives(1100)}}}, {5, "Lower", []lift{{"Squat", fives(1650)}}}},
		{{2, "Upper", []lift{{"Overhead press", fives(800)}, {"Row", fives(1150)}}}, {5, "Lower", []lift{{"Squat", fives(1700)}}}, {6, "Arms", []lift{{"Curl", []set{{Reps: 10, Tenths: 300}, {Reps: 10, Tenths: 300}, {Reps: 8, Tenths: 350}}}}}},
		{{2, "Upper", []lift{{"Overhead press", fives(800)}, {"Row", fives(1200)}}}},
	},
}}

// Seed writes the two parents' plans and six weeks of training, up to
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
		made := map[string]int64{}
		for _, r := range p.regulars {
			got, err := createRegular(ctx, env.DB, regular{PersonID: id, Name: r.name, Kind: r.kind, HundredthMiles: milesOf(r.miles), Lifts: r.lifts}, at)
			if err != nil {
				return fmt.Errorf("fitness: seed regular: %w", err)
			}
			made[r.name] = got.ID
		}
		plan := withPerson(p.plan, id)
		for i := range plan {
			for _, n := range p.named {
				if n.weekday == plan[i].Weekday && n.kind == plan[i].Kind {
					regularID := made[n.regular]
					plan[i].RegularID = &regularID
				}
			}
		}
		if err := replacePlan(ctx, env.DB, id, plan); err != nil {
			return fmt.Errorf("fitness: seed plan: %w", err)
		}
		for i := range p.runs {
			monday := env.W.AddDays(7 * (i - (weeks - 1)))
			for _, r := range p.runs[i] {
				splits, seconds := splitsOf(r)
				if err := seedWorkout(ctx, env, newWorkout{
					PersonID: id, Day: monday.AddDays(r.weekday - 1), Kind: kindRun, HundredthMiles: &r.miles, Seconds: &seconds,
					Splits: splits, Note: r.note, RegularID: planned(p.named, made, r.weekday, kindRun),
				}, at); err != nil {
					return err
				}
			}
			for _, o := range p.others[i] {
				secs := o.minutes * 60
				if err := seedWorkout(ctx, env, newWorkout{
					PersonID: id, Day: monday.AddDays(o.weekday - 1), Kind: kindOther, Title: o.name, Note: o.note,
					Seconds: &secs, CountsTowardPlan: o.counts,
				}, at); err != nil {
					return err
				}
			}
			for _, l := range p.lifts[i] {
				if err := seedWorkout(ctx, env, newWorkout{
					PersonID: id, Day: monday.AddDays(l.weekday - 1), Kind: kindLift, Title: l.title, Lifts: l.lifts, RegularID: planned(p.named, made, l.weekday, kindLift),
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

// milesOf is a planned distance, or none for 0.
func milesOf(n int) *int {
	if n == 0 {
		return nil
	}
	return &n
}

// planned is the regular workout the plan names for a weekday and kind, as a
// seeded workout of that day says it is.
func planned(named []sampleNamed, made map[string]int64, weekday int, kind string) *int64 {
	for _, n := range named {
		if n.weekday == weekday && n.kind == kind {
			id := made[n.regular]
			return &id
		}
	}
	return nil
}
