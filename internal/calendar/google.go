package calendar

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// Google is the key of the Google Calendar integration. Its client id and
// secret are the environment's INTEGRATION_GOOGLE_CALENDAR_CLIENT_ID and
// INTEGRATION_GOOGLE_CALENDAR_CLIENT_SECRET.
const Google = "google_calendar"

// google is where Google Calendar answers.
const google = "https://www.googleapis.com/calendar/v3"

// What is asked of a parent: to read which calendars they have, and to read
// and write the events on them. Never to make, remove or share a calendar.
// A parent who connected when less was asked is told to connect again.
const (
	scopeCalendars = "https://www.googleapis.com/auth/calendar.calendarlist.readonly"
	scopeEvents    = "https://www.googleapis.com/auth/calendar.events"
	// scopeAll is the broader grant a household may have given elsewhere and
	// Google returns with include_granted_scopes. It allows event writes too.
	scopeAll = "https://www.googleapis.com/auth/calendar"
)

const (
	// daysBack and daysAhead are the window that is kept. A repeating event
	// has no end, so "all of it" has to stop somewhere ahead.
	daysBack  = 365
	daysAhead = 730
	// refillEvery is how often a feed is read whole, which is what rolls the
	// window forward and mends anything a read of changes missed.
	refillEvery = 6 * time.Hour
	// overlap is how far before the last read a read of changes reaches, so
	// a change made while that read ran is not lost.
	overlap = 5 * time.Minute
	// maxPages bounds one read of one calendar.
	maxPages = 40
)

// The made-up client id and secret the stand-in Google Calendar
// (internal/mock/google, MOCK_GOOGLE_URL) accepts. The server uses them in
// place of the real ones whenever it is rerouted to the stand-in.
const (
	StandInClientID     = "mock-google-id"
	StandInClientSecret = "mock-google-secret" //nolint:gosec // G101: made up, and the only one the stand-in takes
)

// syncEvery is how often the calendars are read while nobody is looking.
const syncEvery = 15 * time.Minute

// StandIn is how the platform reroutes Google Calendar to its stand-in.
// Calendar is the one part of googleapis.com the stand-in has, so the rest of
// it is left alone, and its path is kept.
var StandIn = home.StandIn{
	Key: Google, Name: "Google Calendar", Made: "data", Variable: "MOCK_GOOGLE_URL",
	Secrets: map[string]string{"CLIENT_ID": StandInClientID, "CLIENT_SECRET": StandInClientSecret},
	Routes: []home.StandInRoute{
		{From: "https://accounts.google.com"},
		{From: "https://oauth2.googleapis.com"},
		{From: "https://www.googleapis.com/calendar", Path: "/calendar"},
	},
	Browser: []string{"https://accounts.google.com"},
}

// Integrations declares Google Calendar. The platform makes the job, the
// "Sync now" button, the log and the failure notice from it, and runs
// the work once as each parent who has connected.
func (s *Service) Integrations() []home.Integration {
	return []home.Integration{{
		Key:     Google,
		Name:    "Google Calendar",
		Detail:  "Each parent's calendars, read and written.",
		Secrets: []home.Secret{{Name: "CLIENT_ID", Label: "Client ID"}, {Name: "CLIENT_SECRET", Label: "Client secret"}},
		StandIn: &StandIn,
		//nolint:gosec // G101: these are Google's public addresses, not a credential
		OAuth: &outside.OAuth{
			AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
			Scopes:   []string{scopeCalendars, scopeEvents},
			// Google takes only an https redirect address, localhost aside.
			NeedsHTTPS: true,
			// Google gives a lasting permission only when asked for offline
			// access, and only reliably when it asks the person again.
			Params: map[string]string{"access_type": "offline", "prompt": "consent", "include_granted_scopes": "true"},
		},
		Check:  s.check,
		Sample: s.holdsSample,
		Holds:  &home.Holdings{Label: "Calendars", List: s.holds, Open: s.heldEvents},
		Sync:   &home.Sync{Every: syncEvery, WatchedEvery: time.Minute, Run: s.pull},
	}}
}

