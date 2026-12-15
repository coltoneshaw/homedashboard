// Package modules is the one list of the dashboard's modules on the server:
// what each is called, whether a parent may switch it off, and the services
// that are its backend.
//
// Everything else is read from the list. A service says what it brings by
// what it implements, and New finds it by type assertion:
//
//   - Router: its endpoints, served under the module and off when it is off.
//   - Jobber: its background jobs, which rest while the module is off.
//   - Seeder: its sample rows.
//   - events.Sink: it hears every event before the screens do.
//   - the interfaces in internal/home (TodoSource, DateContributor,
//     GoalSource, ...): what it offers the screens that show several modules
//     at once.
//
// So a new module is one entry in New, and a new ability of an existing one
// is a method on its service. The frontend keeps the other half (pages,
// tiles, sheets) under web/src/modules; a test holds the two lists to the
// same ids.
package modules

import (
	"context"
	"fmt"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/chores"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/rewards"
	"github.com/coltoneshaw/homedashboard/internal/seed"
	"github.com/coltoneshaw/homedashboard/internal/tasks"
	"github.com/coltoneshaw/homedashboard/internal/themes"
	"github.com/coltoneshaw/homedashboard/internal/today"
	"github.com/coltoneshaw/homedashboard/internal/weather"
	"github.com/coltoneshaw/homedashboard/internal/webhook"
	"github.com/coltoneshaw/homedashboard/internal/worker"
	"github.com/coltoneshaw/homedashboard/internal/year"
)

// Module is one part of the dashboard a family can have or not have.
type Module struct {
	// ID is the module's key, the same as its folder under web/src/modules.
	ID string
	// Name is what Admin calls it.
	Name string
	// About is one line on what switching it off takes away.
	About string
	// Core modules are always on: without them there is no wall to come
	// back to, or no way to switch anything back on.
	Core bool
	// Services are the module's backend, in the order they seed and
	// contribute. Empty for a module that is only screens so far.
	Services []any
}

// Router is a service with endpoints of its own. It registers them with
// kit.Op; the server marks them as the module's.
type Router interface {
	Routes(api huma.API)
}

// Jobber is a service with background jobs.
type Jobber interface {
	Jobs() []worker.Job
}

// Seeder is a service that writes sample rows for the seed command, through
// the store only.
type Seeder interface {
	Seed(ctx context.Context, env *seed.Env) error
}

// Registry is the modules, built once over the shared dependencies.
type Registry struct {
	deps home.Deps
	list []Module
}

// New builds every module's services from deps and connects them: it fills
// deps.Src with what each offers the shared screens, and hangs every sink on
// the bus. deps.Src is the one pointer the services share; New makes one
// when it is nil.
func New(deps home.Deps) *Registry {
	if deps.Src == nil {
		deps.Src = &home.Sources{}
	}
	return Of(deps, []Module{
		{
			ID: "today", Name: "Today", About: "The main page of the wall.", Core: true,
			Services: []any{today.New(deps)},
		},
		{
			ID: "calendar", Name: "Calendar", About: "Everyone's day and the week ahead.",
			Services: []any{calendar.New(deps), weather.New(deps)},
		},
		{
			ID: "chores", Name: "Chores", About: "Jobs, stars and what is up for grabs.",
			Services: []any{chores.New(deps), rewards.New(deps)},
		},
		{
			ID: "meals", Name: "Meals", About: "Dinner tonight, the week's plan and what is in stock.",
			Services: []any{meals.New(deps)},
		},
		{
			ID: "goals", Name: "Goals", About: "The year's goals, the Sunday reset and the family's word.",
			Services: []any{goals.New(deps), year.New(deps)},
		},
		{ID: "house", Name: "House", About: "Lights, doors and the rest of the house."},
		{ID: "movies", Name: "Movies", About: "What to watch on family night."},
		{ID: "money", Name: "Money", About: "The parents' page, behind the PIN."},
		{
			ID: "me", Name: "People", About: "Each person's own page and to-dos.", Core: true,
			Services: []any{tasks.New(deps)},
		},
		{ID: "design", Name: "Design system", About: "The page that shows every part the wall is built from."},
		{
			ID: "admin", Name: "Admin", About: "These pages.", Core: true,
			Services: []any{themes.New(deps), webhook.New(deps)},
		},
	})
}

