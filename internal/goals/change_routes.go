package goals

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The routes that change a goal after it is made (07 section 5.3): the
// change itself (change.go), the replacement, delete, close and reopen,
// archive and restore, and the skips and time away. Every one is a parent's
// and asks for the goal through findGoal first, so a goal that does not exist
// and one the reader may not see answer alike, before any other refusal.

const (
	sentenceNotClosed    = "This goal is not closed."
	sentenceAlreadyShut  = "This goal is closed already."
	sentenceHasNext      = "A goal already takes this one's place."
	sentenceNotArchived  = "This goal is not archived."
	sentenceNeedPlace    = "Say which container to bring it back into."
	sentenceReplaceNoSee = "A replacement is seen by whoever sees the goal it replaces."
	sentenceNoWindow     = "This goal has no week or month to skip."
	sentenceNotOwner     = "Only someone this goal is for can have their own week skipped."
	sentenceSkipped      = "That one is skipped already."
	sentenceAwayTwice    = "They are away already for some of those days."
	sentenceAwayLong     = "Time away is 366 days at most."
	sentenceAwayOrder    = "The last day is before the first."
	sentenceNotPerson    = "Pick someone who is in the family."
)

// registerGoalChanges registers the routes that change a goal.
func (s *Service) registerGoalChanges(api huma.API) {
	tells := kit.Tells("goal.changed", "goals", "todos", "calendar")
	huma.Register(api, kit.Op("update-goal", http.MethodPut, "/goals/{id}",
		"Change a goal", tag, auth.CapParent, tells,
		kit.Describe("The whole input again. What was said before a change keeps being scored as it was: a change of a "+
			"number or a day needs a reason and the day it takes effect. A different kind of goal is a replacement.")),
		s.updateGoal)
	huma.Register(api, kit.Op("create-goal-replacement", http.MethodPost, "/goals/{id}/replacement",
		"Change what kind of goal this is", tag, auth.CapParent,
		kit.Status(http.StatusCreated), tells,
		kit.Describe("Closes the goal as replaced and makes a new one that continues it, in the same container and "+
			"seen by the same people. No entry is copied.")), s.createReplacement)
	huma.Register(api, kit.Op("delete-goal", http.MethodDelete, "/goals/{id}",
		"Remove a goal made by mistake", tag, auth.CapParent,
		kit.Status(http.StatusNoContent), tells,
		kit.Describe("Only a goal with no entry, voided ones included, that no other goal continues.")), s.deleteGoal)
	huma.Register(api, kit.Op("close-goal", http.MethodPut, "/goals/{id}/outcome",
		"Close a goal", tag, auth.CapParent, tells,
		kit.Describe("Closes it today with an outcome.")), s.closeGoal)
	huma.Register(api, kit.Op("reopen-goal", http.MethodDelete, "/goals/{id}/outcome",
		"Reopen a goal", tag, auth.CapParent, tells,
		kit.Describe("Clears the outcome. A goal whose container is put away is brought back into the one named by "+
			"containerId.")), s.reopenGoal)
	huma.Register(api, kit.Op("archive-goal", http.MethodPut, "/goals/{id}/archive",
		"Archive a goal", tag, auth.CapParent, tells,
		kit.Describe("Takes it out of every list. It keeps its entries and can be restored.")), s.archiveGoal)
	huma.Register(api, kit.Op("restore-goal", http.MethodDelete, "/goals/{id}/archive",
		"Restore an archived goal", tag, auth.CapParent, tells,
		kit.Describe("Brings an archived goal back.")), s.restoreGoal)

	skipTells := kit.Tells("goal.changed", "goals", "todos")
	huma.Register(api, kit.Op("list-goal-skips", http.MethodGet, "/goal-skips",
		"The skips of a goal", tag, auth.CapWall,
		kit.Describe("The skips and pauses of one goal the reader may see, oldest first.")), s.listGoalSkips)
	huma.Register(api, kit.Op("create-goal-skip", http.MethodPost, "/goal-skips",
		"Skip a week", tag, auth.CapParent, kit.Status(http.StatusCreated), skipTells,
		kit.Describe("Skips the window that holds a day: past, running or to come. The server works out the window.")),
		s.createGoalSkip)
	huma.Register(api, kit.Op("delete-goal-skip", http.MethodDelete, "/goal-skips/{id}",
		"Undo a skip", tag, auth.CapParent, kit.Status(http.StatusNoContent), skipTells,
		kit.Describe("Removes a skip or a pause. Time away is not found here.")), s.deleteGoalSkip)
	huma.Register(api, kit.Op("list-goal-away", http.MethodGet, "/goal-away",
		"Time away", tag, auth.CapWall,
		kit.Describe("Every run of time away, a person's or the household's, oldest first.")), s.listGoalAway)
	huma.Register(api, kit.Op("create-goal-away", http.MethodPost, "/goal-away",
		"Set time away", tag, auth.CapParent, kit.Status(http.StatusCreated), skipTells,
		kit.Describe("Pauses every goal of a person, or of the household, for a run of days.")), s.createGoalAway)
	huma.Register(api, kit.Op("delete-goal-away", http.MethodDelete, "/goal-away/{id}",
		"Undo time away", tag, auth.CapParent, kit.Status(http.StatusNoContent), skipTells,
		kit.Describe("Removes a run of time away.")), s.deleteGoalAway)
}

type updateGoalInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The goal's id."`
	Body wire.GoalInput
}

type goalIDInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The goal's id."`
}

// shut says the goal is closed or archived, for the writes that need it open.
func (g goalRow) shut() error { return g.changeable() }

type replacementInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The goal being replaced."`
	Body wire.GoalInput
}

func (s *Service) createReplacement(ctx context.Context, in *replacementInput) (*goalDetailOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if in.Body.SeenBy != nil {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid(sentenceReplaceNoSee))
	}
	at := s.deps.Clock.Now()
	var id int64
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		old, err := s.findGoalLocked(ctx, tx, v, in.ID)
		if err != nil {
			return err
		}
		if err := old.shut(); err != nil {
			return err
		}
		stated, err := s.stateGoal(v, in.Body, old.ContainerID, false)
		if err != nil {
			return err
		}
		stated.Goal.ContinuesGoalID, stated.Goal.ContinuesKind = &old.ID, kindReplacement
		if _, err := setGoalOutcome(ctx, tx, old.ID, v.today, "replaced", at); err != nil {
			return fmt.Errorf("goals: replace goal %d: %w", old.ID, err)
		}
		made, err := createGoal(ctx, tx, stated, at)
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

// hasLiveNext reports whether a live goal continues this one.
func (s *Service) hasLiveNext(ctx context.Context, q store.Querier, id int64) (bool, error) {
	links, err := listGoalLinks(ctx, q)
	if err != nil {
		return false, fmt.Errorf("goals: goal %d: %w", id, err)
	}
	for _, l := range links {
		if l.ContinuesGoalID != nil && *l.ContinuesGoalID == id && l.ArchivedAt == nil {
			return true, nil
		}
	}
	return false, nil
}

