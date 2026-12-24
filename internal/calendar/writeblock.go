package calendar

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Why a calendar cannot be added to, as the wire says it (writeBlock). Left
// out when it can.
const (
	// blockReadOnlyCalendar: the connected parent may only read it at Google.
	blockReadOnlyCalendar = "readOnlyCalendar"
	// blockReadOnlyGrant: the parent did not allow the wall to write events.
	// Connecting again fixes it.
	blockReadOnlyGrant = "readOnlyGrant"
	// blockNotShown: it shows only its times, or is hidden.
	blockNotShown = "notShown"
	// blockPrivate: a parent keeps it private as health.
	blockPrivate = "private"
	// blockNotConnected: nobody is connected to it.
	blockNotConnected = "notConnected"
)

// writeFacts is all the server knows that decides whether an event can be
// added to a calendar, changed on it or removed from it.
type writeFacts struct {
	// CanWrite is Google's role for the connected parent: owner or writer.
	CanWrite bool
	// Connected is true when an account reads the calendar.
	Connected bool
	// Granted is true when that account allowed events to be written.
	Granted bool
	// Shows is everything, busy or hidden.
	Shows string
	// IsHealth is true when the calendar is kept private.
	IsHealth bool
}

// writeBlock is why nothing can be written to a calendar, or "" when
// something can. It is the one rule: a calendar's canWrite, an event's
// isEditable and the write routes all ask it, so they cannot disagree.
func writeBlock(f writeFacts) string {
	switch {
	case !f.CanWrite:
		return blockReadOnlyCalendar
	case !f.Connected:
		return blockNotConnected
	case !f.Granted:
		return blockReadOnlyGrant
	case f.Shows != showsEverything:
		return blockNotShown
	case f.IsHealth:
		return blockPrivate
	}
	return ""
}

// grant is what the server knows of one connection.
type grant struct {
	// PersonID is the parent whose it is.
	PersonID int64
	// Events is true when it was allowed to write events.
	Events bool
}

// grantedEvents reads the scopes saved with a connection. A row from before
// scopes were kept has none: it is taken to have what the integration asks
// for, as the platform does when Google names no scopes. The broader calendar
// scope allows event writes at Google, so it counts; the readonly ones do not.
func grantedEvents(scopes string) bool {
	if scopes == "" {
		return true
	}
	have := strings.Fields(scopes)
	return slices.Contains(have, scopeEvents) || slices.Contains(have, scopeAll)
}

// grants is each connection by account.
func (s *Service) grants(ctx context.Context) (map[int64]grant, error) {
	accounts, err := s.deps.DB.IntegrationAccounts(ctx, Google)
	if err != nil {
		return nil, fmt.Errorf("calendar: grants: %w", err)
	}
	out := make(map[int64]grant, len(accounts))
	for i := range accounts {
		out[accounts[i].ID] = grant{PersonID: accounts[i].PersonID, Events: grantedEvents(accounts[i].Scopes)}
	}
	return out, nil
}

// facts is what decides a feed's writing, given the connections.
func (f *feed) facts(grants map[int64]grant) writeFacts {
	out := writeFacts{CanWrite: f.CanWrite, Shows: f.Shows, IsHealth: f.IsHealth}
	if f.AccountID != nil {
		g, ok := grants[*f.AccountID]
		out.Connected, out.Granted = ok, ok && g.Events
	}
	return out
}

// facts is what decides whether a kept event may be changed.
func (e *event) facts() writeFacts {
	return writeFacts{CanWrite: e.CanWrite, Connected: e.AccountID != nil, Granted: e.Granted, Shows: e.Shows, IsHealth: e.IsHealth}
}

// grantEvents says, on each kept event, whether its feed's connection may
// write events.
func (s *Service) grantEvents(ctx context.Context, kept []event) error {
	grants, err := s.grants(ctx)
	if err != nil {
		return err
	}
	for i := range kept {
		if id := kept[i].AccountID; id != nil {
			kept[i].Granted = grants[*id].Events
		}
	}
	return nil
}

func (s *Service) listShownEvents(ctx context.Context, from, to time.Time) ([]event, error) {
	kept, err := listShownEvents(ctx, s.deps.DB, from, to)
	if err != nil {
		return nil, err
	}
	return kept, s.grantEvents(ctx, kept)
}

func (s *Service) getShownEvent(ctx context.Context, id int64) (event, error) {
	e, err := getShownEvent(ctx, s.deps.DB, id)
	if err != nil {
		return e, err
	}
	one := []event{e}
	err = s.grantEvents(ctx, one)
	return one[0], err
}

func (s *Service) getShownEventByRef(ctx context.Context, feedID int64, ref string) (event, error) {
	e, err := getShownEventByRef(ctx, s.deps.DB, feedID, ref)
	if err != nil {
		return e, err
	}
	one := []event{e}
	err = s.grantEvents(ctx, one)
	return one[0], err
}
