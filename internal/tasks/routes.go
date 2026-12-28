package tasks

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// The sentences a task refuses with.
const (
	needTitle   = "Give it a title."
	notHere     = "That person is not here any more."
	tooMany     = "That person has 50 to-dos open. Finish some first."
	untickIt    = "Un-tick it first."
	whoSentence = "Pick who it is for."
	parentsOnly = "Only a parent can give a to-do to someone else."
)

// Routes are the tasks' own endpoints.
func (s *Service) Routes(api huma.API) {
	huma.Register(api, kit.Op("list-tasks", http.MethodGet, "/tasks", "The to-dos people have added", "Tasks", auth.CapWall,
		kit.Describe("The open tasks and the ones ticked in the last seven days that the reader may see, for the edit form.")),
		s.list)
	huma.Register(api, kit.Op("add-task", http.MethodPost, "/tasks", "Add a to-do", "Tasks", auth.CapWall,
		kit.Status(http.StatusCreated),
		kit.Describe("Somebody has to be signed in. A kid adds only for themselves, a parent for anyone."),
		kit.Tells("tasks.added", ID, "todos", "people")), s.add)
	huma.Register(api, kit.Op("change-task", http.MethodPatch, "/tasks/{id}", "Change a to-do", "Tasks", auth.CapWall,
		kit.Describe("A kid changes only their own, and only ones they made; a parent's own to-do for them needs a parent. Only a parent moves one to someone else."),
		kit.Tells("tasks.changed", ID, "todos", "people")), s.change)
	huma.Register(api, kit.Op("remove-task", http.MethodDelete, "/tasks/{id}", "Remove a to-do", "Tasks", auth.CapWall,
		kit.Status(http.StatusNoContent),
		kit.Describe("The same people as change."),
		kit.Tells("tasks.removed", ID, "todos", "people")), s.remove)
}

func toWire(t *task) wire.Task {
	out := wire.Task{
		ID: t.ID, Title: t.Title, PersonID: t.PersonID, Due: kit.DatePtr(t.DueOn), Note: t.Note,
		CreatedBy: t.CreatedBy, DoneOn: kit.DatePtr(t.DoneOn), DoneBy: t.DoneBy,
	}
	if t.Rule != nil {
		out.Repeat = kit.WireRepeat(t.Rule)
		out.StartsOn = kit.DatePtr(&t.StartsOn)
		out.RepeatLabel = t.Rule.Label(t.StartsOn)
	}
	return out
}

// needsDay is the answer to a to-do that repeats with no day it is due.
const needsDay = "A to-do that repeats needs a day it is due."

// repeatFrom sets a task's rule from the wire, counted from its day, which
// becomes today when it has none.
func (s *Service) repeatFrom(ctx context.Context, t *task, w *wire.Repeat) error {
	if t.DueOn == nil {
		local, err := home.LocalNow(ctx, s.deps)
		if err != nil {
			return err
		}
		t.DueOn = &local.Today
	}
	r, err := kit.RepeatOf(w, *t.DueOn)
	if err != nil {
		return err
	}
	t.Rule, t.StartsOn = r, *t.DueOn
	return nil
}

type taskOutput struct{ Body wire.Task }

type listInput struct {
	PersonID int64 `query:"personId" minimum:"1" doc:"Only this person's to-dos."`
}

type listOutput struct{ Body wire.TaskList }

func (s *Service) list(ctx context.Context, in *listInput) (*listOutput, error) {
	local, err := home.LocalNow(ctx, s.deps)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	rows, err := listTasks(ctx, s.deps.DB, in.PersonID, local.Today.AddDays(-7))
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	sight, err := kit.Sees(ctx, s.deps.DB)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	family, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	known := make(map[int64]bool, len(family))
	for i := range family {
		known[family[i].ID] = true
	}
	out := &listOutput{Body: wire.TaskList{Items: make([]wire.Task, 0, len(rows))}}
	for i := range rows {
		if !known[rows[i].PersonID] || !canSee(sight, rows[i].PersonID) {
			continue
		}
		t := toWire(&rows[i])
		// Who made it or ticked it stays only while GET /people names them.
		if t.CreatedBy != nil && !known[*t.CreatedBy] {
			t.CreatedBy = nil
		}
		if t.DoneBy != nil && !known[*t.DoneBy] {
			t.DoneBy = nil
		}
		out.Body.Items = append(out.Body.Items, t)
	}
	return out, nil
}

// title trims a title and refuses an empty one.
func title(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", kit.Invalid(needTitle)
	}
	return v, nil
}

// personOpen refuses a person who is not here or has too many open. It takes
// the person's row lock first, so it must run in the same transaction as the
// insert or update it guards: two requests for one person then take turns.
func personOpen(ctx context.Context, tx store.Tx, id int64) error {
	active, err := lockPerson(ctx, tx, id)
	if errors.Is(err, store.ErrNotFound) {
		return kit.Invalid(whoSentence)
	}
	if err != nil {
		return err
	}
	if !active {
		return kit.Refuse(notHere)
	}
	n, err := countOpen(ctx, tx, id)
	if err != nil {
		return err
	}
	if n >= maxOpen {
		return kit.Refuse(tooMany)
	}
	return nil
}

