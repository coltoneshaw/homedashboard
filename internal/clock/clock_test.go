package clock

import (
	"testing"
	"time"
)

func TestFixedStandsStillUntilMoved(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, time.December, 14, 16, 5, 0, 0, time.UTC)
	c := Fixed(at)
	first := c.Now()
	if second := c.Now(); !first.Equal(at) || !second.Equal(at) {
		t.Fatalf("a fixed clock moved: %v then %v", first, second)
	}
	c.Advance(90 * time.Second)
	if want := at.Add(90 * time.Second); !c.Now().Equal(want) {
		t.Fatalf("after Advance: got %v, want %v", c.Now(), want)
	}
	c.Set(at)
	if !c.Now().Equal(at) {
		t.Fatalf("after Set: got %v", c.Now())
	}
}

func TestIsFixed(t *testing.T) {
	t.Parallel()
	if IsFixed(System()) {
		t.Error("the system clock is not fixed")
	}
	if !IsFixed(Fixed(time.Unix(0, 0))) {
		t.Error("a fixed clock should say so")
	}
}

func TestSystemClockMoves(t *testing.T) {
	t.Parallel()
	before := time.Now()
	got := System().Now()
	if got.Before(before) {
		t.Fatalf("system clock went backwards: %v before %v", got, before)
	}
	if elapsed := Stopwatch()(); elapsed < 0 {
		t.Fatalf("stopwatch read a negative duration: %v", elapsed)
	}
}
