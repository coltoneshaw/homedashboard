package push

import (
	"context"
	"fmt"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/webpush"
)

// sweep removes the subscriptions that can get nothing: a revoked device's,
// an inactive person's, one that no longer opens because the seal key
// changed, and one made with an old key and not turned on again. A server
// with a key missing removes nothing for want of it, so setting the key back
// brings the phones back.
func (s *Service) sweep(ctx context.Context) error {
	removed, err := s.deps.DB.PushSweepGone(ctx)
	if err != nil {
		return fmt.Errorf("push: sweep: %w", err)
	}
	if u := s.setup(); u.hasKey {
		n, err := s.deps.DB.PushSweepOldKey(ctx, u.key.ID(), s.deps.Clock.Now().Add(-oldKeyLife))
		if err != nil {
			return fmt.Errorf("push: sweep: %w", err)
		}
		removed += n
	}
	if s.deps.Outside.CanSeal() {
		n, err := s.sweepSealed(ctx)
		if err != nil {
			return err
		}
		removed += n
	}
	if removed == 0 {
		return nil
	}
	err = kit.Record(ctx, s.deps, kit.Entry{
		Module: webpush.IntegrationKey, Kind: "sweep", Title: "Removed phones that can get no notices",
		Facts: []kit.Fact{kit.Count("removed", removed)},
	})
	if err != nil {
		return fmt.Errorf("push: record sweep: %w", err)
	}
	return nil
}

func (s *Service) sweepSealed(ctx context.Context) (int, error) {
	rows, err := s.deps.DB.PushSealedAll(ctx)
	if err != nil {
		return 0, fmt.Errorf("push: sweep: %w", err)
	}
	removed := 0
	for i := range rows {
		if s.opens(&rows[i]) {
			continue
		}
		n, err := s.deps.DB.PushSweepSealed(ctx, &rows[i])
		if err != nil {
			return removed, fmt.Errorf("push: sweep: %w", err)
		}
		removed += n
	}
	return removed, nil
}
