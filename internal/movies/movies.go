// Package movies is what to watch on family night. It reads Seerr, the
// family's own request manager (https://github.com/seerr-team/seerr), for
// what is coming out, what is already at home and what has been asked for.
//
// This is the start of it: the Seerr connection and nothing built on it yet.
// The tables, the routes and the sync come in later changes.
package movies

import (
	"sync"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/home"
)

// ID is the module's key and its topic.
const ID = "movies"

// Service is the movies module.
type Service struct {
	deps home.Deps

	mu sync.Mutex
	// loading are the detail reads in flight, by film id, so that two first
	// reads of one film ask Seerr once.
	loading map[int64]chan struct{}
	// failed is when a call to Seerr last failed, by what was asked for. It
	// is memory only: a restart forgets it, which at worst asks again.
	failed map[ask]time.Time
	// budget is the unknown-id lookups left, a token bucket refilled at
	// unknownPerMinute; spentAt is when it was last topped up.
	budget  float64
	spentAt time.Time

	// search is what search remembers: its allowance and its answers.
	search searchState
	// slots bounds the answers in flight or waiting on this copy, each of
	// which holds a connection of its own (answering).
	slots chan struct{}
	// asks is the allowance for asking for films.
	asks askState
	// retries is the allowance for asking Seerr again for failed films.
	retries retryState
	// names are Seerr's users as Admin last read them, for the picked ones.
	names userNames
	// turnWait is how long a second answer to a film waits for the first.
	turnWait time.Duration
}

// Option changes how a Service is built. Only tests use one.
type Option func(*Service)

// WithTurnWait is how long an answer waits for its film's turn before it is
// refused as busy, in place of lockWait: a test that holds the turn and wants
// the refusal need not wait five seconds.
func WithTurnWait(d time.Duration) Option { return func(s *Service) { s.turnWait = d } }

// New builds the service.
func New(deps home.Deps, opts ...Option) *Service {
	s := &Service{deps: deps, loading: map[int64]chan struct{}{}, failed: map[ask]time.Time{}, budget: unknownPerMinute, slots: make(chan struct{}, answerSlots), turnWait: lockWait}
	for _, o := range opts {
		o(s)
	}
	return s
}
