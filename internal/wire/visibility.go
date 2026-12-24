package wire

// VisibilityRule says who besides the parents may see one thing the
// dashboard keeps. The parents see everything.
type VisibilityRule struct {
	// Thing is the id its module gives it, or the id of a group of them:
	// "c-groceries", "money.categories".
	Thing string `json:"thing"`
	// Audience is everyone (the whole family), people (the parents and
	// those named) or parents (the parents alone).
	Audience string `json:"audience" enum:"everyone,people,parents" tstype:"'everyone' | 'people' | 'parents'"`
	// PersonIDs are who is named, for people; empty otherwise.
	PersonIDs []int64 `json:"personIds"`
	// IsLocked says the thing's module made it for the parents for good
	// (kit.Show): a parent cannot open it, or anything in it, to anyone
	// else.
	IsLocked bool `json:"isLocked"`
}

// VisibleThing is something a module keeps that a parent can show to some of
// the family: a calendar, a budget category, a group of either.
type VisibleThing struct {
	// ID is what its rule is kept under: "calendar.feed.12".
	ID   string `json:"id"`
	Name string `json:"name"`
	// Module is the id of the module that keeps it.
	Module string `json:"module"`
	// Parent is the id of the thing it is in; left out at the top of its
	// module. A rule on a thing covers what is in it.
	Parent string `json:"parent,omitempty"`
	// IsOpen is who sees it when no rule covers it: true for the whole
	// family, false for the parents alone.
	IsOpen bool `json:"isOpen"`
	// Rule is the rule this thing has of its own; left out when it has none.
	Rule *VisibilityRule `json:"rule,omitempty"`
	// Effective is who the server will show it to: the nearest rule on it
	// and the things it is in, and with none, IsOpen; a locked rule above
	// it wins over nearer ones. It is the answer
	// every module's reads apply, so a screen draws it and works out nothing.
	Effective VisibilityAudience `json:"effective"`
	// InheritedFrom is the id of the thing whose rule decides Effective;
	// left out when the thing's own rule does, or when no rule does.
	InheritedFrom string `json:"inheritedFrom,omitempty"`
}

// VisibilityAudience is who a thing is for.
type VisibilityAudience struct {
	// Audience is everyone (the whole family), people (the parents and
	// those named) or parents (the parents alone).
	Audience string `json:"audience" enum:"everyone,people,parents" tstype:"'everyone' | 'people' | 'parents'"`
	// PersonIDs are who is named, for people; empty otherwise.
	PersonIDs []int64 `json:"personIds"`
}

// Visibility is the response of GET /api/v1/visibility: everything the
// modules that are on keep that can be shown or hidden, each after the thing
// it is in, and every rule a parent has set.
type Visibility struct {
	Things []VisibleThing   `json:"things"`
	Rules  []VisibilityRule `json:"rules"`
}

// VisibilityInput is the body of PUT /api/v1/visibility/{thing}.
type VisibilityInput struct {
	Audience string `json:"audience" enum:"everyone,people,parents" tstype:"'everyone' | 'people' | 'parents'"`
	// PersonIDs are who to name. Kept only for people.
	PersonIDs []int64 `json:"personIds,omitempty" maxItems:"50"`
}
