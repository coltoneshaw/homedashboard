package fitness

import (
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

// The two kinds of session.
const (
	kindRun   = "run"
	kindLift  = "lift"
	kindOther = "other"
)

// score is how many sessions a plan has in a week and how many of them
// were met. A session is met by any workout of its kind that week, so a
// run on Wednesday covers Tuesday's planned run, and a workout past what
// the plan asks for raises nothing. An other session that counts toward the
// plan stands in for one planned session of its own day (see standIns).
func score(plan []planDay, workouts []workout) (planned, done int) {
	stood := standIns(plan, workouts)
	for _, kind := range []string{kindRun, kindLift} {
		want := 0
		for _, p := range plan {
			if p.Kind == kind {
				want++
			}
		}
		did := stood[kind]
		for i := range workouts {
			if workouts[i].Kind == kind {
				did++
			}
		}
		planned += want
		done += min(want, did)
	}
	return planned, done
}

// standIns is how many planned sessions of each kind the week's other
// sessions that count toward the plan stand in for. Each stands in for one
// planned session of its own day, a run before a lift, and only one no real
// workout of that kind that day meets and no other already stands in for:
// a day already met adds nothing, and a day with no planned session has
// nothing to stand in for. Whatever the plan asks, an other session is still
// a day worked out.
func standIns(plan []planDay, workouts []workout) map[string]int {
	stood := map[string]int{}
	taken := map[string]bool{}
	for i := range workouts {
		o := workouts[i]
		if o.Kind != kindOther || !o.CountsTowardPlan {
			continue
		}
		for _, kind := range plannedKinds(plan, o.Day.Weekday()) {
			key := o.Day.String() + kind
			if taken[key] || metThatDay(workouts, o.Day, kind) {
				continue
			}
			taken[key] = true
			stood[kind]++
			break
		}
	}
	return stood
}

// metThatDay says whether a real workout of a kind was done on a day.
func metThatDay(workouts []workout, day dates.Date, kind string) bool {
	return slices.ContainsFunc(workouts, func(w workout) bool { return w.Day == day && w.Kind == kind })
}

// onPace is whether the sessions done are at least the plan's share of the
// week so far: two of three by Thursday. A week that is over asks for all
// of it, and one that has not begun asks for none. A week with nothing
// planned is a rest week, which is not on pace or behind.
func onPace(planned, done int, week, today dates.Date) bool {
	if planned == 0 {
		return false
	}
	elapsed := 7
	switch {
	case today.Before(week):
		elapsed = 0
	case today.Sub(week) < 7:
		elapsed = today.Weekday()
	}
	return done*7 >= planned*elapsed
}

// paceSeconds is seconds per mile of a run, rounded to the second.
func paceSeconds(hundredthMiles, seconds int) int {
	return (seconds*100 + hundredthMiles/2) / hundredthMiles
}

// runMiles adds the miles run in a week, in hundredths.
func runMiles(workouts []workout) int {
	total := 0
	for i := range workouts {
		if workouts[i].Kind == kindRun && workouts[i].HundredthMiles != nil {
			total += *workouts[i].HundredthMiles
		}
	}
	return total
}

// plannedKinds are the kinds a plan asks for on a weekday, a run before a
// lift.
func plannedKinds(plan []planDay, weekday int) []string {
	kinds := []string{}
	for _, p := range plan {
		if p.Weekday == weekday {
			kinds = append(kinds, p.Kind)
		}
	}
	slices.Sort(kinds)
	slices.Reverse(kinds)
	return kinds
}
