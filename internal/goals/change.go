package goals

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Changing a goal (07 section 5.3, update-goal). The handler sorts every
// difference between what was sent and what is stored into one of four kinds
// (see the table in the phase 5 document, P5.5) and writes only what its kind
// allows. It never rewrites an entry or an earlier revision: the kernel
// unwinds revisions, so a day before a change scores as it did.

// The sentences a change answers with.
const (
	sentenceReplace    = "That changes what kind of goal this is. Use \"Change what kind of goal this is\" instead."
	sentenceNeedReason = "Say why, and from which day, this changes."
	sentenceNeedWhy    = "Say why this changes."
	sentenceClosed     = "This goal is closed. Bring it back to change it."
	sentenceArchived   = "This goal is archived. Restore it to change it."
	sentenceBeforeLast = "That day is before an earlier change to the same thing."
	sentenceBeforeGoal = "That day is before this goal started."
	sentencePart       = "To change someone's part, take them off the goal and put them back."
)

// sameQuantity reports whether two optional amounts are the same.
func sameQuantity(a, b *quantity.Quantity) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

// changes is what one update-goal found different, sorted by kind.
type changes struct {
	dated   []revisionRow // each with its old and new value; effective day and reason filled later
	history []revisionRow
}

// changeable says why a goal cannot be changed, when it cannot.
func (g goalRow) changeable() error {
	switch {
	case g.ArchivedAt != nil:
		return kit.Refuse(sentenceArchived)
	case !g.ClosedOn.IsZero():
		return kit.Refuse(sentenceClosed)
	}
	return nil
}

// refusedAs turns what a type's CanBecome says into a 422 with its sentence.
func refusedAs(err error) error {
	var r *types.RefusedError
	if errors.As(err, &r) {
		return kit.Invalid(r.Sentence)
	}
	return err
}

// stored is the goal as a change finds it stored.
type stored struct {
	row    goalRow
	people []goalPersonRow
	tracks []trackRow // every track, ended ones included
	steps  []stepRow  // live steps
	revs   []revisionRow
}

func (s *Service) readStored(ctx context.Context, q store.Querier, row goalRow) (stored, error) {
	ids := []int64{row.ID}
	people, err := listGoalPeople(ctx, q, ids)
	if err != nil {
		return stored{}, fmt.Errorf("goals: read goal %d: %w", row.ID, err)
	}
	tracks, err := listTracks(ctx, q, ids)
	if err != nil {
		return stored{}, fmt.Errorf("goals: read goal %d: %w", row.ID, err)
	}
	steps, err := listSteps(ctx, q, ids)
	if err != nil {
		return stored{}, fmt.Errorf("goals: read goal %d: %w", row.ID, err)
	}
	revs, err := listRevisions(ctx, q, ids)
	if err != nil {
		return stored{}, fmt.Errorf("goals: read goal %d: %w", row.ID, err)
	}
	live := slices.DeleteFunc(steps, func(st stepRow) bool { return st.RemovedAt != nil })
	return stored{row: row, people: people, tracks: tracks, steps: live, revs: revs}, nil
}

// asSent fills what a change leaves out from what is stored, so a form that
// sends less than the whole does not change what it did not mention.
func asSent(in wire.GoalInput, cur goalRow) wire.GoalInput {
	if in.Unit == nil {
		in.Unit = &wire.GoalUnit{
			Kind: cur.UnitKind, Label: cur.UnitLabel, Decimals: cur.Decimals, StepMilli: int64(cur.StepMilli),
		}
	}
	if in.Rhythm == "" {
		in.Rhythm = cur.Rhythm
	}
	if in.Aggregate == "" {
		in.Aggregate = cur.Aggregate
	}
	return in
}

