package movies

import (
	"testing"
	"time"
)

func TestFailuresRememberedStayUnderTheCap(t *testing.T) {
	t.Parallel()
	s, _, clk := world(t)
	for i := range 3 * maxFailed {
		s.fail(ask{"film", int64(i + 1)})
		clk.Advance(time.Millisecond)
		if len(s.failed) > maxFailed {
			t.Fatalf("after %d failures the map holds %d, cap %d", i+1, len(s.failed), maxFailed)
		}
	}
	if _, ok := s.failed[ask{"film", 1}]; ok {
		t.Fatal("the oldest failure was kept over newer ones")
	}
	if _, ok := s.failed[ask{"film", 3 * maxFailed}]; !ok {
		t.Fatal("the newest failure was dropped")
	}
}

func TestUnknownIDBudgetSpendsAndRefills(t *testing.T) {
	t.Parallel()
	s, _, clk := world(t)
	spent := 0
	for range 200 {
		s.mu.Lock()
		if s.spendUnknown() {
			spent++
		}
		s.mu.Unlock()
	}
	if spent != unknownPerMinute {
		t.Fatalf("200 asks spent %d, want %d", spent, unknownPerMinute)
	}
	clk.Advance(time.Minute)
	spent = 0
	for range 200 {
		s.mu.Lock()
		if s.spendUnknown() {
			spent++
		}
		s.mu.Unlock()
	}
	if spent != unknownPerMinute {
		t.Fatalf("after a minute %d spent, want %d", spent, unknownPerMinute)
	}
}