func (s *Service) deleteGoal(ctx context.Context, in *goalIDInput) (*struct{}, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	at := s.deps.Clock.Now()
	var root *int64
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		row, err := s.findGoalLocked(ctx, tx, v, in.ID)
		if err != nil {
			return err
		}
		n, err := countEntries(ctx, tx, row.ID)
		if err != nil {
			return fmt.Errorf("goals: delete goal %d: %w", row.ID, err)
		}
		if n > 0 {
			return kit.Refuse(sentenceUsed)
		}
		if err := kit.When(deleteGoal(ctx, tx, row.ID), store.ErrReferenced, sentenceUsed); err != nil {
			return err
		}
		if row.ContinuesGoalID == nil {
			root = &row.ID
			return nil
		}
		// Removing a replacement gives the goal it closed back.
		if row.ContinuesKind == kindReplacement {
			prev, err := getGoal(ctx, tx, *row.ContinuesGoalID)
			if err != nil {
				return fmt.Errorf("goals: delete goal %d: %w", row.ID, err)
			}
			if prev.Outcome == "replaced" {
				if _, err := clearGoalOutcome(ctx, tx, prev.ID, at); err != nil {
					return fmt.Errorf("goals: delete goal %d: %w", row.ID, err)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if root != nil {
		// A series that was only this goal leaves no rule behind.
		if err := s.deps.DB.VisibilityDelete(ctx, goalThing(*root)); err != nil && !errors.Is(err, store.ErrNotFound) {
			return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: delete goal %d: %w", *root, err))
		}
	}
	return &struct{}{}, nil
}

type closeGoalInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The goal's id."`
	Body wire.GoalOutcomeInput
}

func (s *Service) closeGoal(ctx context.Context, in *closeGoalInput) (*goalDetailOutput, error) {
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
		switch {
		case row.ArchivedAt != nil:
			return kit.Refuse(sentenceArchived)
		case !row.ClosedOn.IsZero():
			return kit.Refuse(sentenceAlreadyShut)
		}
		_, err = setGoalOutcome(ctx, tx, row.ID, v.today, in.Body.Outcome, at)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.answerGoal(ctx, in.ID)
}

type reopenGoalInput struct {
	ID          int64 `path:"id" minimum:"1" doc:"The goal's id."`
	ContainerID int64 `query:"containerId" minimum:"1" doc:"Where it goes when its own container is put away."`
	IsMoreOK    bool  `query:"isSeenByMoreAccepted" doc:"Yes to a move that shows the goal to more people."`
}

func (s *Service) reopenGoal(ctx context.Context, in *reopenGoalInput) (*goalDetailOutput, error) {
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
		if row.ClosedOn.IsZero() {
			return kit.Refuse(sentenceNotClosed)
		}
		if row.Outcome == "replaced" {
			live, err := s.hasLiveNext(ctx, tx, row.ID)
			if err != nil {
				return err
			}
			if live {
				return kit.Refuse(sentenceHasNext)
			}
		}
		if _, away := v.tree.PutAwayOn(row.ContainerID); away {
			if in.ContainerID == 0 {
				return kit.Invalid(sentenceNeedPlace)
			}
			if err := s.mayMoveGoal(ctx, v, row, in.ContainerID, in.IsMoreOK); err != nil {
				return err
			}
			if _, err := createRevision(ctx, tx, revisionRow{
				GoalID: row.ID, Field: "container_id", OldContainerID: kit.Ptr(row.ContainerID),
				NewContainerID: kit.Ptr(in.ContainerID), EffectiveOn: v.today, Reason: "Brought back",
				ChangedByID: personOrNil(v),
			}, at); err != nil {
				return fmt.Errorf("goals: reopen goal %d: %w", row.ID, err)
			}
			row.ContainerID = in.ContainerID
			if _, err := updateGoal(ctx, tx, row, at); err != nil {
				return fmt.Errorf("goals: reopen goal %d: %w", row.ID, err)
			}
		}
		_, err = clearGoalOutcome(ctx, tx, row.ID, at)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.answerGoal(ctx, in.ID)
}

func (s *Service) archiveGoal(ctx context.Context, in *goalIDInput) (*goalDetailOutput, error) {
	return s.setArchived(ctx, in.ID, true)
}

func (s *Service) restoreGoal(ctx context.Context, in *goalIDInput) (*goalDetailOutput, error) {
	return s.setArchived(ctx, in.ID, false)
}

func (s *Service) setArchived(ctx context.Context, id int64, archive bool) (*goalDetailOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	at := s.deps.Clock.Now()
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		row, err := s.findGoalLocked(ctx, tx, v, id)
		if err != nil {
			return err
		}
		switch {
		case archive && row.ArchivedAt != nil:
			return kit.Refuse(sentenceArchived)
		case !archive && row.ArchivedAt == nil:
			return kit.Refuse(sentenceNotArchived)
		}
		var when *time.Time
		if archive {
			when = &at
		} else if live, err := s.hasLiveNext(ctx, tx, row.ID); err != nil {
			return err
		} else if live {
			return kit.Refuse(sentenceHasNext)
		}
		_, err = setGoalArchived(ctx, tx, row.ID, when, at)
		if err != nil && errors.Is(err, store.ErrConflict) {
			return kit.Refuse(sentenceHasNext)
		}
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.answerGoal(ctx, id)
}

// The skips.

type goalSkipsInput struct {
	GoalID int64 `query:"goalId" required:"true" minimum:"1" doc:"The goal."`
}

type skipListOutput struct {
	Body wire.GoalSkipList
}

func (s *Service) listGoalSkips(ctx context.Context, in *goalSkipsInput) (*skipListOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	row, err := s.findGoal(ctx, s.deps.DB, v, in.GoalID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	rows, err := listSkips(ctx, s.deps.DB, []int64{row.ID})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: skips of goal %d: %w", row.ID, err))
	}
	return &skipListOutput{Body: wire.GoalSkipList{Skips: presentSkips(rows, canManage(v.who))}}, nil
}

type createSkipInput struct {
	Body wire.GoalSkipInput
}

type skipOutput struct {
	Body wire.GoalSkip
}

func (s *Service) createGoalSkip(ctx context.Context, in *createSkipInput) (*skipOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	b := in.Body
	day, err := parseDay(&b.On, "the day")
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	at := s.deps.Clock.Now()
	var made skipRow
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		row, err := s.findGoalLocked(ctx, tx, v, b.GoalID)
		if err != nil {
			return err
		}
		if err := row.shut(); err != nil {
			return err
		}
		st, err := s.readStored(ctx, tx, row)
		if err != nil {
			return err
		}
		def, err := definitionOf(row, st.steps, s.types.For(row.TypeKey, score.Shape(row.Shape)), v)
		if err != nil {
			return err
		}
		from, to, ok := score.WindowOf(def, day)
		if !ok {
			return kit.Invalid(sentenceNoWindow)
		}
		if b.PersonID != nil {
			owner := row.Tracking == trackingEach && len(ownersOn(st.people, v.today)) > 0
			if owner {
				owner = false
				for _, id := range ownersOn(st.people, v.today) {
					owner = owner || id == *b.PersonID
				}
			}
			if !owner {
				return kit.Invalid(sentenceNotOwner)
			}
		}
		if _, err := findSameSkip(ctx, tx, row.ID, b.PersonID, from, to); err == nil {
			return kit.Refuse(sentenceSkipped)
		} else if !errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("goals: skip goal %d: %w", row.ID, err)
		}
		made, err = createSkip(ctx, tx, skipRow{
			GoalID: &row.ID, PersonID: b.PersonID, FromOn: from, ToOn: to, Reason: strings.TrimSpace(b.Reason),
			CreatedByID: personOrNil(v),
		}, at)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &skipOutput{Body: presentSkips([]skipRow{made}, true)[0]}, nil
}

type skipIDInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The skip's id."`
}

