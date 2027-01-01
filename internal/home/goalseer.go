package home

import "context"

// GoalSeer answers which goals the reader may see: Goals. Another module
// that keeps a link to a goal asks it before it lists the link, so it
// never reads Goals' tables. One module offers it.
type GoalSeer interface {
	// SeenGoals is the series ids in seriesIDs that are there and that the
	// reader in ctx may see, in the order asked, each once. A goal that is
	// hidden from the reader and one that never was are both left out, and
	// the answer and the work done cannot tell them apart.
	SeenGoals(ctx context.Context, seriesIDs []int64) ([]int64, error)
}
