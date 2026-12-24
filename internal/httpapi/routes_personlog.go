package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// What one read of a person's log may cost. A page is filled with entries
// its reader may see, reading on past the ones they may not, in chunks of
// logChunk rows and no more than logScanLimit rows in all. Past that the
// answer says there may be more, whatever is left, so a reader who is
// refused most of a log learns nothing from where it stops.
const (
	logDefaultLimit = 50
	logChunk        = 100
	logScanLimit    = 2000
)

// newMark is the rule for what is new to a person reading their own log,
// the one place hasNew and each entry's isNew come from: an entry somebody
// else did (or the server, or a bare wall), newer than they last looked, or
// than the log keeps when they never have. The person's own acts are never
// new to them.
type newMark struct {
	personID int64
	after    time.Time
}

func (m newMark) is(e *store.PersonLogEntry) bool {
	return e.At.After(m.after) && (e.ActorID == nil || *e.ActorID != m.personID)
}

// registerPersonLog wires a person's log: what happened for them.
func (s *Server) registerPersonLog(api huma.API) {
	huma.Register(api, kit.Op("get-person-log", http.MethodGet, "/log", "What happened for a person", "Log", auth.CapWall,
		kit.Describe("Newest first, kept 30 days. Anyone who may read the person's page may read their log, and is sent "+
			"only the entries about what they may see: an entry about a thing they may not see is left out, as the "+
			"thing is, and one for parents goes to a parent only. hasNew and seenAt are for the person themselves.")),
		s.getPersonLog)
	huma.Register(api, kit.Op("see-person-log", http.MethodPut, "/log/seen", "Say a person has read their log", "Log",
		auth.CapWall, kit.Describe("Only the person, signed in as themselves: a parent reading someone else's log does "+
			"not move it, with a PIN or without. 403 for anyone else."),
		kit.Tells("log.seen", kit.LogTopic)), s.seePersonLog)
}

type personLogInput struct {
	PersonID int64 `query:"personId" required:"true" minimum:"1" doc:"Whose log."`
	Before   int64 `query:"before" minimum:"0" doc:"Only entries older than this one: the last id of the page before."`
	Limit    int   `query:"limit" minimum:"1" maximum:"100" doc:"The most entries to send. 50 when left out."`
}

type personLogOutput struct {
	Body wire.PersonLog
}

