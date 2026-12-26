package voice

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coltoneshaw/homedashboard/internal/kit"
	"github.com/coltoneshaw/homedashboard/internal/outside"
	"github.com/coltoneshaw/homedashboard/internal/worker"
)

// warmFor is how long the first prime may take: a reader that has just
// started needs about 14 seconds for it.
const warmFor = time.Minute

// Jobs primes the reader once after start, as soon as it answers, so the
// first sentence does not pay for reading the instruction. It looks again
// every pingRetry until it has, and does nothing after that.
func (s *Service) Jobs() []worker.Job {
	return []worker.Job{{Name: "voice.warm", Every: pingRetry, Run: s.warm}}
}

// warm sends one prime to a reader that answers its health check. It holds
// the reading slot while it does, and a sentence takes it back (stopWarming).
// A reader that is not set up or not up yet is not an error: the reader's
// sync says so.
func (s *Service) warm(ctx context.Context) error {
	s.warmMu.Lock()
	warmed := s.warmed
	s.warmMu.Unlock()
	if warmed {
		return nil
	}
	if integ, ok := kit.IntegrationOf(s.deps, ReadKey); !ok || !integ.InHouse {
		return nil
	}
	conn, err := kit.Connect(ctx, s.deps, ReadKey)
	if err != nil || s.ping(ctx, conn) != nil {
		if err != nil && !errors.Is(err, outside.ErrNotConfigured) {
			return fmt.Errorf("voice: warm: %w", err)
		}
		return nil
	}
	family, _, err := s.lookups(ctx)
	if err != nil {
		return fmt.Errorf("voice: warm: %w", err)
	}
	sys, _ := render(family)
	s.primeFirst(ctx, conn, sys)
	return nil
}

// primeFirst holds the reading slot for one prime that stopWarming can end.
// It does nothing while a sentence has the slot.
func (s *Service) primeFirst(ctx context.Context, conn *outside.Conn, sys string) {
	ctx, cancel := context.WithTimeout(ctx, warmFor)
	defer cancel()
	s.warmMu.Lock()
	select {
	case s.reading <- struct{}{}:
	default:
		s.warmMu.Unlock()
		return
	}
	done := make(chan struct{})
	s.stopWarm, s.warmDone = cancel, done
	s.warmMu.Unlock()

	primed := s.prime(ctx, conn, sys, warmFor)

	s.warmMu.Lock()
	s.warmed, s.stopWarm = primed, nil
	<-s.reading
	close(done)
	s.warmMu.Unlock()
}

// stopWarming ends the first prime if one is in flight and waits for it to
// let go of the reading slot: a sentence does not wait for a prime.
func (s *Service) stopWarming() {
	s.warmMu.Lock()
	stop, done := s.stopWarm, s.warmDone
	s.warmMu.Unlock()
	if stop == nil {
		return
	}
	stop()
	<-done
}
