package goals

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The entry writes (P5.3; 07 sections 5.2, 6.3, 7). Anyone who walks up and
// taps their face logs in one tap, on any day: the route is find, rule, state,
// write, and says no in a sentence a child can read. An entry is only ever
// changed with its record, and removed with its row kept.

const (
	eventLogged = "goal.logged"
	topicGoals  = "goals"
	topicTodos  = "todos"

	actionEdit   = "edit"
	actionRemove = "remove"
)

// registerEntries registers the four entry operations.
func (s *Service) registerEntries(api huma.API) {
	huma.Register(api, kit.Op("create-goal-entry", http.MethodPost, "/goals/{id}/entries",
		"Log on a goal", tag, auth.CapWall, kit.Tells(eventLogged, topicGoals, topicTodos),
		kit.Describe("Whoever is signed in logs on a goal: a kid for themselves, a parent for themselves or, "+
			"naming personId, for someone else. The same tick twice is the entry that is there.")), s.createGoalEntry)
	huma.Register(api, kit.Op("update-goal-entry", http.MethodPut, "/goal-entries/{id}",
		"Change an entry", tag, auth.CapWall, kit.Tells(eventLogged, topicGoals, topicTodos),
		kit.Describe("Changes the day, value, note or detail of a hand entry, and records what it was. "+
			"A day left out stays; detail left out stays.")), s.updateGoalEntry)
	huma.Register(api, kit.Op("delete-goal-entry", http.MethodDelete, "/goal-entries/{id}",
		"Remove an entry", tag, auth.CapWall, kit.Tells(eventLogged, topicGoals, topicTodos),
		kit.Describe("Takes an entry out of the score. The row stays, with a record of who removed it."),
		func(o *huma.Operation) { o.DefaultStatus = http.StatusNoContent }), s.deleteGoalEntry)
	huma.Register(api, kit.Op("list-goal-entry-edits", http.MethodGet, "/goal-entries/{id}/edits",
		"The record of an entry's changes", tag, auth.CapParent,
		kit.Describe("Every change and the removal of an entry, oldest first.")), s.listGoalEntryEdits)
}

// loggedSaying is what a webhook is told of an entry: where, never how much.
type loggedSaying struct {
	GoalID  int64  `json:"goalId"`
	TrackID int64  `json:"trackId"`
	On      string `json:"on"`
}

type createEntryInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The goal's id."`
	Body wire.GoalEntryInput
}

type entryOutput struct {
	Body wire.GoalEntry
}

func (s *Service) createGoalEntry(ctx context.Context, in *createEntryInput) (*entryOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var made entryRow
	var g goalRow
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var err error
		g, made, err = s.logEntry(ctx, tx, v, in.ID, in.Body)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := s.say(ctx, v, g, made); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.entryAnswer(ctx, v, g, made)
}

// logEntry is create-goal-entry's find, rule, state and write.
func (s *Service) logEntry(ctx context.Context, tx store.Tx, v *view, goalID int64, in wire.GoalEntryInput) (goalRow, entryRow, error) {
	g, err := s.findGoal(ctx, tx, v, goalID)
	if err != nil {
		return goalRow{}, entryRow{}, err
	}
	ty := s.types.For(g.TypeKey, score.Shape(g.Shape))
	t, step, err := s.aim(ctx, tx, g, ty, in)
	if err != nil {
		return g, entryRow{}, err
	}
	// Taps for the same tick take turns on the track.
	if _, err := lockTrack(ctx, tx, t.ID); err != nil {
		return g, entryRow{}, fmt.Errorf("goals: lock track %d: %w", t.ID, err)
	}
	personID := int64(0)
	if in.PersonID != nil {
		personID = *in.PersonID
	} else if t.PersonID != nil {
		// A tap on someone's own row names them.
		personID = *t.PersonID
	}
	doneBy, enteredBy, err := s.mayLog(ctx, g, t, step, personID)
	if err != nil {
		return g, entryRow{}, err
	}
	if isClosed(g) {
		return g, entryRow{}, kit.Refuse(putAwayGoal)
	}
	day := v.today
	if in.On != nil {
		if day, err = kit.ParseDate("on", *in.On); err != nil {
			return g, entryRow{}, err
		}
	}
	if err := checkDay(g, v.today, day); err != nil {
		return g, entryRow{}, err
	}
	value, err := entryValue(g, ty, in.ValueMilli)
	if err != nil {
		return g, entryRow{}, err
	}
	detail, err := entryDetail(in.Detail)
	if err != nil {
		return g, entryRow{}, err
	}
	// The same tick twice is the entry that is there: it never un-ticks.
	if existing, ok, err := sameTick(ctx, tx, ty, t, step, day); err != nil || ok {
		return g, existing, err
	}
	e := entryRow{
		GoalID: g.ID, TrackID: t.ID, OnDate: day, ValueMilli: value, RecordedByID: &enteredBy,
		Origin: "hand", Note: in.Note, Detail: detail,
	}
	if step != nil {
		e.StepID = &step.ID
	}
	switch in.Via {
	case "reset", "todo": // "todo" is only ever sent from inside, by the to-do seam
		e.Origin = in.Via
	}
	if t.PersonID != nil || g.Audience != audienceHousehold {
		e.PersonID = &doneBy
	}
	made, err := insertEntry(ctx, tx, e, s.deps.Clock.Now())
	if err != nil {
		return g, entryRow{}, fmt.Errorf("goals: log on goal %d: %w", g.ID, err)
	}
	return g, made, nil
}

