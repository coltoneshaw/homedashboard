package home

import "context"

// Thing is something a module keeps that a parent can show to some of the
// family and not the rest: a calendar, a budget category, a group of either.
// The parents see every thing. Who else does is a rule a parent sets on the
// thing or on one it is in (Admin, Visibility); with no rule anywhere above
// it, Open says.
type Thing struct {
	// ID names it for good, and starts with its module's id:
	// "calendar.feed.12". It is what a rule is kept under, so it never
	// changes while the thing is the same thing.
	ID string
	// Name is what a parent reads: "Family calendar".
	Name string
	// Parent is the ID of the thing it is in, "" for one at the top of its
	// module. A rule on a thing covers everything in it that has none of
	// its own.
	Parent string
	// Open is who sees it when no parent has said: true for the whole
	// family, false for the parents alone.
	Open bool
}

// Visibles is a service with things a parent can show or hide. It lists them
// all, each after the thing it is in; the platform draws Admin's Visibility
// page from the list and keeps the rules. The service asks kit.Sees before
// it answers a reader with one, and never reads a rule itself.
type Visibles interface {
	Things(ctx context.Context) ([]Thing, error)
}

// ModuleThings is one service's things with the id of its module.
type ModuleThings struct {
	Module string
	Source Visibles
}
