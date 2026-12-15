// Package modules is the list of the dashboard's modules as the server
// knows them: what each is called and whether a parent may switch it off.
// The frontend keeps the other half (routes, tiles, sheets) under
// web/src/modules; a test holds the two lists to the same ids.
package modules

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
}

// All returns every module, in dock order.
func All() []Module {
	return []Module{
		{ID: "today", Name: "Today", About: "The main page of the wall.", Core: true},
		{ID: "calendar", Name: "Calendar", About: "Everyone's day and the week ahead."},
		{ID: "chores", Name: "Chores", About: "Jobs, stars and what is up for grabs."},
		{ID: "meals", Name: "Meals", About: "Dinner tonight, the week's plan and what is in stock."},
		{ID: "goals", Name: "Goals", About: "The year's goals, the Sunday reset and the family's word."},
		{ID: "house", Name: "House", About: "Lights, doors and the rest of the house."},
		{ID: "movies", Name: "Movies", About: "What to watch on family night."},
		{ID: "money", Name: "Money", About: "The parents' page, behind the PIN."},
		{ID: "me", Name: "People", About: "Each person's own page and to-dos.", Core: true},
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
