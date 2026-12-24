package httpapi

import (
	"testing"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/events"
)

// A change on one copy reaches the streams of the other, and who may hear it
// holds across copies: a parents-only event never reaches a kid's stream on
// the other copy.
func TestAnEventOnOneCopyReachesStreamsOnTheOtherForTheRightPeople(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// reader signs the reader in on copy B.
		reader func(t *testing.T, a, b *apitest.Env) *apitest.Client
		// event is published on copy A before one for everyone.
		event func(a *apitest.Env, t *testing.T) events.Event
		heard bool
	}{
		{"for everyone, a kid", asKid("Fi"), everyone, true},
		{"parents only, a parent", asParent, parentsOnly, true},
		{"parents only, a kid", asKid("Fi"), parentsOnly, false},
		{"for Fi, Fi", asKid("Fi"), forPerson("Fi"), true},
		{"for Fi, Wren", asKid("Wren"), forPerson("Fi"), false},
		{"for Fi, a parent", asParent, forPerson("Fi"), true},
		{"for parents alone, a kid", asKid("Fi"), func(*apitest.Env, *testing.T) events.Event {
			return events.Event{Type: "x.private", Topics: []string{"x"}, People: []int64{}}
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ts := newTestServer(t)
			b := ts.Twin(t)
			messages := stream(t, tt.reader(t, ts.Env, b), b.URL)
			if hello := next(t, messages); hello.event != "hello" {
				t.Fatalf("first message %+v", hello)
			}
			// The first event may be held back, the second never is: what
			// arrives first says whether the first came.
			ts.Bus.Publish(t.Context(), tt.event(ts.Env, t))
			ts.Bus.Publish(t.Context(), events.Event{Type: "all.done", Topics: []string{"all"}, Data: "never sent"})
			first := next(t, messages)
			if tt.heard {
				if first.event != "change" || contains(first.data, "all.done") {
					t.Fatalf("the reader was not told first: %+v", first)
				}
				first = next(t, messages)
			}
			if first.event != "change" || !contains(first.data, "all.done") {
				t.Fatalf("the event for everyone: %+v", first)
			}
			if contains(first.data, "never sent") {
				t.Fatalf("the event's data crossed: %+v", first)
			}
		})
	}
}

func asKid(name string) func(t *testing.T, a, b *apitest.Env) *apitest.Client {
	return func(t *testing.T, a, b *apitest.Env) *apitest.Client { return b.AsPerson(t, a.Person(t, name).ID) }
}

func asParent(t *testing.T, _, b *apitest.Env) *apitest.Client { return b.AsParent(t) }

func everyone(*apitest.Env, *testing.T) events.Event {
	return events.Event{Type: "x.open", Topics: []string{"x"}}
}

func parentsOnly(*apitest.Env, *testing.T) events.Event {
	return events.Event{Type: "x.parents", Topics: []string{"x"}, Parents: true}
}

func forPerson(name string) func(*apitest.Env, *testing.T) events.Event {
	return func(a *apitest.Env, t *testing.T) events.Event {
		return events.Event{Type: "x.person", Topics: []string{"x"}, People: []int64{a.Person(t, name).ID}}
	}
}
