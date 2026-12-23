package goals

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The container writes: make one, change one, put one away and bring it
// back. Only a parent arranges containers (canManage), so each is CapParent.

// registerContainerWrites registers the container writes.
func (s *Service) registerContainerWrites(api huma.API) {
	huma.Register(api, kit.Op("create-goal-container", http.MethodPost, "/goal-containers",
		"Make a container", tag, auth.CapParent,
		kit.Describe("Makes a container at the end of those beside it, at the top or inside another. Refused (409) "+
			"inside one that is put away, and (422) past four levels."),
		kit.Status(http.StatusCreated), kit.Tells("goals.container.created", moduleID, "todos", "people")), s.createGoalContainer)
	huma.Register(api, kit.Op("update-goal-container", http.MethodPatch, "/goal-containers/{id}",
		"Change a container", tag, auth.CapParent,
		kit.Describe("Changes what is sent: name, note, question, dates and place among its siblings. Writing a "+
			"new note records who wrote it and the day. A container does not move."),
		kit.Tells("goals.container.changed", moduleID, "todos", "people")), s.updateGoalContainer)
	huma.Register(api, kit.Op("put-away-goal-container", http.MethodPut, "/goal-containers/{id}/put-away",
		"Put a container away", tag, auth.CapParent,
		kit.Describe("Puts a container away with everything in it, as of today. Refused (422) while a goal is "+
			"still running inside it, and (409) when it is already put away."),
		kit.Tells("goals.container.put_away", moduleID, "todos", "people")), s.putAwayGoalContainer)
	huma.Register(api, kit.Op("restore-goal-container", http.MethodDelete, "/goal-containers/{id}/put-away",
		"Bring a container back", tag, auth.CapParent,
		kit.Describe("Brings a container back. Its goals stay as they are. Refused (409) when it is not put away "+
			"itself, or while a container above it is put away."),
		kit.Tells("goals.container.restored", moduleID, "todos", "people")), s.restoreGoalContainer)
}

type containerOutput struct {
	Body wire.GoalContainer
}

type createContainerInput struct {
	Body wire.GoalContainerInput
}

type updateContainerInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The container's id."`
	Body wire.GoalContainerPatch
}

// containerDay reads a date the client sent, nil for none.
func containerDay(s *string) (dates.Date, error) {
	if s == nil {
		return dates.Date{}, nil
	}
	d, err := dates.Parse(*s)
	if err != nil {
		return dates.Date{}, kit.Invalid("That is not a date.")
	}
	return d, nil
}

// checkContainerDays refuses an end before its start.
func checkContainerDays(start, end dates.Date) error {
	if !start.IsZero() && !end.IsZero() && end.Before(start) {
		return kit.Invalid("The end cannot be before the start.")
	}
	return nil
}

func (s *Service) createGoalContainer(ctx context.Context, in *createContainerInput) (*containerOutput, error) {
	b := in.Body
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if b.ParentID != nil {
		if _, err := v.container(*b.ParentID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				err = kit.Invalid("The container to put this in does not exist.")
			}
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
		if _, away := v.tree.PutAwayOn(*b.ParentID); away {
			return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse("That container is put away. Bring it back first."))
		}
	}
	start, err := containerDay(b.StartOn)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	end, err := containerDay(b.EndOn)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := checkContainerDays(start, end); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	made := newContainer{
		ParentID: b.ParentID, Name: b.Name, Note: b.Note, Question: b.Question,
		StartOn: start, EndOn: end, SortOrder: lastSortOrder(v.tree, b.ParentID) + 1,
	}
	if b.SortOrder != nil {
		made.SortOrder = *b.SortOrder
	}
	if actor, ok := kit.Actor(ctx); ok && b.Note != "" {
		made.NoteByID, made.NoteOn = &actor, v.today
	}
	var row containerRow
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var e error
		row, e = createContainer(ctx, tx, made, s.deps.DB.Now())
		return e
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return s.containerAnswer(ctx, row.ID)
}

