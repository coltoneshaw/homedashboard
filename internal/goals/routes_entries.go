package goals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// tickMilli is the value of a tick, and of a step ticked.
const tickMilli = 1000

// registerEntryWrites registers logging an entry and voiding one.
func (s *Service) registerEntryWrites(api huma.API) {
	huma.Register(api, kit.Op("log-goal-entry", http.MethodPost, "/goals/{id}/entries",
		"Log an entry on a goal", tag, auth.CapWall,
		kit.Describe("Writes one dated fact on one of the goal's numbers. Only someone the number is for may log "+
			"it, or a parent for anyone; a screen with nobody signed in logs nothing."),
		kit.Tells("goals.entry.logged", moduleID, "todos", "people")), s.logGoalEntry)
	huma.Register(api, kit.Op("void-goal-entry", http.MethodDelete, "/goal-entries/{id}",
		"Void an entry", tag, auth.CapWall,
		kit.Describe("Takes an entry back: it stays listed, marked, and is not counted. Voiding one already "+
			"voided answers it as it is."),
		kit.Tells("goals.entry.voided", moduleID, "todos", "people")), s.voidGoalEntry)
}

type logEntryInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The goal's id."`
	Body wire.GoalEntryLog
}

type entryOutput struct {
	Body wire.GoalEntry
}

func (s *Service) logGoalEntry(ctx context.Context, in *logEntryInput) (*entryOutput, error) {
	out, err := s.logEntry(ctx, in.ID, in.Body, originHand)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &entryOutput{Body: out}, nil
}

// The origins of an entry: typed in, ticked from the to-do list.
const (
	originHand = "hand"
	originTodo = "todo"
)

// logEntry writes one entry for the person signed in, by the rules of can.go.
func (s *Service) logEntry(ctx context.Context, goalID int64, in wire.GoalEntryLog, origin string) (wire.GoalEntry, error) {
	v, err := s.open(ctx)
	if err != nil {
		return wire.GoalEntry{}, err
	}
	g, err := s.one(ctx, v, goalID)
	if err != nil {
		return wire.GoalEntry{}, err
	}
	i := slices.IndexFunc(g.tracks, func(t *scoredTrack) bool { return t.row.ID == in.TrackID })
	if i < 0 {
		return wire.GoalEntry{}, kit.Invalid("That number is not on this goal.")
	}
	track := g.tracks[i].row
	if g.typ.Hand == types.HandNone {
		return wire.GoalEntry{}, kit.Refuse("This goal counts what another screen keeps.")
	}
	switch g.standing() {
	case standingEnded:
		return wire.GoalEntry{}, kit.Refuse("This goal has ended.")
	case standingPaused:
		return wire.GoalEntry{}, kit.Refuse("This goal is paused.")
	case standingGone:
		return wire.GoalEntry{}, kit.Refuse("What this goal counts is no longer there.")
	case standingUnread, standingLive:
	}
	if !canLogByHand(g) {
		return wire.GoalEntry{}, kit.Refuse("This goal takes no entries by hand now.")
	}

	day := v.today
	if in.On != "" {
		if day, err = kit.ParseDate("on", in.On); err != nil {
			return wire.GoalEntry{}, err
		}
	}
	switch {
	case day.After(v.today):
		return wire.GoalEntry{}, kit.Invalid("That day has not come yet.")
	case day.Before(g.row.StartOn):
		return wire.GoalEntry{}, kit.Invalid("That is before this goal began.")
	}

	ids := logPersonIDs(g.row, track, g.people, v.people, day)
	if !canLog(v.who, ids) {
		return wire.GoalEntry{}, home.ErrForbidden
	}
	actor, _ := kit.Actor(ctx)
	// Nobody logs for a person who is not active: the kit refuses one named,
	// or whose number it is. Someone not in the family at all is refused
	// below, as anyone the number is not for.
	for _, named := range []*int64{in.PersonID, track.PersonID} {
		if named != nil && slices.ContainsFunc(v.people, func(p store.Person) bool { return p.ID == *named }) {
			if _, _, err := kit.DoneBy(ctx, s.deps.DB, *named); err != nil {
				return wire.GoalEntry{}, err
			}
		}
	}

	person, err := entryPerson(g, track, in.PersonID, ids, actor)
	if err != nil {
		return wire.GoalEntry{}, err
	}
	if person != nil {
		if err := kit.ActFor(ctx, *person); err != nil {
			return wire.GoalEntry{}, err
		}
	}
	if err := entryValue(g, in, v.who); err != nil {
		return wire.GoalEntry{}, err
	}

	made, err := insertEntry(ctx, s.deps.DB, entryRow{
		GoalID: g.row.ID, TrackID: track.ID, StepID: in.StepID, OnDate: day, ValueMilli: quantity.Quantity(in.ValueMilli),
		PersonID: person, RecordedByID: &actor, Origin: origin, Note: in.Note,
	}, s.deps.Clock.Now())
	if err != nil {
		err = kit.When(err, store.ErrConflict, "That step is already ticked.")
		return wire.GoalEntry{}, fmt.Errorf("goals: log entry on goal %d: %w", g.row.ID, err)
	}
	if person != nil {
		kit.Logs(ctx, checkinLine(g.row.ID, g.row.SeriesID, g.row.Title, *person))
	}
	out := presentEntry(made, g.row, readerOf(v), false)
	out.CanVoid = canVoidEntry(ctx, v, g, made)
	return out, nil
}

