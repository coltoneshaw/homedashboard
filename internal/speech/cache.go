package speech

import (
	"container/list"
	"crypto/sha256"
	"strconv"
	"sync"
	"time"
)

// What the cache keeps: a handful of recent sentences, for a day. A sentence
// a family reads often (a greeting, a chore) costs one synthesis a day.
const (
	cacheEntries = 64
	cacheBytes   = 8 << 20
	cacheFor     = 24 * time.Hour
)

// key is a sentence's place in the cache: a hash of the engine, the voice and
// the text. It is never logged, recorded or stored on disk.
type key [sha256.Size]byte

func keyOf(engine, voice, text string) key {
	h := sha256.New()
	for _, part := range []string{engine, voice, text} {
		// A length first, so two splits of the same letters are two keys.
		_, _ = h.Write([]byte(strconv.Itoa(len(part)) + ":"))
		_, _ = h.Write([]byte(part))
	}
	var k key
	copy(k[:], h.Sum(nil))
	return k
}

type entry struct {
	key  key
	at   time.Time
	data []byte
}

// cache is a least-recently-used cache of audio, in memory.
type cache struct {
	now func() time.Time

	mu    sync.Mutex
	order *list.List // front is the most recent
	byKey map[key]*list.Element
	bytes int
}

func newCache(now func() time.Time) *cache {
	return &cache{now: now, order: list.New(), byKey: map[key]*list.Element{}}
}

// get is the audio kept for a sentence, if it is under a day old.
func (c *cache) get(k key) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.byKey[k]
	if !ok {
		return nil, false
	}
	e, _ := el.Value.(*entry)
	if c.now().Sub(e.at) >= cacheFor {
		c.drop(el)
		return nil, false
	}
	c.order.MoveToFront(el)
	return e.data, true
}

// put keeps audio, dropping the least recent until it fits. Audio larger
// than the whole cache is not kept.
func (c *cache) put(k key, data []byte) {
	if len(data) > cacheBytes {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.byKey[k]; ok {
		c.drop(el)
	}
	c.byKey[k] = c.order.PushFront(&entry{key: k, at: c.now(), data: data})
	c.bytes += len(data)
	for c.order.Len() > cacheEntries || c.bytes > cacheBytes {
		c.drop(c.order.Back())
	}
}

func (c *cache) drop(el *list.Element) {
	e, _ := el.Value.(*entry)
	c.order.Remove(el)
	delete(c.byKey, e.key)
	c.bytes -= len(e.data)
}

func (c *cache) clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.order.Init()
	clear(c.byKey)
	c.bytes = 0
}
