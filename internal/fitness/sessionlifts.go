package fitness

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// sessionLiftRoutes are the remove and the move of one exercise of a live
// session. They name the exercise by its place, never by its name, so a name
// with a slash or a space never goes in a URL.
func (s *Service) sessionLiftRoutes(api huma.API) {
	huma.Register(api, kit.Op("remove-fitness-session-lift", http.MethodDelete, "/fitness/sessions/{id}/lifts/{order}", "Remove an exercise of a lift going on", "Fitness", auth.CapParent,
		kit.Tells(eventSession, ID),
		kit.Describe("Removes the exercise at place `order` and its sets, done or not. The exercises after it move up one. "+
			"404 for no such session or place; 422 for the only exercise.")), s.removeSessionLift)
	huma.Register(api, kit.Op("move-fitness-session-lift", http.MethodPost, "/fitness/sessions/{id}/lifts/{order}/move", "Move an exercise of a lift going on", "Fitness", auth.CapParent,
		kit.Tells(eventSession, ID),
		kit.Describe("Moves the exercise at place `order` to place `to`; the exercises between shift over one. "+
			"404 for no such session or place; 422 for a `to` past the last exercise.")), s.moveSessionLift)
}

type removeSessionLiftInput struct {
	ID    int64 `path:"id" minimum:"1"`
	Order int   `path:"order" minimum:"1" maximum:"20"`
}

func (s *Service) removeSessionLift(ctx context.Context, in *removeSessionLiftInput) (*sessionOutput, error) {
	return s.reorderSessionLifts(ctx, in.ID, "remove", func(blocks [][]sessionSet) ([][]sessionSet, error) {
		if in.Order > len(blocks) {
			return nil, fmt.Errorf("fitness session %d has no exercise %d: %w", in.ID, in.Order, store.ErrNotFound)
		}
		if len(blocks) == 1 {
			return nil, kit.Invalid(sentenceLiftOnly)
		}
		return slices.Delete(blocks, in.Order-1, in.Order), nil
	})
}

type moveSessionLiftInput struct {
	ID    int64 `path:"id" minimum:"1"`
	Order int   `path:"order" minimum:"1" maximum:"20"`
	Body  wire.FitnessSessionLiftMove
}

func (s *Service) moveSessionLift(ctx context.Context, in *moveSessionLiftInput) (*sessionOutput, error) {
	return s.reorderSessionLifts(ctx, in.ID, "move", func(blocks [][]sessionSet) ([][]sessionSet, error) {
		if in.Order > len(blocks) {
			return nil, fmt.Errorf("fitness session %d has no exercise %d: %w", in.ID, in.Order, store.ErrNotFound)
		}
		if in.Body.To > len(blocks) {
			return nil, kit.Invalid(sentenceLiftPlace)
		}
		moving := blocks[in.Order-1]
		return slices.Insert(slices.Delete(blocks, in.Order-1, in.Order), in.Body.To-1, moving), nil
	})
}

// reorderSessionLifts reads a session's exercises as blocks of sets in place
// order, lets change rearrange them, and writes every set again numbered from
// 1. The primary key on set_no is checked row by row, so the sets are deleted
// and inserted rather than renumbered where they stand.
func (s *Service) reorderSessionLifts(ctx context.Context, id int64, what string, change func([][]sessionSet) ([][]sessionSet, error)) (*sessionOutput, error) {
	fail := func(err error) (*sessionOutput, error) { return nil, kit.Fail(ctx, s.deps.Log, err) }
	if err := s.sessionKeeper(ctx, id); err != nil {
		return fail(err)
	}
	var out session
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		ss, err := getSession(ctx, tx, id, true)
		if err != nil {
			return err
		}
		if ss.Kind == kindRun {
			return kit.Invalid(sentenceRunOneSet)
		}
		blocks, err := change(liftBlocks(ss.Sets))
		if err != nil {
			return err
		}
		if err := store.Exec(ctx, tx, fmt.Sprintf("clear fitness session %d sets", id),
			`DELETE FROM fitness_session_sets WHERE session_id = $1`, id); err != nil {
			return err
		}
		n := 0
		for i, block := range blocks {
			for _, st := range block {
				n++
				if err := store.ExecOne(ctx, tx, fmt.Sprintf("write fitness session %d set %d", id, n), `
					INSERT INTO fitness_session_sets (session_id, set_no, lift_order, lift, reps, seconds, tenths, done, is_warmup)
					VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF($6, 0), $7, $8, $9)`,
					id, n, i+1, st.Lift, st.Reps, st.Seconds, st.Tenths, st.Done, st.Warmup); err != nil {
					return err
				}
			}
		}
		if err := store.ExecOne(ctx, tx, fmt.Sprintf("touch fitness session %d", id),
			`UPDATE fitness_sessions SET touched_at = $2 WHERE id = $1`, id, s.deps.Clock.Now()); err != nil {
			return err
		}
		out, err = getSession(ctx, tx, id, false)
		return err
	})
	if err != nil {
		return fail(fmt.Errorf("fitness: %s session lift: %w", what, err))
	}
	return &sessionOutput{Body: sessionWire(out)}, nil
}

// liftBlocks splits a session's sets, kept in place order, into one block per
// exercise.
func liftBlocks(sets []sessionSet) [][]sessionSet {
	var blocks [][]sessionSet
	for _, st := range sets {
		if len(blocks) == 0 || blocks[len(blocks)-1][0].Order != st.Order {
			blocks = append(blocks, nil)
		}
		blocks[len(blocks)-1] = append(blocks[len(blocks)-1], st)
	}
	return blocks
}
