package home

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/coltoneshaw/homedashboard/internal/auth"
	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// todoSourceOrder is the order sources appear in within one person and day
// part: a goal's item first, then tasks, then prep for a meal, then chores.
var todoSourceOrder = map[string]int{"goal": 0, "task": 1, "mealPrep": 2, "chore": 3}

// ListTodos is the one to-do list: every registered source's todos for the
// date, sorted by person, then day part, then source, then the source's own
// order. Done items keep their place. source narrows to one source's key;
// empty means all of them.
//
// It is the single definition of what a person has to do, so the cards on
// Today, a personal dashboard and the dock badges cannot disagree.
func ListTodos(ctx context.Context, d Deps, q TodoQuery, source string) ([]Todo, error) {
	people, err := d.DB.PeopleList(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("home: list todos: %w", err)
	}
	personOrder := make(map[int64]int, len(people))
	for i := range people {
		personOrder[people[i].ID] = i
	}

	live, err := liveSources(ctx, d)
	if err != nil {
		return nil, fmt.Errorf("home: list todos: %w", err)
	}
	var out []Todo
	for _, src := range live {
		if source != "" && src.Key() != source {
			continue
		}
		todos, err := src.Todos(ctx, q)
		if err != nil {
			return nil, fmt.Errorf("home: list %s todos: %w", src.Key(), err)
		}
		for i := range todos {
			if q.PersonID != 0 && !ownedBy(&todos[i], q.PersonID) {
				continue
			}
			out = append(out, todos[i])
		}
	}

	slices.SortStableFunc(out, func(a, b Todo) int {
		return cmp.Or(
			cmp.Compare(orderOf(personOrder, a.PersonID), orderOf(personOrder, b.PersonID)),
			cmp.Compare(a.DayPart, b.DayPart),
			cmp.Compare(orderOf(todoSourceOrder, a.Source), orderOf(todoSourceOrder, b.Source)),
			cmp.Compare(a.Order, b.Order),
		)
	})
	return out, nil
}

// ownedBy says whether a to-do is the person's: theirs by PersonID, or one of
// the equal owners it belongs to.
func ownedBy(t *Todo, person int64) bool {
	return t.PersonID == person || slices.Contains(t.OwnerIDs, person)
}

// orderOf puts anything the map does not know after everything it does.
func orderOf[K comparable](order map[K]int, key K) int {
	if i, ok := order[key]; ok {
		return i
	}
	return len(order)
}

func sources(d Deps) []TodoSource {
	if d.Src == nil {
		return nil
	}
	return d.Src.Todos
}

// liveSources is the to-do sources whose module is switched on. A module a
// parent has switched off has nothing for anyone to do, and nothing of its
// can be ticked.
func liveSources(ctx context.Context, d Deps) ([]TodoSource, error) {
	all := sources(d)
	if len(all) == 0 || len(d.Src.TodoModule) == 0 {
		return all, nil
	}
	switches, err := d.DB.ModuleSwitches(ctx)
	if err != nil {
		return nil, fmt.Errorf("home: read module switches: %w", err)
	}
	out := make([]TodoSource, 0, len(all))
	for _, src := range all {
		on, switched := switches[d.Src.TodoModule[src.Key()]]
		if !switched || on {
			out = append(out, src)
		}
	}
	return out, nil
}

// SetTodoDone ticks or un-ticks one todo through the source that owns it. An
// unknown source is store.ErrNotFound.
func SetTodoDone(
	ctx context.Context, d Deps, source, id string, on dates.Date, done bool, personID int64, by auth.Principal,
) (TodoChange, error) {
	live, err := liveSources(ctx, d)
	if err != nil {
		return TodoChange{}, fmt.Errorf("home: set todo done: %w", err)
	}
	for _, src := range live {
		if src.Key() == source {
			return src.SetDone(ctx, id, on, done, personID, by)
		}
	}
	return TodoChange{}, fmt.Errorf("home: todo source %q: %w", source, store.ErrNotFound)
}

// LeftCounts is how many of today's todos each person still has to do: not
// done, and due today. It is the number on a person's card and on their face
// in the dock.
func LeftCounts(ctx context.Context, d Deps, today dates.Date, viewer auth.Principal) (map[int64]int, error) {
	todos, err := ListTodos(ctx, d, TodoQuery{Date: today, Viewer: viewer}, "")
	if err != nil {
		return nil, err
	}
	return CountLeft(todos), nil
}

// CountLeft counts, per person, the todos that are not done and due today. A
// to-do of equal owners counts once for each of them.
func CountLeft(todos []Todo) map[int64]int {
	left := map[int64]int{}
	for i := range todos {
		if todos[i].Done || todos[i].Due != DueToday {
			continue
		}
		if len(todos[i].OwnerIDs) == 0 {
			left[todos[i].PersonID]++
			continue
		}
		for _, owner := range todos[i].OwnerIDs {
			left[owner]++
		}
	}
	return left
}
