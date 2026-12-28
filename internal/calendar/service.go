// Package calendar is the family calendar: the calendars the wall is fed
// from, their events, what each one shows, and the dates other features
// contribute.
//
// Events live in Google Calendar, which each parent connects for
// themselves in Admin. They are read into the module's own tables on a
// timer (google.go) and served from there, so the wall never waits on
// Google. An event added, changed or removed here is written to Google
// first (write.go) and kept only once Google has it. A job says when it is
// time to leave for an event with a place (leave.go).
package calendar

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// ID is the module's key, and the topic its screens read again on.
const ID = "calendar"

// Service is the calendar feature. It is the home.EventSource.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// feedsThing is every calendar together, for a rule that covers them all.
const feedsThing = "calendar.feeds"

// feedThing is one calendar as a parent shows or hides it.
func feedThing(id int64) string { return "calendar.feed." + strconv.FormatInt(id, 10) }

// Things are the calendars: each one on its own, under all of them. They
// are the whole family's until a parent says otherwise. One that is hidden
// from the wall is on nobody's, so it is not listed.
func (s *Service) Things(ctx context.Context) ([]home.Thing, error) {
	feeds, err := listFeeds(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("calendar: things: %w", err)
	}
	out := []home.Thing{{ID: feedsThing, Name: "Calendars", Open: true}}
	for i := range feeds {
		if feeds[i].Shows != showsHidden {
			out = append(out, home.Thing{ID: feedThing(feeds[i].ID), Name: feeds[i].Name, Parent: feedsThing, Open: true})
		}
	}
	return out, nil
}

// Events returns the calendar for a range of days: the kept events of every
// feed that is on the wall and that the viewer may see, with the words left out of a feed that shows
// only its times, merged with the dates other features contribute and
// sorted by start.
func (s *Service) Events(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, error) {
	out, _, err := s.eventsKept(ctx, from, to, viewer)
	return out, err
}

// DayEvents is Events for one day, and whether a calendar was left out for
// this viewer.
func (s *Service) DayEvents(ctx context.Context, on dates.Date, viewer auth.Principal) ([]home.Event, bool, error) {
	return s.eventsKept(ctx, on, on, viewer)
}

func (s *Service) eventsKept(ctx context.Context, from, to dates.Date, viewer auth.Principal) ([]home.Event, bool, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, false, fmt.Errorf("calendar: events: %w", err)
	}
	kept, err := s.listShownEvents(ctx, from.Start(local.Loc), to.AddDays(1).Start(local.Loc))
	if err != nil {
		return nil, false, fmt.Errorf("calendar: events: %w", err)
	}
	sight, err := kit.SeesAs(ctx, s.deps.DB, viewer)
	if err != nil {
		return nil, false, fmt.Errorf("calendar: events: %w", err)
	}
	active, err := s.active(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("calendar: events: %w", err)
	}
	out := make([]home.Event, 0, len(kept))
	for i := range kept {
		if sight.Can(true, feedThing(kept[i].FeedID), feedsThing) {
			out = append(out, shown(&kept[i], local, active))
		}
	}
	if s.deps.Src != nil {
		for _, contributor := range s.deps.Src.Contributors {
			more, err := contributor.Dates(ctx, from, to, viewer)
			if err != nil {
				return nil, false, fmt.Errorf("calendar: events: %w", err)
			}
			out = append(out, more...)
		}
	}
	out = mergeSame(out)
	slices.SortStableFunc(out, func(a, b home.Event) int { return a.Start.Compare(b.Start) })
	return out, sight.Kept(), nil
}

// active is the ids of the people who are in the family now. A calendar
// given to anyone else names nobody on a read.
func (s *Service) active(ctx context.Context) (map[int64]bool, error) {
	people, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]bool, len(people))
	for i := range people {
		out[people[i].ID] = true
	}
	return out, nil
}

// shown is a kept event as the wall is given it. Its calendar's person is
// named only while they are active; a calendar of someone who has left is
// nobody's, and not the family's either.
func shown(e *event, local home.Local, active map[int64]bool) home.Event {
	out := home.Event{
		ID: "feed-" + strconv.FormatInt(e.ID, 10), EntryID: e.ID, Title: e.Title,
		Start: e.StartsAt.In(local.Loc), End: e.EndsAt.In(local.Loc), AllDay: e.AllDay,
		Family: e.PersonID == nil, ShowInWeek: true, Display: "normal", Kind: "event",
		Editable:  writeBlock(e.facts()) == "",
		Repeating: e.SeriesRef != "",
		PersonIDs: []int64{},
	}
	source := home.EventFeed{EntryID: e.ID, FeedID: e.FeedID, Name: e.FeedName}
	if e.PersonID != nil && active[*e.PersonID] {
		out.PersonIDs = []int64{*e.PersonID}
		source.PersonID = *e.PersonID
	}
	if e.Shows == showsBusy {
		out.Title, out.Masked = "Busy", true
		// A calendar that shows only its times does not give its name away.
		source.Name = "Busy"
	}
	out.Location = e.Location
	if e.Shows == showsBusy {
		out.Location = ""
	}
	if e.IsHealth {
		// A health calendar's words never go out: the server decides, not the screen.
		out.Title, out.Health, out.Location, out.Editable = "Appointment", true, "", false
		source.Name = "Appointment"
	}
	out.Sources = []home.EventFeed{source}
	if out.Title == "" {
		out.Title = "No title"
	}
	out.DayLabel = dates.Of(out.Start).Long()
	out.TimeLabel, out.StartLabel = whenWords(out.Start, out.End, e.AllDay)
	return out
}

