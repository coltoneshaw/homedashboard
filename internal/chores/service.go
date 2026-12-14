// Package chores is the weekly and monthly jobs: who does what, in which
// period, with which team, and what travel excuses or moves.
//
// This is Foundation's stub. It answers every question with nothing, so the
// shared screens build and run before the feature lands; the chores package
// replaces the contents of this file.
package chores

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// Service is the chores feature. It is a to-do source ("chore"), the
// home.ChoreSource, and a date contributor (travel periods).
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Jobs returns the feature's background jobs.
func (s *Service) Jobs() []worker.Job { return nil }

// Key names the to-do source.
func (s *Service) Key() string { return "chore" }

// Todos lists the chore instances for a date.
func (s *Service) Todos(context.Context, home.TodoQuery) ([]home.Todo, error) { return nil, nil }

// SetDone ticks or un-ticks a chore instance.
func (s *Service) SetDone(_ context.Context, id string, _ dates.Date, _ bool, _ auth.Principal) (home.TodoChange, error) {
	return home.TodoChange{}, fmt.Errorf("chores: todo %q: %w", id, store.ErrNotFound)
}

// WeekStats counts a week of weekly jobs.
func (s *Service) WeekStats(context.Context, dates.Date) (home.ChoreWeekStats, error) {
	return home.ChoreWeekStats{}, nil
}

// Pairings returns the chore teams for a week.
func (s *Service) Pairings(context.Context, dates.Date) ([]home.Pairing, bool, error) {
	return nil, false, nil
}

// Travel returns who is away in a range of days.
func (s *Service) Travel(context.Context, dates.Date, dates.Date) ([]home.Travel, error) {
	return nil, nil
}

// Dates contributes travel periods to the calendar.
func (s *Service) Dates(context.Context, dates.Date, dates.Date, auth.Principal) ([]home.Event, error) {
	return nil, nil
}
