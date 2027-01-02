package kit

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// ListTodoKey is the platform list's to-do source key: a list row given to
// a person is on that person's Today.
const ListTodoKey = "list"

// ListTodos is the platform list as a to-do source (home.TodoSource). A row
// with a person is due on its day, or today when it has none, and is ticked
// through the list's own rules. Only a reader who may see its list sees it.
type ListTodos struct{ d home.Deps }

// ListTodoSource is the platform list's to-do source.
func ListTodoSource(d home.Deps) ListTodos { return ListTodos{d: d} }

var _ home.TodoSource = ListTodos{}

// Key names the source.
func (ListTodos) Key() string { return ListTodoKey }

// Todos lists the rows given to a person that the viewer may see: the open
// ones, and those ticked on the date.
func (s ListTodos) Todos(ctx context.Context, q home.TodoQuery) ([]home.Todo, error) {
	local, err := home.LocalNow(ctx, s.d)
	if err != nil {
		return nil, fmt.Errorf("kit: list todos: %w", err)
	}
	items, err := store.ListTodoItems(ctx, s.d.DB, q.PersonID, q.Date.Start(local.Loc), q.Date.AddDays(1).Start(local.Loc))
	if err != nil || len(items) == 0 {
		return nil, err
	}
	open, err := store.ListsOpen(ctx, s.d.DB, "")
	if err != nil {
		return nil, fmt.Errorf("kit: list todos: %w", err)
	}
	sight, err := SeesAs(ctx, s.d.DB, q.Viewer)
	if err != nil {
		return nil, err
	}
	k := Lists(s.d)
	held := k.heldSeen(ctx, open)
	shown := map[int64]*store.List{}
	for i := range open {
		l := &open[i]
		kind, on, err := k.kind(ctx, l.Kind)
		if err != nil {
			return nil, err
		}
		if on && !kind.StaysHeld && listSees(sight, l, &kind, held) {
			shown[l.ID] = l
		}
	}
	out := make([]home.Todo, 0, len(items))
	for i := range items {
		l, ok := shown[items[i].ListID]
		if !ok {
			continue
		}
		todo := listTodo(&items[i], l, q.Date)
		todo.Order = i
		out = append(out, todo)
	}
	return out, nil
}

// SetDone ticks or unticks a row through the list's rules. forID, when a
// parent names someone, must be the row's person.
func (s ListTodos) SetDone(ctx context.Context, id string, on dates.Date, done bool, _ auth.Principal, forID int64) (home.TodoChange, error) {
	if _, _, err := DoneBy(ctx, s.d.DB, forID); err != nil {
		return home.TodoChange{}, err
	}
	listID, itemID, ok := listTodoID(id)
	if !ok {
		return home.TodoChange{}, fmt.Errorf("kit: list todo %q: %w", id, store.ErrNotFound)
	}
	k := Lists(s.d)
	v, err := k.get(ctx, listID)
	if err != nil {
		return home.TodoChange{}, err
	}
	it, err := store.ListItemGet(ctx, s.d.DB, listID, itemID)
	if err == nil && it.PersonID == 0 {
		err = store.ErrNotFound
	}
	if err != nil {
		return home.TodoChange{}, fmt.Errorf("kit: list todo %s: %w", id, err)
	}
	if forID != 0 && forID != it.PersonID {
		return home.TodoChange{}, Refuse("That is not theirs to do.")
	}
	if done {
		err = k.Tick(ctx, listID, itemID)
	} else {
		err = k.Untick(ctx, listID, itemID)
	}
	if err != nil {
		return home.TodoChange{}, err
	}
	it, err = store.ListItemGet(ctx, s.d.DB, listID, itemID)
	if errors.Is(err, store.ErrNotFound) {
		return home.TodoChange{}, errNoList
	}
	if err != nil {
		return home.TodoChange{}, fmt.Errorf("kit: list todo %s: %w", id, err)
	}
	return home.TodoChange{Todo: listTodo(&it, &v.List, on)}, nil
}

// listTodo draws a row for a date: late when its day has passed, later
// when it is ahead, else today. Its note, or the list's name when it has
// none, is the second line.
func listTodo(it *store.ListItem, l *store.List, on dates.Date) home.Todo {
	due := home.DueToday
	if it.Day != nil {
		switch c := it.Day.Compare(on); {
		case c < 0:
			due = home.DueLate
		case c > 0:
			due = home.DueLater
		}
	}
	note := it.Note
	if note == "" {
		note = l.Name
	}
	todo := home.Todo{
		Source: ListTodoKey, ID: fmt.Sprintf("%d-%d", l.ID, it.ID), Title: it.Name, PersonID: it.PersonID,
		Done: it.TickedAt != nil, Due: due, Note: note, DueOn: it.Day, DayPart: home.DayPartAnytime,
		DoneAt: it.TickedAt, DoneBy: it.TickedBy,
	}
	if it.AddedBy != 0 && it.AddedBy != it.PersonID {
		todo.GivenBy = it.AddedBy
	}
	return todo
}

// listTodoID reads "<list>-<row>".
func listTodoID(id string) (listID, itemID int64, ok bool) {
	a, b, cut := strings.Cut(id, "-")
	if !cut {
		return 0, 0, false
	}
	l, err1 := strconv.ParseInt(a, 10, 64)
	i, err2 := strconv.ParseInt(b, 10, 64)
	return l, i, err1 == nil && err2 == nil && l > 0 && i > 0
}
