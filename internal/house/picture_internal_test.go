package house

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

const front = "camera.front_door"

// A fetch that panics fails its own reader as a bare error, lets a reader
// that was waiting for it go with another, and leaves nothing in flight: the
// next reader makes a fetch of its own.
func TestAFetchThatPanicsFailsItsReaderAndLetsTheWaitersGo(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := New(zeroDeps())
		release := make(chan struct{})
		calls := 0
		s.fetch = func(context.Context, hub, string) (kept, error) {
			calls++
			if calls == 1 {
				<-release
				panic("the camera blew up")
			}
			return kept{at: s.deps.Clock.Now(), data: []byte("ok"), kind: "image/jpeg"}, nil
		}
		type answer struct {
			p   kept
			err error
		}
		first, second := make(chan answer, 1), make(chan answer, 1)
		go func() { p, err := s.pictureOf(t.Context(), hub{}, front); first <- answer{p, err} }()
		synctest.Wait()
		// The second reader comes while the first one's fetch is running.
		go func() { p, err := s.pictureOf(t.Context(), hub{}, front); second <- answer{p, err} }()
		synctest.Wait()
		close(release)
		synctest.Wait()

		if got := <-first; !errors.Is(got.err, errFetchPanicked) || len(got.p.data) != 0 {
			t.Errorf("the reader whose fetch panicked got %+v", got)
		}
		if got := <-second; !errors.Is(got.err, errFetchLost) || len(got.p.data) != 0 {
			t.Errorf("the reader waiting for it got %+v", got)
		}
		if calls != 1 {
			t.Errorf("%d fetches for two readers at once, want 1", calls)
		}
		s.mu.Lock()
		left, kept := len(s.fetching), len(s.pictures)
		s.mu.Unlock()
		if left != 0 || kept != 0 {
			t.Errorf("%d in flight and %d kept after a panic", left, kept)
		}
		if p, err := s.pictureOf(t.Context(), hub{}, front); err != nil || string(p.data) != "ok" {
			t.Errorf("the next reader got %+v, %v", p, err)
		}
	})
}

// A fetch that was running when the connection was taken away does not keep
// its picture.
func TestAFetchRunningWhenTheConnectionGoesKeepsNothing(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		s := New(zeroDeps())
		release := make(chan struct{})
		s.fetch = func(context.Context, hub, string) (kept, error) {
			<-release
			return kept{at: s.deps.Clock.Now(), data: []byte("old"), kind: "image/jpeg"}, nil
		}
		done := make(chan error, 1)
		go func() { _, err := s.pictureOf(t.Context(), hub{}, front); done <- err }()
		synctest.Wait()
		s.forgetPictures(nil)
		close(release)
		synctest.Wait()
		if err := <-done; err != nil {
			t.Fatalf("the reader was refused: %v", err)
		}
		s.mu.Lock()
		kept := len(s.pictures)
		s.mu.Unlock()
		if kept != 0 {
			t.Errorf("%d pictures kept after the connection went", kept)
		}
	})
}

// What is kept is used only while it is fresh and at the address it came
// from, and is dropped otherwise when it is read.
func TestAKeptPictureIsUsedOnlyWhileItIsFreshAndFromTheSameHouse(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		age      time.Duration
		root     string
		asked    string
		wantKept bool // served from memory
	}{
		{"just taken", 0, "http://a", "http://a", true},
		{"nine seconds old", 9 * time.Second, "http://a", "http://a", true},
		{"ten seconds old", 10 * time.Second, "http://a", "http://a", false},
		{"a minute old", time.Minute, "http://a", "http://a", false},
		{"from another address", 0, "http://a", "http://b", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := New(zeroDeps())
			fetched := 0
			s.fetch = func(context.Context, hub, string) (kept, error) {
				fetched++
				return kept{}, errors.New("no")
			}
			s.pictures[front] = kept{at: s.deps.Clock.Now().Add(-tc.age), data: []byte("old"), kind: "image/jpeg", root: tc.root}
			p, err := s.pictureOf(t.Context(), hub{root: tc.asked}, front)
			if tc.wantKept {
				if err != nil || string(p.data) != "old" || fetched != 0 {
					t.Errorf("served %+v, %v after %d fetches", p, err, fetched)
				}
				return
			}
			if err == nil || fetched != 1 {
				t.Errorf("an old picture was served: %+v, %v, %d fetches", p, err, fetched)
			}
			s.mu.Lock()
			left := len(s.pictures)
			s.mu.Unlock()
			if left != 0 {
				t.Errorf("%d pictures kept that should have been dropped", left)
			}
		})
	}
}

// A change to Home Assistant leaves nothing in memory; a change to anything
// else leaves the pictures alone.
func TestAChangeToHomeAssistantLeavesNothingKept(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		key      string
		wantKept int
	}{
		{"home assistant", Key, 0},
		{"another system", "ynab", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := New(zeroDeps())
			s.pictures[front] = kept{at: s.deps.Clock.Now(), data: []byte("a")}
			s.pictures["camera.driveway"] = kept{at: s.deps.Clock.Now(), data: []byte("b")}
			s.IntegrationChanged(t.Context(), tc.key)
			if len(s.pictures) != tc.wantKept {
				t.Errorf("%d pictures kept after a change to %s, want %d", len(s.pictures), tc.name, tc.wantKept)
			}
		})
	}
}