// whenWords are an event's times in words, read in the zone start and end
// carry: the whole span ("5:00 to 6:30") and the start alone ("5:00"). An
// all-day event is "All day" for both.
func whenWords(start, end time.Time, allDay bool) (span, from string) {
	if allDay {
		return "All day", "All day"
	}
	return dates.ClockRange(start, end), dates.ClockLabel(start)
}

// Routes are the module's endpoints.
func (s *Service) Routes(api huma.API) {
	s.soundsRoutes(api)
	huma.Register(api, kit.Op("list-calendar-events", http.MethodGet, "/calendar/events",
		"The calendar for a range of days", "Calendar", auth.CapWall,
		kit.Describe("Every event that touches the days asked for, earliest first. While a screen keeps asking, "+
			"the calendars are read from Google every minute instead of every fifteen.")), s.listEvents)
	huma.Register(api, kit.Op("list-calendar-feeds", http.MethodGet, "/calendar/feeds",
		"The calendars the wall can be fed from", "Calendar", auth.CapParent), s.listFeeds)
	huma.Register(api, kit.Op("set-calendar-feed", http.MethodPut, "/calendar/feeds/{id}",
		"Say whose a calendar is and what it shows", "Calendar", auth.CapParent,
		kit.Describe("A calendar that is found starts hidden. Showing one reads its events at once."),
		kit.Tells("calendar.feed_changed", ID, "today")), s.setFeed)
	huma.Register(api, kit.Op("add-calendar-event", http.MethodPost, "/calendar/events",
		"Add an event to a calendar", "Calendar", auth.CapParent,
		kit.Describe("Written to the calendar in Google as the parent whose connection reads it, then kept. One "+
			"that repeats answers with its first occurrence. 409 "+
			"for a calendar that is hidden or cannot be written to, or when that parent has to connect again."),
		kit.Tells("calendar.event_changed", ID, "today")), s.addEvent)
	huma.Register(api, kit.Op("get-calendar-event", http.MethodGet, "/calendar/events/{id}",
		"One event", "Calendar", auth.CapWall,
		kit.Describe("An event of a calendar that is on the wall with all its calendar says about it: where, the "+
			"notes as words alone, its page and who is invited. None of that for a calendar that shows only its times. "+
			"seenBy says who may see it, from the rules on its calendar: everyone, the parents, or the parents and the "+
			"people named (only people in the family now). 404 for a reader who may not see it.")),
		s.getEvent)
	huma.Register(api, kit.Op("set-calendar-event", http.MethodPut, "/calendar/events/{id}",
		"Change an event", "Calendar", auth.CapParent,
		kit.Describe("Changes it in Google. One occurrence of a repeating event is changed on its own, or every "+
			"occurrence with series. Naming another calendar moves it there. Repeat sets how it repeats for every "+
			"occurrence (so with series), clearRepeat stops it repeating, and on an event that happens once Repeat starts it "+
			"repeating from that event."),
		kit.Tells("calendar.event_changed", ID, "today")), s.setEvent)
	huma.Register(api, kit.Op("remove-calendar-event", http.MethodDelete, "/calendar/events/{id}",
		"Remove an event", "Calendar", auth.CapParent,
		kit.Describe("Removes it in Google. One occurrence of a repeating event is removed on its own, unless "+
			"series is true: then every occurrence goes."),
		kit.Tells("calendar.event_changed", ID, "today")), s.removeEvent)
}

type listEventsInput struct {
	kit.DayRange
}

type eventsOutput struct {
	Body wire.CalendarEventList
}

func (s *Service) listEvents(ctx context.Context, in *listEventsInput) (*eventsOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	from, to, err := in.Dates(local.Today)
	if err != nil {
		return nil, err
	}
	// Someone is looking: keep the faster pace.
	kit.Watching(s.deps, Google)
	events, err := s.Events(ctx, from, to, auth.From(ctx))
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := &eventsOutput{Body: wire.CalendarEventList{Events: make([]wire.CalendarEvent, 0, len(events))}}
	for i := range events {
		e := &events[i]
		out.Body.Events = append(out.Body.Events, toWireEvent(e))
	}
	if out.Body.NotConnected, err = s.notConnected(ctx, auth.From(ctx).Parent()); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// notConnected is the active parents whose Google calendar is not being
// read: no connection (never), one that has failed on its last try (lost), or
// one that was not allowed to write events (readOnly). Only a parent reader
// is told readOnly: to anyone else that parent is connected, as it always was.
func (s *Service) notConnected(ctx context.Context, toParent bool) ([]wire.CalendarNotConnected, error) {
	people, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("calendar: not connected: %w", err)
	}
	accounts, err := s.deps.DB.IntegrationAccounts(ctx, Google)
	if err != nil {
		return nil, fmt.Errorf("calendar: not connected: %w", err)
	}
	type state struct{ lost, readOnly bool }
	have := make(map[int64]state, len(accounts))
	for i := range accounts {
		have[accounts[i].PersonID] = state{lost: accounts[i].Failure != "", readOnly: !grantedEvents(accounts[i].Scopes)}
	}
	out := []wire.CalendarNotConnected{}
	for i := range people {
		p := &people[i]
		if p.Role != auth.RoleParent {
			continue
		}
		switch st, connected := have[p.ID]; {
		case !connected:
			out = append(out, wire.CalendarNotConnected{PersonID: p.ID, Reason: "never"})
		case st.lost:
			out = append(out, wire.CalendarNotConnected{PersonID: p.ID, Reason: "lost"})
		case st.readOnly && toParent:
			out = append(out, wire.CalendarNotConnected{PersonID: p.ID, Reason: "readOnly"})
		}
	}
	return out, nil
}

