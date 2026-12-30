package httpapi

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A tile with a showWhen is sent with its answer for now, `shown`: shown or
// hidden when the number gives a clear answer, unknown when it does not. Only
// a clear no hides. The answer is worked out here and only here, so the
// number, its name and its status never reach a screen through a board.
//
// The reads are the platform's, not the reader's: they run under the
// server's own context, with nobody signed in, as the sync jobs do, and
// only after the reader has passed their own rule, asked for every tile in
// one batch by showReadsFor (kit.MayReadAll, with the switches read once,
// home.WithSwitches). A
// reader who may not read a number is not sent its tile, and nothing calls
// its module for them.
//
// What a read decided is kept for shownKeep, in this process only, keyed by
// everything that changes it (shownKey). It is one of three states and a
// reason, and the types cannot hold a number. A module's event drops its
// entries. Two readers asking at once share one read. A read is the
// number alone (outputRead.numberOnly): its months are never read.

const (
	// shownWithin is how long a board waits for all its showWhen reads
	// together. What is not back by then is unknown, slow; it goes on and
	// fills the cache, and publishes nothing.
	shownWithin = 600 * time.Millisecond
	// shownKeep is how long a read's answer is kept.
	shownKeep = 30 * time.Second
)

// shownState is a showWhen's answer: a clear yes, a clear no, or unknown.
type shownState uint8

const (
	shownUnknown shownState = iota
	shownYes
	shownNo
)

// shownReason says why an answer is unknown. A parent is told it.
type shownReason uint8

const (
	reasonNone shownReason = iota
	reasonOff
	reasonGone
	reasonSlow
	reasonFailed
)

// shownAnswer is all a read leaves behind: no number, name or status.
type shownAnswer struct {
	state  shownState
	reason shownReason
}

// toWire is the answer as a reader is sent it: the reason to a parent only.
func (a shownAnswer) toWire(parent bool) *wire.ShownState {
	out := &wire.ShownState{State: "unknown"}
	switch a.state {
	case shownYes:
		out.State = "shown"
	case shownNo:
		out.State = "hidden"
	case shownUnknown:
		if parent {
			out.Reason = a.reason.String()
		}
	}
	return out
}

// String is the reason as a parent is sent it; none is empty.
func (r shownReason) String() string {
	switch r {
	case reasonOff:
		return "off"
	case reasonGone:
		return "gone"
	case reasonSlow:
		return "slow"
	case reasonFailed:
		return "failed"
	case reasonNone:
	}
	return ""
}

// shownKey is everything a read's answer depends on: the number asked
// (output, pick, person and window, as askKey writes them), the household's
// date, and the test with its line.
type shownKey struct {
	module string
	ask    string
	day    string
	test   string
	line   string
}

// shownEntry is one read, under way or done. answer and until are written
// once, before done is closed, and read only after.
type shownEntry struct {
	done   chan struct{}
	answer shownAnswer
	until  time.Time
}

// shownCache keeps what reads decided. It is an events.Sink: an event drops
// the entries of every module it names as a topic, from this copy or
// another.
type shownCache struct {
	clock clock.Clock
	// base is the platform's own context, the reads' parent: no request's
	// identity, values or cancellation.
	base context.Context //nolint:containedctx // the reads outlive the request that started them, as jobs do
	// reads counts the reads started, for the tests.
	reads atomic.Int64
	// boards counts the boards that had a sent tile to answer and so read
	// the household's day, for the tests.
	boards atomic.Int64

	mu      sync.Mutex
	entries map[shownKey]*shownEntry
}

func newShownCache(c clock.Clock) *shownCache {
	return &shownCache{
		clock: c,
		// Not a request's: the server's own, made once when it is built.
		base:    context.Background(),
		entries: map[shownKey]*shownEntry{},
	}
}

// Handle drops every entry of a module the event names.
func (c *shownCache) Handle(_ context.Context, e events.Event) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := range c.entries {
		for _, t := range e.Topics {
			if k.module == t {
				delete(c.entries, k)
				break
			}
		}
	}
	return nil
}

// entry returns the read for k, starting it with read when there is none
// that is under way or still fresh.
func (c *shownCache) entry(k shownKey, read func(context.Context) shownAnswer) *shownEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.entries[k]; ok {
		select {
		case <-e.done:
			if c.clock.Now().Before(e.until) {
				return e
			}
		default:
			return e
		}
	}
	c.sweep()
	e := &shownEntry{done: make(chan struct{})}
	c.entries[k] = e
	c.reads.Add(1)
	go func() {
		e.answer = read(c.base)
		e.until = c.clock.Now().Add(shownKeep)
		close(e.done)
	}()
	return e
}

// sweep drops every finished entry that has gone stale, so yesterday's
// keys do not pile up. The caller holds mu.
func (c *shownCache) sweep() {
	now := c.clock.Now()
	for k, e := range c.entries {
		select {
		case <-e.done:
			if !now.Before(e.until) {
				delete(c.entries, k)
			}
		default:
		}
	}
}

