package events_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

var at = time.Date(2026, time.December, 24, 9, 0, 0, 0, time.UTC)

type sink struct {
	mu  sync.Mutex
	got []events.Event
}

func (s *sink) Handle(_ context.Context, e events.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.got = append(s.got, e)
	return nil
}

func (s *sink) all() []events.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]events.Event(nil), s.got...)
}

// next waits for one event, or says the channel closed.
func next(t *testing.T, ch <-chan events.Event) (e events.Event, open bool) {
	t.Helper()
	select {
	case e, open = <-ch:
		return e, open
	case <-time.After(5 * time.Second):
		t.Fatal("nothing within 5 seconds")
		return events.Event{}, false
	}
}

func quiet(t *testing.T, ch <-chan events.Event) {
	t.Helper()
	select {
	case e, open := <-ch:
		t.Fatalf("unexpected %+v (open %v)", e, open)
	case <-time.After(300 * time.Millisecond):
	}
}

// Two buses over one database are two copies of the app.
func twoCopies(t *testing.T) (a, b *events.Bus, sinkA, sinkB *sink) {
	t.Helper()
	db, address := storetest.OpenWithURL(t)
	other := openSecond(t, db, address)
	clk := clock.Fixed(at)
	a, b = events.NewBus(clk, nil), events.NewBus(clk, nil)
	sinkA, sinkB = &sink{}, &sink{}
	a.AddSink(sinkA)
	b.AddSink(sinkB)
	upA := a.Bridge(t.Context(), db, nil)
	upB := b.Bridge(t.Context(), other, nil)
	<-upA
	<-upB
	return a, b, sinkA, sinkB
}

func TestBridgeTellsTheOtherCopyWhatChangedButNotItsData(t *testing.T) {
	t.Parallel()
	a, b, sinkA, sinkB := twoCopies(t)
	onA, cancelA := a.Subscribe()
	onB, cancelB := b.Subscribe()
	defer cancelA()
	defer cancelB()

	a.Publish(t.Context(), events.Event{
		Type: "chore.completed", Topics: []string{"todos", "stars"}, Data: map[string]any{"secret": "Fi did the bins"},
		Parents: true, People: []int64{4, 7}, Subject: "homeassistant", Urgent: true,
	})

	got, _ := next(t, onB)
	if got.Type != "chore.completed" || strings.Join(got.Topics, ",") != "todos,stars" || !got.Parents ||
		len(got.People) != 2 || got.People[0] != 4 || got.People[1] != 7 {
		t.Fatalf("B heard %+v", got)
	}
	if got.Subject != "homeassistant" || !got.Urgent || !got.Remote {
		t.Fatalf("subject, urgent or remote mark lost: %+v", got)
	}
	if got.Data != nil {
		t.Fatalf("the event's data crossed to the other copy: %v", got.Data)
	}
	if heard := sinkB.all(); len(heard) != 1 || heard[0].Type != "chore.completed" || heard[0].Data != nil {
		t.Fatalf("B's sinks heard %+v, want the one event without its data", heard)
	}

	// A hears its own event once: the echo is ignored.
	if _, open := next(t, onA); !open {
		t.Fatal("A's stream closed")
	}
	quiet(t, onA)
	if n := len(sinkA.all()); n != 1 {
		t.Fatalf("A's sinks heard %d times, want 1", n)
	}
}

func TestBridgeKeepsAnEmptyAudienceDifferentFromNone(t *testing.T) {
	t.Parallel()
	a, b, _, _ := twoCopies(t)
	onB, cancel := b.Subscribe()
	defer cancel()

	tests := []struct {
		name    string
		people  []int64
		wantNil bool
	}{
		{"no mark", nil, true},
		{"parents alone", []int64{}, false},
	}
	for _, tt := range tests {
		a.Publish(t.Context(), events.Event{Type: "x", Topics: []string{"x"}, People: tt.people})
		got, _ := next(t, onB)
		if (got.People == nil) != tt.wantNil {
			t.Errorf("%s: People = %#v", tt.name, got.People)
		}
	}
}

