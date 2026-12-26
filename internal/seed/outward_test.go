package seed_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/fitness"
	"github.com/coltoneshaw/homedashboard/internal/house"
	"github.com/coltoneshaw/homedashboard/internal/idle"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/mock/google"
	"github.com/coltoneshaw/homedashboard/internal/mock/hear"
	"github.com/coltoneshaw/homedashboard/internal/mock/homeassistant"
	"github.com/coltoneshaw/homedashboard/internal/mock/immich"
	"github.com/coltoneshaw/homedashboard/internal/mock/mealie"
	"github.com/coltoneshaw/homedashboard/internal/mock/read"
	"github.com/coltoneshaw/homedashboard/internal/mock/seerr"
	"github.com/coltoneshaw/homedashboard/internal/mock/speech"
	"github.com/coltoneshaw/homedashboard/internal/mock/strava"
	"github.com/coltoneshaw/homedashboard/internal/mock/ynab"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	moneyynab "github.com/coltoneshaw/homedashboard/internal/money/ynab"
	"github.com/coltoneshaw/homedashboard/internal/movies"
	speechmod "github.com/coltoneshaw/homedashboard/internal/speech"
	"github.com/coltoneshaw/homedashboard/internal/voice"
)

// standIns are the stand-in each integration's calls go to in this test,
// by the integration's key.
var standIns = map[string]func(func() time.Time) http.Handler{
	moneyynab.Key: ynab.New, calendar.Google: google.New, fitness.Strava: strava.New,
	idle.ImmichKey: immich.New, movies.SeerrKey: seerr.New, meals.MealieKey: mealie.New,
	house.Key: homeassistant.New, speechmod.Key: speech.New, voice.Key: hear.New, voice.ReadKey: read.New,
}

// readPosts are the calls that use POST but change nothing in the outside
// system: a token swap, Home Assistant's template and Immich's album search,
// which only read.
var readPosts = map[string]bool{
	"POST /token":               true,
	"POST /oauth/token":         true,
	"POST /api/template":        true,
	"POST /api/search/metadata": true,
}

// outward counts what reached an outside system and fails the test on any
// call that could change something there.
type outward struct {
	t     *testing.T
	mu    sync.Mutex
	calls int
}

// guard wraps next: a GET, a HEAD or a read POST goes through; anything else
// fails the test, naming the system, and is refused.
func (o *outward) guard(system string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		o.mu.Lock()
		o.calls++
		o.mu.Unlock()
		if r.Method == http.MethodGet || r.Method == http.MethodHead || readPosts[r.Method+" "+r.URL.Path] {
			next.ServeHTTP(w, r)
			return
		}
		o.t.Errorf("%s got %s %s: the seed, a sync, a job or a read wrote to an outside system", system, r.Method, r.URL.Path)
		http.Error(w, "no outside write in this test", http.StatusForbidden)
	})
}

// connected is the options for a test server with every integration
// connected to its guarded stand-in, and every other outside address
// guarded and answering 503.
func (o *outward) connected() []apitest.Option {
	t := o.t
	now := func() time.Time { return apitest.Now }
	var opts []apitest.Option
	secrets := map[string]map[string]string{}
	routed := map[string]bool{}
	for _, in := range modules.StandIns() {
		build, ok := standIns[in.Key]
		if !ok {
			t.Fatalf("no stand-in in this test for %q: add it to standIns", in.Key)
		}
		srv := httptest.NewServer(o.guard(in.Name, build(now)))
		t.Cleanup(srv.Close)
		for _, route := range in.Routes {
			opts = append(opts, apitest.WithOutside(route.From, srv.URL+route.Path))
			routed[route.From] = true
		}
		secrets[in.Key] = in.Secrets
	}
	// Every other address a test server can call answers 503, but is
	// still guarded: a webhook or a ping sent there fails the test too.
	closed := httptest.NewServer(o.guard("an outside address", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "no outside system in a test", http.StatusServiceUnavailable)
	})))
	t.Cleanup(closed.Close)
	for _, real := range apitest.RealSystems() {
		if !routed[real] {
			opts = append(opts, apitest.WithOutside(real, closed.URL))
		}
	}
	return append(opts, apitest.WithSecrets(secrets))
}

// TestSeedSyncsAndJobsWriteNothingOutside seeds the household with every
// integration connected to its stand-in, then runs one sync of each and one
// run of every job. None of it may write to an outside system: a write
// there, a webhook or a phone ping included, is only ever a person's own
// action. Every address a test server can call is guarded, so a new
// outward call fails here.
func TestSeedSyncsAndJobsWriteNothingOutside(t *testing.T) {
	t.Parallel()
	o := &outward{t: t}
	env := moduletest.New(t, o.connected()...)
	env.Seeded(t)
	for _, job := range env.Modules.Jobs() {
		// A job may fail against a stand-in; only what it sends is tested.
		if err := job.Run(t.Context()); err != nil {
			t.Logf("%s: %v", job.Name, err)
		}
	}
	if o.calls == 0 {
		t.Fatal("no call reached a stand-in: the test is not looking at anything")
	}
}
