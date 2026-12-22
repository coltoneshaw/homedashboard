package goals

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// Jobs are what Goals does without being asked. It has none yet.
func (s *Service) Jobs() []worker.Job {
	return nil
}

// Start is called when the module comes on. It has nothing to begin yet.
func (s *Service) Start(ctx context.Context) error {
	_ = ctx
	return nil
}
