package home

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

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
			if q.PersonID != 0 && todos[i].PersonID != q.PersonID {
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
		if moduleOn(switches, d.Src.TodoModule[src.Key()]) {
			out = append(out, src)
		}
	}
	return out, nil
}

// moduleOn is whether a module is on: one a parent never switched is on.
func moduleOn(switches map[string]bool, module string) bool {
	on, switched := switches[module]
	return !switched || on
}

// SetTodoDone ticks or un-ticks one todo through the source that owns it. An
// unknown source is store.ErrNotFound.
func SetTodoDone(
	ctx context.Context, d Deps, source, id string, on dates.Date, done bool, by auth.Principal, forID int64,
) (TodoChange, error) {
	live, err := liveSources(ctx, d)
	if err != nil {
		return TodoChange{}, fmt.Errorf("home: set todo done: %w", err)
	}
	for _, src := range live {
		if src.Key() == source {
			return src.SetDone(ctx, id, on, done, by, forID)
		}
	}
	return TodoChange{}, fmt.Errorf("home: todo source %q: %w", source, store.ErrNotFound)
}

// comingUpDays is how far ahead a dated to-do is listed as coming up.
const comingUpDays = 14

// TodoLists is one person's list: what is in their number, grouped, and what
// is coming up outside it. Left is the number on their face, and always the
// sizes of Overdue and Today plus the Count of each of Notices.
type TodoLists struct {
	// Overdue and Today are the open to-dos due on an earlier day or today.
	Overdue, Today []Todo
	// Notices are the person's own notices for everyone, up now. A notice
	// only parents are told never counts on a face, so it is not here.
	Notices []store.Notice
	// ComingUp is the open to-dos for later. It is not in Left.
	ComingUp []Todo
	// Left is the number on the person's face.
	Left int
}

// TodoListsFor is every person's list for a day, from the one reading of the
// sources and the notices. The number on a face (LeftCounts) and the list a
// page shows both come from here, so they cannot disagree. A person with
// nothing has no entry.
func TodoListsFor(ctx context.Context, d Deps, today dates.Date, viewer auth.Principal) (map[int64]*TodoLists, error) {
	todos, err := ListTodos(ctx, d, TodoQuery{Date: today, Viewer: viewer}, "")
	if err != nil {
		return nil, err
	}
	return TodoListsFrom(ctx, d, todos, today)
}

// TodoListsFrom is TodoListsFor for todos already read for today with no
// person or source filter, so a caller that also needs the todos reads the
// sources once. Notices of a module a parent has switched off do not count,
// as the screen shows none of them.
func TodoListsFrom(ctx context.Context, d Deps, todos []Todo, today dates.Date) (map[int64]*TodoLists, error) {
	notices, err := d.DB.NoticeList(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("home: list notices for todos: %w", err)
	}
	if len(notices) > 0 {
		switches, err := d.DB.ModuleSwitches(ctx)
		if err != nil {
			return nil, fmt.Errorf("home: read module switches: %w", err)
		}
		notices = slices.DeleteFunc(notices, func(n store.Notice) bool {
			module, _, _ := strings.Cut(n.Type, ".")
			return !moduleOn(switches, module)
		})
	}
	return GroupTodos(todos, notices, today), nil
}

// GroupTodos sorts todos and notices into each person's TodoLists. It is the
// one rule of what counts: an open to-do due today or overdue, and a notice
// for that person that everyone is told. Done to-dos are in no group. A dated
// to-do more than comingUpDays ahead is left out.
func GroupTodos(todos []Todo, notices []store.Notice, today dates.Date) map[int64]*TodoLists {
	out := map[int64]*TodoLists{}
	of := func(person int64) *TodoLists {
		if out[person] == nil {
			out[person] = &TodoLists{}
		}
		return out[person]
	}
	for i := range todos {
		t := todos[i]
		if t.Done {
			continue
		}
		switch t.Due {
		case DueLate:
			l := of(t.PersonID)
			l.Overdue = append(l.Overdue, t)
			l.Left++
		case DueToday:
			l := of(t.PersonID)
			l.Today = append(l.Today, t)
			l.Left++
		case DueLater, DueMonth:
			if t.DueOn != nil && t.DueOn.Sub(today) > comingUpDays {
				continue
			}
			l := of(t.PersonID)
			l.ComingUp = append(l.ComingUp, t)
		}
	}
	for i := range notices {
		n := notices[i]
		if n.PersonID == nil || n.Audience != store.AudienceEveryone {
			continue
		}
		l := of(*n.PersonID)
		l.Notices = append(l.Notices, n)
		l.Left += n.Count
	}
	return out
}

// LeftCounts is the number on each person's face: what TodoListsFor says is
// left. A person with nothing left has no entry.
func LeftCounts(ctx context.Context, d Deps, today dates.Date, viewer auth.Principal) (map[int64]int, error) {
	lists, err := TodoListsFor(ctx, d, today, viewer)
	if err != nil {
		return nil, err
	}
	left := map[int64]int{}
	for person, l := range lists {
		if l.Left > 0 {
			left[person] = l.Left
		}
	}
	return left, nil
}
