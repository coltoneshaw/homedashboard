package calendar

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The calendar is Google's: an event is written there first, as the parent
// whose connection reads its calendar, and kept here only once Google has
// answered with it. Nothing is written to a calendar that is hidden, that
// shows only its times, or that its reader may not change.

// writer returns a feed that may be written to and the connection to write
// it through.
func (s *Service) writer(ctx context.Context, feedID int64) (feed, *outside.Conn, error) {
	f, err := getFeed(ctx, s.deps.DB, feedID)
	if errors.Is(err, store.ErrNotFound) {
		return f, nil, kit.Refuse("There is no such calendar.")
	}
	if err != nil {
		return f, nil, err
	}
	grants, err := s.grants(ctx)
	if err != nil {
		return f, nil, err
	}
	switch writeBlock(f.facts(grants)) {
	case blockNotShown:
		return f, nil, kit.Refuse("That calendar is not shown on the wall, so nothing is written to it.")
	case blockPrivate:
		return f, nil, kit.Refuse("That calendar is kept private on the wall, so nothing is written to it.")
	case blockReadOnlyCalendar:
		return f, nil, kit.Refuse("That calendar can only be read.")
	case blockReadOnlyGrant:
		return f, nil, kit.Refuse("Google Calendar was connected to read only. Connect it again under Admin, Integrations, and allow changes to events.")
	case blockNotConnected:
		return f, nil, kit.Refuse("Nobody is connected to that calendar. Connect it under Admin, Integrations.")
	}
	conn, err := kit.ConnectAs(ctx, s.deps, Google, grants[*f.AccountID].PersonID)
	if err != nil {
		return f, nil, kit.When(err, outside.ErrNotConfigured,
			"Nobody is connected to that calendar. Connect it under Admin, Integrations.")
	}
	return f, conn, nil
}

// refusedWords turns Google's no into something a parent can act on. A
// connection made before the dashboard wrote anything may only read.
func refusedWords(err error) error {
	err = kit.When(err, outside.ErrRefused,
		"Google would not allow it. Connect Google Calendar again under Admin, Integrations, to let the dashboard write.")
	return kit.When(err, outside.ErrRevoked, "Google Calendar needs connecting again, under Admin, Integrations.")
}

// asGoogle is an event as Google is given it. An all-day event is days,
// the last one not included.
func asGoogle(in *wire.CalendarEventInput, loc *time.Location) (googleWrite, error) {
	out := googleWrite{Summary: in.Title}
	if in.End.Before(in.Start) {
		return out, kit.Invalid("It cannot end before it starts.")
	}
	if repeats(in) {
		out.Recurrence = []string{ruleOf(in)}
		out.Start.TimeZone, out.End.TimeZone = loc.String(), loc.String()
	}
	if in.IsAllDay {
		first := in.Start.In(loc).Format(time.DateOnly)
		after := in.End.In(loc).AddDate(0, 0, 1).Format(time.DateOnly)
		out.Start.Date, out.End.Date = &first, &after
		return out, nil
	}
	starts, ends := in.Start.Format(time.RFC3339), in.End.Format(time.RFC3339)
	out.Start.DateTime, out.End.DateTime = &starts, &ends
	return out, nil
}

// repeats is true when an event is asked to repeat. "never" is asked to
// stop, which an event that does not repeat already has.
func repeats(in *wire.CalendarEventInput) bool {
	return in.Repeats != "" && in.Repeats != repeatsNever
}

const repeatsNever = "never"

// ruleOf is the RRULE for a repeat and a count.
func ruleOf(in *wire.CalendarEventInput) string {
	rule := "RRULE:FREQ=" + strings.ToUpper(in.Repeats)
	if in.RepeatCount > 0 {
		rule += ";COUNT=" + strconv.Itoa(in.RepeatCount)
	}
	return rule
}

