package contacts

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Keeping in touch: how often the parents mean to call or see a contact
// and the calls and visits they log. It follows the private part's rule
// (seesDetails): a parent signed in as a person is sent it, only by
// GET /contacts/{id} and the answers of their own writes, and nobody else.
// It is never on the list, a log line's values, an event, a notice or
// anything read aloud, and being late raises no notice.

const (
	// touchWeeks is how many weeks of marks a contact carries.
	touchWeeks = 26
	// touchLogCap is how many calls and visits go on the wire, newest first.
	touchLogCap = 50
	// touchYearsBack is how far back a call or visit may be logged.
	touchYearsBack = 5
)

// touchRoutes are the endpoints that log and take back a call or a visit.
func (s *Service) touchRoutes(api huma.API) {
	huma.Register(api, kit.Op("add-people-contact-touch", http.MethodPost, "/contacts/{id}/touches",
		"Log a call or a visit", "People", auth.CapParent, kit.Status(http.StatusCreated),
		kit.Describe("A parent signed in as a person only; a service token is refused (403). day is today when "+
			"left out; 422 for a day in the future or more than five years back."),
		kit.Tells(eventChanged, ID)), s.addTouch)
	huma.Register(api, kit.Op("remove-people-contact-touch", http.MethodDelete, "/contacts/{id}/touches/{touchId}",
		"Take back a call or a visit", "People", auth.CapParent,
		kit.Describe("A parent signed in as a person only; a service token is refused (403). 404 for a call or a "+
			"visit that is not this contact's."),
		kit.Tells(eventChanged, ID)), s.removeTouch)
}

type touchEntryRow struct {
	id   int64
	kind string
	day  dates.Date
	by   *int64
}

func scanTouchEntry(row store.Row) (touchEntryRow, error) {
	var e touchEntryRow
	err := row.Scan(&e.id, &e.kind, &e.day, &e.by)
	return e, err
}

type touchLastRow struct {
	everyWeeks        *int
	lastCall, lastSaw *string
}

func scanTouchLast(row store.Row) (touchLastRow, error) {
	var t touchLastRow
	err := row.Scan(&t.everyWeeks, &t.lastCall, &t.lastSaw)
	return t, err
}

func scanDay(row store.Row) (dates.Date, error) { return store.Value[dates.Date](row) }

// getTouch is a contact's touch part as of today. Only a read for a parent
// calls it.
func getTouch(ctx context.Context, q store.Querier, id int64, today dates.Date) (*wire.PeopleTouch, error) {
	last, err := store.QueryOne(ctx, q, "get a contact's rhythm", scanTouchLast, `
		SELECT c.every_weeks,
			to_char(max(t.day) FILTER (WHERE t.kind = 'call'), 'YYYY-MM-DD'),
			to_char(max(t.day) FILTER (WHERE t.kind = 'visit'), 'YYYY-MM-DD')
		FROM contacts c LEFT JOIN contact_touches t ON t.contact_id = c.id
		WHERE c.id = $1
		GROUP BY c.id`, id)
	if err != nil {
		return nil, err
	}
	entries, err := store.QueryAll(ctx, q, "list a contact's calls and visits", scanTouchEntry, `
		SELECT id, kind, day, by_id FROM contact_touches
		WHERE contact_id = $1 ORDER BY day DESC, id DESC LIMIT $2`, id, touchLogCap)
	if err != nil {
		return nil, err
	}
	first := today.Monday().AddDays(-7 * (touchWeeks - 1))
	days, err := store.QueryAll(ctx, q, "list the days a contact was in touch", scanDay, `
		SELECT DISTINCT day FROM contact_touches
		WHERE contact_id = $1 AND day BETWEEN $2 AND $3 ORDER BY day`, id, first, today)
	if err != nil {
		return nil, err
	}
	out := &wire.PeopleTouch{
		EveryWeeks: last.everyWeeks, LastCalled: last.lastCall, LastSaw: last.lastSaw,
		Weeks: make([]wire.PeopleTouchWeek, touchWeeks), Log: make([]wire.PeopleTouchEntry, len(entries)),
	}
	for i := range out.Weeks {
		out.Weeks[i].Start = first.AddDays(7 * i).String()
	}
	for _, d := range days {
		out.Weeks[d.Sub(first)/7].IsTouched = true
	}
	for i := range entries {
		e := &entries[i]
		out.Log[i] = wire.PeopleTouchEntry{ID: e.id, Kind: e.kind, Day: e.day.String(), By: e.by}
	}
	out.IsLate = isLate(last.everyWeeks, today, last.lastCall, last.lastSaw)
	return out, nil
}

