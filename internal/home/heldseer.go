package home

import "context"

// HeldSeer answers, for the module that holds lists under its things
// (ListKind.ModuleManaged, MakeList.Under), whether the reader may see the
// thing a list is held under. The lists kit asks it live, beside the
// Visibility rules on the list's chain, and a list is seen only when both
// say yes: a holder narrows and never opens what the rules hide. A held
// list whose module offers none is seen by nobody (docs/lists.md, "Held
// lists").
type HeldSeer interface {
	// SeenHeld is the things in unders, each of this module
	// ("contacts.7"), that the reader in ctx may see, in the order asked,
	// each once. One that is gone or hidden is left out.
	SeenHeld(ctx context.Context, unders []string) ([]string, error)
	// HeldForParents is whether the thing is kept to the parents alone
	// now, so a write to a list under it is told to them only. Gone reads
	// as true.
	HeldForParents(ctx context.Context, under string) (bool, error)
}
