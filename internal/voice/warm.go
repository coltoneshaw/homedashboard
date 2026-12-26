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

// primeWait is the longest a sentence waits for the first prime before it
// stops it and reads without. With readFor after it, a sentence is answered
// within 50 seconds, inside the server's 60 for writing a response.
const primeWait = 30 * time.Second

// Jobs primes the reader once after start, as soon as it answers, so the
// first sentence does not pay for reading the instruction. It looks again
// every pingRetry until it has, and does nothing after that.
func (s *Service) Jobs() []worker.Job {
	return []worker.Job{{Name: "voice.warm", Every: pingRetry, Run: s.warm}}
}

// warm sends one prime to a reader that answers its health check. It holds
// the reading slot while it does, and hands it to a sentence that waited
// (takeReading).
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

// primeFirst holds the reading slot for one prime that takeReading can end.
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
	defer s.warmMu.Unlock()
	s.warmed, s.stopWarm = primed, nil
	if s.queued {
		s.queued = false // the slot is now the waiting sentence's
	} else {
		<-s.reading
	}
	close(done)
}

// takeReading takes the reading slot for one sentence, or says the reader is
// busy. While the first prime runs, one sentence waits for it: stopping it
// would have the reader start the long instruction over. A prime that fails,
// or that outlasts primeWait, does not fail the sentence.
func (s *Service) takeReading(ctx context.Context) error {
	busy := kit.TryLaterAs(typeBusy, sayBusy, 3*time.Second)
	s.warmMu.Lock()
	stop, done := s.stopWarm, s.warmDone
	if stop == nil {
		defer s.warmMu.Unlock()
		select {
		case s.reading <- struct{}{}:
			return nil
		default:
			return busy
		}
	}
	if s.queued {
		s.warmMu.Unlock()
		return busy
	}
	s.queued = true
	s.warmMu.Unlock()

	wait := time.NewTimer(s.primeWait)
	defer wait.Stop()
	select {
	case <-done:
	case <-wait.C:
		stop()
		<-done
	case <-ctx.Done():
		s.warmMu.Lock()
		defer s.warmMu.Unlock()
		select {
		case <-done:
			<-s.reading // handed over just now
		default:
			s.queued = false
		}
		return fmt.Errorf("voice: read: %w", ctx.Err())
	}
	return nil
}