func (s *Service) add(ctx context.Context, in *struct{ Body wire.TaskInput }) (*taskOutput, error) {
	b := in.Body
	made, err := s.create(ctx, &b)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &taskOutput{Body: toWire(&made)}, nil
}

func (s *Service) create(ctx context.Context, b *wire.TaskInput) (task, error) {
	name, err := title(b.Title)
	if err != nil {
		return task{}, err
	}
	if err := kit.ActFor(ctx, b.PersonID); err != nil {
		if errors.Is(err, home.ErrForbidden) {
			return task{}, kit.Forbidden(parentsOnly)
		}
		return task{}, err
	}
	_, by, err := kit.DoneBy(ctx, s.deps.DB, 0)
	if err != nil {
		return task{}, err
	}
	t := task{Title: name, Note: b.Note, PersonID: b.PersonID, CreatedBy: &by}
	if b.Due != nil {
		d, err := kit.ParseDate("due", *b.Due)
		if err != nil {
			return task{}, err
		}
		t.DueOn = &d
	}
	if b.Repeat != nil {
		if err := s.repeatFrom(ctx, &t, b.Repeat); err != nil {
			return task{}, err
		}
	}
	var made task
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if err := personOpen(ctx, tx, b.PersonID); err != nil {
			return err
		}
		var err error
		made, err = createTask(ctx, tx, t, s.deps.Clock.Now())
		return err
	})
	if err == nil {
		kit.Logs(ctx, givenLine(&made))
	}
	return made, err
}

// mayChange reads a task for someone who may see it and checks they may change
// it: signed in, a kid only their own, and a kid only one they made.
func (s *Service) mayChange(ctx context.Context, id int64) (task, error) {
	t, err := s.visible(ctx, id, auth.From(ctx))
	if err != nil {
		return task{}, err
	}
	if _, _, err := kit.DoneBy(ctx, s.deps.DB, 0); err != nil {
		return task{}, err
	}
	if err := kit.ActFor(ctx, t.PersonID); err != nil {
		return task{}, err
	}
	p := auth.From(ctx)
	if !p.Parent() && (t.CreatedBy == nil || *t.CreatedBy != p.PersonID) {
		return task{}, kit.NeedsParent()
	}
	return t, nil
}

type changeInput struct {
	ID   int64 `path:"id" minimum:"1" doc:"The id of the thing."`
	Body wire.TaskChange
}

func (s *Service) change(ctx context.Context, in *changeInput) (*taskOutput, error) {
	made, err := s.apply(ctx, in)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	return &taskOutput{Body: toWire(&made)}, nil
}

func (s *Service) apply(ctx context.Context, in *changeInput) (task, error) {
	t, err := s.mayChange(ctx, in.ID)
	if err != nil {
		return task{}, err
	}
	if t.DoneOn != nil {
		return task{}, kit.Refuse(untickIt)
	}
	b := in.Body
	moving := false
	if b.Title != nil {
		if t.Title, err = title(*b.Title); err != nil {
			return task{}, err
		}
	}
	if b.Note != nil {
		t.Note = *b.Note
	}
	switch {
	case b.ClearDue:
		t.DueOn = nil
	case b.Due != nil:
		d, err := kit.ParseDate("due", *b.Due)
		if err != nil {
			return task{}, err
		}
		t.DueOn = &d
	}
	switch {
	case b.ClearRepeat:
		t.Rule, t.StartsOn = nil, dates.Date{}
	case b.Repeat != nil:
		if err := s.repeatFrom(ctx, &t, b.Repeat); err != nil {
			return task{}, err
		}
	case t.Rule != nil && t.DueOn == nil:
		return task{}, kit.Invalid(needsDay)
	case t.Rule != nil && t.Rule.Ended(t.StartsOn, *t.DueOn):
		return task{}, kit.Invalid("That day is after it stops repeating.")
	}
	if b.PersonID != nil && *b.PersonID != t.PersonID {
		if !auth.From(ctx).Parent() {
			return task{}, kit.NeedsParent()
		}
		t.PersonID = *b.PersonID
		moving = true
	}
	var made task
	err = s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		if moving {
			if err := personOpen(ctx, tx, t.PersonID); err != nil {
				return err
			}
		}
		var err error
		made, err = updateTask(ctx, tx, t, s.deps.Clock.Now())
		if errors.Is(err, store.ErrNotFound) {
			// It was there when we read it, so it was ticked in between.
			if _, gone := getTask(ctx, tx, t.ID); gone == nil {
				return kit.Refuse(untickIt)
			}
		}
		return err
	})
	if err == nil && moving {
		kit.Logs(ctx, givenLine(&made))
	}
	return made, err
}

func (s *Service) remove(ctx context.Context, in *kit.IDPath) (*struct{}, error) {
	t, err := s.mayChange(ctx, in.ID)
	if err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	if err := deleteTask(ctx, s.deps.DB, in.ID); err != nil {
		return nil, kit.Fail(ctx, s.deps.Log, err)
	}
	kit.Logs(ctx, removedLine(&t))
	return nil, nil
}
