package calendar

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/store"
)

// What a feed shows on the wall.
const (
	showsEverything = "everything"
	showsBusy       = "busy"
	showsHidden     = "hidden"
)

// feed is one calendar the wall can be fed from.
type feed struct {
	ID int64
	// Ref is the outside system's own id for it. Never sent to a screen.
	Ref string
	// AccountID is the connection it is read through; nil when that parent
	// has disconnected and nobody has taken it over yet.
	AccountID *int64
	Name      string
	// PersonID is whose it is on the wall; nil is everyone's.
	PersonID *int64
	// Shows is everything, busy or hidden.
	Shows    string
	CanWrite bool
	// IsHealth is set by a parent: every event goes out as "Appointment".
	IsHealth bool
	// PulledAt is when its events were last read; FilledAt when the whole
	// window last was.
	PulledAt, FilledAt *time.Time
	SortOrder          int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

const feedColumns = `id, outside_ref, account_id, name, person_id, shows, can_write, pulled_at, filled_at, sort_order,
	created_at, updated_at, is_health`

func scanFeed(row store.Row) (feed, error) {
	var f feed
	err := row.Scan(&f.ID, &f.Ref, &f.AccountID, &f.Name, &f.PersonID, &f.Shows, &f.CanWrite, &f.PulledAt, &f.FilledAt,
		&f.SortOrder, &f.CreatedAt, &f.UpdatedAt, &f.IsHealth)
	return f, err
}

// listFeeds returns every feed, in the order a parent sees them.
func listFeeds(ctx context.Context, q store.Querier) ([]feed, error) {
	return store.QueryAll(ctx, q, "list calendar feeds", scanFeed, `
		SELECT `+feedColumns+` FROM calendar_feeds
		ORDER BY sort_order, name, id`)
}

// createFeed adds a calendar an account can see. It starts hidden: nothing
// reaches the wall until a parent says so. ErrConflict when it is there.
func createFeed(ctx context.Context, q store.Querier, f *feed, at time.Time) (feed, error) {
	return store.QueryOne(ctx, q, "create calendar feed", scanFeed, `
		INSERT INTO calendar_feeds (outside_ref, account_id, name, person_id, shows, can_write, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
		RETURNING `+feedColumns, f.Ref, f.AccountID, f.Name, f.PersonID, showsHidden, f.CanWrite, at)
}

// updateFeedSeen records a feed as an account sees it now: its name,
// whether that account may write to it, and that it is read through it.
func updateFeedSeen(ctx context.Context, q store.Querier, id, accountID int64, name string, canWrite bool, at time.Time) (feed, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update calendar feed %d as seen", id), scanFeed, `
		UPDATE calendar_feeds SET account_id = $2, name = $3, can_write = $4, updated_at = $5
		WHERE id = $1
		RETURNING `+feedColumns, id, accountID, name, canWrite, at)
}

// updateFeed sets whose a feed is and what it shows. Its events are read
// whole on the next sync, since what is kept depends on what it shows.
func updateFeed(ctx context.Context, q store.Querier, id int64, personID *int64, shows string, isHealth *bool, at time.Time) (feed, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("update calendar feed %d", id), scanFeed, `
		UPDATE calendar_feeds SET person_id = $2, shows = $3, is_health = COALESCE($5, is_health),
		    pulled_at = NULL, filled_at = NULL, updated_at = $4
		WHERE id = $1
		RETURNING `+feedColumns, id, personID, shows, at, isHealth)
}

// markFeedPulled notes that a feed's events were read as of an instant, and
// read whole when filled is set.
func markFeedPulled(ctx context.Context, q store.Querier, id int64, asOf time.Time, filled bool) error {
	return store.ExecOne(ctx, q, fmt.Sprintf("mark calendar feed %d pulled", id), `
		UPDATE calendar_feeds
		SET pulled_at = $2, filled_at = CASE WHEN $3 THEN $2::timestamptz ELSE filled_at END, updated_at = $2
		WHERE id = $1`, id, asOf, filled)
}

// deleteFeedsGone removes the feeds read through an account that the
// account can no longer see, with their events.
func deleteFeedsGone(ctx context.Context, q store.Querier, accountID int64, refs []string) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("delete calendar feeds gone from account %d", accountID), `
		DELETE FROM calendar_feeds WHERE account_id = $1 AND outside_ref <> ALL($2::text[])`, accountID, refs)
}

// samplePrefix starts the outside ref of every calendar a seed writes.
const samplePrefix = "sample-"

// holdsSample says whether any calendar is one a seed wrote, read through no
// account. Real refs are the system's own ids, never this.
func (s *Service) holdsSample(ctx context.Context) (bool, error) {
	n, err := store.QueryOne(ctx, s.deps.DB, "count sample calendars", func(r store.Row) (int, error) {
		var n int
		err := r.Scan(&n)
		return n, err
	}, `SELECT count(*) FROM calendar_feeds WHERE account_id IS NULL AND outside_ref LIKE $1`, samplePrefix+"%")
	return n > 0, err
}

// deleteSampleFeeds removes the calendars a seed wrote, with their events.
func deleteSampleFeeds(ctx context.Context, q store.Querier) (int, error) {
	return store.ExecCount(ctx, q, "delete sample calendars", `
		DELETE FROM calendar_feeds WHERE account_id IS NULL AND outside_ref LIKE $1`, samplePrefix+"%")
}

// event is one event of a feed, repeats already written out one by one.
type event struct {
	ID     int64
	FeedID int64
	// Ref is the outside system's own id for it; Etag changes when it does.
	// SeriesRef is the repeating event it is an occurrence of, "" for one
	// that happens once.
	Ref, Etag, SeriesRef string
	Title                string
	StartsAt             time.Time
	EndsAt               time.Time
	AllDay               bool
	// Location, Notes and Link are where it is, what its calendar says
	// about it and its page there; Guests who is invited.
	Location, Notes, Link string
	Guests                []guest
	// PersonID, Shows, CanWrite and AccountID are its feed's, read with it
	// for the wall. Granted is whether that account allowed events to be
	// written, which only the service knows (grantEvents).
	PersonID  *int64
	Shows     string
	CanWrite  bool
	AccountID *int64
	Granted   bool
	FeedName  string
	IsHealth  bool
}

// guest is someone invited to an event, and what they answered: yes, no,
// maybe or waiting.
type guest struct {
	Name     string `json:"name"`
	Response string `json:"response"`
}

// shownEventColumns are an event with what its feed says about showing it.
const shownEventColumns = `e.id, e.feed_id, e.outside_ref, e.etag, e.series_ref, e.title, e.starts_at, e.ends_at, e.all_day,
	f.person_id, f.shows, f.can_write, f.account_id, e.location, e.notes, e.link, e.guests, f.name, f.is_health`

func scanShownEvent(row store.Row) (event, error) {
	var e event
	var guests []byte
	if err := row.Scan(&e.ID, &e.FeedID, &e.Ref, &e.Etag, &e.SeriesRef, &e.Title, &e.StartsAt, &e.EndsAt, &e.AllDay,
		&e.PersonID, &e.Shows, &e.CanWrite, &e.AccountID, &e.Location, &e.Notes, &e.Link, &guests, &e.FeedName, &e.IsHealth); err != nil {
		return e, err
	}
	if json.Unmarshal(guests, &e.Guests) != nil {
		e.Guests = nil
	}
	return e, nil
}

// listShownEvents returns the events of feeds that are on the wall that
// touch a stretch of time, earliest first.
func listShownEvents(ctx context.Context, q store.Querier, from, to time.Time) ([]event, error) {
	return store.QueryAll(ctx, q, "list calendar events", scanShownEvent, `
		SELECT `+shownEventColumns+`
		FROM calendar_events e JOIN calendar_feeds f ON f.id = e.feed_id
		WHERE f.shows <> 'hidden' AND e.starts_at < $2 AND (e.ends_at > $1 OR e.starts_at >= $1)
		ORDER BY e.starts_at, e.id`, from, to)
}

// getShownEvent returns one event of a feed that is on the wall.
func getShownEvent(ctx context.Context, q store.Querier, id int64) (event, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get calendar event %d", id), scanShownEvent, `
		SELECT `+shownEventColumns+`
		FROM calendar_events e JOIN calendar_feeds f ON f.id = e.feed_id
		WHERE e.id = $1 AND f.shows <> 'hidden'`, id)
}

// getShownEventByRef returns the event of a feed that the outside system
// knows by ref.
func getShownEventByRef(ctx context.Context, q store.Querier, feedID int64, ref string) (event, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get an event of calendar feed %d", feedID), scanShownEvent, `
		SELECT `+shownEventColumns+`
		FROM calendar_events e JOIN calendar_feeds f ON f.id = e.feed_id
		WHERE e.feed_id = $1 AND e.outside_ref = $2`, feedID, ref)
}

// feedCount is how many events of one feed are kept.
type feedCount struct {
	FeedID int64
	Events int
}

// countEvents returns how many events each feed has kept, by feed.
func countEvents(ctx context.Context, q store.Querier) (map[int64]int, error) {
	counts, err := store.QueryAll(ctx, q, "count calendar events", func(row store.Row) (feedCount, error) {
		var c feedCount
		err := row.Scan(&c.FeedID, &c.Events)
		return c, err
	}, `SELECT feed_id, count(id) FROM calendar_events GROUP BY feed_id`)
	out := make(map[int64]int, len(counts))
	for _, c := range counts {
		out[c.FeedID] = c.Events
	}
	return out, err
}

// listFeedEvents returns the events of one feed that end after a moment,
// earliest first, up to limit.
func listFeedEvents(ctx context.Context, q store.Querier, feedID int64, from time.Time, limit int) ([]event, error) {
	return store.QueryAll(ctx, q, fmt.Sprintf("list events of calendar feed %d", feedID), scanShownEvent, `
		SELECT `+shownEventColumns+`
		FROM calendar_events e JOIN calendar_feeds f ON f.id = e.feed_id
		WHERE e.feed_id = $1 AND e.ends_at >= $2
		ORDER BY e.starts_at, e.id LIMIT $3`, feedID, from, limit)
}

// keptTitle is the title an event of a feed is kept under.
type keptTitle struct {
	Ref, Title string
}

// listEventTitles returns the title of every kept event of a feed, by the
// outside system's id for it.
func listEventTitles(ctx context.Context, q store.Querier, feedID int64) (map[string]string, error) {
	kept, err := store.QueryAll(ctx, q, fmt.Sprintf("list event titles of calendar feed %d", feedID),
		func(row store.Row) (keptTitle, error) {
			var k keptTitle
			err := row.Scan(&k.Ref, &k.Title)
			return k, err
		}, `SELECT outside_ref, title FROM calendar_events WHERE feed_id = $1`, feedID)
	out := make(map[string]string, len(kept))
	for _, k := range kept {
		out[k.Ref] = k.Title
	}
	return out, err
}

// getFirstOfSeries returns the earliest kept occurrence of a repeating
// event of a feed.
func getFirstOfSeries(ctx context.Context, q store.Querier, feedID int64, seriesRef string) (event, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get the first of a series of calendar feed %d", feedID), scanShownEvent, `
		SELECT `+shownEventColumns+`
		FROM calendar_events e JOIN calendar_feeds f ON f.id = e.feed_id
		WHERE e.feed_id = $1 AND e.series_ref = $2
		ORDER BY e.starts_at, e.id LIMIT 1`, feedID, seriesRef)
}

// deleteSeries removes every kept occurrence of a repeating event of a
// feed, and says how many.
func deleteSeries(ctx context.Context, q store.Querier, feedID int64, seriesRef string) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("delete a series of calendar feed %d", feedID),
		`DELETE FROM calendar_events WHERE feed_id = $1 AND series_ref = $2`, feedID, seriesRef)
}

// getFeed returns one feed.
func getFeed(ctx context.Context, q store.Querier, id int64) (feed, error) {
	return store.QueryOne(ctx, q, fmt.Sprintf("get calendar feed %d", id), scanFeed,
		`SELECT `+feedColumns+` FROM calendar_feeds WHERE id = $1`, id)
}

// saveEvent writes an event of a feed, and says whether that changed
// anything: one that is already kept just so is left alone, so a sync can
// count what was new.
func saveEvent(ctx context.Context, q store.Querier, e *event, at time.Time) (bool, error) {
	guests, err := json.Marshal(append([]guest{}, e.Guests...))
	if err != nil {
		return false, fmt.Errorf("calendar: save event: %w", err)
	}
	n, err := store.ExecCount(ctx, q, "save calendar event", `
		INSERT INTO calendar_events
			(feed_id, outside_ref, etag, title, starts_at, ends_at, all_day, created_at, updated_at, series_ref,
			 location, notes, link, guests)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (feed_id, outside_ref) DO UPDATE
		SET etag = EXCLUDED.etag, title = EXCLUDED.title, starts_at = EXCLUDED.starts_at, ends_at = EXCLUDED.ends_at,
		    all_day = EXCLUDED.all_day, updated_at = EXCLUDED.updated_at, series_ref = EXCLUDED.series_ref,
		    location = EXCLUDED.location, notes = EXCLUDED.notes, link = EXCLUDED.link, guests = EXCLUDED.guests
		WHERE (calendar_events.etag, calendar_events.title, calendar_events.starts_at, calendar_events.ends_at,
		       calendar_events.all_day, calendar_events.series_ref, calendar_events.location, calendar_events.notes,
		       calendar_events.link, calendar_events.guests)
		      IS DISTINCT FROM (EXCLUDED.etag, EXCLUDED.title, EXCLUDED.starts_at, EXCLUDED.ends_at, EXCLUDED.all_day,
		                        EXCLUDED.series_ref, EXCLUDED.location, EXCLUDED.notes, EXCLUDED.link, EXCLUDED.guests)`,
		e.FeedID, e.Ref, e.Etag, e.Title, e.StartsAt, e.EndsAt, e.AllDay, at, e.SeriesRef,
		e.Location, e.Notes, e.Link, guests)
	return n > 0, err
}

// deleteEvent removes one event of a feed, and says whether it was there.
func deleteEvent(ctx context.Context, q store.Querier, feedID int64, ref string) (bool, error) {
	n, err := store.ExecCount(ctx, q, fmt.Sprintf("delete an event of calendar feed %d", feedID),
		`DELETE FROM calendar_events WHERE feed_id = $1 AND outside_ref = $2`, feedID, ref)
	return n > 0, err
}

// deleteEventsExcept removes the events of a feed that a whole read did not
// bring, and says how many. With no refs it empties the feed.
func deleteEventsExcept(ctx context.Context, q store.Querier, feedID int64, refs []string) (int, error) {
	return store.ExecCount(ctx, q, fmt.Sprintf("delete events gone from calendar feed %d", feedID), `
		DELETE FROM calendar_events WHERE feed_id = $1 AND outside_ref <> ALL($2::text[])`, feedID, refs)
}

// leaveUp is a time-to-leave alert that was raised: its notice's subject
// and the hash of what it said and to whom.
type leaveUp struct {
	Subject  string
	SaidHash string
}

const leaveUpColumns = `subject, said_hash`

func scanLeaveUp(row store.Row) (leaveUp, error) {
	var l leaveUp
	err := row.Scan(&l.Subject, &l.SaidHash)
	return l, err
}

// claimLeave records that an alert is raised, and says whether this call
// recorded it: false when it was already, so only one caller raises it.
func claimLeave(ctx context.Context, q store.Querier, subject, saidHash string, startsAt, at time.Time) (bool, error) {
	n, err := store.ExecCount(ctx, q, "claim a calendar leave alert", `
		INSERT INTO calendar_leave_alerts (subject, said_hash, starts_at, raised_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (subject) DO NOTHING`, subject, saidHash, startsAt, at)
	return n > 0, err
}

// listLiveLeaves returns the alerts raised for events that have not started.
func listLiveLeaves(ctx context.Context, q store.Querier, now time.Time) ([]leaveUp, error) {
	return store.QueryAll(ctx, q, "list calendar leave alerts", scanLeaveUp, `
		SELECT `+leaveUpColumns+` FROM calendar_leave_alerts
		WHERE starts_at > $1
		ORDER BY starts_at, subject`, now)
}

// resayLeave records what an alert now says, and says whether this call
// recorded it: false when another already changed it from what was read.
func resayLeave(ctx context.Context, q store.Querier, subject, was, now string) (bool, error) {
	n, err := store.ExecCount(ctx, q, "change what a calendar leave alert says", `
		UPDATE calendar_leave_alerts SET said_hash = $3
		WHERE subject = $1 AND said_hash = $2`, subject, was, now)
	return n > 0, err
}

// deleteLeave forgets one alert. One already forgotten is not an error.
func deleteLeave(ctx context.Context, q store.Querier, subject string) error {
	return store.Exec(ctx, q, "delete a calendar leave alert",
		`DELETE FROM calendar_leave_alerts WHERE subject = $1`, subject)
}

// forgetLeaves forgets the alerts of events that started before a moment.
func forgetLeaves(ctx context.Context, q store.Querier, before time.Time) error {
	return store.Exec(ctx, q, "forget calendar leave alerts",
		`DELETE FROM calendar_leave_alerts WHERE starts_at < $1`, before)
}
