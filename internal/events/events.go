// Package events is the in-process bus that tells open screens, and anything
// listening for webhooks, that something changed.
//
// A handler publishes after its store call has committed. Sinks (the webhook
// queue) see the event first and synchronously; subscribers (one per open
// event stream) get it on a buffered channel. Bridge joins the bus to the
// other copies of the app over Postgres LISTEN/NOTIFY: what changed crosses,
// never an event's Data.
package events

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
)

// subscriberBuffer is how many events a subscriber may fall behind before it
// is dropped. A dropped stream reconnects and refetches everything, which is
// cheaper than letting one stuck browser hold up the rest.
const subscriberBuffer = 32

// Event is one thing that happened.
type Event struct {
	// ID is a UUID v4, set by Publish when empty.
	ID string
	// Type names what happened, such as "chore.completed".
	Type string
	// Topics are the query-key roots a client should refetch: "todos",
	// "stars".
	Topics []string
	// At is when it happened, set by Publish.
	At time.Time
	// Data is the webhook body. Nil means the event is never sent as a
	// webhook.
	Data any
	// Private events never leave the process as a webhook.
	Private bool
	// Parents marks an event that is for a parent: the stream sends it only
	// to a connection whose reader is one then. A webhook still gets it.
	Parents bool
	// People marks an event for named people and the parents: the stream sends
	// it only to a connection whose reader is a parent or one of them then.
	// Non-nil is the mark, and an empty list is for parents alone. A webhook
	// still gets it.
	People []int64
	// Urgent marks an event about an urgent notice for everyone, which a wall
	// is told of even while the household is away.
	Urgent bool
	// Subject names what the event is about when its type needs one: an
	// integration's key. It is short and holds no secret, so it crosses to
	// the other copies with the event. Empty for most events.
	Subject string
	// Remote is set by the bridge on an event another copy published, which
	// this copy's sinks hear without its Data. A sink that acts on its own
	// copy's events only skips these.
	Remote bool
}

// Sink receives every event before subscribers do.
type Sink interface {
	// Handle is called synchronously from Publish; an error is logged and
	// does not stop the other sinks or the subscribers.
	Handle(ctx context.Context, e Event) error
}

// Bus fans events out to sinks and subscribers. Safe for concurrent use.
type Bus struct {
	clk clock.Clock
	log *slog.Logger

	mu    sync.Mutex
	sinks []Sink
	subs  map[chan Event]struct{}
	// origin names this copy in what it tells the others; transport is set
	// by Bridge.
	origin    string
	transport Transport
	// missed is set when telling the other copies failed.
	missed atomic.Bool
	// retellEvery is how often a failed message is made up with a resync.
	retellEvery time.Duration
	// reconnectBase is the first wait before the listener tries again.
	reconnectBase time.Duration
}

// NewBus builds a bus that stamps events from clk.
func NewBus(clk clock.Clock, log *slog.Logger) *Bus {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &Bus{clk: clk, log: log, subs: map[chan Event]struct{}{}, origin: newUUID(), retellEvery: retellEvery, reconnectBase: reconnectFirst}
}

// AddSink registers a sink for every later event.
func (b *Bus) AddSink(s Sink) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sinks = append(b.sinks, s)
}

// Subscribe returns a channel of later events and a function that ends the
// subscription. A subscriber that falls subscriberBuffer events behind is
// dropped and its channel closed; the cancel function is safe to call either
// way, and more than once.
func (b *Bus) Subscribe() (events <-chan Event, cancel func()) {
	ch := make(chan Event, subscriberBuffer)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch, func() { b.drop(ch) }
}

func (b *Bus) drop(ch chan Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.subs[ch]; ok {
		delete(b.subs, ch)
		close(ch)
	}
}

// Publish stamps the event, hands it to every sink in turn, then offers it to
// every subscriber without waiting for any of them.
//
// Under Quiet, the event loses its Data and is Private, so it never goes out
// as a webhook, a push or a mail: the screens still hear it.
func (b *Bus) Publish(ctx context.Context, e Event) {
	if IsQuiet(ctx) {
		e.Data, e.Private = nil, true
	}
	b.deliver(ctx, e, true)
}

// quietKey marks a context whose events stay inside the house.
type quietKey struct{}

// Quiet marks ctx so that nothing published under it leaves the process:
// the seed runs under it, so a seed pings nobody.
func Quiet(ctx context.Context) context.Context {
	return context.WithValue(ctx, quietKey{}, true)
}

// IsQuiet reports whether ctx was marked by Quiet.
func IsQuiet(ctx context.Context) bool {
	quiet, _ := ctx.Value(quietKey{}).(bool)
	return quiet
}

// deliver hands e to the sinks and subscribers, and when it began here, to
// the other copies.
func (b *Bus) deliver(ctx context.Context, e Event, own bool) {
	if e.ID == "" {
		e.ID = newUUID()
	}
	e.At = b.clk.Now()

	b.mu.Lock()
	transport := b.transport
	sinks := append([]Sink(nil), b.sinks...)
	b.mu.Unlock()
	for _, s := range sinks {
		if err := s.Handle(ctx, e); err != nil {
			b.log.Error("events: sink failed", "type", e.Type, "error", err)
		}
	}

	b.mu.Lock()
	for ch := range b.subs {
		select {
		case ch <- e:
		default:
			// Deleting during range is allowed, and the lock is already held.
			delete(b.subs, ch)
			close(ch)
			b.log.Warn("events: dropped a subscriber that fell behind", "type", e.Type)
		}
	}
	b.mu.Unlock()
	if own && transport != nil {
		b.tell(ctx, transport, e)
	}
}

// newUUID returns a random (version 4) UUID.
func newUUID() string {
	var b [16]byte
	// crypto/rand.Read never fails on a supported platform; it aborts the
	// process instead.
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// NewBusRetelling is NewBus with its own wait before a failed message is made
// up with a resync, for a test that cannot wait half a minute.
func NewBusRetelling(clk clock.Clock, log *slog.Logger, every time.Duration) *Bus {
	b := NewBus(clk, log)
	b.retellEvery = every
	return b
}

// NewBusReconnecting is NewBus with its own first wait before the listener
// tries again, for a test that cannot wait seconds.
func NewBusReconnecting(clk clock.Clock, log *slog.Logger, first time.Duration) *Bus {
	b := NewBus(clk, log)
	b.reconnectBase = first
	return b
}
