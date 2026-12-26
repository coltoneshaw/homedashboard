package events

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
)

var testAt = time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)

type recordingSink struct {
	got []Event
	err error
}

func (s *recordingSink) Handle(_ context.Context, e Event) error {
	s.got = append(s.got, e)
	return s.err
}

func TestPublishFansOutToSinksAndSubscribers(t *testing.T) {
	t.Parallel()
	bus := NewBus(clock.Fixed(testAt), nil)
	failing := &recordingSink{err: errors.New("queue is down")}
	healthy := &recordingSink{}
	bus.AddSink(failing)
	bus.AddSink(healthy)

	first, cancelFirst := bus.Subscribe()
	second, cancelSecond := bus.Subscribe()
	defer cancelFirst()
	defer cancelSecond()

	bus.Publish(t.Context(), Event{Type: "chore.completed", Topics: []string{"todos", "stars"}})

	// A failing sink does not stop the next one, or the subscribers.
	if len(failing.got) != 1 || len(healthy.got) != 1 {
		t.Fatalf("sinks saw %d and %d events, want 1 each", len(failing.got), len(healthy.got))
	}
	for name, ch := range map[string]<-chan Event{"first": first, "second": second} {
		select {
		case e := <-ch:
			if e.Type != "chore.completed" || len(e.Topics) != 2 {
				t.Errorf("%s subscriber got %+v", name, e)
			}
			if !e.At.Equal(testAt) {
				t.Errorf("%s: At = %v, want the bus clock's time", name, e.At)
			}
			if e.ID != healthy.got[0].ID {
				t.Errorf("%s: sinks and subscribers saw different IDs", name)
			}
		default:
			t.Errorf("%s subscriber got nothing", name)
		}
	}
}

func TestPublishSetsAnIDOnlyWhenMissing(t *testing.T) {
	t.Parallel()
	bus := NewBus(clock.Fixed(testAt), nil)
	sink := &recordingSink{}
	bus.AddSink(sink)

	bus.Publish(t.Context(), Event{Type: "a"})
	bus.Publish(t.Context(), Event{Type: "b"})
	bus.Publish(t.Context(), Event{ID: "given", Type: "c"})

	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if !uuid.MatchString(sink.got[0].ID) || !uuid.MatchString(sink.got[1].ID) {
		t.Fatalf("IDs are not version 4 UUIDs: %q %q", sink.got[0].ID, sink.got[1].ID)
	}
	if sink.got[0].ID == sink.got[1].ID {
		t.Fatal("two events share an ID")
	}
	if sink.got[2].ID != "given" {
		t.Fatalf("a given ID was replaced with %q", sink.got[2].ID)
	}
}

func TestASlowSubscriberIsDroppedAndTheRestCarryOn(t *testing.T) {
	t.Parallel()
	bus := NewBus(clock.Fixed(testAt), nil)
	slow, cancelSlow := bus.Subscribe()
	fast, cancelFast := bus.Subscribe()
	defer cancelFast()

	// The fast subscriber reads as events arrive; the slow one never does.
	const total = subscriberBuffer + 5
	for range total {
		bus.Publish(t.Context(), Event{Type: "tick"})
		<-fast
	}

	// The slow subscriber keeps what fitted in its buffer, then finds the
	// channel closed.
	n := 0
	for range slow {
		n++
	}
	if n != subscriberBuffer {
		t.Fatalf("slow subscriber read %d events before the close, want %d", n, subscriberBuffer)
	}

	// Canceling a subscription the bus already dropped must not panic.
	cancelSlow()
	cancelSlow()

	// The fast subscriber is still subscribed.
	bus.Publish(t.Context(), Event{Type: "after"})
	select {
	case e := <-fast:
		if e.Type != "after" {
			t.Fatalf("got %q", e.Type)
		}
	default:
		t.Fatal("the fast subscriber stopped receiving")
	}
}

func TestCancelStopsDelivery(t *testing.T) {
	t.Parallel()
	bus := NewBus(clock.Fixed(testAt), nil)
	ch, cancel := bus.Subscribe()
	cancel()
	bus.Publish(t.Context(), Event{Type: "after"})
	if _, open := <-ch; open {
		t.Fatal("a canceled subscription still received an event")
	}
}

// Under Quiet an event reaches the sinks and the screens without its Data and
// marked Private, so no webhook, push or mail carries it.
func TestQuietKeepsAnEventInsideTheHouse(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		quiet       bool
		wantData    bool
		wantPrivate bool
	}{
		{name: "ordinary", wantData: true},
		{name: "quiet", quiet: true, wantPrivate: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			b := NewBus(clock.Fixed(testAt), nil)
			sink := &recordingSink{}
			b.AddSink(sink)
			ctx := t.Context()
			if tc.quiet {
				ctx = Quiet(ctx)
			}
			if IsQuiet(ctx) != tc.quiet {
				t.Fatalf("IsQuiet %v, want %v", IsQuiet(ctx), tc.quiet)
			}
			b.Publish(ctx, Event{Type: "notice.raised", Topics: []string{"notices"}, Data: "body"})
			if len(sink.got) != 1 {
				t.Fatalf("the sink heard %d events, want 1", len(sink.got))
			}
			e := sink.got[0]
			if (e.Data != nil) != tc.wantData || e.Private != tc.wantPrivate || len(e.Topics) != 1 {
				t.Errorf("got %+v", e)
			}
		})
	}
}
