package goals

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/dates"
	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/store"
)

// sentenceTrackingLater is what a change of tracking says until P5.5b moves
// the entries it changes.
const sentenceTrackingLater = "Changing who a number belongs to is not available yet."

// changeTracking turns a goal's one shared number into one each, or back. It
// is P5.5b's: this step leaves a stub that refuses, so a changed tracking
// writes nothing. update-goal calls it inside its transaction, after the
// reason is checked and before anything else is written, and skips its own
// syncing of tracks when tracking changed, which is this function's to do.
// stated is the goal as it was sent; effective is the day the change takes
// effect.
func (s *Service) changeTracking(_ context.Context, _ store.Tx, _ *view, _ goalRow, _ newGoal, _ dates.Date) error {
	return kit.Refuse(sentenceTrackingLater)
}