// isLate is true when a rhythm is set and the newest call or visit, or
// none at all, is older than it. It is never true without a rhythm.
func isLate(everyWeeks *int, today dates.Date, days ...*string) bool {
	if everyWeeks == nil {
		return false
	}
	var newest dates.Date
	for _, s := range days {
		if s == nil {
			continue
		}
		if d, err := dates.Parse(*s); err == nil && d.After(newest) {
			newest = d
		}
	}
	return newest.IsZero() || today.Sub(newest) > *everyWeeks*7
}

// setEveryWeeks sets or clears a contact's rhythm.
func setEveryWeeks(ctx context.Context, q store.Querier, id int64, weeks *int, at time.Time) error {
	return store.ExecOne(ctx, q, "set a contact's rhythm",
		`UPDATE contacts SET every_weeks = $2, updated_at = $3 WHERE id = $1`, id, weeks, at)
}

func insertTouch(ctx context.Context, q store.Querier, id int64, kind string, day dates.Date, by *int64, at time.Time) error {
	return store.Exec(ctx, q, "log a call or a visit", `
		INSERT INTO contact_touches (contact_id, kind, day, by_id, created_at)
		VALUES ($1, $2, $3, $4, $5)`, id, kind, day, by, at)
}

func scanKind(row store.Row) (string, error) { return store.Value[string](row) }

// deleteTouch takes back one of a contact's calls or visits and says which
// kind it was. store.ErrNotFound when it is not that contact's.
func deleteTouch(ctx context.Context, q store.Querier, id, touchID int64) (string, error) {
	return store.QueryOne(ctx, q, "take back a call or a visit", scanKind,
		`DELETE FROM contact_touches WHERE id = $1 AND contact_id = $2 RETURNING kind`, touchID, id)
}

// touchDay is the day a call or visit is logged for: today when none is
// sent, never in the future and not more than five years back.
func touchDay(day *string, today dates.Date) (dates.Date, error) {
	if day == nil {
		return today, nil
	}
	d, err := dates.Parse(*day)
	switch {
	case err != nil:
		return dates.Date{}, kit.Invalid("Pick a day.")
	case d.After(today):
		return dates.Date{}, kit.Invalid("Pick today or a day before it.")
	case d.Before(dates.New(today.Year-touchYearsBack, today.Month, today.Day)):
		return dates.Date{}, kit.Invalid("Pick a day in the last five years.")
	}
	return d, nil
}

type touchInput struct {
	kit.IDPath
	Body wire.PeopleTouchInput
}

func (s *Service) addTouch(ctx context.Context, in *touchInput) (*contactOutput, error) {
	if !seesDetails(auth.From(ctx)) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Forbidden("Only a parent can change this."))
	}
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	day, err := touchDay(in.Body.Day, local.Today)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var by *int64
	if id, ok := kit.Actor(ctx); ok {
		by = &id
	}
	var out *contactOutput
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if _, err := getContact(ctx, tx, in.ID); err != nil {
			return err
		}
		if err := insertTouch(ctx, tx, in.ID, in.Body.Kind, day, by, s.deps.Clock.Now()); err != nil {
			return err
		}
		out, err = s.read(ctx, tx, in.ID)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("contacts: touch %d: %w", in.ID, err))
	}
	s.record(ctx, "touch", out.Body.Name, out.Body.Name+": "+touchVerb(in.Body.Kind))
	return out, nil
}

type touchPath struct {
	kit.IDPath
	TouchID int64 `path:"touchId" minimum:"1" doc:"The call's or visit's id."`
}

func (s *Service) removeTouch(ctx context.Context, in *touchPath) (*contactOutput, error) {
	if !seesDetails(auth.From(ctx)) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Forbidden("Only a parent can change this."))
	}
	var out *contactOutput
	var kind string
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var err error
		if kind, err = deleteTouch(ctx, tx, in.ID, in.TouchID); err != nil {
			return err
		}
		out, err = s.read(ctx, tx, in.ID)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("contacts: take back touch %d of %d: %w", in.TouchID, in.ID, err))
	}
	s.record(ctx, "untouch", out.Body.Name, out.Body.Name+": "+touchVerb(kind)+", taken back")
	return out, nil
}

// touchVerb is what the log line says a parent did: called or saw.
func touchVerb(kind string) string {
	if kind == "visit" {
		return "saw"
	}
	return "called"
}
