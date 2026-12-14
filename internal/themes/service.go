// Package themes decides which wall theme is on: the default, one that runs
// by date, or one a parent is showing now.
//
// This is Foundation's stub, so the server builds before the feature lands;
// the themes package replaces the contents of this file.
package themes

import (
	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// Service is the themes feature.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Jobs returns the feature's background jobs.
func (s *Service) Jobs() []worker.Job { return nil }
