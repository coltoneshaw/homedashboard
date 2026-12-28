// Package tasks is the plain to-dos a person, or a parent for them, adds: a
// title, one person, an optional day it is due and an optional note. It is a
// to-do source ("task"); done and undone go through PUT and DELETE
// /todos/task/{id}/done like every other source.
package tasks

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// ID is the module's id, and the topic its screens read again.
const ID = "me"

// Source is the to-do source's key.
const Source = "task"

// maxOpen is how many tasks a person may have open.
const maxOpen = 50

// rootThing is what a parent shows or hides for everyone's to-dos; each
// person's own are under it. All are open until a parent says otherwise, the
// audience a chore job has.
const rootThing = ID + ".tasks"

func personThing(id int64) string { return rootThing + "." + strconv.FormatInt(id, 10) }

// Service is the tasks feature. It is a to-do source ("task") and has things
// a parent can show or hide.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Key names the to-do source.
func (s *Service) Key() string { return Source }

// DayTopics are what an open screen reads again when the day changes
// (home.DayBound): the to-dos, and the tasks, which are read from a week
// before today.
func (s *Service) DayTopics() []string { return []string{"todos", ID} }

// Things lists what a parent can show or hide (home.Visibles): everyone's
// to-dos, and each person's under it.
func (s *Service) Things(ctx context.Context) ([]home.Thing, error) {
	family, err := s.deps.DB.PeopleList(ctx, true)
	if err != nil {
		return nil, fmt.Errorf("tasks: things: %w", err)
	}
	out := []home.Thing{{ID: rootThing, Name: "To-dos", Open: true}}
	for i := range family {
		out = append(out, home.Thing{
			ID: personThing(family[i].ID), Name: family[i].Name + "'s to-dos", Parent: rootThing, Open: true,
		})
	}
	return out, nil
}

var _ home.Visibles = (*Service)(nil)

// canSee says whether a viewer may see a person's tasks.
func canSee(sight kit.Sight, personID int64) bool {
	return sight.Can(true, personThing(personID), rootThing)
}

// toTodo draws a task for a date. A task with no day is due today, and one
// whose day has passed is late until it is done.
func toTodo(t *task, on dates.Date) home.Todo {
	due := home.DueToday
	if t.DueOn != nil {
		switch c := t.DueOn.Compare(on); {
		case c < 0:
			due = home.DueLate
		case c > 0:
			due = home.DueLater
		}
	}
	todo := home.Todo{
		Source: Source, ID: strconv.FormatInt(t.ID, 10), Title: t.Title, PersonID: t.PersonID,
		Done: t.DoneOn != nil, Due: due, Note: t.Note, DayPart: home.DayPartAnytime, DueOn: t.DueOn,
	}
	if t.CreatedBy != nil && *t.CreatedBy != t.PersonID {
		todo.GivenBy = *t.CreatedBy
	}
	todo.DoneAt = t.DoneAt
	if t.DoneBy != nil {
		todo.DoneBy = *t.DoneBy
	}
	return todo
}

// Todos lists the tasks a viewer may see for a date: the open ones, and the
// ones ticked that day. Late first, then due today or with no day, then later;
// by day, then by when it was added.
func (s *Service) Todos(ctx context.Context, q home.TodoQuery) ([]home.Todo, error) {
	rows, err := listTasks(ctx, s.deps.DB, q.PersonID, q.Date)
	if err != nil {
		return nil, fmt.Errorf("tasks: %w", err)
	}
	sight, err := kit.SeesAs(ctx, s.deps.DB, q.Viewer)
	if err != nil {
		return nil, fmt.Errorf("tasks: %w", err)
	}
	shown := make([]task, 0, len(rows))
	for i := range rows {
		t := &rows[i]
		if t.DoneOn != nil && *t.DoneOn != q.Date || !canSee(sight, t.PersonID) {
			continue
		}
		shown = append(shown, *t)
	}
	rank := func(t *task) int {
		switch toTodo(t, q.Date).Due {
		case home.DueLate:
			return 0
		case home.DueLater:
			return 2
		}
		return 1
	}
	slices.SortStableFunc(shown, func(a, b task) int {
		if c := rank(&a) - rank(&b); c != 0 {
			return c
		}
		switch {
		case a.DueOn != nil && b.DueOn != nil:
			return a.DueOn.Compare(*b.DueOn)
		case a.DueOn != nil:
			return -1
		case b.DueOn != nil:
			return 1
		}
		return 0
	})
	out := make([]home.Todo, 0, len(shown))
	for i := range shown {
		todo := toTodo(&shown[i], q.Date)
		todo.Order = i
		out = append(out, todo)
	}
	return out, nil
}

