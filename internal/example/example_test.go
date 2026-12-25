package example_test

import (
	"encoding/json"
	"errors"
	"io"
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
	looked := apitest.Do(t, parent(), http.MethodGet, "/api/v1/logs?source=service&module="+example.ID, nil)
	apitest.WantStatus(t, looked, http.StatusOK)
	if got := apitest.Decode[wire.LogList](t, looked).Entries; len(got) != 2 || got[0].Message != "Looked over the plants" ||
		got[0].ModuleName != "Plants" || got[0].Level != "info" || got[0].Caller != "example.check" || len(got[0].Fields) != 2 ||
		got[0].Fields["dry"] != "3" || got[0].Actor.Kind != "system" || got[0].Source != "service" {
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

	// On again: the rows were there all along and starting changes none, so
	// the plants are as dry as a month without water left them.
	switchTo(true)
	if got := plants(); len(got) != 3 || !got["Basil"] || !got["Fern"] || !got["Fig"] {
		t.Fatalf("switched back on: %v, want the same three plants, still dry", got)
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
	set := apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}})
	apitest.WantStatus(t, set, http.StatusOK)
	if got := apitest.Decode[wire.Integration](t, set); got.State != "connected" || got.Fields[0].Value != almanac.URL {
		// The token is in the environment, so the save's own check proved it.
		t.Fatalf("after setting the address: %+v", got)
	}
	// A setting it never declared is refused, and so is the wall.
	apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"token": "sesame"}}), http.StatusUnprocessableEntity)
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}}), http.StatusForbidden)

	// The save's own check was a moment ago, so the job is not due: the sync
	// reads the tip once its pace has passed, and Admin says it is connected.
	env.Clock.Advance(7 * time.Hour)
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
	// Only a parent is told: the bare wall and a kid read no admin.integration.
	for name, reader := range map[string]*apitest.Client{
		"bare wall": env.AsDevice(t),
		"kid":       env.AsPerson(t, env.Person(t, "Fi").ID),
	} {
		resp := apitest.Do(t, reader, http.MethodGet, "/api/v1/notices", nil)
		for _, n := range apitest.Decode[wire.NoticeList](t, resp).Notices {
			if n.Type == "admin.integration" {
				t.Fatalf("%s was told %+v while the almanac is down", name, n)
			}
		}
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
	all := logs("level=debug,info,warn,error&subject=" + example.Almanac).Entries
	said := make([]string, 0, len(all))
	for _, e := range all {
		said = append(said, e.Kind+" "+e.Fields["why"]+" "+e.Actor.Kind)
		if e.Level == "error" && (e.Detail != "It did not answer." || e.Code != "upstream_unreachable" ||
			!strings.Contains(e.Error, "answered 502")) {
			t.Fatalf("a failed run says %+v", e)
		}
		// A sentence names nothing; a call names where it went and never
		// what it carried.
		if strings.Contains(e.Detail, almanac.URL) || strings.Contains(e.Message, almanac.URL) {
			t.Fatalf("an entry's words name the address: %+v", e)
		}
		if strings.Contains(e.Error, "sesame") || strings.Contains(e.Error, "?") {
			t.Fatalf("an entry's error carries a secret or a query: %+v", e)
		}
		for _, call := range e.Calls {
			if strings.Contains(call.Request+call.Note, "sesame") || strings.Contains(call.Request, "?") {
				t.Fatalf("a call in the log carries a secret or a query: %+v", call)
			}
		}
	}
	// A parent asked for the two newest, from a screen; the job made the
	// rest, and the oldest is the check the save of the address ran.
	if !slices.Equal(said, []string{
		"sync manual person", "check check person", "sync timer system", "sync timer system", "sync timer system",
		"check check person",
	}) {
		t.Fatalf("the log: %v", said)
	}
	oldest, failed := all[4], all[2]
	// The save's check already kept the tip, so this first sync changed nothing.
	if oldest.Level != "debug" || oldest.Code != "" || oldest.Error != "" || oldest.Fields["fetched"] != "1" ||
		oldest.Fields["changed"] != "0" || oldest.Caller != "example.sync" || oldest.Source != "sync" ||
		oldest.IP != "" || oldest.RequestID != "" ||
		len(oldest.Calls) != 1 || oldest.Calls[0].Status != "200" || !strings.HasPrefix(oldest.Calls[0].Request, "GET 127.0.0.1") ||
		oldest.ModuleName != "Plants" || oldest.Message != "Read Almanac" {
		t.Fatalf("the first read: %+v", oldest)
	}
	if failed.Level != "error" || len(failed.Calls) != 1 || failed.Calls[0].IsOK || failed.Calls[0].Status != "502" {
		t.Fatalf("a failed read: %+v", failed)
	}
	// The read a parent asked for changed nothing: it is debug, and left
	// out until asked for. A check someone asked for is always worth seeing.
	if all[0].Level != "debug" || all[1].Level != "info" || all[0].RequestID == "" || all[0].IP == "" {
		t.Fatalf("which are routine: %+v", all[:2])
	}
	if got := logs("subject=" + example.Almanac).Entries; len(got) != 4 {
		t.Fatalf("without the routine ones: %d entries", len(got))
	}
	if got := logs("level=error&subject=" + example.Almanac); len(got.Entries) != 2 || got.HasMore {
		t.Fatalf("what failed: %+v", got)
	}
	if got := logs("code=upstream_unreachable"); len(got.Entries) != 2 || !slices.Contains(got.Codes, "upstream_unreachable") {
		t.Fatalf("by code: %+v", got)
	}
	if got := logs("source=sync&kind=check&q=almanac"); len(got.Entries) != 2 || got.Entries[0].Message != "Checked Almanac" {
		t.Fatalf("the checks that worked: %+v", got)
	}
	if got := logs("source=sync&level=debug,info,warn,error&limit=2"); len(got.Entries) != 2 || !got.HasMore {
		t.Fatalf("the newest two: %+v", got)
	}
	if got := logs("subject=nothing_by_this_name"); len(got.Entries) != 0 || got.Entries == nil {
		t.Fatalf("about something nobody declares: %+v", got)
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs?level=loud", nil),
		http.StatusUnprocessableEntity)
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/logs", nil), http.StatusForbidden)

	// The audit: every change made through the API is in the log with who
	// made it, from where and how it was answered; a read is not.
	audit := logs("source=api&level=debug,info,warn,error").Entries
	byKind := map[string]wire.LogEntry{}
	for _, e := range audit {
		if e.Method == http.MethodGet {
			t.Fatalf("a read that worked is in the log: %+v", e)
		}
		if _, seen := byKind[e.Kind+" "+e.Level]; !seen {
			byKind[e.Kind+" "+e.Level] = e
		}
	}
	syncAsked, found := byKind["sync-integration info"]
	if !found || syncAsked.Module != "platform" || syncAsked.ModuleName != "Platform" || syncAsked.Caller != "sync-integration" || syncAsked.Message != "Request completed" || syncAsked.Method != http.MethodPost ||
		syncAsked.Actor.Kind != "person" || syncAsked.Actor.PersonID == nil || syncAsked.Actor.DeviceID == nil || syncAsked.Actor.Name == "" ||
		syncAsked.IP == "" || syncAsked.RequestID == "" || syncAsked.Status != http.StatusOK ||
		syncAsked.Path != "/api/v1/integrations/"+example.Almanac+"/sync" || syncAsked.Code != "" {
		t.Fatalf("a parent asking for a read: %+v (of %d)", syncAsked, len(audit))
	}
	// The same request's id finds what it did and what was done for it.
	if got := logs("level=debug,info,warn,error&q=" + syncAsked.RequestID).Entries; len(got) != 2 || got[0].Source != "api" || got[1].Source != "sync" {
		t.Fatalf("one request, followed by its id: %+v", got)
	}
	// What was refused is a warning with a code, and names who tried: the
	// screen nobody was signed in on, a moment ago.
	refused := logs("source=api&code=forbidden&level=warn,error").Entries
	if len(refused) == 0 || refused[0].Level != "warn" || refused[0].Actor.Kind != "device" || refused[0].Actor.DeviceID == nil ||
		refused[0].Error == "" || refused[0].Status != http.StatusForbidden || refused[0].Message != "Request refused" {
		t.Fatalf("what was refused: %+v", refused)
	}

	// Exported, it is a file a log collector reads: one JSON object a
	// line, oldest first, each the record the screen is given.
	exported := apitest.Do(t, env.AsParent(t), http.MethodGet, "/api/v1/logs/export?level=debug,info,warn,error&subject="+example.Almanac, nil)
	apitest.WantStatus(t, exported, http.StatusOK)
	if got := exported.Header.Get("Content-Type"); got != "application/x-ndjson" {
		t.Fatalf("the export is %q", got)
	}
	if got := exported.Header.Get("Content-Disposition"); !strings.HasPrefix(got, `attachment; filename="homedashboard-logs-`) {
		t.Fatalf("the export is not a file to keep: %q", got)
	}
	raw, err := io.ReadAll(exported.Body)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 6 {
		t.Fatalf("%d lines exported, want 6 (the first is the check the save ran):\n%s", len(lines), raw)
	}
	var oldestLine, failedLine wire.LogEntry
	if err := json.Unmarshal([]byte(lines[1]), &oldestLine); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(lines[3]), &failedLine); err != nil {
		t.Fatal(err)
	}
	if oldestLine.ID != oldest.ID || oldestLine.Level != "debug" || oldestLine.Message != "Read Almanac" ||
		oldestLine.Caller != "example.sync" || oldestLine.Time.IsZero() || oldestLine.Fields["fetched"] != "1" ||
		len(oldestLine.Calls) != 1 || oldestLine.Actor.Kind != "system" {
		t.Fatalf("the oldest line: %s", lines[1])
	}
	if failedLine.Level != "error" || failedLine.Code != "upstream_unreachable" || failedLine.Calls[0].Status != "502" ||
		!strings.Contains(failedLine.Error, "answered 502") {
		t.Fatalf("a failed line: %s", lines[3])
	}
	if strings.Contains(string(raw), "sesame") {
		t.Fatal("the export carries the secret")
	}
	apitest.WantStatus(t, apitest.Do(t, env.AsDevice(t), http.MethodGet, "/api/v1/logs/export", nil), http.StatusForbidden)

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
	apitest.WantStatus(t, apitest.Do(t, env.AsParentWithPIN(t), http.MethodPut, "/api/v1/integrations/"+example.Almanac,
		wire.IntegrationInput{Settings: map[string]string{"url": almanac.URL}}), http.StatusNotFound)
	before = asked.Load()
	env.Clock.Advance(7 * time.Hour)
	if err := sync(t, env); err != nil || asked.Load() != before || len(notices()) != 0 {
		t.Fatalf("the job of a module that is off: error %v, %d calls, %d notices", err, asked.Load()-before, len(notices()))
	}
}