// aim finds the track and step an entry is for.
func (s *Service) aim(ctx context.Context, q store.Querier, g goalRow, ty types.Type, in wire.GoalEntryInput) (trackRow, *stepRow, error) {
	if ty.Log == types.LogNone {
		return trackRow{}, nil, kit.Invalid(nothingToLog)
	}
	tracks, err := listTracks(ctx, q, []int64{g.ID})
	if err != nil {
		return trackRow{}, nil, fmt.Errorf("goals: tracks of goal %d: %w", g.ID, err)
	}
	live := slices.DeleteFunc(tracks, func(t trackRow) bool { return !t.EndedOn.IsZero() })
	var t trackRow
	switch {
	case in.TrackID != nil:
		i := slices.IndexFunc(live, func(t trackRow) bool { return t.ID == *in.TrackID })
		if i < 0 {
			return trackRow{}, nil, fmt.Errorf("goals: track %d of goal %d: %w", *in.TrackID, g.ID, store.ErrNotFound)
		}
		t = live[i]
	case len(live) == 1:
		t = live[0]
	default:
		who := int64(0)
		if in.PersonID != nil {
			who = *in.PersonID
		} else if actor, ok := kit.Actor(ctx); ok {
			who = actor
		}
		i := slices.IndexFunc(live, func(t trackRow) bool { return t.PersonID != nil && *t.PersonID == who })
		if i < 0 {
			return trackRow{}, nil, kit.Invalid(sayWhoseNumber)
		}
		t = live[i]
	}
	steps, err := listSteps(ctx, q, []int64{g.ID})
	if err != nil {
		return trackRow{}, nil, fmt.Errorf("goals: steps of goal %d: %w", g.ID, err)
	}
	switch {
	case ty.Log == types.LogStep && in.StepID == nil:
		return trackRow{}, nil, kit.Invalid(pickAStep)
	case ty.Log != types.LogStep && in.StepID != nil:
		return trackRow{}, nil, kit.Invalid(noStepsHere)
	case in.StepID == nil:
		return t, nil, nil
	}
	i := slices.IndexFunc(steps, func(st stepRow) bool { return st.ID == *in.StepID && st.RemovedAt == nil })
	if i < 0 {
		return trackRow{}, nil, kit.Invalid(pickAStep)
	}
	return t, &steps[i], nil
}

// checkDay refuses a day before the goal started or after today.
func checkDay(g goalRow, today, day dates.Date) error {
	switch {
	case day.Before(g.StartOn):
		return kit.Invalid(beforeTheStart)
	case day.After(today):
		return kit.Invalid(notYetDay)
	}
	return nil
}

// entryValue is the whole thousandths an entry holds: 1000 for a tick or a
// step whatever is sent, and for an amount or a reading a multiple of the
// least the goal shows.
func entryValue(g goalRow, ty types.Type, sent int64) (quantity.Quantity, error) {
	if ty.Log == types.LogTick || ty.Log == types.LogStep {
		return quantity.Scale, nil
	}
	unit := int64(1)
	for i := g.Decimals; i < 3; i++ {
		unit *= 10
	}
	if sent%unit != 0 {
		return 0, kit.Invalid(tooManyDecimals)
	}
	return quantity.Quantity(sent), nil
}

