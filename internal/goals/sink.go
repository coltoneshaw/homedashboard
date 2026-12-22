package goals

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/events"
)

// Handle hears every event before the screens do. It does nothing yet: the
// triggers that mark a source to be read again are written with the job.
func (s *Service) Handle(ctx context.Context, e events.Event) error {
	_, _ = ctx, e
	return nil
}
