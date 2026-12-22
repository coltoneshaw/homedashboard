// Package rewards is what the family spends stars on: the reward shop and
// the wheel. Its parents' side is here: the rewards, the star rules and the
// bank's ledger.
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
