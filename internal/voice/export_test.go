package voice

import "time"

// SetReadFor shortens how long the reader has, so a test of a slow reader
// takes a moment rather than the full wait.
func (s *Service) SetReadFor(d time.Duration) { s.readFor = d }

// SetPrimeFor shortens how long the re-prime may hold the reading slot.
func (s *Service) SetPrimeFor(d time.Duration) { s.primeFor = d }

// Reading says whether a sentence or a prime holds the reading slot.
func (s *Service) Reading() bool { return len(s.reading) > 0 }