// lastSortOrder is the highest sort order among the containers beside a new
// one, 0 when it is alone.
func lastSortOrder(t containerTree, parentID *int64) int {
	var parent int64
	if parentID != nil {
		parent = *parentID
	}
	last := 0
	for _, id := range t.children[parent] {
		last = max(last, t.byID[id].SortOrder)
	}
	return last
}

func (s *Service) updateGoalContainer(ctx context.Context, in *updateContainerInput) (*containerOutput, error) {
	b := in.Body
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c, err := v.container(in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if b.Name != nil {
		c.Name = *b.Name
	}
	if b.Question != nil {
		c.Question = *b.Question
	}
	if b.SortOrder != nil {
		c.SortOrder = *b.SortOrder
	}
	if b.Note != nil && *b.Note != c.Note {
		c.Note = *b.Note
		c.NoteByID, c.NoteOn = nil, dates.Date{}
		if actor, ok := kit.Actor(ctx); ok && c.Note != "" {
			c.NoteByID, c.NoteOn = &actor, v.today
		}
	}
	if b.StartOn != nil {
		if c.StartOn, err = containerDay(b.StartOn); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	if b.EndOn != nil {
		if c.EndOn, err = containerDay(b.EndOn); err != nil {
			return nil, kit.Fail(ctx, s.deps.Log, err)
		}
	}
	if err := checkContainerDays(c.StartOn, c.EndOn); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if _, away := v.tree.PutAwayOn(c.ID); away {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse("That container is put away. Bring it back first."))
	}
	if _, err := updateContainer(ctx, s.deps.DB, c, s.deps.DB.Now()); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: change container %d: %w", c.ID, err))
	}
	return s.containerAnswer(ctx, c.ID)
}

type containerPathInput struct {
	ID int64 `path:"id" minimum:"1" doc:"The container's id."`
}

func (s *Service) putAwayGoalContainer(ctx context.Context, in *containerPathInput) (*containerOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c, err := v.container(in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if _, away := v.tree.PutAwayOn(c.ID); away {
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse("That container is already put away."))
	}
	// The count and the stamp are one step, and the container is held against
	// any goal made inside it meanwhile.
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		held, err := lockContainerWrite(ctx, tx, c.ID)
		if err != nil {
			return err
		}
		if !held.PutAwayOn.IsZero() {
			return kit.Refuse("That container is already put away.")
		}
		open, err := countOpenGoalsIn(ctx, tx, v.tree.Under(c.ID))
		if err != nil {
			return err
		}
		if open > 0 {
			return kit.Invalid("A goal is still running in there. Close it first.")
		}
		_, err = stampContainerPutAway(ctx, tx, c.ID, v.today, s.deps.DB.Now())
		return err
	})
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: put away container %d: %w", c.ID, err))
	}
	return s.containerAnswer(ctx, c.ID)
}

func (s *Service) restoreGoalContainer(ctx context.Context, in *containerPathInput) (*containerOutput, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	c, err := v.container(in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if c.PutAwayOn.IsZero() {
		if _, away := v.tree.PutAwayOn(c.ID); away {
			return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse("A container above it is put away. Bring that one back first."))
		}
		return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse("That container is not put away."))
	}
	if parent := v.tree.parentOf(c); parent != 0 {
		if _, away := v.tree.PutAwayOn(parent); away {
			return nil, kit.Fail(ctx, s.deps.Log, kit.Refuse("A container above it is put away. Bring that one back first."))
		}
	}
	if _, err := stampContainerPutAway(ctx, s.deps.DB, c.ID, dates.Date{}, s.deps.DB.Now()); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, fmt.Errorf("goals: bring back container %d: %w", c.ID, err))
	}
	return s.containerAnswer(ctx, c.ID)
}

// containerAnswer reads a container again after a write and answers it as
// the reader sees it.
func (s *Service) containerAnswer(ctx context.Context, id int64) (*containerOutput, error) {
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
