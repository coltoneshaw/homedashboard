package goals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/quantity"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// "Do again" makes the next goal of a series from a goal that has an end
// date: the same definition, people and steps, one track for each owner with
// the same target, starting the day after the old one is due. The old goal is
// not closed by it, and no visibility rule is written, because the new goal is
// in the old one's series.

const (
	sentenceNoEnd       = "It has no end date, so it just runs on."
	sentenceRepeatShut  = "An archived goal cannot be done again."
	sentenceRepeatTrack = "Pick a number this goal has."
)

func (s *Service) registerRepeat(api huma.API) {
	huma.Register(api, kit.Op("create-goal-repeat", http.MethodPost, "/goals/{id}/repeat",
		"Do a goal again", tag, auth.CapParent,
		kit.Status(http.StatusCreated), kit.Tells("goal.changed", "goals", "todos", "calendar"),
		kit.Describe("Makes the next goal of the series: the same goal over the same length again, from the day "+
			"after this one ends. The old goal is closed with its real outcome by its own call.")), s.createRepeat)
}

type repeatInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The goal to do again."`
	Body wire.GoalRepeatInput
}

func (s *Service) createRepeat(ctx context.Context, in *repeatInput) (*goalDetailOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	at := s.deps.Clock.Now()
	var id int64
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		old, err := s.findGoalLocked(ctx, tx, v, in.ID)
		if err != nil {
			return err
		}
		next, err := s.stateRepeat(ctx, tx, v, old, in.Body)
		if err != nil {
			return err
		}
		made, err := createGoal(ctx, tx, next, at)
		if err != nil {
			if errors.Is(err, store.ErrReferenced) {
				return kit.Invalid("Pick people who are in the family.")
			}
			if errors.Is(err, store.ErrConflict) {
				return kit.Refuse(sentenceHasNext)
			}
			return err
		}
		id = made.Goal.ID
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.answerGoal(ctx, id)
}

// stateRepeat makes the rows of the goal that follows old, or refuses.
func (s *Service) stateRepeat(ctx context.Context, tx store.Tx, v *view, old goalRow, in wire.GoalRepeatInput) (newGoal, error) {
	switch {
	case old.ArchivedAt != nil:
		return newGoal{}, kit.Refuse(sentenceRepeatShut)
	case old.DueOn.IsZero():
		return newGoal{}, kit.Refuse(sentenceNoEnd)
	}
	live, err := s.hasLiveNext(ctx, tx, old.ID)
	if err != nil {
		return newGoal{}, err
	}
	if live {
		return newGoal{}, kit.Refuse(sentenceHasNext)
	}
	containerID, err := s.repeatContainer(ctx, v, old, in.ContainerID, in.IsSeenByMoreAccepted)
	if err != nil {
		return newGoal{}, err
	}
	start := old.DueOn.AddDays(1)
	due, err := repeatDue(old, in.DueOn)
	if err != nil {
		return newGoal{}, err
	}

	st, err := s.readStored(ctx, tx, old)
	if err != nil {
		return newGoal{}, err
	}
	typ := s.types.For(old.TypeKey, score.Shape(old.Shape))
	row := old
	row.ID, row.ContainerID, row.StartOn, row.DueOn = 0, containerID, start, due
	row.ClosedOn, row.Outcome, row.ArchivedAt, row.StreakFromOn = dates.Date{}, "", nil, dates.Date{}
	row.ContinuesGoalID, row.ContinuesKind = kit.Ptr(old.ID), kindRepeat
	row.CreatedByID = nil
	if v.who.PersonID != 0 {
		row.CreatedByID = kit.Ptr(v.who.PersonID)
	}

	out := newGoal{Goal: row}
	for _, p := range st.people {
		if p.LeftOn.IsZero() {
			out.People = append(out.People, newGoalPerson{PersonID: p.PersonID, Role: p.Role, Note: p.Note})
		}
	}
	live2 := slices.DeleteFunc(slices.Clone(st.tracks), func(t trackRow) bool { return !t.EndedOn.IsZero() })
	trackIDs := make([]int64, len(live2))
	for i := range live2 {
		trackIDs[i] = live2[i].ID
	}
	entries, err := listLiveEntries(ctx, tx, trackIDs)
	if err != nil {
		return newGoal{}, fmt.Errorf("goals: repeat goal %d: %w", old.ID, err)
	}
	targets, err := repeatTargets(live2, in.Targets)
	if err != nil {
		return newGoal{}, err
	}
	differs := false
	for i := range live2 {
		t := &live2[i]
		nt := newTrack{PersonID: t.PersonID, Target: t.TargetMilli, Floor: t.FloorMilli, SortOrder: t.SortOrder}
		if sent, ok := targets[personKey(t.PersonID)]; ok {
			if t.TargetMilli == nil || *t.TargetMilli != sent {
				differs = true
			}
			nt.Target = kit.Ptr(sent)
		}
		if old.Shape == string(score.ShapeLevel) {
			nt.Start = t.StartMilli
			for j := len(entries) - 1; j >= 0; j-- {
				if entries[j].TrackID == t.ID {
					nt.Start = kit.Ptr(entries[j].ValueMilli)
					break
				}
			}
		}
		if nt.Target != nil && old.Shape == string(score.ShapeTotal) && *nt.Target <= 0 {
			return newGoal{}, kit.Invalid("The amount to reach has to be more than nothing.")
		}
		out.Tracks = append(out.Tracks, nt)
	}
	for i := range st.steps {
		step := &st.steps[i]
		ns := newStep{Title: step.Title, SortOrder: step.SortOrder, IsGate: step.IsGate}
		shift := start.Sub(old.StartOn)
		if !step.WeekOf.IsZero() {
			ns.WeekOf = step.WeekOf.AddDays((shift + 3) / 7 * 7)
		}
		if !step.DueOn.IsZero() {
			ns.DueOn = step.DueOn.AddDays(shift)
		}
		out.Steps = append(out.Steps, ns)
	}

	keep := v.set.KeepStreaks && !differs
	if in.IsStreakKept != nil {
		keep = *in.IsStreakKept
	}
	if !keep {
		out.Goal.StreakFromOn = start
	}
	if err := goalRules(out); err != nil {
		return newGoal{}, err
	}
	if err := validDefinition(v, out, typ); err != nil {
		return newGoal{}, err
	}
	return out, nil
}

