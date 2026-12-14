// Package services builds every feature service and wires them to each
// other.
//
// It is a fixed list with every feature already in it: nobody appends. It
// imports no HTTP code, so the server and the API tests build exactly the
// same set.
package services

import (
	"github.com/coltoneshaw/homedashboard/internal/calendar"
	"github.com/coltoneshaw/homedashboard/internal/chores"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/meals"
	"github.com/coltoneshaw/homedashboard/internal/rewards"
	"github.com/coltoneshaw/homedashboard/internal/tasks"
	"github.com/coltoneshaw/homedashboard/internal/themes"
	"github.com/coltoneshaw/homedashboard/internal/today"
	"github.com/coltoneshaw/homedashboard/internal/weather"
	"github.com/coltoneshaw/homedashboard/internal/webhook"
	"github.com/coltoneshaw/homedashboard/internal/worker"
	"github.com/coltoneshaw/homedashboard/internal/year"
)

// Set is every feature service, one typed field each.
type Set struct {
	Chores   *chores.Service
	Tasks    *tasks.Service
	Rewards  *rewards.Service
	Themes   *themes.Service
	Calendar *calendar.Service
	Weather  *weather.Service
	Webhook  *webhook.Service
	Meals    *meals.Service
	Goals    *goals.Service
	Year     *year.Service
	Today    *today.Service

	deps home.Deps
}

// New builds every service from deps, fills deps.Src so each can read the
// others, and registers the webhook sink on the bus. deps.Src must be set:
// it is the one pointer every service shares.
func New(deps home.Deps) *Set {
	if deps.Src == nil {
		deps.Src = &home.Sources{}
	}
	set := &Set{
		Chores:   chores.New(deps),
		Tasks:    tasks.New(deps),
		Rewards:  rewards.New(deps),
		Themes:   themes.New(deps),
		Calendar: calendar.New(deps),
		Weather:  weather.New(deps),
		Webhook:  webhook.New(deps),
		Meals:    meals.New(deps),
		Goals:    goals.New(deps),
		Year:     year.New(deps),
		Today:    today.New(deps),
		deps:     deps,
	}

	*deps.Src = home.Sources{
		Todos:        []home.TodoSource{set.Chores, set.Tasks, set.Meals, set.Goals},
		Events:       set.Calendar,
		Contributors: []home.DateContributor{set.Chores, set.Goals, set.Year},
		Weather:      set.Weather,
		Dinners:      set.Meals,
		Goals:        set.Goals,
		Chores:       set.Chores,
		Year:         set.Year,
	}
	if deps.Bus != nil {
		deps.Bus.AddSink(set.Webhook)
	}
	return set
}

// Deps returns what the set was built from, with Src filled in.
func (s *Set) Deps() home.Deps { return s.deps }

// Jobs collects every background job: Foundation's own and each feature's.
func (s *Set) Jobs() []worker.Job {
	jobs := []worker.Job{home.DayJob(s.deps)}
	for _, feature := range [][]worker.Job{
		s.Chores.Jobs(),
		s.Tasks.Jobs(),
		s.Rewards.Jobs(),
		s.Themes.Jobs(),
		s.Calendar.Jobs(),
		s.Weather.Jobs(),
		s.Webhook.Jobs(),
		s.Meals.Jobs(),
		s.Goals.Jobs(),
		s.Year.Jobs(),
		s.Today.Jobs(),
	} {
		jobs = append(jobs, feature...)
	}
	return jobs
}
