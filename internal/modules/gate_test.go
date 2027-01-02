package modules_test

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/clock"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/modules"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/storetest"
)

// offerer is a service that offers every source kind and counts each call.
type offerer struct{ calls atomic.Int64 }

func (o *offerer) Key() string { return "pet" }
func (o *offerer) Todos(context.Context, home.TodoQuery) ([]home.Todo, error) {
	o.calls.Add(1)
	return []home.Todo{{Source: "pet", ID: "1", Title: "Feed"}}, nil
}

func (o *offerer) SetDone(context.Context, string, dates.Date, bool, auth.Principal, int64) (home.TodoChange, error) {
	o.calls.Add(1)
	return home.TodoChange{StarsAdded: 1}, nil
}

func (o *offerer) Events(context.Context, dates.Date, dates.Date, auth.Principal) ([]home.Event, error) {
	o.calls.Add(1)
	return []home.Event{{Title: "Vet"}}, nil
}

func (o *offerer) DayEvents(context.Context, dates.Date, auth.Principal) ([]home.Event, bool, error) {
	o.calls.Add(1)
	return []home.Event{{Title: "Vet"}}, true, nil
}

func (o *offerer) Dates(context.Context, dates.Date, dates.Date, auth.Principal) ([]home.Event, error) {
	o.calls.Add(1)
	return []home.Event{{Title: "Trip"}}, nil
}

func (o *offerer) Current(context.Context) (home.Weather, bool, error) {
	o.calls.Add(1)
	return home.Weather{TempF: 70}, true, nil
}

func (o *offerer) Dinners(_ context.Context, from, _ dates.Date) ([]home.Dinner, error) {
	o.calls.Add(1)
	return []home.Dinner{{Date: from, Title: "Soup", Planned: true}}, nil
}

func (o *offerer) GetAhead(context.Context, dates.Date) (*home.GetAhead, error) {
	o.calls.Add(1)
	return &home.GetAhead{Heading: "Thaw"}, nil
}

func (o *offerer) PlannedNights(context.Context, dates.Date) (int, int, error) {
	o.calls.Add(1)
	return 3, 7, nil
}

func (o *offerer) PlanNightTx(context.Context, store.Tx, dates.Date, int64) (home.NightPlan, error) {
	o.calls.Add(1)
	return home.NightPlanned, nil
}

func (o *offerer) WeekStats(context.Context, dates.Date) (home.ChoreWeekStats, error) {
	o.calls.Add(1)
	return home.ChoreWeekStats{Done: 2, Total: 4}, nil
}

func (o *offerer) Pairings(context.Context, dates.Date) ([]home.Pairing, bool, error) {
	o.calls.Add(1)
	return []home.Pairing{{TeamName: "A"}}, true, nil
}

func (o *offerer) Travel(context.Context, dates.Date, dates.Date) ([]home.Travel, error) {
	o.calls.Add(1)
	return []home.Travel{{PersonID: 1}}, nil
}

func (o *offerer) QuietNow(context.Context) (bool, error) {
	o.calls.Add(1)
	return true, nil
}

func (o *offerer) GoalUses(context.Context, home.GoalUseQuery) (home.GoalUseAnswer, error) {
	o.calls.Add(1)
	return home.GoalUseAnswer{Goals: []home.GoalUse{{ID: 1, Title: "A goal"}}}, nil
}

func (o *offerer) SeenCategories(_ context.Context, refs []string) ([]string, error) {
	o.calls.Add(1)
	return refs, nil
}

func (o *offerer) SeenGoals(_ context.Context, ids []int64) ([]int64, error) {
	o.calls.Add(1)
	return ids, nil
}

func (o *offerer) SeenContacts(_ context.Context, ids []int64) ([]home.SeenContact, error) {
	o.calls.Add(1)
	out := make([]home.SeenContact, 0, len(ids))
	for _, id := range ids {
		out = append(out, home.SeenContact{ID: id, Name: "A contact"})
	}
	return out, nil
}

func (o *offerer) ComingTo(_ context.Context, contactID int64) ([]home.GuestProject, error) {
	o.calls.Add(1)
	return []home.GuestProject{{ID: contactID, Name: "A project"}}, nil
}

func (o *offerer) NamingWidgets() []string { return []string{"pets.cat"} }

func (o *offerer) HiddenTiles(_ context.Context, tiles []home.Tile) ([]bool, error) {
	o.calls.Add(1)
	return make([]bool, len(tiles)), nil
}

