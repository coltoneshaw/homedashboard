package offertest_test

import (
	"errors"
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/home/offertest"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
)

func aFakeOffer() home.GoalOffer {
	return home.GoalOffer{
		Key: "fake.walks", Label: "Walks", Shape: home.GoalShapeTotal, Direction: home.GoalAtLeast,
		Counting: home.GoalCountDays, Unit: home.GoalUnit{Kind: "count", Label: "walks", Step: quantity.Whole(1)},
		For:    []string{home.GoalForPeople},
		Hand:   home.GoalHandBeside,
		Fields: []home.GoalField{{Key: "route", Label: "Route", Kind: home.GoalFieldOne}},
	}
}

func TestFakePassesTheContract(t *testing.T) {
	t.Parallel()
	f := offertest.NewFake(aFakeOffer())
	for _, n := range []int{2, 6, 9} {
		day := dates.New(2027, 3, n)
		f.Set(home.GoalReading{Ref: "day:" + day.String(), On: day, Value: quantity.Whole(1), PersonID: 7})
	}
	f.Since(dates.New(2027, 1, 1))
	offer := f.GoalOffers()[0]
	offertest.Contract(t, offer, home.GoalAsk{People: []int64{7}, From: dates.New(2027, 3, 1), To: dates.New(2027, 3, 10)})
}

func TestFakeAnswersWhatItWasGiven(t *testing.T) {
	t.Parallel()
	f := offertest.NewFake(aFakeOffer())
	offer := f.GoalOffers()[0]
	day := dates.New(2027, 3, 2)
	f.Set(home.GoalReading{Ref: "a", On: day, Value: 1000})
	f.Set(home.GoalReading{Ref: "a", On: day, Value: 2000}) // replaces
	f.Set(home.GoalReading{Ref: "b", On: day, Value: 3000})
	ask := home.GoalAsk{People: []int64{0}, From: day, To: day}
	got, err := offer.Read(t.Context(), ask)
	if err != nil || len(got.Readings) != 2 || got.Readings[0].Value != 2000 {
		t.Fatalf("read: %+v, %v", got, err)
	}
	f.Remove("a")
	if got, _ = offer.Read(t.Context(), ask); len(got.Readings) != 1 {
		t.Fatalf("after Remove: %+v", got)
	}
	boom := errors.New("boom")
	f.FailNext(boom)
	if _, err := offer.Read(t.Context(), ask); !errors.Is(err, boom) {
		t.Fatalf("FailNext: %v", err)
	}
	if _, err := offer.Read(t.Context(), ask); err != nil {
		t.Fatalf("FailNext failed twice: %v", err)
	}
	if f.Reads() != 4 {
		t.Fatalf("Reads = %d, want 4", f.Reads())
	}
	f.State(home.GoalSourceState{State: home.GoalSourcePartial, Detail: "one has gone"})
	if got, _ = offer.Read(t.Context(), ask); got.State.State != home.GoalSourcePartial {
		t.Fatalf("State: %+v", got.State)
	}
	f.Choices("route", home.GoalChoice{Value: "x", Label: "X"})
	if list, _ := offer.Fields[0].Choices(t.Context()); len(list) != 1 {
		t.Fatalf("Choices: %v", list)
	}
	if _, ok, _ := offer.Suggest(t.Context(), nil); ok {
		t.Fatal("a fake with no suggestion suggested one")
	}
	f.Suggest(quantity.Whole(5))
	if q, ok, _ := offer.Suggest(t.Context(), nil); !ok || q != quantity.Whole(5) {
		t.Fatalf("Suggest: %v %v", q, ok)
	}
}
