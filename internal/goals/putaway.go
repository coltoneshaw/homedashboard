package goals

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Putting a container away is one transaction: the stamp goes on this one
// row, each open goal inside is closed with an outcome or moved to a live
// container, and nothing inside is stamped. It writes no board row.

const (
	sentenceNoLine      = "Say what becomes of %q: close it or keep it going somewhere."
	sentenceLineStray   = "That goal is not open inside this container."
	sentenceLineBoth    = "Give each goal one answer: an outcome, or a container to keep it going in."
	sentenceLineTwice   = "That goal has two answers."
	sentenceKeepInside  = "A goal cannot be kept going in the container being put away, or inside it."
	sentenceKeepAway    = "A goal cannot be kept going in a container that is put away."
	sentenceAlreadyAway = "That one is already put away."
)

// putAwayPlan is what each open goal inside becomes.
type putAwayPlan struct {
	close map[int64]string // goal id to outcome
	keep  map[int64]int64  // goal id to the container it goes on in
	order []goalRow        // every goal inside, in id order
}

// planPutAway checks every line against the open goals inside the container
// and answers what to do with each. A goal the reader may not see is a 404
// when named; one inside that the reader may not see cannot be answered for
// and is refused without a name.
func (s *Service) planPutAway(ctx context.Context, q store.Querier, v *view, c containerRow, lines []wire.GoalPutAwayChoice) (putAwayPlan, error) {
	// c was read after the row lock, so a put away that finished while this one
	// waited shows; the tree the request opened with may be older.
	if !c.PutAwayOn.IsZero() {
		return putAwayPlan{}, kit.Refuse(sentenceAlreadyAway)
	}
	rows, err := listContainers(ctx, q)
	if err != nil {
		return putAwayPlan{}, fmt.Errorf("goals: put away %d: %w", c.ID, err)
	}
	if _, away := newContainerTree(rows).PutAwayOn(c.ID); away {
		return putAwayPlan{}, kit.Refuse(sentenceAlreadyAway)
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return putAwayPlan{}, err
	}
	inside := v.tree.Under(c.ID)
	open, err := listOpenGoalsIn(ctx, q, inside)
	if err != nil {
		return putAwayPlan{}, fmt.Errorf("goals: put away %d: %w", c.ID, err)
	}
	byID := make(map[int64]goalRow, len(open))
	for i := range open {
		byID[open[i].ID] = open[i]
	}
	// A line for a goal the reader cannot see answers 404, before anything else.
	for _, l := range lines {
		if _, err := s.findGoal(ctx, q, v, l.GoalID); err != nil {
			return putAwayPlan{}, err
		}
	}
	plan := putAwayPlan{close: map[int64]string{}, keep: map[int64]int64{}, order: open}
	for _, l := range lines {
		g, ok := byID[l.GoalID]
		switch {
		case !ok:
			return putAwayPlan{}, kit.Invalid(sentenceLineStray)
		case l.Outcome != "" && l.ContainerID != nil, l.Outcome == "" && l.ContainerID == nil:
			return putAwayPlan{}, kit.Invalid(sentenceLineBoth)
		}
		if _, dup := plan.close[g.ID]; dup {
			return putAwayPlan{}, kit.Invalid(sentenceLineTwice)
		}
		if _, dup := plan.keep[g.ID]; dup {
			return putAwayPlan{}, kit.Invalid(sentenceLineTwice)
		}
		if l.ContainerID == nil {
			plan.close[g.ID] = l.Outcome
			continue
		}
		to := *l.ContainerID
		if _, err := v.container(to); err != nil {
			return putAwayPlan{}, err
		}
		if slices.Contains(inside, to) {
			return putAwayPlan{}, kit.Invalid(sentenceKeepInside)
		}
		if _, away := v.tree.PutAwayOn(to); away {
			return putAwayPlan{}, kit.Invalid(sentenceKeepAway)
		}
		if err := s.mayMoveGoal(ctx, v, g, to, false); err != nil {
			return putAwayPlan{}, err
		}
		plan.keep[g.ID] = to
	}
	for i := range open {
		g := &open[i]
		_, closing := plan.close[g.ID]
		_, keeping := plan.keep[g.ID]
		if closing || keeping {
			continue
		}
		if !v.seen(places[g.ID].SeriesID, g.ContainerID) {
			return putAwayPlan{}, kit.Invalid(sentenceStillRunning)
		}
		return putAwayPlan{}, kit.Invalid(fmt.Sprintf(sentenceNoLine, g.Title))
	}
	return plan, nil
}

// putAway writes the plan and the stamp, dated today, in tx.
func (s *Service) putAway(ctx context.Context, tx store.Tx, v *view, c containerRow, plan putAwayPlan, at time.Time) error {
	for i := range plan.order {
		g := plan.order[i]
		if outcome, ok := plan.close[g.ID]; ok {
			if _, err := setGoalOutcome(ctx, tx, g.ID, v.today, outcome, at); err != nil {
				return fmt.Errorf("goals: put away %d: close goal %d: %w", c.ID, g.ID, err)
			}
			continue
		}
		to := plan.keep[g.ID]
		if _, err := createRevision(ctx, tx, revisionRow{
			GoalID: g.ID, Field: "container_id", OldContainerID: kit.Ptr(g.ContainerID), NewContainerID: kit.Ptr(to),
			EffectiveOn: v.today, Reason: "Kept going when " + c.Name + " was put away", ChangedByID: personOrNil(v),
		}, at); err != nil {
			return fmt.Errorf("goals: put away %d: move goal %d: %w", c.ID, g.ID, err)
		}
		g.ContainerID = to
		if _, err := updateGoal(ctx, tx, g, at); err != nil {
			return fmt.Errorf("goals: put away %d: move goal %d: %w", c.ID, g.ID, err)
		}
	}
	if _, err := setContainerPutAway(ctx, tx, c.ID, v.today, at); err != nil {
		return fmt.Errorf("goals: put away %d: %w", c.ID, err)
	}
	return nil
}
