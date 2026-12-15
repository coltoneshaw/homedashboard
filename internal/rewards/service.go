// Package rewards is what the family spends stars on: the reward shop and
// the wheel.
//
// This is Foundation's stub, so the server builds before the feature lands;
// the rewards package replaces the contents of this file.
package rewards

import (
	"github.com/coltoneshaw/homedashboard/internal/home"
)

// Service is the rewards feature.
type Service struct {
	deps home.Deps
}

// New builds the service.
func New(deps home.Deps) *Service { return &Service{deps: deps} }
