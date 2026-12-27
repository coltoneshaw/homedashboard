package fitness_test

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/fitness"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/home/offertest"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Both offers hold the read contract over runs and lifts written through the
// endpoint, and read in miles and in days.
func TestTheOffersHoldTheContract(t *testing.T) {
	t.Parallel()
	env := world(t, 5)
	parent := env.AsParent(t)
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	logAs(t, parent, runOf(alex, day(0), 310, 2790))
	logAs(t, parent, runOf(alex, day(2), 250, 2000))
	logAs(t, parent, liftOf(alex, day(2), "Squat", 2250))
	logAs(t, parent, runOf(jo, day(1), 400, 3600))
	logAs(t, parent, wire.FitnessWorkoutInput{PersonID: alex, Day: day(3), Kind: "other", Title: "Yoga", Minutes: 45})

	offers := fitness.New(env.Modules.Deps().For("fitness")).GoalOffers()
	if len(offers) != 2 || offers[0].Key != "fitness.miles" || offers[1].Key != "fitness.workouts" {
		t.Fatalf("offers = %d, want fitness.miles and fitness.workouts", len(offers))
	}
	from, to := dates.MustParse(day(0)), dates.MustParse(day(4))
	for _, o := range offers {
		offertest.Contract(t, o, home.GoalAsk{People: []int64{alex}, From: from, To: to})
		if o.Goal != home.OutputGoalLocked {
			t.Errorf("%s may be made into a goal others see", o.Key)
		}
	}

	got, err := offers[0].Read(t.Context(), home.GoalAsk{People: []int64{alex}, From: from, To: to})
	if err != nil {
		t.Fatal(err)
	}
	var miles quantity.Quantity
	for _, r := range got.Readings {
		if r.PersonID != alex {
			t.Errorf("a reading of person %d was sent for %d", r.PersonID, alex)
		}
		miles += r.Value
	}
	if len(got.Readings) != 2 || miles != quantity.Quantity(5600) {
		t.Errorf("miles: %d readings adding to %d, want 2 adding to 5600 (5.6 miles)", len(got.Readings), miles)
	}

	days, err := offers[1].Read(t.Context(), home.GoalAsk{People: []int64{alex, jo}, From: from, To: to})
	if err != nil {
		t.Fatal(err)
	}
	if len(days.Readings) != 5 {
		t.Errorf("workouts: %d readings, want 5 (an other session counts, and adds no miles)", len(days.Readings))
	}
	if _, err := offers[0].Read(t.Context(), home.GoalAsk{People: []int64{alex}, From: from, To: from.AddDays(home.GoalAskMaxDays)}); err == nil {
		t.Error("a range past the most Goals asks for was answered")
	}
}

// Miles and days worked out add up over each window, in the household's
// time, and a person with nothing in a window has no number, not a zero.
func TestMilesAndDaysAddUpOverAWindow(t *testing.T) {
	t.Parallel()
	env := world(t, 5) // Friday 2026-12-18; the week began Monday 12-14
	parent := env.AsParent(t)
	alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
	logAs(t, parent, runOf(alex, "2025-12-20", 100, 900))
	logAs(t, parent, runOf(alex, day(-14), 50, 450)) // 11-30: last month
	logAs(t, parent, runOf(alex, day(-10), 200, 1800))
	logAs(t, parent, runOf(alex, day(0), 310, 2790))
	logAs(t, parent, runOf(alex, day(2), 250, 2000))
	logAs(t, parent, liftOf(alex, day(2), "Squat", 2250))
	logAs(t, parent, runOf(alex, day(4), 100, 900))
	logAs(t, parent, runOf(jo, day(-10), 400, 3600))

	offers := fitness.New(env.Modules.Deps().For("fitness")).GoalOffers()
	deps := env.Modules.Deps()
	cases := []struct {
		name   string
		offer  int
		person int64
		window string
		want   quantity.Quantity
		empty  bool
	}{
		{"miles today", 0, alex, home.WindowToday, quantity.Whole(1), false},
		{"miles this week", 0, alex, home.WindowWeek, quantity.Whole(6) + quantity.Whole(60)/100, false},
		{"miles this month", 0, alex, home.WindowMonth, quantity.Whole(8) + quantity.Whole(60)/100, false},
		{"miles this year", 0, alex, home.WindowYear, quantity.Whole(9) + quantity.Whole(10)/100, false},
		{"days today", 1, alex, home.WindowToday, quantity.Whole(1), false},
		{"days this week", 1, alex, home.WindowWeek, quantity.Whole(3), false},
		{"days this month", 1, alex, home.WindowMonth, quantity.Whole(4), false},
		{"days this year", 1, alex, home.WindowYear, quantity.Whole(5), false},
		{"another person's week", 0, jo, home.WindowWeek, 0, true},
		{"another person's month", 0, jo, home.WindowMonth, quantity.Whole(4), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := home.NowOver(t.Context(), deps, &offers[c.offer].Output, home.NowAsk{Person: c.person}, c.window)
			if err != nil {
				t.Fatal(err)
			}
			if c.empty {
				if got.Standing != home.NowEmpty || got.Value != 0 {
					t.Errorf("got %+v, want empty", got)
				}
				return
			}
			if got.Standing != home.NowOK || got.Value != c.want {
				t.Errorf("got %v (%s), want %v", got.Value, got.Standing, c.want)
			}
		})
	}
}

// A goal's numbers are current unless the Strava of someone asked about is
// failing: then they are as of the last time it answered. Someone who never
// connected Strava logs by hand, so their numbers are always current.
func TestAGoalReadIsAsOfTheirStrava(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		connect bool
		fail    bool
		askJo   bool // ask about Jo, who has no Strava, while Alex's fails
		current bool
	}{
		{name: "no Strava", current: true},
		{name: "Strava answering", connect: true, current: true},
		{name: "Strava failing", connect: true, fail: true},
		{name: "someone else's Strava failing", connect: true, fail: true, askJo: true, current: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := world(t, 5)
			ctx := t.Context()
			alex, jo := env.Person(t, "Alex").ID, env.Person(t, "Jo").ID
			if tc.connect {
				acct, err := env.DB.IntegrationAccountSave(ctx, fitness.Strava, alex, "sealed", "read", false)
				if err != nil {
					t.Fatal(err)
				}
				if err := env.DB.IntegrationAccountChecked(ctx, acct.ID, "", ""); err != nil {
					t.Fatal(err)
				}
				if tc.fail {
					if err := env.DB.IntegrationAccountChecked(ctx, acct.ID, "down", ""); err != nil {
						t.Fatal(err)
					}
				}
			}
			who := alex
			if tc.askJo {
				who = jo
			}
			offers := fitness.New(env.Modules.Deps().For("fitness")).GoalOffers()
			d := dates.MustParse(day(0))
			got, err := offers[0].Read(ctx, home.GoalAsk{People: []int64{who}, From: d, To: d})
			if err != nil {
				t.Fatal(err)
			}
			if got.AsOf.IsZero() != tc.current || got.AsOfFrom != "Strava" {
				t.Errorf("as of %v from %q, want current %v from Strava", got.AsOf, got.AsOfFrom, tc.current)
			}
		})
	}
}
