package chores

import (
	"context"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// maxDoneDays is the longest stretch of days the done list answers for.
const maxDoneDays = 62

// registerDoneRoutes wires the parents' list of done jobs and the undo.
func (s *Service) registerDoneRoutes(api huma.API) {
	huma.Register(api, kit.Op("list-chore-ticks", http.MethodGet, "/chores/ticks", "The jobs that were done",
		"Chores", auth.CapParent,
		kit.Describe("Newest first, for the days from one date to another (this week unless asked, at most 62 days). "+
			"Jobs that were removed since are listed too.")), s.listDone)
	huma.Register(api, kit.Op("undo-chore-tick", http.MethodDelete, "/chores/ticks/{id}", "Undo a done job",
		"Chores", auth.CapParent,
		kit.Describe("Takes the tick back, on any day, and the stars it earned out of the bank. Answers 409 when "+
			"those stars are spent. Written to the log with who did it."),
		kit.Tells(eventUnticked, ID, "todos", "stars", "people")), s.undoTick)
}

type doneInput struct {
	From string `query:"from" format:"date" doc:"The first day. The Monday of this week when left out."`
	To   string `query:"to" format:"date" doc:"The last day. The Sunday of the week of the first day when left out."`
}

type doneOutput struct{ Body wire.ChoreTicks }

// doneRange reads the days a list covers.
func (s *Service) doneRange(ctx context.Context, in *doneInput) (from, to dates.Date, err error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return from, to, fmt.Errorf("chores: %w", err)
	}
	from = local.Today.Monday()
	if in.From != "" {
		if from, err = kit.ParseDate("from", in.From); err != nil {
			return from, to, err
		}
	}
	to = from.Monday().AddDays(6)
	if in.To != "" {
		if to, err = kit.ParseDate("to", in.To); err != nil {
			return from, to, err
		}
	}
	switch {
	case to.Before(from):
		return from, to, kit.Invalid("The last day is before the first.")
	case to.Sub(from) >= maxDoneDays:
		return from, to, kit.Invalid(fmt.Sprintf("Ask for %d days or fewer.", maxDoneDays))
	}
	return from, to, nil
}

func (s *Service) listDone(ctx context.Context, in *doneInput) (*doneOutput, error) {
	from, to, err := s.doneRange(ctx, in)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	rows, err := listDone(ctx, s.deps.DB, from, to)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("chores: %w", err))
	}
	out := wire.ChoreTicks{Ticks: make([]wire.ChoreTick, 0, len(rows))}
	for i := range rows {
		d := &rows[i]
		out.Ticks = append(out.Ticks, wire.ChoreTick{
			ID: d.ID, JobID: d.JobID, Title: d.Title, Cadence: cadenceOfEvery(d.Every), PersonID: d.PersonID, TickedBy: d.TickedByID,
			TickedOn: d.TickedOn.String(), PeriodStart: d.PeriodStart.String(), Stars: d.Stars,
		})
	}
	return &doneOutput{Body: out}, nil
}

type undoInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The id of the tick."`
}

func (s *Service) undoTick(ctx context.Context, in *undoInput) (*tickOutput, error) {
	t, err := getTick(ctx, s.deps.DB, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("chores: %w", err))
	}
	j, err := getJobAny(ctx, s.deps.DB, t.JobID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("chores: %w", err))
	}
	by := s.nameOf(ctx, actorID(ctx), "A parent")
	owner := s.nameOf(ctx, t.PersonID, "someone")
	c, err := s.giveBack(ctx, &j, &t, t.PeriodStart, "Undone by "+by)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// The stars have moved, so a log that will not write is said and not
	// answered as a failure.
	if err := kit.Record(ctx, s.deps, kit.Entry{
		Module: ID, Kind: "undo", Subject: j.Title, PersonID: t.PersonID, Source: kit.SourceAPI,
		Title: fmt.Sprintf("%s undid %s's %q for %s", by, owner, j.Title, t.PeriodStart.Short()),
		Facts: []kit.Fact{kit.Count("stars", t.Stars)},
	}); err != nil {
		kit.Log(ctx, s.deps.Log).Warn("chores: record undo", "tick", t.ID, "err", err)
	}
	return s.result(ctx, c)
}

// actorID is who is signed in, 0 for a token.
func actorID(ctx context.Context) int64 {
	id, _ := kit.Actor(ctx)
	return id
}

// nameOf is a person's name, or the fallback when there is none to name.
func (s *Service) nameOf(ctx context.Context, id int64, fallback string) string {
	if id == 0 {
		return fallback
	}
	p, err := s.deps.DB.PersonGet(ctx, id)
	if err != nil {
		return fallback
	}
	return p.Name
}

// The things a parent can show or hide: the star race, and each person's
// place in it. They hide the race only (places, weekly totals, the four
// weeks and the winner). The jobs, their stars and what is done are the
// family's and are always sent.
const raceThing = ID + ".race"

// tripsThing is the trips a parent can keep off the calendar for everyone but
// the parents; it sits under the Chores page.
const tripsThing = ID + ".trips"

func personRaceThing(id int64) string { return fmt.Sprintf("%s.%d", raceThing, id) }

// Things lists what a parent can show or hide (home.Visibles): the star
// race, and each person in it under it. All are open until a parent says
// otherwise, so the race is on the wall.
func (s *Service) Things(ctx context.Context) ([]home.Thing, error) {
	family, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("chores: things: %w", err)
	}
	out := []home.Thing{
		{ID: raceThing, Name: "The star race", Open: true},
		{ID: tripsThing, Name: "Trips on the calendar", Parent: ID + ".page", Open: true},
	}
	for i := range family {
		out = append(out, home.Thing{
			ID: personRaceThing(family[i].ID), Name: family[i].Name + " in the race", Parent: raceThing, Open: true,
		})
	}
	return out, nil
}

var _ home.Visibles = (*Service)(nil)
