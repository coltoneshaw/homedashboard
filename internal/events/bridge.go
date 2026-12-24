package events

import (
	"context"
	"encoding/json"
	"time"
)

// Channel is the Postgres channel the copies of the app talk on.
const Channel = "hd_events"

// maxPayload is the longest message sent: Postgres refuses 8000 bytes, and
// an event this large (it never is, topics are module ids) is sent as a
// resync instead.
const maxPayload = 7000

// ResyncType is the type of the event a copy hears when it cannot say what
// changed: a payload too large, or a gap in what it heard. It has no topics
// and every screen refetches.
const ResyncType = "resync"

// reconnectAfter is the wait before the listener connects again.
const reconnectAfter = time.Second

// version is the shape of a message. A copy ignores a message of a version it
// does not know, so two releases running side by side during a deploy never
// fail on each other's.
const version = 1

// retellEvery is how often a copy that failed to tell the others tries once
// more, with a resync. A missed message leaves their screens stale for at
// most this long after the database answers again.
const retellEvery = 30 * time.Second

// Transport carries a message to every copy and brings theirs back. The
// store's handle is one.
type Transport interface {
	// Notify sends payload to every listener on channel.
	Notify(ctx context.Context, channel, payload string) error
	// Listen calls ready once it hears, then fn per payload, until it
	// returns an error.
	Listen(ctx context.Context, channel string, ready func(), fn func(payload string)) error
}

// message is what crosses between copies: what the event is and who it is
// for, never its Data, which only the copy that published it acts on.
type message struct {
	V       int      `json:"v"`
	Origin  string   `json:"o"`
	Type    string   `json:"t"`
	Topics  []string `json:"p"`
	Parents bool     `json:"a,omitempty"`
	People  []int64  `json:"u"`
	Private bool     `json:"r,omitempty"`
}

// Bridge joins this bus to the other copies of the app through t until ctx
// ends. A change published here is told to them, and what they publish is
// heard by this bus's sinks and streams, except an echo of its own. When
// the listening connection drops, every open stream ends (screens reconnect
// and refetch, as they do after any drop) and the listener connects again.
// It returns once the first listen is in force, so an event published after
// is not missed by the others; the loop runs in the background.
func (b *Bus) Bridge(ctx context.Context, t Transport) {
	ready := make(chan struct{})
	b.mu.Lock()
	b.transport = t
	b.mu.Unlock()
	go func() {
		tick := time.NewTicker(b.retellEvery)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				b.retell(ctx, t)
			}
		}
	}()
	go func() {
		first := true
		for ctx.Err() == nil {
			err := t.Listen(ctx, Channel, func() {
				if first {
					first = false
					close(ready)
				}
			}, func(p string) { b.heard(ctx, p) })
			if ctx.Err() != nil {
				return
			}
			b.log.Warn("events: the listening connection dropped", "error", err)
			b.endStreams()
			select {
			case <-ctx.Done():
				return
			case <-time.After(reconnectAfter):
			}
		}
	}()
	select {
	case <-ready:
	case <-ctx.Done():
	case <-time.After(10 * time.Second):
		b.log.Warn("events: the listener is not up yet")
	}
}

// endStreams closes every subscriber, as when one falls behind.
func (b *Bus) endStreams() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs {
		delete(b.subs, ch)
		close(ch)
	}
}

// tell sends e to the other copies. A failure is logged: the local copy has
// already heard it.
func (b *Bus) tell(ctx context.Context, t Transport, e Event) {
	m := message{V: version, Origin: b.origin, Type: e.Type, Topics: e.Topics, Parents: e.Parents, People: e.People, Private: e.Private}
	p, err := json.Marshal(m)
	if err != nil || len(p) > maxPayload {
		p, err = json.Marshal(message{V: version, Origin: b.origin, Type: ResyncType, Parents: e.Parents, People: e.People})
		if err != nil {
			b.log.Error("events: cannot encode for the other copies", "type", e.Type, "error", err)
			return
		}
	}
	if err := t.Notify(context.WithoutCancel(ctx), Channel, string(p)); err != nil {
		b.missed.Store(true)
		b.log.Error("events: could not tell the other copies", "type", e.Type, "error", err)
	}
}

// retell sends a resync if an earlier message failed to go, so the other
// copies' screens refetch whatever they missed.
func (b *Bus) retell(ctx context.Context, t Transport) {
	if !b.missed.Load() {
		return
	}
	p, err := json.Marshal(message{V: version, Origin: b.origin, Type: ResyncType})
	if err != nil {
		return
	}
	if err := t.Notify(ctx, Channel, string(p)); err != nil {
		return
	}
	b.missed.Store(false)
}

// heard delivers what another copy published.
func (b *Bus) heard(ctx context.Context, payload string) {
	var m message
	if err := json.Unmarshal([]byte(payload), &m); err != nil {
		b.log.Warn("events: unreadable message from another copy", "error", err)
		return
	}
	if m.V != version || m.Origin == b.origin {
		return
	}
	if m.Type == ResyncType {
		// Something was missed: every screen reconnects and refetches.
		b.endStreams()
		return
	}
	b.deliver(ctx, Event{
		Type: m.Type, Topics: m.Topics, Parents: m.Parents, People: m.People, Private: m.Private,
	}, false)
}