// entryDetail is the detail to keep: an object of at most 1 KiB, {} when none.
func entryDetail(raw json.RawMessage) (json.RawMessage, error) {
	if len(bytes.TrimSpace(raw)) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return json.RawMessage(`{}`), nil
	}
	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil || len(raw) > 1024 {
		return nil, kit.Invalid(detailTooLarge)
	}
	return raw, nil
}

// sameTick finds the live entry a tick or a step would repeat.
func sameTick(ctx context.Context, q store.Querier, ty types.Type, t trackRow, step *stepRow, day dates.Date) (entryRow, bool, error) {
	var (
		e   entryRow
		err error
	)
	switch {
	case step != nil:
		e, err = findLiveStepTick(ctx, q, t.ID, step.ID)
	case ty.Log == types.LogTick:
		e, err = findLiveTick(ctx, q, t.ID, day)
	default:
		return entryRow{}, false, nil
	}
	if errors.Is(err, store.ErrNotFound) {
		return entryRow{}, false, nil
	}
	if err != nil {
		return entryRow{}, false, fmt.Errorf("goals: the same tick: %w", err)
	}
	return e, true, nil
}

// say gives the event a body for webhooks when the bare wall may see the
// goal: where it was logged, never the value.
func (s *Service) say(ctx context.Context, v *view, g goalRow, e entryRow) error {
	places, err := s.series(ctx, v)
	if err != nil {
		return err
	}
	wall, err := s.bareWall(ctx)
	if err != nil {
		return err
	}
	if wall.Can(true, v.tree.thingChain(places[g.ID].SeriesID, g.ContainerID)...) {
		kit.Says(ctx, loggedSaying{GoalID: g.ID, TrackID: e.TrackID, On: kit.Date(e.OnDate)})
	}
	return nil
}

// entryAnswer is an entry as the writer reads it back.
func (s *Service) entryAnswer(ctx context.Context, v *view, g goalRow, e entryRow) (*entryOutput, error) {
	edited, err := s.editedIDs(ctx, []entryRow{e})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &entryOutput{Body: presentEntry(v.who, e, g, rolesOf(v), edited[e.ID], false)}, nil
}

type changeEntryInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The entry's id."`
	Body wire.GoalEntryInput
}

func (s *Service) updateGoalEntry(ctx context.Context, in *changeEntryInput) (*entryOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var (
		g    goalRow
		made entryRow
	)
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var err error
		g, made, err = s.changeEntry(ctx, tx, v, in.ID, in.Body)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := s.say(ctx, v, g, made); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.entryAnswer(ctx, v, g, made)
}