// holds lists the calendars that were found, the ones on the wall first,
// with how many events of each are kept.
func (s *Service) holds(ctx context.Context) ([]home.Held, error) {
	feeds, err := listFeeds(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("calendar: holds: %w", err)
	}
	counts, err := countEvents(ctx, s.deps.DB)
	if err != nil {
		return nil, fmt.Errorf("calendar: holds: %w", err)
	}
	out := make([]home.Held, 0, len(feeds))
	for _, wanted := range []bool{true, false} {
		for i := range feeds {
			f := &feeds[i]
			if (f.Shows != showsHidden) != wanted {
				continue
			}
			held := home.Held{ID: strconv.FormatInt(f.ID, 10), Name: f.Name, Detail: "Hidden", SyncedAt: f.PulledAt}
			if wanted {
				held.Detail = dates.Count(counts[f.ID], "event", "events")
			}
			out = append(out, held)
		}
	}
	return out, nil
}

// heldEventsMost is the most events of one calendar Admin is shown.
const heldEventsMost = 200

// heldEvents lists what is kept of one calendar from today on, as the
// wall would show it: a calendar that shows only its times keeps its words
// here too.
func (s *Service) heldEvents(ctx context.Context, id string) ([]home.Held, error) {
	feedID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, store.ErrNotFound
	}
	if _, err := getFeed(ctx, s.deps.DB, feedID); err != nil {
		return nil, fmt.Errorf("calendar: held events: %w", err)
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, fmt.Errorf("calendar: held events: %w", err)
	}
	kept, err := listFeedEvents(ctx, s.deps.DB, feedID, local.Today.Start(local.Loc), heldEventsMost)
	if err != nil {
		return nil, fmt.Errorf("calendar: held events: %w", err)
	}
	active, err := s.active(ctx)
	if err != nil {
		return nil, fmt.Errorf("calendar: held events: %w", err)
	}
	out := make([]home.Held, 0, len(kept))
	for i := range kept {
		e := shown(&kept[i], local, active)
		day := e.DayLabel
		if e.Start.Year() != local.Today.Year {
			// Next year's are told from this year's.
			day += " " + strconv.Itoa(e.Start.Year())
		}
		out = append(out, home.Held{ID: e.ID, Name: e.Title, Detail: day + ", " + e.TimeLabel})
	}
	return out, nil
}

// check asks Google for one calendar of the person's: the cheapest call
// that proves their permission still stands.
func (s *Service) check(ctx context.Context, conn *outside.Conn) error {
	if err := conn.JSON(ctx, outside.Call{URL: google + "/users/me/calendarList?maxResults=1"}, nil); err != nil {
		return fmt.Errorf("calendar: check google: %w", err)
	}
	return nil
}

// googleCalendars is one page of the calendars a person can see.
type googleCalendars struct {
	NextPageToken string `json:"nextPageToken"`
	Items         []struct {
		ID              string `json:"id"`
		Summary         string `json:"summary"`
		SummaryOverride string `json:"summaryOverride"`
		AccessRole      string `json:"accessRole"`
		Primary         bool   `json:"primary"`
		Deleted         bool   `json:"deleted"`
	} `json:"items"`
}

// googleWhen is the start or the end of an event: a day for an all-day
// event, an instant otherwise.
type googleWhen struct {
	Date     string `json:"date,omitempty"`
	DateTime string `json:"dateTime,omitempty"`
	// TimeZone is the zone a repeating event repeats in.
	TimeZone string `json:"timeZone,omitempty"`
}

// googleSeriesWrite is a change to a repeating event as a whole. Its start
// and end are sent only when they are meant to move.
type googleSeriesWrite struct {
	Summary     string         `json:"summary"`
	Start       *googleWhenOut `json:"start,omitempty"`
	End         *googleWhenOut `json:"end,omitempty"`
	Location    *string        `json:"location,omitempty"`
	Description *string        `json:"description,omitempty"`
	// Recurrence is sent only to change how it repeats: the rule, or a
	// pointer to nothing, which is sent as null, to stop it repeating.
	Recurrence *[]string `json:"recurrence,omitempty"`
}

