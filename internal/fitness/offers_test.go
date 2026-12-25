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
		if !o.AudienceLocked || o.Audience != home.GoalAudienceParents {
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
