package voice

import (
	"context"
	"time"
)

// SetReadFor shortens how long the reader has, so a test of a slow reader
// takes a moment rather than the full wait.
func (s *Service) SetReadFor(d time.Duration) { s.readFor = d }

// SetPrimeFor shortens how long the re-prime may hold the reading slot.
func (s *Service) SetPrimeFor(d time.Duration) { s.primeFor = d }

// Reading says whether a sentence or a prime holds the reading slot.
func (s *Service) Reading() bool { return len(s.reading) > 0 }

// SetPrimeWait shortens how long a sentence waits for the first prime.
func (s *Service) SetPrimeWait(d time.Duration) { s.primeWait = d }

// Queued says whether a sentence is waiting for the first prime.
func (s *Service) Queued() bool {
	s.warmMu.Lock()
	defer s.warmMu.Unlock()
	return s.queued
}

// TakeReading takes the reading slot as a sentence does.
func (s *Service) TakeReading(ctx context.Context) error { return s.takeReading(ctx) }
