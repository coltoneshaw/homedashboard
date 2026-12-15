// Package webhook sends signed HTTP calls to other systems when something
// happens in the house.
//
// This is Foundation's stub. It drops every event, so the server builds and
// runs before the feature lands; the webhook package replaces the contents of
// this file.
package webhook

import (
	"context"

	"github.com/coltoneshaw/homedashboard/internal/events"
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// Service is the webhooks feature. It is a sink on the event bus.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }

// Handle queues a delivery for every endpoint that wants the event.
func (s *Service) Handle(context.Context, events.Event) error { return nil }