// SetDone ticks a task or takes the tick back. Someone who may not see the
// task is told there is none. The same rule as the other sources: somebody
// has to be signed in, a kid ticks only their own, and a parent may tick for
// a person by naming them.
func (s *Service) SetDone(ctx context.Context, id string, on dates.Date, done bool, by auth.Principal, forID int64) (home.TodoChange, error) {
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil || taskID < 1 {
		return home.TodoChange{}, fmt.Errorf("tasks: todo %q: %w", id, store.ErrNotFound)
	}
	t, err := s.visible(ctx, taskID, by)
	if err != nil {
		return home.TodoChange{}, err
	}
	_, tapped, err := kit.DoneBy(ctx, s.deps.DB, forID)
	if err != nil {
		return home.TodoChange{}, err
	}
	if err := kit.ActFor(ctx, t.PersonID); err != nil {
		return home.TodoChange{}, err
	}
	if forID != 0 && forID != t.PersonID {
		return home.TodoChange{}, kit.Invalid(kit.NotYours)
	}
	event := "tasks.unticked"
	if done {
		event = "tasks.ticked"
	}
	at := s.deps.Clock.Now()
	changed := false
	switch {
	case done && t.DoneOn == nil:
		t, changed, err = s.settle(ctx, t.ID, func() (task, error) { return s.tick(ctx, t.ID, on, tapped, at) })
	case !done && t.DoneOn != nil:
		// An untick is allowed even when the person is at the cap of open
		// tasks: it is their own task coming back, so they may end with more
		// than maxOpen open until they finish some.
		t, changed, err = s.settle(ctx, t.ID, func() (task, error) { return s.untick(ctx, t.ID, at) })
	}
	if err != nil {
		return home.TodoChange{}, fmt.Errorf("tasks: %w", err)
	}
	if changed {
		kit.Logs(ctx, tickLine(&t, done))
		// The to-do route tells nobody for a source, so the source does.
		s.deps.Bus.Publish(ctx, events.Event{Type: event, Topics: []string{ID, "todos", "people"}})
	}
	day := on
	if t.DoneOn != nil {
		day = *t.DoneOn
	}
	return home.TodoChange{Todo: toTodo(&t, day)}, nil
}

// tick ticks a task and, for one that repeats, makes the next in the same
// step: due on the rule's next day after the later of the day it was done
// and the day it was due, so one ticked early is not due again at once; one
// due any day of its week or month is next due by the end of the next.
// Nothing is made once the rule has ended.
func (s *Service) tick(ctx context.Context, id int64, on dates.Date, by int64, at time.Time) (task, error) {
	var done task
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var err error
		if done, err = tickTask(ctx, tx, id, on, by, at); err != nil || done.Rule == nil {
			return err
		}
		after := on
		if done.DueOn != nil && done.DueOn.After(after) {
			after = *done.DueOn
		}
		if done.Rule.AnyDay() {
			// Done any day of its stretch is done for that stretch.
			_, after = done.Rule.Block(done.StartsOn, after)
		}
		due, ok := done.Rule.Next(done.StartsOn, after)
		if !ok {
			return nil
		}
		next := task{
			Title: done.Title, Note: done.Note, PersonID: done.PersonID, CreatedBy: done.CreatedBy,
			DueOn: &due, Rule: done.Rule, StartsOn: done.StartsOn, Follows: &done.ID,
		}
		_, err = createTask(ctx, tx, next, at)
		return err
	})
	return done, err
}

// untick takes a tick back and, with it, the next one its tick made, so a
// to-do that repeats is never open twice. That one goes only while it is
// open and nobody has changed it, so a take back never removes a to-do
// moved to someone else or edited; otherwise the take back is refused.
func (s *Service) untick(ctx context.Context, id int64, at time.Time) (task, error) {
	var back task
	err := s.deps.DB.InTx(ctx, func(tx store.Tx) error {
		var err error
		switch next, err := lockFollower(ctx, tx, id); {
		case err != nil && !errors.Is(err, store.ErrNotFound):
			return err
		case err == nil && next.Done:
			return kit.Refuse(sayNextTicked)
		case err == nil && !next.AsMade:
			return kit.Refuse(sayNextChanged)
		}
		if back, err = untickTask(ctx, tx, id, at); err != nil {
			return err
		}
		return dropFollower(ctx, tx, id)
	})
	return back, err
}

// settle runs a tick or an untick and says whether it changed anything. When
// another request got there first the update changes nothing; the task is
// read again and answered as it is now, like the already-done answer the other
// sources give, and nobody is told.
func (s *Service) settle(ctx context.Context, id int64, run func() (task, error)) (task, bool, error) {
	t, err := run()
	if errors.Is(err, store.ErrNotFound) {
		t, err = getTask(ctx, s.deps.DB, id)
		return t, false, err
	}
	return t, err == nil, err
}

// visible reads a task for someone who may see it; one they may not is
// store.ErrNotFound, like one that is not there.
func (s *Service) visible(ctx context.Context, id int64, viewer auth.Principal) (task, error) {
	t, err := getTask(ctx, s.deps.DB, id)
	if err != nil {
		return task{}, fmt.Errorf("tasks: %w", err)
	}
	sight, err := kit.SeesAs(ctx, s.deps.DB, viewer)
	if err != nil {
		return task{}, fmt.Errorf("tasks: %w", err)
	}
	if !canSee(sight, t.PersonID) {
		return task{}, fmt.Errorf("tasks: task %d: %w", id, store.ErrNotFound)
	}
	return t, nil
}
