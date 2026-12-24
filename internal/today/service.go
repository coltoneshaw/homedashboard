// Package today assembles the Today screen from what the other modules know.
//
// It reads the calendar only through home.EventSource (never by importing
// internal/calendar), so what Calendar hides from the viewer stays hidden:
// health entries arrive as "Appointment", and an event Calendar leaves out
// is never here to show.
package today

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

const (
	// leaveBeforeHour is the hour of the day before which an event starts
	// for it to give someone a leave time.
	leaveBeforeHour = 10
	// planMax is the most items tomorrow's plan shows.
	planMax = 6
	// eventKind is the only kind of calendar entry Today draws: contributed
	// dates (trips, protected days, goal nights) are not appointments.
	eventKind = "event"
)

// Service is the Today feature.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// calendar is the typed contract with Calendar: the one seam, read when asked
// so the module that answers it can be switched off or replaced.
func (s *Service) calendar() (home.EventSource, error) {
	if s.deps.Src == nil || s.deps.Src.Events == nil {
		return nil, fmt.Errorf("today: the calendar is not connected")
	}
	return s.deps.Src.Events, nil
}

// Routes are the Today endpoints.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("get-leave-times", http.MethodGet, "/today/leave-times",
		"When each person leaves today", "Today", auth.CapWall,
		kit.Describe("For each person, the first event today that involves them and starts before 10:00 in the household's timezone. "+
			"People with no such event are left out. All-day events never count; an event on everyone's calendar involves every active person. "+
			"Titles are as the calendar shows them to this viewer.")),
		s.leaveTimes)
	huma.Register(api, kit.Op("get-tomorrows-plan", http.MethodGet, "/today/tomorrow",
		"Tomorrow's plan", "Today", auth.CapWall,
		kit.Describe("Tomorrow's events in start order (all-day first), at most 6, with the people involved. Titles are as the calendar shows them to this viewer.")),
		s.tomorrow)
	huma.Register(api, kit.Op("get-person-day", http.MethodGet, "/today/day",
		"One person's day", "Today", auth.CapWall,
		kit.Describe("Today's events on that person's calendars and on the family's, and tonight's dinner when one is planned, with times in the household's zone. "+
			"All-day events come first, then by start. Each event is as Calendar shows it to this reader: a calendar a parent has not shown them is left out, and isMoreForParents says something was. "+
			"The server sends now and times only; the screen decides what is on now and what is next. 404 for a person who is not active.")),
		s.personDay)
}

// day is the events of one day, as the viewer may see them, and the family
// that day's events are matched against.
type day struct {
	local  home.Local
	events []home.Event
	family []int64
}

func (s *Service) read(ctx context.Context, offset int) (day, error) {
	cal, err := s.calendar()
	if err != nil {
		return day{}, err
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return day{}, err
	}
	d := local.Today.AddDays(offset)
	all, err := cal.Events(ctx, d, d, auth.From(ctx))
	if err != nil {
		return day{}, fmt.Errorf("today: calendar: %w", err)
	}
	people, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return day{}, fmt.Errorf("today: people: %w", err)
	}
	out := day{local: local, family: make([]int64, 0, len(people))}
	for i := range people {
		out.family = append(out.family, people[i].ID)
	}
	for i := range all {
		e := all[i]
		e.Start = e.Start.In(local.Loc)
		// Only what starts on the day asked for: a longer event is on the
		// day it begins.
		if e.Kind == eventKind && dates.Of(e.Start) == d {
			out.events = append(out.events, e)
		}
	}
	slices.SortStableFunc(out.events, func(a, b home.Event) int { return a.Start.Compare(b.Start) })
	return out, nil
}

// involved is who an event is for, in the family's order: everyone's events
// are everyone's. People who are not active are left out, so an event of a
// calendar of someone who has left is nobody's.
func (d day) involved(e *home.Event) []int64 {
	if e.Family {
		return slices.Clone(d.family)
	}
	out := make([]int64, 0, len(e.PersonIDs))
	for _, id := range d.family {
		if slices.Contains(e.PersonIDs, id) {
			out = append(out, id)
		}
	}
	return out
}

// leaveTimes is the rule: each person's first timed event today that starts
// before 10:00 where the household lives.
func (d day) leaveTimes() []wire.LeaveTime {
	cutoff := d.local.Today.At(d.local.Loc, leaveBeforeHour, 0)
	out := []wire.LeaveTime{}
	seen := map[int64]bool{}
	for i := range d.events {
		e := &d.events[i]
		if e.AllDay || !e.Start.Before(cutoff) {
			continue
		}
		for _, id := range d.involved(e) {
			if !seen[id] {
				seen[id] = true
				out = append(out, wire.LeaveTime{PersonID: id, Start: e.Start, Title: e.Title})
			}
		}
	}
	// Events are in start order, so this keeps the family's order for a tie.
	slices.SortStableFunc(out, func(a, b wire.LeaveTime) int { return a.Start.Compare(b.Start) })
	return out
}

// plan is the first items of the day, all-day first and then by start.
func (d day) plan() (items []wire.PlanItem, more int) {
	items = []wire.PlanItem{}
	ordered := slices.Clone(d.events)
	slices.SortStableFunc(ordered, func(a, b home.Event) int {
		if a.AllDay != b.AllDay {
			if a.AllDay {
				return -1
			}
			return 1
		}
		return a.Start.Compare(b.Start)
	})
	for i := range ordered {
		if len(items) == planMax {
			more++
			continue
		}
		e := &ordered[i]
		items = append(items, wire.PlanItem{Start: e.Start, IsAllDay: e.AllDay, Title: e.Title, PersonIDs: d.involved(e)})
	}
	return items, more
}

type leaveTimesOutput struct{ Body wire.LeaveTimes }

func (s *Service) leaveTimes(ctx context.Context, _ *struct{}) (*leaveTimesOutput, error) {
	d, err := s.read(ctx, 0)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &leaveTimesOutput{Body: wire.LeaveTimes{LeaveTimes: d.leaveTimes()}}, nil
}

type tomorrowOutput struct{ Body wire.TomorrowPlan }

func (s *Service) tomorrow(ctx context.Context, _ *struct{}) (*tomorrowOutput, error) {
	d, err := s.read(ctx, 1)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	items, more := d.plan()
	return &tomorrowOutput{Body: wire.TomorrowPlan{Date: kit.Date(d.local.Today.AddDays(1)), Items: items, More: more}}, nil
}

// DayTopics are what an open screen reads again when the day changes
// (home.DayBound).
func (s *Service) DayTopics() []string { return []string{"today"} }
