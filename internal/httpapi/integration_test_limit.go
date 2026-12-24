package httpapi

import (
	"sync"
	"time"
)

// testGap is the least time between two connection tests of one integration,
// counted from when the last one started.
const testGap = 5 * time.Second

// Sentences a refused connection test says.
const (
	testRunning = "A test is already running. Wait for it to finish."
	testTooSoon = "Tested a moment ago. Try again in a few seconds."
)

// testLimit keeps a connection test from being hammered at an outside
// system: one at a time per integration, and one every testGap. It holds one
// entry per integration key, and only declared keys reach it, so it stays as
// small as the list of integrations.
type testLimit struct {
	mu      sync.Mutex
	running map[string]bool
	last    map[string]time.Time
}

// begin lets a test of key start at now, or says why not in a sentence. A
// test that began must call end.
func (l *testLimit) begin(key string, now time.Time) (sentence string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.running[key] {
		return testRunning
	}
	if at, ok := l.last[key]; ok && now.Sub(at) < testGap {
		return testTooSoon
	}
	if l.running == nil {
		l.running, l.last = map[string]bool{}, map[string]time.Time{}
	}
	l.running[key], l.last[key] = true, now
	return ""
}

// end says the test of key is over.
func (l *testLimit) end(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.running, key)
}

// skip says the test of key that began asked nothing of the outside system
// (it was not set up), so it does not hold back the next one. A test that
// began must call end as well.
func (l *testLimit) skip(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.last, key)
}
