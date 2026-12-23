package goals

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/goals/score"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// A to-do of the source "goal" is one tick of a number: a day of a goal that
// counts days, or one step of a list. Its id is the track's id, and for a step
// the track's id, a dash and the step's id. A person's own number is on their
// list. A shared number is on the list of each of its owners with the same id,
// and one tick closes it on all of them. A household number is on no list.

// todoItem is one to-do with what ticking or un-ticking it needs.
type todoItem struct {
	todo     home.Todo
	goal     *scoredGoal
	track    *scoredTrack
	stepID   int64   // zero for a day
	entryIDs []int64 // the live entries the tick made (origin todo); none when it is not ticked
	byHand   bool    // a live entry logged on the goal by hand counts it done
}

// Key names the to-do source.
func (s *Service) Key() string { return "goal" }

// todoID is the id of a tick: the track's, and the step's when there is one.
func todoID(trackID, stepID int64) string {
	if stepID == 0 {
		return strconv.FormatInt(trackID, 10)
	}
	return strconv.FormatInt(trackID, 10) + "-" + strconv.FormatInt(stepID, 10)
}

// parseTodoID is todoID's other way; false for anything else.
func parseTodoID(id string) (trackID, stepID int64, ok bool) {
	first, second, hasStep := strings.Cut(id, "-")
	trackID, err := strconv.ParseInt(first, 10, 64)
	if err != nil || trackID < 1 {
		return 0, 0, false
	}
	if hasStep {
		if stepID, err = strconv.ParseInt(second, 10, 64); err != nil || stepID < 1 {
			return 0, 0, false
		}
	}
	return trackID, stepID, true
}

// ticksOnList reports whether a track of this goal can be on the to-do list on
// a day: a number that is a person's or an owner's, on a goal still open that takes entries by
// hand, that has begun and has not ended, on a day it asks for.
func ticksOnList(g *scoredGoal, t *scoredTrack, day dates.Date) bool {
	if (t.row.PersonID == nil && g.row.Audience == audienceHousehold) || !givesTodosOn(g, day) || !canLogByHand(g.row, g.typ) || day.Before(g.row.StartOn) ||
		(!g.row.DueOn.IsZero() && day.After(g.row.DueOn)) {
		return false
	}
	switch {
	case g.def.Shape == score.ShapeSteps:
		return true
	case g.def.Shape == score.ShapeTotal && g.def.Counting == score.CountDays:
		return g.def.Weekdays == 0 || g.def.Weekdays.Has(day.Weekday())
	}
	return false
}

// todoIDOfAsk is the to-do an ask is on the list as; empty when it is on none.
func todoIDOfAsk(v *view, g *scoredGoal, t *scoredTrack, a *wire.GoalAsk) string {
	if _, away := v.tree.PutAwayOn(g.row.ContainerID); away || a == nil || !a.IsTickable || !ticksOnList(g, t, g.asOf) {
		return ""
	}
	if a.StepID != nil {
		return todoID(t.row.ID, *a.StepID)
	}
	return todoID(t.row.ID, 0)
}

// todoOwners is whose list a track is on for a day: its person, or each owner
// of a shared number who had not left.
func (v *view) todoOwners(g *scoredGoal, t *scoredTrack, day dates.Date) []int64 {
	if t.row.PersonID != nil {
		return []int64{*t.row.PersonID}
	}
	return logPersonIDs(g.row, t.row, g.people, v.people, day)
}

// todoItems lists the to-dos of every goal the reader may see, for a day.
func (s *Service) todoItems(ctx context.Context, v *view, day dates.Date) ([]todoItem, error) {
	goals, err := s.goals(ctx, v, goalFilter{from: day, to: day, hasRange: true})
	if err != nil {
		return nil, err
	}
	var out []todoItem
	for _, g := range goals {
		if _, away := v.tree.PutAwayOn(g.row.ContainerID); away {
			continue
		}
		for _, t := range g.tracks {
			if ticksOnList(g, t, day) {
				r := readTrack(g, t, false)
				for _, person := range v.todoOwners(g, t, day) {
					out = append(out, g.todosOf(t, r, person, day, day == v.today, len(out))...)
				}
			}
		}
	}
	return out, nil
}

// todosOf is one track's to-dos on one person's list for a day: one for a day that counts days; for
// a list, each step ticked that day and, today, the step it asks for next.
func (g *scoredGoal) todosOf(t *scoredTrack, r reading, person int64, day dates.Date, today bool, order int) []todoItem {
	item := func(title string, stepID int64, entries []*entryRow, n int) todoItem {
		var ticks []int64
		byHand := false
		for _, e := range entries {
			if e.Origin == originTodo {
				ticks = append(ticks, e.ID)
			} else {
				byHand = true
			}
		}
		todo := home.Todo{
			Source: "goal", ID: todoID(t.row.ID, stepID), Title: title, PersonID: person,
			Done: len(entries) > 0, Due: home.DueToday, DayPart: home.DayPartAnytime, Order: order + n,
		}
		if by := g.row.CreatedByID; by != nil && *by != person {
			todo.GivenBy = *by
		}
		return todoItem{
			todo: todo,
			goal: g, track: t, stepID: stepID, entryIDs: ticks, byHand: byHand,
		}
	}
	if g.def.Shape != score.ShapeSteps {
		var ticks []*entryRow
		for i := range t.entries {
			if t.entries[i].OnDate == day {
				ticks = append(ticks, &t.entries[i])
			}
		}
		return []todoItem{item(g.row.Title, 0, ticks, 0)}
	}
	var out []todoItem
	ticked := map[int64]bool{}
	for i := range t.entries {
		e := &t.entries[i]
		if e.StepID != nil && e.OnDate == day {
			ticked[*e.StepID] = true
			out = append(out, item(g.stepTitle(*e.StepID), *e.StepID, []*entryRow{e}, len(out)))
		}
	}
	if a := r.facts.Ask; today && a != nil && a.StepID != 0 && !ticked[a.StepID] {
		out = append(out, item(g.stepTitle(a.StepID), a.StepID, nil, len(out)))
	}
	return out
}