// entryPerson is whose an entry on a track is: the track's person; nobody on
// a household goal, whoever is named; on a shared number, the person named,
// or the one person who may log it, or the one signed in, who must be among
// those who may log it.
func entryPerson(g *scoredGoal, track trackRow, named *int64, ids []int64, actor int64) (*int64, error) {
	switch {
	case track.PersonID != nil:
		if named != nil && *named != *track.PersonID {
			return nil, kit.Invalid("That number belongs to someone else.")
		}
		return track.PersonID, nil
	case g.row.Audience == audienceHousehold:
		return nil, nil
	}
	who := actor
	switch {
	case named != nil:
		who = *named
	case len(ids) == 1:
		who = ids[0]
	}
	if !slices.Contains(ids, who) {
		return nil, kit.Invalid("That person is not one this goal is for.")
	}
	return &who, nil
}

// entryValue checks the value and the step against the goal's shape and
// type: a list takes a tick of a step, and only a parent ticks a gate.
func entryValue(g *scoredGoal, in wire.GoalEntryLog, who auth.Principal) error {
	if g.row.Shape == shapeSteps {
		i := slices.IndexFunc(g.steps, func(st stepRow) bool { return in.StepID != nil && st.ID == *in.StepID })
		switch {
		case in.StepID == nil:
			return kit.Invalid("Say which step was done.")
		case i < 0:
			return kit.Invalid("That step is not on this goal.")
		case in.ValueMilli != tickMilli:
			return kit.Invalid("A step is done or not: its value is one.")
		case g.steps[i].IsGate && !canManage(who):
			return kit.NeedsParent()
		}
		return nil
	}
	if in.StepID != nil {
		return kit.Invalid("Only a list has steps.")
	}
	switch {
	case g.typ.Log == types.LogReading && in.ValueMilli < 0:
		return kit.Invalid("A reading is not below nothing.")
	case g.typ.Log != types.LogReading && in.ValueMilli <= 0:
		return kit.Invalid("An entry is more than nothing.")
	}
	return nil
}

type voidEntryInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The entry's id."`
}

func (s *Service) voidGoalEntry(ctx context.Context, in *voidEntryInput) (*entryOutput, error) {
	out, err := s.void(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &entryOutput{Body: out}, nil
}

func (s *Service) void(ctx context.Context, id int64) (wire.GoalEntry, error) {
	return s.voidAs(ctx, id, false, false)
}

// voidAs voids an entry. With owners set, the to-do list is un-ticking a shared
// number: any owner may take back another's tick of it, since the tick is the
// number's, not the person's. The person who did it is recorded as who voided
// it, from the request; with dropped set (a later tick keepFirstTick takes
// back) it is the person who made that tick, and a token or the bare wall
// records nobody.
func (s *Service) voidAs(ctx context.Context, id int64, owners, dropped bool) (wire.GoalEntry, error) {
	v, err := s.open(ctx)
	if err != nil {
		return wire.GoalEntry{}, err
	}
	e, err := getEntry(ctx, s.deps.DB, id)
	if err != nil {
		return wire.GoalEntry{}, fmt.Errorf("goals: void entry %d: %w", id, err)
	}
	// A goal the reader may not see hides its entries alike.
	g, err := s.one(ctx, v, e.GoalID)
	if err != nil {
		return wire.GoalEntry{}, fmt.Errorf("goals: void entry %d: %w", id, err)
	}
	if err := mayVoid(ctx, v, g, e, owners); err != nil {
		return wire.GoalEntry{}, err
	}
	if e.VoidedAt == nil {
		by := e.RecordedByID
		if !dropped {
			by = nil
			if actor, ok := kit.Actor(ctx); ok {
				by = kit.Ptr(actor)
			}
		}
		e, err = voidEntry(ctx, s.deps.DB, id, s.deps.Clock.Now(), by)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return wire.GoalEntry{}, fmt.Errorf("goals: void entry %d: %w", id, err)
		}
		if err != nil {
			// Voided by someone else a moment ago.
			if e, err = getEntry(ctx, s.deps.DB, id); err != nil {
				return wire.GoalEntry{}, fmt.Errorf("goals: void entry %d: %w", id, err)
			}
		}
	}
	return presentEntry(e, g.row, readerOf(v), false), nil
}