// sortChanges finds every difference between the stored goal and the one stated and
// sorts it. It writes nothing. A replacement is refused here.
func (s *Service) sortChanges(v *view, st stored, now newGoal, oldTyp types.Type) (changes, error) {
	cur, was := st.row, now.Goal
	var out changes
	if cur.Shape != was.Shape || cur.UnitKind != was.UnitKind || cur.Direction != was.Direction ||
		cur.Aggregate != was.Aggregate || cur.Counting != was.Counting || cur.Audience != was.Audience ||
		(cur.Tracking != was.Tracking && cur.Shape == string(score.ShapeLevel)) {
		return out, kit.Invalid(sentenceReplace)
	}
	text := func(field, was, now string) revisionRow {
		return revisionRow{Field: field, OldText: was, NewText: now}
	}
	if cur.TypeKey != was.TypeKey {
		newTyp, _ := s.types.Get(was.TypeKey)
		d, err := definitionOf(cur, st.steps, oldTyp, v)
		if err != nil {
			return out, err
		}
		if err := refusedAs(types.CanBecome(oldTyp, newTyp, d)); err != nil {
			return out, err
		}
		out.history = append(out.history, text("type_key", cur.TypeKey, was.TypeKey))
	}
	if cur.Tracking != was.Tracking {
		out.history = append(out.history, text("tracking", cur.Tracking, was.Tracking))
	}
	if cur.StartOn != was.StartOn {
		out.dated = append(out.dated, revisionRow{Field: "start_on", OldDate: cur.StartOn, NewDate: was.StartOn})
	}
	if cur.DueOn != was.DueOn {
		out.dated = append(out.dated, revisionRow{Field: "due_on", OldDate: cur.DueOn, NewDate: was.DueOn})
	}
	if cur.Period != was.Period {
		out.dated = append(out.dated, text("period", cur.Period, was.Period))
	}
	if cur.Weekdays != was.Weekdays {
		out.dated = append(out.dated, revisionRow{Field: "weekdays", OldMask: cur.Weekdays, NewMask: was.Weekdays})
	}
	if cur.Frame != was.Frame {
		out.dated = append(out.dated, text("frame", cur.Frame, was.Frame))
	}
	if cur.Rhythm != was.Rhythm {
		out.dated = append(out.dated, text("rhythm", cur.Rhythm, was.Rhythm))
	}
	if cur.IsCatchUp != was.IsCatchUp {
		out.dated = append(out.dated, text("is_catch_up", onOff(cur.IsCatchUp), onOff(was.IsCatchUp)))
	}
	if cur.ContainerID != was.ContainerID {
		out.dated = append(out.dated, revisionRow{
			Field: "container_id", OldContainerID: kit.Ptr(cur.ContainerID), NewContainerID: kit.Ptr(was.ContainerID),
		})
	}
	return out, nil
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

// numberChanges are the dated changes of the numbers of the tracks both the
// stored goal and the stated one have.
func numberChanges(st stored, now newGoal) []revisionRow {
	var out []revisionRow
	for _, want := range now.Tracks {
		var have *trackRow
		for i := range st.tracks {
			t := &st.tracks[i]
			if t.EndedOn.IsZero() && samePerson(t.PersonID, want.PersonID) {
				have = t
			}
		}
		if have == nil {
			continue
		}
		for _, f := range []struct {
			field    string
			old, new *quantity.Quantity
		}{
			{"target_milli", have.TargetMilli, want.Target},
			{"start_milli", have.StartMilli, want.Start},
			{"floor_milli", have.FloorMilli, want.Floor},
		} {
			if !sameQuantity(f.old, f.new) {
				out = append(out, revisionRow{TrackID: &have.ID, Field: f.field, OldMilli: f.old, NewMilli: f.new})
			}
		}
	}
	return out
}

// checkEffective holds the day a dated change takes effect: not before the
// goal started, nor before the latest change of the same thing.
func checkEffective(st stored, r revisionRow, on dates.Date) error {
	if on.Before(st.row.StartOn) {
		return kit.Invalid(sentenceBeforeGoal)
	}
	for i := range st.revs {
		p := &st.revs[i]
		same := p.Field == r.Field && ((p.TrackID == nil) == (r.TrackID == nil)) &&
			(p.TrackID == nil || *p.TrackID == *r.TrackID)
		if same && on.Before(p.EffectiveOn) {
			return kit.Invalid(sentenceBeforeLast)
		}
	}
	return nil
}

func (s *Service) updateGoal(ctx context.Context, in *updateGoalInput) (*goalDetailOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	at := s.deps.Clock.Now()
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		row, err := s.findGoalLocked(ctx, tx, v, in.ID)
		if err != nil {
			return err
		}
		return s.changeGoal(ctx, tx, v, row, in.Body, at)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.answerGoal(ctx, in.ID)
}

// changeGoal writes one update-goal in the transaction tx is.
func (s *Service) changeGoal(ctx context.Context, tx store.Tx, v *view, row goalRow, sent wire.GoalInput, at time.Time) error {
	if err := row.changeable(); err != nil {
		return err
	}
	st, err := s.readStored(ctx, tx, row)
	if err != nil {
		return err
	}
	in := asSent(sent, row)
	containerID := row.ContainerID
	if in.ContainerID != nil {
		containerID = *in.ContainerID
	}
	now, err := s.stateGoal(v, in, containerID, true)
	if err != nil {
		return err
	}
	oldTyp := s.types.For(row.TypeKey, score.Shape(row.Shape))
	found, err := s.sortChanges(v, st, now, oldTyp)
	if err != nil {
		return err
	}
	if row.ContainerID != containerID {
		if err := s.mayMoveGoal(ctx, v, row, containerID, in.IsSeenByMoreAccepted); err != nil {
			return err
		}
	}
	effective, err := parseDay(in.EffectiveOn, "the day this takes effect")
	if err != nil {
		return err
	}
	numbers := numberChanges(st, now)
	dated := append(slices.Clone(found.dated), numbers...)
	reason := strings.TrimSpace(in.Reason)
	switch {
	case len(dated) > 0 && (reason == "" || effective.IsZero()):
		return kit.Invalid(sentenceNeedReason)
	case len(found.history) > 0 && reason == "":
		return kit.Invalid(sentenceNeedWhy)
	}
	if effective.IsZero() {
		effective = v.today
	}
	for i := range dated {
		if err := checkEffective(st, dated[i], effective); err != nil {
			return err
		}
	}
	trackingChanged := row.Tracking != now.Goal.Tracking
	if trackingChanged {
		if err := s.changeTracking(ctx, tx, v, row, now, in, effective); err != nil {
			return err
		}
	} else if err := refuseUnowned(in); err != nil {
		return err
	}

	next := row
	next.ContainerID, next.Title, next.ShortTitle, next.Why = containerID, now.Goal.Title, now.Goal.ShortTitle, now.Goal.Why
	next.TypeKey, next.StepsOrdered = now.Goal.TypeKey, now.Goal.StepsOrdered
	next.UnitLabel, next.Decimals, next.StepMilli = now.Goal.UnitLabel, now.Goal.Decimals, now.Goal.StepMilli
	next.Frame, next.StartOn, next.DueOn, next.Period = now.Goal.Frame, now.Goal.StartOn, now.Goal.DueOn, now.Goal.Period
	next.Weekdays, next.Rhythm, next.Tracking, next.IsCatchUp = now.Goal.Weekdays, now.Goal.Rhythm, now.Goal.Tracking, now.Goal.IsCatchUp
	if _, err := updateGoal(ctx, tx, next, at); err != nil {
		return fmt.Errorf("goals: change goal %d: %w", row.ID, err)
	}

	for _, r := range slices.Concat(dated, found.history) { //nolint:gocritic // rangeValCopy: each row is edited as a copy
		r.GoalID, r.EffectiveOn, r.Reason, r.ChangedByID = row.ID, effective, reason, personOrNil(v)
		if _, err := createRevision(ctx, tx, r, at); err != nil {
			return fmt.Errorf("goals: change goal %d: %w", row.ID, err)
		}
	}
	if !trackingChanged {
		if err := s.syncPeople(ctx, tx, st, now, effective, at); err != nil {
			return err
		}
	} else if err := s.syncSupporters(ctx, tx, st, now, effective, at); err != nil {
		return err
	}
	if err := s.syncSteps(ctx, tx, st, in.Steps, at); err != nil {
		return err
	}
	if err := restartStreak(ctx, tx, row, in.IsStreakKept, len(dated) > 0, effective, at); err != nil {
		return err
	}
	return nil
}

// restartStreak holds what "Start the streak again" says: not kept, the
// streak counts from the effective day; kept, any earlier restart is
// cleared.
func restartStreak(ctx context.Context, tx store.Tx, row goalRow, kept, changed bool, effective dates.Date, at time.Time) error {
	want := effective
	if kept {
		want = dates.Date{}
	}
	// A restart already in place is not moved by an edit that changed nothing dated.
	if want == row.StreakFromOn || (!kept && !changed && !row.StreakFromOn.IsZero()) {
		return nil
	}
	if _, err := setGoalStreakFrom(ctx, tx, row.ID, want, at); err != nil {
		return fmt.Errorf("goals: streak of goal %d: %w", row.ID, err)
	}
	return nil
}

func personOrNil(v *view) *int64 {
	if v.who.PersonID == 0 {
		return nil
	}
	return kit.Ptr(v.who.PersonID)
}

// mayMoveGoal holds a container move: into one that is not put away, and, as
// for a container, never to show a goal to more people than saw it without
// the parent saying yes.
func (s *Service) mayMoveGoal(ctx context.Context, v *view, row goalRow, to int64, accepted bool) error {
	if _, err := v.container(to); err != nil {
		return err
	}
	if err := notPutAway(v.tree, to); err != nil {
		return err
	}
	if accepted {
		return nil
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return err
	}
	wall, err := s.bareWall(ctx)
	if err != nil {
		return err
	}
	series := places[row.ID].SeriesID
	if !wall.Can(true, v.tree.thingChain(series, row.ContainerID)...) && wall.Can(true, v.tree.thingChain(series, to)...) {
		return kit.Refuse(sentenceMoreSeeing)
	}
	return nil
}

// syncPeople brings the goal's people and the tracks that follow them to
// what was stated. Nothing is deleted: a person who leaves has left_on set
// and their track ended; putting them back clears both and reopens the same
// track. Numbers of a track that stays are written as dated revisions by the
// caller; here they are only copied onto the row.
func (s *Service) syncPeople(ctx context.Context, tx store.Tx, st stored, now newGoal, effective dates.Date, at time.Time) error {
	if err := s.syncPersonRows(ctx, tx, st, now, effective, at, true); err != nil {
		return err
	}
	goalID := st.row.ID
	tracks, err := listTracks(ctx, tx, []int64{goalID})
	if err != nil {
		return fmt.Errorf("goals: change goal %d: %w", goalID, err)
	}
	for _, want := range now.Tracks {
		var live, ended *trackRow
		for i := range tracks {
			t := &tracks[i]
			if !samePerson(t.PersonID, want.PersonID) {
				continue
			}
			if t.EndedOn.IsZero() {
				live = t
			} else if ended == nil || t.ID > ended.ID {
				ended = t
			}
		}
		switch {
		case live != nil:
			live.TargetMilli, live.StartMilli, live.FloorMilli, live.SortOrder = want.Target, want.Start, want.Floor, want.SortOrder
			if _, err := updateTrack(ctx, tx, *live, at); err != nil {
				return fmt.Errorf("goals: change goal %d: %w", goalID, err)
			}
		case ended != nil:
			ended.TargetMilli, ended.StartMilli, ended.FloorMilli, ended.SortOrder = want.Target, want.Start, want.Floor, want.SortOrder
			if _, err := updateTrack(ctx, tx, *ended, at); err != nil {
				return fmt.Errorf("goals: change goal %d: %w", goalID, err)
			}
			if _, err := reopenTrack(ctx, tx, ended.ID, at); err != nil {
				return fmt.Errorf("goals: change goal %d: %w", goalID, err)
			}
		default:
			if _, err := insertTrack(ctx, tx, trackRow{
				GoalID: goalID, PersonID: want.PersonID, StartMilli: want.Start, TargetMilli: want.Target,
				FloorMilli: want.Floor, SortOrder: want.SortOrder,
			}, at); err != nil {
				return fmt.Errorf("goals: change goal %d: %w", goalID, err)
			}
		}
	}
	for i := range tracks {
		t := &tracks[i]
		if !t.EndedOn.IsZero() || t.PersonID == nil {
			continue
		}
		if !slices.ContainsFunc(now.Tracks, func(w newTrack) bool { return samePerson(w.PersonID, t.PersonID) }) {
			if _, err := endTrack(ctx, tx, t.ID, effective, at); err != nil {
				return fmt.Errorf("goals: change goal %d: %w", goalID, err)
			}
		}
	}
	return nil
}

// syncSupporters is syncPeople's half for a change that moves the tracks
// itself.
func (s *Service) syncSupporters(ctx context.Context, tx store.Tx, st stored, now newGoal, effective dates.Date, at time.Time) error {
	return s.syncPersonRows(ctx, tx, st, now, effective, at, false)
}

// syncPersonRows writes the goal_people rows the input asks for: people
// added, people off (left_on), people back (left_on cleared) and notes.
// Whether owners are touched is owners.
func (s *Service) syncPersonRows(ctx context.Context, tx store.Tx, st stored, now newGoal, effective dates.Date, at time.Time, owners bool) error {
	goalID := st.row.ID
	wanted := map[int64]newGoalPerson{}
	for _, p := range now.People {
		wanted[p.PersonID] = p
	}
	have := map[int64]goalPersonRow{}
	for _, p := range st.people {
		have[p.PersonID] = p
	}
	for _, p := range now.People {
		if p.Role == roleOwner && !owners {
			continue
		}
		cur, ok := have[p.PersonID]
		switch {
		case !ok:
			if _, err := insertGoalPerson(ctx, tx, goalPersonRow{GoalID: goalID, PersonID: p.PersonID, Role: p.Role, Note: p.Note}, at); err != nil {
				if errors.Is(err, store.ErrReferenced) {
					return kit.Invalid("Pick people who are in the family.")
				}
				return fmt.Errorf("goals: change goal %d: %w", goalID, err)
			}
			continue
		case cur.Role != p.Role:
			return kit.Invalid(sentencePart)
		}
		if !cur.LeftOn.IsZero() {
			if _, err := setGoalPersonLeft(ctx, tx, goalID, p.PersonID, dates.Date{}, at); err != nil {
				return fmt.Errorf("goals: change goal %d: %w", goalID, err)
			}
		}
		if cur.Note != p.Note {
			if _, err := setGoalPersonNote(ctx, tx, goalID, p.PersonID, p.Note, at); err != nil {
				return fmt.Errorf("goals: change goal %d: %w", goalID, err)
			}
		}
	}
	for _, cur := range st.people {
		if _, still := wanted[cur.PersonID]; still || !cur.LeftOn.IsZero() || (cur.Role == roleOwner && !owners) {
			continue
		}
		if _, err := setGoalPersonLeft(ctx, tx, goalID, cur.PersonID, effective, at); err != nil {
			return fmt.Errorf("goals: change goal %d: %w", goalID, err)
		}
	}
	return nil
}

// syncSteps brings a list's steps to what was sent: a step with its id is
// kept and changed, one without is added, one left out is taken off.
func (s *Service) syncSteps(ctx context.Context, tx store.Tx, st stored, sent []wire.GoalStepInput, at time.Time) error {
	if st.row.Shape != shapeSteps {
		return nil
	}
	have := map[int64]stepRow{}
	for i := range st.steps {
		x := st.steps[i]
		have[x.ID] = x
	}
	kept := map[int64]bool{}
	for i := range sent {
		in := &sent[i]
		weekOf, _ := parseDay(in.WeekOf, "the step's week")
		dueOn, _ := parseDay(in.DueOn, "the step's due day")
		title := strings.TrimSpace(in.Title)
		if in.ID == nil {
			if _, err := insertStep(ctx, tx, stepRow{
				GoalID: st.row.ID, Title: title, SortOrder: i + 1, WeekOf: weekOf, DueOn: dueOn, IsGate: in.IsGate,
			}, at); err != nil {
				return fmt.Errorf("goals: change goal %d: %w", st.row.ID, err)
			}
			continue
		}
		cur, ok := have[*in.ID]
		if !ok {
			return kit.Invalid("That step is not on this goal.")
		}
		kept[cur.ID] = true
		cur.Title, cur.SortOrder, cur.WeekOf, cur.DueOn, cur.IsGate = title, i+1, weekOf, dueOn, in.IsGate
		if _, err := updateStep(ctx, tx, cur, at); err != nil {
			return fmt.Errorf("goals: change goal %d: %w", st.row.ID, err)
		}
	}
	for i := range st.steps {
		cur := st.steps[i]
		if kept[cur.ID] {
			continue
		}
		if _, err := removeStep(ctx, tx, cur.ID, at); err != nil {
			return fmt.Errorf("goals: change goal %d: %w", st.row.ID, err)
		}
	}
	return nil
}
