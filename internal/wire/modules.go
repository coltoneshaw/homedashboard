package wire

import "encoding/json"

// Module is one part of the dashboard and whether this family has it on.
type Module struct {
	// ID is the module's key: "meals".
	ID   string `json:"id"`
	Name string `json:"name"`
	// About is one line on what the module is.
	About string `json:"about"`
	// IsEnabled is false for a module a parent switched off: it leaves the
	// dock, its pages do not open and its tiles are not drawn.
	IsEnabled bool `json:"isEnabled"`
	// IsCore marks a module that cannot be switched off.
	IsCore bool `json:"isCore"`
	// Pages are the addresses of the module's pages that whoever asked may
	// open, as its manifest writes them: "/goals/year". A page a parent
	// keeps from them is left out, and so is every page of a module that is
	// off. The dock and the router are built from this list and nothing else.
	Pages []string `json:"pages"`
}

// ModuleList is the response of GET /api/v1/modules, in dock order.
type ModuleList struct {
	Modules []Module `json:"modules"`
	// Widgets are the ids of every widget whoever asked may see a tile of,
	// in module order: the same test GET /boards/{key} leaves tiles out by.
	// A reader who is not a parent is not sent those of a module that is
	// off; a parent is. A screen builds a board it has no arrangement for,
	// and offers tiles, from this list. Always sent: an empty list when the
	// reader may see none, never null.
	Widgets []string `json:"widgets"`
}

// ModuleInput is the request body for PUT /api/v1/modules/{id}.
type ModuleInput struct {
	IsEnabled bool `json:"isEnabled"`
}

// ModuleSettings is what a parent has set for one module: the response of
// GET and the body of PUT /api/v1/modules/{id}/settings. A PUT merges at the
// top level: a key that is not sent is kept, and one sent as null is removed.
type ModuleSettings struct {
	// Settings is one JSON object whose shape is the module's own. The server
	// keeps it and hands it back; the module reads it through its own parser.
	Settings json.RawMessage `json:"settings"`
}

// Uses is what uses a module or a thing, for the warning before a parent
// switches the module off or hides the thing.
type Uses struct {
	// Goals are the goals that follow it, those the asker may see.
	Goals []GoalUse `json:"goals"`
	// HiddenGoals is how many more goals use it that the asker may not see.
	HiddenGoals int `json:"hiddenGoals"`
	// Tiles is how many tiles on boards use it, each counted once.
	Tiles int `json:"tiles"`
}

// GoalUse is one goal in Uses.
type GoalUse struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}