func (s *Service) deleteGoalSkip(ctx context.Context, in *skipIDInput) (*struct{}, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		skip, err := getSkip(ctx, tx, in.ID)
		if err != nil {
			return fmt.Errorf("goals: skip %d: %w", in.ID, err)
		}
		if skip.GoalID == nil {
			return fmt.Errorf("goals: skip %d: %w", in.ID, store.ErrNotFound)
		}
		if _, err := s.findGoalLocked(ctx, tx, v, *skip.GoalID); err != nil {
			return err
		}
		return deleteSkip(ctx, tx, skip.ID)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &struct{}{}, nil
}

// Time away.

type awayListOutput struct {
	Body wire.GoalAwayList
}

// presentAway is one run of time away. The reason is free text a parent typed,
// so it goes only to a parent (withReason).
func presentAway(r skipRow, withReason bool) wire.GoalAway {
	reason := r.Reason
	if !withReason {
		reason = ""
	}
	return wire.GoalAway{
		ID: r.ID, PersonID: r.PersonID, FromOn: kit.Date(r.FromOn), ToOn: kit.Date(r.ToOn), Reason: reason,
		CreatedByID: r.CreatedByID, CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *Service) listGoalAway(ctx context.Context, _ *struct{}) (*awayListOutput, error) {
	withReason := canManage(auth.From(ctx))
	rows, err := listAway(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: time away: %w", err))
	}
	out := wire.GoalAwayList{Away: make([]wire.GoalAway, 0, len(rows))}
	for i := range rows {
		out.Away = append(out.Away, presentAway(rows[i], withReason))
	}
	return &awayListOutput{Body: out}, nil
}

type createAwayInput struct {
	Body wire.GoalAwayInput
}

type awayOutput struct {
	Body wire.GoalAway
}

// maxAwayDays is how many days one run of time away may cover.
const maxAwayDays = 366

func (s *Service) createGoalAway(ctx context.Context, in *createAwayInput) (*awayOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	b := in.Body
	from, err := parseDay(&b.FromOn, "the first day")
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	to, err := parseDay(&b.ToOn, "the last day")
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	switch {
	case to.Before(from):
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid(sentenceAwayOrder))
	case to.Sub(from) >= maxAwayDays:
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid(sentenceAwayLong))
	}
	if b.PersonID != nil && !activePerson(v, *b.PersonID) {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid(sentenceNotPerson))
	}
	at := s.deps.Clock.Now()
	var made skipRow
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := lockTimeAway(ctx, tx); err != nil {
			return fmt.Errorf("goals: lock time away: %w", err)
		}
		if _, err := findOverlappingAway(ctx, tx, b.PersonID, from, to); err == nil {
			return kit.Refuse(sentenceAwayTwice)
		} else if !errors.Is(err, store.ErrNotFound) {
			return fmt.Errorf("goals: time away: %w", err)
		}
		made, err = createAway(ctx, tx, skipRow{
			PersonID: b.PersonID, FromOn: from, ToOn: to, Reason: strings.TrimSpace(b.Reason), CreatedByID: personOrNil(v),
		}, at)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &awayOutput{Body: presentAway(made, true)}, nil
}

// activePerson reports whether a person is in the family and active.
func activePerson(v *view, id int64) bool {
	for i := range v.people {
		if v.people[i].ID == id && v.people[i].Active {
			return true
		}
	}
	return false
}

func (s *Service) deleteGoalAway(ctx context.Context, in *skipIDInput) (*struct{}, error) {
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		return deleteAway(ctx, tx, in.ID)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: time away %d: %w", in.ID, err))
	}
	return &struct{}{}, nil
}