// shownFor answers every sent tile with a showWhen, in place. sight is the
// reader, who has already passed kit.MayRead for every one of them.
func (s *Server) shownFor(ctx context.Context, sight kit.Sight, items []wire.BoardItem, stored []store.BoardItem) error {
	// Only the tiles this reader was sent: a reader sent none of them reads
	// nothing more than a board without them.
	sent := make(map[string]bool, len(items))
	for i := range items {
		sent[items[i].ID] = true
	}
	byID := make(map[string]*store.ShowWhen, len(stored))
	for i := range stored {
		if stored[i].ShowWhen != nil && sent[stored[i].ID] {
			byID[stored[i].ID] = stored[i].ShowWhen
		}
	}
	if len(byID) == 0 {
		return nil
	}
	s.shown.boards.Add(1)
	d := s.mods.Deps()
	local, err := home.LocalNow(ctx, d)
	if err != nil {
		return err
	}
	parent := sight.Parent()
	var active map[int64]bool
	if parent {
		var asks []store.ShowAsk
		for _, w := range byID {
			asks = append(asks, w.Ask)
		}
		if active, err = s.activePeople(ctx, asks); err != nil {
			return err
		}
	}
	type waiting struct {
		i int
		e *shownEntry
	}
	var waits []waiting
	for i := range items {
		w := byID[items[i].ID]
		if w == nil {
			continue
		}
		o := s.outputOf(w.Ask.Key)
		answer, err := s.shownStands(ctx, d, o, w.Ask, active, parent)
		if err != nil {
			return err
		}
		if answer != nil {
			items[i].Shown = answer.toWire(parent)
			continue
		}
		k := shownKey{module: o.Module, ask: askKey(w.Ask), day: local.Today.String(), test: w.Test}
		if w.ValueMilli != nil {
			k.line = strconv.FormatInt(*w.ValueMilli, 10)
		}
		r := &outputRead{o: o, window: w.Ask.Window, numberOnly: true, ask: home.NowAsk{Picked: home.GoalPicked(w.Ask.Picked), Person: w.Ask.PersonID}}
		test, line := w.Test, w.ValueMilli
		log := kit.Log(ctx, s.log)
		waits = append(waits, waiting{i: i, e: s.shown.entry(k, func(base context.Context) shownAnswer {
			a, err := readShown(base, d, r, test, line)
			if err != nil {
				// Said in the log by key only: never the number.
				log.Warn("a showWhen read failed", "output", o.Key, "err", err)
			}
			return a
		})})
	}
	deadline := time.NewTimer(shownWithin)
	defer deadline.Stop()
	late := false
	for _, w := range waits {
		if !late {
			select {
			case <-w.e.done:
			case <-deadline.C:
				late = true
			case <-ctx.Done():
				return fmt.Errorf("httpapi: shown: %w", ctx.Err())
			}
		}
		answer := shownAnswer{state: shownUnknown, reason: reasonSlow}
		select {
		case <-w.e.done:
			answer = w.e.answer
		default:
		}
		items[w.i].Shown = answer.toWire(parent)
	}
	return nil
}

// shownStands is the answer of a tile that is not read at all: to a parent,
// one whose module is off or whose number or person is gone. Anyone else is
// never sent such a tile (kit.MayRead refuses it).
func (s *Server) shownStands(ctx context.Context, d home.Deps, o *home.Output, a store.ShowAsk, active map[int64]bool, parent bool) (*shownAnswer, error) {
	if !parent {
		if o == nil {
			return &shownAnswer{state: shownUnknown, reason: reasonGone}, nil
		}
		return nil, nil
	}
	if o == nil || (a.PersonID != 0 && !active[a.PersonID]) {
		return &shownAnswer{state: shownUnknown, reason: reasonGone}, nil
	}
	on, err := outputModuleOn(ctx, d, o.Module)
	if err != nil {
		return nil, err
	}
	if !on {
		return &shownAnswer{state: shownUnknown, reason: reasonOff}, nil
	}
	return nil, nil
}

// readShown reads the number and puts it to the test. The number goes no
// further than this function. A read that ran out of time is slow, whichever
// limit ended it: the board's wait, or the read's own (outputReadLimit),
// which a board read after the wait finds kept.
func readShown(ctx context.Context, d home.Deps, r *outputRead, test string, line *int64) (shownAnswer, error) {
	res, err := readOne(ctx, d, r)
	if errors.Is(err, context.DeadlineExceeded) {
		return shownAnswer{state: shownUnknown, reason: reasonSlow}, err
	}
	answer := res.answer
	if err == nil {
		err = nowShapeFault(&answer)
	}
	if err != nil {
		return shownAnswer{state: shownUnknown, reason: reasonFailed}, err
	}
	return shownTest(&answer, test, line)
}

// shownTest is the standing table: an ok or partial number is put to the
// test; an empty one is a no to "any" and unknown to the rest; a stale one
// is unknown.
func shownTest(a *home.NowAnswer, test string, line *int64) (shownAnswer, error) {
	yes := func(b bool) shownAnswer {
		if b {
			return shownAnswer{state: shownYes}
		}
		return shownAnswer{state: shownNo}
	}
	switch a.Standing {
	case home.NowStale:
		return shownAnswer{state: shownUnknown}, nil
	case home.NowEmpty:
		if test == store.ShowAny {
			return shownAnswer{state: shownNo}, nil
		}
		return shownAnswer{state: shownUnknown}, nil
	}
	v := a.Value.Reveal()
	switch {
	case test == store.ShowAny:
		return yes(v != 0), nil
	case test == store.ShowAttention:
		return yes(a.Status != nil && (a.Status.Tone == home.NowToneAttention || a.Status.Tone == home.NowToneAlert)), nil
	case line == nil:
		return shownAnswer{state: shownUnknown, reason: reasonFailed}, errors.New("httpapi: shown: a test with no line")
	case test == store.ShowOver:
		return yes(v > *line), nil
	case test == store.ShowUnder:
		return yes(v < *line), nil
	}
	return shownAnswer{state: shownUnknown, reason: reasonFailed}, fmt.Errorf("httpapi: shown: the test %q", test)
}
