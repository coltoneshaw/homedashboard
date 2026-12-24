package apitest

import (
	"context"
	"sync"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// listener is an integration watcher that writes down what it was told.
type listener struct {
	mu   sync.Mutex
	keys []string
}

func (l *listener) IntegrationChanged(_ context.Context, key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.keys = append(l.keys, key)
}

// Hear puts a watcher on a module, as one of its services would be, and
// returns what it has been told since: the integration keys, in order. Call
// it before the requests whose effect it listens to.
func (ts *Env) Hear(module string) func() []string {
	l := &listener{}
	ts.Src.Watchers = append(ts.Src.Watchers, home.ModuleWatcher{Module: module, Watcher: l})
	return func() []string {
		l.mu.Lock()
		defer l.mu.Unlock()
		return append([]string(nil), l.keys...)
	}
}