// repeatOf reads how an event repeats from the rules Google has for it:
// only a plain daily, weekly, monthly or yearly rule, with or without a
// count, is something the form can show. Anything else says nothing.
func repeatOf(recurrence []string) (every string, count int) {
	if len(recurrence) != 1 {
		return "", 0
	}
	rule, ok := strings.CutPrefix(recurrence[0], "RRULE:")
	if !ok {
		return "", 0
	}
	for part := range strings.SplitSeq(rule, ";") {
		key, value, _ := strings.Cut(part, "=")
		switch key {
		case "FREQ":
			every = map[string]string{"DAILY": "daily", "WEEKLY": "weekly", "MONTHLY": "monthly", "YEARLY": "yearly"}[value]
		case "COUNT":
			n, err := strconv.Atoi(value)
			if err != nil || n < 2 || n > 730 {
				return "", 0
			}
			count = n
		case "INTERVAL":
			if value != "1" {
				return "", 0
			}
		default:
			return "", 0
		}
	}
	if every == "" {
		return "", 0
	}
	return every, count
}

// seriesRepeat is how the repeating event an occurrence belongs to
// repeats, as Google has it now. Nothing when Google cannot be asked: the
// details are worth showing without it.
func (s *Service) seriesRepeat(ctx context.Context, e *event) (every string, count int) {
	f, err := getFeed(ctx, s.deps.DB, e.FeedID)
	if err != nil || f.AccountID == nil {
		return "", 0
	}
	grants, err := s.grants(ctx)
	if err != nil {
		return "", 0
	}
	conn, err := kit.ConnectAs(ctx, s.deps, Google, grants[*f.AccountID].PersonID)
	if err != nil {
		return "", 0
	}
	var series googleEvent
	if err := conn.JSON(ctx, outside.Call{URL: eventsAddress(&f) + "/" + url.PathEscape(e.SeriesRef)}, &series); err != nil {
		return "", 0
	}
	return repeatOf(series.Recurrence)
}

// keep saves what Google answered with and returns it as the wall shows it.
func (s *Service) keep(ctx context.Context, f *feed, got *googleEvent, local home.Local) (*eventOutput, error) {
	starts, ends, allDay, ok := span(got.Start, got.End, local.Loc)
	if got.ID == "" || !ok {
		return nil, fmt.Errorf("calendar: google answered with an event that cannot be read: %w", outside.ErrUnreachable)
	}
	kept := got.kept(f, starts, ends, allDay)
	if _, err := saveEvent(ctx, s.deps.DB, &kept, s.deps.Clock.Now()); err != nil {
		return nil, err
	}
	saved, err := s.getShownEventByRef(ctx, f.ID, got.ID)
	if err != nil {
		return nil, err
	}
	active, err := s.active(ctx)
	if err != nil {
		return nil, err
	}
	shownAs := shown(&saved, local, active)
	return &eventOutput{Body: toWireEvent(&shownAs)}, nil
}

func eventsAddress(f *feed) string {
	return google + "/calendars/" + url.PathEscape(f.Ref) + "/events"
}

type eventOutput struct {
	Body wire.CalendarEvent
}

type addEventInput struct {
	Body wire.CalendarEventInput
}

func (s *Service) addEvent(ctx context.Context, in *addEventInput) (*eventOutput, error) {
	if in.Body.FeedID == 0 {
		return nil, kit.Invalid("Say which calendar to add it to.")
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	f, conn, err := s.writer(ctx, in.Body.FeedID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	body, err := asGoogle(&in.Body, local.Loc)
	if err != nil {
		return nil, err
	}
	body.Location, body.Description = details(&in.Body, &event{})
	var got googleEvent
	if err := conn.JSON(ctx, outside.Call{Method: http.MethodPost, URL: eventsAddress(&f), Body: body}, &got); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, refusedWords(fmt.Errorf("calendar: add event: %w", err)))
	}
	if repeats(&in.Body) {
		return s.keepSeries(ctx, &f, &got)
	}
	out, err := s.keep(ctx, &f, &got, local)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// keepSeries reads a repeating event that was just made back from Google,
// which is what writes its occurrences out one by one, and answers with the
// first of them.
func (s *Service) keepSeries(ctx context.Context, f *feed, got *googleEvent) (*eventOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if got.ID == "" {
		return nil, kit.Fail(ctx, s.deps.Log,
			fmt.Errorf("calendar: google answered with an event that cannot be read: %w", outside.ErrUnreachable))
	}
	if err := kit.Sync(ctx, s.deps, Google, kit.CauseManual); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("calendar: read the new series: %w", err))
	}
	first, err := getFirstOfSeries(ctx, s.deps.DB, f.ID, got.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.When(err, store.ErrNotFound,
			"It was added in Google, and none of it falls in the two years the wall keeps."))
	}
	active, err := s.active(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	shownAs := shown(&first, local, active)
	return &eventOutput{Body: toWireEvent(&shownAs)}, nil
}

