package example_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/apitest"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/moduletest"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The example module is the pattern the real ones copy, so it is held to
// working: listed like a real module, served by a real server, and driven
// through everything a service can bring. Nothing here names the example to
// the server beyond its one entry in the list.
//
// This is also the pattern for a module's own test: in the module's package,
// started with moduletest.New, in parallel with every other.
func TestTheExampleModuleWorksEndToEnd(t *testing.T) {
	t.Parallel()
	// One entry in the list is all a module needs.
	env := moduletest.New(t, apitest.WithModules(func(deps home.Deps) []modules.Module {
		return []modules.Module{
			{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(deps)}},
		}
	}))
	ctx := t.Context()
	registry := env.Modules
	wall := env.AsDevice(t)
	// A parent's PIN session does not outlive the days this test moves the
	// clock by, so each use signs in again.
	parent := func() *apitest.Client { return env.AsParent(t) }
	events := env.Published(t)

	plants := func() map[string]bool {
		t.Helper()
		resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/plants", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		dry := map[string]bool{}
		for _, p := range apitest.Decode[example.PlantList](t, resp).Plants {
			dry[p.Name] = p.IsDry
		}
		return dry
	}
	thirsty := func() []string {
		t.Helper()
		resp := apitest.Do(t, wall, http.MethodGet, "/api/v1/notices", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		up := apitest.Decode[wire.NoticeList](t, resp).Notices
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
		apitest.WantStatus(t, apitest.Do(t, parent(), http.MethodPut, "/api/v1/modules/"+example.ID, map[string]bool{"isEnabled": on}),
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
	if err := steps[0].Seed(ctx, &seed.Env{DB: env.DB}); err != nil {
		t.Fatal(err)
	}
	env.Clock.Advance(48 * time.Hour)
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

	// The log: each check said what it did, with what it found.
	looked := apitest.Do(t, parent(), http.MethodGet, "/api/v1/logs?module="+example.ID, nil)
	apitest.WantStatus(t, looked, http.StatusOK)
	if got := apitest.Decode[wire.LogList](t, looked).Entries; len(got) != 2 || got[0].Title != "Looked over the plants" ||
		got[0].ModuleName != "Plants" || !got[0].IsOK || len(got[0].Facts) != 2 || got[0].Facts[1] != (wire.LogFact{Label: "Dry", Value: "3"}) {
		t.Fatalf("the log after two checks: %+v", got)
	}

	// Routes, events and clearing: watering one takes its notice down and
	// tells the screens.
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/plants/Fern/watered", nil), http.StatusOK)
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
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodPut, "/api/v1/plants/Cactus/watered", nil), http.StatusNotFound)

	// Settings that do not fit never stop the module: it falls back to its
	// defaults (three days), under which nothing is dry yet.
	for _, bad := range []string{`{"dryAfterDays":"often"}`, `{"dryAfterDays":-4}`} {
		apitest.WantStatus(t, apitest.Do(t, parent(), http.MethodPut, "/api/v1/modules/"+example.ID+"/settings",
			map[string]json.RawMessage{"settings": json.RawMessage(bad)}), http.StatusOK)
		if got := plants(); got["Basil"] || got["Fig"] {
			t.Fatalf("with settings %s: %v, want the defaults", bad, got)
		}
	}

	// Off: its endpoints do not answer, its job rests, and it is stopped.
	switchTo(false)
	apitest.WantStatus(t, apitest.Do(t, wall, http.MethodGet, "/api/v1/plants", nil), http.StatusNotFound)
	env.Clock.Advance(30 * 24 * time.Hour)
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

// An outside system, start to finish: declared by the module, missing its
// token, set up by a parent, answering, failing and answering again. The
// almanac is a server this test runs; nothing here reaches the internet.
func TestTheExampleModuleReadsAnOutsideSystem(t *testing.T) {
	t.Parallel()
	var (
		isDown atomic.Bool
		asked  atomic.Int32
	)
	almanac := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		switch {
		case isDown.Load():
			w.WriteHeader(http.StatusBadGateway)
		case r.Header.Get("Authorization") != "Bearer sesame":
			w.WriteHeader(http.StatusUnauthorized)
		default:
			_, _ = w.Write([]byte(`{"tip":"Water in the morning."}`))
		}
	}))
	t.Cleanup(almanac.Close)

	listed := func(deps home.Deps) []modules.Module {
		return []modules.Module{
			{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(deps)}},
		}
	}
	find := func(t *testing.T, env *apitest.Env) wire.Integration {
		t.Helper()
		resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		for _, i := range apitest.Decode[wire.IntegrationList](t, resp).Integrations {
			if i.Key == example.Almanac {
				return i
			}
		}
		t.Fatal("the almanac is not among the integrations")
		return wire.Integration{}
	}
	sync := func(t *testing.T, env *apitest.Env) error {
		t.Helper()
		for _, job := range env.Modules.Jobs() {
			if job.Name == example.Almanac+".sync" {
				return job.Run(t.Context())
			}
		}
		t.Fatal("the almanac's job is not among the registry's")
		return nil
	}

	// Without its token it needs setting up, and says which variable. The
	// job does nothing and is not an error.
	bare := moduletest.New(t, apitest.WithModules(listed))
	if got := find(t, bare); got.State != "needs_setup" || got.Module != example.ID ||
		!slices.Equal(got.MissingEnv, []string{"INTEGRATION_EXAMPLE_ALMANAC_TOKEN"}) {
		t.Fatalf("with no token: %+v", got)
	}
	if err := sync(t, bare); err != nil || asked.Load() != 0 {
		t.Fatalf("a sync that is not set up: error %v after %d calls, want neither", err, asked.Load())
	}
	apitest.WantStatus(t, apitest.Do(t, bare.AsParent(t), http.MethodPost, "/api/v1/integrations/"+example.Almanac+"/check", nil),
		http.StatusConflict)

	// With the token it still needs its address, which a parent sets.
	env := moduletest.New(t, apitest.WithModules(listed),
		apitest.WithSecrets(map[string]map[string]string{example.Almanac: {"TOKEN": "sesame"}}))
	if err := env.Modules.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := find(t, env); got.State != "needs_setup" || len(got.MissingEnv) != 0 {
		t.Fatalf("with a token and no address: %+v", got)
	}
	set := apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}})
	apitest.WantStatus(t, set, http.StatusOK)
	if got := apitest.Decode[wire.Integration](t, set); got.State != "ready" || got.Fields[0].Value != almanac.URL {
		t.Fatalf("after setting the address: %+v", got)
	}
	// A setting it never declared is refused, and so is the wall.
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"token": "sesame"}}), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}}), http.StatusForbidden)

	// The sync reads the tip, and Admin says it is connected.
	if err := sync(t, env); err != nil {
		t.Fatal(err)
	}
	plants := apitest.Decode[example.PlantList](t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/plants", nil))
	if plants.Tip != "Water in the morning." {
		t.Fatalf("tip %q", plants.Tip)
	}
	if got := find(t, env); got.State != "connected" || got.OKAt == nil || got.Failure != "" || !got.CanSync || got.NextSyncAt == nil {
		t.Fatalf("after a good sync: %+v", got)
	}
	// It is not due again until its pace has passed: the job asks nothing.
	before := asked.Load()
	if err := sync(t, env); err != nil || asked.Load() != before {
		t.Fatalf("a sync that is not due: error %v, %d calls", err, asked.Load()-before)
	}

	// When it stops answering, the job fails, Admin says why in a sentence
	// that names nothing, and the parents get one notice however often it
	// is tried.
	notices := func() []wire.Notice {
		t.Helper()
		resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/notices", nil)
		return apitest.Decode[wire.NoticeList](t, resp).Notices
	}
	isDown.Store(true)
	for range 2 {
		// The job runs the sync when it is due, which the clock decides.
		env.Clock.Advance(7 * time.Hour)
		if err := sync(t, env); !errors.Is(err, outside.ErrUnreachable) {
			t.Fatalf("a sync against a dead almanac: %v, want ErrUnreachable", err)
		}
	}
	failing := find(t, env)
	if failing.State != "failing" || failing.Failure != "It did not answer." || failing.OKAt == nil {
		t.Fatalf("while it is down: %+v", failing)
	}
	if up := notices(); len(up) != 1 || up[0].Type != "admin.integration" || up[0].Subject != example.Almanac ||
		up[0].Title != "Almanac is not answering" {
		t.Fatalf("notices while it is down: %+v", up)
	}
	for _, text := range []string{failing.Failure, notices()[0].Detail} {
		if strings.Contains(text, "sesame") || strings.Contains(text, almanac.URL) {
			t.Fatalf("what a screen is told names the secret or the address: %q", text)
		}
	}

	// A parent asking from Admin is the same check, and its answer is the
	// integration as it now is. Back up, the notice comes down.
	isDown.Store(false)
	checked := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+example.Almanac+"/check", nil)
	apitest.WantStatus(t, checked, http.StatusOK)
	if got := apitest.Decode[wire.Integration](t, checked); got.State != "connected" {
		t.Fatalf("after it came back: %+v", got)
	}
	if up := notices(); len(up) != 0 {
		t.Fatalf("notices after it came back: %+v", up)
	}

	// "Sync now" does not wait for the timer, and the log has every attempt,
	// newest first, saying why, how it went and which calls it made.
	synced := apitest.Do(t, env.AsParent(t), http.MethodPost, "/api/v1/integrations/"+example.Almanac+"/sync", nil)
	apitest.WantStatus(t, synced, http.StatusOK)
	logs := func(query string) wire.LogList {
		t.Helper()
		resp := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?"+query, nil)
		apitest.WantStatus(t, resp, http.StatusOK)
		return apitest.Decode[wire.LogList](t, resp)
	}
	fact := func(e wire.LogEntry, label string) string {
		for _, f := range e.Facts {
			if f.Label == label {
				return f.Value
			}
		}
		return ""
	}
	all := logs("routine=true&subject=" + example.Almanac).Entries
	said := make([]string, 0, len(all))
	for _, e := range all {
		said = append(said, e.Kind+" "+fact(e, "Why"))
		if !e.IsOK && e.Detail != "It did not answer." {
			t.Fatalf("a failed run says %q", e.Detail)
		}
		// A sentence names nothing; a call names where it went and never
		// what it carried.
		if strings.Contains(e.Detail, almanac.URL) || strings.Contains(e.Title, almanac.URL) {
			t.Fatalf("an entry's words name the address: %+v", e)
		}
		for _, step := range e.Steps {
			if strings.Contains(step.Label+step.Note, "sesame") || strings.Contains(step.Label, "?") {
				t.Fatalf("a call in the log carries a secret or a query: %+v", step)
			}
		}
	}
	if !slices.Equal(said, []string{
		"sync Someone asked", "check Someone asked", "sync It was due", "sync It was due", "sync It was due",
	}) {
		t.Fatalf("the log: %v", said)
	}
	oldest, failed := all[4], all[2]
	if !oldest.IsOK || fact(oldest, "Fetched") != "1" || fact(oldest, "Changed") != "1" || oldest.IsQuiet ||
		len(oldest.Steps) != 1 || oldest.Steps[0].Result != "200" || !strings.HasPrefix(oldest.Steps[0].Label, "GET 127.0.0.1") ||
		oldest.ModuleName != "Plants" || oldest.Title != "Read Almanac" {
		t.Fatalf("the first read: %+v", oldest)
	}
	if failed.IsOK || len(failed.Steps) != 1 || failed.Steps[0].IsOK || failed.Steps[0].Result != "502" {
		t.Fatalf("a failed read: %+v", failed)
	}
	// The read a parent asked for changed nothing: it is routine, and left
	// out until asked for. A check someone asked for is always worth seeing.
	if !all[0].IsQuiet || all[1].IsQuiet {
		t.Fatalf("which are routine: %+v", all[:2])
	}
	if got := logs("subject=" + example.Almanac).Entries; len(got) != 4 {
		t.Fatalf("without the routine ones: %d entries", len(got))
	}
	if got := logs("result=failed&subject=" + example.Almanac); len(got.Entries) != 2 || got.HasMore {
		t.Fatalf("what failed: %+v", got)
	}
	if got := logs("kind=check&result=ok"); len(got.Entries) != 1 || got.Entries[0].Title != "Checked Almanac" {
		t.Fatalf("the checks that worked: %+v", got)
	}
	if got := logs("routine=true&limit=2"); len(got.Entries) != 2 || !got.HasMore {
		t.Fatalf("the newest two: %+v", got)
	}
	if got := logs("subject=nothing_by_this_name"); len(got.Entries) != 0 || got.Entries == nil {
		t.Fatalf("about something nobody declares: %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?result=maybe", nil),
		http.StatusUnprocessableEntity)
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/logs", nil), http.StatusForbidden)

	// Switched off while it is failing: the notice comes down, Admin no
	// longer lists it, nothing about it answers and its job asks nothing.
	isDown.Store(true)
	env.Clock.Advance(7 * time.Hour)
	if err := sync(t, env); !errors.Is(err, outside.ErrUnreachable) || len(notices()) != 1 {
		t.Fatalf("failing before it is switched off: %v, %d notices", err, len(notices()))
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/modules/"+example.ID,
		wire.ModuleInput{IsEnabled: false}), http.StatusOK)
	if up := notices(); len(up) != 0 {
		t.Fatalf("notices once its module is off: %+v", up)
	}
	list := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/integrations", nil)
	for _, i := range apitest.Decode[wire.IntegrationList](t, list).Integrations {
		if i.Key == example.Almanac {
			t.Fatal("Admin lists the integration of a module that is off")
		}
	}
	for _, call := range [][2]string{
		{http.MethodPost, "/sync"}, {http.MethodPost, "/check"}, {http.MethodPost, "/authorize"},
	} {
		apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), call[0], "/api/v1/integrations/"+example.Almanac+call[1], nil),
			http.StatusNotFound)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}}), http.StatusNotFound)
	before = asked.Load()
	env.Clock.Advance(7 * time.Hour)
	if err := sync(t, env); err != nil || asked.Load() != before || len(notices()) != 0 {
		t.Fatalf("the job of a module that is off: error %v, %d calls, %d notices", err, asked.Load()-before, len(notices()))
	}
}
