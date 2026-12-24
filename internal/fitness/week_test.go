package fitness_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A planned session is met by any workout of its kind that week: a make-up
// run covers the day it was planned for, and extras raise nothing. On pace
// is done times 7 against planned times the weekday number.
func TestTheWeekCountsWhatWasMet(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		weekday int // the day of the week it is, 1 for Monday
		plan    []wire.FitnessPlanDay
		logs    []wire.FitnessWorkoutInput // days are offsets from Monday, made by the test
		offsets []int
		want    wire.FitnessPerson
		last    wire.FitnessLastWeek
	}{
		{
			name: "a week with nothing planned is a rest week", weekday: 3,
			want: wire.FitnessPerson{IsRestWeek: true},
		},
		{
			name: "two of three by Thursday is on pace", weekday: 4,
			plan:    []wire.FitnessPlanDay{planDay(2, "run"), planDay(4, "run"), planDay(6, "run")},
			logs:    []wire.FitnessWorkoutInput{{Kind: "run", HundredthMiles: 300, Seconds: 2700}, {Kind: "run", HundredthMiles: 200, Seconds: 1800}},
			offsets: []int{0, 2},
			want:    wire.FitnessPerson{Planned: 3, Done: 2, IsOnPace: true, HundredthMiles: 500},
		},
		{
			name: "one of three by Thursday is behind", weekday: 4,
			plan:    []wire.FitnessPlanDay{planDay(2, "run"), planDay(4, "run"), planDay(6, "run")},
			logs:    []wire.FitnessWorkoutInput{{Kind: "run", HundredthMiles: 300, Seconds: 2700}},
			offsets: []int{1},
			want:    wire.FitnessPerson{Planned: 3, Done: 1, HundredthMiles: 300},
		},
		{
			name: "a run on Wednesday covers Tuesday's", weekday: 3,
			plan:    []wire.FitnessPlanDay{planDay(2, "run")},
			logs:    []wire.FitnessWorkoutInput{{Kind: "run", HundredthMiles: 100, Seconds: 900}},
			offsets: []int{2},
			want:    wire.FitnessPerson{Planned: 1, Done: 1, IsOnPace: true, HundredthMiles: 100},
		},
		{
			name: "extra runs raise nothing", weekday: 5,
			plan: []wire.FitnessPlanDay{planDay(2, "run")},
			logs: []wire.FitnessWorkoutInput{
				{Kind: "run", HundredthMiles: 100, Seconds: 900}, {Kind: "run", HundredthMiles: 100, Seconds: 900}, {Kind: "run", HundredthMiles: 100, Seconds: 900},
			},
			offsets: []int{0, 1, 2},
			want:    wire.FitnessPerson{Planned: 1, Done: 1, IsOnPace: true, HundredthMiles: 300},
		},
		{
			name: "a run does not meet a lift", weekday: 7,
			plan:    []wire.FitnessPlanDay{planDay(1, "run"), planDay(1, "lift")},
			logs:    []wire.FitnessWorkoutInput{{Kind: "run", HundredthMiles: 100, Seconds: 900}, {Kind: "run", HundredthMiles: 100, Seconds: 900}},
			offsets: []int{0, 1},
			want:    wire.FitnessPerson{Planned: 2, Done: 1, HundredthMiles: 200},
		},
		{
			name: "last week is one number", weekday: 1,
			plan:    []wire.FitnessPlanDay{planDay(2, "run"), planDay(3, "run")},
			logs:    []wire.FitnessWorkoutInput{{Kind: "run", HundredthMiles: 100, Seconds: 900}},
			offsets: []int{-5},
			want:    wire.FitnessPerson{Planned: 2},
			last:    wire.FitnessLastWeek{Planned: 2, Done: 1},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, tc.weekday)
			parent := env.AsParent(t)
			alex := env.Person(t, "Alex").ID
			planAs(t, parent, alex, tc.plan...)
			for i, in := range tc.logs {
				in.PersonID, in.Day = alex, day(tc.offsets[i])
				logAs(t, parent, in)
			}
			got := getWeek(t, parent)
			if got.WeekOf != day(0) {
				t.Errorf("weekOf %s, want %s", got.WeekOf, day(0))
			}
			var me wire.FitnessPerson
			for _, p := range got.People {
				if p.PersonID == alex {
					me = p
				}
			}
			if me.Planned != tc.want.Planned || me.Done != tc.want.Done || me.IsRestWeek != tc.want.IsRestWeek ||
				me.IsOnPace != tc.want.IsOnPace || me.HundredthMiles != tc.want.HundredthMiles {
				t.Errorf("week = planned %d done %d rest %v onPace %v miles %d, want %+v",
					me.Planned, me.Done, me.IsRestWeek, me.IsOnPace, me.HundredthMiles, tc.want)
			}
			// The plan repeats, so a week with nothing done still had its sessions.
			last := tc.last
			if last == (wire.FitnessLastWeek{}) {
				last = wire.FitnessLastWeek{Planned: tc.want.Planned}
			}
			if me.LastWeek != last {
				t.Errorf("last week = %+v, want %+v", me.LastWeek, last)
			}
			if len(me.Days) != 7 || me.Days[0].Day != day(0) || me.Days[6].Day != day(6) {
				t.Fatalf("days = %+v, want Monday to Sunday", me.Days)
			}
			for i, d := range me.Days {
				if d.IsToday != (i == tc.weekday-1) {
					t.Errorf("day %d isToday = %v", i, d.IsToday)
				}
			}
		})
	}
}

// A day shows what was planned, then what was done, in the order it went,
// and a run carries its pace.
func TestADayShowsThePlanAndTheWork(t *testing.T) {
	t.Parallel()
	env := world(t, 3)
	parent := env.AsParent(t)
	alex := env.Person(t, "Alex").ID
	planAs(t, parent, alex, planDay(2, "lift"), planDay(2, "run"))
	logAs(t, parent, runOf(alex, day(1), 310, 2790))
	logAs(t, parent, liftOf(alex, day(1), "Squat", 2250))

	var tuesday wire.FitnessDay
	for _, p := range getWeek(t, parent).People {
		if p.PersonID == alex {
			tuesday = p.Days[1]
		}
	}
	if len(tuesday.Planned) != 2 || tuesday.Planned[0] != "run" || tuesday.Planned[1] != "lift" {
		t.Errorf("planned = %v, want run then lift", tuesday.Planned)
	}
	if len(tuesday.Workouts) != 2 || tuesday.Workouts[0].Kind != "run" || tuesday.Workouts[1].Kind != "lift" {
		t.Fatalf("workouts = %+v, want the run then the lift", tuesday.Workouts)
	}
	run, lift := tuesday.Workouts[0], tuesday.Workouts[1]
	if run.PaceSeconds == nil || *run.PaceSeconds != 900 {
		t.Errorf("pace = %v, want 900 seconds a mile", run.PaceSeconds)
	}
	if lift.TenthPoundsLifted == nil || *lift.TenthPoundsLifted != 2*5*2250 || lift.LiftCount == nil || *lift.LiftCount != 1 {
		t.Errorf("lift = %+v, want one exercise and 22500 tenth pounds lifted", lift)
	}
}

// The week can be asked for by any day in it.
func TestTheWeekCanBeAskedForByAnyDayInIt(t *testing.T) {
	t.Parallel()
	env := world(t, 1)
	parent := env.AsParent(t)
	got := weekOf(t, parent, day(-3))
	if got != day(-7) {
		t.Errorf("weekOf = %s, want %s", got, day(-7))
	}
}
