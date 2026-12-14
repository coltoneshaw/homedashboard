// Package today assembles the Today screen and the personal dashboards from
// what every other feature knows.
//
// This is Foundation's stub, so the server builds before the feature lands;
// the today package replaces the contents of this file.
package today

import (
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// Service is the Today and personal dashboard feature.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Jobs returns the feature's background jobs.
func (s *Service) Jobs() []worker.Job { return nil }
