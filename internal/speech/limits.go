package speech

import (
	"sync"
	"time"
)

// What one screen and the server may ask for. Both are kept in memory per
// copy of the server: with several copies a screen may get a little more than
// six a minute, which is fine for a guard against abuse and not a count
// (docs/building-a-module.md, "More than one copy").
const (
	perMinute = 6
	atOnce    = 2
)

// limits holds who has asked lately and how many syntheses are running.
type limits struct {
	now func() time.Time

	mu      sync.Mutex
	asked   map[int64][]time.Time // by enrolled screen, within the last minute
	running int
}

func newLimits(now func() time.Time) *limits {
	return &limits{now: now, asked: map[int64][]time.Time{}}
}

// take lets one synthesis for a screen begin, or says it may not: a screen
// that asked six times in the last minute, or two syntheses already running.
// release must be called once when it ends.
func (l *limits) take(screen int64) (wait time.Duration, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	// Forget every screen that has gone quiet, so the map stays as small as
	// the screens in the house.
	for id, times := range l.asked {
		if len(times) == 0 || now.Sub(times[len(times)-1]) >= time.Minute {
			delete(l.asked, id)
		}
	}
	recent := l.asked[screen]
	for len(recent) > 0 && now.Sub(recent[0]) >= time.Minute {
		recent = recent[1:]
	}
	if len(recent) >= perMinute {
		l.asked[screen] = recent
		return time.Minute - now.Sub(recent[0]), false
	}
	if l.running >= atOnce {
		l.asked[screen] = recent
		return 3 * time.Second, false
	}
	l.asked[screen] = append(recent, now)
	l.running++
	return 0, true
}

func (l *limits) release() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.running--
}
