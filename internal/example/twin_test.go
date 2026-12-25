package example_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Two copies of the server over one database: what the shared database makes
// exact, whichever copy asks.

func TestTwoCopiesDoNotReadTheSameSystemAtOnce(t *testing.T) {
	t.Parallel()
	var asked atomic.Int64
	var armed atomic.Bool
	arrived, release := make(chan struct{}), make(chan struct{})
	almanac := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Add(1)
		if armed.CompareAndSwap(true, false) {
			close(arrived)
			<-release
		}
		_, _ = w.Write([]byte(`{"tip":"Water in the morning."}`))
	}))
	t.Cleanup(almanac.Close)

	a := moduletest.New(t,
		apitest.WithModules(func(deps home.Deps) []modules.Module {
			return []modules.Module{{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(deps)}}}
		}),
		apitest.WithSecrets(map[string]map[string]string{example.Almanac: {"TOKEN": "sesame"}}))
	b := a.Twin(t)
	apitest.WantStatus(t, apitest.Do(t, a.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}}), http.StatusOK)

	before := asked.Load()
	armed.Store(true)
	var wg sync.WaitGroup
	wg.Go(func() {
		resp := apitest.Do(t, a.AsParent(t), http.MethodPost, "/api/v1/integrations/"+example.Almanac+"/sync", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
	})
	<-arrived // A is inside the almanac's answer, holding the system.

	// B is asked to read the same system now. It does not reach it.
	// Its answer is 200 with the integration as stored: the running copy's
	// result shows when the list is read again. (The same skip happens to the
	// resync after a parent changes an address and to the first sync after
	// authorizing, when another copy's timer run holds the lock.)
	apitest.WantStatus(t, apitest.Do(t, b.AsParent(t), http.MethodPost, "/api/v1/integrations/"+example.Almanac+"/sync", nil), http.StatusOK)
	if got := asked.Load() - before; got != 1 {
		t.Fatalf("the almanac was asked %d times while A held it, want 1", got)
	}
	close(release)
	wg.Wait()

	// Once A is done, B may read it. Postgres frees the lock a moment after
	// A's connection closes, so B asks again until it gets through.
	deadline := time.Now().Add(10 * time.Second)
	for asked.Load()-before < 2 {
		if time.Now().After(deadline) {
			t.Fatalf("after A finished the almanac was asked %d times, want 2", asked.Load()-before)
		}
		apitest.Do(t, b.AsParent(t), http.MethodPost, "/api/v1/integrations/"+example.Almanac+"/sync", nil)
		time.Sleep(10 * time.Millisecond)
	}
}

func TestTwoCopiesSayTheDayChangedOnce(t *testing.T) {
	t.Parallel()
	a := moduletest.New(t)
	b := a.Twin(t)
	day := func(env *apitest.Env) func() error {
		for _, job := range env.Modules.Jobs() {
			if job.Name == "day.changed" {
				return func() error { return job.Run(t.Context()) }
			}
		}
		t.Fatal("no day job")
		return nil
	}
	runA, runB := day(a), day(b)
	heardA, heardB := a.Published(t), b.Published(t)

	// The first runs only remember the date.
	for _, run := range []func() error{runA, runB} {
		if err := run(); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(heardA()) + len(heardB()); got != 0 {
		t.Fatalf("the first runs published %d times", got)
	}

	// Midnight: both copies' jobs run at the same moment (an old leader and
	// a new one), and exactly one says so.
	a.Clock.Advance(24 * time.Hour)
	var wg sync.WaitGroup
	for _, run := range []func() error{runA, runB} {
		wg.Go(func() {
			if err := run(); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if got := len(heardA()) + len(heardB()); got != 1 {
		t.Fatalf("the day changing was published %d times, want 1", got)
	}
}

// A screen on either copy hears the day change once: the copy that said it
// hears its own, the other hears the one the bridge brought, and nothing is
// said again. Heard counts both kinds, so this holds what a household sees.
func TestEachCopyHearsTheDayChangeExactlyOnce(t *testing.T) {
	t.Parallel()
	a := moduletest.New(t)
	b := a.Twin(t)
	run := func(env *apitest.Env) func() error {
		for _, job := range env.Modules.Jobs() {
			if job.Name == "day.changed" {
				return func() error { return job.Run(t.Context()) }
			}
		}
		t.Fatal("no day job")
		return nil
	}
	runA, runB := run(a), run(b)
	onA, onB := a.Heard(t), b.Heard(t)
	for _, r := range []func() error{runA, runB} {
		if err := r(); err != nil {
			t.Fatal(err)
		}
	}
	a.Clock.Advance(24 * time.Hour)
	var wg sync.WaitGroup
	for _, r := range []func() error{runA, runB} {
		wg.Go(func() {
			if err := r(); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	// Collect for long enough for a wrong second delivery to land.
	var gotA, gotB []string
	deadline := time.Now().Add(5 * time.Second)
	for (len(gotA) == 0 || len(gotB) == 0) && time.Now().Before(deadline) {
		gotA = append(gotA, onA()...)
		gotB = append(gotB, onB()...)
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)
	gotA = append(gotA, onA()...)
	gotB = append(gotB, onB()...)
	if len(gotA) != 1 || len(gotB) != 1 {
		t.Fatalf("the day change reached a screen on A %d times (%v) and on B %d times (%v), want once each", len(gotA), gotA, len(gotB), gotB)
	}
}
