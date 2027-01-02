package modules_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/example"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
	"github.com/coltoneshaw/homedashboard/internal/wire"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// The pages the server lists and the routes the frontend answers must be
// the same addresses: the dock and the router show a reader only the pages
// the server sends them, so a route the server does not know would never
// open, and a page the frontend does not have would be a rule over nothing.
// docs/catalogue.json is the frontend's manifests as data, held current by
// its own test.
func TestThePagesMatchTheFrontend(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../docs/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalogue struct {
		Modules []struct {
			ID    string   `json:"id"`
			Pages []string `json:"pages"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(raw, &catalogue); err != nil {
		t.Fatal(err)
	}
	frontend := map[string][]string{}
	for _, entry := range catalogue.Modules {
		frontend[entry.ID] = entry.Pages
	}
	things := map[string]bool{}
	for _, m := range modules.New(home.Deps{}).All() {
		server := make([]string, 0, len(m.Pages))
		for _, p := range m.Pages {
			server = append(server, p.Path)
			if p.Under != "" && !slices.ContainsFunc(m.Pages, func(each modules.Page) bool { return each.Path == p.Under }) {
				t.Errorf("%s: %s is under %s, which is not one of its pages", m.ID, p.Path, p.Under)
			}
		}
		if !slices.Equal(server, frontend[m.ID]) {
			t.Errorf("%s: the server lists the pages %v, its manifest has %v", m.ID, server, frontend[m.ID])
		}
		kids := 0
		for _, p := range m.Pages {
			if p.KidName != "" {
				kids++
			}
		}
		listed := m.PageThings()
		if want := len(m.Pages) + kids; m.Core && len(listed) != 0 || !m.Core && len(listed) != want {
			t.Errorf("%s: %d pages as %d things", m.ID, want, len(listed))
		}
		for i, thing := range listed {
			if things[thing.ID] || !strings.HasPrefix(thing.ID, m.ID+".page") || thing.Name == "" {
				t.Errorf("%s: the page thing %+v", m.ID, thing)
			}
			things[thing.ID] = true
			// Each comes after the page it is under.
			if thing.Parent != "" && !slices.ContainsFunc(listed[:i], func(each home.Thing) bool { return each.ID == thing.Parent }) {
				t.Errorf("%s: %s is listed before %s", m.ID, thing.ID, thing.Parent)
			}
		}
	}
}

// A board item's widget must match the pattern on wire.BoardItem (the
// database holds the same one), so a widget whose id does not fit can never be
// arranged or saved. The pattern is read from the wire type's tag.
func TestEveryWidgetIDFitsABoardItem(t *testing.T) {
	t.Parallel()
	field, ok := reflect.TypeOf(wire.BoardItem{}).FieldByName("Widget")
	if !ok {
		t.Fatal("wire.BoardItem has no Widget field")
	}
	pattern, err := regexp.Compile(field.Tag.Get("pattern"))
	if err != nil || field.Tag.Get("pattern") == "" {
		t.Fatalf("the Widget pattern: %q: %v", field.Tag.Get("pattern"), err)
	}
	raw, err := os.ReadFile("../../docs/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalogue struct {
		Modules []struct {
			ID      string `json:"id"`
			Widgets []struct {
				ID string `json:"id"`
			} `json:"widgets"`
		} `json:"modules"`
	}
	if err := json.Unmarshal(raw, &catalogue); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, m := range catalogue.Modules {
		for _, w := range m.Widgets {
			seen++
			if !pattern.MatchString(w.ID) {
				t.Errorf("%s: the widget id %q does not fit %s", m.ID, w.ID, pattern)
			}
		}
	}
	if seen == 0 {
		t.Error("the catalogue lists no widgets")
	}
}

var moduleID = regexp.MustCompile(`(?m)^  id: '([a-z]+)',$`)

// The server's list and the frontend's folders must name the same modules:
// one the server does not know cannot be switched, and one the frontend does
// not have is a switch that does nothing.
func TestTheListMatchesTheFrontend(t *testing.T) {
	t.Parallel()
	manifests, err := filepath.Glob("../../web/src/modules/*/module.ts")
	if err != nil || len(manifests) == 0 {
		t.Fatalf("no module manifests found: %v", err)
	}
	frontend := make([]string, 0, len(manifests))
	for _, path := range manifests {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m := moduleID.FindSubmatch(src)
		if m == nil {
			t.Fatalf("%s: no id found", path)
		}
		if got, folder := string(m[1]), filepath.Base(filepath.Dir(path)); got != folder {
			t.Errorf("%s: id %q is not its folder's name", path, got)
		}
		frontend = append(frontend, string(m[1]))
	}
	registry := modules.New(home.Deps{})
	server := make([]string, 0, len(registry.All()))
	seen := map[string]bool{}
	for _, m := range registry.All() {
		if seen[m.ID] {
			t.Errorf("%q is listed twice", m.ID)
		}
		seen[m.ID] = true
		if m.Name == "" || m.About == "" {
			t.Errorf("%q needs a name and a line about it", m.ID)
		}
		server = append(server, m.ID)
	}
	slices.Sort(frontend)
	slices.Sort(server)
	if !slices.Equal(frontend, server) {
		t.Fatalf("frontend has %v, server has %v", frontend, server)
	}
	if _, ok := registry.Find("today"); !ok {
		t.Fatal("Find did not find today")
	}
	if _, ok := registry.Find("nope"); ok {
		t.Fatal("Find found a module that is not there")
	}
}

// What the shared screens read is found from what the services implement.
func TestNewConnectsWhatTheServicesOffer(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC))
	bus := events.NewBus(clk, slog.New(slog.DiscardHandler))
	src := &home.Sources{}
	registry := modules.New(home.Deps{Bus: bus, Clock: clk, Src: src})

	keys := make([]string, 0, len(src.Todos))
	for _, source := range src.Todos {
		keys = append(keys, source.Key())
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"chore", "goal", "list", "mealPrep", "task"}) {
		t.Errorf("to-do sources: %v", keys)
	}
	// People is core, so its tasks cannot be switched away. A row given on a
	// list tells the lists' topic.
	want := map[string]string{"chore": "chores", "goal": "goals", "mealPrep": "meals", "list": "lists"}
	if !maps.Equal(src.TodoModule, want) {
		t.Errorf("which module each source is: %v, want %v", src.TodoModule, want)
	}
	// Chores (travel), goals (plans), year (protected dates), projects
	// (a project's day) and contacts (birthdays and anniversaries).
	if len(src.Contributors) != 5 {
		t.Errorf("date contributors: %d, want 5", len(src.Contributors))
	}
	for name, got := range map[string]any{
		"events": src.Events, "weather": src.Weather, "dinners": src.Dinners,
		"chores": src.Chores, "year": src.Year, "dinner planner": src.Planner,
	} {
		if got == nil {
			t.Errorf("nobody offers %s", name)
		}
	}
	// Whatever is offered is what the seam accepts.
	if err := home.ValidOutputs(src.Outputs, src.Integrations); err != nil {
		t.Errorf("outputs: %v", err)
	}
	if err := home.ValidGoalOffers(src.GoalOffers); err != nil {
		t.Errorf("goal offers: %v", err)
	}
	if registry.Deps().Src != src {
		t.Error("the registry does not share the sources it was given")
	}
	// The platform's own job is always there.
	if jobs := registry.Jobs(); len(jobs) < 1 {
		t.Errorf("jobs: %d", len(jobs))
	}
}

// Every offer in the dashboard's own list holds the form Goals relies on:
// each is well formed, no key is listed twice, each key starts with its
// module's id, and an integration it names is its own module's. The example
// is in no list the dashboard serves and its offer is the one a plug-in
// copies, so it is listed here and held to the same form.
func TestEveryOfferIsWellFormed(t *testing.T) {
	t.Parallel()
	listed := modules.New(home.Deps{}).Deps().Src
	plants := modules.Of(home.Deps{}, []modules.Module{
		{ID: example.ID, Name: "Plants", About: "Which plants want water.", Services: []any{example.New(home.Deps{})}},
	}).Deps().Src
	for _, src := range []*home.Sources{listed, plants} {
		if err := home.ValidOutputs(src.Outputs, src.Integrations); err != nil {
			t.Error(err)
		}
		if err := home.ValidGoalOffers(src.GoalOffers); err != nil {
			t.Error(err)
		}
		for i := range src.GoalOffers {
			if src.GoalOffers[i].Module == "" {
				t.Errorf("%s was given no module", src.GoalOffers[i].Key)
			}
		}
	}
	if len(plants.GoalOffers) != 1 || plants.GoalOffers[0].Key != "example.waterings" || plants.GoalOffers[0].Module != example.ID {
		t.Errorf("the example's offers, connected: %+v", plants.GoalOffers)
	}
}

// pets is a service that brings one of everything a service can.
type pets struct {
	heard, seeded *int
	offers        []home.GoalOffer
}

func (p pets) GoalOffers() []home.GoalOffer { return p.offers }

func (pets) Key() string { return "pet" }

func (pets) Todos(context.Context, home.TodoQuery) ([]home.Todo, error) { return nil, nil }

func (pets) SetDone(context.Context, string, dates.Date, bool, auth.Principal, int64) (home.TodoChange, error) {
	return home.TodoChange{}, nil
}

func (pets) Routes(huma.API) {}

func (pets) Jobs() []worker.Job { return []worker.Job{{Name: "feed the pets"}} }

func (p pets) Seed(context.Context, *seed.Env) error {
	*p.seeded++
	return nil
}

func (p pets) Handle(context.Context, events.Event) error {
	*p.heard++
	return nil
}

// A service is found by what it implements: nothing else has to list it.
func TestAServiceBringsWhatItImplements(t *testing.T) {
	t.Parallel()
	clk := clock.Fixed(time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC))
	bus := events.NewBus(clk, slog.New(slog.DiscardHandler))
	var heard, seeded int
	offers := []home.GoalOffer{{
		Output: home.Output{
			Key: "pets.walks", Label: "Times the dog was walked", Kind: home.OutputNumber,
			For: []string{home.GoalForHousehold}, Reveals: noReveals, Goal: home.OutputGoalYes,
			Number: home.Number{
				Shape: home.GoalShapeTotal, Counting: home.GoalCountDays,
				Unit: home.GoalUnit{Kind: "count", Label: "times", LabelOne: "time", Step: quantity.Whole(1)},
				Read: func(context.Context, home.GoalAsk) (home.GoalAnswer, error) { return home.GoalAnswer{}, nil },
			},
		},
		Direction: home.GoalAtLeast, Hand: home.GoalHandBeside,
	}}
	registry := modules.Of(home.Deps{Bus: bus, Clock: clk}, []modules.Module{
		{ID: "pets", Name: "Pets", About: "Who is fed.", Services: []any{pets{&heard, &seeded, offers}}},
		{ID: "quiet", Name: "Quiet", About: "Only screens."},
	})

	src := registry.Deps().Src
	// The pet source, and the platform list's own.
	if len(src.Todos) != 2 || src.Todos[0].Key() != "pet" || src.TodoModule["pet"] != "pets" {
		t.Errorf("to-do sources: %+v, %v", src.Todos, src.TodoModule)
	}
	if len(src.GoalOffers) != 1 || src.GoalOffers[0].Key != "pets.walks" || src.GoalOffers[0].Module != "pets" {
		t.Errorf("goal offers: %+v", src.GoalOffers)
	}
	if len(src.Outputs) != 1 || src.Outputs[0].Key != "pets.walks" || src.Outputs[0].Module != "pets" {
		t.Errorf("outputs: %+v", src.Outputs)
	}
	if err := home.ValidGoalOffers(src.GoalOffers); err != nil {
		t.Errorf("goal offers: %v", err)
	}
	// The module is written on the registry's copy, not on the service's list.
	if offers[0].Module != "" {
		t.Errorf("the service's own offer was given the module %q", offers[0].Module)
	}
	if jobs := registry.Jobs(); len(jobs) != 4 || jobs[3].Name != "feed the pets" {
		t.Errorf("jobs: %+v", jobs)
	}
	steps := registry.SeedSteps()
	if len(steps) != 1 || !strings.HasPrefix(steps[0].Name, "pets") {
		t.Fatalf("seed steps: %+v", steps)
	}
	if err := steps[0].Seed(t.Context(), nil); err != nil || seeded != 1 {
		t.Errorf("seeding: %v, ran %d times", err, seeded)
	}
	bus.Publish(t.Context(), events.Event{Type: "pet.fed"})
	if heard != 1 {
		t.Errorf("the sink heard %d events", heard)
	}
	if _, ok := registry.All()[0].Services[0].(modules.Router); !ok {
		t.Error("the service is not found as a Router")
	}
}

func TestEnabled(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	registry := modules.New(home.Deps{DB: db})
	for _, id := range []string{"movies", "today"} {
		if err := db.ModuleSwitch(ctx, id, false); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.ModuleSwitch(ctx, "meals", true); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]bool{
		"movies": false, // switched off
		"meals":  true,  // switched on
		"chores": true,  // never switched
		"today":  true,  // core, whatever the table says
		"garden": false, // not a module
	} {
		if got, err := registry.Enabled(ctx, id); err != nil || got != want {
			t.Errorf("Enabled(%q) = %v, %v; want %v", id, got, err, want)
		}
	}
}

// A module that says StartsOff is off until a parent switches it on; every
// other, and every module the dashboard lists today, is on until switched
// off. A switch a parent has set wins either way.
func TestEnabledWhenAModuleStartsOff(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	registry := modules.Of(home.Deps{DB: db}, []modules.Module{
		{ID: "quiet", Name: "Quiet", About: "Starts off.", StartsOff: true},
		{ID: "loud", Name: "Loud", About: "Starts on."},
		{ID: "asked", Name: "Asked", About: "Starts off, switched on.", StartsOff: true},
		{ID: "refused", Name: "Refused", About: "Starts off, switched off.", StartsOff: true},
		{ID: "dropped", Name: "Dropped", About: "Starts on, switched off."},
		{ID: "wall", Name: "Wall", About: "Core.", Core: true, StartsOff: true},
	})
	for id, on := range map[string]bool{"asked": true, "refused": false, "dropped": false} {
		if err := db.ModuleSwitch(ctx, id, on); err != nil {
			t.Fatal(err)
		}
	}
	for id, want := range map[string]bool{
		"quiet":   false, // never switched, starts off
		"loud":    true,  // never switched
		"asked":   true,  // a parent's switch wins
		"refused": false,
		"dropped": false,
		"wall":    true, // a core module cannot start off
	} {
		if got, err := registry.Enabled(ctx, id); err != nil || got != want {
			t.Errorf("Enabled(%q) = %v, %v; want %v", id, got, err, want)
		}
	}
	switches, err := home.Switches(ctx, registry.Deps())
	if err != nil || switches["quiet"] || switches["wall"] || !switches["asked"] {
		t.Errorf("switches: %v, %v", switches, err)
	}
}

// TestOnlyTheNamedModulesStartOff holds the list: a module starts off only
// when it is named here, so a change to what a new household sees is a
// decision. Speech and Talk start off so the wall never speaks or listens by surprise.
func TestOnlyTheNamedModulesStartOff(t *testing.T) {
	t.Parallel()
	registry := modules.New(home.Deps{})
	var off []string
	for _, m := range registry.All() {
		if m.StartsOff {
			off = append(off, m.ID)
		}
	}
	if !slices.Equal(off, []string{"speech", "voice"}) {
		t.Errorf("modules that start off: %v", off)
	}
}

// A switched-off module's jobs rest, and pick up again when it is back on.
func TestJobsRestWhileTheirModuleIsOff(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	runs := map[string]int{}
	job := func(name string) feeder {
		return feeder{worker.Job{Name: name, Run: func(context.Context) error {
			runs[name]++
			return nil
		}}}
	}
	registry := modules.Of(home.Deps{DB: db}, []modules.Module{
		{ID: "movies", Name: "Movies", About: "Family night.", Services: []any{job("films")}},
		{ID: "today", Name: "Today", About: "The wall.", Core: true, Services: []any{job("wall")}},
	})
	tick := func() {
		t.Helper()
		for _, j := range registry.Jobs()[1:] {
			if err := j.Run(ctx); err != nil {
				t.Fatal(err)
			}
		}
	}

	tick()
	for _, id := range []string{"movies", "today"} {
		if err := db.ModuleSwitch(ctx, id, false); err != nil {
			t.Fatal(err)
		}
	}
	tick()
	// The film job rested; the core module's job cannot be switched away.
	if runs["films"] != 1 || runs["wall"] != 2 {
		t.Fatalf("with movies off: %v", runs)
	}
	if err := db.ModuleSwitch(ctx, "movies", true); err != nil {
		t.Fatal(err)
	}
	tick()
	if runs["films"] != 2 || runs["wall"] != 3 {
		t.Fatalf("with movies back on: %v", runs)
	}
}

// feeder is a service with one job.
type feeder struct{ job worker.Job }

func (f feeder) Jobs() []worker.Job { return []worker.Job{f.job} }

// engine is a service that is started and stopped, and says so.
type engine struct {
	name string
	said *[]string
	fail error
}

func (e engine) Start(context.Context) error {
	*e.said = append(*e.said, "start "+e.name)
	return e.fail
}

func (e engine) Stop(context.Context) error {
	*e.said = append(*e.said, "stop "+e.name)
	return nil
}

// A module is started at boot when it is on, started and stopped as a parent
// flips its switch, and stopped at shutdown, and the log says each.
func TestModulesStartAndStopWithTheirSwitch(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	var said []string
	var logged strings.Builder
	log := slog.New(slog.NewTextHandler(&logged, nil))
	registry := modules.Of(home.Deps{DB: db, Log: log}, []modules.Module{
		{ID: "today", Name: "Today", About: "The wall.", Core: true, Services: []any{engine{"today", &said, nil}}},
		{ID: "goals", Name: "Goals", About: "The year.", Services: []any{
			engine{"goals", &said, nil}, engine{"year", &said, nil},
		}},
		{ID: "movies", Name: "Movies", About: "Family night.", Services: []any{engine{"movies", &said, nil}}},
	})
	if err := db.ModuleSwitch(ctx, "movies", false); err != nil {
		t.Fatal(err)
	}

	if err := registry.Start(ctx); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(said, []string{"start today", "start goals", "start year"}) {
		t.Fatalf("at boot: %v", said)
	}
	if !registry.Running("goals") || registry.Running("movies") {
		t.Fatal("goals should be running and movies not")
	}
	for _, line := range []string{`msg="starting module" module=goals`, `msg="module started" module=goals`, "switched off, not starting it\" module=movies"} {
		if !strings.Contains(logged.String(), line) {
			t.Errorf("the log does not say %s:\n%s", line, logged.String())
		}
	}

	said = nil
	steps := []struct {
		id   string
		on   bool
		want []string
	}{
		{"goals", false, []string{"stop year", "stop goals"}}, // the reverse of how it started
		{"goals", false, nil}, // already off
		{"movies", true, []string{"start movies"}},
		{"movies", true, nil}, // already on
		{"goals", true, []string{"start goals", "start year"}},
		{"today", false, nil}, // core: it stays up whatever is asked
	}
	for _, step := range steps {
		said = nil
		if err := registry.Switch(ctx, step.id, step.on); err != nil {
			t.Fatalf("switch %s to %v: %v", step.id, step.on, err)
		}
		if !slices.Equal(said, step.want) {
			t.Errorf("switch %s to %v: %v, want %v", step.id, step.on, said, step.want)
		}
	}
	if !strings.Contains(logged.String(), `msg="stopping module" module=goals`) {
		t.Errorf("the log does not say goals was stopped:\n%s", logged.String())
	}
	if err := registry.Switch(ctx, "garden", true); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("a module that is not there: %v", err)
	}

	said = nil
	if err := registry.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(said, []string{"stop movies", "stop year", "stop goals", "stop today"}) {
		t.Fatalf("at shutdown: %v", said)
	}
}

// A module that will not start says why, stays switched on, and is not
// counted as running.
func TestAModuleThatWillNotStart(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	ctx := t.Context()
	var said []string
	boom := errors.New("the projector is unplugged")
	registry := modules.Of(home.Deps{DB: db}, []modules.Module{
		{ID: "movies", Name: "Movies", About: "Family night.", Services: []any{engine{"movies", &said, boom}}},
	})
	if err := registry.Start(ctx); !errors.Is(err, boom) {
		t.Fatalf("at boot: %v", err)
	}
	if err := registry.Switch(ctx, "movies", true); !errors.Is(err, boom) {
		t.Fatalf("switching it on: %v", err)
	}
	if registry.Running("movies") {
		t.Error("it is counted as running")
	}
	if on, err := registry.Enabled(ctx, "movies"); err != nil || !on {
		t.Errorf("it should still be switched on: %v, %v", on, err)
	}
}

// The stand-ins the server reroutes to (StandIns) are the ones the modules'
// integrations carry, one each, and the other way round: an integration with
// a stand-in that is not listed would be sent to the real system, and a
// listed one no integration carries would name a system nobody declares.
func TestStandInsAreTheOnesIntegrationsCarry(t *testing.T) {
	t.Parallel()
	listed := modules.StandIns()
	carried := map[string]home.StandIn{}
	secrets := map[string]bool{}
	for _, in := range modules.New(home.Deps{}).Deps().Src.Integrations {
		if in.StandIn != nil {
			carried[in.Key] = *in.StandIn
			secrets[in.Key] = len(in.Secrets) > 0
		}
	}
	if len(carried) != len(listed) {
		t.Errorf("integrations carry %d stand-ins, StandIns lists %d", len(carried), len(listed))
	}
	variables := map[string]bool{}
	for _, in := range listed {
		got, ok := carried[in.Key]
		if !ok || !reflect.DeepEqual(got, in) {
			t.Errorf("%s: StandIns lists %+v, its integration carries %+v", in.Key, in, got)
		}
		if variables[in.Variable] {
			t.Errorf("%s: variable %s is used twice", in.Key, in.Variable)
		}
		variables[in.Variable] = true
		// A system with no secret has none to send; one with secrets needs the
		// made-up ones, and every stand-in needs the routes that reroute it.
		if secrets[in.Key] && len(in.Secrets) == 0 || len(in.Routes) == 0 {
			t.Errorf("%s: a stand-in with no secrets or no routes would send the real ones", in.Key)
		}
	}
}

// PagesFor sends a page marked ParentsOrWallOnly to a parent and the bare wall, on a core
// module as on any other, and every other page as it always did.
func TestPagesForParentsOrWallOnly(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	m := modules.Module{ID: "x", Name: "X", Core: true, Pages: []modules.Page{{Path: "/x"}, {Path: "/x/admin/*", ParentsOrWallOnly: true}}}
	open := modules.Module{ID: "y", Name: "Y", Pages: []modules.Page{{Path: "/y", ParentsOrWallOnly: true}, {Path: "/y/more"}}}
	tests := []struct {
		name   string
		module modules.Module
		viewer auth.Principal
		want   []string
	}{
		{"a parent, core", m, auth.Principal{Kind: auth.KindPIN, Role: auth.RoleParent}, []string{"/x", "/x/admin/*"}},
		{"an admin token, core", m, auth.Principal{Kind: auth.KindService, Scope: auth.ScopeAdmin}, []string{"/x", "/x/admin/*"}},
		{"a kid, core", m, auth.Principal{Kind: auth.KindPIN, PersonID: 1, Role: auth.RoleKid}, []string{"/x"}},
		{"the wall, core", m, auth.Principal{Kind: auth.KindDevice, DeviceID: 1}, []string{"/x", "/x/admin/*"}},
		{"a read token, core", m, auth.Principal{Kind: auth.KindService, Scope: auth.ScopeRead}, []string{"/x"}},
		{"a parent, switchable", open, auth.Principal{Kind: auth.KindSSO, Role: auth.RoleParent}, []string{"/y", "/y/more"}},
		{"the wall, switchable", open, auth.Principal{Kind: auth.KindDevice, DeviceID: 1}, []string{"/y", "/y/more"}},
		{"a kid, switchable", open, auth.Principal{Kind: auth.KindPIN, PersonID: 1, Role: auth.RoleKid}, []string{"/y/more"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sight, err := kit.SeesAs(t.Context(), db, tt.viewer)
			if err != nil {
				t.Fatal(err)
			}
			if got := tt.module.PagesFor(sight); !slices.Equal(got, tt.want) {
				t.Errorf("pages %v, want %v", got, tt.want)
			}
		})
	}
}

// Every secret an integration declares has a name the environment and the
// typed-key route take, and a label Admin shows a person beside it.
func TestEverySecretHasANameAndALabel(t *testing.T) {
	t.Parallel()
	deps := home.Deps{}
	integrations := modules.New(deps).Deps().Src.Integrations
	integrations = append(integrations, example.New(deps).Integrations()...)
	for _, in := range integrations {
		seen := map[string]bool{}
		for _, secret := range in.Secrets {
			switch {
			case !secretName.MatchString(secret.Name):
				t.Errorf("%s: secret %q is not upper-case words joined by underscores", in.Key, secret.Name)
			case strings.TrimSpace(secret.Label) == "":
				t.Errorf("%s: secret %s has no label", in.Key, secret.Name)
			case seen[secret.Name]:
				t.Errorf("%s: secret %s is declared twice", in.Key, secret.Name)
			}
			seen[secret.Name] = true
		}
	}
}

// secretName is the pattern of the typed-key route's {name}.
var secretName = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,39}$`)

// The settings a module sends every reader are a short, declared list, and
// each key on it is one the module keeps: a key that is misspelled or gone
// would be a promise about nothing. A module's settings are read and written
// by its <name>Settings.ts on the frontend.
func TestEveryOpenSettingIsOneTheModuleKeeps(t *testing.T) {
	t.Parallel()
	all := modules.New(home.Deps{}).All()
	for i := range all {
		m := &all[i]
		if slices.Contains(m.OpenSettings, "") || len(slices.Compact(slices.Sorted(slices.Values(m.OpenSettings)))) != len(m.OpenSettings) {
			t.Errorf("%s: a setting is empty or listed twice: %v", m.ID, m.OpenSettings)
		}
		for _, key := range m.OpenSettings {
			t.Run(m.ID+"/"+key, func(t *testing.T) {
				t.Parallel()
				everySettings, err := filepath.Glob("../../web/src/modules/*/*Settings.ts")
				var files []string
				for _, path := range everySettings {
					if filepath.Base(filepath.Dir(path)) == m.ID {
						files = append(files, path)
					}
				}
				found := false
				for _, path := range files {
					src, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					found = found || strings.Contains(string(src), key)
				}
				if err != nil || !found {
					t.Fatalf("%s: no <name>Settings.ts of the module names %q (%v)", m.ID, key, err)
				}
			})
		}
	}
}

// A module that lists nothing sends no setting to anyone but a parent, and
// Idle's album, a thing a parent can hide, is never listed.
func TestIdleKeepsItsSettingsClosed(t *testing.T) {
	t.Parallel()
	idle, ok := modules.New(home.Deps{}).Find("idle")
	if !ok || len(idle.OpenSettings) != 0 {
		t.Fatalf("idle lists %v as everyone's", idle.OpenSettings)
	}
}

type saysOne struct{}

func (saysOne) Sayings() []home.Saying {
	return []home.Saying{{Kind: "thing", Event: "x.added", Topics: []string{"x"}, Add: func(context.Context, map[string]string) (string, error) { return "", nil }}}
}

// Two modules that say one kind stop the server at start, naming both.
func TestTwoModulesSayingOneKindIsRefused(t *testing.T) {
	t.Parallel()
	defer func() {
		got, _ := recover().(string)
		if !strings.Contains(got, "both a and b say \"thing\"") {
			t.Errorf("panic: %q", got)
		}
	}()
	modules.Of(home.Deps{}, []modules.Module{
		{ID: "a", Name: "A", About: "a", Services: []any{saysOne{}}},
		{ID: "b", Name: "B", About: "b", Services: []any{saysOne{}}},
	})
	t.Error("two modules said one kind and the registry was built")
}

type saysBadly struct{ said home.Saying }

func (b saysBadly) Sayings() []home.Saying { return []home.Saying{b.said} }

// A saying with no kind, or no Add, stops the server at start naming its module.
func TestASayingWithNoKindOrNoAddIsRefused(t *testing.T) {
	t.Parallel()
	add := func(context.Context, map[string]string) (string, error) { return "", nil }
	for _, tc := range []struct {
		name string
		said home.Saying
	}{
		{"no kind", home.Saying{Add: add}},
		{"no Add", home.Saying{Kind: "thing"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				got, _ := recover().(string)
				if !strings.Contains(got, "modules: x has a saying with no kind or no Add") {
					t.Errorf("panic: %q", got)
				}
			}()
			modules.Of(home.Deps{}, []modules.Module{{ID: "x", Name: "X", About: "x", Services: []any{saysBadly{tc.said}}}})
			t.Error("the registry was built")
		})
	}
}

// A service that is Sayable has its sayings listed with its module's id, and
// a module that is off has none.
func TestASayingIsListedWithItsModule(t *testing.T) {
	t.Parallel()
	src := modules.Of(home.Deps{}, []modules.Module{{ID: "x", Name: "X", About: "x", Services: []any{saysOne{}}}}).Deps().Src
	if len(src.Sayings) != 1 || src.Sayings[0].Module != "x" || src.Sayings[0].Kind != "thing" {
		t.Errorf("sayings: %+v", src.Sayings)
	}
}

// todoKeyed is a to-do source with a key and nothing behind it.
type todoKeyed struct {
	home.TodoSource
	key string
}

func (t todoKeyed) Key() string { return t.key }

// Two modules offering one single-slot source stop the server at start,
// naming both, so a second never replaces the first in silence.
func TestTwoModulesOfferingOneSlotIsRefused(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		svc  func() any
		want string
	}{
		{"events", func() any { return struct{ home.EventSource }{} }, "events"},
		{"day", func() any { return struct{ home.DaySource }{} }, "day"},
		{"weather", func() any { return struct{ home.WeatherSource }{} }, "weather"},
		{"dinners", func() any { return struct{ home.DinnerSource }{} }, "dinners"},
		{"chores", func() any { return struct{ home.ChoreSource }{} }, "chores"},
		{"year", func() any { return struct{ home.YearSource }{} }, "year"},
		{"quiet hours", func() any { return struct{ home.QuietHours }{} }, "quiet hours"},
		{"to-do key", func() any { return todoKeyed{key: "pet"} }, `the to-do key "pet"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				got, _ := recover().(string)
				if !strings.Contains(got, "both a and b offer "+tc.want) {
					t.Errorf("panic: %q", got)
				}
			}()
			modules.Of(home.Deps{}, []modules.Module{
				{ID: "a", Name: "A", About: "a", Services: []any{tc.svc()}},
				{ID: "b", Name: "B", About: "b", Services: []any{tc.svc()}},
			})
			t.Error("two modules offered one slot and the registry was built")
		})
	}
}

// noReveals is a test output's Reveals: it is about nothing.
func noReveals(context.Context, home.GoalPicked, int64) ([][]string, error) { return nil, nil }

type offersGoals struct{ offers []home.GoalOffer }

func (o offersGoals) GoalOffers() []home.GoalOffer { return o.offers }

// A goal offer the list refuses stops the server at start.
func TestABadGoalOfferListIsRefusedAtStart(t *testing.T) {
	t.Parallel()
	read := func(context.Context, home.GoalAsk) (home.GoalAnswer, error) { return home.GoalAnswer{}, nil }
	offer := func(key string, unit home.GoalUnit, goal string) home.GoalOffer {
		return home.GoalOffer{
			Output: home.Output{
				Key: key, Label: "Things", Kind: home.OutputNumber, For: []string{home.GoalForHousehold},
				Reveals: noReveals, Goal: goal,
				Number: home.Number{Shape: home.GoalShapeTotal, Counting: home.GoalCountDays, Unit: unit, Read: read},
			},
			Direction: home.GoalAtLeast, Hand: home.GoalHandBeside,
		}
	}
	count := home.GoalUnit{Kind: "count", Label: "times", LabelOne: "time", Step: quantity.Whole(1)}
	money := home.GoalUnit{Kind: "money", Label: "dollars", Decimals: 2, Step: quantity.Whole(1)}
	for _, tc := range []struct {
		name   string
		offers []home.GoalOffer
		want   string
	}{
		{"a key twice", []home.GoalOffer{offer("pets.walks", count, home.OutputGoalYes), offer("pets.walks", count, home.OutputGoalYes)}, "listed twice"},
		{"money anyone may read", []home.GoalOffer{offer("pets.cash", money, home.OutputGoalLocked)}, "must be for parents only"},
		{"no word for goals", []home.GoalOffer{offer("pets.walks", count, "")}, "is not no, yes or locked"},
		{"an offer no goal can be made from", []home.GoalOffer{offer("pets.walks", count, home.OutputGoalNo)}, "a goal can be made from it"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				got, _ := recover().(string)
				if !strings.Contains(got, tc.want) {
					t.Errorf("panic: %q", got)
				}
			}()
			modules.Of(home.Deps{}, []modules.Module{
				{ID: "pets", Name: "Pets", About: "a", Services: []any{offersGoals{tc.offers}}},
			})
			t.Error("a bad goal offer list and the registry was built")
		})
	}
}
