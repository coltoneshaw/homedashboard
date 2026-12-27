package goals

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/goals/types"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// Refusals of a switch to hand (PATCH /goals/{id} with toHand).
const (
	toHandAlone      = "Log by hand is a change of its own. Send nothing else with it."
	toHandNotRetired = "Only a goal whose number is no longer offered is logged by hand this way."
)

// handType is the built-in type a goal of this shape becomes when it is
// logged by hand.
func handType(g *scoredGoal) types.Type {
	return types.Generic(score.Shape(g.row.Shape))
}

// canSwitchToHand reports whether a goal may be logged by hand from now on:
// its source's offer is retired, it is open, and its entries mean the same
// under the plain type of its shape.
func canSwitchToHand(v *view, g *scoredGoal) bool {
	return canManage(v.who) && g.pause == pauseRetired && g.row.Outcome == "" && g.row.ArchivedAt == nil &&
		types.CanBecome(g.typ, handType(g), g.def) == nil
}

// switchToHand ends a retired goal's source today and makes the goal the
// plain type of its shape, in one change: every entry already read is kept,
// and from now on the goal is logged by hand. It is refused with anything
// else in the same change.
func (s *Service) switchToHand(ctx context.Context, v *view, g *scoredGoal, in wire.GoalChange) (wire.GoalDetail, error) {
	rest := in
	rest.ToHand = false
	if !reflect.DeepEqual(rest, wire.GoalChange{}) {
		return wire.GoalDetail{}, kit.Invalid(toHandAlone)
	}
	if g.pause != pauseRetired || g.source == nil {
		return wire.GoalDetail{}, kit.Refuse(toHandNotRetired)
	}
	if g.row.Outcome != "" || g.row.ArchivedAt != nil {
		return wire.GoalDetail{}, kit.Refuse("This goal is closed or put away.")
	}
	plain := handType(g)
	if err := types.CanBecome(g.typ, plain, g.def); err != nil {
		if refused, ok := errors.AsType[*types.RefusedError](err); ok {
			return wire.GoalDetail{}, kit.Refuse(refused.Sentence)
		}
		return wire.GoalDetail{}, fmt.Errorf("goals: log goal %d by hand: %w", g.row.ID, err)
	}
	followed := g.source.OfferKey
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := lockSeries(ctx, tx, g.row.SeriesID); err != nil {
			return err
		}
		if _, err := lockGoal(ctx, tx, g.row.ID); err != nil {
			return err
		}
		src, err := lockSource(ctx, tx, g.source.ID)
		if err != nil {
			return err
		}
		if !src.EndedOn.IsZero() {
			return kit.Refuse(toHandNotRetired)
		}
		now := s.deps.Clock.Now()
		if err := endSource(ctx, tx, src.ID, later(v.today, src.ReadsFrom), now); err != nil {
			return err
		}
		return setGoalType(ctx, tx, g.row.ID, plain.Key, now)
	})
	if err != nil {
		return wire.GoalDetail{}, fmt.Errorf("goals: log goal %d by hand: %w", g.row.ID, err)
	}
	if err := kit.Record(ctx, s.deps, kit.Entry{
		Module: moduleID, Kind: "hand", Subject: g.row.Title,
		Title: fmt.Sprintf("Logged %q by hand from now on; it followed %s", g.row.Title, followed),
	}); err != nil {
		kit.Log(ctx, s.deps.Log).Warn("goals: record switch to hand", "goal", g.row.ID, "err", err)
	}
	return s.detailOf(ctx, g.row.ID)
}
