// Package year is Our year (the plan, its rhythms, the retreat, the dates to
// protect) and the Sunday reset.
//
// This is Foundation's stub. It says there is no plan, so the shared screens
// build and run before the feature lands; the year package replaces the
// contents of this file.
package year

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// Service is the Our year and Sunday reset feature. It is the
// home.YearSource and a date contributor (protected dates).
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Jobs returns the feature's background jobs.
func (s *Service) Jobs() []worker.Job { return nil }

// Current returns the current plan's year and word.
func (s *Service) Current(context.Context) (year int, word string, ok bool, err error) {
	return 0, "", false, nil
}

// Dates contributes protected dates to the calendar.
func (s *Service) Dates(context.Context, dates.Date, dates.Date, auth.Principal) ([]home.Event, error) {
	return nil, nil
}
