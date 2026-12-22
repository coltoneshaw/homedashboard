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
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The container writes (07 section 5.3). Each is a parent's, asks for the
// container through the view first (404 for one that does not exist or that
// the caller may not see) and holds the rules of rules.go inside its
// transaction.

// registerContainerWrites registers the routes that make and change a
// container.
func (s *Service) registerContainerWrites(api huma.API) {
	huma.Register(api, kit.Op("create-goal-container", http.MethodPost, "/goal-containers",
		"Make a container", tag, auth.CapParent,
		kit.Status(http.StatusCreated),
		kit.Tells("goal.changed", "goals", "todos", "calendar"),
		kit.Describe("A container at the end of its siblings. With goals, each is made inside it in the same "+
			"transaction: a heading with one goal for each. One bad goal and nothing is written. seenBy, when "+
			"sent, is who sees it from the first moment.")), s.createContainer)
	huma.Register(api, kit.Op("update-goal-container", http.MethodPut, "/goal-containers/{id}",
		"Change or move a container", tag, auth.CapParent,
		kit.Tells("goal.changed", "goals"),
		kit.Describe("The whole input again, without goals and seenBy. A new parent moves it with everything "+
			"inside; a move that would show anything to more people is refused unless isSeenByMoreAccepted.")),
		s.updateContainer)
	huma.Register(api, kit.Op("delete-goal-container", http.MethodDelete, "/goal-containers/{id}",
		"Remove a container made by mistake", tag, auth.CapParent,
		kit.Status(http.StatusNoContent),
		kit.Tells("goal.changed", "goals"),
		kit.Describe("Only one that holds nothing and never held a goal; anything else is put away instead.")),
		s.deleteContainer)
	huma.Register(api, kit.Op("put-away-goal-container", http.MethodPut, "/goal-containers/{id}/put-away",
		"Put a container away", tag, auth.CapParent,
		kit.Tells("goal.changed", "goals", "todos", "calendar"),
		kit.Describe("Puts a container away, for one with no open goal anywhere inside it.")),
		s.putAwayContainer)
	huma.Register(api, kit.Op("restore-goal-container", http.MethodDelete, "/goal-containers/{id}/put-away",
		"Bring a container back", tag, auth.CapParent,
		kit.Tells("goal.changed", "goals"),
		kit.Describe("Clears the put-away; refused while a container above it is put away.")),
		s.restoreContainer)
}

type containerOutput struct {
	Body wire.GoalContainer
}

type createContainerInput struct {
	Body wire.GoalContainerInput
}

