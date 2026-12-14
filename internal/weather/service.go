// Package weather is the reading in the header pill.
//
// This is Foundation's stub. It says the weather is not connected, so the
// shared screens build and run before the feature lands; the weather package
// replaces the contents of this file.
package weather

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/home"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// NotConnected is the pill text when there is no reading fit to show.
const NotConnected = "Weather not connected"

// Service is the weather feature. It is the home.WeatherSource.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Jobs returns the feature's background jobs.
func (s *Service) Jobs() []worker.Job { return nil }

// Current returns the reading and whether it is fit to show as live.
func (s *Service) Current(context.Context) (home.Weather, bool, error) {
	return home.Weather{Text: NotConnected}, false, nil
}
