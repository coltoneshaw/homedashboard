package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The example module is the pattern the real ones copy, so it is held to
// working: listed like a real module, served by a real server, and driven
// through everything a service can bring. Nothing here names the example to
// the server beyond its one entry in the list.
func TestTheExampleModuleWorksEndToEnd(t *testing.T) {
	ts := newTestServer(t)
	ctx := t.Context()

	// One entry in the list is all a module needs.
	registry := modules.Of(ts.Modules.Deps(), []modules.Module{
		{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(ts.Modules.Deps())}},
	})
	s := New(Deps{Home: registry.Deps(), Modules: registry, Auth: ts.Auth})
	s.ui = fstest.MapFS{"index.html": {Data: []byte("<html></html>")}}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	there := *ts
	there.URL = srv.URL
	at := func(c *testClient) *testClient {
		moved := *c
		moved.ts = &there
		return &moved
	}
	wall := at(ts.asDevice(t))
	// A parent's PIN session does not outlive the days this test moves the
	// clock by, so each use signs in again.
	parent := func() *testClient { return at(ts.asParent(t)) }
	events := ts.published(t)

	plants := func() map[string]bool {
		t.Helper()
		resp := do(t, wall, http.MethodGet, "/api/v1/plants", nil)
		wantStatus(t, resp, http.StatusOK)
		dry := map[string]bool{}
		for _, p := range decode[example.PlantList](t, resp).Plants {
			dry[p.Name] = p.IsDry
		}
		return dry
	}
	thirsty := func() []string {
		t.Helper()
		resp := do(t, wall, http.MethodGet, "/api/v1/notices", nil)
		wantStatus(t, resp, http.StatusOK)
		up := decode[wire.NoticeList](t, resp).Notices
		subjects := make([]string, 0, len(up))
		for _, n := range up {
			if n.Type != "example.thirsty" || n.Module != example.ID {
				t.Fatalf("a notice that is not the example's: %+v", n)
			}
			subjects = append(subjects, n.Subject)
		}
		slices.Sort(subjects)
		return subjects
	}
	check := func() {
		t.Helper()
		for _, job := range registry.Jobs() {
			if job.Name != "example.check" {
				continue
			}
			if err := job.Run(ctx); err != nil {
				t.Fatal(err)
			}
			return
		}
		t.Fatal("the example's job is not among the registry's")
	}
	switchTo := func(on bool) {
		t.Helper()
		wantStatus(t, do(t, parent(), http.MethodPut, "/api/v1/modules/"+example.ID, map[string]bool{"isEnabled": on}),
			http.StatusOK)
	}

	// Start: the module comes on and takes stock.
	if err := registry.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if got := plants(); len(got) != 3 || got["Fern"] {
		t.Fatalf("freshly started: %v, want three plants and none dry", got)
	}

	// Seed and settings: the seed sets two days, and the service reads it.
	steps := registry.SeedSteps()
	if len(steps) != 1 {
		t.Fatalf("%d seed steps, want the example's one", len(steps))
	}
	if err := steps[0].Seed(ctx, &seed.Env{DB: ts.DB}); err != nil {
		t.Fatal(err)
	}
	ts.Clock.Advance(48 * time.Hour)
	if got := plants(); !got["Fern"] || !got["Basil"] || !got["Fig"] {
		t.Fatalf("two days on with the seeded setting: %v, want all dry", got)
	}

	// Jobs and notices: the check says so once, however often it runs.
	events()
	check()
	check()
	if got := thirsty(); !slices.Equal(got, []string{"Basil", "Fern", "Fig"}) {
		t.Fatalf("notices after the check: %v", got)
	}
	raised := 0
	for _, e := range events() {
		if e == "notice.raised: notices" {
			raised++
		}
	}
	if raised != 3 {
		t.Fatalf("%d notices went out as new, want 3: a second check must not raise them again", raised)
	}

	// Routes, events and clearing: watering one takes its notice down and
	// tells the screens.
	wantStatus(t, do(t, wall, http.MethodPut, "/api/v1/plants/Fern/watered", nil), http.StatusOK)
	if got := events(); !slices.Equal(got, []string{"notice.cleared: notices", "example.watered: example"}) {
		t.Fatalf("events after watering: %v", got)
	}
	if got := thirsty(); !slices.Equal(got, []string{"Basil", "Fig"}) {
		t.Fatalf("notices after watering the fern: %v", got)
	}
	if plants()["Fern"] {
		t.Fatal("the fern is still dry after being watered")
	}
	// Errors: a plant that is not there is a 404, through kit.Fail.
	wantStatus(t, do(t, wall, http.MethodPut, "/api/v1/plants/Cactus/watered", nil), http.StatusNotFound)

	// Settings that do not fit never stop the module: it falls back to its
	// defaults (three days), under which nothing is dry yet.
	for _, bad := range []string{`{"dryAfterDays":"often"}`, `{"dryAfterDays":-4}`} {
		wantStatus(t, do(t, parent(), http.MethodPut, "/api/v1/modules/"+example.ID+"/settings",
			map[string]json.RawMessage{"settings": json.RawMessage(bad)}), http.StatusOK)
		if got := plants(); got["Basil"] || got["Fig"] {
			t.Fatalf("with settings %s: %v, want the defaults", bad, got)
		}
	}

	// Off: its endpoints do not answer, its job rests, and it is stopped.
	switchTo(false)
	wantStatus(t, do(t, wall, http.MethodGet, "/api/v1/plants", nil), http.StatusNotFound)
	ts.Clock.Advance(30 * 24 * time.Hour)
	events()
	check()
	if got := events(); len(got) != 0 {
		t.Fatalf("the job ran while the module was off: %v", got)
	}
	if registry.Running(example.ID) {
		t.Fatal("the module is still running after being switched off")
	}

	// On again: started afresh.
	switchTo(true)
	if got := plants(); len(got) != 3 || got["Basil"] {
		t.Fatalf("switched back on: %v, want three plants, none dry", got)
	}
}
