package house

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A fetch that panics leaves nothing behind: the next reader of the camera
// fetches for itself and does not wait for one that will never answer.
func TestAFetchThatPanicsDoesNotLeaveTheCameraWaiting(t *testing.T) {
	t.Parallel()
	s := New(zeroDeps())
	s.fetch = func(context.Context, hub, string) (kept, error) { panic("the camera blew up") }
	func() {
		defer func() { _ = recover() }()
		_, _ = s.pictureOf(t.Context(), hub{}, "camera.front_door")
	}()
	s.mu.Lock()
	left := len(s.fetching)
	s.mu.Unlock()
	if left != 0 {
		t.Fatalf("%d fetches left in flight after a panic", left)
	}
	// A reader that comes next is not made to wait for the one that panicked.
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	func() {
		defer func() { _ = recover() }()
		_, _ = s.pictureOf(ctx, hub{}, "camera.front_door")
	}()
	if ctx.Err() != nil {
		t.Error("a later reader waited for a fetch that was gone")
	}
}

// A picture that has expired is dropped when it is looked at, not kept until
// something replaces it.
func TestAnExpiredPictureIsDroppedWhenItIsRead(t *testing.T) {
	t.Parallel()
	s := New(zeroDeps())
	s.fetch = func(context.Context, hub, string) (kept, error) { return kept{}, errors.New("no") }
	s.pictures["camera.front_door"] = kept{at: s.deps.Clock.Now().Add(-time.Minute), data: []byte("old"), kind: "image/jpeg", root: ""}
	if _, err := s.pictureOf(t.Context(), hub{}, "camera.front_door"); err == nil {
		t.Fatal("an expired picture was served")
	}
	s.mu.Lock()
	left := len(s.pictures)
	s.mu.Unlock()
	if left != 0 {
		t.Errorf("%d expired pictures kept", left)
	}
}
