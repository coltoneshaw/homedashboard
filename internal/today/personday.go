package today

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

type personDayInput struct {
	PersonID int64 `query:"personId" minimum:"1" required:"true" doc:"Whose day."`
}

type personDayOutput struct{ Body wire.PersonDay }

// personDay is one person's timeline for the household's today. It reads the
// calendar and the dinner plan only through home, so what Calendar leaves
// out for this reader is never here.
func (s *Service) personDay(ctx context.Context, in *personDayInput) (*personDayOutput, error) {
	day, err := s.buildPersonDay(ctx, in.PersonID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &personDayOutput{Body: day}, nil
}

func (s *Service) buildPersonDay(ctx context.Context, personID int64) (wire.PersonDay, error) {
	if s.deps.Src == nil || s.deps.Src.Day == nil {
		return wire.PersonDay{}, fmt.Errorf("today: the calendar is not connected")
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return wire.PersonDay{}, err
	}
	people, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return wire.PersonDay{}, fmt.Errorf("today: people: %w", err)
	}
	if !slices.ContainsFunc(people, func(p store.Person) bool { return p.ID == personID }) {
		return wire.PersonDay{}, fmt.Errorf("today: person %d: %w", personID, store.ErrNotFound)
	}
	events, kept, err := s.deps.Src.Day.DayEvents(ctx, local.Today, auth.From(ctx))
	if err != nil {
		return wire.PersonDay{}, fmt.Errorf("today: calendar: %w", err)
	}
	out := wire.PersonDay{Date: kit.Date(local.Today), Now: local.Now, Items: []wire.DayItem{}, IsMoreForParents: kept}
	dayStart, dayEnd := local.Today.Start(local.Loc), local.Today.AddDays(1).Start(local.Loc)
	hiddenN := 0
	for i := range events {
		e := &events[i]
		if !shows(e.Kind) || !e.End.After(dayStart) && !e.Start.Equal(e.End) || !e.Start.Before(dayEnd) {
			continue
		}
		// Only the family's calendar is everyone's. One of a person who has
		// left names nobody and is not the family's: it is on no one's day.
		family := e.Family
		if !family && !slices.Contains(e.PersonIDs, personID) {
			continue
		}
		if e.Masked || e.Health {
			hiddenN++
		}
		out.Items = append(out.Items, eventItem(e, local.Today, hiddenN, family, local.Loc))
	}
	if s.deps.Src.Dinners != nil {
		if item, ok, err := s.dinnerItem(ctx, local, personID); err != nil {
			return wire.PersonDay{}, err
		} else if ok {
			out.Items = append(out.Items, item)
		}
	}
	slices.SortStableFunc(out.Items, func(a, b wire.DayItem) int {
		if a.IsAllDay != b.IsAllDay {
			if a.IsAllDay {
				return -1
			}
			return 1
		}
		return a.StartsAt.Compare(b.StartsAt)
	})
	return out, nil
}

func eventItem(e *home.Event, on dates.Date, n int, family bool, loc *time.Location) wire.DayItem {
	end := e.End.In(loc)
	id := e.ID
	hidden := e.Masked || e.Health
	if hidden {
		// What a reader may not open is not named by the entry, not even
		// by a hash of it: the id is the item's place among the day's
		// hidden ones, which holds while the day's events do not change.
		id = "hidden-" + on.String() + "-" + strconv.Itoa(n)
	}
	item := wire.DayItem{
		Kind: e.Kind, ID: id, Title: e.Title, TimeLabel: timeLabel(e), StartsAt: e.Start.In(loc), EndsAt: &end,
		IsAllDay: e.AllDay, IsFamily: family, PersonIDs: slices.Clone(e.PersonIDs), Page: e.Page,
	}
	if item.PersonIDs == nil || family {
		item.PersonIDs = []int64{}
	}
	if len(e.Sources) > 0 {
		item.FeedName = e.Sources[0].Name
	}
	if e.EntryID != 0 && !hidden {
		item.Link = &wire.DayLink{Module: "calendar", ID: strconv.FormatInt(e.EntryID, 10)}
	}
	return item
}

// dinnerItem is tonight's dinner at its serve time, when one is planned.
func (s *Service) dinnerItem(ctx context.Context, local home.Local, personID int64) (wire.DayItem, bool, error) {
	dinners, err := s.deps.Src.Dinners.Dinners(ctx, local.Today, local.Today)
	if err != nil {
		return wire.DayItem{}, false, fmt.Errorf("today: dinner: %w", err)
	}
	if len(dinners) == 0 || !dinners[0].Planned {
		return wire.DayItem{}, false, nil
	}
	d := dinners[0]
	serve := d.ServeTime
	if serve == (dates.TimeOfDay{}) {
		serve = local.Settings.DinnerTime
	}
	start := local.Today.AtTime(local.Loc, serve)
	item := wire.DayItem{
		Kind: "dinner", ID: "dinner-" + local.Today.String(), Title: d.Title, StartsAt: start,
		PersonIDs: []int64{}, CookPersonID: d.CookPersonID, IsCook: d.CookPersonID == personID,
		Link: &wire.DayLink{Module: "meals", ID: local.Today.String()},
	}
	_, item.TimeLabel = dates.WhenWords(start, start, false)
	if d.DurationMin > 0 {
		end := start.Add(time.Duration(d.DurationMin) * time.Minute)
		item.EndsAt = &end
		item.TimeLabel, _ = dates.WhenWords(start, end, false)
	}
	return item, true, nil
}