func (o *offerer) Things(context.Context) ([]home.Thing, error) {
	o.calls.Add(1)
	return []home.Thing{{ID: "pets.cat", Name: "Cat"}}, nil
}

// yearOffer is the year source, apart because Current is taken by Weather.
type yearOffer struct{ calls *atomic.Int64 }

func (y yearOffer) Current(context.Context) (int, string, bool, error) {
	y.calls.Add(1)
	return 2027, "Grow", true, nil
}

// A module that is switched off is never called through what it offers other
// screens, and each consumer gets what it would if the module offered
// nothing. Switched on again, it is back at once.
func TestASwitchedOffModuleOffersNothing(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	svc := &offerer{}
	// Weather and year both have a Current, so the year source is its own service.
	var yearCalls atomic.Int64
	registry := modules.Of(home.Deps{DB: db, Clock: clock.Fixed(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))}, []modules.Module{
		{ID: "pets", Name: "Pets", About: "Who is fed.", Services: []any{svc}},
		{ID: "years", Name: "Years", About: "A year.", Services: []any{yearOffer{&yearCalls}}},
	})
	src := registry.Deps().Src
	ctx := t.Context()
	day := dates.MustParse("2026-12-14")
	viewer := auth.Principal{}

	type kind struct {
		name string
		// call returns what a consumer sees, as a comparable string.
		call func() (string, error)
		on   string
		off  string
		of   func() int64
		mod  string
	}
	petCalls := func() int64 { return svc.calls.Load() }
	kinds := []kind{
		{name: "to-dos", on: "1", off: "0", mod: "pets", of: petCalls, call: func() (string, error) {
			got, err := home.ListTodos(ctx, registry.Deps(), home.TodoQuery{Date: day, Viewer: viewer}, "")
			return itoa(len(got)), err
		}},
		{name: "tick", on: "ok", off: "not found", mod: "pets", of: petCalls, call: func() (string, error) {
			_, err := home.SetTodoDone(ctx, registry.Deps(), "pet", "1", day, true, viewer, 0)
			if errors.Is(err, store.ErrNotFound) {
				return "not found", nil
			}
			return "ok", err
		}},
		{name: "events", on: "1", off: "0", mod: "pets", of: petCalls, call: func() (string, error) {
			got, err := src.Events.Events(ctx, day, day, viewer)
			return itoa(len(got)), err
		}},
		{name: "day", on: "1 kept", off: "0 open", mod: "pets", of: petCalls, call: func() (string, error) {
			got, kept, err := src.Day.DayEvents(ctx, day, viewer)
			return itoa(len(got)) + map[bool]string{true: " kept", false: " open"}[kept], err
		}},
		{name: "dates", on: "1", off: "0", mod: "pets", of: petCalls, call: func() (string, error) {
			n := 0
			for _, c := range src.Contributors {
				got, err := c.Dates(ctx, day, day, viewer)
				if err != nil {
					return "", err
				}
				n += len(got)
			}
			return itoa(n), nil
		}},
		{name: "weather", on: "70 true", off: "0 false", mod: "pets", of: petCalls, call: func() (string, error) {
			w, ok, err := src.Weather.Current(ctx)
			return itoa(w.TempF) + map[bool]string{true: " true", false: " false"}[ok], err
		}},
		{name: "dinners", on: "planned", off: "unplanned 1 0/0 nil", mod: "pets", of: petCalls, call: func() (string, error) {
			d, err := src.Dinners.Dinners(ctx, day, day)
			if err != nil || len(d) != 1 {
				return "", err
			}
			g, err := src.Dinners.GetAhead(ctx, day)
			if err != nil {
				return "", err
			}
			planned, total, err := src.Dinners.PlannedNights(ctx, day)
			if err != nil {
				return "", err
			}
			if d[0].Planned {
				return "planned", nil
			}
			return "unplanned 1 " + itoa(planned) + "/" + itoa(total) + map[bool]string{true: " nil", false: " ahead"}[g == nil], nil
		}},
		{name: "plan a night", on: "planned", off: "off", mod: "pets", of: petCalls, call: func() (string, error) {
			got, err := src.Planner.PlanNightTx(ctx, store.Tx{}, day, 0)
			return string(got), err
		}},
		{name: "chores", on: "2/4 1 1", off: "0/0 0 0", mod: "pets", of: petCalls, call: func() (string, error) {
			stats, err := src.Chores.WeekStats(ctx, day)
			if err != nil {
				return "", err
			}
			pairs, _, err := src.Chores.Pairings(ctx, day)
			if err != nil {
				return "", err
			}
			trips, err := src.Chores.Travel(ctx, day, day)
			return itoa(stats.Done) + "/" + itoa(stats.Total) + " " + itoa(len(pairs)) + " " + itoa(len(trips)), err
		}},
		{name: "year", on: "2027 true", off: "0 false", mod: "years", of: yearCalls.Load, call: func() (string, error) {
			y, _, ok, err := src.Year.Current(ctx)
			return itoa(y) + map[bool]string{true: " true", false: " false"}[ok], err
		}},
		{name: "quiet hours", on: "quiet", off: "not quiet", mod: "pets", of: petCalls, call: func() (string, error) {
			quiet, err := src.Quiet.QuietNow(ctx)
			return map[bool]string{true: "quiet", false: "not quiet"}[quiet], err
		}},
		{name: "things", on: "1", off: "0", mod: "pets", of: petCalls, call: func() (string, error) {
			n := 0
			for _, v := range src.Visibles {
				got, err := v.Source.Things(ctx)
				if err != nil {
					return "", err
				}
				n += len(got)
			}
			return itoa(n), nil
		}},
		{name: "goal uses", on: "1", off: "0", mod: "pets", of: petCalls, call: func() (string, error) {
			got, err := src.GoalUser.GoalUses(ctx, home.GoalUseQuery{Module: "pets"})
			return itoa(len(got.Goals)), err
		}},
		{name: "seen goals", on: "2", off: "0", mod: "pets", of: petCalls, call: func() (string, error) {
			got, err := src.GoalSeer.SeenGoals(ctx, []int64{1, 2})
			return itoa(len(got)), err
		}},
		{name: "seen contacts", on: "2", off: "0", mod: "pets", of: petCalls, call: func() (string, error) {
			got, err := src.ContactSeer.SeenContacts(ctx, []int64{1, 2})
			return itoa(len(got)), err
		}},
		{name: "coming to", on: "1", off: "0", mod: "pets", of: petCalls, call: func() (string, error) {
			got, err := src.GuestSeer.ComingTo(ctx, 1)
			return itoa(len(got)), err
		}},
		{name: "hidden tiles", on: "0", off: "2", mod: "pets", of: petCalls, call: func() (string, error) {
			got, err := src.TileSeers["pets.cat"].HiddenTiles(ctx, []home.Tile{{Widget: "pets.cat"}, {Widget: "pets.cat"}})
			n := 0
			for _, h := range got {
				if h {
					n++
				}
			}
			return itoa(n), err
		}},
		{name: "seen categories", on: "2", off: "0", mod: "pets", of: petCalls, call: func() (string, error) {
			got, err := src.MoneySeer.SeenCategories(ctx, []string{"a", "b"})
			return itoa(len(got)), err
		}},
	}
	for _, k := range kinds {
		t.Run(k.name, func(t *testing.T) {
			// Not parallel: the switches are one shared table.
			for _, step := range []struct {
				on        bool
				want      string
				wantCalls bool
			}{{true, k.on, true}, {false, k.off, false}, {true, k.on, true}} {
				if err := registry.Switch(ctx, k.mod, step.on); err != nil {
					t.Fatal(err)
				}
				before := k.of()
				got, err := k.call()
				if err != nil {
					t.Fatalf("on=%v: %v", step.on, err)
				}
				if got != step.want {
					t.Errorf("on=%v: consumer saw %q, want %q", step.on, got, step.want)
				}
				if called := k.of() > before; called != step.wantCalls {
					t.Errorf("on=%v: source called = %v, want %v", step.on, called, step.wantCalls)
				}
			}
		})
	}
}