// stepTitle is a step's words, with the goal's before them.
func (g *scoredGoal) stepTitle(stepID int64) string {
	for i := range g.steps {
		if g.steps[i].ID == stepID {
			return g.row.Title + ": " + g.steps[i].Title
		}
	}
	return g.row.Title
}

// Todos lists the ticks the goals ask of people on a date.
func (s *Service) Todos(ctx context.Context, q home.TodoQuery) ([]home.Todo, error) {
	v, err := s.open(ctx)
	if err != nil {
		return nil, fmt.Errorf("goals: todos: %w", err)
	}
	items, err := s.todoItems(ctx, v, q.Date)
	if err != nil {
		return nil, fmt.Errorf("goals: todos: %w", err)
	}
	out := make([]home.Todo, 0, len(items))
	for i := range items {
		if q.PersonID == 0 || items[i].todo.PersonID == q.PersonID {
			out = append(out, items[i].todo)
		}
	}
	return out, nil
}

// keepFirstTick leaves one live entry for a day of a shared number: two owners
// ticking at once each wrote one, so the later ticks are taken back. Only
// entries a tick made are ever taken back. Steps cannot
// double, the schema holds one live entry for a step.
func (s *Service) keepFirstTick(ctx context.Context, trackID int64, day dates.Date) error {
	live, err := listLiveEntries(ctx, s.deps.DB, []int64{trackID})
	if err != nil {
		return err
	}
	var ids []int64
	for i := range live {
		if live[i].OnDate == day && live[i].StepID == nil && live[i].Origin == originTodo {
			ids = append(ids, live[i].ID)
		}
	}
	slices.Sort(ids)
	for _, id := range ids[min(1, len(ids)):] {
		if _, err := s.voidAs(ctx, id, true, true); err != nil {
			return err
		}
	}
	return nil
}

// SetDone ticks a to-do by logging its entry, or un-ticks it by voiding the
// entry that ticked it. Who may is can.go's rule, as for any entry. Ticking
// what is ticked, or un-ticking what is not, changes nothing.
func (s *Service) SetDone(ctx context.Context, id string, on dates.Date, done bool, _ auth.Principal, forID int64) (home.TodoChange, error) {
	trackID, stepID, ok := parseTodoID(id)
	if !ok {
		return home.TodoChange{}, fmt.Errorf("goals: todo %q: %w", id, store.ErrNotFound)
	}
	v, err := s.open(ctx)
	if err != nil {
		return home.TodoChange{}, fmt.Errorf("goals: set todo done: %w", err)
	}
	items, err := s.todoItems(ctx, v, on)
	if err != nil {
		return home.TodoChange{}, fmt.Errorf("goals: set todo done: %w", err)
	}
	// A shared number is on each owner's list as one to-do: the one asked
	// about, when it names its person, else the first.
	found := -1
	for i := range items {
		if items[i].track.row.ID == trackID && items[i].stepID == stepID && (found < 0 || items[i].todo.PersonID == forID) {
			found = i
		}
	}
	if found < 0 {
		return home.TodoChange{}, fmt.Errorf("goals: todo %q: %w", id, store.ErrNotFound)
	}
	it := items[found]
	if it.todo.Done != done {
		switch {
		case done:
			in := wire.GoalEntryLog{TrackID: trackID, On: kit.Date(on), ValueMilli: tickMilli}
			if stepID != 0 {
				in.StepID = &stepID
			}
			if forID != 0 {
				// A number is its person's: logEntry refuses anyone else,
				// the way POST /goals/{id}/entries does.
				in.PersonID = &forID
			}
			if _, err = s.logEntry(ctx, it.goal.row.ID, in, originTodo); err == nil && stepID == 0 && it.track.row.PersonID == nil {
				err = s.keepFirstTick(ctx, trackID, on)
			}
		default:
			if len(it.entryIDs) == 0 {
				return home.TodoChange{}, kit.Refuse("That was logged on the goal. Take it back there.")
			}
			// Every entry a tick made that day, so two ticks made at once
			// are both taken back. One logged by hand stays.
			for _, entryID := range it.entryIDs {
				if _, err = s.voidAs(ctx, entryID, true, false); err != nil {
					break
				}
			}
		}
		if err != nil {
			return home.TodoChange{}, fmt.Errorf("goals: set todo %q done: %w", id, err)
		}
		topic := "goals.entry.logged"
		if !done {
			topic = "goals.entry.voided"
		}
		s.deps.Bus.Publish(ctx, events.Event{Type: topic, Topics: []string{moduleID, "todos", "people"}})
	}
	it.todo.Done = done || it.byHand
	return home.TodoChange{Todo: it.todo}, nil
}
