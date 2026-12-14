// Package goals is the family's goals: six kinds, how each is scored and
// drawn, and who may see which.
//
// This is Foundation's stub. It answers every question with nothing, so the
// shared screens build and run before the feature lands; the goals package
// replaces the contents of this file.
package goals

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// Service is the goals feature. It is a to-do source ("goal"), the
// home.GoalSource, and a date contributor (plans and look-forward dates).
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Jobs returns the feature's background jobs.
func (s *Service) Jobs() []worker.Job { return nil }

// Key names the to-do source.
func (s *Service) Key() string { return "goal" }

// Todos lists the goal week items for a date.
func (s *Service) Todos(context.Context, home.TodoQuery) ([]home.Todo, error) { return nil, nil }

// SetDone ticks or un-ticks a goal week item.
func (s *Service) SetDone(_ context.Context, id string, _ dates.Date, _ bool, _ auth.Principal) (home.TodoChange, error) {
	return home.TodoChange{}, fmt.Errorf("goals: todo %q: %w", id, store.ErrNotFound)
}

// Slices returns every goal slice the viewer may see.
func (s *Service) Slices(context.Context, auth.Principal) ([]home.GoalSlice, error) { return nil, nil }

// ByPillar returns the goals under each pillar.
func (s *Service) ByPillar(context.Context, auth.Principal) ([]home.PillarGoals, error) {
	return nil, nil
}

// Checkins returns the Sunday reset's goal rows.
func (s *Service) Checkins(context.Context, dates.Date, auth.Principal) ([]home.GoalCheckin, error) {
	return nil, nil
}

// QuickLog adds one to a goal with a quick action.
func (s *Service) QuickLog(context.Context, int64, auth.Principal) (home.GoalSlice, error) {
	return home.GoalSlice{}, home.Refused{Msg: "Goals are not set up yet."}
}

// Dates contributes planned nights and look-forward dates to the calendar.
func (s *Service) Dates(context.Context, dates.Date, dates.Date, auth.Principal) ([]home.Event, error) {
	return nil, nil
}