func TestBridgeSendsAResyncForAnOversizeEvent(t *testing.T) {
	t.Parallel()
	a, b, _, sinkB := twoCopies(t)
	onB, cancel := b.Subscribe()
	defer cancel()

	a.Publish(t.Context(), events.Event{Type: "big", Topics: []string{strings.Repeat("t", 9000)}})

	// B's streams end, so every screen reconnects and refetches.
	if _, open := next(t, onB); open {
		t.Fatal("B's stream stayed open after a resync")
	}
	if n := len(sinkB.all()); n != 0 {
		t.Fatalf("B's sinks heard %d events for a resync", n)
	}
}

// fake is a transport the test controls.
type fake struct {
	mu       sync.Mutex
	sent     []string
	failSend error
	listens  chan func(string)
	fail     chan error
	// refuse makes Listen fail before it is ready, counting the tries.
	refuse     atomic.Bool
	tries      atomic.Int64
	slowNotify bool
}

func newFake() *fake { return &fake{listens: make(chan func(string), 8), fail: make(chan error, 8)} }

func (f *fake) Notify(ctx context.Context, _, payload string) error {
	if f.slowNotify {
		<-ctx.Done()
		return ctx.Err()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failSend != nil {
		return f.failSend
	}
	f.sent = append(f.sent, payload)
	return nil
}

func (f *fake) Listen(ctx context.Context, _ string, ready func(), fn func(string)) error {
	f.tries.Add(1)
	if f.refuse.Load() {
		return errors.New("connection refused")
	}
	ready()
	f.listens <- fn
	select {
	case err := <-f.fail:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (f *fake) sentNow() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.sent...)
}

func TestBridgeEndsStreamsWhenTheListenerDropsAndListensAgain(t *testing.T) {
	t.Parallel()
	f := newFake()
	bus := events.NewBusReconnecting(clock.Fixed(at), nil, 20*time.Millisecond)
	bus.Bridge(t.Context(), f, nil)
	<-f.listens
	ch, cancel := bus.Subscribe()
	defer cancel()

	f.fail <- errors.New("connection reset")
	if _, open := next(t, ch); open {
		t.Fatal("a stream stayed open after the listener dropped")
	}
	select {
	case <-f.listens:
	case <-time.After(5 * time.Second):
		t.Fatal("the listener did not connect again")
	}
}

func TestBridgeIgnoresWhatItDoesNotUnderstand(t *testing.T) {
	t.Parallel()
	f := newFake()
	bus := events.NewBus(clock.Fixed(at), nil)
	bus.Bridge(t.Context(), f, nil)
	hear := <-f.listens
	ch, cancel := bus.Subscribe()
	defer cancel()

	for _, payload := range []string{
		`{"v":2,"o":"other","t":"future.thing","p":["x"],"u":null}`,
		`{"o":"other","t":"no.version","p":["x"],"u":null}`,
		`not json`,
	} {
		hear(payload)
	}
	quiet(t, ch)
	hear(`{"v":1,"o":"other","t":"known","p":["x"],"u":null}`)
	if got, _ := next(t, ch); got.Type != "known" {
		t.Fatalf("heard %+v", got)
	}
}

func TestBridgeMakesUpAFailedMessageWithAResync(t *testing.T) {
	t.Parallel()
	f := newFake()
	f.failSend = errors.New("database down")
	bus := events.NewBusRetelling(clock.Fixed(at), nil, 50*time.Millisecond)
	bus.Bridge(t.Context(), f, nil)
	ch, cancel := bus.Subscribe()
	defer cancel()

	// The failure does not stop the local copy hearing it.
	bus.Publish(t.Context(), events.Event{Type: "x", Topics: []string{"x"}})
	if got, open := next(t, ch); !open || got.Type != "x" {
		t.Fatalf("local %+v %v", got, open)
	}
	time.Sleep(150 * time.Millisecond)
	if n := len(f.sentNow()); n != 0 {
		t.Fatalf("%d sent while down", n)
	}

	f.mu.Lock()
	f.failSend = nil
	f.mu.Unlock()
	deadline := time.Now().Add(5 * time.Second)
	for len(f.sentNow()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("no resync after the database came back")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if sent := f.sentNow(); len(sent) != 1 || !strings.Contains(sent[0], `"t":"resync"`) {
		t.Fatalf("sent %v", sent)
	}
	time.Sleep(150 * time.Millisecond)
	if n := len(f.sentNow()); n != 1 {
		t.Fatalf("the resync was sent %d times", n)
	}
}

// openSecond is a second pool on the database, as another copy has.
func openSecond(t *testing.T, _ *store.DB, address string) *store.DB {
	t.Helper()
	db, err := store.Open(t.Context(), address, nil, clock.Fixed(at))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

func TestBridgeThatCannotConnectEndsNoStreamAndSaysTroubleOnceThenRecovery(t *testing.T) {
	t.Parallel()
	f := newFake()
	f.refuse.Store(true)
	bus := events.NewBusReconnecting(clock.Fixed(at), nil, 5*time.Millisecond)
	var mu sync.Mutex
	var said []events.State
	ch, cancel := bus.Subscribe()
	defer cancel()
	ready := bus.Bridge(t.Context(), f, func(_ context.Context, s events.State, _ error) {
		mu.Lock()
		defer mu.Unlock()
		said = append(said, s)
	})

	// Many failed tries, and the stream is never closed.
	deadline := time.Now().Add(5 * time.Second)
	for f.tries.Load() < 6 {
		if time.Now().After(deadline) {
			t.Fatal("it did not keep trying")
		}
		time.Sleep(5 * time.Millisecond)
	}
	select {
	case _, open := <-ch:
		t.Fatalf("a stream was touched while the listener could not connect (open %v)", open)
	default:
	}
	mu.Lock()
	if len(said) != 1 || said[0] != events.Trouble {
		t.Fatalf("said %v, want Trouble once", said)
	}
	mu.Unlock()

	f.refuse.Store(false)
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("it did not connect once let through")
	}
	deadline = time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(said)
		mu.Unlock()
		if n == 2 || time.Now().After(deadline) {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(said) != 2 || said[1] != events.Listening {
		t.Fatalf("said %v, want Trouble then Listening", said)
	}
	quiet(t, ch)
}

func TestBridgeDoesNotHoldAWriteOnASlowDatabase(t *testing.T) {
	t.Parallel()
	f := newFake()
	f.slowNotify = true
	bus := events.NewBus(clock.Fixed(at), nil)
	bus.Bridge(t.Context(), f, nil)
	started := time.Now()
	bus.Publish(t.Context(), events.Event{Type: "x", Topics: []string{"x"}})
	if took := time.Since(started); took > 5*time.Second {
		t.Fatalf("Publish waited %v on the database", took)
	}
}

func TestBridgeCountsAMissOnlyForAFailureOfTheDatabase(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		err        error
		wantResync bool
	}{
		{"the database is down", errors.New("database down"), true},
		{"the request may only read", fmt.Errorf("store: notify: %w", store.ErrReadOnly), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFake()
			f.failSend = tt.err
			bus := events.NewBusRetelling(clock.Fixed(at), nil, 30*time.Millisecond)
			bus.Bridge(t.Context(), f, nil)
			bus.Publish(t.Context(), events.Event{Type: "x", Topics: []string{"x"}})
			f.mu.Lock()
			f.failSend = nil
			f.mu.Unlock()
			time.Sleep(300 * time.Millisecond)
			resynced := len(f.sentNow()) > 0
			if resynced != tt.wantResync {
				t.Fatalf("resync sent = %v, want %v (sent %v)", resynced, tt.wantResync, f.sentNow())
			}
		})
	}
}
