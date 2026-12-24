package fitness

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
)

func TestOnPace(t *testing.T) {
	t.Parallel()
	week := dates.MustParse("2026-12-14")
	for _, tc := range []struct {
		name          string
		planned, done int
		today         dates.Date
		want          bool
	}{
		{"nothing planned is a rest week", 0, 0, week, false},
		{"nothing done on Monday is behind", 3, 0, week, false},
		{"two of three by Thursday", 3, 2, week.AddDays(3), true},
		{"one of three by Thursday", 3, 1, week.AddDays(3), false},
		{"all of three on Sunday", 3, 3, week.AddDays(6), true},
		{"two of three on Sunday", 3, 2, week.AddDays(6), false},
		{"a week that is over asks for all of it", 3, 2, week.AddDays(7), false},
		{"a week that is over, all done", 3, 3, week.AddDays(20), true},
		{"a week that has not begun asks for none", 3, 0, week.AddDays(-1), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := onPace(tc.planned, tc.done, week, tc.today); got != tc.want {
				t.Errorf("onPace(%d, %d) = %v, want %v", tc.planned, tc.done, got, tc.want)
			}
		})
	}
}

func TestPaceSeconds(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ miles, seconds, want int }{
		{100, 600, 600}, {300, 2700, 900}, {310, 2790, 900}, {50, 301, 602}, {301, 2760, 917},
	} {
		if got := paceSeconds(tc.miles, tc.seconds); got != tc.want {
			t.Errorf("paceSeconds(%d, %d) = %d, want %d", tc.miles, tc.seconds, got, tc.want)
		}
	}
}

// An other session is always a day worked out; one that counts toward the
// plan stands in for one planned session of its own day, a run before a lift,
// and for nothing a real workout of that day already meets.
func TestScoreWithOtherSessions(t *testing.T) {
	t.Parallel()
	mon := dates.MustParse("2026-12-14")
	plan := func(days ...planDay) []planDay { return days }
	run := func(w int) planDay { return planDay{Weekday: w, Kind: kindRun} }
	lft := func(w int) planDay { return planDay{Weekday: w, Kind: kindLift} }
	other := func(offset int, counts bool) workout {
		return workout{Kind: kindOther, Day: mon.AddDays(offset), CountsTowardPlan: counts}
	}
	real := func(kind string, offset int) workout { return workout{Kind: kind, Day: mon.AddDays(offset)} }
	for _, tc := range []struct {
		name          string
		plan          []planDay
		workouts      []workout
		planned, done int
	}{
		{"counts on, a planned run and lift the same day: the run first", plan(run(2), lft(2)), []workout{other(1, true)}, 2, 1},
		{"two that count the same day take the run and the lift", plan(run(2), lft(2)), []workout{other(1, true), other(1, true)}, 2, 2},
		{"a third on the same day has nothing left", plan(run(2), lft(2)), []workout{other(1, true), other(1, true), other(1, true)}, 2, 2},
		{"counts on, a real run already that day: adds nothing for the run, stands in for the lift", plan(run(2), lft(2)), []workout{real(kindRun, 1), other(1, true)}, 2, 2},
		{"counts on, the only planned session already met by a real run that day: adds nothing", plan(run(2)), []workout{real(kindRun, 1), other(1, true)}, 1, 1},
		{"counts on, the planned run met by a real run on another day: still one", plan(run(2), run(4)), []workout{real(kindRun, 2), other(1, true)}, 2, 2},
		{"counts on, no plan that day: does nothing", plan(run(4)), []workout{other(1, true)}, 1, 0},
		{"counts off: nothing met", plan(run(2)), []workout{other(1, false)}, 1, 0},
		{"counts on, another day's plan: not met", plan(run(3)), []workout{other(1, true)}, 1, 0},
		{"counts on, a rest week", nil, []workout{other(1, true)}, 0, 0},
		{"an other never raises past the plan", plan(run(2)), []workout{other(1, true), other(1, true)}, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			planned, done := score(tc.plan, tc.workouts)
			if planned != tc.planned || done != tc.done {
				t.Errorf("score = %d of %d, want %d of %d", done, planned, tc.done, tc.planned)
			}
		})
	}
}
