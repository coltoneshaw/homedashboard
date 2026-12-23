// Package rewards is what the family spends stars on: the reward shop and
// the wheel. Its parents' side is here too: the rewards, the star rules, the
// bank's ledger and giving a choice back.
package rewards

import (
	"crypto/rand"
	"math/big"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// Service is the rewards feature.
type Service struct {
	deps home.Deps
	pick func(n int) int
}

// Option changes how a Service is built.
type Option func(*Service)

// WithPick replaces how the wheel chooses: pick(n) answers a number from 0 to
// n-1. A test sets it to a fixed answer; the server never does.
func WithPick(pick func(n int) int) Option { return func(s *Service) { s.pick = pick } }

// New builds the service. Unless told otherwise the wheel picks from the
// system's secure random source, so nobody can tell what it will give.
func New(deps home.Deps, opts ...Option) *Service {
	s := &Service{deps: deps, pick: randomPick}
	for _, o := range opts {
		o(s)
	}
	return s
}

// randomPick is the wheel's own pick: uniform over n, from crypto/rand.
func randomPick(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		// The system's source failing is not something to spin on.
		panic("rewards: no random source: " + err.Error())
	}
	return int(v.Int64())
}

// DayTopics are what an open screen reads again when the day changes
// (home.DayBound).
func (s *Service) DayTopics() []string { return []string{"stars"} }