func toWireEvent(e *home.Event) wire.CalendarEvent {
	people := e.PersonIDs
	if people == nil {
		people = []int64{}
	}
	sources := make([]wire.CalendarEventSource, 0, len(e.Sources))
	for _, f := range e.Sources {
		sources = append(sources, wire.CalendarEventSource{FeedID: f.FeedID, FeedName: f.Name, PersonID: f.PersonID})
	}
	return wire.CalendarEvent{
		ID: e.ID, Title: e.Title, Start: e.Start, End: e.End, IsAllDay: e.AllDay, IsFamily: e.Family,
		IsMasked: e.Masked, IsHealth: e.Health, Location: e.Location, PersonIDs: people, Kind: e.Kind, TimeLabel: e.TimeLabel, StartLabel: e.StartLabel,
		EntryID: e.EntryID, IsEditable: e.Editable, IsRepeating: e.Repeating,
		Sources: sources,
	}
}

type feedsOutput struct {
	Body wire.CalendarFeedList
}

type feedOutput struct {
	Body wire.CalendarFeed
}

func toWireFeed(f *feed, grants map[int64]grant, counts map[int64]int) wire.CalendarFeed {
	block := writeBlock(f.facts(grants))
	out := wire.CalendarFeed{
		ID: f.ID, Name: f.Name, PersonID: f.PersonID, Shows: f.Shows, IsHealth: f.IsHealth, SyncedAt: f.PulledAt,
		CanWrite: block == "", WriteBlock: block, EventCount: counts[f.ID],
	}
	if f.AccountID != nil {
		if g, ok := grants[*f.AccountID]; ok {
			person := g.PersonID
			out.ReadAsPersonID = &person
		}
	}
	return out
}

func (s *Service) listFeeds(ctx context.Context, _ *struct{}) (*feedsOutput, error) {
	feeds, err := listFeeds(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	grants, err := s.grants(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	counts, err := countEvents(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := &feedsOutput{Body: wire.CalendarFeedList{Feeds: make([]wire.CalendarFeed, 0, len(feeds))}}
	for i := range feeds {
		out.Body.Feeds = append(out.Body.Feeds, toWireFeed(&feeds[i], grants, counts))
	}
	return out, nil
}

type setFeedInput struct {
	kit.IDPath
	Body wire.CalendarFeedInput
}

func (s *Service) setFeed(ctx context.Context, in *setFeedInput) (*feedOutput, error) {
	var saved feed
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if in.Body.PersonID != nil {
			// Someone who has left is not given a calendar; one who is not
			// there is refused by the reference, below.
			if p, err := s.deps.DB.PersonGet(ctx, *in.Body.PersonID); err == nil && !p.Active {
				return store.ErrReferenced
			}
		}
		var err error
		if saved, err = updateFeed(ctx, tx, in.ID, in.Body.PersonID, in.Body.Shows, in.Body.IsHealth, s.deps.Clock.Now()); err != nil {
			return err
		}
		if saved.Shows == showsHidden {
			// What a hidden calendar says is not kept.
			_, err = deleteEventsExcept(ctx, tx, saved.ID, []string{})
		}
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.When(err, store.ErrReferenced, "There is no such person."))
	}
	if saved.Shows != showsHidden {
		// Read it now, so the wall has it when the parent looks. A failure
		// is recorded for Admin like any other and does not undo the change.
		if err := kit.Sync(ctx, s.deps, Google, kit.CauseManual); err != nil && !errors.Is(err, outside.ErrNotConfigured) {
			kit.Log(ctx, s.deps.Log).Warn("sync after showing a calendar failed", "error", err)
		}
		feeds, err := listFeeds(ctx, s.deps.DB)
		if err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		for i := range feeds {
			if feeds[i].ID == saved.ID {
				saved = feeds[i]
			}
		}
	}
	grants, err := s.grants(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	counts, err := countEvents(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &feedOutput{Body: toWireFeed(&saved, grants, counts)}, nil
}

// DayTopics are what an open screen reads again when the day changes
// (home.DayBound).
func (s *Service) DayTopics() []string { return []string{"calendar"} }
