package goals

import (
	"context"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/wire"
)

// sourceState is the goal's source as the wire says it. It answers what the
// last read stored, state and detail, and nothing that is worked out on read:
// "not connected" and "paused" come later. A nil source is a goal of a
// built-in type and has none.
//
//nolint:unparam // the error is for what P7.6 and P7.7 read on top: the platform's state and the module switch
func (s *Service) sourceState(_ context.Context, _ goalRow, src *sourceRow) (*wire.GoalSourceState, error) {
	if src == nil {
		return nil, nil
	}
	out := &wire.GoalSourceState{
		OfferKey: src.OfferKey,
		Module:   src.Module,
		State:    src.State,
		Detail:   src.StateDetail,
		Hand:     home.GoalHandNone,
	}
	if offer, ok := s.offer(src.OfferKey); ok && offer.Hand != "" {
		out.Hand = offer.Hand
	}
	if src.LastReadAt != nil {
		at := src.LastReadAt.UTC().Format(time.RFC3339)
		out.LastReadAt = &at
	}
	return out, nil
}
