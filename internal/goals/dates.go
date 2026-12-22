package goals

import (
	"context"
	"fmt"
	"strconv"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Dates puts a goal's day on the calendar (P6.4; 07 section 8.3): the end date
// of every open goal the viewer may see, and a countdown's day. Goals stores
// no calendar entry and writes to no outside calendar. A goal the viewer may
// not see sends nothing at all, never a masked row.
func (s *Service) Dates(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, error) {
	v, err := s.viewAs(ctx, viewer)
	if err != nil {
		return nil, fmt.Errorf("goals: dates: %w", err)
	}
	rows, err := listGoalsOverlapping(ctx, s.deps.DB, from, to)
	if err != nil {
		return nil, fmt.Errorf("goals: dates: %w", err)
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return nil, err
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("goals: dates: %w", err)
	}
	var out []home.Event
	for i := range rows {
		g := rows[i]
		if g.Outcome != "" || g.DueOn.IsZero() || !g.DueOn.Between(from, to) {
			continue
		}
		if _, away := v.tree.PutAwayOn(g.ContainerID); away || !v.seen(places[g.ID].SeriesID, g.ContainerID) {
			continue
		}
		owners, err := s.ownersOf(ctx, g)
		if err != nil {
			return nil, err
		}
		out = append(out, home.Event{
			ID:    "goal-" + strconv.FormatInt(g.ID, 10) + "-" + g.DueOn.String(),
			Title: g.Title,
			Start: g.DueOn.Start(local.Loc), End: g.DueOn.AddDays(1).Start(local.Loc),
			AllDay: true, Family: g.Audience == audienceHousehold, ShowInWeek: true,
			PersonIDs: owners, Display: "normal", Kind: "goal",
			DayLabel: g.DueOn.Long(), TimeLabel: "All day",
		})
	}
	return out, nil
}

// ownersOf is a goal's owners in family order, those who had left excluded.
func (s *Service) ownersOf(ctx context.Context, g goalRow) ([]int64, error) {
	people, err := listGoalPeople(ctx, s.deps.DB, []int64{g.ID})
	if err != nil {
		return nil, fmt.Errorf("goals: owners of goal %d: %w", g.ID, err)
	}
	all, err := s.deps.DB.PeopleList(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("goals: owners of goal %d: %w", g.ID, err)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("goals: owners of goal %d: %w", g.ID, err)
	}
	return ownerIDsOf(people, all, local.Today), nil
}

// ownerIDsOf is the owners among people, in the order of all (family order),
// leaving out anyone who had left by day.
func ownerIDsOf(people []goalPersonRow, all []store.Person, day dates.Date) []int64 {
	out := []int64{}
	for i := range all {
		for _, gp := range people {
			if gp.PersonID == all[i].ID && gp.Role == roleOwner && (gp.LeftOn.IsZero() || gp.LeftOn.After(day)) {
				out = append(out, gp.PersonID)
				break
			}
		}
	}
	return out
}