// keeper is a service that declares an integration and wants to hear it change.
type keeper struct{ heard atomic.Int64 }

func (k *keeper) Integrations() []home.Integration {
	return []home.Integration{{Key: "pet_tracker", Name: "Pet tracker"}}
}

func (k *keeper) IntegrationChanged(_ context.Context, key string) {
	if key == "pet_tracker" {
		k.heard.Add(1)
	}
}

// A module that is switched off is still told its integration changed.
func TestASwitchedOffModuleStillHearsItsIntegrationChange(t *testing.T) {
	t.Parallel()
	svc := &keeper{}
	registry := modules.Of(home.Deps{DB: storetest.Open(t), Log: slog.New(slog.DiscardHandler)}, []modules.Module{
		{ID: "pets", Name: "Pets", About: "Who is fed.", Services: []any{svc}},
	})
	for i, on := range []bool{true, false, true} {
		if err := registry.Switch(t.Context(), "pets", on); err != nil {
			t.Fatal(err)
		}
		kit.Changed(t.Context(), registry.Deps(), "pet_tracker")
		if got := svc.heard.Load(); got != int64(i+1) {
			t.Errorf("with the module on=%v it had been told %d times, want %d", on, got, i+1)
		}
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// A core module is always on, so its sources are gathered as they are.
func TestACoreModuleIsNotGated(t *testing.T) {
	t.Parallel()
	svc := &offerer{}
	registry := modules.Of(home.Deps{}, []modules.Module{
		{ID: "base", Name: "Base", About: "Core.", Core: true, Services: []any{svc}},
	})
	if registry.Deps().Src.Events != home.EventSource(svc) {
		t.Errorf("a core module's events are wrapped: %T", registry.Deps().Src.Events)
	}
}

// Every interface in internal/home is either gathered through a gate in
// internal/modules or is a declaration that needs none. A new interface
// fails here until it is put in one list, which is the moment to give it a
// wrapper and a row in TestASwitchedOffModuleOffersNothing.
func TestEverySourceInterfaceIsGated(t *testing.T) {
	t.Parallel()
	gated := []string{
		"TodoSource", "EventSource", "DaySource", "DateContributor", "WeatherSource",
		"DinnerSource", "DinnerPlanner", "ChoreSource", "YearSource", "QuietHours", "Visibles", "GoalUser", "GoalSeer", "MoneySeer", "ContactSeer", "GuestSeer", "TileSeer", "HeldSeer",
	}
	declared := map[string]string{
		"DayBound":    "names topics once; a topic of an off module refreshes nothing",
		"GoalOfferer": "a list of declared offers, which home.LiveGoalOffers cuts to modules that are on",
		"Outputter":   "a list of declared outputs, which home.LiveOutputs cuts to modules that are on",
		"Sayable":     "a list of declared sayings, which home.LiveSayings cuts to modules that are on",
		"PushLiner":   "a list of declared lines, which home.LivePushLines cuts to modules that are on",
		"Lister":      "a list of declared kinds, which kit.Lists reads only for a module that is on",
		"Integrator":  "a list of declared integrations, which Admin lists for every module",
		"LinkReporter": "one service reports the Home Assistant link to Admin's status read, which is a parent's view " +
			"of the wall's own link and answers whether House is on or off",
		"IntegrationWatcher": "not gated on purpose: a change to an integration, a disconnect above all, must be heard " +
			"whether the module is on or off, so what it holds can be let go",
	}
	files, err := filepath.Glob("../home/*.go")
	if err != nil {
		t.Fatal(err)
	}
	var found []string
	fset := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					if _, isInterface := ts.Type.(*ast.InterfaceType); isInterface && ts.Name.IsExported() {
						found = append(found, ts.Name.Name)
					}
				}
			}
		}
	}
	for _, name := range found {
		if _, ok := declared[name]; !ok && !slices.Contains(gated, name) {
			t.Errorf("home.%s is an interface no gate covers: wrap it in internal/modules/gate.go and test it, or list it as a declaration", name)
		}
	}
	for _, name := range slices.Concat(gated, slices.Collect(maps.Keys(declared))) {
		if !slices.Contains(found, name) {
			t.Errorf("%s is listed here but is not an interface in home", name)
		}
	}
}

