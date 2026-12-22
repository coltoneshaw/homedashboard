// Package chores is the jobs: who does what, in which period, and the stars a
// tick earns. A daily job is ticked each day, a weekly one each week, a
// monthly one each month, and a one-off once. Travel and teams are not here
// yet, so Pairings and Travel still answer with nothing.
package chores

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// Service is the chores feature. It is a to-do source ("chore"), the
// home.ChoreSource, and a date contributor (travel periods).
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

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
