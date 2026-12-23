package movies

import (
	"testing"
	"time"
)

// A reader that took the film's slot after the leader before it was done, and
// so read no row before, must find the leader's row and not ask Seerr. Seerr is
// not set up here, so asking would fail.
func TestAReaderTakingTheSlotAfterTheLeaderFindsItsRow(t *testing.T) {
	t.Parallel()
	s, db, clk := world(t)
	now := clk.Now()
	f := film(7, "Toy Story", now)
	f.DetailFetchedAt = &now
	if err := upsertFilm(t.Context(), db, f); err != nil {
		t.Fatal(err)
	}
	got, asked, err := s.ledRead(t.Context(), 7)
	if err != nil || asked || got.ID != 7 {
		t.Fatalf("ledRead = %v, asked %v, err %v; want the kept row, not asked", got.ID, asked, err)
	}
	if err := s.readOnce(t.Context(), 7, now.Add(-time.Hour)); err != nil {
		t.Fatalf("readOnce asked for a film read since the cutoff: %v", err)
	}
}

// A second detail read of a film waits for the one in flight and asks nothing.
func TestADetailReadWaitsForTheOneInFlight(t *testing.T) {
	t.Parallel()
	s, db, clk := world(t)
	now := clk.Now()
	done := make(chan struct{})
	s.mu.Lock()
	s.loading[9] = done
	s.mu.Unlock()
	result := make(chan error, 1)
	go func() { result <- s.readOnce(t.Context(), 9, now.Add(-time.Hour)) }()
	f := film(9, "Up", now)
	f.DetailFetchedAt = &now
	if err := upsertFilm(t.Context(), db, f); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	delete(s.loading, 9)
	s.mu.Unlock()
	close(done)
	if err := <-result; err != nil {
		t.Fatalf("readOnce after the leader stored the row: %v", err)
	}
}