func (s *Service) createContainer(ctx context.Context, in *createContainerInput) (*containerOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	b := in.Body
	named, err := containerFields(b)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if b.ParentID != nil {
		if _, err := v.container(*b.ParentID); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		if err := notPutAway(v.tree, *b.ParentID); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	at := s.deps.Clock.Now()
	var id int64
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if b.SortOrder != nil {
			named.SortOrder = *b.SortOrder
		} else {
			order, err := nextContainerSortOrder(ctx, tx, b.ParentID)
			if err != nil {
				return fmt.Errorf("goals: create container: %w", err)
			}
			named.SortOrder = order
		}
		named.ParentID = b.ParentID
		made, err := createContainer(ctx, tx, named, at)
		if err != nil {
			return err
		}
		id = made.ID
		if b.SeenBy != nil {
			if err := showFirst(ctx, tx, containerThing(made.ID), b.SeenBy); err != nil {
				return err
			}
		}
		for i := range b.Goals {
			if _, err := s.makeGoal(ctx, tx, v, b.Goals[i], made.ID, at); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.answerContainer(ctx, id)
}

// containerFields reads a container's own words and days.
func containerFields(b wire.GoalContainerInput) (newContainer, error) {
	out := newContainer{Name: strings.TrimSpace(b.Name), Note: strings.TrimSpace(b.Note)}
	if out.Name == "" {
		return newContainer{}, kit.Invalid("Give the container a name.")
	}
	var err error
	if out.StartOn, err = parseDay(b.StartOn, "the start"); err != nil {
		return newContainer{}, err
	}
	if out.EndOn, err = parseDay(b.EndOn, "the end"); err != nil {
		return newContainer{}, err
	}
	if !out.StartOn.IsZero() && !out.EndOn.IsZero() && out.EndOn.Before(out.StartOn) {
		return newContainer{}, kit.Invalid("The end is before the start.")
	}
	return out, nil
}

// answerContainer reads a container back, after its transaction has
// committed, the way list-goal-containers answers it.
func (s *Service) answerContainer(ctx context.Context, id int64) (*containerOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c, err := v.container(id)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	h, err := s.holdings(ctx, v)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &containerOutput{Body: presentContainer(v, c, h.rollup(c.ID))}, nil
}

type updateContainerInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The container's id."`
	Body wire.GoalContainerInput
}

func (s *Service) updateContainer(ctx context.Context, in *updateContainerInput) (*containerOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	cur, err := v.container(in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := notPutAway(v.tree, cur.ID); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	b := in.Body
	fields, err := containerFields(b)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	at := s.deps.Clock.Now()
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		row := cur
		row.Name, row.Note, row.StartOn, row.EndOn = fields.Name, fields.Note, fields.StartOn, fields.EndOn
		if b.SortOrder != nil {
			row.SortOrder = *b.SortOrder
		}
		if _, err := updateContainer(ctx, tx, row, at); err != nil {
			return fmt.Errorf("goals: update container %d: %w", cur.ID, err)
		}
		return s.moveContainer(ctx, tx, v, cur, b, at)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.answerContainer(ctx, cur.ID)
}

// moveContainer moves a container when the input names a different parent,
// renumbering everything under it. It holds the Depth rule, the Put away rule
// for the place it goes, and the check that nothing becomes seen by more
// readers than before unless the parent said yes.
func (s *Service) moveContainer(ctx context.Context, tx store.Tx, v *view, cur containerRow, b wire.GoalContainerInput, at time.Time) error {
	was := v.tree.parentOf(cur)
	var to int64
	if b.ParentID != nil {
		to = *b.ParentID
	}
	if to == was {
		return nil
	}
	if to != 0 {
		if _, err := v.container(to); err != nil {
			return err
		}
		if err := notPutAway(v.tree, to); err != nil {
			return err
		}
	}
	delta, err := depthAfterMove(v.tree, cur, to)
	if err != nil {
		return err
	}
	if !b.IsSeenByMoreAccepted {
		more, err := s.showsMore(ctx, v, cur, to)
		if err != nil {
			return err
		}
		if more {
			return kit.Refuse(sentenceMoreSeeing)
		}
	}
	if _, err := setContainerDepths(ctx, tx, cur.ID, b.ParentID, delta, at); err != nil {
		return fmt.Errorf("goals: move container %d: %w", cur.ID, err)
	}
	return nil
}

// showsMore reports whether moving a container under another would let the
// bare wall see anything in it that it could not before: the container, any
// container below it, or any goal in any of them. A move that hides
// something, or changes nothing, asks nothing.
func (s *Service) showsMore(ctx context.Context, v *view, moving containerRow, parentID int64) (bool, error) {
	wall, err := s.bareWall(ctx)
	if err != nil {
		return false, err
	}
	rows := make([]containerRow, 0, len(v.tree.byID))
	for _, r := range v.tree.byID { //nolint:gocritic // rangeValCopy: a copy is wanted, one row is edited
		if r.ID == moving.ID {
			if parentID == 0 {
				r.ParentContainerID = nil
			} else {
				r.ParentContainerID = &parentID
			}
		}
		rows = append(rows, r)
	}
	after := newContainerTree(rows)
	under := v.tree.Under(moving.ID)
	for _, id := range under {
		if !wall.Can(true, v.tree.containerChain(id)...) && wall.Can(true, after.containerChain(id)...) {
			return true, nil
		}
	}
	places, err := s.series(ctx, v)
	if err != nil {
		return false, err
	}
	all, err := s.allGoals(ctx)
	if err != nil {
		return false, err
	}
	for _, g := range all { //nolint:gocritic // rangeValCopy: read-only walk over a map of rows
		in := false
		for _, id := range under {
			in = in || id == g.ContainerID
		}
		if !in {
			continue
		}
		series := places[g.ID].SeriesID
		if series == 0 {
			series = g.ID
		}
		if !wall.Can(true, v.tree.thingChain(series, g.ContainerID)...) && wall.Can(true, after.thingChain(series, g.ContainerID)...) {
			return true, nil
		}
	}
	return false, nil
}

type containerIDInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The container's id."`
}

func (s *Service) deleteContainer(ctx context.Context, in *containerIDInput) (*struct{}, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c, err := v.container(in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		return kit.When(deleteContainer(ctx, tx, c.ID), store.ErrReferenced, sentenceUsed)
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	// Its arranged board goes with it; one never arranged has none.
	if err := s.deps.DB.BoardDelete(ctx, containerThing(c.ID)); err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: delete container %d: %w", c.ID, err))
	}
	return &struct{}{}, nil
}

type putAwayInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The container's id."`
	Body wire.GoalContainerPutAwayInput
}

func (s *Service) putAwayContainer(ctx context.Context, in *putAwayInput) (*containerOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c, err := v.container(in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if len(in.Body.Goals) > 0 {
		// This phase puts away only what holds nothing open; the per-goal
		// lines are phase 6's.
		return nil, kit.Fail(ctx, s.deps.Log, kit.Invalid(sentenceStillRunning))
	}
	at := s.deps.Clock.Now()
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := putAwayRule(ctx, tx, v.tree, c.ID); err != nil {
			return err
		}
		_, err := setContainerPutAway(ctx, tx, c.ID, v.today, at)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.answerContainer(ctx, c.ID)
}

func (s *Service) restoreContainer(ctx context.Context, in *containerIDInput) (*containerOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c, err := v.container(in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := restoreRule(v.tree, c); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	at := s.deps.Clock.Now()
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		_, err := clearContainerPutAway(ctx, tx, c.ID, at)
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.answerContainer(ctx, c.ID)
}

// restoreRule is the Put away rule for bringing one back: it is put away, and
// no container above it is.
func restoreRule(tree containerTree, c containerRow) error {
	if c.PutAwayOn.IsZero() {
		return kit.Refuse("That one is not put away.")
	}
	path := tree.Path(c.ID)
	for i := range len(path) - 1 {
		if !path[i].PutAwayOn.IsZero() {
			return kit.Refuse(sentencePutAway)
		}
	}
	return nil
}
