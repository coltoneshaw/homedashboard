// Package year is Our year (the plan, its rhythms, the retreat, the dates to
// protect) and the Sunday reset.
//
// What it holds today is the weekly reset: one row a week, a note a goal and
// what each track showed when the note was first saved. It reads goals only
// through exported methods of the goals service and runs no SQL over a goal
// table. No year and no word is stored: Current is today's calendar year and
// the name of the container that holds today.
package year

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// noticeReset is the notice raised on the reset's day; its subject is the
// Monday of the week it is about.
const noticeReset = "goals.reset"

// Service is the Our year and Sunday reset feature. It is the
// home.YearSource and a date contributor (protected dates).
type Service struct {
	deps  home.Deps
	goals *goals.Service
}

// New builds the service, handed the goals service it reads through.
func New(deps home.Deps, source *goals.Service) *Service { return &Service{deps: deps, goals: source} }

// Current returns today's calendar year and, as the word, the name of the
// container that holds today. ok is false when none does.
func (s *Service) Current(ctx context.Context) (year int, word string, ok bool, err error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return 0, "", false, fmt.Errorf("year: current: %w", err)
	}
	word, ok, err = s.goals.CurrentContainer(ctx, local.Today)
	if err != nil || !ok {
		return 0, "", false, err
	}
	return local.Today.Year, word, true, nil
}

// Dates contributes protected dates to the calendar.
func (s *Service) Dates(context.Context, dates.Date, dates.Date, auth.Principal) ([]home.Event, error) {
	return nil, nil
}

// weekOf is the Monday of the latest Monday-to-Sunday week that ends on or
// before a day. With the reset on a Sunday that is the week ending that day.
func weekOf(day dates.Date) dates.Date { return day.AddDays(-6).Monday() }
