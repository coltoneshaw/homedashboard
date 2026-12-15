// Package modules is the list of the dashboard's modules as the server
// knows them: what each is called and whether a parent may switch it off.
// The frontend keeps the other half (routes, tiles, sheets) under
// web/src/modules; a test holds the two lists to the same ids.
package modules

import (
	"context"
	"fmt"
)

// Module is one part of the dashboard a family can have or not have.
type Module struct {
	// ID is the module's key, the same as its folder under web/src/modules.
	ID string
	// Name is what Admin calls it.
	Name string
	// About is one line on what switching it off takes away.
	About string
	// Core modules are always on: without them there is no wall to come
	// back to, or no way to switch anything back on.
	Core bool
	// TodoSources are the keys of the to-do sources that are this module's,
	// such as "chore". Switched off, its to-dos leave everyone's list.
	TodoSources []string
}

// All returns every module, in dock order.
func All() []Module {
	return []Module{
		{ID: "today", Name: "Today", About: "The main page of the wall.", Core: true},
		{ID: "calendar", Name: "Calendar", About: "Everyone's day and the week ahead."},
		{ID: "chores", Name: "Chores", About: "Jobs, stars and what is up for grabs.", TodoSources: []string{"chore"}},
		{
			ID: "meals", Name: "Meals", About: "Dinner tonight, the week's plan and what is in stock.",
			TodoSources: []string{"mealPrep"},
		},
		{
			ID: "goals", Name: "Goals", About: "The year's goals, the Sunday reset and the family's word.",
			TodoSources: []string{"goal"},
		},
		{ID: "house", Name: "House", About: "Lights, doors and the rest of the house."},
		{ID: "movies", Name: "Movies", About: "What to watch on family night."},
		{ID: "money", Name: "Money", About: "The parents' page, behind the PIN."},
		{
			ID: "me", Name: "People", About: "Each person's own page and to-dos.", Core: true,
			TodoSources: []string{"task"},
		},
		{ID: "design", Name: "Design system", About: "The page that shows every part the wall is built from."},
		{ID: "admin", Name: "Admin", About: "These pages.", Core: true},
	}
}

// Find returns the module with this id.
func Find(id string) (Module, bool) {
	for _, m := range All() {
		if m.ID == id {
			return m, true
		}
	}
	return Module{}, false
}

// Switches is where a parent's choices are kept: whether each module that
// has ever been switched is on. The store answers it.
type Switches interface {
	ModuleSwitches(ctx context.Context) (map[string]bool, error)
}

// Enabled says whether a module is on. A core module always is, and so is
// one nobody has switched. A module that is not in the list is not on.
func Enabled(ctx context.Context, switches Switches, id string) (bool, error) {
	m, ok := Find(id)
	if !ok {
		return false, nil
	}
	if m.Core {
		return true, nil
	}
	set, err := switches.ModuleSwitches(ctx)
	if err != nil {
		return false, fmt.Errorf("modules: read switches: %w", err)
	}
	on, switched := set[id]
	return !switched || on, nil
}

// Off returns the ids of the modules a parent has switched off.
func Off(ctx context.Context, switches Switches) (map[string]bool, error) {
	set, err := switches.ModuleSwitches(ctx)
	if err != nil {
		return nil, fmt.Errorf("modules: read switches: %w", err)
	}
	off := map[string]bool{}
	for _, m := range All() {
		if on, switched := set[m.ID]; switched && !on && !m.Core {
			off[m.ID] = true
		}
	}
	return off, nil
}

// OfTodoSource returns the id of the module a to-do source belongs to, or
// "" for a source no module claims.
func OfTodoSource(key string) string {
	for _, m := range All() {
		for _, source := range m.TodoSources {
			if source == key {
				return m.ID
			}
		}
	}
	return ""
}
