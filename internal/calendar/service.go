// Package calendar is the family calendar: stored entries, their repeats,
// what each viewer may read, and the dates other features contribute.
//
// This is Foundation's stub. It answers with an empty calendar, so the
// shared screens build and run before the feature lands; the calendar package
// replaces the contents of this file.
package calendar

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// Service is the calendar feature. It is the home.EventSource.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Jobs returns the feature's background jobs.
func (s *Service) Jobs() []worker.Job { return nil }

// Events returns the calendar for a range of days as the viewer may see it.
func (s *Service) Events(context.Context, dates.Date, dates.Date, auth.Principal) ([]home.Event, error) {
	return nil, nil
}