// changeEntry is update-goal-entry's find, rule, state and write.
func (s *Service) changeEntry(ctx context.Context, tx store.Tx, v *view, id int64, in wire.GoalEntryInput) (goalRow, entryRow, error) {
	found, err := s.findEntry(ctx, tx, v, id)
	if err != nil {
		return goalRow{}, entryRow{}, err
	}
	g, old := found.goal, found.entry
	personID := int64(0)
	if in.PersonID != nil {
		personID = *in.PersonID
	}
	changedBy, err := s.mayChangeEntry(ctx, old, personID)
	if err != nil {
		return g, old, err
	}
	if isClosed(g) {
		return g, old, kit.Refuse(putAwayGoal)
	}
	if old.VoidedAt != nil {
		return g, old, kit.Refuse(alreadyRemoved)
	}
	if in.TrackID != nil && *in.TrackID != old.TrackID ||
		in.StepID != nil && (old.StepID == nil || *in.StepID != *old.StepID) {
		return g, old, kit.Invalid(removeAndLogAgain)
	}
	ty := s.types.For(g.TypeKey, score.Shape(g.Shape))
	next := old
	if in.On != nil {
		if next.OnDate, err = kit.ParseDate("on", *in.On); err != nil {
			return g, old, err
		}
	}
	if err := checkDay(g, v.today, next.OnDate); err != nil {
		return g, old, err
	}
	if next.ValueMilli, err = entryValue(g, ty, in.ValueMilli); err != nil {
		return g, old, err
	}
	next.Note = in.Note
	if len(bytes.TrimSpace(in.Detail)) > 0 {
		if next.Detail, err = entryDetail(in.Detail); err != nil {
			return g, old, err
		}
	}
	if next.OnDate != old.OnDate && ty.Log == types.LogTick && next.StepID == nil {
		if _, err := lockTrack(ctx, tx, found.track.ID); err != nil {
			return g, old, fmt.Errorf("goals: lock track %d: %w", found.track.ID, err)
		}
		if other, ok, err := sameTick(ctx, tx, ty, found.track, nil, next.OnDate); err != nil {
			return g, old, err
		} else if ok && other.ID != old.ID {
			return g, old, kit.Refuse(dayAlreadyHasOne)
		}
	}
	if sameEntry(old, next) {
		return g, old, nil
	}
	at := s.deps.Clock.Now()
	made, err := updateEntry(ctx, tx, next, at)
	if err != nil {
		return g, old, fmt.Errorf("goals: change entry %d: %w", id, err)
	}
	_, err = createEntryEdit(ctx, tx, entryEditRow{
		EntryID: id, Action: actionEdit,
		OldOnDate: old.OnDate, NewOnDate: made.OnDate,
		OldValueMilli: &old.ValueMilli, NewValueMilli: &made.ValueMilli,
		OldNote: &old.Note, NewNote: &made.Note,
		OldDetail: orEmptyObject(old.Detail), NewDetail: orEmptyObject(made.Detail),
		ChangedByID: &changedBy,
	}, at)
	if err != nil {
		return g, old, fmt.Errorf("goals: record the change to entry %d: %w", id, err)
	}
	return g, made, nil
}

// sameEntry reports whether two versions of an entry say the same thing.
func sameEntry(a, b entryRow) bool {
	return a.OnDate == b.OnDate && a.ValueMilli == b.ValueMilli && a.Note == b.Note && sameJSON(a.Detail, b.Detail)
}

// sameJSON reports whether two JSON objects hold the same thing, whatever
// their spacing and key order.
func sameJSON(a, b json.RawMessage) bool {
	var x, y any
	if json.Unmarshal(orEmptyObject(a), &x) != nil || json.Unmarshal(orEmptyObject(b), &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}

// orEmptyObject is a detail, or {} when it holds none.
func orEmptyObject(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return json.RawMessage(`{}`)
	}
	return raw
}

type deleteEntryInput struct {
	ID       int64 `path:"id" minimum:"1" doc:"The entry's id."`
	PersonID int64 `query:"personId" minimum:"1" doc:"Who the removal is for, when a parent removes for someone else."`
}

func (s *Service) deleteGoalEntry(ctx context.Context, in *deleteEntryInput) (*struct{}, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	var g goalRow
	var e entryRow
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		found, err := s.findEntry(ctx, tx, v, in.ID)
		if err != nil {
			return err
		}
		g, e = found.goal, found.entry
		changedBy, err := s.mayChangeEntry(ctx, e, in.PersonID)
		if err != nil {
			return err
		}
		if e.VoidedAt != nil {
			return nil
		}
		if isClosed(g) {
			return kit.Refuse(putAwayGoal)
		}
		at := s.deps.Clock.Now()
		if e, err = voidEntry(ctx, tx, in.ID, at); err != nil {
			return fmt.Errorf("goals: remove entry %d: %w", in.ID, err)
		}
		_, err = createEntryEdit(ctx, tx, entryEditRow{EntryID: in.ID, Action: actionRemove, ChangedByID: &changedBy}, at)
		if err != nil {
			return fmt.Errorf("goals: record the removal of entry %d: %w", in.ID, err)
		}
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := s.say(ctx, v, g, e); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return nil, nil
}

type entryEditsOutput struct {
	Body wire.GoalEntryEditList
}

func (s *Service) listGoalEntryEdits(ctx context.Context, in *kit.IDPath) (*entryEditsOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if _, err := s.findEntry(ctx, s.deps.DB, v, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	rows, err := listEntryEdits(ctx, s.deps.DB, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: edits of entry %d: %w", in.ID, err))
	}
	out := wire.GoalEntryEditList{Edits: make([]wire.GoalEntryEdit, 0, len(rows))}
	for i := range rows {
		out.Edits = append(out.Edits, presentEntryEdit(rows[i]))
	}
	return &entryEditsOutput{Body: out}, nil
}