// mayVoid is whether the reader may void entry e of goal g: nil, or the
// refusal. The void route asks it before it voids, and every entry sent
// says what it answers (canVoidEntry), so a screen offers Undo only where
// the route would take it. With owners set, the to-do list is un-ticking a
// shared number (voidAs).
func mayVoid(ctx context.Context, v *view, g *scoredGoal, e entryRow, owners bool) error {
	// The module is the truth of an entry it fed: voided here, the next read
	// would write it again. It goes when the module no longer has it.
	if e.Origin == originSource {
		return kit.Refuse("Another screen keeps this entry.")
	}
	// A parent may void any entry, signed in as a person or not (an admin
	// token has no person). Anyone else voids only what they could log.
	allowed := canManage(v.who)
	if i := slices.IndexFunc(g.tracks, func(t *scoredTrack) bool { return t.row.ID == e.TrackID }); i >= 0 && !allowed {
		allowed = canLog(v.who, logPersonIDs(g.row, g.tracks[i].row, g.people, v.people, e.OnDate))
	}
	if !allowed {
		return home.ErrForbidden
	}
	// A closed goal, or one that takes nothing by hand, keeps its entries as
	// they are: nobody could log one back. A parent may still take one out.
	if !canLogByHand(g) && !canManage(v.who) {
		return kit.Refuse("This goal takes no entries by hand now.")
	}
	if e.StepID != nil && !canManage(v.who) &&
		slices.ContainsFunc(g.steps, func(st stepRow) bool { return st.ID == *e.StepID && st.IsGate }) {
		return kit.NeedsParent()
	}
	shared := owners && slices.ContainsFunc(g.tracks, func(t *scoredTrack) bool { return t.row.ID == e.TrackID && t.row.PersonID == nil })
	if e.PersonID != nil && !shared {
		return kit.ActFor(ctx, *e.PersonID)
	}
	return nil
}

// canVoidEntry is what an entry sent to this reader says in canVoid: it is
// live and mayVoid lets the reader take it back. One already voided has
// nothing to undo.
func canVoidEntry(ctx context.Context, v *view, g *scoredGoal, e entryRow) bool {
	return g != nil && e.VoidedAt == nil && mayVoid(ctx, v, g, e, false) == nil
}

// madeLine is what a new goal says in the log of a person it is for. Like a
// check-in it is about the goal's thing, so the goal's own rule, and the
// rule of a container it is in, decide who is sent it.
func madeLine(goalID, seriesID int64, title string, personID int64) kit.LogLine {
	return kit.LogLine{
		PersonID: personID, Kind: "made", Title: "New goal: " + title, Thing: goalThing(seriesID),
		Link: &kit.LogLink{Module: moduleID, Key: strconv.FormatInt(goalID, 10)},
	}
}

// checkinLine is what a check-in on a goal says in the person's log. It is
// about the goal's thing, so a reader who may not see the goal, or a
// container it is in, is not sent the entry, and its title, which names the
// goal, goes nowhere the goal does not.
func checkinLine(goalID, seriesID int64, title string, personID int64) kit.LogLine {
	return kit.LogLine{
		PersonID: personID, Kind: "checkin", Title: "Checked in: " + title, Thing: goalThing(seriesID),
		Link: &kit.LogLink{Module: moduleID, Key: strconv.FormatInt(goalID, 10)},
	}
}
