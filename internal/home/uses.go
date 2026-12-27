package home

import "context"

// GoalUseQuery asks which goals use a module or a thing. Exactly one of
// Module and Thing is set.
type GoalUseQuery struct {
	// Module is a module's id: goals with a live source on it.
	Module string
	// Thing is a home.Thing id: goals whose live source's pick names it, or
	// a thing it is in, worked out through the output's Reveals.
	Thing string
}

// GoalUse is one goal the asker may see that uses what was asked about.
type GoalUse struct {
	ID    int64
	Title string
}

// GoalUseAnswer is the goals that use it. Goals the asker may not see are
// not named; they are counted in Hidden.
type GoalUseAnswer struct {
	Goals  []GoalUse
	Hidden int
}

// GoalUser is the service that answers which goals use a module or a
// thing: Goals. The platform asks it for the warning before a parent
// switches a module off or hides a thing. One module offers it.
type GoalUser interface {
	GoalUses(ctx context.Context, q GoalUseQuery) (GoalUseAnswer, error)
}
