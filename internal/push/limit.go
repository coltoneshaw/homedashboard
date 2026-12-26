package push

import (
	"sync"
	"time"
)

// writesPerHour is how often one device may turn notices on in an hour. It is
// kept in memory per copy of the server: a guard against abuse, not a count
// (docs/building-a-module.md, "More than one copy").
const writesPerHour = 5

type limiter struct {
	now func() time.Time

	mu    sync.Mutex
	asked map[int64][]time.Time // by device, within the last hour
}

func newLimiter(now func() time.Time) *limiter {
	return &limiter{now: now, asked: map[int64][]time.Time{}}
}

// take lets a device write once more, or says how long until it may.
func (l *limiter) take(device int64) (wait time.Duration, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	for id, times := range l.asked {
		for len(times) > 0 && now.Sub(times[0]) >= time.Hour {
			times = times[1:]
		}
		if len(times) == 0 {
			delete(l.asked, id)
			continue
		}
		l.asked[id] = times
	}
	recent := l.asked[device]
	if len(recent) >= writesPerHour {
		return time.Hour - now.Sub(recent[0]), false
	}
	l.asked[device] = append(recent, now)
	return 0, true
}