// editable returns a kept event that may be changed, its feed and the
// connection to change it through.
func (s *Service) editable(ctx context.Context, id int64) (event, feed, *outside.Conn, error) {
	e, err := s.getShownEvent(ctx, id)
	if err != nil {
		return e, feed{}, nil, err
	}
	f, conn, err := s.writer(ctx, e.FeedID)
	return e, f, conn, err
}

type eventDetailOutput struct {
	Body wire.CalendarEventDetail
}

func (s *Service) getEvent(ctx context.Context, in *kit.IDPath) (*eventDetailOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	e, err := s.getShownEvent(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// An event of a calendar the viewer was not shown is, to them, not there.
	if !sight.Can(true, feedThing(e.FeedID), feedsThing) {
		return nil, kit.Fail(ctx, s.deps.Log, store.ErrNotFound)
	}
	// The same event on other calendars the viewer sees is this one too.
	near, err := s.listShownEvents(ctx, e.StartsAt, e.EndsAt.Add(time.Millisecond))
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	active, err := s.active(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	mine := shown(&e, local, active)
	key := keyOf(&mine)
	var seen []home.Event
	keptBy := map[string]*event{}
	for i := range near {
		if !sight.Can(true, feedThing(near[i].FeedID), feedsThing) {
			continue
		}
		as := shown(&near[i], local, active)
		if near[i].ID == e.ID || keyOf(&as) == key {
			seen = append(seen, as)
			keptBy[as.ID] = &near[i]
		}
	}
	shownAs := mine
	chosen := &e
	if m := mergedHolding(mergeSame(seen), e.ID); m != nil {
		shownAs, chosen = *m, keptBy[m.ID]
	}
	who, err := s.seenBy(ctx, shownAs.Sources)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	out := wire.CalendarEventDetail{Event: toWireEvent(&shownAs), Guests: []wire.CalendarGuest{}, SeenBy: who}
	// How it repeats is held back with the rest of a masked or health event.
	if !shownAs.Masked && !shownAs.Health && chosen.SeriesRef != "" {
		out.Repeats, out.RepeatCount = s.seriesRepeat(ctx, chosen)
	}
	if !shownAs.Masked && !shownAs.Health {
		out.Location, out.Notes, out.Link = chosen.Location, chosen.Notes, chosen.Link
		for _, g := range chosen.Guests {
			out.Guests = append(out.Guests, wire.CalendarGuest{Name: g.Name, Response: g.Response})
		}
	}
	return &eventDetailOutput{Body: out}, nil
}

type setEventInput struct {
	ID     int64 `path:"id" minimum:"1" doc:"The id of the event."`
	Series bool  `query:"series" doc:"Change every occurrence of a repeating event, not just this one."`
	Body   wire.CalendarEventInput
}

// details are where an event is and its notes as Google is to be sent
// them: each only when it was given and is not what is kept already. One
// that was left out stays as Google has it.
func details(in *wire.CalendarEventInput, kept *event) (location, description *string) {
	if in.Location != nil && *in.Location != kept.Location {
		location = in.Location
	}
	if in.Notes != nil && *in.Notes != kept.Notes {
		description = in.Notes
	}
	return location, description
}

func (s *Service) setEvent(ctx context.Context, in *setEventInput) (*eventOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	e, f, conn, err := s.editable(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if in.Body.Repeats != "" && e.SeriesRef != "" && !in.Series {
		return nil, kit.Invalid("How an event repeats is changed for every occurrence, not one. Change the whole series.")
	}
	moving := in.Body.FeedID != 0 && in.Body.FeedID != e.FeedID
	if moving && e.SeriesRef != "" {
		return nil, kit.Invalid("A repeating event stays on its calendar.")
	}
	if in.Series {
		if e.SeriesRef == "" {
			return nil, kit.Invalid("That event does not repeat.")
		}
		return s.setSeries(ctx, &e, &f, conn, &in.Body, local)
	}
	body, err := asGoogle(&in.Body, local.Loc)
	if err != nil {
		return nil, err
	}
	body.Location, body.Description = details(&in.Body, &e)
	if moving {
		if f, conn, e.Ref, err = s.move(ctx, &e, &f, conn, &in.Body, &body); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	var got googleEvent
	call := outside.Call{Method: http.MethodPatch, URL: eventsAddress(&f) + "/" + url.PathEscape(e.Ref), Body: body}
	if err := conn.JSON(ctx, call, &got); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, refusedWords(fmt.Errorf("calendar: change event: %w", err)))
	}
	if repeats(&in.Body) {
		// It now repeats from here. Google writes it out as occurrences
		// named by when each starts, so the single event kept is let go.
		if _, err := deleteEvent(ctx, s.deps.DB, f.ID, e.Ref); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		return s.keepSeries(ctx, &f, &googleEvent{ID: e.Ref})
	}
	out, err := s.keep(ctx, &f, &got, local)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return out, nil
}

// move takes an event to another calendar and answers with that calendar,
// the connection to it and what the event is called there. Google moves
// it, guests and all, for an account that may write to both calendars,
// which is always so for two of one parent's and is so for another
// parent's that is shared with them. Only when Google will not is it added
// to the one and then removed from the other, without its guests. Should
// that removal fail it is on both, and the next read shows both.
func (s *Service) move(
	ctx context.Context, e *event, from *feed, conn *outside.Conn, in *wire.CalendarEventInput, body *googleWrite,
) (feed, *outside.Conn, string, error) {
	to, toConn, err := s.writer(ctx, in.FeedID)
	if err != nil {
		return to, nil, "", err
	}
	here := eventsAddress(from) + "/" + url.PathEscape(e.Ref)
	var got googleEvent
	call := outside.Call{Method: http.MethodPost, URL: here + "/move?destination=" + url.QueryEscape(to.Ref)}
	if err := conn.JSON(ctx, call, &got); err != nil {
		if *from.AccountID == *to.AccountID {
			return to, nil, "", refusedWords(fmt.Errorf("calendar: move event: %w", err))
		}
		// Only an event that is still where it was is added elsewhere: a
		// move that failed because it is gone, or that happened and was not
		// heard, must not make a second one.
		var still googleEvent
		if errStill := conn.JSON(ctx, outside.Call{URL: here}, &still); errStill != nil || still.Status == "cancelled" {
			return to, nil, "", refusedWords(fmt.Errorf("calendar: move event: %w", err))
		}
		whole := *body
		whole.Location, whole.Description = cmp.Or(in.Location, &e.Location), cmp.Or(in.Notes, &e.Notes)
		if err := toConn.JSON(ctx, outside.Call{Method: http.MethodPost, URL: eventsAddress(&to), Body: whole}, &got); err != nil {
			return to, nil, "", refusedWords(fmt.Errorf("calendar: move event: add it: %w", err))
		}
		if err := conn.JSON(ctx, outside.Call{Method: http.MethodDelete, URL: here}, nil); err != nil {
			return to, nil, "", refusedWords(fmt.Errorf("calendar: move event: remove it: %w", err))
		}
	}
	if got.ID == "" {
		return to, nil, "", fmt.Errorf("calendar: google answered a move with nothing: %w", outside.ErrUnreachable)
	}
	if _, err := deleteEvent(ctx, s.deps.DB, from.ID, e.Ref); err != nil {
		return to, nil, "", err
	}
	return to, toConn, got.ID, nil
}

// setSeries changes every occurrence of a repeating event, by changing the
// event they are occurrences of. What is asked for is said of one
// occurrence, so the series moves by as much as that one would: an hour
// later for it is an hour later for all. An occurrence that was changed on
// its own keeps what was changed.
//
// How far to move is worked out from the occurrence as Google has it now,
// not as it is kept, so asking twice moves it once. It is counted in whole
// days and minutes on the household's clock, so a move across a change of
// clocks keeps its time of day. The start and end are sent only when they
// move, and the series keeps the zone it repeats in.
func (s *Service) setSeries(
	ctx context.Context, e *event, f *feed, conn *outside.Conn, in *wire.CalendarEventInput, local home.Local,
) (*eventOutput, error) {
	if in.End.Before(in.Start) {
		return nil, kit.Invalid("It cannot end before it starts.")
	}
	address := eventsAddress(f) + "/"
	var series, one googleEvent
	if err := conn.JSON(ctx, outside.Call{URL: address + url.PathEscape(e.SeriesRef)}, &series); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, refusedWords(fmt.Errorf("calendar: read series: %w", err)))
	}
	if err := conn.JSON(ctx, outside.Call{URL: address + url.PathEscape(e.Ref)}, &one); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, refusedWords(fmt.Errorf("calendar: read occurrence: %w", err)))
	}
	first, _, _, okSeries := span(series.Start, series.End, local.Loc)
	was, wasEnd, wasAllDay, okOne := span(one.Start, one.End, local.Loc)
	if !okSeries || !okOne {
		return nil, kit.Fail(ctx, s.deps.Log,
			fmt.Errorf("calendar: google answered with a series that cannot be read: %w", outside.ErrUnreachable))
	}
	body := googleSeriesWrite{Summary: in.Title}
	body.Location, body.Description = details(in, e)
	if repeats(in) {
		body.Recurrence = &[]string{ruleOf(in)}
	} else if in.Repeats == repeatsNever {
		var none []string
		body.Recurrence = &none
	}

	day := func(t time.Time) dates.Date { return dates.In(t, local.Loc) }
	moved := in.IsAllDay != wasAllDay || !in.Start.Equal(was) || !in.End.Equal(wasEnd)
	if in.IsAllDay && wasAllDay {
		// An all-day event is kept to the midnight after its last day.
		moved = day(in.Start) != day(was) || day(in.End) != day(wasEnd).AddDays(-1)
	}
	if moved {
		from, asked, start := was.In(local.Loc), in.Start.In(local.Loc), first.In(local.Loc)
		days := day(asked).Sub(day(from))
		minutes := (asked.Hour()*60 + asked.Minute()) - (from.Hour()*60 + from.Minute())
		whole := *in
		whole.Start = time.Date(start.Year(), start.Month(), start.Day()+days, start.Hour(), start.Minute()+minutes, 0, 0, local.Loc)
		whole.End = whole.Start.Add(in.End.Sub(in.Start))
		if in.IsAllDay {
			whole.End = whole.Start.AddDate(0, 0, day(in.End).Sub(day(in.Start)))
		}
		when, err := asGoogle(&whole, local.Loc)
		if err != nil {
			return nil, err
		}
		zone := cmp.Or(series.Start.TimeZone, local.Loc.String())
		when.Start.TimeZone, when.End.TimeZone = zone, zone
		body.Start, body.End = &when.Start, &when.End
	}
	var changed googleEvent
	if err := conn.JSON(ctx, outside.Call{Method: http.MethodPatch, URL: address + url.PathEscape(e.SeriesRef), Body: body}, &changed); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, refusedWords(fmt.Errorf("calendar: change series: %w", err)))
	}
	if moved || in.Repeats != "" {
		// Google names an occurrence by when it starts, so each comes back
		// under a new name: the ones kept under the old are let go first.
		if _, err := deleteSeries(ctx, s.deps.DB, f.ID, e.SeriesRef); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	if in.Repeats == repeatsNever {
		// It no longer repeats: Google answered with the one event that is
		// left, which is the first of them.
		out, err := s.keep(ctx, f, &changed, local)
		if err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		return out, nil
	}
	return s.keepSeries(ctx, f, &googleEvent{ID: e.SeriesRef})
}

type removeEventInput struct {
	ID     int64 `path:"id" minimum:"1" doc:"The id of the event."`
	Series bool  `query:"series" doc:"Remove every occurrence of a repeating event, not just this one."`
}

func (s *Service) removeEvent(ctx context.Context, in *removeEventInput) (*struct{}, error) {
	e, f, conn, err := s.editable(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	ref := e.Ref
	if in.Series {
		if e.SeriesRef == "" {
			return nil, kit.Invalid("That event does not repeat.")
		}
		ref = e.SeriesRef
	}
	call := outside.Call{Method: http.MethodDelete, URL: eventsAddress(&f) + "/" + url.PathEscape(ref)}
	if err := conn.JSON(ctx, call, nil); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, refusedWords(fmt.Errorf("calendar: remove event: %w", err)))
	}
	if in.Series {
		_, err = deleteSeries(ctx, s.deps.DB, f.ID, e.SeriesRef)
	} else {
		_, err = deleteEvent(ctx, s.deps.DB, f.ID, e.Ref)
	}
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}
