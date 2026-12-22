package goals

import (
	"context"
	"errors"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// readCounts is what one read of one source did to the goal's entries. It is
// what the job logs, as counts and nothing else.
type readCounts struct {
	// Written is fed entries inserted.
	Written int
	// Changed is fed entries updated in place.
	Changed int
	// Voided is fed entries voided because the module stopped reporting them.
	Voided int
	// Superseded is hand entries a new fed entry took the place of.
	Superseded int
	// Restored is hand entries given back because their fed entry vanished.
	Restored int
	// Skipped is readings with no live track to land on.
	Skipped int
}

// errReadNotBuilt is what readSource answers until the copy is written.
var errReadNotBuilt = errors.New("goals: read source: the copy is not built")

// readSource asks one offer for one source's readings and copies the answer
// into the goal's entries, in one transaction. Run twice, it writes nothing
// the second time.
func (s *Service) readSource(ctx context.Context, sourceID int64, offer home.GoalOffer) (readCounts, error) {
	_, _, _ = ctx, sourceID, offer
	return readCounts{}, errReadNotBuilt
}