// googleWrite is an event as Google is given it. A change is merged into
// what Google has, so the half of each end that is not meant is sent as
// null: an event with times that becomes all-day must lose its times.
type googleWrite struct {
	Summary string        `json:"summary"`
	Start   googleWhenOut `json:"start"`
	End     googleWhenOut `json:"end"`
	// Recurrence makes it repeat: one RRULE.
	Recurrence []string `json:"recurrence,omitempty"`
	// Location and Description are sent only when they are meant to
	// change: what is kept of a long description is its beginning, and
	// sending that back would cut Google's short.
	Location    *string `json:"location,omitempty"`
	Description *string `json:"description,omitempty"`
}

// googleWhenOut is a start or an end as it is written: a day or an instant,
// and null for the other.
type googleWhenOut struct {
	Date     *string `json:"date"`
	DateTime *string `json:"dateTime"`
	// TimeZone is where the household lives. Google needs it to know when
	// a repeating event repeats.
	TimeZone string `json:"timeZone,omitempty"`
}

// googleEvents is one page of a calendar's events.
type googleEvents struct {
	NextPageToken string        `json:"nextPageToken"`
	Items         []googleEvent `json:"items"`
}

// googleEvent is one event as Google gives it, and as it is given one.
type googleEvent struct {
	ID     string `json:"id,omitempty"`
	Status string `json:"status,omitempty"`
	Etag   string `json:"etag,omitempty"`
	// RecurringEventID is the repeating event this is one occurrence of.
	RecurringEventID string `json:"recurringEventId,omitempty"`
	// Recurrence is the rules of a repeating event itself: RRULE lines, and
	// others such as EXDATE.
	Recurrence  []string   `json:"recurrence,omitempty"`
	Summary     string     `json:"summary"`
	Start       googleWhen `json:"start"`
	End         googleWhen `json:"end"`
	Location    string     `json:"location,omitempty"`
	Description string     `json:"description,omitempty"`
	HTMLLink    string     `json:"htmlLink,omitempty"`
	Attendees   []struct {
		DisplayName    string `json:"displayName"`
		Email          string `json:"email"`
		ResponseStatus string `json:"responseStatus"`
		// Resource is true for a room or a thing, not a person.
		Resource bool `json:"resource"`
	} `json:"attendees,omitempty"`
}

// maxGuests is how many of an event's guests are kept.
const maxGuests = 50

// kept is an event of a feed as Google has it, as it is kept.
func (g *googleEvent) kept(f *feed, starts, ends time.Time, allDay bool) event {
	e := event{
		FeedID: f.ID, Ref: g.ID, Etag: outside.Clip(g.Etag, 200), Title: outside.Clip(g.Summary, 300),
		SeriesRef: g.RecurringEventID, StartsAt: starts, EndsAt: ends, AllDay: allDay,
		Location: outside.Clip(g.Location, 500), Notes: outside.Clip(plain(g.Description), 4000),
	}
	if len(g.HTMLLink) <= 600 {
		e.Link = g.HTMLLink
	}
	answers := map[string]string{"accepted": "yes", "declined": "no", "tentative": "maybe"}
	for _, a := range g.Attendees {
		// Someone Google has no name for is known by the front of their
		// address; the address itself is not kept.
		mailbox, _, _ := strings.Cut(a.Email, "@")
		name := cmp.Or(a.DisplayName, mailbox)
		if a.Resource || name == "" || len(e.Guests) == maxGuests {
			continue
		}
		e.Guests = append(e.Guests, guest{Name: outside.Clip(name, 120), Response: cmp.Or(answers[a.ResponseStatus], "waiting")})
	}
	return e
}

// pull makes the module's tables match what one parent's Google account
// has: first the calendars it can see, then the events of each one that is
// on the wall.
func (s *Service) pull(ctx context.Context, conn *outside.Conn) (home.SyncReport, error) {
	var report home.SyncReport
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return report, fmt.Errorf("calendar: pull: %w", err)
	}
	// What a seed wrote is not this account's: it goes before the first real
	// calendar comes in, so sample and real never mix.
	if _, err := deleteSampleFeeds(ctx, s.deps.DB); err != nil {
		return report, fmt.Errorf("calendar: pull: %w", err)
	}
	mine, err := s.pullFeeds(ctx, conn, &report)
	if err != nil {
		return report, fmt.Errorf("calendar: pull calendars: %w", err)
	}
	shown := 0
	for i := range mine {
		if mine[i].Shows == showsHidden {
			continue
		}
		shown++
		if err := s.pullEvents(ctx, conn, &mine[i], local, &report); err != nil {
			return report, fmt.Errorf("calendar: pull events: %w", err)
		}
	}
	report.Summary = fmt.Sprintf("%d of the %d calendars read through this account are on the wall.", shown, len(mine))
	return report, nil
}

