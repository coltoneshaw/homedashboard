// Package listen is a watcher for tests: an integration watcher that writes
// down what it was told. It is its own package so apitest itself implements
// no module interface.
package listen

import (
	"context"
	"sync"
)

// Listener is a home.IntegrationWatcher that keeps the keys it was told.
type Listener struct {
	mu   sync.Mutex
	keys []string
}

// IntegrationChanged writes the key down.
func (l *Listener) IntegrationChanged(_ context.Context, key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.keys = append(l.keys, key)
}

// Heard is the keys it was told, in order.
func (l *Listener) Heard() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.keys...)
}
