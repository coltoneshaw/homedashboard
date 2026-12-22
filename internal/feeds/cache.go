package feeds

import (
	"context"
	"slices"
	"sync"
	"time"
)

const (
	// maxEntries is how many keys a cache holds. Keys come from what a tile
	// sends, so the count is capped and the least recently used goes first.
	maxEntries = 300
	// keepCeiling is how long an unused key is kept, and how old an answer
	// may be and still be shown as stale.
	keepCeiling = 24 * time.Hour
)

// cache keeps the last good answer for each key. Each key has its own lock,
// so a slow provider call holds up only the reads of the same keys, and
// reads of one key made at once make one call to the provider.
type cache[T any] struct {
	mu    sync.Mutex
	max   int // 0 means maxEntries
	slots map[string]*slot[T]
}

type slot[T any] struct {
	touched time.Time // guarded by cache.mu

	mu    sync.Mutex // guards what follows; held across a fetch
	value T
	at    time.Time
	ok    bool
}

// claim finds or makes the slot of each key, then drops what is over the
// cap or unused for too long, never the slots just claimed.
func (c *cache[T]) claim(now time.Time, keys []string) []*slot[T] {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.slots == nil {
		c.slots = map[string]*slot[T]{}
	}
	out := make([]*slot[T], len(keys))
	for i, k := range keys {
		s, ok := c.slots[k]
		if !ok {
			s = &slot[T]{}
			c.slots[k] = s
		}
		s.touched = now
		out[i] = s
	}
	limit := c.max
	if limit <= 0 {
		limit = maxEntries
	}
	for k, s := range c.slots {
		if now.Sub(s.touched) > keepCeiling {
			delete(c.slots, k)
		}
	}
	for len(c.slots) > limit {
		oldest, at := "", now
		for k, s := range c.slots {
			if slices.Contains(keys, k) {
				continue
			}
			if oldest == "" || s.touched.Before(at) {
				oldest, at = k, s.touched
			}
		}
		if oldest == "" {
			break
		}
		delete(c.slots, oldest)
	}
	return out
}

// size is how many keys are held.
func (c *cache[T]) size() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.slots)
}

// getMany returns the answer of each key. Those younger than fresh are
// reused; the rest are asked of fetch together, in one call. When fetch
// fails and every missing key has an older answer, those are returned as
// stale; otherwise the error is. at is the oldest answer returned. A key
// fetch leaves out has no answer and is left out of the result.
func (c *cache[T]) getMany(
	ctx context.Context, now time.Time, fresh time.Duration, keys []string,
	fetch func(ctx context.Context, missing []string) (map[string]T, error),
) (values map[string]T, at time.Time, stale bool, err error) {
	keys = slices.Clone(keys)
	slices.Sort(keys)
	keys = slices.Compact(keys)
	slots := c.claim(now, keys)
	// Locked in key order, so two reads of overlapping keys cannot deadlock.
	for _, s := range slots {
		s.mu.Lock()
	}
	defer func() {
		for _, s := range slots {
			s.mu.Unlock()
		}
	}()
	var missing []string
	for i, s := range slots {
		if s.ok && now.Sub(s.at) > keepCeiling {
			var zero T
			s.value, s.at, s.ok = zero, time.Time{}, false
		}
		if !s.ok || now.Sub(s.at) >= fresh {
			missing = append(missing, keys[i])
		}
	}
	isStale := false
	if len(missing) > 0 {
		got, ferr := fetch(ctx, missing)
		if ferr != nil {
			for i, s := range slots {
				if !s.ok && slices.Contains(missing, keys[i]) {
					return nil, time.Time{}, false, ferr
				}
			}
			isStale = true
		} else {
			for i, s := range slots {
				if !slices.Contains(missing, keys[i]) {
					continue
				}
				v, ok := got[keys[i]]
				s.value, s.at, s.ok = v, now, ok
			}
		}
	}
	values = make(map[string]T, len(keys))
	for i, s := range slots {
		if !s.ok {
			continue
		}
		values[keys[i]] = s.value
		if at.IsZero() || s.at.Before(at) {
			at = s.at
		}
	}
	return values, at, isStale, nil
}

// get is getMany for one key.
func (c *cache[T]) get(ctx context.Context, now time.Time, fresh time.Duration, key string, fetch func(context.Context) (T, error)) (value T, at time.Time, stale bool, err error) {
	got, at, stale, err := c.getMany(ctx, now, fresh, []string{key}, func(ctx context.Context, _ []string) (map[string]T, error) {
		v, err := fetch(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]T{key: v}, nil
	})
	return got[key], at, stale, err
}
