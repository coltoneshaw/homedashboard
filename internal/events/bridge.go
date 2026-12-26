package events

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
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

// reconnectFirst is the first wait before the listener connects again.
const reconnectFirst = time.Second

// notifyWithin bounds one notify: a slow database must not hold the write
// that published. A miss is made up by the retell.
const notifyWithin = 2 * time.Second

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
	Subject string   `json:"s,omitempty"`
	Urgent  bool     `json:"g,omitempty"`
}

// State is what a bridge tells its owner through OnChange.
type State int

const (
	// Listening is: the copy hears the others again, after a Trouble.
	Listening State = iota
	// Trouble is: the copy could not listen several tries in a row, so it does
	// not hear the other copies. Its own streams and writes still work.
	Trouble
)

// failAfter is how many tries in a row may fail before Trouble is said.
const failAfter = 3

// reconnectMost is the longest wait between tries.
const reconnectMost = 30 * time.Second

// Bridge joins this bus to the other copies of the app through t until ctx
// ends. A change published here is told to them, and what they publish is
// heard by this bus's sinks and streams, except an echo of its own. When a
// listen that was working drops, every open stream ends (screens reconnect
// and refetch, as they do after any drop) and the listener connects again.
// A listener that cannot connect ends nothing: no stream has missed anything
// it could have heard. Tries back off from one second to thirty and start
// over once a listen works.
//
// Bridge does not wait: it returns a channel closed when the first listen is
// in force, which a caller may wait on or ignore (a copy that starts before
// it hears the others heals through the resync). After failAfter failed tries
// in a row, onChange (which may be nil) is called with Trouble, and with
// Listening when it works again.
func (b *Bus) Bridge(ctx context.Context, t Transport, onChange func(ctx context.Context, state State, why error)) <-chan struct{} {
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
		first, troubled := true, false
		fails, wait := 0, b.reconnectBase
		for ctx.Err() == nil {
			up := false
			err := t.Listen(ctx, Channel, func() {
				up = true
				if first {
					first = false
					close(ready)
				}
				if troubled && onChange != nil {
					onChange(ctx, Listening, nil)
				}
				troubled, fails, wait = false, 0, b.reconnectBase
			}, func(p string) { b.heard(ctx, p) })
			if ctx.Err() != nil {
				return
			}
			if up {
				b.log.Warn("events: the listening connection dropped", "error", err)
				b.endStreams()
			} else {
				fails++
				if fails == 1 {
					b.log.Warn("events: cannot listen for the other copies", "error", err)
				}
				if fails == failAfter && !troubled {
					troubled = true
					if onChange != nil {
						onChange(ctx, Trouble, err)
					}
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
			wait = min(wait*2, reconnectMost)
		}
	}()
	return ready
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

// Tell sends e to every running copy through t, from a process that is not
// one of them: a host command changes a row and the open screens of the
// server hear of it. It needs no Bridge and hears nothing back. A failure is
// logged, as it is between copies.
func (b *Bus) Tell(ctx context.Context, t Transport, e Event) {
	b.tell(ctx, t, e)
}

// tell sends e to the other copies. A failure is logged: the local copy has
// already heard it.
func (b *Bus) tell(ctx context.Context, t Transport, e Event) {
	m := message{V: version, Origin: b.origin, Type: e.Type, Topics: e.Topics, Parents: e.Parents, People: e.People, Private: e.Private, Subject: e.Subject, Urgent: e.Urgent}
	p, err := json.Marshal(m)
	if err != nil || len(p) > maxPayload {
		// Bare: a resync's audience is never read, and a long list is what
		// may have made the message too large.
		p, err = json.Marshal(message{V: version, Origin: b.origin, Type: ResyncType})
		if err != nil {
			b.log.Error("events: cannot encode for the other copies", "type", e.Type, "error", err)
			return
		}
	}
	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), notifyWithin)
	defer cancel()
	if err := t.Notify(sendCtx, Channel, string(p)); err != nil {
		if errors.Is(err, store.ErrReadOnly) {
			// A request that may only read cannot notify. That is no miss of
			// the database's, and it forces no resync of the other copies.
			return
		}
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
	sendCtx, cancel := context.WithTimeout(ctx, notifyWithin)
	defer cancel()
	if err := t.Notify(sendCtx, Channel, string(p)); err != nil {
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
		Type: m.Type, Topics: m.Topics, Parents: m.Parents, People: m.People, Private: m.Private, Subject: m.Subject, Urgent: m.Urgent, Remote: true,
	}, false)
}