func (s *Server) getPersonLog(ctx context.Context, in *personLogInput) (*personLogOutput, error) {
	person, err := s.db.PersonGet(ctx, in.PersonID)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	cut, err := s.logCut(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	// A person who is not here any more is no one's but a parent's to read:
	// anyone else is told what they are told of a person who never was.
	if !person.Active && !cut.sight.Parent() {
		return nil, kit.Fail(ctx, s.log, store.ErrNotFound)
	}
	limit := in.Limit
	if limit == 0 {
		limit = logDefaultLimit
	}
	since := s.home.Clock.Now().Add(-kit.LogKeep)
	out := wire.PersonLog{Entries: []wire.PersonLogEntry{}}
	var mark *newMark
	if kit.IsOwner(ctx, in.PersonID) {
		m, seenAt, err := s.newMarkOf(ctx, in.PersonID, since)
		if err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
		mark, out.SeenAt = &m, seenAt
	}
	before, scanned := in.Before, 0
	for len(out.Entries) <= limit && scanned < logScanLimit {
		rows, err := s.db.PersonLogList(ctx, in.PersonID, before, since, min(logChunk, logScanLimit-scanned))
		if err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
		for i := range rows {
			if len(out.Entries) > limit {
				break
			}
			if ok, err := cut.sees(ctx, &rows[i]); err != nil {
				return nil, kit.Fail(ctx, s.log, err)
			} else if ok {
				e := toWireLogEntry(&rows[i])
				e.IsNew = mark != nil && mark.is(&rows[i])
				out.Entries = append(out.Entries, e)
			}
		}
		scanned += len(rows)
		if len(rows) < logChunk {
			break
		}
		before = rows[len(rows)-1].ID
	}
	switch {
	case len(out.Entries) > limit:
		out.Entries, out.More = out.Entries[:limit], true
	case scanned >= logScanLimit:
		// Stopped reading before the end: there may be more.
		out.More = true
	}
	if mark != nil {
		var err error
		if out.HasNew, err = s.anyNew(ctx, cut, *mark, out.Entries); err != nil {
			return nil, kit.Fail(ctx, s.log, err)
		}
	}
	return &personLogOutput{Body: out}, nil
}

// newMarkOf reads when the person last looked: the mark, and the seen time
// to send them when they have.
func (s *Server) newMarkOf(ctx context.Context, personID int64, since time.Time) (newMark, *time.Time, error) {
	seen, ok, err := s.db.PersonLogSeen(ctx, personID)
	if err != nil {
		return newMark{}, nil, err
	}
	if !ok {
		return newMark{personID: personID, after: since}, nil, nil
	}
	return newMark{personID: personID, after: seen}, &seen, nil
}

// anyNew says whether the reader may see any entry that is new: one on the
// page, or else one further back, read on from the newest in chunks and no
// further than logScanLimit rows, so hasNew and isNew agree on every page.
func (s *Server) anyNew(ctx context.Context, cut *logCut, mark newMark, page []wire.PersonLogEntry) (bool, error) {
	for i := range page {
		if page[i].IsNew {
			return true, nil
		}
	}
	before, scanned := int64(0), 0
	for scanned < logScanLimit {
		rows, err := s.db.PersonLogSince(ctx, mark.personID, before, mark.after, min(logChunk, logScanLimit-scanned))
		if err != nil {
			return false, err
		}
		for i := range rows {
			if !mark.is(&rows[i]) {
				continue
			}
			if visible, err := cut.sees(ctx, &rows[i]); err != nil {
				return false, err
			} else if visible {
				return true, nil
			}
		}
		scanned += len(rows)
		if len(rows) < logChunk {
			return false, nil
		}
		before = rows[len(rows)-1].ID
	}
	return false, nil
}

func toWireLogEntry(e *store.PersonLogEntry) wire.PersonLogEntry {
	out := wire.PersonLogEntry{
		ID: e.ID, PersonID: e.PersonID, At: e.At, Module: e.Module, Kind: e.Kind, Title: e.Title,
		IsParents: e.Audience == store.AudienceParents,
	}
	if e.ActorID != nil && *e.ActorID != e.PersonID {
		out.ByID = kit.Ptr(*e.ActorID)
	}
	if e.LinkModule != "" {
		out.Link = &wire.PersonLogLink{Module: e.LinkModule, ID: e.LinkKey}
	}
	return out
}

// logCut is who may be sent which entries of a log: the reader's Sight,
// asked about the thing each entry is about, by the chain the modules list
// (home.Visibles), the same chain GET /visibility resolves. A thing no
// module lists now (gone, or its module switched off) is left out for
// anyone but a parent.
type logCut struct {
	s     *Server
	sight kit.Sight
	// parents and open are read the first time an entry about a thing is
	// asked about by a reader who is not a parent.
	parents map[string]string
	open    map[string]bool
}

func (s *Server) logCut(ctx context.Context) (*logCut, error) {
	sight, err := kit.Sees(ctx, s.db)
	if err != nil {
		return nil, err
	}
	return &logCut{s: s, sight: sight}, nil
}

// sees says whether the reader may be sent an entry.
func (c *logCut) sees(ctx context.Context, e *store.PersonLogEntry) (bool, error) {
	if c.sight.Parent() {
		return true, nil
	}
	if e.Audience == store.AudiencePerson {
		return kit.IsOwner(ctx, e.PersonID), nil
	}
	if e.Audience != store.AudienceEveryone {
		return false, nil
	}
	if e.Thing == "" {
		return true, nil
	}
	if c.open == nil {
		if err := c.readThings(ctx); err != nil {
			return false, err
		}
	}
	open, listed := c.open[e.Thing]
	if !listed {
		return false, nil
	}
	return c.sight.Can(open, chainOf(c.parents, e.Thing)...), nil
}

func (c *logCut) readThings(ctx context.Context) error {
	c.parents, c.open = map[string]string{}, map[string]bool{}
	for _, from := range c.s.mods.Deps().Src.Visibles {
		on, err := c.s.mods.Enabled(ctx, from.Module)
		if err != nil {
			return err
		}
		if !on {
			continue
		}
		things, err := from.Source.Things(ctx)
		if err != nil {
			return err
		}
		for _, t := range things {
			c.parents[t.ID], c.open[t.ID] = t.Parent, t.Open
		}
	}
	return nil
}

type seePersonLogInput struct {
	Body wire.PersonLogSeenInput
}

type seePersonLogOutput struct {
	Body wire.PersonLogSeen
}

func (s *Server) seePersonLog(ctx context.Context, in *seePersonLogInput) (*seePersonLogOutput, error) {
	if err := kit.OnlyOwner(ctx, in.Body.PersonID); err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	at := in.Body.UpTo
	if now := s.home.Clock.Now(); at.After(now) {
		at = now
	}
	seen, err := s.db.PersonLogSeenSet(ctx, in.Body.PersonID, at)
	if err != nil {
		return nil, kit.Fail(ctx, s.log, err)
	}
	return &seePersonLogOutput{Body: wire.PersonLogSeen{SeenAt: seen}}, nil
}