// pullFeeds reads the calendars the account can see and returns the feeds
// that are read through it. A calendar nobody had is added, hidden. One
// that another parent's connection already reads is left to it: a shared
// calendar is one feed. One whose reader has disconnected is taken over,
// keeping whose it is and what it shows.
func (s *Service) pullFeeds(ctx context.Context, conn *outside.Conn, report *home.SyncReport) ([]feed, error) {
	type seen struct {
		name     string
		canWrite bool
		primary  bool
	}
	listed := map[string]seen{}
	refs := []string{}
	token := ""
	for range maxPages {
		q := url.Values{"maxResults": {"250"}}
		if token != "" {
			q.Set("pageToken", token)
		}
		var page googleCalendars
		if err := conn.JSON(ctx, outside.Call{URL: google + "/users/me/calendarList?" + q.Encode()}, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			if item.ID == "" || item.Deleted {
				continue
			}
			name := item.SummaryOverride
			if name == "" {
				name = item.Summary
			}
			if name == "" {
				name = "Calendar"
			}
			listed[item.ID] = seen{
				name: outside.Clip(name, 200), canWrite: item.AccessRole == "owner" || item.AccessRole == "writer", primary: item.Primary,
			}
			refs = append(refs, item.ID)
			if item.Primary {
				// A person's own calendar is named by their address.
				report.Account = outside.Clip(item.ID, 200)
			}
		}
		if token = page.NextPageToken; token == "" {
			break
		}
	}

	var mine []feed
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		mine = nil
		now := s.deps.Clock.Now()
		kept, err := listFeeds(ctx, tx)
		if err != nil {
			return err
		}
		have := map[string]*feed{}
		for i := range kept {
			have[kept[i].Ref] = &kept[i]
		}
		for _, ref := range refs {
			got := listed[ref]
			was, ok := have[ref]
			switch {
			case !ok:
				added := feed{Ref: ref, AccountID: &conn.AccountID, Name: got.name, CanWrite: got.canWrite}
				if got.primary {
					// A person's own calendar starts as theirs.
					added.PersonID = &conn.PersonID
				}
				made, err := createFeed(ctx, tx, &added, now)
				if err != nil {
					return err
				}
				mine = append(mine, made)
				report.Changed++
				report.Changes = append(report.Changes, home.Added("calendar", made.Name, ""))
			case was.AccountID != nil && *was.AccountID != conn.AccountID:
				// Another parent's connection reads it.
			case was.AccountID == nil || was.Name != got.name || was.CanWrite != got.canWrite:
				updated, err := updateFeedSeen(ctx, tx, was.ID, conn.AccountID, got.name, got.canWrite, now)
				if err != nil {
					return err
				}
				mine = append(mine, updated)
				report.Changed++
				report.Changes = append(report.Changes, home.Altered("calendar", updated.Name, ""))
			default:
				mine = append(mine, *was)
			}
		}
		for i := range kept {
			if kept[i].AccountID != nil && *kept[i].AccountID == conn.AccountID && !slices.Contains(refs, kept[i].Ref) {
				report.Changes = append(report.Changes, home.Removed("calendar", kept[i].Name, ""))
			}
		}
		gone, err := deleteFeedsGone(ctx, tx, conn.AccountID, refs)
		report.Changed += gone
		return err
	})
	report.Fetched += len(refs)
	return mine, err
}