// Past days away stay readable while Chores is off, so Goals keeps what it
// forgave; today and later stay behind the switch.
func TestPastTravelIsReadableWhileOff(t *testing.T) {
	t.Parallel()
	db := storetest.Open(t)
	svc := &offerer{}
	registry := modules.Of(home.Deps{DB: db, Clock: clock.Fixed(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))}, []modules.Module{
		{ID: "pets", Name: "Pets", About: "Who is fed.", Services: []any{svc}},
	})
	ctx := t.Context()
	if err := registry.Switch(ctx, "pets", false); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name     string
		from, to string
		trips    int
		called   bool
	}{
		{"past", "2026-12-01", "2026-12-13", 1, true},
		{"yesterday to today", "2026-12-13", "2026-12-14", 1, true},
		{"today", "2026-12-14", "2026-12-14", 0, false},
		{"future", "2026-12-15", "2026-12-20", 0, false},
	} {
		before := svc.calls.Load()
		got, err := registry.Deps().Src.Chores.Travel(ctx, dates.MustParse(c.from), dates.MustParse(c.to))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(got) != c.trips || (svc.calls.Load() > before) != c.called {
			t.Errorf("%s: %d trips, called %v; want %d, %v", c.name, len(got), svc.calls.Load() > before, c.trips, c.called)
		}
	}
}
