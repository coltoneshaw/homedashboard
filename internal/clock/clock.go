// Package clock is the only place the process reads the wall clock.
//
// Everything that needs the time takes a Clock. The server runs on System; a
// test, a screenshot run or CLOCK_FIXED swaps in a fixed one, and because the
// store binds this clock's time into every write, stored rows and the code
// reading them always agree on what "now" is.
package clock

import (
	"sync"
	"time"
)

// Clock tells the time.
type Clock interface {
	// Now is the current instant.
	Now() time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

// System is the real clock.
func System() Clock { return systemClock{} }

// Manual is a clock that stands still until it is moved. Safe for concurrent
// use, so a test can advance it while a server reads it.
type Manual struct {
	mu sync.Mutex
	t  time.Time
}

// Fixed returns a clock stopped at t.
func Fixed(t time.Time) *Manual { return &Manual{t: t} }

// Now is the instant the clock is stopped at.
func (m *Manual) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.t
}

// Set moves the clock to t.
func (m *Manual) Set(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.t = t
}

// Advance moves the clock forward by d.
func (m *Manual) Advance(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.t = m.t.Add(d)
}

// IsFixed reports whether c is a stopped clock. The session answer carries
// it, so the browser stops its own clock too.
func IsFixed(c Clock) bool {
	_, ok := c.(*Manual)
	return ok
}

// Stopwatch starts timing and returns a function that reads the elapsed real
// time. It is for measuring how long something took (a request, a job), which
// must keep working when the Clock is stopped.
func Stopwatch() func() time.Duration {
	start := time.Now()
	return func() time.Duration { return time.Since(start) }
}
