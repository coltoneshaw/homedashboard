package kit_test

import (
	"context"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
)

type watcher struct {
	heard func(ctx context.Context, key string)
}

func (w watcher) IntegrationChanged(ctx context.Context, key string) { w.heard(ctx, key) }

// The module that declares an integration is told when it changes, once,
// with the key; no other module is told; and a watcher that panics, or that
// holds on, neither fails the change nor holds it up.
func TestOnlyTheModuleThatDeclaresAnIntegrationHearsItChange(t *testing.T) {
	t.Parallel()
	var mine, others []string
	record := func(into *[]string) watcher {
		return watcher{func(_ context.Context, key string) { *into = append(*into, key) }}
	}
	src := &home.Sources{
		Integrations: []home.Integration{{Key: "almanac", Module: "example"}, {Key: "nobody"}},
		Watchers: []home.ModuleWatcher{
			{Module: "example", Watcher: watcher{func(context.Context, string) { panic("a watcher that fails") }}},
			{Module: "example", Watcher: record(&mine)},
			{Module: "chores", Watcher: record(&others)},
		},
	}
	d := home.Deps{Src: src, Log: slog.New(slog.DiscardHandler)}

	for _, tc := range []struct {
		name string
		key  string
		want []string
	}{
		{"a declared integration", "almanac", []string{"almanac"}},
		{"a second change is heard again", "almanac", []string{"almanac", "almanac"}},
		{"an integration no module declares", "ynab", []string{"almanac", "almanac"}},
		{"one with no module", "nobody", []string{"almanac", "almanac"}},
	} {
		kit.Changed(t.Context(), d, tc.key)
		if !slices.Equal(mine, tc.want) {
			t.Errorf("%s: the declaring module heard %v, want %v", tc.name, mine, tc.want)
		}
	}
	if len(others) != 0 {
		t.Errorf("a module that does not declare it heard %v", others)
	}
	// With no sources at all there is nobody to tell and nothing fails.
	kit.Changed(t.Context(), home.Deps{}, "almanac")
}

// A watcher is given the request's context with its own short deadline: one
// that waits for it is let go, and the change goes on.
func TestAWatcherThatHoldsOnIsLetGo(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var gaveUp bool
		src := &home.Sources{
			Integrations: []home.Integration{{Key: "almanac", Module: "example"}},
			Watchers: []home.ModuleWatcher{{Module: "example", Watcher: watcher{func(ctx context.Context, _ string) {
				<-ctx.Done()
				gaveUp = true
			}}}},
		}
		began := time.Now()
		kit.Changed(t.Context(), home.Deps{Src: src, Log: slog.New(slog.DiscardHandler)}, "almanac")
		if !gaveUp || time.Since(began) > 5*time.Second {
			t.Errorf("the watcher gave up %v after %v", gaveUp, time.Since(began))
		}
	})
}