// repeatContainer is where the goal that follows old goes.
func (s *Service) repeatContainer(ctx context.Context, v *view, old goalRow, named *int64, accepted bool) (int64, error) {
	if named == nil {
		if _, away := v.tree.PutAwayOn(old.ContainerID); away {
			return 0, kit.Invalid(sentenceNeedPlace)
		}
		return old.ContainerID, nil
	}
	if _, err := v.container(*named); err != nil {
		return 0, err
	}
	if *named != old.ContainerID {
		// Never to show the series to more people than saw it without a yes.
		if err := s.mayMoveGoal(ctx, v, old, *named, accepted); err != nil {
			return 0, err
		}
	}
	if err := notPutAway(v.tree, *named); err != nil {
		return 0, err
	}
	return *named, nil
}

// repeatDue is the end of the goal that follows old: the day sent, or the
// same length on. A run of whole months moves on by as many months, so a
// calendar year becomes the next one.
func repeatDue(old goalRow, sent *string) (dates.Date, error) {
	start := old.DueOn.AddDays(1)
	if sent != nil && *sent != "" {
		due, err := parseDay(sent, "the end")
		if err != nil {
			return dates.Date{}, err
		}
		if due.Before(start) {
			return dates.Date{}, kit.Invalid("The end is before the start.")
		}
		return due, nil
	}
	if old.StartOn.Day == 1 && old.DueOn == old.DueOn.MonthEnd() {
		months := (old.DueOn.Year-old.StartOn.Year)*12 + int(old.DueOn.Month) - int(old.StartOn.Month) + 1
		return start.MonthStart().AddMonths(months - 1).MonthEnd(), nil
	}
	return start.AddDays(old.DueOn.Sub(old.StartOn)), nil
}

// personKey is a track's person as a map key; 0 is the shared number.
func personKey(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

// repeatTargets matches the targets sent to the tracks, by person.
func repeatTargets(tracks []trackRow, sent []wire.GoalRepeatTarget) (map[int64]quantity.Quantity, error) {
	out := map[int64]quantity.Quantity{}
	for _, t := range sent {
		key := personKey(t.PersonID)
		if _, again := out[key]; again {
			return nil, kit.Invalid("Each number is given once.")
		}
		if !slices.ContainsFunc(tracks, func(tr trackRow) bool { return personKey(tr.PersonID) == key }) {
			return nil, kit.Invalid(sentenceRepeatTrack)
		}
		out[key] = quantity.Quantity(t.TargetMilli)
	}
	return out, nil
}
