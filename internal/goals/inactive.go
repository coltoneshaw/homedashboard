package goals

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// peopleLeft is the event the job publishes after it took a person made
// inactive off a goal, so every screen showing the goal reads it again.
const peopleLeft = "goals.people.left"

// takeOffInactive takes every person made inactive off the open goals they
// are still on, as a parent does in Edit people: their row keeps the day
// they left (today) and, on a goal tracked for each owner, their number is
// put away from today with its entries kept. Made active again, a person is
// on no goal until a parent adds them back, which brings their old number
// back.
func (s *Service) takeOffInactive(ctx context.Context) error {
	started := s.deps.Clock.Now()
	people, err := s.deps.DB.PeopleList(ctx, false)
	if err != nil {
		return fmt.Errorf("goals: take off inactive: %w", err)
	}
	var inactive []int64
	for i := range people {
		if !people[i].Active {
			inactive = append(inactive, people[i].ID)
		}
	}
	if len(inactive) == 0 {
		return nil
	}
	rows, err := listOnGoals(ctx, s.deps.DB, inactive)
	if err != nil {
		return fmt.Errorf("goals: take off inactive: %w", err)
	}
	if len(rows) == 0 {
		return nil
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return fmt.Errorf("goals: take off inactive: %w", err)
	}
	took := 0
	for _, r := range rows {
		err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
			return takeOff(ctx, s.deps.DB, tx, r.GoalID, r.PersonID, local.Today, started)
		})
		if err != nil {
			return fmt.Errorf("goals: take off inactive: %w", err)
		}
		took++
	}
	s.deps.Bus.Publish(ctx, events.Event{Type: peopleLeft, Topics: []string{moduleID, "todos", "people"}})
	err = kit.Record(ctx, s.deps, kit.Entry{
		Module: moduleID, Kind: "people", Title: "Took people made inactive off their goals", Started: started,
		Facts: []kit.Fact{kit.Count("taken off", took)},
	})
	if err != nil {
		return fmt.Errorf("goals: take off inactive: %w", err)
	}
	return nil
}

// takeOff takes one person off one goal, unless a change since the list was
// read did it already.
func takeOff(ctx context.Context, db *store.DB, tx store.Tx, goalID, personID int64, today dates.Date, at time.Time) error {
	g, err := lockGoal(ctx, tx, goalID)
	if err != nil {
		return err
	}
	// Made active again since the list was read: they stay on.
	people, err := db.PeopleListTx(ctx, tx)
	if err != nil {
		return err
	}
	if at := slices.IndexFunc(people, func(p store.Person) bool { return p.ID == personID }); at < 0 || people[at].Active {
		return nil
	}
	rows, err := listGoalPeople(ctx, tx, []int64{g.ID})
	if err != nil {
		return err
	}
	mine := slices.IndexFunc(rows, func(r goalPersonRow) bool { return r.PersonID == personID })
	if mine < 0 || !rows[mine].LeftOn.IsZero() || !g.ClosedOn.IsZero() || g.ArchivedAt != nil {
		return nil
	}
	if err := setGoalPerson(ctx, tx, g.ID, personID, rows[mine].Role, today, at); err != nil {
		return err
	}
	if g.Tracking != trackingEach {
		return nil
	}
	tracks, err := listTracks(ctx, tx, []int64{g.ID})
	if err != nil {
		return err
	}
	return changeTrackFor(ctx, tx, g.ID, personID, false, tracks, today, at)
}