// Of builds a registry over a list of modules whose services are already
// made. New is this with the dashboard's own list; a test hands it another.
func Of(deps home.Deps, list []Module) *Registry {
	if deps.Src == nil {
		deps.Src = &home.Sources{}
	}
	r := &Registry{deps: deps, list: list}
	r.connect()
	return r
}

// connect reads what each service offers and puts it where the shared
// screens and the bus look for it.
func (r *Registry) connect() {
	src := home.Sources{TodoModule: map[string]string{}}
	for _, m := range r.list {
		for _, svc := range m.Services {
			if v, ok := svc.(home.TodoSource); ok {
				src.Todos = append(src.Todos, v)
				if !m.Core {
					src.TodoModule[v.Key()] = m.ID
				}
			}
			if v, ok := svc.(home.DateContributor); ok {
				src.Contributors = append(src.Contributors, v)
			}
			if v, ok := svc.(home.EventSource); ok {
				src.Events = v
			}
			if v, ok := svc.(home.WeatherSource); ok {
				src.Weather = v
			}
			if v, ok := svc.(home.DinnerSource); ok {
				src.Dinners = v
			}
			if v, ok := svc.(home.GoalSource); ok {
				src.Goals = v
			}
			if v, ok := svc.(home.ChoreSource); ok {
				src.Chores = v
			}
			if v, ok := svc.(home.YearSource); ok {
				src.Year = v
			}
			if v, ok := svc.(events.Sink); ok && r.deps.Bus != nil {
				r.deps.Bus.AddSink(v)
			}
		}
	}
	*r.deps.Src = src
}

// Deps returns what the registry was built from, with Src filled in.
func (r *Registry) Deps() home.Deps { return r.deps }

// All returns every module, in dock order.
func (r *Registry) All() []Module { return r.list }

// Find returns the module with this id.
func (r *Registry) Find(id string) (Module, bool) {
	for _, m := range r.list {
		if m.ID == id {
			return m, true
		}
	}
	return Module{}, false
}

// Enabled says whether a module is on. A core module always is, and so is
// one nobody has switched. A module that is not in the list is not on.
func (r *Registry) Enabled(ctx context.Context, id string) (bool, error) {
	m, ok := r.Find(id)
	if !ok {
		return false, nil
	}
	if m.Core {
		return true, nil
	}
	switches, err := r.deps.DB.ModuleSwitches(ctx)
	if err != nil {
		return false, fmt.Errorf("modules: read switches: %w", err)
	}
	on, switched := switches[id]
	return !switched || on, nil
}

// Jobs collects every module's background jobs, after the platform's own.
// A module's job checks the switch each time it is due and does nothing
// while the module is off, so switching one off or back on needs no restart.
func (r *Registry) Jobs() []worker.Job {
	jobs := []worker.Job{home.DayJob(r.deps)}
	for _, m := range r.list {
		for _, svc := range m.Services {
			v, ok := svc.(Jobber)
			if !ok {
				continue
			}
			for _, job := range v.Jobs() {
				if !m.Core {
					job.Run = r.whileOn(m.ID, job.Run)
				}
				jobs = append(jobs, job)
			}
		}
	}
	return jobs
}

// whileOn runs a job only while its module is switched on.
func (r *Registry) whileOn(id string, run func(context.Context) error) func(context.Context) error {
	return func(ctx context.Context) error {
		on, err := r.Enabled(ctx, id)
		if err != nil {
			return err
		}
		if !on {
			return nil
		}
		return run(ctx)
	}
}

// SeedSteps returns every module's sample rows for the seed command, in
// list order. The order matters where one module's rows point at another's.
func (r *Registry) SeedSteps() []seed.Step {
	var steps []seed.Step
	for _, m := range r.list {
		for _, svc := range m.Services {
			if v, ok := svc.(Seeder); ok {
				steps = append(steps, seed.Step{Name: fmt.Sprintf("%s (%T)", m.ID, svc), Seed: v.Seed})
			}
		}
	}
	return steps
}
