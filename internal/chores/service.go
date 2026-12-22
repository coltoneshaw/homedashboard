// Package chores is the jobs: who does what, in which period, and the stars a
// tick earns. A daily job is ticked each day, a weekly one each week, a
// monthly one each month, and a one-off once. A trip excuses a traveler's jobs or
// hands them to a stand-in. Teams are not here yet, so Pairings answers with
// nothing.
package chores

import (
	"context"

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

// DayTopics are what an open screen reads again when the day changes
// (home.DayBound).
func (s *Service) DayTopics() []string { return []string{"chores"} }
