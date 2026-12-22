package goals

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

func TestOfferIsFoundByKeyFromWhatServicesOffer(t *testing.T) {
	t.Parallel()
	alone := New(home.Deps{})
	if _, ok := alone.offer("example.waterings"); ok {
		t.Fatal("a service built alone has no offers")
	}
	svc := New(home.Deps{Src: &home.Sources{GoalOffers: []home.GoalOffer{
		{Key: "example.waterings", Hand: home.GoalHandBeside}, {Key: "example.other"},
	}}})
	got, ok := svc.offer("example.waterings")
	if !ok || got.Hand != home.GoalHandBeside {
		t.Fatalf("got %+v, %v", got, ok)
	}
	if _, ok := svc.offer("example.missing"); ok {
		t.Fatal("an offer nobody declared was found")
	}
	if _, ok := svc.registry().Get("count"); !ok {
		t.Fatal("the registry holds the built-in types")
	}
	if _, ok := svc.registry().Get("example.waterings"); ok {
		t.Fatal("the registry holds no offered type")
	}
}

func TestSourceStateAnswersWhatWasStored(t *testing.T) {
	t.Parallel()
	svc := New(home.Deps{Src: &home.Sources{GoalOffers: []home.GoalOffer{
		{Key: "example.waterings", Hand: home.GoalHandBeside},
	}}})
	if got, err := svc.sourceState(t.Context(), goalRow{}, nil); err != nil || got != nil {
		t.Fatalf("a built-in goal has no source: %+v, %v", got, err)
	}
	got, err := svc.sourceState(t.Context(), goalRow{}, &sourceRow{
		OfferKey: "example.waterings", Module: "example", State: "partial", StateDetail: "1 of 2 gone",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.State != "partial" || got.Detail != "1 of 2 gone" || got.Hand != home.GoalHandBeside || got.Module != "example" {
		t.Fatalf("got %+v", got)
	}
	gone, err := svc.sourceState(t.Context(), goalRow{}, &sourceRow{OfferKey: "example.old", Module: "example", State: "ok"})
	if err != nil || gone.Hand != home.GoalHandNone {
		t.Fatalf("an offer that is gone takes no hand entry: %+v, %v", gone, err)
	}
}

func TestTheSkeletonDoesNothingYet(t *testing.T) {
	t.Parallel()
	svc := New(home.Deps{})
	if jobs := svc.Jobs(); len(jobs) != 0 {
		t.Fatalf("jobs: %v", jobs)
	}
	if err := svc.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := svc.Handle(t.Context(), eventOf("goal.changed")); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.readSource(t.Context(), 1, home.GoalOffer{}); err == nil {
		t.Fatal("the copy is not built and must say so")
	}
}

func eventOf(kind string) events.Event { return events.Event{Type: kind} }