// pullEvents reads one feed's events. Every so often, and the first time,
// it reads the whole window and drops what was not in it. In between it
// reads only what changed since the last read, which is what makes reading
// every minute cheap.
func (s *Service) pullEvents(ctx context.Context, conn *outside.Conn, f *feed, local home.Local, report *home.SyncReport) error {
	asOf := s.deps.Clock.Now()
	whole := f.FilledAt == nil || f.PulledAt == nil || asOf.Sub(*f.FilledAt) >= refillEvery
	q := url.Values{
		"singleEvents": {"true"},
		"maxResults":   {"2500"},
		"timeMin":      {local.Today.AddDays(-daysBack).Start(local.Loc).Format(time.RFC3339)},
		"timeMax":      {local.Today.AddDays(daysAhead).Start(local.Loc).Format(time.RFC3339)},
	}
	if !whole {
		// Google includes what was deleted since then, with the status "cancelled".
		q.Set("updatedMin", f.PulledAt.Add(-overlap).UTC().Format(time.RFC3339))
		q.Set("showDeleted", "true")
	}
	address := google + "/calendars/" + url.PathEscape(f.Ref) + "/events?"

	var (
		keep  []event
		drop  []string
		token string
	)
	for range maxPages {
		if token != "" {
			q.Set("pageToken", token)
		}
		var page googleEvents
		if err := conn.JSON(ctx, outside.Call{URL: address + q.Encode()}, &page); err != nil {
			return err
		}
		report.Fetched += len(page.Items)
		for i := range page.Items {
			item := &page.Items[i]
			if item.ID == "" {
				continue
			}
			starts, ends, allDay, ok := span(item.Start, item.End, local.Loc)
			if item.Status == "cancelled" || !ok {
				drop = append(drop, item.ID)
				continue
			}
			keep = append(keep, item.kept(f, starts, ends, allDay))
		}
		if token = page.NextPageToken; token == "" {
			break
		}
	}

	// What changed is named in the log as the wall would name it: a
	// calendar that shows only its times keeps its words there too.
	named := func(title string) string {
		switch {
		case f.IsHealth:
			return "Appointment"
		case f.Shows == showsBusy:
			return "Busy"
		case title == "":
			return "No title"
		}
		return title
	}
	var changes []home.Change
	changed := 0
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		changes, changed = nil, 0
		before, err := listEventTitles(ctx, tx, f.ID)
		if err != nil {
			return err
		}
		refs := make([]string, 0, len(keep))
		for i := range keep {
			refs = append(refs, keep[i].Ref)
			saved, err := saveEvent(ctx, tx, &keep[i], asOf)
			if err != nil {
				return err
			}
			if !saved {
				continue
			}
			changed++
			if _, was := before[keep[i].Ref]; was {
				changes = append(changes, home.Altered("event", named(keep[i].Title), f.Name))
			} else {
				changes = append(changes, home.Added("event", named(keep[i].Title), f.Name))
			}
		}
		if whole {
			for ref, title := range before {
				if !slices.Contains(refs, ref) {
					changes = append(changes, home.Removed("event", named(title), f.Name))
				}
			}
			gone, err := deleteEventsExcept(ctx, tx, f.ID, refs)
			if err != nil {
				return err
			}
			changed += gone
		}
		for _, ref := range drop {
			gone, err := deleteEvent(ctx, tx, f.ID, ref)
			if err != nil {
				return err
			}
			if gone {
				changed++
				changes = append(changes, home.Removed("event", named(before[ref]), f.Name))
			}
		}
		return markFeedPulled(ctx, tx, f.ID, asOf, whole)
	})
	report.Changed += changed
	report.Changes = append(report.Changes, changes...)
	return err
}

// span reads when an event is. An all-day event is given as days, the last
// one not included, and runs from midnight to midnight where the household
// lives.
func span(start, end googleWhen, loc *time.Location) (starts, ends time.Time, allDay, ok bool) {
	if start.Date != "" {
		from, err := time.ParseInLocation(time.DateOnly, start.Date, loc)
		if err != nil {
			return starts, ends, false, false
		}
		to, err := time.ParseInLocation(time.DateOnly, end.Date, loc)
		if err != nil || !to.After(from) {
			to = from.AddDate(0, 0, 1)
		}
		return from, to, true, true
	}
	from, err := time.Parse(time.RFC3339, start.DateTime)
	if err != nil {
		return starts, ends, false, false
	}
	to, err := time.Parse(time.RFC3339, end.DateTime)
	if err != nil || to.Before(from) {
		to = from
	}
	return from, to, false, true
}
